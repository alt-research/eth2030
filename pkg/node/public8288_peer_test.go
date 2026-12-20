package node

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/p2p"
	"github.com/eth2030/eth2030/txpool"
	"github.com/ethereum/go-ethereum/rlp"
)

func TestPublic8288ProofCorrelation(t *testing.T) {
	h := types.Hash{1}
	w := &proofWaiter{h, make(chan publicProof, 1)}
	p := &publicPeer{pending: map[uint64]*proofWaiter{1: w}}
	valid := publicRequest{1, h}
	for _, r := range []publicProof{
		{publicRequest{2, h}, true, nil},
		{publicRequest{1, types.Hash{2}}, true, nil},
		{valid, false, []byte{1}},
		{valid, true, make([]byte, types.PQ8288MaxProofBytes+1)},
	} {
		if p.deliver(r) == nil || len(w.reply) != 0 {
			t.Fatal("malformed response accepted")
		}
	}
	r := publicProof{valid, true, []byte{}}
	if p.deliver(r) != nil || p.deliver(r) == nil || !(<-w.reply).Available {
		t.Fatal("repeated or lost empty proof")
	}
	if (&publicNetwork{}).protocol().Name != "p0dep" {
		t.Fatal("private capability reused")
	}
}

func TestPublic8288HandshakeIsolatesGenesisAndProver(t *testing.T) {
	cfg := makeTestConfig(t)
	node := newTestNode(t, &cfg)
	m := &publicNetwork{node: node, peers: make(map[string]*publicPeer)}
	for name, alter := range map[string]func(*mode5Status){
		"network": func(s *mode5Status) { s.Network++ },
		"genesis": func(s *mode5Status) { s.Genesis[0] ^= 1 },
		"legacy":  func(s *mode5Status) { s.Profile = dep.Profile },
		"sdk":     func(s *mode5Status) { s.SDK = dep.LeanVMRevision },
		"v7":      func(s *mode5Status) { s.ProofProtocol = 7 },
		"guest":   func(s *mode5Status) { s.VK[1] ^= 1 },
	} {
		t.Run(name, func(t *testing.T) {
			status := mode5Status{cfg.NetworkID, node.blockchain.Genesis().Hash(), dep.PublicProfile, dep.PublicSDK, 6, types.HexToHash(dep.PublicVK)}
			alter(&status)
			raw, err := rlp.EncodeToBytes(status)
			if err != nil {
				t.Fatal(err)
			}
			reader := &mode5QueuedReader{input: []p2p.Msg{{Code: 0, Size: uint32(len(raw)), Payload: raw}}}
			if err = m.run("other", reader); err == nil || !strings.Contains(err.Error(), "handshake mismatch") || len(m.peers) != 0 {
				t.Fatal(err)
			}
		})
	}
}

func TestPublic8288MissingAndEmptyHistory(t *testing.T) {
	for _, available := range []bool{false, true} {
		a, b := p2p.MsgPipe()
		p := &publicPeer{mode5Peer: &mode5Peer{transport: a}, pending: make(map[uint64]*proofWaiter)}
		m := &publicNetwork{peers: map[string]*publicPeer{"a": p}}
		hash := types.Hash{2}
		fail := make(chan error, 1)
		go func() {
			msg, err := b.ReadMsg()
			if err != nil {
				fail <- err
				return
			}
			var req publicRequest
			if err = rlp.DecodeBytes(msg.Payload, &req); err != nil {
				fail <- err
				return
			}
			fail <- p.deliver(publicProof{req, available, nil})
		}()
		if _, err := m.fetch(t.Context(), "b", hash); err == nil {
			t.Fatal("unnegotiated peer")
		}
		proof, err := m.fetch(t.Context(), "a", hash)
		if e := <-fail; e != nil {
			t.Fatal(e)
		}
		if available != (err == nil) || available != (proof != nil) || len(p.pending) != 0 {
			t.Fatal("missing/empty", err, proof)
		}
		a.Close()
		b.Close()
	}
}

func TestPublic8288PeerAdmissionHeadRace(t *testing.T) {
	stale := errors.Join(txpool.ErrDependencyAdmission, txpool.ErrDependencyHeadChanged)
	for _, tc := range []struct {
		first, second, want error
		cancel              bool
		calls               int
	}{
		{stale, nil, nil, false, 2},
		{stale, stale, stale, false, 2},
		{stale, dep.ErrRejected, dep.ErrRejected, false, 2},
		{stale, nil, context.Canceled, true, 1},
		{txpool.ErrDependencyAdmission, nil, txpool.ErrDependencyAdmission, false, 1},
		{dep.ErrUnavailable, nil, dep.ErrUnavailable, false, 1},
		{nil, nil, nil, false, 1},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		sealed := new(dep.VerifiedWrapper)
		calls := 0
		v, err := publicPeerAdmission(ctx, func() (*dep.VerifiedWrapper, error) {
			calls++
			if tc.cancel {
				cancel()
			}
			e := tc.first
			if calls > 1 {
				e = tc.second
			}
			if e != nil {
				return nil, e
			}
			return sealed, nil
		})
		cancel()
		if !errors.Is(err, tc.want) || calls != tc.calls || (v == sealed) != (tc.want == nil) {
			t.Fatalf("%+v got calls=%d err=%v", tc, calls, err)
		}
	}
}

