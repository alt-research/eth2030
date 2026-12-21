package eth

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/p2p"
	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

const GetDependencyProofsMsg = 0x16
const DependencyProofsMsg = 0x17
const maxDependencyProofRequests = 32
const dependencyProofResponseSoftLimit = 2 << 20

type getDependencyProofsPacket struct {
	RequestID uint64
	Hashes    []types.Hash
}
type dependencyProofsPacket struct {
	RequestID uint64
	Proofs    [][]byte
}
type dependencyProofSource interface {
	DependencyProof8288(types.Hash) ([]byte, bool, error)
}

// EnablePQ8288Protocol is selected once by the explicit private genesis profile.
// Older nodes retain their existing capability inventory and eth/72 wire forms.
func (h *Handler) EnablePQ8288Protocol(enabled bool) { h.pq8288Enabled = enabled }

// Only the generic proof-history transport is shared. Genesis status and the
// chain configuration select identity/verification; mode5 wrappers use dep5/1
// and remain forbidden on raw ETH transaction paths. These private wire
// versions are not an upstream EIP-assigned capability.
func (h *Handler) EnableDependency8288BlockProtocol(enabled bool) { h.mode5ProofTransport = enabled }
func (h *Handler) dependencyProofsEnabled() bool                  { return h.pq8288Enabled || h.mode5ProofTransport }

func decodeDependencyProofsMessage(msg p2p.Msg, response bool, out any) error {
	fields, err := boundedRLPList(msg.Payload, 2)
	if err != nil || len(fields) != 2 {
		return fmt.Errorf("dependency proof packet arity")
	}
	items, err := boundedRLPList(fields[1], maxDependencyProofRequests)
	if err != nil {
		return err
	}
	for _, item := range items {
		data, rest, err := gethrlp.SplitString(item)
		if err != nil || len(rest) != 0 {
			return fmt.Errorf("dependency proof entry is not a byte string")
		}
		if response {
			if len(data) > types.PQ8288MaxProofBytes {
				return fmt.Errorf("dependency proof exceeds bound")
			}
		} else if len(data) != 32 {
			return fmt.Errorf("dependency proof request hash width")
		}
	}
	return gethrlp.DecodeBytes(msg.Payload, out)
}
func (h *Handler) handleGetDependencyProofs(ep *EthPeer, msg p2p.Msg) error {
	if !h.dependencyProofsEnabled() || ep.Peer().Version() < ETH74 {
		return fmt.Errorf("dependency proofs require private eth/74")
	}
	var request getDependencyProofsPacket
	if err := decodeDependencyProofsMessage(msg, false, &request); err != nil {
		return err
	}
	response := dependencyProofsPacket{RequestID: request.RequestID, Proofs: [][]byte{}}
	ep.requestMu.Lock()
	if time.Since(ep.proofWindow) >= time.Second {
		ep.proofWindow = time.Now()
		ep.proofRequestCount = 0
	}
	admitted := ep.proofRequestCount < 4
	ep.proofRequestCount++
	ep.requestMu.Unlock()
	if !admitted {
		return ep.sendMessage(DependencyProofsMsg, &response)
	}
	source, ok := h.chain.(dependencyProofSource)
	total := 0
	for _, hash := range request.Hashes {
		proof := []byte{}
		if ok {
			retained, available, err := source.DependencyProof8288(hash)
			if err != nil {
				slog.Warn("local dependency proof retrieval unavailable", "err", err)
			} else if available {
				proof = retained
			}
		}
		if len(proof) > types.PQ8288MaxProofBytes {
			slog.Warn("local dependency proof exceeds bound")
			proof = []byte{}
		}
		encodedSize := len(proof) + 9
		if len(response.Proofs) > 0 && total+encodedSize > dependencyProofResponseSoftLimit {
			break
		}
		response.Proofs = append(response.Proofs, proof)
		total += encodedSize
	}
	return ep.sendMessage(DependencyProofsMsg, &response)
}

