package public8288

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"testing"
	"testing/iotest"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, e := os.ReadFile("../../research/public8288/fixtures/" + name)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func corpus(t *testing.T) ([]byte, []byte) {
	t.Helper()
	b := fixture(t, "records.bin")
	var claims []byte
	for i := 0; i < len(b); i += recordSize {
		claims = append(claims, b[i:i+claimSize]...)
	}
	return b, claims
}

func dependencies(t *testing.T) []byte {
	t.Helper()
	_, claims := corpus(t)
	var out []byte
	for i := 0; i < len(claims); i += claimSize {
		out = append(out, make([]byte, 18)...)
		out = append(out, 0x81, 0xa3, 36, 32)
		out = append(out, claims[i:i+68]...)
	}
	return out
}
func TestPinsAndClaims(t *testing.T) {
	var pin struct {
		Format             string `json:"format_id"`
		Package            string `json:"nuget_sha256"`
		Guest              string
		Protocol, Revision int
	}
	b, err := os.ReadFile("../../research/public8288/profile.json")
	if err != nil || json.Unmarshal(b, &pin) != nil || pin.Format != formatID || pin.Guest != guest || pin.Package != packageSHA || pin.Protocol != 6 || pin.Revision != 3 {
		t.Fatal("pin drift", err)
	}
	_, claims := corpus(t)
	deps := dependencies(t)
	got, err := Project(deps)
	if err != nil || !bytes.Equal(got, claims) {
		t.Fatal(err)
	}
	for _, i := range []int{0, 18, 19, 20, 21} {
		bad := bytes.Clone(deps)
		bad[i] ^= 1
		if _, e := Project(bad); !errors.Is(e, ErrRejected) {
			t.Fatal("accepted verifier or length", i)
		}
	}
	for _, d := range [][]byte{deps[1:], make([]byte, 96), append(bytes.Clone(deps), deps[:90]...), bytes.Repeat(deps[:90], 2)} {
		if _, e := Project(d); !errors.Is(e, ErrRejected) {
			t.Fatal("accepted malformed projection")
		}
	}
	bad := bytes.Clone(claims)
	bad[71] = 1
	for _, invalid := range [][]byte{nil, claims[1:], bad, make([]byte, 72), bytes.Repeat(claims[:72], 2), append(bytes.Clone(claims), claims[:72]...)} {
		if canonical(invalid) {
			t.Fatal("invalid claim list")
		}
	}
	cfg := Config{Package: "../../research/public8288/profile.json", Scope: [32]byte{1}, Generation: 1, Backend: "metal", Socket: "/unused"}
	if _, e := New(cfg); !errors.Is(e, ErrUnavailable) {
		t.Fatal("untrusted library", e)
	}
}

func TestInputLimits(t *testing.T) {
	ctx := t.Context()
	c := &Client{local: new(Verifier)}
	raw, claims := corpus(t)
	if e := c.validate(ctx, claims, nil, make([]Artifact, 17)); e != ErrBounds {
		t.Fatal(e)
	}
	if e := c.validate(ctx, claims, bytes.Repeat(raw, 17), []Artifact{{}}); e != ErrBounds {
		t.Fatal(e)
	}
	if e := c.validate(ctx, claims, raw[:recordSize], nil); e != ErrRejected {
		t.Fatal(e)
	}
	if e := c.validate(ctx, claims, raw[1:], nil); e != ErrRejected {
		t.Fatal(e)
	}
	if e := c.local.Verify(ctx, Artifact{claims, make([]byte, maxProof+1)}); e != ErrRejected {
		t.Fatal(e)
	}
	if e := c.local.VerifyCommitments(ctx, nil, nil, keccak(nil), keccak(nil)); e != nil {
		t.Fatal(e)
	}
	if e := c.local.VerifyCommitments(ctx, nil, []byte{1}, keccak(nil), keccak([]byte{1})); e != ErrRejected {
		t.Fatal(e)
	}
	if e := c.local.VerifyCommitments(ctx, dependencies(t), nil, keccak(dependencies(t)), keccak(nil)); e != ErrRejected {
		t.Fatal(e)
	}
}

