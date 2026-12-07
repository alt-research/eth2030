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
	"strings"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

const ProverWorkerHeader = "X-Eth2030-Worker-Sha256"

type ProverStatus struct {
	Version         int      `json:"version"`
	ProofProtocol   uint32   `json:"proofProtocol"`
	Profile         string   `json:"profile"`
	VerifyingKey    [32]byte `json:"verifyingKey"`
	LeanVMRevision  string   `json:"leanVMRevision"`
	WorkerSHA256    string   `json:"workerSHA256"`
	Status          string   `json:"status"`
	ProofRequests   uint64   `json:"proofRequests"`
	CompletedProofs uint64   `json:"completedProofs"`
	FailedProofs    uint64   `json:"failedProofs"`
	ActiveRequests  int      `json:"activeRequests"`
	Capacity        int      `json:"capacity"`
}

// RemoteProver supplies public proving material only. Runner still verifies
// every returned proof using its own immutable local SDK worker.
type RemoteProver struct {
	endpoint string
	token    string
	worker   string
	client   *http.Client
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
	parsed, err := url.Parse(endpoint)
	digest, digestErr := hex.DecodeString(workerSHA256)
	if err != nil || parsed == nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		(parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" ||
		parsed.Opaque != "" || parsed.RawPath != "" || parsed.ForceQuery ||
		!validProverToken(token) || digestErr != nil || len(digest) != 32 {
		return nil, errors.New("invalid aggregation service endpoint, token or worker receipt")
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DisableCompression:    true,
		MaxIdleConnsPerHost:   2,
		ResponseHeaderTimeout: 2 * time.Minute,
		IdleConnTimeout:       30 * time.Second,
	}
	return &RemoteProver{
		endpoint: strings.TrimRight(parsed.String(), "/"), token: token, worker: hex.EncodeToString(digest),
		client: &http.Client{
			Transport: transport, Timeout: 2 * time.Minute,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (p *RemoteProver) request(ctx context.Context, method, path string, input []byte) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, method, p.endpoint+path, bytes.NewReader(input))
	if err != nil {
		return nil, ErrUnavailable
	}
	request.Header.Set("Authorization", "Bearer "+p.token)
	request.Header.Set("Content-Type", "application/json")
	response, err := p.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: aggregation service transport", ErrUnavailable)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get(ProverWorkerHeader) != p.worker ||
		response.ContentLength > MaxResponseBytes {
		return nil, fmt.Errorf("%w: aggregation service status or worker receipt", ErrUnavailable)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, MaxResponseBytes+1))
	if err != nil || len(raw) > MaxResponseBytes {
		return nil, fmt.Errorf("%w: aggregation service response budget", ErrUnavailable)
	}
	return raw, nil
}

func (p *RemoteProver) Ready(ctx context.Context) error {
	_, err := p.Status(ctx)
	return err
}

func (p *RemoteProver) Status(ctx context.Context) (ProverStatus, error) {
	raw, err := p.request(ctx, http.MethodGet, "/readyz", nil)
	var status ProverStatus
	if err != nil {
		return status, err
	}
	if err := strictJSON(raw, &status); err != nil || status.Version != ProtocolVersion ||
		status.LeanVMRevision != LeanVMRevision || status.ProofProtocol != ProofProtocol || status.Profile != Profile || status.VerifyingKey != [32]byte(types.HexToHash(VerificationKeyHex)) || status.WorkerSHA256 != p.worker || status.Status != "ready" {
		return status, fmt.Errorf("%w: aggregation service readiness identity", ErrUnavailable)
	}
	return status, nil
}

func (p *RemoteProver) prove(ctx context.Context, input []byte) ([]byte, error) {
	return p.request(ctx, http.MethodPost, "/v3/proofs", input)
}

func (p *RemoteProver) Close() { p.client.CloseIdleConnections() }

func encodeProverResponse(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil || len(raw) > MaxResponseBytes {
		return nil, ErrUnavailable
	}
	return raw, nil
}
