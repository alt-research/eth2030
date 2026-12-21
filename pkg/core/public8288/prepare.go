package public8288

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"
)

type table struct {
	prepared bool
	ids      [][32]byte
	id       [32]byte
	tickets  []byte
	order    []int
	tail     []byte
}

func (c *Client) recoverInventory(id [32]byte) bool {
	return c.lastPreparation != nil && *c.lastPreparation == id || c.pendingLeaf != nil && *c.pendingLeaf == id
}

// RSM3 inventory replies are hints, never verification results. Query each
// complete record (including its witness), then upload just the misses.
func (c *Client) prepare(ctx context.Context, records []byte, stats *Stats) error {
	id := sha256.Sum256(records)
	// A changed snapshot should query inventory instead of uploading every
	// signature again. A new pipeline is only useful on a cold connection.
	cold := c.conn == nil && !c.recoverInventory(id)
	if c.cfg.Session != "" {
		// Publish before I/O. The server may commit the inventory even if
		// a caller cancellation prevents us from receiving the ticket.
		c.lastPreparation = &id
	}
	if c.conn != nil && c.conn.table != nil && c.conn.table.id != id {
		c.disconnect()
	}
	return c.route(ctx, c.cfg.FreshPipeline || cold || c.conn != nil && c.conn.finishing, func(s *session) error {
		if s.mode == "PIP3" && s.seq == 0 {
			return s.upload(ctx, id, records, stats)
		}
		return c.fill(ctx, s, id, records, stats)
	})
}
func (c *Client) fill(ctx context.Context, s *session, id [32]byte, records []byte, stats *Stats) error {
	if s.table != nil {
		if s.table.id != id {
			return errDisconnected
		}
		return nil
	}
	inv := inventory(fingerprint(records))
	reply, trees, err := c.inventoryCall(ctx, s, id, len(records)/recordSize, "INV3", inv)
	if err != nil {
		return err
	}
	if trees != 0 {
		return errProtocol
	}
	return c.restore(ctx, s, id, records, stats, reply)
}

// A transport failure may race publication even inside route's own
// reconnect. A single valid partial inventory can be stale. Re-read it
// once, before restoring tickets or dispatching more work. The second
// reply goes through the same protocol and proof checks as the first.
func (c *Client) inventoryCall(ctx context.Context, s *session, id [32]byte, n int, op string, request []byte) ([]byte, uint32, error) {
	data, trees, err := s.call(ctx, op, request)
	if err != nil || trees != 0 || c.pendingLeaf == nil || *c.pendingLeaf != id {
		return data, trees, err
	}
	reply := data
	if op == "GET3" {
		if len(data) < 4 || string(data[:4]) != "MIS3" {
			return data, trees, nil
		}
		reply = data[4:]
	}
	const delay = 60 * time.Millisecond
	end, ok := ctx.Deadline()
	if !ok || time.Until(end) < 4*delay || !validInventory(reply, n) {
		return data, trees, nil
	}
	for i := 0; i < n; i++ {
		if reply[16+i/8]&(1<<(i%8)) != 0 {
			continue
		}
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil, 0, ctx.Err()
		case <-timer.C:
			return s.call(ctx, op, request)
		}
	}
	return data, trees, nil
}

// Consume the snapshot hint only once the inventory has been restored.
// Cancellation during the probe or a lost second reply still leaves the
// original PRE3 unresolved. A different snapshot cannot resolve it.
func (c *Client) inventoryRestored(id [32]byte) {
	if c.pendingLeaf != nil && *c.pendingLeaf == id {
		c.pendingLeaf = nil
	}
}

func validInventory(reply []byte, n int) bool {
	return len(reply) == 16+(n+7)/8 && (n%8 == 0 || reply[len(reply)-1]>>(n%8) == 0)
}

