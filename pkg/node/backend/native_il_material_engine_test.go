//go:build dependency8288_native

package backend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	blockpkg "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/framepay"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/eth2030/eth2030/txpool"
)

// This test requires the real SDK executable and genuine recursive fixture. It
// executes actual prefix/state, Engine retention and builder proof merge paths.
func TestNativeILMaterialNodePrefixPersistenceAndBuild(t *testing.T) {
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.Proof12714Time, cfg.EIP8250Time, cfg.EIP7906Time = &zero, &zero, &zero
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &zero, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex), Requests: config.PQRequestsNativeProfile, InclusionLists: config.NativePQInclusionListsProfile}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	binary := os.Getenv("DEPENDENCY8288_WORKER")
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal("real native worker mandatory", err)
	}
	sum := sha256.Sum256(executable)
	runner, err := dependency8288.NewRunner(binary, hex.EncodeToString(sum[:]), [32]byte(cfg.Dependency8288.VerifyingKey), 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runner.Close() })
	artifactRaw, err := os.ReadFile(filepath.Join(os.Getenv("DEPENDENCY8288_FIXTURES"), "direct.json"))
	if err != nil {
		t.Fatal(err)
	}
	var artifact dependency8288.Artifact
	if err = json.Unmarshal(artifactRaw, &artifact); err != nil || len(artifact.Claims) != 1 {
		t.Fatal("genuine fixture", err)
	}
	claim := artifact.Claims[0]
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
	wallet, bad := types.Address{18: 0x82, 19: 0x71}, types.Address{18: 0x82, 19: 0x72}
	// A valid VERIFY requires the real parent BLOCKHASH, then approves sender/pay.
	approve := []byte{0x5f, 0x40, 0x60, 8, 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0x60, 3, 0x5f, 0x5f, 0xaa}
	alloc := config.NativePQGenesisRequestContractAlloc()
	alloc[wallet] = config.GenesisAccount{Nonce: 1, Balance: new(big.Int).Lsh(big.NewInt(1), 100), Code: approve}
	alloc[bad] = config.GenesisAccount{Nonce: 1, Code: []byte{0x5f, 0x5f, 0xfd}}
	publicWallet := types.Address{18: 0x82, 19: 0x73}
	alloc[publicWallet] = config.GenesisAccount{Nonce: 1, Balance: new(big.Int).Lsh(big.NewInt(1), 100), Code: []byte{0x60, 3, 0x5f, 0x5f, 0xaa}}
	bodyWriter, lateVerifier, lateStop := types.Address{18: 0x82, 19: 0x74}, types.Address{18: 0x82, 19: 0x75}, types.Address{18: 0x82, 19: 0x76}
	// Empty calldata writes slot0; nonempty calldata reads it through STATICCALL.
	alloc[bodyWriter] = config.GenesisAccount{Nonce: 1, Code: []byte{0x36, 0x60, 10, 0x57, 0x60, 1, 0x5f, 0x55, 0, 0, 0x5b, 0x5f, 0x54, 0x5f, 0x52, 0x60, 32, 0x5f, 0xf3}}
	readBody := []byte{0x60, 32, 0x5f, 0x60, 1, 0x60, 32, 0x73}
	readBody = append(readBody, bodyWriter[:]...)
	readBody = append(readBody, 0x5a, 0xfa, 0x50, 0x5f, 0x51, 0x60, 1, 0x14)
	readEnd := len(readBody) + 6
	readBody = append(readBody, 0x60, byte(readEnd), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0)
	alloc[lateVerifier] = config.GenesisAccount{Nonce: 1, Code: readBody}
	alloc[lateStop] = config.GenesisAccount{Nonce: 1, Code: []byte{0}}

	db := state.NewMemoryStateDB()
	eips.ApplyBuilderRequestGenesis(db)
	genesis := (&config.Genesis{Config: &cfg, Alloc: alloc, GasLimit: 30_000_000, BaseFee: big.NewInt(1)}).SetupGenesisBlock(db)
	store := rawdb.NewMemoryDB()
	bc, err := chain.NewBlockchain(&cfg, genesis, db, store, chain.BlockchainOpts{Dependency8288Runner: runner})
	if err != nil {
		t.Fatal(err)
	}
	n := newTestBackendNode(t)
	n.blockchain = bc
	n.txPool = txpool.New(txpool.DefaultConfig(), bc.State())
	b := NewEngineBackend(n)
	b.buildTimeout = time.Minute
	t.Cleanup(b.Close)
	root, slot := types.Hash{31: 9}, uint64(1)
	builder := blockpkg.NewBlockBuilder(&cfg, bc, nil)
	builder.SetState(db.Dup())
	builder.SetDependency8288Runner(runner)
	empty, result, err := builder.BuildBlockWithResult(genesis.Header(), &blockpkg.BuildBlockAttributes{Timestamp: 12, GasLimit: genesis.GasLimit(), BeaconRoot: &root, SlotNumber: &slot, Withdrawals: []*types.Withdrawal{}})
	if err != nil {
		t.Fatal(err)
	}
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: wallet, NonceSeq: 1, Frames: []types.Frame8141{
		{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}},
		{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 20000}},
		{Mode: 0, Target: &bad, Limits: types.FrameGasLimits{Execution: 10000, State: 1000}},
	}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1_000_000_000), MaxPriorityFeePerGas: big.NewInt(1)}})
	cfg.BindProofTransaction(tx, 12)
	wire, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	digest, err := dependency8288.DependenciesHash([]types.FrameDependency8288{dep})
	if err != nil {
		t.Fatal(err)
	}
	material, err := dependency8288.EncodeInclusionMaterial(dependency8288.InclusionMaterial{Transactions: [][]byte{wire}, DependenciesHash: digest, Proof: artifact.Proof})
	if err != nil {
		t.Fatal(err)
	}
	sources, err := b.verifyNativeInclusionMaterials(12, [][]byte{wire}, [][]byte{material})
	if err != nil {
		t.Fatal(err)
	}
	ep := payload.BlockToPayloadV5(empty, empty.Header().MixDigest, []*payload.Withdrawal{}, result.BlockAccessList, slot)
	ep.DependencyProof = []byte{}
	status, satisfied, err := b.ProcessBlockPqIl(ep, root, result.Requests.Encode(), [][]byte{wire}, [][]byte{material})
	if err != nil || status.Status != engine.StatusValid || satisfied {
		t.Fatal("valid VERIFY + reverting EXEC was excused", status, satisfied, err)
	}
	if _, _, err = b.ProcessBlockPqIl(ep, root, result.Requests.Encode(), [][]byte{wire}, nil); !errors.Is(err, dependency8288.ErrUnavailable) {
		t.Fatal("missing materials became FULL", err)
	}
	saved, err := bc.ReadBogotaPayload(empty.Hash())
	if err != nil || saved.NativeILVersion != chain.NativeILVersion || len(saved.DependencyInclusionMaterials) != 1 || !bytes.Equal(saved.DependencyInclusionMaterials[0], material) {
		t.Fatal("retained scope/version", err)
	}
	// Force pending completion from serialized storage, with separately retained
	// available-empty block proof and actual nonempty original IL proof package.
	blockWire, err := empty.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	saved.Block = blockWire
	saved.NativeILVersion = 0
	if err = bc.WriteBogotaPayload(empty.Hash(), saved); err != nil {
		t.Fatal(err)
	}
	restored, err := bc.ReadBogotaPayload(empty.Hash())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.completeBogotaPayload(empty.Hash(), restored); err != nil || restored.Satisfied || restored.Block != nil || restored.NativeILVersion != chain.NativeILVersion {
		t.Fatal("pending restored view", err)
	}
	// Version1 retained only the restricted prefix predicate. Its original
	// packages and available-empty block proof must be rechecked, not relabelled.
	previousPredicate := *restored
	previousPredicate.NativeILVersion, previousPredicate.Block = 1, blockWire
	if err = bc.WriteBogotaPayload(empty.Hash(), &previousPredicate); err != nil {
		t.Fatal(err)
	}
	if _, err = b.completeBogotaPayload(empty.Hash(), &previousPredicate); err != nil || previousPredicate.Satisfied || previousPredicate.Block != nil || previousPredicate.NativeILVersion != chain.NativeILVersion {
		t.Fatal("version1 retained predicate was not revalidated", err)
	}
	fc, satisfied, err := b.ForkchoiceUpdatedBogota(payload.ForkchoiceStateV1{HeadBlockHash: empty.Hash()}, nil)
	if err != nil || fc.PayloadStatus.Status != engine.StatusValid || satisfied {
		t.Fatal("restored FCU verdict", fc, satisfied, err)
	}
	end, err := newInclusionEndState(bc, empty)
	if err != nil {
		t.Fatal(err)
	}
	if err = end.replay(); err != nil {
		t.Fatal(err)
	}
	coverage := dependency8288.InclusionCoverage(sources, tx.Inner().(*types.FrameTx8141))
	before := end.state.GetRoot()
	eligible, err := b.nativeFrameInclusionEligible(end, tx, new(gaspool.GasPool).AddGas(empty.GasLimit()), coverage)
	if err != nil || !eligible || end.state.GetRoot() != before || end.state.GetNonce(wallet) != 1 {
		t.Fatal("prefix mutates state or missing ancestry", eligible, err)
	}
	for _, shape := range []string{"prepayment-revert", "multiple-prepayment-reverts", "consensus-work-budget", "post-payment-verify", "body-state-verify", "body-revert-valid-verify", "body-revert-invalid-verify"} {
		t.Run(shape, func(t *testing.T) {
			profile := *tx.Inner().(*types.FrameTx8141).NonceProfile8250()
			profile.Frames = append([]types.Frame8141(nil), profile.Frames...)
			if shape == "post-payment-verify" {
				profile.Frames = append(profile.Frames, types.Frame8141{Mode: types.ModeVerify, Target: &bad, Limits: types.FrameGasLimits{Execution: 10000}})
			} else if strings.HasPrefix(shape, "body-") {
				check := lateVerifier
				if shape == "body-state-verify" {
					profile.Frames[2].Target = &bodyWriter
					profile.Frames[2].Limits = types.FrameGasLimits{Execution: 30000, State: 100000}
				} else if shape == "body-revert-valid-verify" {
					check = lateStop
				}
				profile.Frames = append(profile.Frames, types.Frame8141{Mode: types.ModeVerify, Target: &check, Limits: types.FrameGasLimits{Execution: 10000}})
			} else if shape == "consensus-work-budget" {
				profile.Frames[1].Limits.Execution = 150000
			} else {
				pre := types.Frame8141{Mode: types.ModeDefault, Target: &bad, Limits: types.FrameGasLimits{Execution: 10000}}
				prefix := []types.Frame8141{profile.Frames[0], pre}
				if shape == "multiple-prepayment-reverts" {
					prefix = append(prefix, pre)
				}
				profile.Frames = append(prefix, profile.Frames[1:]...)
			}
			candidate := types.NewFrameTransactionProof8250(&profile)
			cfg.BindProofTransaction(candidate, 12)
			candidateWire, err := candidate.EncodeRLP()
			if err != nil {
				t.Fatal(err)
			}
			candidateMaterial, err := dependency8288.EncodeInclusionMaterial(dependency8288.InclusionMaterial{
				Transactions: [][]byte{candidateWire}, DependenciesHash: digest, Proof: artifact.Proof,
			})
			if err != nil {
				t.Fatal(err)
			}
			candidateSources, err := b.verifyNativeInclusionMaterials(12, [][]byte{candidateWire}, [][]byte{candidateMaterial})
			if err != nil {
				t.Fatal("genuine complete original scope", err)
			}
			candidateCoverage := dependency8288.InclusionCoverage(candidateSources, candidate.Inner().(*types.FrameTx8141))
			wantSatisfied := shape == "post-payment-verify" || shape == "body-revert-invalid-verify"
			if satisfied, err := b.checkPayloadInclusionListWithSources(empty.Hash(), [][]byte{candidateWire}, candidateSources); err != nil || satisfied != wantSatisfied {
				t.Fatal("complete payload IL verdict lost consensus body validity", satisfied, wantSatisfied, err)
			}
			stateRoot := end.state.GetRoot()
			if shape == "post-payment-verify" {
				if eligible, err := b.nativeFrameInclusionEligible(end, candidate, new(gaspool.GasPool).AddGas(empty.GasLimit()), candidateCoverage); eligible || err != nil || end.state.GetRoot() != stateRoot {
					t.Fatal("consensus-invalid body VERIFY remained mandatory or leaked state", eligible, err)
				}
				return
			}
			if shape == "body-revert-invalid-verify" {
				if eligible, err := b.nativeFrameInclusionEligible(end, candidate, new(gaspool.GasPool).AddGas(empty.GasLimit()), candidateCoverage); eligible || err != nil || end.state.GetRoot() != stateRoot {
					t.Fatal("body-dependent invalid VERIFY was not distinguished from a paid body revert", eligible, err)
				}
				return
			}
			if eligible, err := b.nativeFrameInclusionEligible(end, candidate, new(gaspool.GasPool).AddGas(empty.GasLimit()), candidateCoverage); err != nil || !eligible || end.state.GetRoot() != stateRoot {
				t.Fatal("consensus prefix unavailable/exempt or mutated canonical end state", eligible, err)
			}
			if _, err := execution.ValidateFrame8141DependenciesWithPaymaster(&cfg, end.state, empty.Header(), candidate, nil, framepay.NoPaymaster, candidateCoverage); err == nil {
				t.Fatal("IL consensus prefix relaxed public-pool policy")
			}
		})
	}
	// The historical zero-context prefix cannot accidentally pass BLOCKHASH code.
	if _, err = execution.ValidateFrame8141DependenciesWithPaymaster(&cfg, end.state, empty.Header(), tx, nil, framepay.NoPaymaster, coverage); err == nil {
		t.Fatal("fixture must require actual ancestry")
	}
	budget, err := tx.Inner().(*types.FrameTx8141).GasBudget()
	if err != nil {
		t.Fatal(err)
	}
	for _, dimension := range []string{"execution", "state"} {
		t.Run(dimension+"-capacity", func(t *testing.T) {
			gp := new(gaspool.GasPool).AddGas(empty.GasLimit())
			ex, st := uint64(0), uint64(0)
			if dimension == "execution" {
				ex = empty.GasLimit() - budget.ExecutionReservation + 1
			} else {
				st = empty.GasLimit() - budget.StateReservation + 1
			}
			if err := gp.ReserveFrame(ex, st); err != nil {
				t.Fatal(err)
			}
			if eligible, err := b.nativeFrameInclusionEligible(end, tx, gp, coverage); err != nil || eligible {
				t.Fatal("dimension overflow accepted", eligible, err)
			}
		})
	}
	originalCode := end.state.GetCode(wallet)
	end.state.SetCode(wallet, []byte{0x5f, 0x5f, 0xfd})
	if eligible, err = b.nativeFrameInclusionEligible(end, tx, new(gaspool.GasPool).AddGas(empty.GasLimit()), coverage); err != nil || eligible {
		t.Fatal("rejected VERIFY still mandatory", eligible, err)
	}
	end.state.SetCode(wallet, originalCode)
	original := end.state
	fault := errors.New("native IL authenticated state missing")
	end.state = &nativeILReadFault{StateDB: original, err: fault}
	if _, err = b.nativeFrameInclusionEligible(end, tx, new(gaspool.GasPool).AddGas(empty.GasLimit()), coverage); !errors.Is(err, fault) {
		t.Fatal("state failure excused omission", err)
	}
	end.state = original
	getHash := end.getHash
	end.getHash = func(uint64) types.Hash { end.ancestryErr = fault; return types.Hash{} }
	if _, err = b.nativeFrameInclusionEligible(end, tx, new(gaspool.GasPool).AddGas(empty.GasLimit()), coverage); !errors.Is(err, fault) {
		t.Fatal("ancestry failure excused omission", err)
	}
	end.getHash, end.ancestryErr = getHash, nil
	end.state.SetNonce(wallet, 2)
	if eligible, err = b.nativeFrameInclusionEligible(end, tx, new(gaspool.GasPool).AddGas(empty.GasLimit()), coverage); err != nil || eligible {
		t.Fatal("invalid nonce still mandatory", eligible, err)
	}
	end.state.SetNonce(wallet, 1)
	// FCU builder consumes only these authenticated materials, with an empty pool.
	attrs := &payload.PayloadAttributesV4{PayloadAttributesV3: payload.PayloadAttributesV3{PayloadAttributesV2: payload.PayloadAttributesV2{PayloadAttributesV1: payload.PayloadAttributesV1{Timestamp: 12}, Withdrawals: []*payload.Withdrawal{}}, ParentBeaconBlockRoot: root}, SlotNumber: slot, InclusionListTransactions: [][]byte{wire}, DependencyInclusionMaterials: [][]byte{material}}
	fc, err = b.ForkchoiceUpdatedV4(payload.ForkchoiceStateV1{HeadBlockHash: genesis.Hash()}, attrs)
	if err != nil || fc.PayloadID == nil {
		t.Fatal("native build attributes", fc, err)
	}
	// Mutating caller-owned wire after admission must not affect background work.
	attrs.DependencyInclusionMaterials[0][0] ^= 1
	attrs.InclusionListTransactions[0][0] ^= 1
	built, err := b.awaitPayload(*fc.PayloadID)
	if err != nil {
		t.Fatal("real material-only builder", err)
	}
	if len(built.block.Transactions()) != 1 {
		t.Fatal("builder lost IL transaction", len(built.block.Transactions()))
	}
	proof, available := built.block.DependencyProof8288()
	if !available || len(proof) == 0 {
		t.Fatal("builder did not merge actual IL proof")
	}
	if _, err = dependency8288.VerifyBlock(t.Context(), runner, built.block, cfg.FrameExtensions(12)); err != nil {
		t.Fatal("actual merged proof failed", err)
	}
	builtPayload := payload.BlockToPayloadV5(built.block, built.block.Header().MixDigest, []*payload.Withdrawal{}, built.result.BlockAccessList, slot)
	builtPayload.DependencyProof = bytes.Clone(proof)
	fullWire, err := built.block.Transactions()[0].EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = b.ProcessBlockPqIl(builtPayload, root, built.result.Requests.Encode(), [][]byte{fullWire}, nil); !errors.Is(err, dependency8288.ErrUnavailable) {
		t.Fatal("included transaction bypassed complete IL material requirement", err)
	}
	// Restore caller mutations, not an oracle: both were deliberately flipped
	// above after admission to verify per-build ownership.
	material[0] ^= 1
	wire[0] ^= 1
	status, satisfied, err = b.ProcessBlockPqIl(builtPayload, root, built.result.Requests.Encode(), [][]byte{fullWire}, [][]byte{material})
	if err != nil || status.Status != engine.StatusValid || !satisfied {
		t.Fatal("included full material", status, satisfied, err)
	}
	badAttrs := *attrs
	badAttrs.Timestamp, badAttrs.SlotNumber = 24, 2
	badAttrs.InclusionListTransactions = [][]byte{wire}
	badAttrs.DependencyInclusionMaterials = [][]byte{{0xc0}}
	if _, err = b.ForkchoiceUpdatedV4(payload.ForkchoiceStateV1{HeadBlockHash: empty.Hash()}, &badAttrs); !errors.Is(err, engine.ErrInvalidPayloadAttributes) || bc.CurrentBlock().Hash() != empty.Hash() {
		t.Fatal("invalid materials prevented valid forkchoice head", err)
	}
	// Reopen a new blockchain/backend using persisted storage, not the original
	// Engine cache or sealed proof object.
	reopened, err := chain.NewBlockchain(&cfg, genesis, db.Dup(), store, chain.BlockchainOpts{Dependency8288Runner: runner})
	if err != nil {
		t.Fatal("reopen native chain", err)
	}
	rn := newTestBackendNode(t)
	rn.blockchain = reopened
	rn.txPool = txpool.New(txpool.DefaultConfig(), reopened.State())
	rb := NewEngineBackend(rn)
	rb.buildTimeout = time.Minute
	rf, rs, re := rb.ForkchoiceUpdatedBogota(payload.ForkchoiceStateV1{HeadBlockHash: empty.Hash()}, nil)
	rb.Close()
	if re != nil || rf.PayloadStatus.Status != engine.StatusValid || rs {
		t.Fatal("fresh backend lost native IL verdict", rf, rs, re)
	}
	failedRunner, err := dependency8288.NewRunner(binary, hex.EncodeToString(sum[:]), [32]byte(cfg.Dependency8288.VerifyingKey), 1)
	if err != nil {
		t.Fatal(err)
	}
	outageChain, err := chain.NewBlockchain(&cfg, genesis, db.Dup(), rawdb.NewMemoryDB(), chain.BlockchainOpts{Dependency8288Runner: failedRunner})
	if err != nil {
		failedRunner.Close()
		t.Fatal(err)
	}
	outageNode := newTestBackendNode(t)
	outageNode.blockchain = outageChain
	outageNode.txPool = txpool.New(txpool.DefaultConfig(), outageChain.State())
	outageBackend := NewEngineBackend(outageNode)
	pendingWire, err := built.block.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	pendingRecord := &chain.BogotaPayload{Number: 1, Block: pendingWire, DependencyProof: proof, InclusionList: [][]byte{}, NativeILVersion: chain.NativeILVersion, SatisfactionVersion: chain.BogotaSatisfactionVersion}
	failedRunner.Close()
	outageStatus, outageErr := outageBackend.completeBogotaPayload(built.block.Hash(), pendingRecord)
	outageBackend.Close()
	if !errors.Is(outageErr, dependency8288.ErrUnavailable) || outageStatus.Status == engine.StatusInvalid || outageChain.HasValidatedBlock(built.block.Hash()) {
		t.Fatal("pending native verifier outage became INVALID or VALID", outageStatus, outageErr)
	}
	t.Run("actual-native-il-material-producer", func(t *testing.T) {
		publicTx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: publicWallet, NonceSeq: 1, Frames: []types.Frame8141{{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}}}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1_000_000_000), MaxPriorityFeePerGas: big.NewInt(1)}})
		cfg.BindProofTransaction(publicTx, 24)
		publicWire, err := publicTx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		wrapper, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{publicWire}, Mode: 1, Dependencies: []types.FrameDependency8288{dep}, Proof: artifact.Proof})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = n.txPool.AddDependencyWrapper(t.Context(), wrapper, runner); err != nil {
			t.Fatal("real native pool admission", err)
		}
		if len(b.GetInclusionList().Transactions) != 0 {
			t.Fatal("legacy producer admitted mode5")
		}
		raw, err := b.GetInclusionListPq(t.Context(), empty.Hash(), 24)
		if err != nil {
			t.Fatal("actual native producer", err)
		}
		produced, err := dependency8288.DecodeInclusionMaterial(raw)
		if err != nil || len(produced.Transactions) != 1 || !bytes.Equal(produced.Transactions[0], publicWire) || len(produced.Proof) == 0 {
			t.Fatal("self-contained original output", err)
		}
		if valid, err := b.VerifyInclusionListPq(t.Context(), raw, 24); err != nil || !valid {
			t.Fatal("real material service verify", valid, err)
		}
		produced.DependenciesHash[0] ^= 1
		corrupt, err := dependency8288.EncodeInclusionMaterial(produced)
		if err != nil {
			t.Fatal(err)
		}
		if valid, err := b.VerifyInclusionListPq(t.Context(), corrupt, 24); err != nil || valid {
			t.Fatal("wrong statement not completed false", valid, err)
		}
		if _, err = b.GetInclusionListPq(t.Context(), genesis.Hash(), 24); !errors.Is(err, dependency8288.ErrUnavailable) {
			t.Fatal("producer wrong head", err)
		}
		entropy := b.ilEntropy
		b.ilEntropy = bytes.NewReader(nil)
		if _, err = b.GetInclusionListPq(t.Context(), empty.Hash(), 24); !errors.Is(err, dependency8288.ErrUnavailable) {
			t.Fatal("entropy outage became empty success", err)
		}
		b.ilEntropy = entropy
		canceled, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err = b.GetInclusionListPq(canceled, empty.Hash(), 24); !errors.Is(err, dependency8288.ErrUnavailable) {
			t.Fatal("canceled producer", err)
		}
		// Actual private HTTP Engine endpoint verifies the exported package.
		api := engine.NewEngineAPI(b)
		server := httptest.NewServer(api.Handler())
		defer server.Close()
		request := map[string]any{"jsonrpc": "2.0", "id": 17, "method": "engine_verifyInclusionListPqV1", "params": []string{"0x" + hex.EncodeToString(raw), "0x18"}}
		requestWire, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		reply, err := server.Client().Post(server.URL, "application/json", strings.NewReader(string(requestWire)))
		if err != nil {
			t.Fatal(err)
		}
		defer reply.Body.Close()
		var response struct {
			Result bool
			Error  json.RawMessage
		}
		if err = json.NewDecoder(reply.Body).Decode(&response); err != nil || !response.Result || len(response.Error) != 0 {
			t.Fatal("actual native Engine HTTP material verifier", response, err)
		}
		// A separate closed native verifier is a service error, never false.
		on := newTestBackendNode(t)
		on.blockchain = outageChain
		on.txPool = txpool.New(txpool.DefaultConfig(), outageChain.State())
		ob := NewEngineBackend(on)
		valid, verifyErr := ob.VerifyInclusionListPq(t.Context(), raw, 24)
		ob.Close()
		if valid || !errors.Is(verifyErr, dependency8288.ErrUnavailable) {
			t.Fatal("native service outage became completed rejection", valid, verifyErr)
		}
	})
	// Current compact verdicts retain their native version, while pre-predicate
	// compact entries require resubmission, never silently inheriting FULL.
	if err = bc.PruneBogotaPayloads(2); err != nil {
		t.Fatal(err)
	}
	compact, err := bc.ReadBogotaPayload(empty.Hash())
	if err != nil || compact.HasInclusionListView() || compact.NativeILVersion != chain.NativeILVersion || compact.Satisfied {
		t.Fatal("compact native version", err)
	}
	key := append([]byte("engine/bogota-verdict/"), empty.Hash().Bytes()...)
	compact.NativeILVersion = 0
	raw, err := json.Marshal(compact)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Put(key, raw); err != nil {
		t.Fatal(err)
	}
	fc, satisfied, err = b.ForkchoiceUpdatedBogota(payload.ForkchoiceStateV1{HeadBlockHash: empty.Hash()}, nil)
	if err != nil || fc.PayloadStatus.Status != engine.StatusSyncing || satisfied {
		t.Fatal("old compact native predicate reused", fc, satisfied, err)
	}
	compact.NativeILVersion = 1
	raw, err = json.Marshal(compact)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Put(key, raw); err != nil {
		t.Fatal(err)
	}
	fc, satisfied, err = b.ForkchoiceUpdatedBogota(payload.ForkchoiceStateV1{HeadBlockHash: empty.Hash()}, nil)
	if err != nil || fc.PayloadStatus.Status != engine.StatusSyncing || satisfied {
		t.Fatal("version1 compact native predicate reused without original packages", fc, satisfied, err)
	}
	b.cancelBuilds()
	if _, err = b.verifyNativeInclusionMaterials(12, [][]byte{wire}, [][]byte{material}); !errors.Is(err, dependency8288.ErrUnavailable) {
		t.Fatal("local verifier cancellation became rejection", err)
	}
	if eligible, err = b.nativeFrameInclusionEligible(end, tx, new(gaspool.GasPool).AddGas(empty.GasLimit()), coverage); eligible || !errors.Is(err, dependency8288.ErrUnavailable) {
		t.Fatal("canceled prefix excused omission", eligible, err)
	}

}

type nativeILReadFault struct {
	state.StateDB
	err error
}

func (s *nativeILReadFault) Error() error { return s.err }
