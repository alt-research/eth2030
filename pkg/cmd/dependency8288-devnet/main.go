// dependency8288-devnet provisions our independent native genesis and signs
// offline wallet transactions. It never joins or imports another network.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

var commit = "unknown"

func readJSON(path string, out any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 16<<20 {
		return errors.New("invalid input file or byte budget")
	}
	raw, err := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if err != nil {
		return err
	}
	if len(raw) > 16<<20 {
		return errors.New("input byte budget")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return errors.New("trailing JSON input")
	}
	return nil
}
func writeNew(path string, raw []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(raw)
	err = errors.Join(writeErr, f.Sync(), f.Close())
	if err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
func save(path string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeNew(path, append(raw, '\n'))
}
func run(ctx context.Context, args []string, output io.Writer) error {
	if len(args) == 1 && args[0] == "--version" {
		_, err := fmt.Fprintf(output, "dependency8288-devnet source=%s\n", commit)
		return err
	}
	if len(args) == 0 {
		return errors.New("expected genesis, keygen or sign")
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(output)
	input := f.String("input", "", "strict public genesis or transaction specification JSON")
	out := f.String("out", "", "new output directory/file; existing output is refused")
	genesisTime := f.Uint64("genesis-time", 0, "actual CL genesis Unix timestamp")
	signer := f.String("signer", "", "separate offline SDK022 executable; never the proving worker")
	digest := f.String("signer-sha256", "", "exact offline helper build SHA256")
	wallet := f.String("wallet", "", "existing private stateless wallet directory")
	genesis := f.String("genesis", "", "our generated EL genesis JSON")
	if err := f.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if f.NArg() != 0 || *out == "" {
		return errors.New("require --out and no positional arguments")
	}
	switch args[0] {
	case "genesis":
		if *input == "" || *genesisTime == 0 {
			return errors.New("require public --input and --genesis-time")
		}
		return generateGenesis(*input, *out, *genesisTime)
	case "keygen":
		return createWallet(ctx, *signer, *digest, *out)
	case "sign":
		if *input == "" || *wallet == "" || *genesis == "" {
			return errors.New("require --input, --wallet and --genesis")
		}
		return signTransaction(ctx, *signer, *digest, *wallet, *genesis, *input, *out)
	default:
		return errors.New("expected genesis, keygen or sign")
	}
}
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