func (c *Client) restore(ctx context.Context, s *session, id [32]byte, records []byte, stats *Stats, reply []byte) error {
	n := len(records) / recordSize
	if !validInventory(reply, n) {
		return errProtocol
	}
	t := &table{id: id}
	var missing []int
	for i := 0; i < n; i++ {
		if reply[16+i/8]&(1<<(i%8)) != 0 {
			t.order = append(t.order, i)
		} else {
			missing = append(missing, i)
		}
	}
	if len(t.order) > 0 {
		t.tickets = append(t.tickets, reply[:16]...)
	}
	stats.Restored += len(t.order)
	t.order = append(t.order, missing...)
	if c.cfg.Session != "" {
		ids := fingerprint(records)
		for _, pos := range t.order {
			t.ids = append(t.ids, ids[pos])
		}
	}
	for len(missing) > 0 {
		k := min(256, len(missing))
		raw := make([]byte, 0, k*recordSize)
		for _, i := range missing[:k] {
			raw = append(raw, records[i*recordSize:(i+1)*recordSize]...)
		}
		missing = missing[k:]
		// Fold a small suffix into a recursive root instead of starting a
		// standalone Metal job below its dispatch threshold.
		if k < gpuMin && len(t.tickets) != 0 {
			t.tail = raw
			break
		}
		ticket, trees, err := s.call(ctx, "PRE3", raw)
		if err != nil {
			if c.cfg.Session != "" && (ctx.Err() != nil || errors.Is(err, errDisconnected)) {
				c.pendingLeaf = &id
			}
			return err
		}
		if len(ticket) != 16 || c.cfg.Backend != "cpu" && trees == 0 {
			return errProtocol
		}
		stats.Uploaded += k
		stats.Trees += int(trees)
		t.tickets = append(t.tickets, ticket...)
	}
	s.table = t
	c.inventoryRestored(id)
	return nil
}

func (c *Client) selectProof(ctx context.Context, output, records []byte, stats *Stats, allowPipeline bool) (proof []byte, err error) {
	id := sha256.Sum256(records)
	if c.cfg.Session == "" && c.conn != nil && c.conn.table != nil && c.conn.table.id != id {
		c.disconnect()
	}
	wanted := make(map[[claimSize]byte]bool, len(output)/claimSize)
	for i := 0; i < len(output); i += claimSize {
		wanted[[claimSize]byte(output[i:])] = true
	}
	// A late PRE3 can already have populated the remote inventory. After
	// cancellation, reconnect with LIV3 GET3 and restore only missing
	// records. Keep a valid connection if preparation won the timer race.
	// Another waiter or a parent deadline can cancel the preparation
	// first. A joined or idle decision alone cannot establish a cold start.
	err = c.route(ctx, c.conn != nil || allowPipeline && !c.recoverInventory(id), func(s *session) error {
		if c.cfg.Session != "" {
			var e error
			proof, e = c.liveSelection(ctx, s, output, records, wanted, stats)
			return e
		}
		if err := c.fill(ctx, s, id, records, stats); err != nil {
			return err
		}
		t := s.table
		mask := make([]byte, (len(t.order)+7)/8)
		for i, pos := range t.order {
			if wanted[[claimSize]byte(records[pos*recordSize:])] {
				mask[i/8] |= 1 << (i % 8)
			}
		}
		body := append(blob(blob(nil, t.tail), t.tickets), mask...)
		data, trees, err := s.call(ctx, "SEL3", body)
		if err != nil {
			return err
		}
		if len(data) <= 24 || len(data) > maxProof+24 {
			return errProtocol
		}
		hit, merges := be.Uint32(data[16:]), be.Uint32(data[12:])
		if hit > 1 || hit == 1 && (trees != 0 || merges != 0) || hit == 0 && trees == 0 && c.cfg.Backend != "cpu" {
			return errProtocol
		}
		stats.Uploaded += len(t.tail) / recordSize
		stats.Trees += int(trees)
		stats.RemoteHit = hit == 1
		proof = data[24:]
		return nil
	})
	return
}

func (c *Client) aggregate(ctx context.Context, output, records []byte, children []Artifact, stats *Stats) (proof []byte, err error) {
	body := blob(blob(nil, output), records)
	for _, child := range children {
		body = blob(blob(body, child.Claims), child.Proof)
	}
	err = c.remote(ctx, func(s *session) error {
		data, trees, e := s.call(ctx, "AGG3", body)
		if c.cfg.SingleAttemptAGG3 && errors.Is(e, errDisconnected) && !errors.Is(e, errFrameNotSent) {
			// AGG3 carries inline children, no session tickets. A missing
			// reply is not permission to run the same merge again.
			return ErrAggregateUnconfirmed
		}
		if e != nil {
			return e
		}
		if len(data) == 0 || len(data) > maxProof || trees == 0 && c.cfg.Backend != "cpu" {
			return errProtocol
		}
		proof = data
		stats.Uploaded += len(records) / recordSize
		stats.Trees += int(trees)
		return nil
	})
	return
}
