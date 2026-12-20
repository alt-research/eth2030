package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"slices"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

const groupSize = 16

// A long replay can stream 32 inventories without increasing live pool limits.
const maxUsers = 32768

// Preserve the P4 offline JSON allowance per leaf, including base64,
// group IDs and public keys. The P0 wire limit still applies per wrapper.
const manifestLimit = (maxUsers / groupSize) * (360 << 10)

func userCandidate(key []byte, index int) (*types.Transaction, error) {
	if len(key) != 36 || bytes.Equal(key, make([]byte, 36)) || index < 0 || index >= maxUsers {
		return nil, fmt.Errorf("invalid user %d", index)
	}
	var row types.PublicDependency
	row[18], row[19], row[20], row[21] = 0x81, 0xa3, 36, 32
	copy(row[22:], key)
	return types.NewPublic8288Transaction(&types.FrameProof12714{
		Sender: types.HexToAddress(fmt.Sprintf("0x%040x", 0xa0000000+index)), ChainID: big.NewInt(8288002),
		Frames: []types.Frame8141{
			{Mode: 5, Data: row[:], Limits: types.FrameGasLimits{Execution: types.DependencyExecutionGas8288}},
			{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}}},
		Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
}

// The signer sorts by public key, independently of the wrapper's tx hash order.
func users(keys []byte) ([]*types.Transaction, error) {
	n := len(keys) / 36
	if n < groupSize || n > maxUsers || n&(n-1) != 0 || n*36 != len(keys) {
		return nil, fmt.Errorf("expected 16..32768 keys, power of two")
	}
	txs := make([]*types.Transaction, n)
	for i := range txs {
		k := keys[i*36:][:36]
		if i > 0 && bytes.Compare(keys[(i-1)*36:][:36], k) >= 0 {
			return nil, fmt.Errorf("duplicate or unordered user %d", i)
		}
		tx, err := userCandidate(k, i)
		if err != nil {
			return nil, err
		}
		txs[i] = tx
	}
	return txs, nil
}

func hashes(in io.Reader, out io.Writer) error {
	keys, err := io.ReadAll(io.LimitReader(in, maxUsers*36+1))
	if err != nil {
		return err
	}
	txs, err := users(keys)
	if err != nil {
		return err
	}
	for _, tx := range txs {
		h := tx.SigningHash()
		if _, err := out.Write(h[:]); err != nil {
			return err
		}
	}
	return nil
}

// Reconstruct each Mode 1 wire object independently of the supplied manifest.
// EL admission and the finalized-block audit perform the native proof checks.
func checkGroups(in io.Reader) error {
	var manifest struct {
		Keys   []byte
		Groups []struct {
			IDs     []types.Hash
			Wrapper []byte
		}
	}
	if err := json.NewDecoder(io.LimitReader(in, manifestLimit)).Decode(&manifest); err != nil {
		return err
	}
	txs, err := users(manifest.Keys)
	if err != nil || len(manifest.Groups)*groupSize != len(txs) {
		return fmt.Errorf("group count or keys")
	}
	for i, group := range manifest.Groups {
		batch := txs[i*groupSize:][:groupSize]
		var wire struct {
			Txs     rlp.RawValue
			Mode    uint8
			Content struct {
				Deps  rlp.RawValue
				Proof []byte
			}
		}
		if len(group.Wrapper) > dep.PublicWrapperBytes || rlp.DecodeBytes(group.Wrapper, &wire) != nil || wire.Mode != 1 || len(wire.Content.Proof) == 0 {
			return fmt.Errorf("expected Mode 1 group %d", i)
		}
		expected, err := dep.EncodePublicWrapper(batch, nil, wire.Content.Proof)
		if err != nil || !bytes.Equal(group.Wrapper, expected) {
			return fmt.Errorf("group %d user mismatch", i)
		}
		ids := make([]types.Hash, groupSize)
		for j, tx := range batch {
			ids[j] = tx.Hash()
		}
		slices.SortFunc(ids, func(a, b types.Hash) int { return bytes.Compare(a[:], b[:]) })
		if !slices.Equal(ids, group.IDs) {
			return fmt.Errorf("group %d ID mismatch", i)
		}
	}
	return nil
}