func (h *Handler) handleDependencyProofs(ep *EthPeer, msg p2p.Msg) error {
	if !h.dependencyProofsEnabled() || ep.Peer().Version() < ETH74 {
		return fmt.Errorf("dependency proofs require private eth/74")
	}
	var response dependencyProofsPacket
	if err := decodeDependencyProofsMessage(msg, true, &response); err != nil {
		return err
	}
	key := syncRequestKey{ep, response.RequestID}
	h.syncMu.Lock()
	request := h.syncRequests[key]
	if request == nil || request.code != DependencyProofsMsg || request.proofDelivered || len(request.proofHeaders) == 0 {
		h.syncMu.Unlock()
		return fmt.Errorf("unsolicited or repeated dependency proof response")
	}
	request.proofDelivered = true
	headers := request.proofHeaders
	h.syncMu.Unlock()
	fail := func(err error) error {
		h.deliverSyncResponse(ep, response.RequestID, DependencyProofsMsg, syncResponse{err: err})
		return err
	}
	if len(response.Proofs) > len(headers) {
		return fail(fmt.Errorf("dependency proof response exceeds requested prefix"))
	}
	proofs := make([][]byte, len(response.Proofs))
	for i, proof := range response.Proofs {
		header := headers[i]
		if header == nil || header.DependencyProofHash == nil {
			if len(proof) != 0 {
				return fail(fmt.Errorf("proof for preactivation header"))
			}
			continue
		}
		expected := *header.DependencyProofHash
		if len(proof) == 0 && expected != crypto.Keccak256Hash(nil) {
			continue
		} // unavailable, not invalid
		if crypto.Keccak256Hash(proof) != expected {
			return fail(fmt.Errorf("dependency proof does not match requested header"))
		}
		proofs[i] = append([]byte{}, proof...)
	}
	// No proof is delivered or persisted if any response entry was invalid.
	h.deliverSyncResponse(ep, response.RequestID, DependencyProofsMsg, syncResponse{dependencyProofs: proofs})
	return nil
}

// PublicProofFetch is installed at startup only for P0. It does not enable
// private ETH/73-74 messages or change the normal ETH offset table.
type PublicProofFetch func(context.Context, string, types.Hash) ([]byte, error)

func (h *Handler) SetPublicProofFetch(fetch PublicProofFetch) { h.publicProofFetch = fetch }

func (h *Handler) fetchPeerDependencyProof(ctx context.Context, ep *EthPeer, header *types.Header) ([]byte, error) {
	if h.publicProofFetch != nil {
		proof, err := h.publicProofFetch(ctx, ep.Peer().ID(), header.Hash())
		if err != nil {
			return nil, err
		}
		if proof == nil || len(proof) > types.PQ8288MaxProofBytes || header.DependencyProofHash == nil || crypto.Keccak256Hash(proof) != *header.DependencyProofHash {
			return nil, fmt.Errorf("P0 proof unavailable or commitment mismatch")
		}
		return proof, nil
	}
	if !h.dependencyProofsEnabled() || ep.Peer().Version() < ETH74 {
		return nil, fmt.Errorf("no private eth/74 proof capability")
	}
	release, err := ep.acquireProofFetch(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	response, err := h.syncRequest(ctx, ep, GetDependencyProofsMsg, func(id uint64) any {
		return &getDependencyProofsPacket{RequestID: id, Hashes: []types.Hash{header.Hash()}}
	}, header)
	if err != nil {
		return nil, err
	}
	if len(response.dependencyProofs) != 1 || response.dependencyProofs[0] == nil {
		return nil, fmt.Errorf("peer did not serve dependency proof")
	}
	return append([]byte{}, response.dependencyProofs[0]...), nil
}

// The serving policy admits four requests per second. Start the next request
// only a quarter second after the preceding response, so network latency and
// concurrent ancestry walks cannot turn a legitimate download into a burst.
// Waiting neither holds requestMu nor disconnects the peer on cancellation.
func (ep *EthPeer) acquireProofFetch(ctx context.Context) (func(), error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ep.done:
		return nil, fmt.Errorf("eth: peer disconnected")
	case ep.proofFetchSlot <- struct{}{}:
	}
	unlock := func() { <-ep.proofFetchSlot }
	timer := time.NewTimer(time.Until(ep.proofFetchAfter))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		unlock()
		return nil, ctx.Err()
	case <-ep.done:
		unlock()
		return nil, fmt.Errorf("eth: peer disconnected")
	case <-timer.C:
	}
	if err := ctx.Err(); err != nil {
		unlock()
		return nil, err
	}
	select {
	case <-ep.done:
		unlock()
		return nil, fmt.Errorf("eth: peer disconnected")
	default:
	}
	return func() {
		ep.proofFetchAfter = time.Now().Add(time.Second / 4)
		unlock()
	}, nil
}
