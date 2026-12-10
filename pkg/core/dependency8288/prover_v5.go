package dependency8288

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const materialDomain = "eth2030-prover-material-v5\x00"

type proverPriorityKey struct{}
type proverHTTPError struct{ status int }

func (e *proverHTTPError) Error() string {
	return fmt.Sprintf("%v: prover HTTP status %d", ErrUnavailable, e.status)
}
func (e *proverHTTPError) Unwrap() error { return ErrUnavailable }

// NewIncrementalRemoteProver selects tenant-scoped uploads and asynchronous jobs.
// The service's receipts never replace Runner's local verification.
func NewIncrementalRemoteProver(endpoint, token, workerSHA256 string) (*RemoteProver, error) {
	return newRemoteProver(endpoint, token, workerSHA256, IncrementalProverVersion)
}
func (p *RemoteProver) readyPath() string {
	if p.version == IncrementalProverVersion {
		return "/v5/readyz"
	}
	return "/readyz"
}
func validServiceEpoch(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 16 && hex.EncodeToString(b) == s
}
func (p *RemoteProver) setEpoch(epoch string) {
	p.hintsMu.Lock()
	defer p.hintsMu.Unlock()
	if p.epoch != epoch {
		p.hints = make(map[string]bool)
		p.hintOrder = nil
		p.epoch = epoch
	}
}
func (p *RemoteProver) remember(id string) {
	p.hintsMu.Lock()
	defer p.hintsMu.Unlock()
	if p.hints == nil {
		p.hints = make(map[string]bool)
	}
	if !p.hints[id] {
		p.hints[id] = true
		p.hintOrder = append(p.hintOrder, id)
	}
	for len(p.hintOrder) > 4096 {
		delete(p.hints, p.hintOrder[0])
		p.hintOrder = p.hintOrder[1:]
	}
}
func (p *RemoteProver) knows(id string) bool {
	p.hintsMu.Lock()
	defer p.hintsMu.Unlock()
	return p.hints[id]
}

type remoteMaterial struct {
	kind    byte
	payload []byte
	id      string
}

