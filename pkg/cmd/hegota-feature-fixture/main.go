// hegota-feature-fixture signs public, prefunded test keys for private devnets.
// It is test stimulus, not a wallet or an alternative consensus implementation.
package main

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"

	"github.com/eth2030/eth2030/core/framepay"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

const chainID = 3151908

var (
	store        = types.HexToAddress("0x7400")
	reverter     = types.HexToAddress("0x7401")
	assertEvents = types.HexToAddress("0x7402")
	assertFail   = types.HexToAddress("0x7403")
	adopter      = types.HexToAddress("0x7404")
	source       = types.HexToAddress("0x7405")
	recoverer    = types.HexToAddress("0x7406")
	paymaster    = types.HexToAddress("0x7407")
)

func address(key uint64) types.Address {
	k, err := gethcrypto.HexToECDSA(fmt.Sprintf("%064x", key))
	if err != nil {
		panic(err)
	}
	return types.Address(gethcrypto.PubkeyToAddress(k.PublicKey))
}

func decode(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// require appends a conditional jump over REVERT. Destinations are derived
// from byte offsets, so the fixture exercises actual opcodes, not an oracle.
func require(code []byte) []byte {
	dest := len(code) + 6
	return append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
}

func contracts(profile string) map[types.Address][]byte {
	// The application emits one 32-byte LOG0 and writes slot zero.
	c := map[types.Address][]byte{
		store:                     decode("5f355f555f355f5260205fa000"),
		reverter:                  decode("60015f555f5ffd"),
		assertFail:                decode("5f5ffd"),
		source:                    decode("602a5f5260205ff3"),
		recoverer:                 decode("60805f5f376020608060805f60015afa506080515f5500"),
		types.FrameExpiryVerifier: types.FrameExpiryCode,
		types.RecentRootAddress:   types.RecentRootCode,
	}
	// TXTRACE(events_count)==1, EVENTDATACOPY(event 0)==42. Both instructions
	// are restricted to ASSERT by the selected EIP-7906.
	code := require(decode("5f6011b6600114"))
	code = append(code, decode("60205f5f5fb75f51602a14")...)
	c[assertEvents] = append(require(code), 0x00)
	// EIP-8298 keeps this frame's loaded code, while a later self-call in
	// the same transaction must immediately execute the newly adopted code.
	adopt := require(append(append([]byte{0x73}, source[:]...), byte(vm.SETCODEFROM)))
	oldSize := len(adopt) + 2
	adopt = require(append(adopt, 0x38, 0x60, 0x00, 0x14))        // CODESIZE == old loaded program size.
	adopt = require(append(adopt, decode("60205f5f5f305afa")...)) // STATICCALL self; return 42.
	adopt = require(append(adopt, decode("5f51602a14")...))
	adopt = append(adopt, decode("602a5f5500")...)
	adopt[oldSize] = byte(len(adopt))
	c[adopter] = adopt
	// Account 3 has ordinary code; EIP-8151 changes its recovery result.
	c[address(3)] = []byte{0x00}
	c[paymaster] = framepay.Runtime12041()
	if profile == "local-v1" {
		c[paymaster] = framepay.RuntimeV1()
	}
	if profile == "pr12041" {
		c[paymaster] = framepay.Runtime12041()
	}
	if strings.HasPrefix(profile, "proof-") {
		c[paymaster] = framepay.RuntimeProof12714()
		c[framepay.ProofHelper12714] = framepay.HelperProof12714()
		c[types.HexToAddress("0x7411")] = []byte{0x54, 0}
		c[types.HexToAddress("0x7412")] = []byte{0x60, 0x54, 0x50, 0}
		// Observe EXTCODESIZE before the top-level adoption boundary.
		code := append([]byte{0x73}, source[:]...)
		code = append(code, byte(vm.SETCODEFROM), 0x50, 0x30, 0x3b, 0x60, 0)
		expect := len(c[source])
		if profile == "proof-deferred" {
			expect = len(code) + 9
		}
		code[len(code)-1] = byte(expect)
		code = require(append(code, 0x14))
		c[adopter] = append(code, 0x00)
	}
	return c
}

func manifest(profile string) map[string]any {
	accounts := map[string]any{}
	for _, key := range []uint64{1, 2, 3} {
		accounts[address(key).Hex()] = map[string]any{"balance": "100ETH", "nonce": 0, "code": "0x", "storage": map[string]string{}}
	}
	for a, code := range contracts(profile) {
		storage := map[string]string{}
		balance := "0ETH"
		if a == reverter {
			storage["0x"+fmt.Sprintf("%064x", 0)] = "0x" + fmt.Sprintf("%064x", 7)
		}
		if a == paymaster {
			storage["0x"+fmt.Sprintf("%064x", 0)] = "0x" + fmt.Sprintf("%064x", new(big.Int).SetBytes(address(2).Bytes()))
			balance = "100ETH"
		}
		accounts[a.Hex()] = map[string]any{"balance": balance, "nonce": 1, "code": "0x" + hex.EncodeToString(code), "storage": storage}
	}
	slots := map[string]string{}
	for _, key := range []int64{7, 8, 17, 18} {
		slots[fmt.Sprint(key)] = types.NonceSlot8250(address(1), big.NewInt(key)).Hex()
	}
	return map[string]any{"chain_id": chainID, "profile": profile, "accounts": accounts, "sender": address(1).Hex(), "sponsor": address(2).Hex(), "paymaster": paymaster.Hex(), "store": store.Hex(), "reverter": reverter.Hex(), "reverter_initial_value": 7, "recoverer": recoverer.Hex(), "adopter": adopter.Hex(), "adopted_code": "0x" + hex.EncodeToString(contracts(profile)[source]), "coded_signer": address(3).Hex(), "nonce_manager": types.NonceManager8250.Hex(), "nonce_slots": slots, "recent_root_contract": types.RecentRootAddress.Hex()}
}

type options struct {
	name, profile        string
	nonce, expiry, value uint64
	rootSlot             uint64
}

func fixture(o options) (*types.Transaction, error) {
	if strings.HasPrefix(o.profile, "proof-") {
		return proofFixture(o)
	}
	f := &types.FrameTx8141{ChainID: big.NewInt(chainID), Nonce: o.nonce, Sender: address(1),
		Fees:   types.FrameFeeBudget{MaxFee: big.NewInt(100000000000000000), MaxPriorityFeePerGas: big.NewInt(1000000000)},
		Frames: []types.Frame8141{{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 4000}}}}
	data := make([]byte, 32)
	binary.BigEndian.PutUint64(data[24:], o.value)
	body := types.Frame8141{Mode: types.ModeSender, Target: &store, Data: data, Limits: types.FrameGasLimits{Execution: 50000, State: 200000}}
	keys := []uint64{1}
	switch o.name {
	case "store", "bad-signature", "wrong-chain", "insufficient-fee", "no-payment", "keyed-store", "single-use":
		f.Frames = append(f.Frames, body)
	case "sponsored-store", "paid-revert":
		payer := address(2)
		paymentData := []byte(nil)
		if o.profile == "local-v1" {
			payer = paymaster
			paymentData = framepay.ValidationData()
		}
		if o.profile == "pr12041" {
			payer = paymaster
		}
		f.Frames[0].Flags = 2
		f.Frames = append(f.Frames, types.Frame8141{Mode: types.ModeVerify, Flags: 1, Target: &payer, Data: paymentData, Limits: types.FrameGasLimits{Execution: 15000, State: 200000}})
		if o.name == "paid-revert" {
			body.Target = &reverter
		}
		f.Frames = append(f.Frames, body)
		keys = append(keys, 2)
	case "atomic-revert":
		body.Flags = types.FrameAtomicBatch
		failed := body
		failed.Target = &reverter
		last := body
		last.Flags = 0
		f.Frames = append(f.Frames, body, failed, last)
	case "expiry", "expired":
		expiry := make([]byte, 8)
		binary.BigEndian.PutUint64(expiry, o.expiry)
		f.Frames = append([]types.Frame8141{{Mode: types.ModeVerify, Target: &types.FrameExpiryVerifier, Data: expiry, Limits: types.FrameGasLimits{Execution: 5000}}}, f.Frames...)
		f.Frames = append(f.Frames, body)
	case "publish-root":
		body.Target = &types.RecentRootAddress
		body.Data = make([]byte, 64)
		body.Data[63] = 42
		f.Frames = append(f.Frames, body)
	case "recent-root", "wrong-root":
		ref := types.RecentRootReference{Source: types.RecentRootSource(address(1), types.Hash{}), Slot: o.rootSlot, Root: types.Hash{31: 42}}
		if o.name == "wrong-root" {
			ref.Root[31] = 43
		}
		f.Frames = append([]types.Frame8141{{Mode: types.ModeVerify, Target: &types.RecentRootAddress, Data: ref.AppendTo(nil), Limits: types.FrameGasLimits{Execution: 15000}}}, f.Frames...)
		f.Frames = append(f.Frames, body)
	case "assert-events", "assert-revert":
		target := assertEvents
		if o.name == "assert-revert" {
			target = assertFail
		}
		f.Frames = append(f.Frames, body, types.Frame8141{Mode: types.ModeAssert7906, Target: &target, Limits: types.FrameGasLimits{Execution: 10000}})
		if o.name == "assert-revert" {
			f.Frames = append(f.Frames, types.Frame8141{Mode: types.ModeAssert7906, Target: &assertEvents, Limits: types.FrameGasLimits{Execution: 10000}})
		}
	case "adopt":
		body.Target = &adopter
		f.Frames = append(f.Frames, body)
	case "recover":
		key, _ := gethcrypto.HexToECDSA(fmt.Sprintf("%064x", 3))
		digest := gethcrypto.Keccak256Hash([]byte("ETH2030 public devnet recovery control"))
		sig, err := gethcrypto.Sign(digest[:], key)
		if err != nil {
			return nil, err
		}
		body.Data = make([]byte, 128)
		copy(body.Data, digest[:])
		body.Data[63] = sig[64] + 27
		copy(body.Data[64:], sig[:64])
		body.Target = &recoverer
		f.Frames = append(f.Frames, body)
	default:
		return nil, fmt.Errorf("unknown fixture %q", o.name)
	}
	if o.name == "wrong-chain" {
		f.ChainID = big.NewInt(chainID + 1)
	}
	if o.name == "insufficient-fee" {
		f.Fees.MaxFee = big.NewInt(1)
	}
	if o.name == "no-payment" {
		f.Frames[0].Flags = 2
	}
	f.Signatures = make([]types.FrameSignature, len(keys))
	for i, key := range keys {
		f.Signatures[i] = types.FrameSignature{Scheme: types.FrameSignatureSecp256k1, Signature: make([]byte, 65)}
		if key != 1 {
			a := address(key)
			f.Signatures[i].Signer = &a
		}
	}
	var delta *types.FrameTx8250Delta
	if o.profile == "keyed" || o.name == "keyed-store" || o.name == "single-use" {
		delta = &types.FrameTx8250Delta{ChainID: f.ChainID, Sender: f.Sender, NonceSeq: o.nonce, Frames: f.Frames, Signatures: f.Signatures, Fees: f.Fees}
		if o.name == "keyed-store" || o.name == "single-use" {
			delta.NonceKeys = []*big.Int{big.NewInt(7), big.NewInt(8)}
			delta.Frames[0].Limits.State = 2 * types.KeyedNonceFirstUseStateGas8250
		}
		if o.name == "single-use" {
			delta.NonceSeq = math.MaxUint64
			delta.NonceKeys = []*big.Int{big.NewInt(17), big.NewInt(18)}
		}
	}
	digest, err := f.SigningHash()
	if delta != nil {
		digest, err = delta.SigningHash()
	}
	if err != nil {
		return nil, err
	}
	for i, key := range keys {
		private, _ := gethcrypto.HexToECDSA(fmt.Sprintf("%064x", key))
		sig, err := gethcrypto.Sign(digest[:], private)
		if err != nil {
			return nil, err
		}
		f.Signatures[i].Signature = append([]byte{sig[64]}, sig[:64]...)
	}
	if o.name == "bad-signature" {
		f.Signatures[0].Signature[1] ^= 1
	}
	if delta != nil {
		delta.Signatures = f.Signatures
		return types.NewFrameTransaction8250(delta), nil
	}
	return types.NewTransaction(f), nil
}

