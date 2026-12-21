// Package dependency8288 implements the explicitly versioned mode-5 profile.
// It does not reinterpret the private pq8288 profile or its protocol-1 proofs.
package dependency8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

const (
	Profile            = "eip8288-7188434f-leanvm022-v1"
	VerificationKeyHex = "bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246"
	LeanVMRevision     = "9d84a9bf3f07f812c6ad7b7126787defa8db61f4"
	ProtocolVersion    = 3 // Local IPC; the pinned SDK's proof protocol is5.
	ProofProtocol      = 5
	XMSSSignatureBytes = 1556
	MaxProofBytes      = 1 << 20
	MaxClaims          = 87381
	MaxRequestBytes    = 64 << 20
	MaxResponseBytes   = 32 << 20
)

var (
	ErrUnavailable = errors.New("mode5 native worker unavailable")
	ErrRejected    = errors.New("mode5 cryptographic verification rejected")
	ErrBusy        = errors.New("mode5 worker admission budget exhausted")
)

type Claim struct{ Key, Message [32]byte }
type Signature struct {
	Claim     Claim
	Signature []byte
}
type Artifact struct {
	Proof  []byte
	Claims []Claim
}
type request struct {
	Version      int
	Action       string
	Proof        []byte      `json:",omitempty"`
	Claims       []Claim     `json:",omitempty"`
	Children     []Artifact  `json:",omitempty"`
	Signatures   []Signature `json:",omitempty"`
	Keep         *[]Claim    `json:",omitempty"` // nil means union; an empty keep is invalid.
	DepsHash     *[32]byte   `json:",omitempty"`
	VerifyingKey *[32]byte   `json:",omitempty"`
	XMSS         *xmssInput  `json:"Xmss,omitempty"`
}
type xmssInput struct {
	Key, Message [32]byte
	Signature    []byte
	ExpectedLeaf *uint32 `json:",omitempty"`
}
type response struct {
	Version        int
	LeanVMRevision string
	ProofProtocol  int
	Profile        string
	VerifyingKey   [32]byte
	Status         string
	Proof          []byte
	Claims         []Claim
}

// CanonicalClaims is the pinned SDK's key/message order. Wrapper dependencies
// retain the EIP's scheme/message/key order; these orders must not be confused.
func CanonicalClaims(input []Claim) ([]Claim, error) {
	if len(input) > MaxClaims {
		return nil, errors.New("native claim budget")
	}
	out := append([]Claim(nil), input...)
	sort.Slice(out, func(i, j int) bool {
		if n := bytes.Compare(out[i].Key[:], out[j].Key[:]); n != 0 {
			return n < 0
		}
		return bytes.Compare(out[i].Message[:], out[j].Message[:]) < 0
	})
	n := 0
	for _, c := range out {
		if n == 0 || out[n-1] != c {
			out[n] = c
			n++
		}
	}
	return out[:n], nil
}

// DependenciesHash is this experimental profile's structured DEPS_HASH:
// canonical message/key records are mapped bijectively to the native guest's
// key/message ordering and hashed exactly as that guest hashes its claims.
// Neither this function nor the guest's VK is an official EIP-assigned value.
func DependenciesHash(deps []types.FrameDependency8288) (types.Hash, error) {
	claims, err := Claims(deps)
	if err != nil {
		return types.Hash{}, err
	}
	claims, err = CanonicalClaims(claims)
	if err != nil {
		return types.Hash{}, err
	}
	raw := make([]byte, 0, len(claims)*64)
	for _, c := range claims {
		raw = append(raw, c.Key[:]...)
		raw = append(raw, c.Message[:]...)
	}
	return types.Hash(gethcrypto.Keccak256Hash(raw)), nil
}
func Claims(deps []types.FrameDependency8288) ([]Claim, error) {
	if len(deps) > MaxClaims {
		return nil, errors.New("dependency budget")
	}
	out := make([]Claim, len(deps))
	for i, d := range deps {
		if d.Scheme != types.LeanSPHINCSScheme8288 {
			return nil, errors.New("reserved dependency scheme")
		}
		out[i] = Claim{Key: [32]byte(d.VerificationKeyHash), Message: [32]byte(d.DataHash)}
	}
	return out, nil
}

type Runner struct {
	tree                *publicTree
	public              *public8288.Client
	binary, directory   string
	workerSHA256        string
	prover              *RemoteProver
	vk                  [32]byte
	slots               chan struct{}
	proverSlots         chan struct{}
	verificationWaiters chan struct{}
	ctx                 context.Context
	cancel              context.CancelFunc
	mu                  sync.Mutex
	closed              bool
	closeOnce           sync.Once
	workers             chan *workerSession
	jobs                sync.WaitGroup
	prepareMu           sync.Mutex
	prepared            []preparedEntry
}

