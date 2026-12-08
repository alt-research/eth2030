//go:build dependency8288_native

package backend

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	blockpkg "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/eth2030/eth2030/txpool"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

type nativeILProofPool struct {
	txs     []*types.Transaction
	wrapper *dependency8288.VerifiedWrapper
}

func (p *nativeILProofPool) Pending() []*types.Transaction { return p.txs }
func (p *nativeILProofPool) Dependency8288Coverage(types.Hash) *dependency8288.Verified {
	return p.wrapper.Coverage()
}
func (p *nativeILProofPool) Dependency8288Inputs([]types.Hash) ([]dependency8288.Artifact, []dependency8288.Signature, error) {
	children, direct := p.wrapper.ProvingInputs()
	return children, direct, nil
}

func TestNativeILPendingPayloadRetainsSeparateProofAndUnsatisfiedView(t *testing.T) {
	t.Run("available-empty", func(t *testing.T) { nativeILPendingPayload(t, false) })
	t.Run("real-native-proof", func(t *testing.T) { nativeILPendingPayload(t, true) })
}

func nativeILPendingPayload(t *testing.T, nonempty bool) {
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.Proof12714Time, cfg.EIP8250Time, cfg.EIP7906Time = &zero, &zero, &zero
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &zero, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex), Requests: config.PQRequestsNativeProfile, InclusionLists: config.NativePQInclusionListsProfile}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	key, err := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	to := gethcrypto.PubkeyToAddress(key.PublicKey)
	alloc := config.NativePQGenesisRequestContractAlloc()
	wallet := types.Address{18: 0x81, 19: 0x73}
	alloc[wallet] = config.GenesisAccount{Nonce: 1, Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), Code: []byte{0x60, 3, 0x5f, 0x5f, 0xaa}}
	alloc[types.Address(to)] = config.GenesisAccount{Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)}
	db := state.NewMemoryStateDB()
	eips.ApplyBuilderRequestGenesis(db)
	genesis := (&config.Genesis{Config: &cfg, Alloc: alloc, GasLimit: 30_000_000, BaseFee: big.NewInt(1)}).SetupGenesisBlock(db)
	binary := os.Getenv("DEPENDENCY8288_WORKER")
	if binary == "" {
		t.Fatal("native worker is mandatory")
	}
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(executable)
	runner, err := dependency8288.NewRunner(binary, hex.EncodeToString(sum[:]), [32]byte(cfg.Dependency8288.VerifyingKey), 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runner.Close() })
	storage := rawdb.NewMemoryDB()
	bc, err := chain.NewBlockchain(&cfg, genesis, db, storage, chain.BlockchainOpts{Dependency8288Runner: runner})
	if err != nil {
		t.Fatal(err)
	}
	var pool *nativeILProofPool
	if nonempty {
		directory := os.Getenv("DEPENDENCY8288_FIXTURES")
		if directory == "" {
			t.Fatal("native fixtures are mandatory")
		}
		raw, err := os.ReadFile(filepath.Join(directory, "direct.json"))
		if err != nil {
			t.Fatal(err)
		}
		var artifact dependency8288.Artifact
		if err := json.Unmarshal(raw, &artifact); err != nil || len(artifact.Claims) != 1 {
			t.Fatal("native proof fixture", err)
		}
		claim := artifact.Claims[0]
		dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
		tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: wallet, NonceSeq: 1, Frames: []types.Frame8141{
			{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}},
			{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}},
		}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1_000_000_000), MaxPriorityFeePerGas: big.NewInt(1)}})
		cfg.BindProofTransaction(tx, 12)
		wire, err := tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		wrapped, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Mode: 1, Dependencies: []types.FrameDependency8288{dep}, Proof: artifact.Proof})
		if err != nil {
			t.Fatal(err)
		}
		verified, err := dependency8288.VerifyWrapper(t.Context(), wrapped, cfg.FrameExtensions(12), nil, runner)
		if err != nil {
			t.Fatal(err)
		}
		txs, err := verified.Transactions()
		if err != nil {
			t.Fatal(err)
		}
		pool = &nativeILProofPool{txs: txs, wrapper: verified}
	}
	var builder *blockpkg.BlockBuilder
	if pool == nil {
		builder = blockpkg.NewBlockBuilder(&cfg, nil, nil)
	} else {
		builder = blockpkg.NewBlockBuilder(&cfg, nil, pool)
	}
	builder.SetState(db.Dup())
	builder.SetDependency8288Runner(runner)
	root, slot := types.Hash{31: 3}, uint64(1)
	built, result, err := builder.BuildBlockWithResult(genesis.Header(), &blockpkg.BuildBlockAttributes{Timestamp: 12, GasLimit: genesis.GasLimit(), BeaconRoot: &root, SlotNumber: &slot, Withdrawals: []*types.Withdrawal{}})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := built.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	proof, available := built.DependencyProof8288()
	if !available || proof == nil || (len(proof) > 0) != nonempty || len(built.Transactions()) != map[bool]int{false: 0, true: 1}[nonempty] {
		t.Fatal("fixture must carry the actual selected native proof/transactions")
	}
	signed, err := gethtypes.SignTx(gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: cfg.ChainID, Gas: 50_000, GasFeeCap: big.NewInt(2), GasTipCap: big.NewInt(1), To: &to}), gethtypes.LatestSignerForChainID(cfg.ChainID), key)
	if err != nil {
		t.Fatal(err)
	}
	omitted, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	record := &chain.BogotaPayload{Number: 1, Block: wire, DependencyProof: proof, InclusionList: [][]byte{omitted}, SatisfactionVersion: chain.BogotaSatisfactionVersion}
	if err := bc.WriteBogotaPayload(built.Hash(), record); err != nil {
		t.Fatal(err)
	}
	// Read a fresh object after persistence. No in-memory proof survives RLP.
	record, err = bc.ReadBogotaPayload(built.Hash())
	if err != nil || record.DependencyProof == nil || !bytes.Equal(record.DependencyProof, proof) {
		t.Fatal("available-empty proof lost at storage boundary", err)
	}
	n := newTestBackendNode(t)
	n.blockchain = bc
	n.txPool = txpool.New(txpool.DefaultConfig(), bc.State())
	b := NewEngineBackend(n)
	t.Cleanup(b.Close)
	missing := *record
	missing.DependencyProof = nil
	if _, err := b.completeBogotaPayload(built.Hash(), &missing); err == nil || bc.HasValidatedBlock(built.Hash()) {
		t.Fatal("missing separate native proof reached execution", err)
	}
	if nonempty {
		corrupt := *record
		corrupt.DependencyProof = bytes.Clone(proof)
		corrupt.DependencyProof[0] ^= 1
		if _, err := b.completeBogotaPayload(built.Hash(), &corrupt); err == nil || bc.HasValidatedBlock(built.Hash()) {
			t.Fatal("corrupt retained native proof reached execution", err)
		}
	}
	status, err := b.completeBogotaPayload(built.Hash(), record)
	if err != nil || status.Status != engine.StatusValid || record.Satisfied {
		t.Fatal("execution-valid omission did not remain separately unsatisfied", status, record.Satisfied, err)
	}
	if nonempty {
		end, err := newInclusionEndState(bc, bc.GetBlock(built.Hash()))
		if err != nil {
			t.Fatal(err)
		}
		if err := end.replay(); err != nil {
			t.Fatal("native transaction-end replay lost SDK runner", err)
		}
	}
	if record.Block != nil || !bc.HasValidatedBlock(built.Hash()) {
		t.Fatal("pending native execution not completed")
	}
	fc, satisfied, err := b.ForkchoiceUpdatedBogota(payload.ForkchoiceStateV1{HeadBlockHash: built.Hash()}, nil)
	if err != nil || fc.PayloadStatus.Status != engine.StatusValid || satisfied {
		t.Fatal("FCU lost IL verdict", fc, satisfied, err)
	}
	// Real native submission retains the same proof, full request set and view.
	ep := payload.BlockToPayloadV5(built, built.Header().MixDigest, []*payload.Withdrawal{}, result.BlockAccessList, slot)
	ep.DependencyProof = append([]byte{}, proof...)
	status, satisfied, err = b.ProcessBlockV6(ep, root, result.Requests.Encode(), [][]byte{omitted})
	if err != nil || status.Status != engine.StatusValid || satisfied {
		t.Fatal("native submission changed verdict", status, satisfied, err)
	}
	saved, err := bc.ReadBogotaPayload(built.Hash())
	if err != nil || saved.DependencyProof == nil || saved.Satisfied {
		t.Fatal("native stored view lost", err)
	}
	// Until the proof-material bridge is supplied, an omitted mode5 transaction
	// fails locally rather than inheriting7805's ordinary Frame exemption.
	frame := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: types.Address(to), NonceSeq: 0, Frames: []types.Frame8141{{Mode: 5, Data: (types.FrameDependency8288{Scheme: 0x10, VerificationKeyHash: types.Hash{31: 1}}).Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10_000}}}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1_000_000_000), MaxPriorityFeePerGas: big.NewInt(1)}})
	cfg.BindProofTransaction(frame, 12)
	raw, err := frame.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	if verdict, err := b.CheckPayloadInclusionList(built.Hash(), [][]byte{raw}); verdict || !errors.Is(err, dependency8288.ErrUnavailable) {
		t.Fatal("missing native IL material silently exempted", verdict, err)
	}
}
