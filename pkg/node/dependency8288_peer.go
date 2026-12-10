package node

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/p2p"
	"github.com/eth2030/eth2030/txpool"
	"github.com/ethereum/go-ethereum/rlp"
)

// dep5/1 is an experimental capability, not an assigned Ethereum wire version.
// It must never reinterpret the private eth/73-74 proof/identity protocol.
const mode5Interval = time.Second
const mode5PeerTimeout = 5 * time.Second

type mode5Status struct {
	Network       uint64
	Genesis       types.Hash
	Profile, SDK  string
	ProofProtocol uint32
	VK            types.Hash
}
type mode5Packet struct {
	ID  types.Hash // Keccak of the independently complete wrapper, not a tx ID.
	Raw []byte
}
type mode5Round struct {
	id       types.Hash
	verified *dependency8288.VerifiedWrapper
	raw      []byte
}
type mode5Peer struct {
	transport    p2p.Transport
	writeMu      sync.Mutex
	mu           sync.Mutex
	known        map[types.Hash]bool
	sent         []*mode5Round // at most two immutable shared rounds
	served       map[types.Hash]bool
	lastRecovery time.Time
	rounds       chan *mode5Round // coalesced, never an unbounded outbound queue
}
type mode5Network struct {
	node   *Node
	mu     sync.Mutex
	peers  map[string]*mode5Peer
	round  *mode5Round
	missed uint64
}

func (n *Node) mode5Protocol() p2p.Protocol {
	return p2p.Protocol{Name: "dep5", Version: 1, Length: 4, Run: func(peer *p2p.Peer, t p2p.Transport) error {
		return n.mode5Network.runPeer(peer.ID(), t)
	}}
}
func (m *mode5Network) status() mode5Status {
	return mode5Status{m.node.config.NetworkID, m.node.blockchain.Genesis().Hash(), dependency8288.Profile,
		dependency8288.LeanVMRevision, dependency8288.ProofProtocol, types.HexToHash(dependency8288.VerificationKeyHex)}
}
func (p *mode5Peer) write(ctx context.Context, code uint64, value any) error {
	raw, err := rlp.EncodeToBytes(value)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, mode5PeerTimeout)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = p.transport.Close() })
	defer stop()
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if err = ctx.Err(); err != nil {
		return err
	}
	if err := p.transport.WriteMsg(p2p.Msg{Code: code, Size: uint32(len(raw)), Payload: raw}); err != nil {
		return err
	}
	return ctx.Err()
}
func enqueueMode5(p *mode5Peer, round *mode5Round) {
	select {
	case p.rounds <- round:
	default:
		select {
		case <-p.rounds:
		default:
		}
		select {
		case p.rounds <- round:
		default:
		}
	}
}
func (m *mode5Network) publish(round *mode5Round) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.round = round
	for _, p := range m.peers {
		enqueueMode5(p, round)
	}
	return nil
}
func (p *mode5Peer) sendRound(ctx context.Context, round *mode5Round) error {
	w, err := dependency8288.DecodeWrapper(round.raw)
	if err != nil {
		return err
	}
	p.mu.Lock()
	references := 0
	for i, id := range round.verified.IDs() {
		if p.known[id] && references < dependency8288.MaxWrapperReferences {
			w.Transactions[i] = bytes.Clone(id[:])
			references++
		}
	}
	p.mu.Unlock()
	raw, err := dependency8288.EncodeWrapper(w)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err = p.write(ctx, 1, mode5Packet{round.id, raw}); err != nil {
		return err
	}
	// Failed or canceled writes never mark transactions known. Forget IDs no
	// longer active and retain only two rounds for a correlated full retry.
	p.known = make(map[types.Hash]bool)
	for _, id := range round.verified.IDs() {
		p.known[id] = true
	}
	if len(p.sent) == 0 || p.sent[len(p.sent)-1].id != round.id {
		p.sent = append(p.sent, round)
		if len(p.sent) > 2 {
			p.sent = p.sent[len(p.sent)-2:]
		}
		for id := range p.served {
			keep := false
			for _, r := range p.sent {
				if r.id == id {
					keep = true
				}
			}
			if !keep {
				delete(p.served, id)
			}
		}
	}
	return nil
}

