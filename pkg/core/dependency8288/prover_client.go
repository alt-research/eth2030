package dependency8288

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

const ProverWorkerHeader = "X-Eth2030-Worker-Sha256"
const ProverBudgetHeader = "X-Eth2030-Prover-Budget-Ms"

// IndependentProverVersion separates the HTTP contract from local worker IPC.
// Prover revisions identify implementations; Profile and VerifyingKey identify proofs.
const IndependentProverVersion = 4
const IncrementalProverVersion = 5

type ProverStatus struct {
	Version             int      `json:"version"`
	ProofProtocol       uint32   `json:"proofProtocol"`
	Profile             string   `json:"profile"`
	VerifyingKey        [32]byte `json:"verifyingKey"`
	LeanVMRevision      string   `json:"leanVMRevision,omitempty"`
	ProverRevision      string   `json:"proverRevision,omitempty"`
	Backend             string   `json:"backend,omitempty"`
	WorkerSHA256        string   `json:"workerSHA256,omitempty"`
	Status              string   `json:"status"`
	ProofRequests       uint64   `json:"proofRequests"`
	CompletedProofs     uint64   `json:"completedProofs"`
	FailedProofs        uint64   `json:"failedProofs"`
	ActiveRequests      int      `json:"activeRequests"`
	Capacity            int      `json:"capacity"`
	ServiceEpoch        string   `json:"serviceEpoch,omitempty"`
	MaterialBytesLimit  int      `json:"materialBytesLimit,omitempty"`
	PendingJobsLimit    int      `json:"pendingJobsLimit,omitempty"`
	CancelledProofs     uint64   `json:"cancelledProofs,omitempty"`
	ExpiredProofs       uint64   `json:"expiredProofs,omitempty"`
	UploadedBytes       uint64   `json:"uploadedBytes,omitempty"`
	PublicMaterialCache bool     `json:"publicMaterialCache,omitempty"`
	WorkQuantum         int      `json:"workQuantum,omitempty"`
	SharedProofJobs     uint64   `json:"sharedProofJobs,omitempty"`
	ResolvedMaterials   uint64   `json:"resolvedMaterials,omitempty"`
	QueuedRequests      int      `json:"queuedRequests,omitempty"`
	OldestQueuedMs      float64  `json:"oldestQueuedMs,omitempty"`
	MaterialBytesInUse  int64    `json:"materialBytesInUse,omitempty"`
	WorkRate            int      `json:"workRate,omitempty"`
	WorkBurst           int      `json:"workBurst,omitempty"`
}

// RemoteProver supplies public proving material only. Runner still verifies
// every returned proof using its own immutable local SDK worker.
type RemoteProver struct {
	endpoint      string
	token         string
	worker        string
	version       int
	client        *http.Client
	hintsMu       sync.Mutex
	hints         map[string]bool
	hintOrder     []string
	epoch         string
	quantum       int
	releases      chan string
	releaseMu     sync.Mutex
	releaseWG     sync.WaitGroup
	releaseClosed bool
}

func validProverToken(token string) bool {
	raw, err := hex.DecodeString(token)
	return err == nil && len(raw) == 32 && len(token) == 64
}

func ReadProverTokenFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", errors.New("cannot open aggregation service token file")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 129))
	if err != nil || len(raw) > 128 {
		return "", errors.New("invalid aggregation service token file")
	}
	token := strings.TrimSpace(string(raw))
	if !validProverToken(token) {
		return "", errors.New("aggregation service token must contain 32 hex-encoded bytes")
	}
	return token, nil
}

func NewRemoteProver(endpoint, token, workerSHA256 string) (*RemoteProver, error) {
	return newRemoteProver(endpoint, token, workerSHA256, ProtocolVersion)
}

