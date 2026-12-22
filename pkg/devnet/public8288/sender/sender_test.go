package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func sample() wallet {
	return wallet{Address: types.HexToAddress("0x1234000000000000000000000000000000000001"), Public: bytes.Repeat([]byte{42}, 36), Seed: bytes.Repeat([]byte{77}, 32)}
}

func TestDurableSubmissionAndExclusiveLock(t *testing.T) {
	root := t.TempDir()
	dir, pass := filepath.Join(root, "wallets"), filepath.Join(root, "pass")
	must(t, os.WriteFile(pass, bytes.Repeat([]byte{35}, 32), 0600))
	v, st, err := openVault(dir, pass, true)
	must(t, err)
	st.Wallets = []wallet{sample()}
	st.Pending = &submission{IDs: []types.Hash{{7}}, Nonces: []uint64{5}, Wire: []byte("original wrapper")}
	must(t, v.save(st))
	if _, _, err = openVault(dir, pass, true); err == nil {
		t.Fatal("overwrote existing wallets")
	}
	if _, _, err = openVault(dir, pass, false); err == nil {
		t.Fatal("two writers acquired wallet lock")
	}
	must(t, v.lock.Close())
	file := filepath.Join(dir, "wallet.enc")
	raw, err := os.ReadFile(file)
	must(t, err)
	if bytes.Contains(raw, []byte("original wrapper")) || bytes.Contains(raw, []byte("Seed")) {
		t.Fatal("plaintext wallet")
	}
	v, loaded, err := openVault(dir, pass, false)
	must(t, err)
	if !bytes.Equal(loaded.Pending.Wire, st.Pending.Wire) || !bytes.Equal(loaded.Wallets[0].Seed, sample().Seed) || !slices.Equal(loaded.Pending.IDs, st.Pending.IDs) {
		t.Fatal("lost signed state")
	}
	must(t, v.lock.Close())
	raw[len(raw)-1] ^= 1
	must(t, os.WriteFile(file, raw, 0600))
	if _, _, err = openVault(dir, pass, false); err == nil {
		t.Fatal("accepted corrupted state")
	}
	must(t, os.Chmod(pass, 0644))
	if _, err = secret(pass); err == nil {
		t.Fatal("accepted readable password")
	}
}

func TestRouteAndManifest(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "manifest")
	genesis := types.Hash{1}
	raw := []byte(fmt.Sprintf(`{"schema":1,"network_id":8288002,"profile":"%s","gloas_fork_version":"0x82880006","profile_sha256":"fffa3553087ae2f87ca80205f4ab5b0c0ecd8ddd37fa2ae2db37ee6d3ddc94f5","cuda_service":"%s","el_genesis":"%s"}`, dep.PublicProfile, service, genesis.Hex()))
	must(t, os.WriteFile(path, raw, 0600))
	got, err := manifest(path, fmt.Sprintf("%x", sha256.Sum256(raw)))
	must(t, err)
	if got != genesis {
		t.Fatal("wrong genesis")
	}
	if _, err = manifest(path, "wrong"); err == nil {
		t.Fatal("ignored digest")
	}
	tmp, err := os.MkdirTemp("", "p0-")
	must(t, err)
	defer os.RemoveAll(tmp)
	socket := filepath.Join(tmp, "0.sock")
	ln, err := net.Listen("unix", socket)
	must(t, err)
	defer ln.Close()
	plan := fmt.Sprintf(`{"service":"%s","certificates_checked":true,"builders":{"alpha":{"el_flags":["--public8288.backend","cuda","--public8288.socket","%s","--public8288.region","%s","--public8288.generation","42","--public8288.session","pip3"]}}}`, service, socket, strings.Repeat("01", 32))
	must(t, os.WriteFile(path, []byte(plan), 0600))
	cfg, err := route(path, "alpha", "pkg", genesis)
	must(t, err)
	if cfg.Socket != socket || cfg.Scope != genesis || cfg.Region[31] != 1 || cfg.Generation != 42 || cfg.Session != "pip3" || !cfg.SingleAttemptAGG3 {
		t.Fatal("incorrect route")
	}
	for _, bad := range []string{strings.Replace(plan, "true", "false", 1), strings.Replace(plan, "cuda", "cpu", 1), strings.Replace(plan, "42", "0", 1)} {
		must(t, os.WriteFile(path, []byte(bad), 0600))
		if _, err := route(path, "alpha", "pkg", genesis); err == nil {
			t.Fatal("accepted bad route")
		}
	}
}

type stubEL struct {
	nonce                                      atomic.Uint64
	balance, code, receiptHash, canonical, ack string
	sends                                      atomic.Int32
	pending, omitTx, failed                    bool
}

