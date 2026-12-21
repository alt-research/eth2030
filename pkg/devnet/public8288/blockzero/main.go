// Command blockzero supplies the local EL identity for the Public8288 release ceremony.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/eth2030/eth2030/node"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: blockzero genesis.json")
		os.Exit(2)
	}
	block, err := node.Public8288GenesisBlock(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	h := block.Header()
	if err := json.NewEncoder(os.Stdout).Encode(map[string]string{
		"hash": block.Hash().Hex(), "stateRoot": h.Root.Hex(),
		"receiptsRoot": h.ReceiptHash.Hex(), "parentHash": h.ParentHash.Hex(),
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
