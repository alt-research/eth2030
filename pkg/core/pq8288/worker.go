// Package pq8288 integrates the explicitly private fresh-genesis 8288 profile.
// Native proving runs in disposable workers so cancellation terminates actual
// native computation and releases its allocator, rather than abandoning a goroutine.
package pq8288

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
)

// ProtocolVersion is the local helper protocol, independent of leanVM proof version 1.
// Version 2 requires direct XMSS ownership verification for post-PQ requests.
const ProtocolVersion = 2
const LeanVMRevision = "17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b"
const MaxRequestBytes = 64 << 20 // Local worker budget, not a consensus limit.
const MaxResponseBytes = 2 << 20
const MaxProofBytes = 1 << 20
const MaxClaims = 87381

var ErrUnavailable = errors.New("PQ8288 worker unavailable")
var ErrRejected = errors.New("PQ8288 cryptographic verification rejected")
var ErrBusy = errors.New("PQ8288 worker admission budget exhausted")

type Claim struct{ Key, Message [32]byte }
type Signature struct {
	Claim     Claim
	Signature []byte
}
type Artifact struct {
	Proof  []byte
	Claims []Claim
}
type Request struct {
	Version    int
	Action     string
	Proof      []byte      `json:",omitempty"`
	Claims     []Claim     `json:",omitempty"`
	Children   []Artifact  `json:",omitempty"`
	Signatures []Signature `json:",omitempty"`
	Keep       []Claim     `json:",omitempty"`
}
type Response struct {
	Version        int
	LeanVMRevision string
	Status         string
	Proof          []byte  `json:",omitempty"`
	Claims         []Claim `json:",omitempty"`
}

// ReadRequest preflights bytes before JSON allocation. The protocol is local;
// requests contain only public proof material, never signing keys or commands.
func ReadRequest(reader io.Reader) (Request, error) {
	var request Request
	raw, err := io.ReadAll(io.LimitReader(reader, MaxRequestBytes+1))
	if err != nil {
		return request, err
	}
	if len(raw) > MaxRequestBytes {
		return request, errors.New("worker input byte budget")
	}
	if err := strictJSON(raw, &request); err != nil {
		return request, err
	}
	if err := ValidateRequest(request); err != nil {
		return request, err
	}
	return request, nil
}
func strictJSON(raw []byte, out any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("trailing worker JSON")
	}
	return nil
}
func ValidateRequest(request Request) error {
	if request.Version != ProtocolVersion {
		return errors.New("unknown worker protocol")
	}
	if len(request.Claims) > MaxClaims || len(request.Keep) > MaxClaims || len(request.Children) > 16 || len(request.Signatures) > 256 || len(request.Proof) > MaxProofBytes {
		return errors.New("worker request budget")
	}
	for _, child := range request.Children {
		if len(child.Proof) == 0 || len(child.Proof) > MaxProofBytes || len(child.Claims) > MaxClaims {
			return errors.New("worker child budget")
		}
	}
	expectedSignatureBytes := 7740
	if request.Action == "verify_xmss" {
		expectedSignatureBytes = 2404
	}
	for _, signature := range request.Signatures {
		if len(signature.Signature) != expectedSignatureBytes {
			return errors.New("worker signature length")
		}
	}
	switch request.Action {
	case "ready":
		if len(request.Proof)+len(request.Claims)+len(request.Children)+len(request.Signatures)+len(request.Keep) != 0 {
			return errors.New("ready request has crypto inputs")
		}
	case "verify":
		if len(request.Proof) == 0 || len(request.Claims) == 0 || len(request.Children)+len(request.Signatures)+len(request.Keep) != 0 {
			return errors.New("invalid verify request")
		}
	case "verify_xmss":
		if len(request.Signatures) != 1 || len(request.Proof)+len(request.Claims)+len(request.Children)+len(request.Keep) != 0 {
			return errors.New("invalid XMSS verification request")
		}
	case "prove":
		if request.Keep != nil && len(request.Keep) == 0 {
			return errors.New("empty exact proving statement")
		}
		if len(request.Proof)+len(request.Claims) != 0 || len(request.Children)+len(request.Signatures) == 0 {
			return errors.New("invalid prove request")
		}
	default:
		return errors.New("unknown worker action")
	}
	return nil
}