func newStub() *stubEL {
	return &stubEL{balance: "0x3b9aca00", code: walletCode(sample()), canonical: types.Hash{3}.Hex(), ack: types.Hash{1}.Hex()}
}
func (el *stubEL) serve(t *testing.T) endpoint {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Method string
			Params []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
			return
		}
		var value any
		switch in.Method {
		case "eth_chainId":
			value = fmt.Sprintf("0x%x", chainID)
		case "eth_getBlockByNumber":
			hash, number := el.canonical, "0x3"
			if string(in.Params[0]) == `"0x0"` {
				hash = types.Hash{2}.Hex()
				number = "0x0"
			}
			value = map[string]any{"hash": hash, "number": number, "baseFeePerGas": "0x1"}
			if !el.omitTx && number == "0x3" {
				value.(map[string]any)["transactions"] = []string{types.Hash{1}.Hex()}
			}
		case "eth_getBalance":
			value = el.balance
		case "eth_getCode":
			value = el.code
		case "eth_getTransactionCount":
			value = fmt.Sprintf("0x%x", el.nonce.Load())
		case "eth_getTransactionByHash":
			if el.pending {
				value = map[string]any{}
			}
		case "eth_getTransactionReceipt":
			if el.receiptHash != "" {
				status := "0x1"
				if el.failed {
					status = "0x0"
				}
				value = map[string]any{"transactionHash": in.Params[0], "blockHash": el.receiptHash, "status": status, "blockNumber": "0x3"}
			}
		case "eth_sendDependencyWrapper8288":
			el.sends.Add(1)
			if len(in.Params) != 1 || string(in.Params[0]) != `"0xabcd"` {
				t.Error("wrong wrapper calldata")
			}
			value = []string{el.ack}
		default:
			t.Errorf("unexpected method %s", in.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"id": 1, "jsonrpc": "2.0", "result": value})
	}))
	t.Cleanup(s.Close)
	return endpoint(s.URL)
}

func TestNonceFeesAndWalletBinding(t *testing.T) {
	ctx := context.Background()
	a, b := newStub(), newStub()
	n := network{a.serve(t), b.serve(t)}
	must(t, n.check(ctx, types.Hash{2}))
	if n.check(ctx, types.Hash{9}) == nil {
		t.Fatal("accepted different network")
	}
	st := &state{Wallets: []wallet{sample()}}
	prep := func(fee int64) (*types.Transaction, error) {
		txs, _, err := n.prepare(ctx, st, big.NewInt(fee))
		if err != nil {
			return nil, err
		}
		return txs[0], nil
	}
	first, err := prep(1e9)
	must(t, err)
	a.nonce.Store(13)
	if _, err = prep(1e9); err == nil {
		t.Fatal("peer lag")
	}
	b.nonce.Store(13)
	next, err := prep(1e9)
	must(t, err)
	if next.Nonce() != 13 || next.SigningHash() == first.SigningHash() {
		t.Fatal("nonce did not change signing hash")
	}
	for _, fee := range []int64{1, 1e9 + 1} {
		if _, err = prep(fee); err == nil {
			t.Fatal("wrong fee budget")
		}
	}
	st.Next = []uint64{14}
	if _, err = prep(1e9); err == nil {
		t.Fatal("nonce rollback")
	}
	st.Next = nil
	b.code = "0x"
	if _, err = prep(1e9); err == nil {
		t.Fatal("wrong predeploy")
	}
}

func TestReceiptRecovery(t *testing.T) {
	ctx := context.Background()
	a, b := newStub(), newStub()
	n := network{a.serve(t), b.serve(t)}
	st := &state{Wallets: []wallet{sample()}, Pending: &submission{IDs: []types.Hash{{1}}, Nonces: []uint64{0}, Wire: []byte{0xab, 0xcd}}}
	a.ack = types.Hash{2}.Hex()
	if n[0].submit(ctx, st.Pending) == nil {
		t.Fatal("wrong acknowledgement")
	}
	a.ack = types.Hash{1}.Hex()
	b.pending = true
	if n.rebroadcast(ctx, st) == nil {
		t.Fatal("resent known transaction")
	}
	b.pending = false
	b.nonce.Store(1)
	if n.rebroadcast(ctx, st) == nil {
		t.Fatal("resent spent nonce")
	}
	b.nonce.Store(0)
	must(t, n.rebroadcast(ctx, st))
	a.receiptHash = a.canonical
	if n.rebroadcast(ctx, st) == nil {
		t.Fatal("resent partial inclusion")
	}
	if err := confirm(ctx, n, nil, st, 50*time.Millisecond); !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("missing timeout: %v", err)
	}
	if a.sends.Load() != 2 || b.sends.Load() != 0 || st.Pending == nil {
		t.Fatal("ambiguous submission retried or lost")
	}
	b.receiptHash = types.Hash{4}.Hex()
	if _, err := n.confirmed(ctx, st.Pending); err == nil {
		t.Fatal("accepted fork")
	}
	b.receiptHash = a.receiptHash
	b.canonical = types.Hash{5}.Hex()
	if _, err := n.confirmed(ctx, st.Pending); err == nil {
		t.Fatal("accepted orphan")
	}
	b.canonical = a.canonical
	b.omitTx = true
	if _, err := n.confirmed(ctx, st.Pending); err == nil {
		t.Fatal("receipt without transaction")
	}
	b.omitTx = false
	a.failed, b.failed = true, true
	if _, err := n.confirmed(ctx, st.Pending); err == nil {
		t.Fatal("failed transaction")
	}
	a.failed, b.failed = false, false
	ok, err := n.confirmed(ctx, st.Pending)
	must(t, err)
	if !ok {
		t.Fatal("not included")
	}
}

