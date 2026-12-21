package dependency8288

import (
	"bytes"
	"context"
	"fmt"
	"time"
)

type preparedEntry struct {
	witnesses map[string]bool
	children  map[string]bool
	artifact  Artifact
	expires   time.Time
	bytes     int
	id        string
	level     int
	grouped   bool
}

// ProvingConcurrency leaves CPU and legacy services on their existing path.
func (r *Runner) ProvingConcurrency() int {
	if r.prover != nil && r.prover.version == IncrementalProverVersion {
		return 2
	}
	return 1
}

// StagePreparation uploads public bytes without granting proof authority.
// Prepare and all consuming paths retain their independent native checks.
func (r *Runner) StagePreparation(ctx context.Context, signatures []Signature) error {
	if r.ProvingConcurrency() == 1 || len(signatures) == 0 {
		return nil
	}
	if len(signatures) > 256 || r.ctx.Err() != nil {
		return ErrUnavailable
	}
	materials := make([]remoteMaterial, len(signatures))
	for i, s := range signatures {
		if len(s.Signature) != 7740 {
			return ErrRejected
		}
		materials[i] = signatureMaterial(s)
	}
	return r.prover.uploadV5(ctx, materials, false)
}

// NeedsPreparation returns public witnesses absent from the verified local cache.
func (r *Runner) NeedsPreparation(signatures []Signature) []Signature {
	if r.ProvingConcurrency() == 1 {
		return nil
	}
	r.prepareMu.Lock()
	defer r.prepareMu.Unlock()
	r.expirePrepared()
	var missing []Signature
	for _, s := range signatures {
		id := signatureMaterial(s).id
		found := false
		for _, e := range r.prepared {
			if e.witnesses[id] {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, s)
		}
	}
	return missing
}
func (r *Runner) expirePrepared() {
	now := time.Now()
	var retained []preparedEntry
	for _, e := range r.prepared {
		if now.Before(e.expires) {
			retained = append(retained, e)
		}
	}
	r.prepared = retained
}

// Prepare proves locally admitted public witnesses before builder selection.
// Exact witness identities prevent a different raw input from borrowing a verdict.
func (r *Runner) Prepare(ctx context.Context, signatures []Signature) error {
	if r.ProvingConcurrency() == 1 || len(signatures) == 0 {
		return nil
	}
	if len(signatures) > 256 {
		return ErrUnavailable
	}
	for _, s := range signatures {
		if err := r.VerifyDirect(ctx, s.Claim, s.Signature); err != nil {
			return err
		}
	}
	artifact, err := r.Prove(context.WithValue(ctx, proverPriorityKey{}, "background"), nil, signatures, nil)
	if err != nil {
		return err
	}
	entry := preparedEntry{witnesses: make(map[string]bool), artifact: artifact, expires: time.Now().Add(2 * time.Minute), bytes: len(artifact.Proof) + 64*len(artifact.Claims)}
	for _, s := range signatures {
		entry.witnesses[signatureMaterial(s).id] = true
		entry.bytes += 256
	}
	r.prepareMu.Lock()
	defer r.prepareMu.Unlock()
	r.expirePrepared()
	r.storePrepared(entry)
	return nil
}

func (r *Runner) storePrepared(entry preparedEntry) {
	entry.id = proofMaterial(entry.artifact).id
	if entry.children == nil {
		entry.children = make(map[string]bool)
	}
	entry.children[entry.id] = true
	merged := false
	for i := range r.prepared {
		old := &r.prepared[i]
		if old.id != entry.id {
			continue
		}
		if old.witnesses == nil {
			old.witnesses = make(map[string]bool)
		}
		if old.children == nil {
			old.children = make(map[string]bool)
		}
		for id := range entry.witnesses {
			if !old.witnesses[id] {
				old.witnesses[id] = true
				old.bytes += 256
			}
		}
		for id := range entry.children {
			if !old.children[id] {
				old.children[id] = true
				old.bytes += 256
			}
		}
		if entry.level > old.level {
			old.level = entry.level
			old.grouped = false
		}
		old.expires = entry.expires
		merged = true
		break
	}
	if !merged {
		r.prepared = append(r.prepared, entry)
	}
	for {
		total := 0
		for _, e := range r.prepared {
			total += e.bytes
		}
		if total <= 32<<20 && len(r.prepared) <= 128 {
			break
		}
		r.prepared = r.prepared[1:]
	}
}
func clonePrepared(a Artifact) Artifact {
	return Artifact{Proof: bytes.Clone(a.Proof), Claims: append([]Claim(nil), a.Claims...)}
}
func (r *Runner) preparedInputs(children []Artifact, raw []Signature, keep []Claim) ([]Artifact, []Signature, *Artifact) {
	return r.choosePrepared(children, raw, keep, 16)
}

// PreparedInputs selects verified cached parents before builder partitioning.
// Every replaced input matches the exact bytes previously verified locally.
func (r *Runner) PreparedInputs(children []Artifact, raw []Signature, keep []Claim) ([]Artifact, []Signature) {
	c, s, _ := r.choosePrepared(children, raw, keep, max(128, len(children)))
	return c, s
}

func samePreparedClaims(a, b []Claim) bool {
	if len(a) != len(b) {
		return false
	}
	for i, c := range a {
		if c != b[i] {
			return false
		}
	}
	return true
}

