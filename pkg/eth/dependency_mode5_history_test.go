package eth

import (
	"bytes"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/p2p"
	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

func TestMode5SelectsProofHistoryTransportWithoutPrivateIdentityFlag(t *testing.T) {
	hash := types.Hash{31: 1}
	proof := []byte("public synthetic history wire; crypto is qualified separately")
	chain := &proofChain8288{mockBlockchain: newMockBlockchain(), proofs: map[types.Hash][]byte{hash: proof}}
	h := NewHandler(chain, newMockTxPool(), 1)
	for _, protocol := range h.Protocols() {
		if protocol.Name == "eth" && protocol.Version > ETH72 {
			t.Fatal("implicit proof profile activation")
		}
	}
	h.EnableDependency8288BlockProtocol(true)
	if h.pq8288Enabled || !h.dependencyProofsEnabled() || h.Protocols()[0].Version != ETH74 {
		t.Fatal("mode5 history inherited private identity activation")
	}
	a, b := p2p.MsgPipe()
	defer a.Close()
	defer b.Close()
	peer := NewEthPeer(p2p.NewPeer("mode5-history", "127.0.0.1:1", nil), a)
	peer.Peer().SetVersion(ETH74)
	if err := h.HandleMsg(peer, proofMessage8288(t, GetDependencyProofsMsg, getDependencyProofsPacket{RequestID: 1, Hashes: []types.Hash{hash}})); err != nil {
		t.Fatal(err)
	}
	msg, err := b.ReadMsg()
	if err != nil {
		t.Fatal(err)
	}
	var response dependencyProofsPacket
	if err = gethrlp.DecodeBytes(msg.Payload, &response); err != nil || len(response.Proofs) != 1 || !bytes.Equal(response.Proofs[0], proof) {
		t.Fatal("mode5 proof bytes were unavailable or reinterpreted", err)
	}
	h.EnableDependency8288BlockProtocol(false)
	if h.dependencyProofsEnabled() {
		t.Fatal("mode5 capability remained active")
	}
	h.EnablePQ8288Protocol(true)
	if !h.dependencyProofsEnabled() {
		t.Fatal("historical private transport was lost")
	}
}