// NewIndependentRemoteProver accepts any implementation of the pinned proof
// profile. An optional reported build receipt is an operator check, not proof
// authority. Every result is still verified by Runner's own local executable.
func NewIndependentRemoteProver(endpoint, token, workerSHA256 string) (*RemoteProver, error) {
	return newRemoteProver(endpoint, token, workerSHA256, IndependentProverVersion)
}

func newRemoteProver(endpoint, token, workerSHA256 string, version int) (*RemoteProver, error) {
	parsed, err := url.Parse(endpoint)
	digest, digestErr := hex.DecodeString(workerSHA256)
	validReceipt := digestErr == nil && (len(digest) == 32 || version >= IndependentProverVersion && workerSHA256 == "")
	if err != nil || parsed == nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		(parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" ||
		parsed.Opaque != "" || parsed.RawPath != "" || parsed.ForceQuery ||
		!validProverToken(token) || !validReceipt {
		return nil, errors.New("invalid aggregation service endpoint, token or worker receipt")
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DisableCompression:    true,
		MaxIdleConnsPerHost:   2,
		ResponseHeaderTimeout: 2 * time.Minute,
		IdleConnTimeout:       30 * time.Second,
	}
	prover := &RemoteProver{
		endpoint: strings.TrimRight(parsed.String(), "/"), token: token, worker: hex.EncodeToString(digest), version: version,
		client: &http.Client{
			Transport: transport, Timeout: 2 * time.Minute,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	if version == IncrementalProverVersion {
		prover.startReleases()
	}
	return prover, nil
}

func (p *RemoteProver) request(ctx context.Context, method, path string, input []byte) ([]byte, string, error) {
	request, err := http.NewRequestWithContext(ctx, method, p.endpoint+path, bytes.NewReader(input))
	if err != nil {
		return nil, "", ErrUnavailable
	}
	request.Header.Set("Authorization", "Bearer "+p.token)
	request.Header.Set("Content-Type", "application/json")
	if p.version == IncrementalProverVersion && path == "/v5/materials" {
		request.Header.Set("Content-Type", "application/octet-stream")
	}
	if p.version >= IndependentProverVersion {
		budget := 2 * time.Minute
		if deadline, ok := ctx.Deadline(); ok {
			budget = min(budget, time.Until(deadline))
		}
		if budget < time.Millisecond {
			return nil, "", ErrUnavailable
		}
		request.Header.Set(ProverBudgetHeader, strconv.FormatInt(budget.Milliseconds(), 10))
	}
	response, err := p.client.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("%w: aggregation service transport", ErrUnavailable)
	}
	defer response.Body.Close()
	receipt := response.Header.Get(ProverWorkerHeader)
	digest, digestErr := hex.DecodeString(receipt)
	validReceipt := digestErr == nil && len(digest) == 32 && hex.EncodeToString(digest) == receipt ||
		p.version >= IndependentProverVersion && p.worker == "" && receipt == ""
	if response.StatusCode != http.StatusOK || !validReceipt || (p.worker != "" && receipt != p.worker) ||
		response.ContentLength > MaxResponseBytes {
		return nil, "", &proverHTTPError{status: response.StatusCode}
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, MaxResponseBytes+1))
	if err != nil || len(raw) > MaxResponseBytes {
		return nil, "", fmt.Errorf("%w: aggregation service response budget", ErrUnavailable)
	}
	return raw, receipt, nil
}

func (p *RemoteProver) Ready(ctx context.Context) error {
	_, err := p.Status(ctx)
	return err
}

func (p *RemoteProver) Status(ctx context.Context) (ProverStatus, error) {
	raw, receipt, err := p.request(ctx, http.MethodGet, p.readyPath(), nil)
	var status ProverStatus
	if err != nil {
		return status, err
	}
	if err := strictJSON(raw, &status); err != nil || status.Version != p.version ||
		status.ProofProtocol != ProofProtocol || status.Profile != Profile || status.VerifyingKey != [32]byte(types.HexToHash(VerificationKeyHex)) || status.WorkerSHA256 != receipt || status.Status != "ready" {
		return status, fmt.Errorf("%w: aggregation service readiness identity", ErrUnavailable)
	}
	if p.version == ProtocolVersion && (status.LeanVMRevision != LeanVMRevision || status.ProverRevision != "") ||
		p.version >= IndependentProverVersion && (status.LeanVMRevision != "" || !validProverRevision(status.ProverRevision)) {
		return status, fmt.Errorf("%w: aggregation service build metadata", ErrUnavailable)
	}
	if p.version == IncrementalProverVersion {
		if !validServiceEpoch(status.ServiceEpoch) {
			return status, ErrUnavailable
		}
		if status.WorkQuantum < 32 || status.WorkQuantum > 256 {
			return status, ErrUnavailable
		}
		p.setEpoch(status.ServiceEpoch)
		p.hintsMu.Lock()
		p.quantum = min(64, status.WorkQuantum)
		p.hintsMu.Unlock()
	}
	return status, nil
}

func validProverRevision(revision string) bool {
	if len(revision) > 128 {
		return false
	}
	for _, c := range revision {
		if c < ' ' || c > '~' {
			return false
		}
	}
	return true
}

type independentProofResponse struct {
	Version        int
	ProofProtocol  int
	Profile        string
	VerifyingKey   [32]byte
	ProverRevision string
	WorkerSHA256   string
	Status         string
	Proof          []byte
	Claims         []Claim
}

func (p *RemoteProver) prove(ctx context.Context, input request, vk [32]byte) (Artifact, error) {
	if p.version == IncrementalProverVersion {
		return p.proveV5(ctx, input, vk)
	}
	input.Version = p.version
	raw, err := json.Marshal(input)
	if err != nil || len(raw) > MaxRequestBytes {
		return Artifact{}, ErrUnavailable
	}
	path := "/v3/proofs"
	if p.version == IndependentProverVersion {
		path = "/v4/proofs"
	}
	raw, receipt, err := p.request(ctx, http.MethodPost, path, raw)
	if err != nil {
		return Artifact{}, err
	}
	var artifact Artifact
	if p.version == IndependentProverVersion {
		var out independentProofResponse
		if err := strictJSON(raw, &out); err != nil || out.Version != IndependentProverVersion ||
			out.ProofProtocol != ProofProtocol || out.Profile != Profile || out.VerifyingKey != vk ||
			out.WorkerSHA256 != receipt || !validProverRevision(out.ProverRevision) || out.Status != "proved" {
			return Artifact{}, fmt.Errorf("%w: independent prover response", ErrUnavailable)
		}
		artifact = Artifact{Proof: out.Proof, Claims: out.Claims}
	} else {
		var out response
		if err := strictJSON(raw, &out); err != nil || out.Version != ProtocolVersion || out.LeanVMRevision != LeanVMRevision ||
			out.ProofProtocol != ProofProtocol || out.Profile != Profile || out.VerifyingKey != vk || out.Status != "proved" {
			return Artifact{}, fmt.Errorf("%w: legacy prover response", ErrUnavailable)
		}
		artifact = Artifact{Proof: out.Proof, Claims: out.Claims}
	}
	if len(artifact.Proof) == 0 || len(artifact.Proof) > MaxProofBytes || len(artifact.Claims) == 0 || len(artifact.Claims) > MaxClaims {
		return Artifact{}, fmt.Errorf("%w: prover output budget", ErrUnavailable)
	}
	return artifact, nil
}

func (p *RemoteProver) Close() {
	if p.releases != nil {
		p.releaseMu.Lock()
		if !p.releaseClosed {
			p.releaseClosed = true
			close(p.releases)
		}
		p.releaseMu.Unlock()
		p.releaseWG.Wait()
	}
	p.client.CloseIdleConnections()
}

func encodeProverResponse(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil || len(raw) > MaxResponseBytes {
		return nil, ErrUnavailable
	}
	return raw, nil
}