func (r *Runner) choosePrepared(children []Artifact, raw []Signature, keep []Claim, limit int) ([]Artifact, []Signature, *Artifact) {
	if r.ProvingConcurrency() == 1 || len(raw)+len(children) == 0 {
		return children, raw, nil
	}
	r.prepareMu.Lock()
	defer r.prepareMu.Unlock()
	r.expirePrepared()
	rawIDs := make([]string, len(raw))
	for i, s := range raw {
		rawIDs[i] = signatureMaterial(s).id
	}
	childIDs := make([]string, len(children))
	for i, c := range children {
		childIDs[i] = proofMaterial(c).id
	}
	for _, entry := range r.prepared {
		if !samePreparedClaims(entry.artifact.Claims, keep) {
			continue
		}
		valid := true
		for _, id := range rawIDs {
			if !entry.witnesses[id] {
				valid = false
				break
			}
		}
		for _, id := range childIDs {
			if !entry.children[id] {
				valid = false
				break
			}
		}
		if valid {
			a := clonePrepared(entry.artifact)
			return []Artifact{a}, nil, &a
		}
	}
	usedRaw, usedChild := make([]bool, len(raw)), make([]bool, len(children))
	var selected []Artifact
	leftChildren := len(children)
	for {
		best, benefit := -1, 0
		for i, entry := range r.prepared {
			rawCount, childCount := 0, 0
			for j, id := range rawIDs {
				if !usedRaw[j] && entry.witnesses[id] {
					rawCount++
				}
			}
			for j, id := range childIDs {
				if !usedChild[j] && entry.children[id] {
					childCount++
				}
			}
			if len(selected)+leftChildren-childCount+1 > limit {
				continue
			}
			gain := rawCount + 16*childCount
			if gain > benefit || gain > 0 && gain == benefit && len(entry.artifact.Claims) < len(r.prepared[best].artifact.Claims) {
				best, benefit = i, gain
			}
		}
		if best < 0 {
			break
		}
		entry := r.prepared[best]
		selected = append(selected, clonePrepared(entry.artifact))
		for i, id := range rawIDs {
			if entry.witnesses[id] {
				usedRaw[i] = true
			}
		}
		for i, id := range childIDs {
			if !usedChild[i] && entry.children[id] {
				usedChild[i] = true
				leftChildren--
			}
		}
	}
	var remaining []Signature
	for i, c := range children {
		if !usedChild[i] {
			selected = append(selected, c)
		}
	}
	for i, s := range raw {
		if !usedRaw[i] {
			remaining = append(remaining, s)
		}
	}
	return selected, remaining, nil
}

// PrepareArtifact retains a peer proof only after local native verification.
func (r *Runner) PrepareArtifact(ctx context.Context, a Artifact) error {
	if r.ProvingConcurrency() == 1 {
		return nil
	}
	if len(a.Proof) == 0 || len(a.Proof) > MaxProofBytes || len(a.Claims) == 0 || len(a.Claims) > MaxClaims {
		return ErrUnavailable
	}
	claims, err := CanonicalClaims(a.Claims)
	if err != nil {
		return err
	}
	a.Claims = claims
	id := proofMaterial(a).id
	r.prepareMu.Lock()
	for _, e := range r.prepared {
		if e.id == id && time.Now().Before(e.expires) {
			r.prepareMu.Unlock()
			return nil
		}
	}
	r.prepareMu.Unlock()
	if err = r.Verify(ctx, a.Proof, a.Claims); err != nil {
		return err
	}
	r.prepareMu.Lock()
	defer r.prepareMu.Unlock()
	r.expirePrepared()
	r.storePrepared(preparedEntry{artifact: clonePrepared(a), expires: time.Now().Add(2 * time.Minute), bytes: len(a.Proof) + 64*len(a.Claims) + 256})
	return nil
}

// PrepareParent composes a bounded group before a final dependency set freezes.
func (r *Runner) PrepareParent(ctx context.Context) (bool, error) {
	if r.ProvingConcurrency() == 1 {
		return false, nil
	}
	fanin := min(4, r.provingQuantum()/16)
	r.prepareMu.Lock()
	r.expirePrepared()
	var group []preparedEntry
	for level := 0; level < 8 && len(group) == 0; level++ {
		var indices []int
		for i, e := range r.prepared {
			if e.level == level && !e.grouped {
				indices = append(indices, i)
				if len(indices) == fanin {
					break
				}
			}
		}
		if len(indices) == fanin {
			for _, i := range indices {
				r.prepared[i].grouped = true
				group = append(group, r.prepared[i])
			}
		}
	}
	r.prepareMu.Unlock()
	if len(group) == 0 {
		return false, nil
	}
	var children []Artifact
	for _, e := range group {
		children = append(children, clonePrepared(e.artifact))
	}
	a, err := r.Prove(context.WithValue(ctx, proverPriorityKey{}, "background"), children, nil, nil)
	r.prepareMu.Lock()
	defer r.prepareMu.Unlock()
	if err != nil {
		for i, e := range r.prepared {
			for _, input := range group {
				if e.id == input.id {
					r.prepared[i].grouped = false
				}
			}
		}
		return true, err
	}
	entry := preparedEntry{artifact: a, witnesses: make(map[string]bool), children: make(map[string]bool), level: group[0].level + 1, expires: time.Now().Add(2 * time.Minute)}
	for _, e := range group {
		for id := range e.witnesses {
			entry.witnesses[id] = true
		}
		for id := range e.children {
			entry.children[id] = true
		}
	}
	entry.bytes = len(a.Proof) + 64*len(a.Claims) + 256*(len(entry.witnesses)+len(entry.children))
	r.storePrepared(entry)
	return true, nil
}
func (r *Runner) verifyPrepared(ctx context.Context, a Artifact, keep []Claim) (Artifact, error) {
	if err := r.Verify(ctx, a.Proof, keep); err != nil {
		return Artifact{}, fmt.Errorf("%w: prepared proof local verification: %v", ErrUnavailable, err)
	}
	return a, nil
}