// Runner owns an immutable executable copy pinned by its caller's build receipt.
// It admits at most maxJobs concurrent processes, with no waiting job queue.
type Runner struct {
	binary       string
	workerSHA256 string
	prover       *RemoteProver
	directory    string
	slots        chan struct{}
	ctx          context.Context
	cancel       context.CancelFunc
	mu           sync.Mutex
	closed       bool
	jobs         sync.WaitGroup
}

func NewRunner(binary, expectedSHA256 string, maxJobs int) (*Runner, error) {
	return NewRunnerWithProver(binary, expectedSHA256, maxJobs, nil)
}

func NewRunnerWithProver(binary, expectedSHA256 string, maxJobs int, prover *RemoteProver) (*Runner, error) {
	expected, err := hex.DecodeString(expectedSHA256)
	if err != nil || len(expected) != sha256.Size || maxJobs < 1 || maxJobs > 16 {
		return nil, errors.New("invalid pinned worker configuration")
	}
	if prover != nil && prover.worker != hex.EncodeToString(expected) {
		return nil, errors.New("aggregation service and local worker receipts differ")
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
	directory, err := os.MkdirTemp("", "eth2030-pq8288-worker-")
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			os.RemoveAll(directory)
		}
	}()
	path := filepath.Join(directory, "worker")
	output, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0500)
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(output, hash), io.LimitReader(source, (512<<20)+1))
	closeErr := output.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if !bytes.Equal(hash.Sum(nil), expected) {
		return nil, errors.New("worker executable checksum differs from build receipt")
	}
	ctx, cancel := context.WithCancel(context.Background())
	success = true
	return &Runner{binary: path, workerSHA256: hex.EncodeToString(expected), prover: prover,
		directory: directory, slots: make(chan struct{}, maxJobs), ctx: ctx, cancel: cancel}, nil
}
func (r *Runner) Close() {
	r.mu.Lock()
	r.closed = true
	r.cancel()
	r.mu.Unlock()
	r.jobs.Wait()
	if r.prover != nil {
		r.prover.Close()
	}
	os.RemoveAll(r.directory)
}

type boundedOutput struct {
	bytes.Buffer
	limit int
}

func (b *boundedOutput) Write(data []byte) (int, error) {
	if len(data) > b.limit-b.Len() {
		return 0, errors.New("worker output byte budget")
	}
	return b.Buffer.Write(data)
}

type discardedOutput struct{ remaining int }

func (b *discardedOutput) Write(data []byte) (int, error) {
	n := len(data)
	b.remaining = max(0, b.remaining-n)
	return n, nil
}

func (r *Runner) call(ctx context.Context, request Request) (Response, error) {
	var response Response
	if err := ValidateRequest(request); err != nil {
		return response, err
	}
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return response, ErrUnavailable
	}
	select {
	case r.slots <- struct{}{}:
	default:
		r.mu.Unlock()
		return response, fmt.Errorf("%w: %w", ErrUnavailable, ErrBusy)
	}
	r.jobs.Add(1)
	r.mu.Unlock()
	defer func() { <-r.slots; r.jobs.Done() }()
	job, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	stop := context.AfterFunc(r.ctx, cancel)
	defer stop()
	raw, err := json.Marshal(request)
	if err != nil || len(raw) > MaxRequestBytes {
		return response, fmt.Errorf("%w: worker input budget", ErrUnavailable)
	}
	var encoded []byte
	if request.Action == "prove" && r.prover != nil {
		encoded, err = r.prover.prove(job, raw)
		if err != nil {
			return response, err
		}
	} else {
		output := &boundedOutput{limit: MaxResponseBytes}
		command := exec.CommandContext(job, r.binary, "--serve-one")
		command.Stdin = bytes.NewReader(raw)
		command.Stdout = output
		command.Stderr = &discardedOutput{remaining: 4096}
		if err := command.Run(); err != nil {
			return response, fmt.Errorf("%w: worker process: %v", ErrUnavailable, err)
		}
		encoded = output.Bytes()
	}
	if err := strictJSON(encoded, &response); err != nil {
		return response, fmt.Errorf("%w: worker response: %v", ErrUnavailable, err)
	}
	if response.Version != ProtocolVersion || response.LeanVMRevision != LeanVMRevision || len(response.Proof) > MaxProofBytes || len(response.Claims) > MaxClaims {
		return response, fmt.Errorf("%w: worker response identity or budget", ErrUnavailable)
	}
	switch response.Status {
	case "invalid":
		if request.Action == "verify" || request.Action == "verify_xmss" {
			return response, ErrRejected
		}
		return response, fmt.Errorf("%w: proving input rejected", ErrUnavailable)
	case "unavailable":
		return response, ErrUnavailable
	case "ready":
		if request.Action != "ready" {
			return response, ErrUnavailable
		}
	case "valid":
		if request.Action != "verify" && request.Action != "verify_xmss" {
			return response, ErrUnavailable
		}
	case "proved":
		if request.Action != "prove" || len(response.Proof) == 0 || len(response.Claims) == 0 {
			return response, ErrUnavailable
		}
	default:
		return response, ErrUnavailable
	}
	return response, nil
}