func TestPublicInboxScheduledBurst(t *testing.T) {
	for _, c := range []struct {
		scheduled   bool
		size, limit int
	}{
		{false, 170000, 4}, {true, 170000, 4 * dep.PublicWrapperBytes / 170000}, {true, 4096, 64}, {true, dep.PublicWrapperBytes, 4},
	} {
		q := newPublicInbox(c.scheduled)
		wire := make([]byte, c.size)
		for i := 0; i < c.limit; i++ {
			if !q.offer(wire) {
				t.Fatalf("early cutoff at %d for %+v", i, c)
			}
		}
		if q.offer(wire) || q.queued.Load() != int64(c.limit*c.size) {
			t.Fatalf("unbounded or leaked reservation %+v", c)
		}
		raw := <-q.messages
		q.queued.Add(-int64(len(raw)))
		if !q.offer(wire) {
			t.Fatalf("failed to recover %+v", c)
		}
	}
}

func TestPublicScheduledPruneWhileDraining(t *testing.T) {
	a, b, c := types.Hash{1}, types.Hash{2}, types.Hash{3}
	now := time.Unix(1000, 0)
	r := &scheduledRelay{delivered: map[types.Hash]bool{a: true, b: true}}
	live := func(ids ...types.Hash) map[*dep.VerifiedWrapper][]types.Hash {
		return map[*dep.VerifiedWrapper][]types.Hash{nil: ids}
	}
	r.advance(now, live(a, b))
	r.advance(now, live(b))
	if !r.deferPrune(now, []types.Hash{b}) || r.deferPrune(now, []types.Hash{b, c}) {
		t.Fatal("did not distinguish unseen subset")
	}
	next := &scheduledRelay{delivered: map[types.Hash]bool{}}
	next.advance(now, live(a, b))
	next.advance(now, live(b))
	if next.deferPrune(now, []types.Hash{b}) {
		t.Fatal("new peer missed initial subset")
	}
	r.advance(now.Add(time.Second), live(a, b))
	if r.deferPrune(now.Add(time.Second), []types.Hash{a}) {
		t.Fatal("skipped reorg")
	}
	if r.deferPrune(now.Add(30*time.Second), []types.Hash{b}) {
		t.Fatal("stalled peer never retried")
	}
}

func TestPublic8288PairedPeerRevalidation(t *testing.T) {
	nonce := errors.Join(txpool.ErrDependencyAdmission, txpool.ErrFramePublicNonce)
	stale := errors.Join(txpool.ErrDependencyAdmission, txpool.ErrDependencyHeadChanged)
	journal := errors.Join(txpool.ErrDependencyAdmission, dep.ErrUnavailable)
	for _, tc := range []struct {
		first, second, third, want error
		calls                      int
	}{
		{stale, nonce, nil, nil, 3},
		{nonce, nil, nil, nil, 2},
		{dep.ErrBusy, nil, nil, nil, 2},
		{dep.ErrUnavailable, dep.ErrBusy, nil, nil, 3},
		{nonce, nonce, nonce, nonce, 3},
		{journal, nil, nil, journal, 1},
		{dep.ErrRejected, nil, nil, dep.ErrRejected, 1},
		{txpool.ErrDependencyAdmission, nil, nil, txpool.ErrDependencyAdmission, 1},
		{dep.ErrBusy, dep.ErrRejected, nil, dep.ErrRejected, 2},
	} {
		calls := 0
		sealed := new(dep.VerifiedWrapper)
		v, err := pairedPeerAdmission(t.Context(), func() (*dep.VerifiedWrapper, error) {
			e := []error{tc.first, tc.second, tc.third}[calls]
			calls++
			if e != nil {
				return nil, e
			}
			return sealed, nil
		})
		if calls != tc.calls || !errors.Is(err, tc.want) || (v == sealed) != (tc.want == nil) {
			t.Fatalf("%+v calls=%d err=%v", tc, calls, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	calls := 0
	_, err := pairedPeerAdmission(ctx, func() (*dep.VerifiedWrapper, error) {
		calls++
		cancel()
		return nil, dep.ErrBusy
	})
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatal(calls, err)
	}
}
