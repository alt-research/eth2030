package statesync

import (
	"bytes"
	"context"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
)

// The scheduler consumes a proof-verified SnapPeer adapter. This unit fixture
// supplies its authenticated final point values; it does not qualify a peer's
// range-proof verifier or an independent-client network.
type adoptionRebasePeer struct {
	SnapPeer
	accounts  map[types.Hash]AccountData
	codes     map[types.Hash][]byte
	requested []types.Hash
	corrupt   bool
}

func (p *adoptionRebasePeer) RequestAccountRange(req AccountRangeRequest) (*AccountRangeResponse, error) {
	if a, ok := p.accounts[req.Origin]; ok {
		return &AccountRangeResponse{Accounts: []AccountData{a}}, nil
	}
	return &AccountRangeResponse{}, nil
}
func (p *adoptionRebasePeer) RequestBytecodes(req BytecodeRequest) (*BytecodeResponse, error) {
	p.requested = append(p.requested, req.Hashes...)
	response := &BytecodeResponse{}
	for _, hash := range req.Hashes {
		code := bytes.Clone(p.codes[hash])
		if p.corrupt {
			code = append(code, 0xff)
		}
		response.Codes = append(response.Codes, BytecodeData{Hash: hash, Code: code})
	}
	return response, nil
}

func TestLatestAdoptionSnapRebaseRequiresRetainedBytecode(t *testing.T) {
	for _, name := range []string{"retained", "not-held-at-target", "corrupt-code"} {
		t.Run(name, func(t *testing.T) {
			adopter, holder, template := types.Address{19: 1}, types.Address{19: 2}, types.Address{19: 3}
			codeC := append([]byte{0x73}, template[:]...)
			codeC = append(codeC, 0xa7, 0x50, 0)
			codeD := []byte{0}
			hashC, hashD := crypto.Keccak256Hash(codeC), crypto.Keccak256Hash(codeD)
			before := state.NewMemoryStateDB()
			before.SetCode(adopter, []byte{0x60, 1, 0x50, 0})
			before.SetCode(holder, codeC)
			before.SetCode(template, codeD)
			for _, addr := range []types.Address{adopter, holder, template} {
				before.SetNonce(addr, 1)
			}
			after := before.Copy()
			after.SetCode(adopter, codeC)
			after.SetCode(holder, codeD)
			list := &bal.BlockAccessList{Entries: []bal.AccessEntry{
				{Address: adopter, AccessIndex: 1, CodeChange: &bal.CodeChange{NewCodeHash: &hashC}},
				{Address: holder, AccessIndex: 2, CodeChange: &bal.CodeChange{NewCodeHash: &hashD}},
			}}
			if name == "not-held-at-target" {
				after.SetCode(adopter, codeD)
				list.AddEntry(bal.AccessEntry{Address: adopter, AccessIndex: 2, CodeChange: &bal.CodeChange{NewCodeHash: &hashD}})
			}
			encoded, err := list.EncodeRLP()
			if err != nil {
				t.Fatal(err)
			}
			old := &types.Header{Number: big.NewInt(1), Root: before.GetRoot(), GasLimit: 10000000}
			commitment := crypto.Keccak256Hash(encoded)
			next := &types.Header{Number: big.NewInt(2), ParentHash: old.Hash(), Root: after.GetRoot(), GasLimit: 10000000, GasUsed: 100000, BlockAccessListHash: &commitment}
			snapshot, err := state.ExportStateSnapshot(before)
			if err != nil {
				t.Fatal(err)
			}
			delete(snapshot.Codes, hashC) // A range download has not fetched C yet.
			db := rawdb.NewMemoryDB()
			writer := NewSnapshotWriter(db)
			writer.snapshot = snapshot
			peer := &adoptionRebasePeer{accounts: make(map[types.Hash]AccountData), codes: map[types.Hash][]byte{hashC: codeC, hashD: codeD}, corrupt: name == "corrupt-code"}
			for _, addr := range []types.Address{adopter, holder, template} {
				key := crypto.Keccak256Hash(addr[:])
				peer.accounts[key] = AccountData{Hash: key, Address: addr, Nonce: 1, Balance: new(big.Int), Root: types.EmptyRootHash, CodeHash: after.GetCodeHash(addr)}
			}
			scheduler := NewStateSyncScheduler(writer, nil)
			if err := scheduler.SetPivot(old); err != nil {
				t.Fatal(err)
			}
			scheduler.runContext = context.Background()
			pending := true
			if err := scheduler.SetPivotResolver(func(context.Context, *types.Header) (*PivotUpdate, error) {
				if !pending {
					return nil, nil
				}
				pending = false
				return &PivotUpdate{Common: old, Header: next, Forward: []BALStep{{Header: next, Encoded: encoded}}, Peer: peer}, nil
			}); err != nil {
				t.Fatal(err)
			}
			if err := scheduler.updatePivot(); err != nil {
				t.Fatal(err)
			}
			if name != "not-held-at-target" {
				if err := writer.Finalize(next.Root); err == nil {
					t.Fatal("published complete state with missing adopted bytecode")
				}
				if _, err := state.LoadStateSnapshot(db, next.Root); err == nil {
					t.Fatal("missing-code state was durable")
				}
			}
			err = scheduler.runCodeDownload(peer)
			if name == "corrupt-code" {
				if err == nil || writer.Finalize(next.Root) == nil {
					t.Fatal("corrupt adopted code satisfied state completion")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if name == "not-held-at-target" {
				if len(peer.requested) != 0 {
					t.Fatal("fetched an adopted hash not held at the target", peer.requested)
				}
			} else if len(peer.requested) != 1 || peer.requested[0] != hashC || !bytes.Equal(writer.snapshot.Codes[hashC], codeC) {
				t.Fatal("missing adopted bytecode was not fetched by exact hash", peer.requested)
			}
			if err := writer.Finalize(next.Root); err != nil {
				t.Fatal(err)
			}
			loaded, err := state.LoadStateSnapshot(db, next.Root)
			if err != nil || loaded.Root() != next.Root {
				t.Fatal("completed adopted state did not survive readback", err)
			}
		})
	}
}