// Ready checks local consensus verification. Proof generation availability is
// monitored separately and cannot prevent a verifier-only retained restart.
func (r *Runner) Ready(ctx context.Context) error {
	_, err := r.call(ctx, Request{Version: ProtocolVersion, Action: "ready"})
	return err
}
func (r *Runner) Verify(ctx context.Context, proof []byte, claims []Claim) error {
	_, err := r.call(ctx, Request{Version: ProtocolVersion, Action: "verify", Proof: proof, Claims: claims})
	return err
}

// VerifyXMSS verifies the supplied leaf carried by the actual signature. It
// neither substitutes a SPHINCS aggregate nor forces an already-used leaf zero.
func (r *Runner) VerifyXMSS(ctx context.Context, key, message [32]byte, signature []byte) error {
	if len(signature) != 2404 {
		return ErrRejected
	}
	_, err := r.call(ctx, Request{Version: ProtocolVersion, Action: "verify_xmss", Signatures: []Signature{{Claim: Claim{Key: key, Message: message}, Signature: signature}}})
	return err
}

func canonicalClaims(input []Claim) ([]Claim, error) {
	if len(input) > MaxClaims {
		return nil, errors.New("worker claim budget")
	}
	out := append([]Claim(nil), input...)
	for _, c := range out {
		if c.Key == ([32]byte{}) {
			return nil, errors.New("zero worker key")
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if n := bytes.Compare(out[i].Message[:], out[j].Message[:]); n != 0 {
			return n < 0
		}
		return bytes.Compare(out[i].Key[:], out[j].Key[:]) < 0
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
func (r *Runner) Prove(ctx context.Context, children []Artifact, signatures []Signature, keep []Claim) (Artifact, error) {
	request := Request{Version: ProtocolVersion, Action: "prove", Children: children, Signatures: signatures, Keep: keep}
	if err := ValidateRequest(request); err != nil {
		return Artifact{}, err
	}
	covered := make(map[Claim]struct{})
	for _, child := range children {
		for _, c := range child.Claims {
			covered[c] = struct{}{}
		}
		if len(covered) > MaxClaims {
			return Artifact{}, ErrUnavailable
		}
	}
	for _, s := range signatures {
		covered[s.Claim] = struct{}{}
	}
	var expected []Claim
	if keep != nil {
		expected = keep
		for _, c := range keep {
			if _, ok := covered[c]; !ok {
				return Artifact{}, errors.New("uncovered proving claim")
			}
		}
	} else {
		for c := range covered {
			expected = append(expected, c)
		}
	}
	expected, err := canonicalClaims(expected)
	if err != nil {
		return Artifact{}, err
	}
	response, err := r.call(ctx, request)
	if err != nil {
		return Artifact{}, err
	}
	if len(response.Claims) != len(expected) {
		return Artifact{}, fmt.Errorf("%w: worker changed proving statement", ErrUnavailable)
	}
	for i, c := range expected {
		if response.Claims[i] != c {
			return Artifact{}, fmt.Errorf("%w: worker changed proving statement", ErrUnavailable)
		}
	}
	if err := r.Verify(ctx, response.Proof, expected); err != nil {
		if r.prover != nil {
			return Artifact{}, fmt.Errorf("%w: aggregation service proof failed local verification", ErrUnavailable)
		}
		return Artifact{}, err
	}
	return Artifact{Proof: response.Proof, Claims: response.Claims}, nil
}
