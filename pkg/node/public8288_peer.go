package node

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/p2p"
	"github.com/eth2030/eth2030/txpool"
	"github.com/ethereum/go-ethereum/rlp"
)

// Experimental p0dep/1: status, complete Wrapper, getProof, proof.
// Never puts hash references, sidecar IDs or unverified claims on the wire.
type publicNetwork struct {
	node  *Node
	mu    sync.Mutex
	peers map[string]*publicPeer
}
type publicPeer struct {
	*mode5Peer // shared serialized, deadline-bounded transport writer only
	done       <-chan struct{}
	mu         sync.Mutex
	seq        uint64
	pending    map[uint64]*proofWaiter
	// Single admission worker feeds the relay. Avoid echoing accepted input.
	received chan []types.Hash
}

// A burst of compact Mode 1 groups can outpace journal persistence. Keep
// the original byte ceiling and never block proof responses behind admission.
type publicInbox struct {
	messages chan []byte
	queued   atomic.Int64
}

func newPublicInbox(scheduled bool) *publicInbox {
	count := 4
	if scheduled {
		count = 64
	}
	return &publicInbox{messages: make(chan []byte, count)}
}

func (q *publicInbox) offer(raw []byte) bool {
	size := int64(len(raw))
	if q.queued.Add(size) <= 4*dep.PublicWrapperBytes {
		select {
		case q.messages <- raw:
			return true
		default:
		}
	}
	q.queued.Add(-size)
	return false
}

type proofWaiter struct {
	hash  types.Hash
	reply chan publicProof
}
type publicRequest struct {
	ID   uint64
	Hash types.Hash
}
type publicProof struct {
	Request   publicRequest
	Available bool
	Proof     []byte
}

func (m *publicNetwork) protocol() p2p.Protocol {
	return p2p.Protocol{Name: "p0dep", Version: 1, Length: 4, Run: func(peer *p2p.Peer, t p2p.Transport) error { return m.run(peer.ID(), t) }}
}
func (m *publicNetwork) fetch(ctx context.Context, id string, hash types.Hash) ([]byte, error) {
	m.mu.Lock()
	p := m.peers[id]
	m.mu.Unlock()
	if p == nil {
		return nil, errors.New("missing p0dep/1 peer")
	}
	p.mu.Lock()
	if len(p.pending) >= 8 {
		p.mu.Unlock()
		return nil, dep.ErrBusy
	}
	p.seq++
	req := publicRequest{p.seq, hash}
	w := &proofWaiter{hash, make(chan publicProof, 1)}
	p.pending[req.ID] = w
	p.mu.Unlock()
	defer func() { p.mu.Lock(); delete(p.pending, req.ID); p.mu.Unlock() }()
	if err := p.write(ctx, 2, req); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-p.done:
		return nil, dep.ErrUnavailable
	case r := <-w.reply:
		if !r.Available {
			return nil, dep.ErrUnavailable
		}
		return append([]byte{}, r.Proof...), nil
	}
}
func (p *publicPeer) deliver(r publicProof) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	w := p.pending[r.Request.ID]
	if len(r.Proof) > types.PQ8288MaxProofBytes || !r.Available && len(r.Proof) != 0 || w == nil || w.hash != r.Request.Hash {
		return errors.New("invalid or unsolicited p0dep proof")
	}
	delete(p.pending, r.Request.ID)
	w.reply <- r
	return nil
}

