package dependency8288

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"io"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

// Local transport only. Each constituent remains a complete P0
// wrapper. The aggregate is a cache hint, never an admission credential.
type PublicBundle struct {
	Wrappers [64][]byte
	Proof    []byte
}

// Allow a group of 64 recursive proofs without raising any network limit.
const PublicBundleLimit = 16 << 20

func (r *Runner) VerifyPublicBundle(ctx context.Context, data []byte, ext types.FrameExtensions) ([]*VerifiedWrapper, error) {
	var b PublicBundle
	if !r.StreamingPublic() || ext.ProofClaimsRevision != types.Public8288Revision || len(data) > PublicBundleLimit || rlp.DecodeBytes(data, &b) != nil || len(b.Proof) == 0 || len(b.Proof) > MaxProofBytes {
		return nil, ErrRejected
	}
	return r.verifyInventory(ctx, b.Wrappers, ext, func() ([]byte, error) { return b.Proof, nil })
}

// A split local message starts with "PB01" and 64 big-endian length-prefixed
// Mode 1 wrappers. EOF delimits the aggregate. Native checks can start before
// it arrives. No coverage or pool entries escape a failed or incomplete read.
func readRecursiveOrigins(in io.Reader) ([64][]byte, error) {
	var wrappers [64][]byte
	remaining := PublicBundleLimit - 4
	for i := range wrappers {
		var n uint32
		if binary.Read(in, binary.BigEndian, &n) != nil || n == 0 || n > PublicWrapperBytes || uint64(n)+4 >= uint64(remaining) {
			return wrappers, ErrRejected
		}
		remaining -= 4 + int(n)
		raw := make([]byte, n)
		if _, e := io.ReadFull(in, raw); e != nil {
			return wrappers, ErrRejected
		}
		w, _, e := decodePublicWrapper(raw)
		if e != nil || w.Mode != 1 {
			return wrappers, ErrRejected
		}
		wrappers[i] = raw
	}
	return wrappers, nil
}

func (r *Runner) ReadPublicBundle(ctx context.Context, in io.Reader, ext types.FrameExtensions) ([]*VerifiedWrapper, error) {
	if !r.StreamingPublic() || ext.ProofClaimsRevision != types.Public8288Revision {
		return nil, ErrRejected
	}
	limited := &io.LimitedReader{R: in, N: PublicBundleLimit + 1}
	br := bufio.NewReader(limited)
	prefix, err := br.Peek(4)
	if err != nil {
		return nil, ErrRejected
	}
	if string(prefix) != "PB01" {
		data, e := io.ReadAll(br)
		if e != nil {
			return nil, e
		}
		return r.VerifyPublicBundle(ctx, data, ext)
	}
	br.Discard(4)
	group, err := readRecursiveOrigins(br)
	if err != nil {
		return nil, err
	}
	return r.verifyInventory(ctx, group, ext, func() ([]byte, error) {
		proof, e := io.ReadAll(io.LimitReader(br, MaxProofBytes+1))
		if e != nil || limited.N <= 0 || len(proof) == 0 || len(proof) > MaxProofBytes {
			return nil, ErrRejected
		}
		return proof, nil
	})
}

func (r *Runner) verifyInventory(ctx context.Context, wrappers [64][]byte, ext types.FrameExtensions, finish func() ([]byte, error)) ([]*VerifiedWrapper, error) {
	group := make([]*VerifiedWrapper, 0, len(wrappers))
	seen := make(map[types.Hash]bool)
	// Keep proof-heavy local ingress off the block import verifier.
	admission := &Runner{public: r.tree.pair.client}
	for _, raw := range wrappers {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		w, err := verifyPublicWrapper(ctx, raw, ext, admission)
		if err != nil {
			return nil, err
		}
		if len(w.ids) != 16 || len(w.public.records) != 16*5718 && len(w.public.child.Claims) != 16*72 {
			return nil, ErrRejected
		}
		for _, id := range w.ids {
			if seen[id] {
				return nil, ErrRejected
			}
			seen[id] = true
		}
		group = append(group, w)
	}
	claims, err := bundleClaims(group)
	if err != nil {
		return nil, err
	}
	proof, err := finish()
	if err != nil {
		return nil, err
	}
	a := v6.Artifact{Proof: proof, Claims: claims}
	if err = r.tree.pair.verify(ctx, a); err != nil {
		return nil, publicError(err)
	}
	r.tree.rememberStream(a)
	return group, nil
}

func bundleClaims(group []*VerifiedWrapper) ([]byte, error) {
	records, children, err := publicInputs(group)
	if err != nil {
		return nil, err
	}
	if len(children) > 0 {
		if len(records) != 0 || len(children) != 64 {
			return nil, ErrRejected
		}
		claims := publicUnion(children)
		if len(claims) != MaxScheduledTransactions*72 {
			return nil, ErrRejected
		}
		return claims, nil
	}
	if len(records) != MaxScheduledTransactions*5718 {
		return nil, ErrRejected
	}
	claims := make([]byte, 0, MaxScheduledTransactions*72)
	for d := records; len(d) > 0; d = d[5718:] {
		claims = append(claims, d[:72]...)
	}
	return claims, nil
}

// SamePublicWire compares complete, locally verified public origins only.
func (v *VerifiedWrapper) SamePublicWire(raw []byte) bool {
	o := v.Origin()
	return o != nil && o.public != nil && len(raw) > 0 && bytes.Equal(o.public.raw, raw)
}