// NewRunner pins an immutable executable AND a genesis-bound native VK. A
// successful ready response cannot silently select another verification key.
func NewRunner(binary, expectedSHA256 string, vk [32]byte, maxJobs int) (*Runner, error) {
	return NewRunnerWithProver(binary, expectedSHA256, vk, maxJobs, nil)
}
func NewRunnerWithProver(binary, expectedSHA256 string, vk [32]byte, maxJobs int, prover *RemoteProver) (*Runner, error) {
	return newRunner(binary, expectedSHA256, vk, maxJobs, prover, false)
}

// NewPersistentRunner retains a bounded pool of immutable hash-pinned workers.
// Framing is explicit; unsupported or broken workers never trigger a fallback.
func NewPersistentRunner(binary, expectedSHA256 string, vk [32]byte, maxJobs int) (*Runner, error) {
	return NewPersistentRunnerWithProver(binary, expectedSHA256, vk, maxJobs, nil)
}
func NewPersistentRunnerWithProver(binary, expectedSHA256 string, vk [32]byte, maxJobs int, prover *RemoteProver) (*Runner, error) {
	return newRunner(binary, expectedSHA256, vk, maxJobs, prover, true)
}
func newRunner(binary, expectedSHA256 string, vk [32]byte, maxJobs int, prover *RemoteProver, persistent bool) (*Runner, error) {
	expected, err := hex.DecodeString(expectedSHA256)
	if err != nil || len(expected) != 32 || vk == ([32]byte{}) || maxJobs < 1 || maxJobs > 16 {
		return nil, errors.New("invalid native worker configuration")
	}
	source, err := os.Open(binary)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer source.Close()
	info, err := source.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 512<<20 {
		return nil, errors.New("invalid worker executable")
	}
	dir, err := os.MkdirTemp("", "eth2030-dependency8288-")
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(dir)
		}
	}()
	path := filepath.Join(dir, "worker")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0500)
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(source, (512<<20)+1))
	closeErr := file.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if !bytes.Equal(hash.Sum(nil), expected) {
		return nil, errors.New("native worker checksum differs from receipt")
	}
	ctx, cancel := context.WithCancel(context.Background())
	ok = true
	runner := &Runner{binary: path, directory: dir, workerSHA256: hex.EncodeToString(expected), prover: prover, vk: vk, slots: make(chan struct{}, maxJobs), ctx: ctx, cancel: cancel}
	runner.verificationWaiters = make(chan struct{}, maxWaitingVerifications)
	if prover != nil {
		capacity := maxJobs
		if prover.version == IncrementalProverVersion {
			capacity = 4
		}
		runner.proverSlots = make(chan struct{}, capacity)
	}
	if persistent {
		runner.workers = make(chan *workerSession, maxJobs)
		for range maxJobs {
			runner.workers <- nil
		}
	}
	return runner, nil
}
func (r *Runner) Close() {
	r.closeOnce.Do(func() {
		r.mu.Lock()
		r.closed = true
		r.cancel()
		r.mu.Unlock()
		r.jobs.Wait()
		if r.IsPublic() {
			if r.PairedPublic() {
				r.tree.pair.client.Close()
			}
			r.public.Close()
			return
		}
		if r.workers != nil {
			for range cap(r.workers) {
				if worker := <-r.workers; worker != nil {
					worker.close()
				}
			}
		}
		if r.prover != nil {
			r.prover.Close()
		}
		os.RemoveAll(r.directory)
	})
}
func (r *Runner) VerifyingKey() [32]byte { return r.vk }

func (r *Runner) WorkerTransport() string {
	if r.workers != nil {
		return "framed-v1"
	}
	return "serve-one"
}

type boundedOutput struct {
	bytes.Buffer
	limit int
}

func (b *boundedOutput) Write(data []byte) (int, error) {
	if len(data) > b.limit-b.Len() {
		return 0, errors.New("native output budget")
	}
	return b.Buffer.Write(data)
}