func (m *publicNetwork) run(id string, t p2p.Transport) error {
	ctx, cancel := context.WithCancel(m.node.lifecycleCtx)
	defer cancel()
	defer t.Close()
	p := &publicPeer{mode5Peer: &mode5Peer{transport: t}, done: ctx.Done(), received: make(chan []types.Hash, 4), pending: make(map[uint64]*proofWaiter)}
	status := mode5Status{m.node.config.NetworkID, m.node.blockchain.Genesis().Hash(), dep.PublicProfile, dep.PublicSDK, 6, types.HexToHash(dep.PublicVK)}
	timer := time.AfterFunc(mode5PeerTimeout, func() { _ = t.Close() })
	defer timer.Stop()
	sent := make(chan error, 1)
	go func() { sent <- p.write(ctx, 0, status) }()
	msg, err := t.ReadMsg()
	if err != nil {
		return err
	}
	var remote mode5Status
	if msg.Code != 0 || len(msg.Payload) > 1024 || rlp.DecodeBytes(msg.Payload, &remote) != nil || remote != status {
		return errors.New("p0dep handshake mismatch")
	}
	if err = <-sent; err != nil {
		return err
	}
	timer.Stop()
	m.mu.Lock()
	if m.peers[id] != nil || len(m.peers) >= 8 {
		m.mu.Unlock()
		return errors.New("p0dep duplicate or peer limit")
	}
	m.peers[id] = p
	m.mu.Unlock()
	defer func() { m.mu.Lock(); delete(m.peers, id); m.mu.Unlock() }()
	slog.Info("p0dep/1 connected", "peer", id)
	// Never block historical sync on a prover job or pool verification.
	incoming := newPublicInbox(m.node.dependency8288Runner.ScheduledPublic())
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); m.relay(ctx, p); _ = t.Close() }()
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case raw := <-incoming.messages:
				incoming.queued.Add(-int64(len(raw)))
				admission := publicPeerAdmission
				if m.node.dependency8288Runner.PairedPublic() {
					admission = pairedPeerAdmission
				}
				v, e := admission(ctx, func() (*dep.VerifiedWrapper, error) {
					return m.node.txPool.AdmitPeerDependencyWrapper(ctx, raw, m.node.dependency8288Runner)
				})
				if e == nil {
					select {
					case p.received <- v.IDs():
					case <-ctx.Done():
						return
					}
					slog.Info("p0dep wrapper admitted", "transactions", v.IDs())
					continue
				}
				if errors.Is(e, txpool.ErrDependencyAdmission) || errors.Is(e, dep.ErrBusy) || errors.Is(e, dep.ErrUnavailable) {
					continue
				}
				slog.Warn("p0dep rejected wrapper", "error", e)
				_ = t.Close()
				return
			}
		}
	}()
	defer func() { cancel(); _ = t.Close(); wg.Wait() }()
	for {
		msg, err = t.ReadMsg()
		if err != nil {
			return err
		}
		switch msg.Code {
		case 1:
			if len(msg.Payload) > dep.PublicWrapperBytes+8 {
				return errors.New("oversized p0dep packet")
			}
			var raw []byte
			if rlp.DecodeBytes(msg.Payload, &raw) != nil || len(raw) == 0 || len(raw) > dep.PublicWrapperBytes {
				return errors.New("invalid p0dep wrapper")
			}
			if !incoming.offer(raw) {
				slog.Warn("p0dep admission backlog", "queued", len(incoming.messages), "bytes", incoming.queued.Load())
				return dep.ErrBusy
			}
		case 2:
			var req publicRequest
			if len(msg.Payload) > 64 || rlp.DecodeBytes(msg.Payload, &req) != nil || req.ID == 0 {
				return errors.New("bad p0dep proof request")
			}
			proof, ok, e := m.node.blockchain.DependencyProof8288(req.Hash)
			if e != nil {
				return e
			}
			if e = p.write(ctx, 3, publicProof{req, ok, proof}); e != nil {
				return e
			}
		case 3:
			var r publicProof
			if len(msg.Payload) > types.PQ8288MaxProofBytes+128 || rlp.DecodeBytes(msg.Payload, &r) != nil {
				return errors.New("bad p0dep proof response")
			}
			if err = p.deliver(r); err != nil {
				return err
			}
		default:
			return errors.New("unknown p0dep message")
		}
	}
}

// The sender suppresses duplicate announcements for 30 seconds. If a head
// change invalidated the admission snapshot before installation, recheck the
// original wire once against fresh rules and state. Never reuse the old seal.
func publicPeerAdmission(ctx context.Context, admit func() (*dep.VerifiedWrapper, error)) (*dep.VerifiedWrapper, error) {
	v, err := admit()
	if !errors.Is(err, txpool.ErrDependencyHeadChanged) {
		return v, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	return admit()
}

// Admission is serialized on this connection. The sender cannot tell that
// a transient local refusal occurred and suppresses duplicates for 30 s.
// Keep one raw message and re-verify it on the same worker, without reusing
// the seal, looping on invalid proofs or replaying a journal error.
func pairedPeerAdmission(ctx context.Context, admit func() (*dep.VerifiedWrapper, error)) (*dep.VerifiedWrapper, error) {
	started := time.Now()
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		v, err := admit()
		if err == nil {
			return v, nil
		}
		stateRace := errors.Is(err, txpool.ErrDependencyHeadChanged) || errors.Is(err, txpool.ErrFramePublicNonce)
		busy := !errors.Is(err, txpool.ErrDependencyAdmission) && (errors.Is(err, dep.ErrBusy) || errors.Is(err, dep.ErrUnavailable))
		if !stateRace && !busy || errors.Is(err, dep.ErrRejected) {
			return nil, err
		}
		delay := 50 * time.Millisecond
		if attempt == 0 && errors.Is(err, txpool.ErrDependencyHeadChanged) {
			delay = 0
		}
		if attempt >= 2 || time.Since(started)+delay >= 750*time.Millisecond {
			slog.Warn("p0dep admission retry exhausted", "attempts", attempt+1, "error", err)
			return nil, err
		}
		slog.Info("p0dep retrying admission", "attempt", attempt+1, "error", err)
		if delay > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}
	}
}