// Serve an already negotiated connection, inspecting complete bounded frames.
func scripted(t *testing.T, respond func([]byte) []byte) *session {
	t.Helper()
	a, b := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer b.Close()
		for {
			req, e := receive(b, frameLimit)
			if e != nil {
				return
			}
			reply := respond(req)
			if reply == nil || send(b, blob(nil, reply)) != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { a.Close(); <-done })
	return &session{Conn: a, token: [16]byte{19}}
}
func response(req []byte, code, trees uint32, body []byte) []byte {
	header := append([]byte("RES3"), req[4:24]...)
	return append(be.AppendUint32(be.AppendUint32(header, code), trees), body...)
}

func TestFrameFailures(t *testing.T) {
	if _, e := receive(bytes.NewReader(be.AppendUint32(nil, replyLimit+1)), replyLimit); e != errProtocol {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		label  string
		code   uint32
		offset int
		want   error
	}{
		{"token", 0, 5, errProtocol}, {"sequence", 0, 23, errProtocol}, {"prefix", 0, 0, errProtocol},
		{"unknown", 8, -1, errProtocol}, {"cancelled", 7, -1, ErrUnavailable}, {"busy", 5, -1, ErrUnavailable}, {"expired", 2, -1, ErrUnavailable},
		{"unavailable", 3, -1, ErrUnavailable}, {"provider invalid", 1, -1, ErrUnavailable}, {"ticket", 6, -1, errDisconnected},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s := scripted(t, func(req []byte) []byte {
				b := response(req, tc.code, 0, nil)
				if tc.offset >= 0 {
					b[tc.offset] ^= 1
				}
				return b
			})
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			if _, _, e := s.call(ctx, "INV3", nil); !errors.Is(e, tc.want) || errors.Is(e, ErrRejected) {
				t.Fatal(e)
			}
		})
	}
}

