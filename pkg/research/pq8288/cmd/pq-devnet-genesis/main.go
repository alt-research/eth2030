// pq-devnet-genesis prepares public fresh private PQ/8288 genesis inputs and a
// genuinely PQ-signed transaction for the independent-process acceptance run.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

type options struct {
	output, keys string
	genesisTime  uint64
}

func main() {
	var o options
	flag.StringVar(&o.output, "out", "", "new output directory")
	flag.StringVar(&o.keys, "keys-public", "", "public.json from fresh pq-genesis-keys")
	flag.Uint64Var(&o.genesisTime, "genesis-time", uint64(time.Now().Unix()+180), "CL genesis Unix timestamp")
	flag.Parse()
	err := errors.New("require --out, --keys-public and a positive genesis time")
	if o.output != "" && o.keys != "" && o.genesisTime > 0 && flag.NArg() == 0 {
		err = generate(o)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
