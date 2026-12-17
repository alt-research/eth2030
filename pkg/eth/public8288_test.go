package eth

import (
	"context"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/p2p"
	"math/big"
	"testing"
)

func TestPublic8288ProofCapabilityIsolation(t *testing.T) {
	h := NewHandler(newMockBlockchain(), newMockTxPool(), 8288002)
	a, b := p2p.MsgPipe()
	defer a.Close()
	defer b.Close()
	peer := NewEthPeer(p2p.NewPeer("bound-peer", "127.0.0.1:1", nil), a)
	peer.Peer().SetVersion(ETH72)
	empty := crypto.Keccak256Hash(nil)
	header := &types.Header{Number: big.NewInt(1), DependencyProofHash: &empty}
	for _, raw := range [][]byte{nil, {}, {1}, make([]byte, types.PQ8288MaxProofBytes+1)} {
		h.SetPublicProofFetch(func(ctx context.Context, id string, hash types.Hash) ([]byte, error) {
			if id != "bound-peer" || hash != header.Hash() {
				t.Fatal(id, hash)
			}
			return raw, nil
		})
		proof, err := h.fetchPeerDependencyProof(t.Context(), peer, header)
		if (err == nil) != (raw != nil && len(raw) == 0) || err == nil && proof == nil {
			t.Fatal("bad availability", len(raw), err)
		}
	}
	for _, proto := range h.Protocols() {
		if proto.Version > ETH72 {
			t.Fatal("negotiated legacy extension", proto)
		}
	}
}