func TestCanceledTransferAndGate(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	defer a.Close()
	s := session{Conn: a}
	ctx, cancel := context.WithCancel(t.Context())
	started := make(chan struct{})
	go func() { close(started); cancel() }()
	<-started
	if _, err := s.exchange(ctx, []byte("blocked")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	c := Client{gate: make(chan struct{}, 1)}
	c.gate <- struct{}{}
	if e := c.acquire(ctx); e != context.Canceled {
		t.Fatal(e)
	}
}

func TestInventoryAndSelectionFaults(t *testing.T) {
	raw, claims := corpus(t)
	for _, tc := range []string{"short", "padding", "ticket", "trees", "reference", "oversized", "hit-merge"} {
		t.Run(tc, func(t *testing.T) {
			c := Client{cfg: Config{Backend: "metal"}}
			c.conn = scripted(t, func(req []byte) []byte {
				switch string(req[:4]) {
				case "INV3":
					inv := make([]byte, 19)
					if tc == "short" {
						inv = inv[:18]
					}
					if tc == "padding" {
						inv[18] = 2
					}
					return response(req, 0, 0, inv)
				case "PRE3":
					n, trees := 16, uint32(1)
					if tc == "ticket" {
						n = 15
					}
					if tc == "trees" {
						trees = 0
					}
					return response(req, 0, trees, make([]byte, n))
				case "SEL3":
					data := make([]byte, 25)
					if tc == "oversized" {
						data = make([]byte, maxProof+25)
					}
					if tc == "reference" {
						data[19] = 2
					}
					if tc == "hit-merge" {
						data[19] = 1
						data[15] = 1
					}
					return response(req, 0, 1, data)
				}
				return nil
			})
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			more := append(bytes.Clone(raw), raw[:recordSize]...)
			if _, e := c.selectProof(ctx, claims, more, new(Stats), true); !errors.Is(e, errProtocol) || c.conn != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestScopeAndBoundedCache(t *testing.T) {
	cfg := Config{CacheDir: t.TempDir()}
	c := Client{cfg: cfg}
	for i := 0; i < 100; i++ {
		c.store([]byte{byte(i)}, []byte{byte(i)})
	}
	files, err := os.ReadDir(cfg.CacheDir)
	if err != nil || len(files) > 32 || !bytes.Equal(c.cached([]byte{99}), []byte{99}) {
		t.Fatal(len(files), err)
	}
	reopened := Client{cfg: cfg}
	if !bytes.Equal(reopened.cached([]byte{99}), []byte{99}) {
		t.Fatal("missing disk proof on reopen")
	}
	c.cfg.Scope[0] = 1
	if c.cached([]byte{99}) != nil {
		t.Fatal("cross-scope cache hit")
	}
}

func TestCacheCollisionSkipsProofBody(t *testing.T) {
	id := bytes.Repeat([]byte{1}, 32)
	fragmented := iotest.OneByteReader(bytes.NewReader(append(bytes.Clone(id), 7)))
	if !bytes.Equal(readCacheSlot(fragmented, id), []byte{7}) {
		t.Fatal("short read lost cached proof")
	}
	body := bytes.Repeat([]byte{2}, maxProof)
	reader := bytes.NewReader(append(bytes.Clone(id), body...))
	wrong := bytes.Clone(id)
	wrong[len(wrong)-1] ^= 1
	if readCacheSlot(reader, wrong) != nil || reader.Len() != maxProof {
		t.Fatal("cache collision consumed proof bytes")
	}
	for _, data := range [][]byte{id[:31], id, append(append(bytes.Clone(id), body...), 1)} {
		if readCacheSlot(bytes.NewReader(data), id) != nil {
			t.Fatal("accepted malformed cache slot", len(data))
		}
	}
	if got := readCacheSlot(bytes.NewReader(append(bytes.Clone(id), body...)), id); !bytes.Equal(got, body) {
		t.Fatal("rejected maximum-sized cached proof")
	}
}

func TestPublicRecoveryRequiresCUDAAndPair(t *testing.T) {
	for _, cfg := range []Config{{Backend: "cpu", Session: "liv3"}, {Backend: "cuda"}, {Backend: "cuda", Session: "liv3"}} {
		for _, n := range []int{0, 1, 2, 3} {
			if n == 2 && cfg.Backend == "cuda" && cfg.Session != "" {
				continue
			}
			client := &Client{cfg: cfg}
			if _, err := client.RecoverPair(context.Background(), nil, make([]Artifact, n)); !errors.Is(err, ErrRejected) {
				t.Fatal(cfg, n, err)
			}
		}
	}
}

func TestCheckRecursiveTwoLanesAndCancellation(t *testing.T) {
	children := make([]Artifact, 16)
	for i := range children {
		children[i].Proof = []byte{byte(i)}
	}
	var seen [2][]byte
	checker := func(lane int) func(context.Context, Artifact) error {
		return func(ctx context.Context, a Artifact) error { seen[lane] = append(seen[lane], a.Proof[0]); return nil }
	}
	if err := checkRecursive(t.Context(), children, checker(0), checker(1)); err != nil {
		t.Fatal(err)
	}
	for i := range children {
		if seen[i%2][i/2] != byte(i) {
			t.Fatal("incorrect lane or skipped proof", seen)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	other := make(chan struct{})
	stopped := make(chan struct{})
	err := checkRecursive(ctx, children, func(ctx context.Context, a Artifact) error {
		select {
		case <-other:
			return ErrRejected
		case <-ctx.Done():
			return ctx.Err()
		}
	}, func(ctx context.Context, a Artifact) error {
		close(other)
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	})
	if !errors.Is(err, ErrRejected) {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("returned before sibling stopped")
	}
}

func TestConcurrentRecursiveRejectsMalformedOrBlockedJob(t *testing.T) {
	_, claims := corpus(t)
	c := &Client{validationGate: make(chan struct{}, 1)}
	c.validationGate <- struct{}{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	input := []Artifact{{Claims: claims, Proof: []byte{1}}}
	if err := c.validateInputs(ctx, claims, nil, input, true); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := c.validateInputs(ctx, claims, nil, make([]Artifact, 17), true); !errors.Is(err, ErrBounds) {
		t.Fatal(err)
	}
	if err := c.validateInputs(ctx, claims, nil, []Artifact{{Claims: claims[:72], Proof: []byte{1}}}, true); !errors.Is(err, ErrRejected) {
		t.Fatal("uncovered claim", err)
	}
	for _, a := range []Artifact{{Claims: claims}, {Claims: claims[:71], Proof: []byte{1}}, {Claims: claims, Proof: make([]byte, maxProof+1)}} {
		if err := c.validateInputs(ctx, claims, nil, []Artifact{a}, true); !errors.Is(err, ErrRejected) {
			t.Fatal(err)
		}
	}
}