// canonicalSubmission uses the native codec to distinguish canonical EIP-2718
// bytes from a blob pooled submission. Sidecars never become block tx bytes.
func canonicalSubmission(data []byte) (map[string]any, error) {
	var report struct {
		Raw string `json:"raw"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}
	if len(report.Raw) < 2 || report.Raw[:2] != "0x" {
		return nil, errors.New("missing hex submission")
	}
	raw, err := hex.DecodeString(report.Raw[2:])
	if err != nil {
		return nil, err
	}
	tx, err := types.DecodePooledTransaction(raw)
	if err != nil {
		return nil, err
	}
	canonical, err := tx.EncodeRLP()
	if err != nil {
		return nil, err
	}
	return map[string]any{"raw": "0x" + hex.EncodeToString(canonical), "transaction": tx.Hash().Hex()}, nil
}

func main() {
	name := flag.String("case", "store", "private feature stimulus")
	profile := flag.String("profile", "base", "base, extensions, keyed, local-v1 or pr12041")
	nonce := flag.Uint64("nonce", 0, "account nonce or keyed sequence")
	expiry := flag.Uint64("expiry", 0, "absolute expiry timestamp")
	value := flag.Uint64("value", 42, "application slot value")
	rootSlot := flag.Uint64("root-slot", 0, "slot of a previously published recent root")
	canonical := flag.String("canonical-submission", "", "read a JSON pooled submission and export its canonical bytes")
	show := flag.Bool("manifest", false, "export prefunded public fixtures")
	flag.Parse()
	var result any
	var err error
	if *profile != "base" && *profile != "extensions" && *profile != "keyed" && *profile != "local-v1" && *profile != "pr12041" && *profile != "proof-immediate" && *profile != "proof-deferred" {
		err = errors.New("unknown private profile")
	} else if *canonical != "" {
		var data []byte
		data, err = os.ReadFile(*canonical)
		if err == nil {
			result, err = canonicalSubmission(data)
		}
	} else if *show {
		result = manifest(*profile)
	} else {
		var tx *types.Transaction
		tx, err = fixture(options{name: *name, profile: *profile, nonce: *nonce, expiry: *expiry, value: *value, rootSlot: *rootSlot})
		if err == nil {
			var raw []byte
			raw, err = tx.EncodeRLP()
			result = map[string]any{"case": *name, "profile": *profile, "raw": "0x" + hex.EncodeToString(raw), "transaction": tx.Hash().Hex(), "sender": address(1).Hex()}
		}
	}
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
