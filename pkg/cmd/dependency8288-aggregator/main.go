// dependency8288-aggregator provides independent SDK0.22 bounded public-input proof generation. Each EL
// independently verifies the returned proof with its own hash-pinned worker.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

var commit = "unknown"

func run(ctx context.Context, args []string, output, diagnostic io.Writer) error {
	health := len(args) > 0 && args[0] == "health"
	if health {
		args = args[1:]
	}
	flags := flag.NewFlagSet("dependency8288-aggregator", flag.ContinueOnError)
	flags.SetOutput(diagnostic)
	listen := flags.String("listen", "127.0.0.1:8390", "private proof service listen address")
	worker := flags.String("worker", "", "native worker executable")
	transport := flags.String("worker-transport", "serve-one", "serve-one (retained default) or framed-v1 (bounded warm worker sessions)")
	digest := flags.String("worker-sha256", "", "worker's actual SHA256 build receipt")
	tokenFile := flags.String("token-file", "", "private file containing 32 hex-encoded authentication bytes")
	jobs := flags.Int("jobs", 2, "maximum concurrent admitted public jobs (1..16)")
	endpoint := flags.String("url", "http://127.0.0.1:8390", "service endpoint for the health subcommand")
	version := flags.Bool("version", false, "show source and SDK identity")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected aggregation service arguments")
	}
	if *version {
		_, err := fmt.Fprintf(output, "dependency8288-aggregator source=%s sdk=%s protocol=%d proof_protocol=%d profile=%s\n", commit, dependency8288.LeanVMRevision, dependency8288.ProtocolVersion, dependency8288.ProofProtocol, dependency8288.Profile)
		return err
	}
	if *transport != "serve-one" && *transport != "framed-v1" {
		return errors.New("worker transport must be serve-one or framed-v1")
	}
	token, err := dependency8288.ReadProverTokenFile(*tokenFile)
	if err != nil {
		return err
	}
	if health {
		client, err := dependency8288.NewRemoteProver(*endpoint, token, *digest)
		if err != nil {
			return err
		}
		defer client.Close()
		check, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		status, err := client.Status(check)
		if err != nil {
			return err
		}
		return json.NewEncoder(output).Encode(status)
	}
	constructor := dependency8288.NewRunner
	if *transport == "framed-v1" {
		constructor = dependency8288.NewPersistentRunner
	}
	runner, err := constructor(*worker, *digest, [32]byte(types.HexToHash(dependency8288.VerificationKeyHex)), *jobs)
	if err != nil {
		return err
	}
	defer runner.Close()
	ready, cancel := context.WithTimeout(ctx, 30*time.Second)
	err = runner.Ready(ready)
	cancel()
	if err != nil {
		return fmt.Errorf("native aggregation service startup: %w", err)
	}
	handler, err := dependency8288.NewProverService(runner, token, *jobs)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	defer listener.Close()
	slog.SetDefault(slog.New(slog.NewJSONHandler(output, nil)))
	slog.Info("native aggregation worker configured", "transport", runner.WorkerTransport(), "jobs", *jobs)
	serving, stopServing := context.WithCancel(ctx)
	defer stopServing()
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 2 * time.Minute, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8 << 10,
		BaseContext: func(net.Listener) context.Context { return serving },
	}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		<-serving.Done()
		runner.Close()
		shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
		}
	}()
	_, _ = fmt.Fprintf(output, "aggregation service listening=%s source=%s sdk=%s workers=%d\n", listener.Addr(), commit, dependency8288.LeanVMRevision, *jobs)
	err = server.Serve(listener)
	stopServing()
	<-finished
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "aggregation service:", err)
		os.Exit(1)
	}
}