func (r *Runner) call(ctx context.Context, req request) (response, error) {
	if r.IsPublic() {
		return response{}, ErrUnavailable
	}
	var out response
	job, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	release, err := r.acquireJob(job, req.Action)
	if err != nil {
		return out, err
	}
	defer release()
	stop := context.AfterFunc(r.ctx, cancel)
	defer stop()
	if err := job.Err(); err != nil {
		return out, fmt.Errorf("%w: admitted job: %w", ErrUnavailable, err)
	}
	raw, err := json.Marshal(req)
	if err != nil || len(raw) > MaxRequestBytes {
		return out, ErrUnavailable
	}
	var result []byte
	if req.Action == "prove" && r.prover != nil {
		artifact, err := r.prover.prove(job, req, r.vk)
		if err != nil {
			return out, err
		}
		// Remote build metadata never impersonates the pinned local SDK. The
		// common Prove path checks exact claims and verifies this artifact locally.
		return response{Status: "proved", Proof: artifact.Proof, Claims: artifact.Claims}, nil
	} else if r.workers != nil {
		return r.callPersistent(job, req, raw)
	} else {
		command := exec.CommandContext(job, r.binary, "--serve-one")
		command.Stdin = bytes.NewReader(raw)
		output := &boundedOutput{limit: MaxResponseBytes}
		command.Stdout = output
		command.Stderr = io.Discard
		if err := command.Run(); err != nil {
			return out, fmt.Errorf("%w: native process: %v", ErrUnavailable, err)
		}
		result = output.Bytes()
	}
	return r.decodeResponse(req, result)
}

func (r *Runner) decodeResponse(req request, result []byte) (response, error) {
	var out response
	d := json.NewDecoder(bytes.NewReader(result))
	d.DisallowUnknownFields()
	if err := d.Decode(&out); err != nil {
		return out, fmt.Errorf("%w: response: %v", ErrUnavailable, err)
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return out, ErrUnavailable
	}
	if out.Version != ProtocolVersion || out.LeanVMRevision != LeanVMRevision || out.ProofProtocol != ProofProtocol || out.Profile != Profile || out.VerifyingKey != r.vk || len(out.Proof) > MaxProofBytes || len(out.Claims) > MaxClaims {
		return out, ErrUnavailable
	}
	switch out.Status {
	case "ready":
		if req.Action != "ready" || len(out.Proof)+len(out.Claims) != 0 {
			return out, ErrUnavailable
		}
	case "valid":
		if req.Action != "verify" && req.Action != "verify_header" && req.Action != "verify_direct" && req.Action != "verify_xmss" {
			return out, ErrUnavailable
		}
		if len(out.Proof)+len(out.Claims) != 0 {
			return out, ErrUnavailable
		}
	case "invalid":
		if len(out.Proof)+len(out.Claims) != 0 {
			return out, ErrUnavailable
		}
		if req.Action == "verify" || req.Action == "verify_header" || req.Action == "verify_direct" || req.Action == "verify_xmss" {
			return out, ErrRejected
		}
		return out, ErrUnavailable
	case "proved":
		if req.Action != "prove" || len(out.Proof) == 0 || len(out.Claims) == 0 {
			return out, ErrUnavailable
		}
	default:
		return out, ErrUnavailable
	}
	return out, nil
}
func (r *Runner) Ready(ctx context.Context) error {
	if err := r.VerifierReady(ctx); err != nil {
		return err
	}
	if r.prover != nil {
		return r.prover.Ready(ctx)
	}
	return nil
}

// VerifierReady checks only local verification. Remote prover availability
// cannot select a local verifier or prevent verification of received proofs.
func (r *Runner) VerifierReady(ctx context.Context) error {
	if r.IsPublic() {
		if err := r.public.Ready(ctx); err != nil {
			return publicError(err)
		}
		if r.PairedPublic() {
			// Warm the independent local verifier before a timed handoff.
			// Ready never dials either remote endpoint.
			return publicError(r.tree.pair.client.ReadyForAggregation(ctx))
		}
		return nil
	}
	count := 1
	if r.workers != nil {
		count = cap(r.workers)
	}
	// Startup warms every local session before advertising readiness. FIFO
	// checkout/return visits each slot while no public work is being served.
	for range count {
		if _, err := r.call(ctx, request{Version: ProtocolVersion, Action: "ready"}); err != nil {
			return err
		}
	}
	return nil
}
func (r *Runner) VerifyHeader(ctx context.Context, proof []byte, digest types.Hash) error {
	if len(proof) == 0 || len(proof) > MaxProofBytes {
		return ErrRejected
	}
	d := [32]byte(digest)
	_, err := r.call(ctx, request{Version: ProtocolVersion, Action: "verify_header", Proof: bytes.Clone(proof), DepsHash: &d, VerifyingKey: &r.vk})
	return err
}
func (r *Runner) Verify(ctx context.Context, proof []byte, claims []Claim) error {
	cs, err := CanonicalClaims(claims)
	if err != nil || len(cs) == 0 || len(proof) == 0 || len(proof) > MaxProofBytes {
		return ErrRejected
	}
	_, err = r.call(ctx, request{Version: ProtocolVersion, Action: "verify", Proof: bytes.Clone(proof), Claims: cs})
	return err
}
func (r *Runner) VerifyDirect(ctx context.Context, claim Claim, signature []byte) error {
	if len(signature) != 7740 {
		return ErrRejected
	}
	_, err := r.call(ctx, request{Version: ProtocolVersion, Action: "verify_direct", Signatures: []Signature{{Claim: claim, Signature: bytes.Clone(signature)}}})
	return err
}

