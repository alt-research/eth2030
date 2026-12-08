package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

type walletPublic struct {
	SDK       string     `json:"sdk_revision"`
	PublicKey types.Hash `json:"public_key"`
}
type boundedOutput struct{ bytes.Buffer }

func (w *boundedOutput) Write(b []byte) (int, error) {
	if len(b) > 32<<10-w.Len() {
		return 0, errors.New("offline helper output budget")
	}
	return w.Buffer.Write(b)
}

func offline(ctx context.Context, binary, digest, action string, input []byte, out any) error {
	if len(digest) != 64 || strings.ToLower(digest) != digest {
		return errors.New("require lowercase offline helper SHA256")
	}
	expected, err := hex.DecodeString(digest)
	if err != nil {
		return err
	}
	f, err := os.Open(binary)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
		return errors.New("offline helper must be an executable regular file")
	}
	// Execute an immutable private copy, never a changed path after hash check.
	directory, err := os.MkdirTemp("", "eth2030-offline-signer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	copyPath := filepath.Join(directory, "signer")
	copyFile, err := os.OpenFile(copyPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0500)
	if err != nil {
		return err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(copyFile, hash), f)
	if err = errors.Join(copyErr, copyFile.Close()); err != nil {
		return err
	}
	if !bytes.Equal(hash.Sum(nil), expected) {
		return errors.New("offline helper SHA256 mismatch")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, copyPath, action)
	cmd.Stdin = bytes.NewReader(input)
	cmd.WaitDelay = time.Second
	var output boundedOutput
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return errors.New("offline SDK helper failed or timed out")
	}
	decoder := json.NewDecoder(bytes.NewReader(output.Bytes()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return errors.New("invalid offline SDK helper response")
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return errors.New("trailing offline SDK helper response")
	}
	return nil
}
func createWallet(ctx context.Context, binary, digest, output string) error {
	var seed [32]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return err
	}
	defer clear(seed[:])
	var public [32]byte
	if err := offline(ctx, binary, digest, "public-key", seed[:], &public); err != nil {
		return err
	}
	if public == [32]byte{} {
		return errors.New("zero offline public key")
	}
	if err := os.Mkdir(output, 0700); err != nil {
		return err
	}
	if err := writeNew(filepath.Join(output, "wallet.seed"), seed[:]); err != nil {
		return err
	}
	return save(filepath.Join(output, "public.json"), walletPublic{SDK: dependency8288.LeanVMRevision, PublicKey: types.Hash(public)})
}

type callSpec struct {
	Mode         uint8          `json:"mode"`
	Flags        uint8          `json:"flags"`
	Target       *types.Address `json:"target"`
	Value        string         `json:"value"`
	Data         string         `json:"data"`
	ExecutionGas uint64         `json:"execution_gas"`
	StateGas     uint64         `json:"state_gas"`
}

func unsignedNumber(s string) (*big.Int, error) {
	if s == "" {
		return new(big.Int), nil
	}
	base := 10
	if strings.HasPrefix(s, "0x") {
		s = s[2:]
		base = 16
	}
	n, ok := new(big.Int).SetString(s, base)
	if !ok || n.Sign() < 0 || n.BitLen() > 256 {
		return nil, errors.New("expected unsigned uint256")
	}
	return n, nil
}
func (c callSpec) frame() (types.Frame8141, error) {
	value, err := unsignedNumber(c.Value)
	if err != nil {
		return types.Frame8141{}, err
	}
	if !strings.HasPrefix(c.Data, "0x") || len(c.Data) > 2+(1<<20)*2 {
		return types.Frame8141{}, errors.New("bounded hex frame data required")
	}
	data, err := hex.DecodeString(c.Data[2:])
	if err != nil {
		return types.Frame8141{}, err
	}
	return types.Frame8141{Mode: c.Mode, Flags: c.Flags, Target: c.Target, Value: value, Data: data, Limits: types.FrameGasLimits{Execution: c.ExecutionGas, State: c.StateGas}}, nil
}

type transactionSpec struct {
	Kind       string        `json:"kind"`
	Sender     types.Address `json:"sender"`
	Nonce      uint64        `json:"nonce_seq"`
	NonceKeys  []string      `json:"nonce_keys"`
	Conditions []callSpec    `json:"conditions"`
	Calls      []callSpec    `json:"calls"`
	Assertions []callSpec    `json:"assertions"`
}

