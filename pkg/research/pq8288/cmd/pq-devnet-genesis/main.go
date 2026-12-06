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
	transactions uint64
	eligibleExit bool
	wallets      uint64
}

func main() {
	var o options
	flag.StringVar(&o.output, "out", "", "new output directory")
	flag.StringVar(&o.keys, "keys-public", "", "public.json from fresh pq-genesis-keys")
	flag.Uint64Var(&o.genesisTime, "genesis-time", uint64(time.Now().Unix()+180), "CL genesis Unix timestamp")
	flag.Uint64Var(&o.transactions, "transactions", 1, "pre-sign 1 to 256 consecutive stateless PQ wallet transactions")
	flag.BoolVar(&o.eligibleExit, "eligible-exit-workload", false, "add one exit-only genesis validator and put its single-use exit in the last workload transaction")
	flag.Uint64Var(&o.wallets, "wallets", 1, "independent stateless PQ wallets (1 to 16); each wallet's nonces remain consecutive")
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