// VerifyXMSS verifies the actual carried leaf, as PQ97ce1a2d requires. It never
// substitutes a slot-derived leaf or silently accepts historical2404-byte data.
func (r *Runner) VerifyXMSS(ctx context.Context, key, message [32]byte, signature []byte) error {
	return r.verifyXMSS(ctx, key, message, signature, nil)
}
func (r *Runner) VerifyXMSSAt(ctx context.Context, key, message [32]byte, signature []byte, expected uint64) error {
	if expected > uint64(^uint32(0)) {
		return ErrRejected
	}
	leaf := uint32(expected)
	return r.verifyXMSS(ctx, key, message, signature, &leaf)
}
func (r *Runner) verifyXMSS(ctx context.Context, key, message [32]byte, signature []byte, expected *uint32) error {
	if len(signature) != XMSSSignatureBytes {
		return ErrRejected
	}
	_, err := r.call(ctx, request{Version: ProtocolVersion, Action: "verify_xmss", XMSS: &xmssInput{Key: key, Message: message, Signature: bytes.Clone(signature), ExpectedLeaf: expected}})
	return err
}
func (r *Runner) Prove(ctx context.Context, children []Artifact, signatures []Signature, keep []Claim) (Artifact, error) {
	if len(children) > 16 || len(signatures) > 256 || len(children)+len(signatures) == 0 {
		return Artifact{}, errors.New("native proving budget")
	}
	covered := make(map[Claim]struct{})
	ownedChildren := make([]Artifact, len(children))
	ownedSignatures := make([]Signature, len(signatures))
	for i, c := range children {
		cs, err := CanonicalClaims(c.Claims)
		if err != nil || len(cs) == 0 || len(c.Proof) == 0 || len(c.Proof) > MaxProofBytes {
			return Artifact{}, errors.New("native child budget")
		}
		ownedChildren[i] = Artifact{Proof: bytes.Clone(c.Proof), Claims: cs}
		for _, claim := range cs {
			covered[claim] = struct{}{}
		}
		if len(covered) > MaxClaims {
			return Artifact{}, errors.New("native covered claim budget")
		}
	}
	for i, s := range signatures {
		if len(s.Signature) != 7740 {
			return Artifact{}, ErrRejected
		}
		ownedSignatures[i] = Signature{Claim: s.Claim, Signature: bytes.Clone(s.Signature)}
		covered[s.Claim] = struct{}{}
	}
	var expected []Claim
	if keep == nil {
		for c := range covered {
			expected = append(expected, c)
		}
	} else {
		expected = keep
		for _, c := range keep {
			if _, ok := covered[c]; !ok {
				return Artifact{}, errors.New("uncovered native keep claim")
			}
		}
	}
	expected, err := CanonicalClaims(expected)
	if err != nil || len(expected) == 0 {
		return Artifact{}, errors.New("empty/oversized native keep")
	}
	ownedChildren, ownedSignatures, exact := r.preparedInputs(ownedChildren, ownedSignatures, expected)
	if exact != nil {
		return r.verifyPrepared(ctx, *exact, expected)
	}
	if r.prover != nil && r.prover.version == IncrementalProverVersion && len(ownedSignatures)+16*len(ownedChildren) > r.provingQuantum() {
		return r.proveTree(ctx, ownedChildren, ownedSignatures, expected)
	}
	req := request{Version: ProtocolVersion, Action: "prove", Children: ownedChildren, Signatures: ownedSignatures}
	if keep != nil || r.prover != nil && r.prover.version == IncrementalProverVersion {
		req.Keep = &expected
	}
	out, err := r.call(ctx, req)
	if err != nil {
		return Artifact{}, err
	}
	if len(out.Claims) != len(expected) {
		return Artifact{}, ErrUnavailable
	}
	for i, c := range expected {
		if out.Claims[i] != c {
			return Artifact{}, ErrUnavailable
		}
	}
	if err = r.Verify(ctx, out.Proof, expected); err != nil {
		return Artifact{}, fmt.Errorf("%w: generated proof failed local verification: %v", ErrUnavailable, err)
	}
	return Artifact{Proof: out.Proof, Claims: out.Claims}, nil
}

// LocalXMSSRunner exposes the actual locally owned SDK verifier for request
// contracts. Proof-only backends and test doubles do not establish XMSS authority.
func LocalXMSSRunner(backend NativeBackend) *Runner {
	runner, _ := backend.(*Runner)
	return runner
}
