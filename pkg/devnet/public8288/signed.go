package main

import (
	"bytes"
	"fmt"
	"io"
	"math/big"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// Each zero message resolves to the signing hash of this nonce. Sorting the
// distinct keys also orders the signatures in the Mode 0 wrapper.
func candidate(keys []byte, batch uint64) (*types.Transaction, error) {
	if len(keys) != 16*36 {
		return nil, fmt.Errorf("expected 16 public keys")
	}
	var rows []byte
	for i := 0; i < len(keys); i += 36 {
		key := keys[i : i+36]
		if bytes.Equal(key, make([]byte, 36)) || i > 0 && bytes.Compare(keys[i-36:i], key) >= 0 {
			return nil, fmt.Errorf("noncanonical key %d", i/36)
		}
		var row types.PublicDependency
		row[18], row[19], row[20], row[21] = 0x81, 0xa3, 36, 32
		copy(row[22:], key)
		rows = append(rows, row[:]...)
	}
	// Leave fifteen intervening slots for the previous transaction of each
	// account to propagate. Never depend on future nonce admission.
	sender := types.HexToAddress("0x82880002")
	sender[19] += byte(batch % 16)
	return types.NewPublic8288Transaction(&types.FrameProof12714{
		Nonce: batch / 16, Sender: sender, ChainID: big.NewInt(8288002), Frames: []types.Frame8141{
			{Mode: 5, Data: rows, Limits: types.FrameGasLimits{Execution: 16 * types.DependencyExecutionGas8288}},
			{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
		}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
}

// A local pipe to the devnet signer. No private keys enter the node or the service.
func stream(in io.Reader, out io.Writer, count uint64) error {
	keys := make([]byte, 16*36)
	if _, e := io.ReadFull(in, keys); e != nil {
		return e
	}
	for n := uint64(0); n < count; n++ {
		tx, e := candidate(keys, n)
		if e != nil {
			return e
		}
		h := tx.SigningHash()
		if _, e = out.Write(h[:]); e != nil {
			return e
		}
		signatures := make([][]byte, 16)
		for i := range signatures {
			signatures[i] = make([]byte, 5646)
			if _, e = io.ReadFull(in, signatures[i]); e != nil {
				return e
			}
		}
		raw, e := dep.EncodePublicWrapper([]*types.Transaction{tx}, signatures, nil)
		if e != nil {
			return e
		}
		if _, e = fmt.Fprintf(out, "%s 0x%x\n", tx.Hash().Hex(), raw); e != nil {
			return e
		}
	}
	return nil
}