// scheduledRelay tracks only IDs sent to or received from this connection.
// While the advertised backlog drains, an expiring announcement must not
// start a second GPU job just to re-send a smaller subset to the same peer.
// Forget removed IDs immediately (including for a later reorg). New peers
// always start empty. A stalled backlog resumes retries after 30 seconds.
type scheduledRelay struct {
	delivered map[types.Hash]bool
	pending   int
	retry     time.Time
}

func (r *scheduledRelay) advance(now time.Time, groups map[*dep.VerifiedWrapper][]types.Hash) {
	live := make(map[types.Hash]bool)
	for _, ids := range groups {
		for _, id := range ids {
			live[id] = true
		}
	}
	if len(live) < r.pending {
		r.retry = now.Add(30 * time.Second)
	}
	r.pending = len(live)
	for id := range r.delivered {
		if !live[id] {
			delete(r.delivered, id)
		}
	}
}

func (r *scheduledRelay) deferPrune(now time.Time, ids []types.Hash) bool {
	if !now.Before(r.retry) {
		return false
	}
	for _, id := range ids {
		if !r.delivered[id] {
			return false
		}
	}
	return true
}

// Replay the live pool on connection and after journal restore. An original
// aggregate may cover already mined transactions. Prove the exact subset
// outside the pool lock before sending it to another peer.
func (m *publicNetwork) relay(ctx context.Context, p *publicPeer) {
	// A P1 lookahead starts 1.35s into a four-second slot. Pace the
	// existing single-wrapper relay without bursting into the peer inbox.
	interval := 250 * time.Millisecond
	var history *scheduledRelay
	if m.node.dependency8288Runner.ScheduledPublic() {
		history = &scheduledRelay{delivered: make(map[types.Hash]bool)}
		interval = 100 * time.Millisecond
	}
	stream := m.node.dependency8288Runner.StreamingPublic()
	if stream {
		// One message per tick, retaining the receiver's byte and queue limits.
		interval = 50 * time.Millisecond
	}
	tick := time.NewTicker(interval)
	defer tick.Stop()
	known := map[types.Hash]time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case ids := <-p.received:
			for _, id := range ids {
				known[id] = time.Now().Add(30 * time.Second)
				if history != nil {
					history.delivered[id] = true
				}
			}
		case now := <-tick.C:
			for id, until := range known {
				if now.After(until) {
					delete(known, id)
				}
			}
			groups := m.node.txPool.PublicRelayGroups()
			if history != nil {
				history.advance(now, groups)
			}
			var order []*dep.VerifiedWrapper
			if stream {
				order = m.node.txPool.PublicRelayOrder(groups)
			} else {
				for origin := range groups {
					order = append(order, origin)
				}
			}
			for _, origin := range order {
				ids := groups[origin]
				send := false
				for _, id := range ids {
					if !now.Before(known[id]) {
						send = true
						break
					}
				}
				if !send {
					continue
				}
				partial := len(ids) != len(origin.IDs())
				if partial && history != nil && history.deferPrune(now, ids) {
					continue
				}
				raw, err := origin.CompleteWire()
				if partial {
					selected, e := origin.Select(ids)
					if e != nil {
						continue
					}
					txs, e := selected.Transactions()
					if e != nil {
						continue
					}
					ext := m.node.blockchain.Config().FrameExtensions(m.node.blockchain.CurrentBlock().Time())
					proof, e := m.node.dependency8288Runner.AggregatePublic(ctx, txs, ext, []*dep.VerifiedWrapper{origin})
					if e != nil {
						continue
					}
					raw, err = dep.EncodePublicWrapper(txs, nil, proof)
				}
				if err != nil {
					continue
				}
				if p.write(ctx, 1, raw) != nil {
					return
				}
				for _, id := range ids {
					known[id] = now.Add(30 * time.Second)
					if history != nil {
						history.delivered[id] = true
					}
				}
				break
			}
		}
	}
}