func (m *mode5Network) runPeer(id string, transport p2p.Transport) error {
	ctx, cancel := context.WithCancel(m.node.lifecycleCtx)
	defer cancel()
	defer transport.Close()
	p := &mode5Peer{transport: transport, known: make(map[types.Hash]bool), served: make(map[types.Hash]bool), rounds: make(chan *mode5Round, 1)}
	// Both sides write and read concurrently; a stalled handshake has a deadline.
	deadline := time.AfterFunc(mode5PeerTimeout, func() { _ = transport.Close() })
	sent := make(chan error, 1)
	go func() { sent <- p.write(ctx, 0, m.status()) }()
	msg, err := transport.ReadMsg()
	if err != nil {
		deadline.Stop()
		return err
	}
	var remote mode5Status
	if msg.Code != 0 || len(msg.Payload) > 1024 || rlp.DecodeBytes(msg.Payload, &remote) != nil || remote != m.status() {
		deadline.Stop()
		return errors.New("dep5 genesis/profile/SDK/VK handshake differs")
	}
	if err = <-sent; err != nil {
		deadline.Stop()
		return err
	}
	deadline.Stop()
	m.mu.Lock()
	if len(m.peers) >= 8 {
		m.mu.Unlock()
		return errors.New("dep5 peer proof-retention budget exceeded")
	}
	if _, duplicate := m.peers[id]; duplicate {
		m.mu.Unlock()
		return errors.New("duplicate dep5 peer")
	}
	m.peers[id] = p
	if m.round != nil {
		enqueueMode5(p, m.round)
	}
	m.mu.Unlock()
	defer func() { m.mu.Lock(); delete(m.peers, id); m.mu.Unlock() }()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case round := <-p.rounds:
				if !m.node.txPool.Dependency8288RoundCurrent(round.verified) {
					continue
				}
				if err := p.sendRound(ctx, round); err != nil {
					_ = transport.Close()
					return
				}
			}
		}
	}()
	defer func() { cancel(); _ = transport.Close(); <-done }()
	var pending types.Hash
	var pendingUntil time.Time
	var lastIncoming time.Time
	var accepted *dependency8288.VerifiedWrapper
	var acceptedID types.Hash
	for {
		msg, err = transport.ReadMsg()
		if err != nil {
			return err
		}
		if msg.Code == 0 || msg.Code > 3 || len(msg.Payload) > dependency8288.MaxWrapperBytes+128 {
			return errors.New("dep5 packet code/size")
		}
		var packet mode5Packet
		if err = rlp.DecodeBytes(msg.Payload, &packet); err != nil {
			return err
		}
		switch msg.Code {
		case 2:
			if len(packet.Raw) != 0 {
				return errors.New("dep5 recovery request has body")
			}
			p.mu.Lock()
			if !p.lastRecovery.IsZero() && time.Since(p.lastRecovery) < mode5Interval/2 {
				p.mu.Unlock()
				return errors.New("dep5 recovery request rate exceeded")
			}
			var full []byte
			for _, r := range p.sent {
				if r.id == packet.ID {
					full = r.raw
					p.served[r.id] = true
					p.lastRecovery = time.Now()
					break
				}
			}
			p.mu.Unlock()
			if len(full) == 0 {
				return errors.New("unsolicited/repeated/expired dep5 recovery request")
			}
			if err = p.write(ctx, 3, mode5Packet{packet.ID, full}); err != nil {
				return err
			}
		case 1, 3:
			if msg.Code == 3 {
				if pending == (types.Hash{}) || packet.ID != pending || time.Now().After(pendingUntil) || crypto.Keccak256Hash(packet.Raw) != pending {
					return errors.New("uncorrelated/late dep5 full recovery")
				}
				pending = types.Hash{}
			} else {
				if pending != (types.Hash{}) && time.Now().Before(pendingUntil) {
					continue
				}
				// Bound native admission per peer independently of global slots.
				// Native verification can queue correctly paced announcements in
				// the transport. Apply backpressure to work, not a disconnect based
				// on the time those queued packets are processed.
				if delay := mode5Interval/2 - time.Since(lastIncoming); delay > 0 {
					timer := time.NewTimer(delay)
					select {
					case <-ctx.Done():
						timer.Stop()
						return ctx.Err()
					case <-timer.C:
					}
				}
				lastIncoming = time.Now()
			}
			full, expandErr := m.expand(ctx, packet.Raw)
			if errors.Is(expandErr, dependency8288.ErrReferenceUnavailable) && msg.Code == 1 {
				pending, pendingUntil = packet.ID, time.Now().Add(mode5PeerTimeout)
				if err = p.write(ctx, 2, mode5Packet{ID: packet.ID}); err != nil {
					return err
				}
				continue
			}
			if expandErr != nil {
				return expandErr
			}
			if crypto.Keccak256Hash(full) != packet.ID {
				return errors.New("dep5 complete wrapper ID differs")
			}
			admitCtx, stop := context.WithTimeout(ctx, 30*time.Second)
			if accepted != nil && acceptedID == packet.ID {
				if m.node.txPool.HasDependency8288Wrapper(accepted) {
					stop()
					continue
				}
				err = m.node.txPool.AdmitVerifiedDependency8288(admitCtx, accepted)
			} else {
				var verified *dependency8288.VerifiedWrapper
				verified, err = m.node.txPool.AdmitPeerDependencyWrapper(admitCtx, full, m.node.dependency8288Runner)
				if err == nil {
					accepted, acceptedID = verified, packet.ID
				}
			}
			stop()
			if err != nil {
				if errors.Is(err, dependency8288.ErrUnavailable) || errors.Is(err, dependency8288.ErrBusy) || errors.Is(err, txpool.ErrDependencyAdmission) || errors.Is(err, txpool.ErrDependencyHeadChanged) || errors.Is(err, txpool.ErrDependencyCapacity) || (accepted != nil && acceptedID == packet.ID && !errors.Is(err, dependency8288.ErrRejected)) {
					continue
				}
				return fmt.Errorf("dep5 wrapper rejected: %w", err)
			}
		}
	}
}