func buildTransaction(cfg *config.ChainConfig, in transactionSpec, key types.Hash) (*types.Transaction, error) {
	if cfg == nil || cfg.Validate() != nil || !cfg.IsNativePQInclusionLists(0) || !cfg.IsEIP8141ReservedNonceKeys(0) || in.Sender == (types.Address{}) || key == (types.Hash{}) || (in.Kind != "dependency" && in.Kind != "proof") || len(in.NonceKeys) > 16 || len(in.Conditions)+len(in.Calls)+len(in.Assertions) > 32 {
		return nil, errors.New("invalid native genesis/key/transaction specification")
	}
	keys := make([]*big.Int, 0, len(in.NonceKeys))
	for _, s := range in.NonceKeys {
		k, err := unsignedNumber(s)
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	var frames []types.Frame8141
	if in.Kind == "dependency" {
		dep := types.FrameDependency8288{Scheme: types.LeanSPHINCSScheme8288, VerificationKeyHash: key}
		frames = append(frames, types.Frame8141{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}})
	} else {
		verifier := cfg.Proof12714Verifiers.LeanSPHINCS
		data := make([]byte, 64+7740)
		copy(data, key[:])
		frames = append(frames, types.Frame8141{Mode: types.ModeProofClaims75fa, Target: &verifier, Data: data, Limits: types.FrameGasLimits{Execution: 13300}})
	}
	for _, c := range in.Conditions {
		if c.Mode != types.ModeVerify || c.Flags != 0 || c.Value != "" && c.Value != "0" {
			return nil, errors.New("conditions must be zero-value unflagged VERIFY frames")
		}
		f, err := c.frame()
		if err != nil {
			return nil, err
		}
		frames = append(frames, f)
	}
	frames = append(frames, types.Frame8141{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000, State: uint64(len(keys)) * types.KeyedNonceFirstUseStateGas8250}})
	for _, c := range in.Calls {
		if c.Mode != types.ModeSender && c.Mode != types.ModeDefault {
			return nil, errors.New("body calls must use SENDER or DEFAULT mode")
		}
		f, err := c.frame()
		if err != nil {
			return nil, err
		}
		frames = append(frames, f)
	}
	for _, c := range in.Assertions {
		if c.Mode != types.ModeAssertClaims7906 {
			return nil, errors.New("assertion suffix requires ASSERT frames")
		}
		f, err := c.frame()
		if err != nil {
			return nil, err
		}
		frames = append(frames, f)
	}
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, NonceKeys: keys, NonceSeq: in.Nonce, Sender: in.Sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1_000_000_000), MaxPriorityFeePerGas: big.NewInt(2)}, Frames: frames})
	cfg.BindProofTransaction(tx, 0)
	frame := tx.Inner().(*types.FrameTx8141)
	if err := frame.ValidateWithExtensions(cfg.FrameExtensions(0)); err != nil {
		return nil, err
	}
	if _, err := frame.ValidationPrefix8141WithExtensions(0, cfg.FrameExtensions(0)); err != nil {
		return nil, err
	}
	return tx, nil
}

func signTransaction(ctx context.Context, binary, digest, wallet, genesis, input, output string) error {
	var in transactionSpec
	if err := readJSON(input, &in); err != nil {
		return err
	}
	var g struct {
		Config     *config.ChainConfig `json:"config"`
		Timestamp  string              `json:"timestamp"`
		GasLimit   string              `json:"gasLimit"`
		Difficulty string              `json:"difficulty"`
		BaseFee    string              `json:"baseFeePerGas"`
		Alloc      json.RawMessage     `json:"alloc"`
	}
	if err := readJSON(genesis, &g); err != nil {
		return err
	}
	var public walletPublic
	if err := readJSON(filepath.Join(wallet, "public.json"), &public); err != nil {
		return err
	}
	if public.SDK != dependency8288.LeanVMRevision {
		return errors.New("wrong wallet SDK")
	}
	tx, err := buildTransaction(g.Config, in, public.PublicKey)
	if err != nil {
		return err
	}
	frame := tx.Inner().(*types.FrameTx8141)
	message, err := frame.SigningHash()
	if err != nil {
		return err
	}
	seedPath := filepath.Join(wallet, "wallet.seed")
	info, err := os.Lstat(seedPath)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() != 32 {
		return errors.New("wallet seed must be a private32-byte regular file")
	}
	seed, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}
	defer clear(seed)
	if len(seed) != 32 {
		return errors.New("wallet seed length changed")
	}
	request := append(append(make([]byte, 0, 64), seed...), message[:]...)
	defer clear(request)
	var signature dependency8288.Signature
	if err := offline(ctx, binary, digest, "sign", request, &signature); err != nil {
		return err
	}
	if signature.Claim.Key != [32]byte(public.PublicKey) || signature.Claim.Message != [32]byte(message) || len(signature.Signature) != 7740 {
		return errors.New("offline signature key/message/length differs")
	}
	if in.Kind == "proof" {
		copy(frame.Frames[0].Data[64:], signature.Signature)
	}
	wire, err := tx.EncodeRLP()
	if err != nil {
		return err
	}
	receipt := map[string]any{"profile": consensusProfile, "sdk_revision": dependency8288.LeanVMRevision, "kind": in.Kind, "transaction": "0x" + hex.EncodeToString(wire), "id": tx.Hash(), "signature_hash": message, "signature": signature}
	if in.Kind == "dependency" {
		deps, err := frame.DependenciesDraft8288()
		if err != nil {
			return err
		}
		raw, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Dependencies: deps, DirectProofs: [][]byte{signature.Signature}})
		if err != nil {
			return err
		}
		receipt["wrapper"] = "0x" + hex.EncodeToString(raw)
	}
	return save(output, receipt)
}