func materialID(kind byte, payload []byte) string {
	hash := sha256.New()
	hash.Write([]byte(materialDomain))
	hash.Write([]byte(Profile))
	vk, _ := hex.DecodeString(VerificationKeyHex)
	hash.Write(vk)
	hash.Write([]byte{kind})
	hash.Write(payload)
	return hex.EncodeToString(hash.Sum(nil))
}
func proofMaterial(a Artifact) remoteMaterial {
	// The native public statement is XMSS count, SPHINCS count, sorted pairs,
	// then the empty DA claim list. The proof protocol itself is unchanged.
	claims := make([]byte, 17+64*len(a.Claims))
	binary.LittleEndian.PutUint64(claims[8:16], uint64(len(a.Claims)))
	for i, c := range a.Claims {
		copy(claims[16+64*i:], c.Key[:])
		copy(claims[48+64*i:], c.Message[:])
	}
	payload := make([]byte, 4+len(claims)+len(a.Proof))
	binary.BigEndian.PutUint32(payload, uint32(len(claims)))
	copy(payload[4:], claims)
	copy(payload[4+len(claims):], a.Proof)
	return remoteMaterial{1, payload, materialID(1, payload)}
}
func signatureMaterial(s Signature) remoteMaterial {
	payload := make([]byte, 0, 64+len(s.Signature))
	payload = append(payload, s.Claim.Key[:]...)
	payload = append(payload, s.Claim.Message[:]...)
	payload = append(payload, s.Signature...)
	return remoteMaterial{0, payload, materialID(0, payload)}
}
func (p *RemoteProver) uploadV5(ctx context.Context, materials []remoteMaterial, force bool) error {
	var missing []remoteMaterial
	for _, m := range materials {
		if force || !p.knows(m.id) {
			missing = append(missing, m)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if !force {
		ids := make([]string, len(missing))
		for i, m := range missing {
			ids[i] = m.id
		}
		body, _ := json.Marshal(struct{ IDs []string }{ids})
		raw, _, err := p.request(ctx, http.MethodPost, "/v5/materials/resolve", body)
		if err != nil {
			return err
		}
		var found struct {
			Epoch   string
			Present []bool
		}
		if strictJSON(raw, &found) != nil || !validServiceEpoch(found.Epoch) || len(found.Present) != len(missing) {
			return ErrUnavailable
		}
		p.setEpoch(found.Epoch)
		var absent []remoteMaterial
		for i, m := range missing {
			if found.Present[i] {
				p.remember(m.id)
			} else {
				absent = append(absent, m)
			}
		}
		missing = absent
		if len(missing) == 0 {
			return nil
		}
	}
	var body bytes.Buffer
	body.WriteString("E5M1")
	binary.Write(&body, binary.BigEndian, uint32(len(missing)))
	for _, m := range missing {
		body.WriteByte(m.kind)
		binary.Write(&body, binary.BigEndian, uint32(len(m.payload)))
		body.Write(m.payload)
	}
	raw, _, err := p.request(ctx, http.MethodPost, "/v5/materials", body.Bytes())
	if err != nil {
		return err
	}
	var result struct {
		Epoch string
		IDs   []string
	}
	if strictJSON(raw, &result) != nil || !validServiceEpoch(result.Epoch) || len(result.IDs) != len(missing) {
		return ErrUnavailable
	}
	p.setEpoch(result.Epoch)
	for i, m := range missing {
		if result.IDs[i] != m.id {
			return ErrUnavailable
		}
	}
	for _, m := range missing {
		p.remember(m.id)
	}
	return nil
}

type remoteJobV5 struct {
	Version                                  int
	Epoch, JobID, Status                     string
	GpuTrees                                 uint64
	QueueMs, ComputeMs                       float64
	ProofProtocol                            int
	Profile                                  string
	VerifyingKey                             [32]byte
	WorkerSHA256, ProverRevision, MaterialID string
	Proof                                    []byte
	Claims                                   []Claim
	CacheHit                                 bool
	GpuWorkUnknown                           bool
}

func (p *RemoteProver) proveV5(ctx context.Context, input request, vk [32]byte) (Artifact, error) {
	materials := make([]remoteMaterial, 0, len(input.Signatures)+len(input.Children))
	sigIDs := []string{}
	childIDs := []string{}
	for _, s := range input.Signatures {
		m := signatureMaterial(s)
		materials = append(materials, m)
		sigIDs = append(sigIDs, m.id)
	}
	for _, a := range input.Children {
		m := proofMaterial(a)
		materials = append(materials, m)
		childIDs = append(childIDs, m.id)
	}
	if err := p.uploadV5(ctx, materials, false); err != nil {
		return Artifact{}, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return Artifact{}, ErrUnavailable
	}
	id := hex.EncodeToString(nonce[:])
	priority := "finalize"
	if phase, ok := ctx.Value(proverPriorityKey{}).(string); ok && (phase == "background" || phase == "round") {
		priority = phase
	}
	var raw []byte
	var receipt string
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		budget := 2 * time.Minute
		if d, ok := ctx.Deadline(); ok {
			budget = min(budget, time.Until(d))
		}
		if budget < time.Millisecond {
			return Artifact{}, ErrUnavailable
		}
		job := struct {
			Version              int
			RequestID            string
			Signatures, Children []string
			Keep                 *[]Claim `json:",omitempty"`
			Priority             string
			BudgetMs             int64
		}{5, id, sigIDs, childIDs, input.Keep, priority, budget.Milliseconds()}
		body, encodeErr := json.Marshal(job)
		if encodeErr != nil {
			return Artifact{}, ErrUnavailable
		}
		raw, receipt, err = p.request(ctx, http.MethodPost, "/v5/jobs", body)
		if err == nil {
			break
		}
		var status *proverHTTPError
		if attempt != 0 || !errors.As(err, &status) || status.status != http.StatusConflict {
			return Artifact{}, err
		}
		if err = p.uploadV5(ctx, materials, true); err != nil {
			return Artifact{}, err
		}
	}
	if err != nil {
		return Artifact{}, err
	}

	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		_, _, _ = p.request(cleanup, http.MethodDelete, "/v5/jobs/"+id, nil)
	}()
	for {
		var result remoteJobV5
		if strictJSON(raw, &result) != nil || result.Version != 5 || result.JobID != id || !validServiceEpoch(result.Epoch) {
			return Artifact{}, ErrUnavailable
		}
		p.setEpoch(result.Epoch)
		switch result.Status {
		case "proved":
			if result.ProofProtocol != ProofProtocol || result.Profile != Profile || result.VerifyingKey != vk || result.WorkerSHA256 != receipt || !validProverRevision(result.ProverRevision) || len(result.Proof) == 0 || len(result.Proof) > MaxProofBytes || len(result.Claims) == 0 || len(result.Claims) > MaxClaims {
				return Artifact{}, ErrUnavailable
			}
			artifact := Artifact{Proof: result.Proof, Claims: result.Claims}
			m := proofMaterial(artifact)
			if result.MaterialID != m.id {
				return Artifact{}, ErrUnavailable
			}
			p.remember(m.id)
			return artifact, nil
		case "queued", "running":
			raw, receipt, err = p.request(ctx, http.MethodGet, "/v5/jobs/"+id, nil)
			if err != nil {
				return Artifact{}, err
			}
		default:
			return Artifact{}, fmt.Errorf("%w: service job %s", ErrUnavailable, result.Status)
		}
	}
}