func (m *mode5Network) expand(ctx context.Context, raw []byte) ([]byte, error) {
	w, err := dependency8288.DecodeWrapper(raw)
	if err != nil {
		return nil, err
	}
	for i, wire := range w.Transactions {
		if len(wire) == 32 {
			w.Transactions[i], err = m.node.txPool.ResolveDependency8288(ctx, types.BytesToHash(wire))
			if err != nil {
				return nil, err
			}
		}
	}
	return dependency8288.EncodeWrapper(w)
}

// run owns one prover job. A slow prover never accumulates work or publishes a
// stale subset: the exact live active set is checked atomically at publication.
// Missed rounds are explicit rather than claiming the one-second SLA was met.
func (m *mode5Network) run(ctx context.Context) {
	if runner := m.node.dependency8288Runner; runner != nil && runner.ProvingConcurrency() > 1 {
		m.node.background.Add(1)
		go m.prepareMode5(ctx, runner)
	}
	ticker := time.NewTicker(mode5Interval)
	defer ticker.Stop()
	type result struct {
		round    *dependency8288.VerifiedWrapper
		err      error
		duration time.Duration
	}
	finished := make(chan result, 1)
	working := false
	var ready *dependency8288.VerifiedWrapper
	var previous *dependency8288.VerifiedWrapper
	for {
		select {
		case <-ctx.Done():
			return
		case built := <-finished:
			working = false
			if built.err != nil {
				slog.Warn("mode5 round proof unavailable", "err", built.err, "duration", built.duration)
				continue
			}
			ready = built.round
		case <-ticker.C:
			active, ext, err := m.node.txPool.Dependency8288Active()
			if err != nil {
				slog.Warn("mode5 active snapshot unavailable", "err", err)
				continue
			}
			if len(active) == 0 {
				ready = nil
				m.mu.Lock()
				m.round = nil
				m.mu.Unlock()
				continue
			}
			if dependency8288.SameActive(ready, active) {
				raw, err := ready.CompleteWire()
				if err != nil {
					slog.Error("mode5 ready encoding failed", "err", err)
					continue
				}
				round := &mode5Round{crypto.Keccak256Hash(raw), ready, raw}
				if err = m.node.txPool.PublishDependency8288Round(ctx, ready, func() error { return m.publish(round) }); err == nil {
					previous = ready
					continue
				}
			}
			m.mu.Lock()
			m.missed++
			m.round = nil
			m.mu.Unlock()
			if working {
				continue
			}
			working = true
			prior := previous
			m.node.background.Add(1)
			go func() {
				defer m.node.background.Done()
				start := time.Now()
				budget := 2 * time.Minute
				if m.node.dependency8288Runner.ProvingConcurrency() > 1 {
					budget = time.Second
				}
				proofCtx, cancel := context.WithTimeout(ctx, budget)
				defer cancel()
				if m.node.dependency8288Runner.ProvingConcurrency() > 1 {
					proofCtx = dependency8288.AggregationRoundContext(proofCtx)
				}
				v, err := dependency8288.BuildRound(proofCtx, m.node.dependency8288Runner, active, ext, prior)
				select {
				case finished <- result{v, err, time.Since(start)}:
				case <-ctx.Done():
				}
			}()
		}
	}
}
