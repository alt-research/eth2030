// Command p0-sender is an independent client of an existing RC3 network.
// It never launches a node or touches validator signing state.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
)

func event(name string, values map[string]any) {
	values["event"] = name
	values["time"] = time.Now().UTC()
	json.NewEncoder(os.Stdout).Encode(values)
}

func confirm(ctx context.Context, n network, v *vault, st *state, wait time.Duration) error {
	return confirmEvery(ctx, n, v, st, wait, time.Second)
}

func confirmEvery(ctx context.Context, n network, v *vault, st *state, wait, poll time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	for {
		done, err := n.confirmed(ctx, st.Pending)
		if err != nil {
			return err
		}
		if done {
			batch := st.Pending
			st.Next = slices.Clone(batch.Nonces)
			for i := range st.Next {
				st.Next[i]++
			}
			st.Pending = nil
			if err = v.save(st); err != nil {
				return err
			}
			event("included", map[string]any{"tx": idsOf(batch), "els": 2})
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(poll):
		}
	}
}

func execute(ctx context.Context, args []string) error {
	if len(args) < 1 || !slices.Contains([]string{"init", "check", "send", "resume"}, args[0]) {
		return errors.New("usage: p0-sender {init|check|send|resume} -dir PATH -password-file PATH [options]; use COMMAND -h for details")
	}
	action := args[0]
	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	dir := fs.String("dir", "", "private wallet directory")
	pass := fs.String("password-file", "", "0600 password file outside wallet directory")
	pkg := fs.String("package", "", "pinned Ethereum.LeanPq n.nupkg")
	count := fs.Int("wallets", 16, "init: new wallet count (1..16)")
	input := fs.String("import", "", "init: private JSON array of address/seed pairs")
	balance := fs.String("balance", "1000000000000000000", "init: decimal wei per wallet")
	manifestFile := fs.String("manifest", "", "operator release/manifest.json")
	digest := fs.String("manifest-sha256", "", "independently approved manifest digest")
	plan := fs.String("plan", "", "tenant plan.json")
	tenant := fs.String("tenant", "alpha", "tenant name in plan")
	primary := fs.String("rpc", "http://127.0.0.1:8545", "submission EL")
	peer := fs.String("peer", "http://127.0.0.1:8546", "second EL")
	small := fs.Bool("allow-small-cpu", false, "opt into the RC3 local prover for fewer than 16 wallets")
	feeString := fs.String("max-fee", "1000000000", "per-transaction total fee budget in wei")
	batches := fs.Int("batches", 1, "send: number of wrappers (0 until interrupted)")
	interval := fs.Duration("interval", 8*time.Second, "send: minimum interval between submissions (target cadence with -slot-paced)")
	timeout := fs.Duration("timeout", 90*time.Second, "timeout for each proof or receipt wait")
	paced := fs.Bool("slot-paced", false, "send: prepare one successor for the 8s RC3 paired-Builder schedule")
	retry := fs.Bool("rebroadcast", false, "resume: explicitly resubmit identical bytes if all transactions are absent")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || *dir == "" || *pass == "" || *timeout <= 0 || *batches < 0 || *interval <= 0 || *retry && action != "resume" || *input != "" && action != "init" {
		return errors.New("invalid options; specify -dir and -password-file")
	}
	if *paced && (action != "send" || *interval != 8*time.Second) {
		return errors.New("-slot-paced requires send -interval 8s")
	}
	if action != "resume" && *pkg == "" {
		return errors.New("supply -package")
	}
	fee, ok := new(big.Int).SetString(*feeString, 10)
	if !ok || fee.Sign() <= 0 || fee.BitLen() > 256 {
		return errors.New("invalid maximum fee")
	}
	if action == "init" {
		st, raw, err := provision(ctx, *pkg, *input, *count, *balance)
		if err != nil {
			return err
		}
		v, _, err := openVault(*dir, *pass, true)
		if err != nil {
			return err
		}
		defer v.lock.Close()
		if err = v.save(st); err != nil {
			return err
		}
		path := filepath.Join(*dir, "funding.json")
		if err = os.WriteFile(path, append(raw, '\n'), 0600); err != nil {
			return err
		}
		event("initialized", map[string]any{"wallets": len(st.Wallets), "funding": path})
		return nil
	}
	v, st, err := openVault(*dir, *pass, false)
	if err != nil {
		return err
	}
	defer v.lock.Close()
	genesis, err := manifest(*manifestFile, *digest)
	if err != nil {
		return err
	}
	if st.Manifest != "" && st.Manifest != *digest {
		return errors.New("wallet already bound to a different release")
	}
	n, err := nodes(*primary, *peer)
	if err != nil {
		return err
	}
	if err = n.check(ctx, genesis); err != nil {
		return err
	}
	if action == "resume" {
		if st.Pending == nil {
			return errors.New("no pending submission")
		}
		event("pending", map[string]any{"tx": idsOf(st.Pending)})
		if *retry {
			if err = n.rebroadcast(ctx, st); err != nil {
				return err
			}
		}
		return confirm(ctx, n, v, st, *timeout)
	}
	if st.Pending != nil {
		return errors.New("unresolved submission: use resume before sending again")
	}
	mode := "cuda"
	if len(st.Wallets) < 16 {
		if !*small {
			return errors.New("RC3 needs 16 distinct wallets for GPU proving; use -allow-small-cpu explicitly for smaller batches")
		}
		mode = "small-cpu"
	}
	cfg, err := route(*plan, *tenant, *pkg, genesis)
	if err != nil {
		return err
	}
	runner, err := dep.NewPublicRunner(cfg)
	if err != nil {
		return err
	}
	defer runner.Close()
	if *paced {
		return sendPaced(ctx, n, v, st, runner, *pkg, *digest, genesis, fee, *timeout, *batches, cfg.Session, *manifestFile)
	}
	if st.Staged != nil && action == "send" {
		return errors.New("existing staged wrapper: continue with -slot-paced")
	}
	var last time.Time
	for i := 0; *batches == 0 || i < *batches; i++ {
		if !last.IsZero() {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Until(last.Add(*interval))):
			}
			if err = n.check(ctx, genesis); err != nil {
				return err
			}
		}
		txs, nonces, err := n.prepare(ctx, st, fee)
		if err != nil {
			return err
		}
		if action == "check" {
			event("ready", map[string]any{"wallets": len(txs), "nonces": nonces, "genesis": genesis, "route": mode, "session": cfg.Session})
			return nil
		}
		started := time.Now()
		job, cancel := context.WithTimeout(ctx, *timeout)
		wire, ids, err := prove(job, runner, *pkg, st.Wallets, txs)
		cancel()
		if err != nil {
			return err
		}
		elapsed := time.Since(started)
		// Recheck after potentially slow signing/proving, before the durable intent.
		if err = n.check(ctx, genesis); err != nil {
			return err
		}
		_, fresh, err := n.prepare(ctx, st, fee)
		if err != nil {
			return err
		}
		if !slices.Equal(nonces, fresh) {
			return errors.New("nonce changed while proving; nothing submitted")
		}
		st.Manifest = *digest
		st.Pending = &submission{IDs: ids, Nonces: nonces, Wire: wire}
		if err = v.save(st); err != nil {
			return err
		}
		event("prepared", map[string]any{"mode": 1, "route": mode, "session": cfg.Session, "tx": idsOf(st.Pending), "nonces": nonces, "wire_bytes": len(wire), "sha256": fmt.Sprintf("%x", sha256.Sum256(wire)), "sign_and_prove_ms": elapsed.Milliseconds()})
		last = time.Now()
		if err = n[0].submit(ctx, st.Pending); err != nil {
			return fmt.Errorf("pending, use resume: %w", err)
		}
		event("accepted", map[string]any{"count": len(ids)})
		if err = confirm(ctx, n, v, st, *timeout); err != nil {
			return fmt.Errorf("pending, use resume: %w", err)
		}
	}
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := execute(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
