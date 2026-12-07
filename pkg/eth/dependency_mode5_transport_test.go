package eth

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/p2p"
	"github.com/eth2030/eth2030/rlp"
)

func TestMode5CannotEscapeThroughRawTransactionChannels(t *testing.T) {
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash{31: 1}, VerificationKeyHash: types.Hash{31: 2}}
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: big.NewInt(1), Frames: []types.Frame8141{{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}}})
	if !tx.HasDependencyFrames8288() {
		t.Fatal("typed mode5 transaction was not identified")
	}
	if _, err := encodeTransactions([]*types.Transaction{tx}); err == nil {
		t.Fatal("raw encode detached proof")
	}
	if _, err := encodePooledTransactions([]*types.Transaction{tx}); err == nil {
		t.Fatal("pooled encode detached proof")
	}
	wire, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := rlp.EncodeToBytes(wire)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = decodeTransactions(p2p.Msg{Payload: rlp.WrapList(wrapped)}); err == nil {
		t.Fatal("raw decode admitted mode5 transaction")
	}
	h := NewHandler(newMockBlockchain(), newMockTxPool(), 1)
	for _, version := range []uint32{ETH68, ETH72, ETH74} {
		peer := p2p.NewPeer("mode5", "127.0.0.1:1", nil)
		peer.SetVersion(version)
		transport := new(announcementRecorder)
		if err := h.sendRelayAnnouncement(NewEthPeer(peer, transport), []*types.Transaction{tx}); err != nil {
			t.Fatal(err)
		}
		if len(transport.messages) != 0 {
			t.Fatal("raw hash announcement detached mode5 proof")
		}
	}
}
