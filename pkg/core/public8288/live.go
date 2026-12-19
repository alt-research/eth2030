package public8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"time"
)

// The table is in ticket order. Track complete signed records so changes
// to a witness never inherit a prior admission.
func fingerprint(records []byte) [][32]byte {
	ids := make([][32]byte, 0, len(records)/recordSize)
	for len(records) > 0 {
		ids = append(ids, sha256.Sum256(records[:recordSize]))
		records = records[recordSize:]
	}
	return ids
}

// Upload balanced leaves. Even a one-record suffix must not start a
// sub-threshold standalone GPU job. A window has a single, final receipt.
func (s *session) upload(ctx context.Context, id [32]byte, records []byte, stats *Stats) error {
	ids := fingerprint(records)
	t := &table{id: id, ids: ids}
	remaining := len(ids)
	leaves := (remaining + 255) / 256
	for leaves > 0 {
		width := min(8, leaves)
		for i := 0; i < width; i++ {
			n := (remaining + leaves - 1) / leaves
			data, trees, err := s.frame(ctx, "UPL3", records[:n*recordSize], i+1 < width)
			if err != nil {
				return err
			}
			records = records[n*recordSize:]
			remaining -= n
			leaves--
			if i+1 == width {
				if trees != 0 || len(data) != 16*width {
					return errProtocol
				}
				t.tickets = append(t.tickets, data...)
			}
		}
	}
	stats.Uploaded += len(ids)
	s.table = t
	s.finishing = true
	return nil
}

// A builder can select a subset of the pool snapshot. The mask addresses
// the original occurrences, including dropped rows.
func (t *table) bitmap(records []byte, wanted map[[claimSize]byte]bool) []byte {
	selected := make(map[[32]byte]bool)
	for len(records) > 0 {
		if wanted[[claimSize]byte(records)] {
			selected[sha256.Sum256(records[:recordSize])] = true
		}
		records = records[recordSize:]
	}
	mask := make([]byte, (len(t.ids)+7)/8)
	for i, id := range t.ids {
		if selected[id] {
			mask[i/8] |= 1 << (i % 8)
			delete(selected, id)
		}
	}
	if len(selected) > 0 {
		return nil
	}
	return mask
}

func inventory(ids [][32]byte) []byte {
	inv := make([]byte, 0, 34*len(ids))
	for _, id := range ids {
		inv = append(inv, 0, 0)
		inv = append(inv, id[:]...)
	}
	return inv
}

func (c *Client) liveSelection(ctx context.Context, s *session, output, records []byte, wanted map[[claimSize]byte]bool, stats *Stats) ([]byte, error) {
	id := sha256.Sum256(records)
	if tr := traceFor(ctx); tr != nil {
		tr.mode = s.mode
		tr.prepared = "none"
		if s.table != nil && s.table.prepared && s.table.bitmap(records, wanted) != nil {
			tr.prepared = "subset"
			if s.table.id == id && len(wanted) == len(s.table.ids) {
				tr.prepared = "exact"
			}
		}
	}
	target := sha256.Sum256(output)
	var data []byte
	var trees uint32
	var err error
	var offered []byte
	if s.lastSeq != 0 && s.last == target && len(s.verified) > 0 {
		hash := sha256.Sum256(s.verified)
		offered = hash[:]
		data, trees, err = s.call(ctx, "RPT3", append(be.AppendUint32(nil, s.lastSeq), offered...))
		if err != nil {
			return nil, err
		}
		if len(data) < 24 || be.Uint32(data[16:]) == 0 {
			return nil, errProtocol
		}
	} else {
		if s.mode == "PIP3" && s.seq == 0 {
			if err = s.upload(ctx, id, records, stats); err != nil {
				return nil, err
			}
		}
		var mask []byte
		if s.table != nil {
			mask = s.table.bitmap(records, wanted)
		}
		if mask == nil {
			if s.finishing {
				return nil, errDisconnected
			}
			// GET3 replaces the current table with this inventory. A miss is
			// only a bitmap, never authorization to accept a partial proof.
			ids := fingerprint(records)
			mask = (&table{ids: ids}).bitmap(records, wanted)
			body := blob(blob(blob(nil, nil), inventory(ids)), nil)
			request := append(body, mask...)
			data, trees, err = s.call(ctx, "GET3", request)
			// An interrupted PRE3 may still publish after the first probe.
			// Re-read once on the same authenticated session before uploading
			// any misses. Never retry malformed responses or explicit errors.
			if c.recheckPublication && c.recoverInventory(id) {
				c.recheckPublication = false
				if err == nil && trees == 0 && bytes.HasPrefix(data, []byte("MIS3")) && validInventory(data[4:], len(ids)) {
					const delay = 60 * time.Millisecond
					if end, ok := ctx.Deadline(); ok && time.Until(end) >= 4*delay {
						timer := time.NewTimer(delay)
						select {
						case <-ctx.Done():
							timer.Stop()
							return nil, ctx.Err()
						case <-timer.C:
						}
						data, trees, err = s.call(ctx, "GET3", request)
					}
				}
			}
			if err != nil {
				return nil, err
			}
			if len(data) < 20 {
				return nil, errProtocol
			}
			s.table = nil
			switch string(data[:4]) {
			case "OKS3":
				stats.Restored += len(ids)
				s.table = &table{id: id, ids: ids, tickets: bytes.Clone(data[4:20])}
				data = data[20:]
			case "MIS3":
				if trees != 0 {
					return nil, errProtocol
				}
				if err := c.restore(ctx, s, id, records, stats, data[4:]); err != nil {
					return nil, err
				}
				mask = s.table.bitmap(records, wanted)
				if mask == nil {
					return nil, errProtocol
				}
				data = nil
			default:
				return nil, errProtocol
			}
		}
		if data == nil {
			t := s.table
			op := "SEL3"
			if s.finishing {
				op = "FIN3"
			}
			body := append(blob(blob(nil, t.tail), t.tickets), mask...)
			data, trees, err = s.call(ctx, op, body)
			if err != nil {
				return nil, err
			}
			stats.Uploaded += len(t.tail) / recordSize
			if s.finishing {
				if len(data) < 68 {
					return nil, errProtocol
				}
				leafTrees := be.Uint32(data)
				if leafTrees == 0 && c.cfg.Backend != "cpu" {
					return nil, errProtocol
				}
				stats.Trees += int(leafTrees)
				data = data[68:]
				s.finishing = false
			}
		}
		s.lastSeq = s.seq
		s.last = target
		s.verified = nil
	}
	if len(data) <= 24 || len(data) > maxProof+24 {
		return nil, errProtocol
	}
	hit, merges := be.Uint32(data[16:]), be.Uint32(data[12:])
	if hit > 2 || hit != 0 && (trees != 0 || merges != 0) || hit == 0 && trees == 0 && c.cfg.Backend != "cpu" {
		return nil, errProtocol
	}
	stats.Trees += int(trees)
	stats.RemoteHit = hit != 0
	if hit == 2 {
		if len(offered) != 32 || !bytes.Equal(offered, data[24:]) {
			return nil, errProtocol
		}
		return bytes.Clone(s.verified), nil
	}
	return data[24:], nil
}