// Supply the pinned archive to run real key generation, native signature and
// aggregate verification. No GPU or live wallet is needed for the small case.
func TestNativeMode1(t *testing.T) {
	pkg := os.Getenv("P0_SENDER_NUPKG")
	if pkg == "" {
		t.Skip("set P0_SENDER_NUPKG")
	}
	ctx := context.Background()
	st, funding, err := provision(ctx, pkg, "", 2, "1000000000")
	must(t, err)
	var f map[string]map[string]string
	must(t, json.Unmarshal(funding, &f))
	if len(f) != 2 || strings.Contains(string(funding), "seed") {
		t.Fatal("unexpected funding")
	}
	var txs []*types.Transaction
	for _, w := range st.Wallets {
		if f[hexData(w.Address[:])]["public_key"] != hexData(w.Public) {
			t.Fatal("public key mismatch")
		}
		tx, err := candidate(w, 7, big.NewInt(1e9))
		must(t, err)
		txs = append(txs, tx)
	}
	runner, err := dep.NewPublicRunner(v6.Config{Package: pkg, Socket: "/unused", Backend: "cuda", Scope: [32]byte{1}, Generation: 1})
	must(t, err)
	defer runner.Close()
	wire, ids, err := prove(ctx, runner, pkg, st.Wallets, txs)
	must(t, err)
	if len(ids) != 2 || len(wire) == 0 {
		t.Fatal("empty proof")
	}
	if !matches(&submission{Wire: wire, IDs: ids, Nonces: []uint64{7, 7}}, txs, []uint64{7, 7}) {
		t.Fatal("proof IDs do not match canonical transaction IDs")
	}
	wire[len(wire)-1] ^= 1
	if _, err := dep.VerifyWrapper(ctx, wire, extensions, nil, runner); err == nil {
		t.Fatal("tampered proof")
	}
	st.Wallets[0].Seed = st.Wallets[1].Seed
	if _, err = native(ctx, pkg, st.Wallets, txs); err == nil {
		t.Fatal("accepted different signer")
	}
}

func TestImportNative(t *testing.T) {
	pkg := os.Getenv("P0_SENDER_NUPKG")
	if pkg == "" {
		t.Skip("set P0_SENDER_NUPKG")
	}
	ctx := context.Background()
	old, _, err := provision(ctx, pkg, "", 2, "10000")
	must(t, err)
	path := filepath.Join(t.TempDir(), "import.json")
	var rows []map[string]string
	for i := len(old.Wallets) - 1; i >= 0; i-- {
		w := old.Wallets[i]
		rows = append(rows, map[string]string{"address": hexData(w.Address[:]), "seed": hexData(w.Seed)})
	}
	encode := func() {
		b, err := json.Marshal(rows)
		must(t, err)
		must(t, os.WriteFile(path, b, 0600))
	}
	encode()
	st, _, err := provision(ctx, pkg, path, 0, "10000")
	must(t, err)
	for i, w := range old.Wallets {
		if !bytes.Equal(w.Public, st.Wallets[i].Public) || w.Address != st.Wallets[i].Address {
			t.Fatal("import changed public identity")
		}
	}
	rows[1]["seed"] = rows[0]["seed"]
	encode()
	if _, _, err = provision(ctx, pkg, path, 0, "10000"); err == nil {
		t.Fatal("duplicate key")
	}
}

func TestRejectForeignEndpointAndBadPackage(t *testing.T) {
	for _, test := range []string{"https://127.0.0.1:8545", "http://host:8545", "http://127.0.0.1:8546/", "http://127.0.0.1:8545/path"} {
		if _, err := nodes(test, "http://127.0.0.1:8546"); err == nil {
			t.Fatal(test)
		}
	}
	pkg := filepath.Join(t.TempDir(), "n.nupkg")
	must(t, os.WriteFile(pkg, []byte("wrong"), 0600))
	if _, _, err := provision(context.Background(), pkg, "", 1, "1"); err == nil {
		t.Fatal("unexpected native package")
	}
	if _, _, err := provision(context.Background(), pkg, "", 17, "1"); err == nil {
		t.Fatal("over 16 dependencies")
	}
	if _, err := candidate(sample(), ^uint64(0), big.NewInt(1e9)); err == nil {
		t.Fatal("nonce overflow")
	}
}

func TestThrottleRetriesOnlyReads(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) != 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":"0x1"}`)
	}))
	defer srv.Close()
	ep := endpoint(srv.URL)
	var id string
	must(t, ep.call(context.Background(), &id, "eth_chainId"))
	if id != "0x1" || calls.Load() != 2 {
		t.Fatal("read was not retried")
	}
	if err := ep.submit(context.Background(), &submission{}); !errors.Is(err, limited) || calls.Load() != 3 {
		t.Fatal("ambiguous write retried")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := ep.call(ctx, &id, "eth_chainId"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
