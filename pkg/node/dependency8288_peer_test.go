package node

import (
	"context"
	"errors"
	"io"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/p2p"
	"github.com/ethereum/go-ethereum/rlp"
)

// Wire-state fault injection only. The native-tagged Node campaign exercises
// actual SDK proofs and negotiated RLPx, including missing-reference recovery.
type mode5WireFault struct{}

func (mode5WireFault) Verify(context.Context, []byte, []dependency8288.Claim) error     { return nil }
func (mode5WireFault) VerifyHeader(context.Context, []byte, types.Hash) error           { return nil }
func (mode5WireFault) VerifyDirect(context.Context, dependency8288.Claim, []byte) error { return nil }
func (mode5WireFault) Prove(context.Context, []dependency8288.Artifact, []dependency8288.Signature, []dependency8288.Claim) (dependency8288.Artifact, error) {
	return dependency8288.Artifact{}, dependency8288.ErrUnavailable
}

type mode5WriteRecorder struct {
	messages []p2p.Msg
	failure  error
}

func (*mode5WriteRecorder) ReadMsg() (p2p.Msg, error) { return p2p.Msg{}, io.EOF }
func (r *mode5WriteRecorder) WriteMsg(msg p2p.Msg) error {
	r.messages = append(r.messages, msg)
	return r.failure
}
func (*mode5WriteRecorder) Close() error { return nil }

type mode5QueuedReader struct {
	mode5WriteRecorder
	input []p2p.Msg
}

func (r *mode5QueuedReader) ReadMsg() (p2p.Msg, error) {
	if len(r.input) == 0 {
		return p2p.Msg{}, io.EOF
	}
	message := r.input[0]
	r.input = r.input[1:]
	return message, nil
}

func TestMode5QueuedReferencesKeepCorrelatedRecoveryAlive(t *testing.T) {
	// Exercise wire/admission state only. The existing native RLPx campaign
	// independently requires real proof verification and full-wrapper recovery.
	cfg := makeTestConfig(t)
	node := newTestNode(t, &cfg)
	network := &mode5Network{node: node, peers: make(map[string]*mode5Peer)}
	round := wireRound(t, 1)
	wrapper, err := dependency8288.DecodeWrapper(round.raw)
	if err != nil {
		t.Fatal(err)
	}
	id := round.verified.IDs()[0]
	wrapper.Transactions[0] = append([]byte(nil), id[:]...)
	wire, err := dependency8288.EncodeWrapper(wrapper)
	if err != nil {
		t.Fatal(err)
	}
	status, err := rlp.EncodeToBytes(network.status())
	if err != nil {
		t.Fatal(err)
	}
	packet, err := rlp.EncodeToBytes(mode5Packet{ID: round.id, Raw: wire})
	if err != nil {
		t.Fatal(err)
	}
	reader := &mode5QueuedReader{input: []p2p.Msg{{Code: 0, Size: uint32(len(status)), Payload: status}}}
	// A slow verifier can leave several correctly paced announcements queued
	// in the transport. Reading them together must not cancel pending recovery.
	for range 32 {
		reader.input = append(reader.input, p2p.Msg{Code: 1, Size: uint32(len(packet)), Payload: packet})
	}
	if err := network.runPeer("queued-references", reader); !errors.Is(err, io.EOF) {
		t.Fatal("queued announcements disconnected the recovering peer", err)
	}
	requests := 0
	for _, message := range reader.messages {
		if message.Code == 2 {
			requests++
		}
	}
	if requests != 1 || node.txPool.Count() != 0 {
		t.Fatal("pending recovery was amplified or unauthenticated material was admitted", requests)
	}
}

func wireRound(t *testing.T, count int) *mode5Round {
	t.Helper()
	_, cfg, sender := mode5GenesisJSON(t)
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash{31: 1}, VerificationKeyHash: types.Hash{31: 2}}
	w := dependency8288.Wrapper{Mode: 1, Dependencies: []types.FrameDependency8288{dep}, Proof: []byte{1}}
	for i := 0; i < count; i++ {
		tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: big.NewInt(1337), Sender: sender, NonceSeq: uint64(i), Frames: []types.Frame8141{{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}}}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1)}})
		cfg.BindProofTransaction(tx, 0)
		wire, err := tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		w.Transactions = append(w.Transactions, wire)
	}
	raw, err := dependency8288.EncodeWrapper(w)
	if err != nil {
		t.Fatal(err)
	}
	v, err := dependency8288.VerifyWrapper(t.Context(), raw, cfg.FrameExtensions(0), nil, mode5WireFault{})
	if err != nil {
		t.Fatal(err)
	}
	return &mode5Round{crypto.Keccak256Hash(raw), v, raw}
}

func TestMode5PeerKnownOnlyAfterSuccessfulSendAndBoundedReferences(t *testing.T) {
	round := wireRound(t, 40)
	recorder := &mode5WriteRecorder{failure: errors.New("send failed")}
	peer := &mode5Peer{transport: recorder, known: make(map[types.Hash]bool), served: make(map[types.Hash]bool)}
	if err := peer.sendRound(t.Context(), round); err == nil || len(peer.known) != 0 || len(peer.sent) != 0 {
		t.Fatal("failed send granted peer knowledge")
	}
	recorder.failure = nil
	if err := peer.sendRound(t.Context(), round); err != nil {
		t.Fatal(err)
	}
	if len(peer.known) != 40 || len(peer.sent) != 1 {
		t.Fatal("successful send lost bounded round state")
	}
	if err := peer.sendRound(t.Context(), round); err != nil {
		t.Fatal(err)
	}
	var packet mode5Packet
	if err := rlp.DecodeBytes(recorder.messages[len(recorder.messages)-1].Payload, &packet); err != nil {
		t.Fatal(err)
	}
	wrapper, err := dependency8288.DecodeWrapper(packet.Raw)
	if err != nil {
		t.Fatal(err)
	}
	refs := 0
	for _, wire := range wrapper.Transactions {
		if len(wire) == 32 {
			refs++
		}
	}
	if refs != dependency8288.MaxWrapperReferences || len(wrapper.Transactions) != 40 || packet.ID != round.id {
		t.Fatal("known state emitted an over-budget or partial active wrapper")
	}
	for _, n := range []int{39, 38, 37} {
		if err := peer.sendRound(t.Context(), wireRound(t, n)); err != nil {
			t.Fatal(err)
		}
	}
	if len(peer.sent) != 2 || len(peer.known) != 37 {
		t.Fatal("peer retained unbounded old rounds or stale IDs")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := peer.sendRound(ctx, round); err == nil || len(peer.known) != 37 {
		t.Fatal("canceled send granted knowledge")
	}
}

func TestMode5OutboundQueueCoalescesWithoutBlockingPublisher(t *testing.T) {
	peer := &mode5Peer{rounds: make(chan *mode5Round, 1)}
	for i := 0; i < 1000; i++ {
		enqueueMode5(peer, &mode5Round{id: types.Hash{30: byte(i >> 8), 31: byte(i)}})
	}
	if len(peer.rounds) != 1 {
		t.Fatal("unbounded outbound round queue")
	}
	if latest := <-peer.rounds; latest.id != (types.Hash{30: 3, 31: 231}) {
		t.Fatal("coalescing did not preserve latest active set")
	}
}
