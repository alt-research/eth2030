// Generate a local-only complete wrapper from the P0 public test corpus.
// The approving test wallet is funded only on a disposable devnet.
package main

import (
	"context"
	"fmt"
	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) == 8 && (os.Args[1] == "direct" || os.Args[1] == "recursive") {
		if err := direct(context.Background(), os.Args[2:], os.Args[1] == "recursive"); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 6 && os.Args[1] == "groups-p4" {
		n, err := strconv.Atoi(os.Args[5])
		if err != nil {
			panic(err)
		}
		if err := pairedGroups(context.Background(), os.Stdin, os.Stdout, os.Args[2], [2]string{os.Args[3], os.Args[4]}, n); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 4 && os.Args[1] == "cold-p2" || len(os.Args) == 5 && os.Args[1] == "cold-pair-p2" {
		if err := coldComparison(context.Background(), os.Stdin, os.Stdout, os.Args[2], os.Args[3:]); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "check-groups" {
		if err := checkGroups(os.Stdin); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 5 && (os.Args[1] == "sweep" || os.Args[1] == "sweep-p1" || os.Args[1] == "groups-p2") {
		n, err := strconv.Atoi(os.Args[4])
		if err != nil {
			panic(err)
		}
		if err := sweep(context.Background(), os.Stdin, os.Stdout, os.Args[2], os.Args[3], n, os.Args[1] == "sweep-p1", os.Args[1] == "groups-p2"); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "users" {
		if err := hashes(os.Stdin, os.Stdout); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "verify" {
		if err := verify(os.Stdin, os.Stdout, os.Args[2]); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "signed" {
		count, err := strconv.ParseUint(os.Args[2], 10, 32)
		if err != nil {
			panic(err)
		}
		if err := stream(os.Stdin, os.Stdout, count); err != nil {
			panic(err)
		}
		return
	}
	nonce, e := strconv.ParseUint(os.Args[1], 10, 64)
	if e != nil {
		panic(e)
	}
	records, e := os.ReadFile("research/public8288/fixtures/records.bin")
	if e != nil || len(records) != 16*5718 {
		panic("P0 records")
	}
	var rows []byte
	var sigs [][]byte
	for len(records) > 0 {
		addr := types.HexToAddress("0x81a3")
		rows = append(rows, addr[:]...)
		rows = append(rows, 36, 32)
		rows = append(rows, records[:68]...)
		sigs = append(sigs, records[72:5718])
		records = records[5718:]
	}
	tx, e := types.NewPublic8288Transaction(&types.FrameProof12714{Nonce: nonce, Sender: types.HexToAddress("0x82880002"), ChainID: big.NewInt(8288002), Frames: []types.Frame8141{
		{Mode: 5, Data: rows, Limits: types.FrameGasLimits{Execution: 48000}},
		{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
	}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
	if e != nil {
		panic(e)
	}
	var proof []byte
	if nonce%2 != 0 {
		proof, e = os.ReadFile("research/public8288/fixtures/v6.proof")
		if e != nil {
			panic(e)
		}
		sigs = nil
	}
	raw, e := dep.EncodePublicWrapper([]*types.Transaction{tx}, sigs, proof)
	if e != nil {
		panic(e)
	}
	fmt.Printf("0x%x", raw)
}
