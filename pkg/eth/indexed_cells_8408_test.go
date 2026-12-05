package eth

import (
	"bytes"
	"crypto/sha256"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto/bls"
	"github.com/eth2030/eth2030/p2p"
	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

func TestIndexedCellsCanonicalTableAndPrivateCapabilities(t *testing.T) {
	a, b := types.CellMask{0: 1}, types.CellMask{0: 2}
	hashes := []types.Hash{{31: 1}, {31: 2}, {31: 3}}
	if err := canonicalMaskTable(hashes, []types.CellMask{a, b}, []byte{0, 1, 0}, false); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		hashes []types.Hash
		masks  []types.CellMask
		ids    []byte
	}{
		{nil, nil, nil}, {hashes, []types.CellMask{a, b}, []byte{0, 1}},
		{hashes, []types.CellMask{a, b}, []byte{1, 0, 1}},
		{hashes, []types.CellMask{a, b}, []byte{0, 2, 1}},
		{hashes, []types.CellMask{a, b}, []byte{0, 0, 0}},
		{hashes, []types.CellMask{a, a}, []byte{0, 1, 0}},
		{[]types.Hash{hashes[0], hashes[0]}, []types.CellMask{a, b}, []byte{0, 1}},
		{make([]types.Hash, 65), []types.CellMask{a}, make([]byte, 65)},
	} {
		if canonicalMaskTable(tc.hashes, tc.masks, tc.ids, false) == nil {
			t.Fatal("invalid indexed table accepted")
		}
	}
	if canonicalMaskTable(nil, nil, nil, true) != nil {
		t.Fatal("empty indexed response rejected")
	}
	h := NewHandler(newMockBlockchain(), newMockTxPool(), 1)
	if len(h.Protocols()) != 5 {
		t.Fatal("old capability inventory changed")
	}
	h.EnablePQ8288Protocol(true)
	protocols := h.Protocols()
	if protocols[0].Version != 74 || protocols[0].Length != 24 || protocols[1].Version != 73 || protocols[1].Length != 22 {
		t.Fatal("private protocol inheritance/length wrong")
	}
}

func TestIndexedCellRequestPreservesResponseFormAndEarlierWire(t *testing.T) {
	h := NewHandler(newMockBlockchain(), newMockTxPool(), 1)
	a, b := p2p.MsgPipe()
	defer a.Close()
	defer b.Close()
	ep := NewEthPeer(p2p.NewPeer("indexed", "127.0.0.1:1", nil), a)
	request := indexedGetCells{RequestID: 1, Hashes: []types.Hash{{31: 1}, {31: 2}}, Masks: []types.CellMask{{0: 1}, {0: 2}}, MaskIDs: []byte{0, 1}}
	message := proofMessage8288(t, GetCellsMsg, request)
	ep.Peer().SetVersion(ETH72)
	if h.HandleMsg(ep, message) == nil {
		t.Fatal("indexed request accepted on eth/72")
	}
	ep.Peer().SetVersion(ETH73)
	if err := h.HandleMsg(ep, message); err != nil {
		t.Fatal(err)
	}
	response, err := b.ReadMsg()
	if err != nil {
		t.Fatal(err)
	}
	var got indexedCells
	if gethrlp.DecodeBytes(response.Payload, &got) != nil || got.RequestID != 1 || len(got.Hashes) != 0 || len(got.Masks) != 0 || len(got.MaskIDs) != 0 || len(got.Cells) != 0 {
		t.Fatal("empty indexed response form changed")
	}
	if canonicalMaskTable(got.Hashes, got.Masks, got.MaskIDs, true) != nil {
		t.Fatal("noncanonical response")
	}
	// We schedule shared requests, so an indexed response must never satisfy one.
	if h.HandleMsg(ep, proofMessage8288(t, CellsMsg, got)) == nil {
		t.Fatal("indexed response to shared/unsolicited request accepted")
	}
}

func TestIndexedCellServingReindexesPartialReplyAndPreservesRealKZGOrder(t *testing.T) {
	backend := bls.DefaultKZGBackend()
	blob := make([]byte, 131072)
	blob[31] = 9
	commitment, err := backend.BlobToCommitment(blob)
	if err != nil {
		t.Fatal(err)
	}
	cells, proofs, err := backend.ComputeCellsAndProofs(blob)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(commitment[:])
	hash[0] = 1
	tx := types.NewTransaction(&types.BlobTx{ChainID: big.NewInt(1), Gas: 100000, GasFeeCap: big.NewInt(1), GasTipCap: new(big.Int), BlobFeeCap: big.NewInt(1), Value: new(big.Int), V: new(big.Int), R: new(big.Int), S: new(big.Int), BlobHashes: []types.Hash{types.Hash(hash)}})
	side := &types.BlobSidecarData{Version: 1, Blobs: [][]byte{blob}, Commitments: [][]byte{commitment[:]}}
	for _, proof := range proofs {
		side.Proofs = append(side.Proofs, bytes.Clone(proof[:]))
	}
	tx.SetBlobSidecar(side)
	pool := newMockTxPool()
	if err := pool.AddRemote(tx); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(newMockBlockchain(), pool, 1)
	a, b := p2p.MsgPipe()
	defer a.Close()
	defer b.Close()
	ep := NewEthPeer(p2p.NewPeer("indexed-real-cells", "127.0.0.1:1", nil), a)
	ep.Peer().SetVersion(ETH74)
	mask := types.CellMask{0: 0b1010}
	request := indexedGetCells{RequestID: 9, Hashes: []types.Hash{{31: 0xff}, tx.Hash()}, Masks: []types.CellMask{{0: 1}, mask}, MaskIDs: []byte{0, 1}}
	if err := h.HandleMsg(ep, proofMessage8288(t, GetCellsMsg, request)); err != nil {
		t.Fatal(err)
	}
	message, err := b.ReadMsg()
	if err != nil {
		t.Fatal(err)
	}
	var response indexedCells
	if err := gethrlp.DecodeBytes(message.Payload, &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Hashes) != 1 || response.Hashes[0] != tx.Hash() || len(response.Masks) != 1 || response.Masks[0] != mask || !bytes.Equal(response.MaskIDs, []byte{0}) || len(response.Cells) != 1 || len(response.Cells[0]) != 2 {
		t.Fatal("truncated indexed response retained the request's stale mask IDs")
	}
	for position, index := range []uint64{1, 3} {
		cell := response.Cells[0][position]
		if !bytes.Equal(cell, cells[index][:]) {
			t.Fatal("cell ordering changed")
		}
		valid, err := backend.VerifyCellProof(commitment[:], cell, proofs[index][:], index)
		if err != nil || !valid {
			t.Fatal("actual indexed cell failed production KZG verification", err)
		}
	}
}
