package eth

import (
	"bytes"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/p2p"
	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

// Synthetic public bytes qualify wire integrity, not cryptographic validity.
// The nested native integration separately qualifies actual SDK peer execution.
type proofChain8288 struct {
	*mockBlockchain
	proofs  map[types.Hash][]byte
	failure error
}

func (c *proofChain8288) DependencyProof8288(hash types.Hash) ([]byte, bool, error) {
	proof, ok := c.proofs[hash]
	return proof, ok, c.failure
}
func proofMessage8288(t *testing.T, code uint64, packet any) p2p.Msg {
	t.Helper()
	raw, err := gethrlp.EncodeToBytes(packet)
	if err != nil {
		t.Fatal(err)
	}
	return p2p.Msg{Code: code, Size: uint32(len(raw)), Payload: raw}
}

func TestPQ8288ProofResponsesAreCorrelatedBoundedAndAtomic(t *testing.T) {
	for _, name := range []string{"valid", "empty", "unavailable", "prefix", "wrong-hash", "oversize", "too-many", "wrong-peer", "wrong-id", "replay"} {
		t.Run(name, func(t *testing.T) {
			h := NewHandler(newMockBlockchain(), newMockTxPool(), 1)
			h.EnablePQ8288Protocol(true)
			a, b := p2p.MsgPipe()
			defer a.Close()
			defer b.Close()
			peer := NewEthPeer(p2p.NewPeer("proof-peer", "127.0.0.1:1", nil), a)
			peer.Peer().SetVersion(ETH74)
			proof := []byte("synthetic-wire-integrity-only")
			hash := crypto.Keccak256Hash(proof)
			if name == "empty" {
				proof = []byte{}
				hash = crypto.Keccak256Hash(nil)
			}
			header := &types.Header{Number: big.NewInt(1), DependencyProofHash: &hash}
			request := &syncRequest{code: DependencyProofsMsg, response: make(chan syncResponse, 1), proofHeaders: []*types.Header{header.Copy(), header.Copy()}}
			h.syncRequests = map[syncRequestKey]*syncRequest{{peer, 7}: request}
			response := dependencyProofsPacket{RequestID: 7, Proofs: [][]byte{proof, proof}}
			incoming := peer
			switch name {
			case "unavailable":
				response.Proofs = [][]byte{{}}
			case "prefix":
				response.Proofs = [][]byte{}
			case "wrong-hash":
				response.Proofs[1] = []byte("wrong")
			case "oversize":
				response.Proofs[1] = make([]byte, types.PQ8288MaxProofBytes+1)
			case "too-many":
				response.Proofs = append(response.Proofs, proof)
			case "wrong-peer":
				incoming = NewEthPeer(p2p.NewPeer("proof-peer", "127.0.0.1:1", nil), a)
				incoming.Peer().SetVersion(ETH74)
			case "wrong-id":
				response.RequestID++
			}
			message := proofMessage8288(t, DependencyProofsMsg, response)
			err := h.HandleMsg(incoming, message)
			switch name {
			case "valid", "empty", "replay", "unavailable", "prefix":
				if err != nil {
					t.Fatal(err)
				}
				select {
				case got := <-request.response:
					if got.err != nil {
						t.Fatal(got.err)
					}
					if name == "unavailable" {
						if len(got.dependencyProofs) != 1 || got.dependencyProofs[0] != nil {
							t.Fatal("unavailable proof became available")
						}
					} else if name == "prefix" {
						if len(got.dependencyProofs) != 0 {
							t.Fatal("missing suffix was invented")
						}
					} else {
						if len(got.dependencyProofs) != 2 || got.dependencyProofs[0] == nil || !bytes.Equal(got.dependencyProofs[0], proof) {
							t.Fatal("valid proof availability lost")
						}
					}
				default:
					t.Fatal("correlated response not delivered")
				}
				if name == "replay" && h.HandleMsg(peer, message) == nil {
					t.Fatal("proof response replay accepted")
				}
			default:
				if err == nil {
					t.Fatal("invalid/unrelated proof accepted")
				}
				select {
				case got := <-request.response:
					if got.err == nil || len(got.dependencyProofs) != 0 {
						t.Fatal("partially valid response leaked")
					}
				default:
				}
			}
		})
	}
}

func TestPQ8288ProofServingRetainsPrefixRateAndProfileLimits(t *testing.T) {
	chain := &proofChain8288{mockBlockchain: newMockBlockchain(), proofs: make(map[types.Hash][]byte)}
	hashes := []types.Hash{{31: 1}, {31: 2}, {31: 3}}
	for _, hash := range hashes {
		chain.proofs[hash] = make([]byte, (1<<20)-40)
	}
	h := NewHandler(chain, newMockTxPool(), 1)
	a, b := p2p.MsgPipe()
	defer a.Close()
	defer b.Close()
	peer := NewEthPeer(p2p.NewPeer("serve-proof", "127.0.0.1:1", nil), a)
	peer.Peer().SetVersion(ETH74)
	request := proofMessage8288(t, GetDependencyProofsMsg, getDependencyProofsPacket{RequestID: 1, Hashes: hashes})
	if h.HandleMsg(peer, request) == nil {
		t.Fatal("implicit private protocol activation")
	}
	h.EnablePQ8288Protocol(true)
	for n := 0; n < 5; n++ {
		if err := h.HandleMsg(peer, request); err != nil {
			t.Fatal(err)
		}
		response, err := b.ReadMsg()
		if err != nil {
			t.Fatal(err)
		}
		var got dependencyProofsPacket
		if response.Code != DependencyProofsMsg || gethrlp.DecodeBytes(response.Payload, &got) != nil {
			t.Fatal("wrong proof response")
		}
		if n < 4 && len(got.Proofs) != 2 {
			t.Fatal("soft response prefix violated")
		}
		if n == 4 && len(got.Proofs) != 0 {
			t.Fatal("peer serving rate not bounded")
		}
	}
	peer.proofRequestCount = 0
	chain.failure = errors.New("local disk unavailable")
	if err := h.HandleMsg(peer, request); err != nil {
		t.Fatal("local I/O failure penalized peer", err)
	}
	response, err := b.ReadMsg()
	if err != nil {
		t.Fatal(err)
	}
	var got dependencyProofsPacket
	if err := gethrlp.DecodeBytes(response.Payload, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Proofs) != 3 || len(got.Proofs[0]) != 0 {
		t.Fatal("local missing data fabricated proof")
	}
	peer.Peer().SetVersion(ETH73)
	if h.HandleMsg(peer, request) == nil {
		t.Fatal("proof message accepted on earlier protocol")
	}
	oversized := getDependencyProofsPacket{RequestID: 2, Hashes: make([]types.Hash, maxDependencyProofRequests+1)}
	peer.Peer().SetVersion(ETH74)
	if h.HandleMsg(peer, proofMessage8288(t, GetDependencyProofsMsg, oversized)) == nil {
		t.Fatal("unbounded proof request accepted")
	}
}
