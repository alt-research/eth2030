//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"testing"

	coreblock "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/framewallet"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/eth2030/eth2030/node"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
	gethcommon "github.com/ethereum/go-ethereum/common"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

type walletNetwork struct {
	t        *testing.T
	fixtures []*pqNodeFixture
	configs  []node.Config
}

func (n *walletNetwork) record(event map[string]any) {
	n.t.Helper()
	event["case"] = n.t.Name()
	data, err := json.Marshal(event)
	if err != nil {
		n.t.Fatal(err)
	}
	// Only public per-test accounts/keys are used. Preserve actual signed bytes,
	// state roots and business readbacks in the native CI's retained JSONL log.
	n.t.Logf("PQ_WALLET_EVIDENCE %s", data)
}

func (n *walletNetwork) selectBlock(block *types.Block) {
	n.t.Helper()
	for _, f := range n.fixtures {
		bc := f.node.Blockchain()
		if err := bc.InsertSyncedBlock(block); err != nil {
			n.t.Fatal(err)
		}
		status, err := f.engine.ForkchoiceUpdated(payload.ForkchoiceStateV1{HeadBlockHash: block.Hash(), FinalizedBlockHash: bc.Genesis().Hash()}, nil)
		if err != nil || status.PayloadStatus.Status != "VALID" {
			n.t.Fatalf("select block: %+v %v", status, err)
		}
	}
	if n.fixtures[0].node.Blockchain().State().GetRoot() != n.fixtures[1].node.Blockchain().State().GetRoot() {
		n.t.Fatal("two native importers disagree")
	}
}

func (n *walletNetwork) build(parent *types.Block, pool bool, offset uint64) (*types.Block, []*types.Receipt) {
	n.t.Helper()
	bc := n.fixtures[0].node.Blockchain()
	s, err := bc.StateAtBlock(parent)
	if err != nil {
		n.t.Fatal(err)
	}
	var reader coreblock.TxPoolReader
	if pool {
		reader = pqPoolReader{n.fixtures[0].node.TxPool()}
	}
	builder := coreblock.NewBlockBuilder(bc.Config(), bc, reader)
	builder.SetState(s)
	beacon, slot := types.Hash{}, parent.NumberU64()+offset
	block, receipts, err := builder.BuildBlock(parent.Header(), &coreblock.BuildBlockAttributes{
		Timestamp: parent.Time() + 6*offset, SlotNumber: &slot, GasLimit: 10000000,
		BeaconRoot: &beacon, Withdrawals: []*types.Withdrawal{},
	})
	if err != nil {
		n.t.Fatal(err)
	}
	return block, receipts
}

func (n *walletNetwork) mine(raw []byte) (*types.Block, *types.Receipt) {
	n.t.Helper()
	var hash types.Hash
	if err := n.fixtures[0].rpc.call("eth_sendRawTransaction", &hash, "0x"+hex.EncodeToString(raw)); err != nil {
		n.t.Fatal("submit", err)
	}
	bc := n.fixtures[0].node.Blockchain()
	root := bc.State().GetRoot()
	block, receipts := n.build(bc.CurrentBlock(), true, 1)
	if len(receipts) != 1 || len(block.Transactions()) != 1 || block.Transactions()[0].Hash() != hash {
		n.t.Fatalf("builder omitted submitted wallet operation: %d", len(receipts))
	}
	if bc.State().GetRoot() != root {
		n.t.Fatal("builder published speculative wallet state")
	}
	n.selectBlock(block)
	for _, f := range n.fixtures {
		var r map[string]any
		if err := f.rpc.call("eth_getTransactionReceipt", &r, hash.Hex()); err != nil || r["blockHash"] != block.Hash().Hex() {
			n.t.Fatal("receipt readback", r, err)
		}
		n.record(map[string]any{"kind": "import", "raw_transaction": "0x" + hex.EncodeToString(raw), "transaction_hash": hash.Hex(), "block_hash": block.Hash().Hex(), "before_root": root.Hex(), "after_root": block.Root().Hex(), "receipt": r})
	}
	return block, receipts[0]
}

func (n *walletNetwork) reject(raw []byte) {
	n.t.Helper()
	f := n.fixtures[0]
	root, head := f.node.Blockchain().State().GetRoot(), f.node.Blockchain().CurrentBlock().Hash()
	var hash types.Hash
	err := f.rpc.call("eth_sendRawTransaction", &hash, "0x"+hex.EncodeToString(raw))
	if err == nil {
		n.t.Fatal("unauthorized operation admitted")
	}
	if root != f.node.Blockchain().State().GetRoot() || head != f.node.Blockchain().CurrentBlock().Hash() {
		n.t.Fatal("rejected authorization changed canonical state")
	}
	tx, decodeErr := types.DecodeTxRLP(raw)
	if decodeErr != nil {
		n.t.Fatal("negative control is not a valid envelope", decodeErr)
	}
	f.node.Blockchain().Config().BindProofTransaction(tx, f.node.Blockchain().CurrentBlock().Time())
	if f.node.TxPool().Get(tx.Hash()) != nil {
		n.t.Fatal("rejected authorization retained in pool")
	}
	n.record(map[string]any{"kind": "rejected", "raw_transaction": "0x" + hex.EncodeToString(raw), "reason": err.Error(), "unchanged_root": root.Hex(), "head": head.Hex()})
}

func (n *walletNetwork) query(address types.Address, signature string, args ...types.Hash) []byte {
	n.t.Helper()
	var expected []byte
	for _, f := range n.fixtures {
		var result string
		if err := f.rpc.call("eth_call", &result, map[string]any{"to": address.Hex(), "data": "0x" + hex.EncodeToString(walletCall(signature, args...))}, "latest"); err != nil {
			n.t.Fatal(err)
		}
		data, err := hex.DecodeString(result[2:])
		if err != nil {
			n.t.Fatal(err)
		}
		if expected != nil && !bytes.Equal(expected, data) {
			n.t.Fatal("native HTTP getters disagree")
		}
		expected = data
	}
	n.record(map[string]any{"kind": "business_readback", "contract": address.Hex(), "data": "0x" + hex.EncodeToString(walletCall(signature, args...)), "result": "0x" + hex.EncodeToString(expected)})
	return expected
}

func walletCall(signature string, args ...types.Hash) []byte {
	data := append([]byte(nil), gethcrypto.Keccak256([]byte(signature))[:4]...)
	for _, arg := range args {
		data = append(data, arg[:]...)
	}
	return data
}
func walletAddress(a types.Address) types.Hash { return types.BytesToHash(a[:]) }
func walletAmount(v uint64) types.Hash         { return types.BytesToHash(new(big.Int).SetUint64(v).Bytes()) }
func walletBody(to types.Address, data []byte) types.Frame8141 {
	return types.Frame8141{Mode: types.ModeSender, Target: &to, Data: data, Limits: types.FrameGasLimits{Execution: 1000000, State: 250000}}
}

// Real signatures authorize real compiled ERC-20 calls through HTTP, the pool,
// block builder, two native importers and durable restart. Forkchoice is driven
// by this harness: these are EL results, not an independent CL finality claim.
func TestPQWalletMigrationAssetsRotationRecoveryAndSponsorship(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, initial, cfg, _ := proofFixture12714(t)
	zero := uint64(0)
	cfg.Proof12714Revision, cfg.Proof12714Verifiers = types.ProofClaimsRevision, config.ProofClaimsVerifiers()
	cfg.EIP8298Time, cfg.EIP8298DeferredTime, cfg.EIP8151Time = &zero, &zero, &zero
	cfg.EIP8298Revision = config.DeferredAdoptionRevision
	legacyKey, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	alice := types.Address(gethcrypto.PubkeyToAddress(legacyKey.PublicKey))
	p.Sender = alice
	initial.AddBalance(alice, big.NewInt(1000000000000))
	factory, spender, reverter := types.Address{18: 0x92, 19: 1}, types.Address{18: 0x92, 19: 2}, types.Address{18: 0x92, 19: 3}
	delegate, template := types.Address{18: 0x92, 19: 4}, types.Address{18: 0x92, 19: 5}
	bob, sponsor, sponsored := types.Address{18: 0x92, 19: 6}, types.Address{18: 0x92, 19: 7}, types.Address{18: 0x92, 19: 8}
	for address, name := range map[types.Address]string{factory: "DemoAssetFactory", spender: "DemoSpender", reverter: "DemoReverter"} {
		_, code, err := framewallet.DemoContract(name)
		if err != nil {
			t.Fatal(err)
		}
		initial.SetCode(address, code)
	}
	bootstrap, err := framewallet.MigrationRuntime(template)
	if err != nil {
		t.Fatal(err)
	}
	initial.SetCode(delegate, bootstrap)
	initial.SetCode(template, framewallet.Runtime())
	initial.SetCode(alice, types.AddressToDelegation(delegate))
	initial.AddBalance(sponsor, big.NewInt(1000000000000))
	initial.SetCode(sponsored, framewallet.Runtime())
	initial.AddBalance(bob, big.NewInt(1))
	seeds := [][32]byte{{0x81}, {0x82}, {0x83}, {0x84}, {0x85}, {0x86}}
	keys := make([]types.Hash, len(seeds))
	for i, seed := range seeds {
		signed, err := b.SignFixture(seed, [32]byte{})
		if err != nil {
			t.Fatal(err)
		}
		keys[i] = types.Hash(signed.Claim.Key)
	}
	sponsorCode, err := framewallet.SponsorRuntime(keys[4])
	if err != nil {
		t.Fatal(err)
	}
	initial.SetCode(sponsor, sponsorCode)
	wire := pqGenesisWire(t, p, initial, cfg, factory, spender, reverter, delegate, template, bob, sponsor, sponsored)
	var genesis map[string]any
	if err := json.Unmarshal(wire, &genesis); err != nil {
		t.Fatal(err)
	}
	alloc := genesis["alloc"].(map[string]any)
	for address, key := range map[types.Address]types.Hash{sponsored: keys[5]} {
		alloc[address.Hex()].(map[string]any)["storage"] = map[string]string{(types.Hash{}).Hex(): key.Hex()}
	}
	wire, err = json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	n := &walletNetwork{t: t}
	for range 2 {
		nc := pqNodeConfig(t, wire)
		n.configs = append(n.configs, nc)
		n.fixtures = append(n.fixtures, openPQNode(t, &nc))
	}
	t.Cleanup(func() {
		for _, f := range n.fixtures {
			f.close(t)
		}
	})
	state := func() interface {
		GetNonce(types.Address) uint64
		GetBalance(types.Address) *big.Int
		GetState(types.Address, types.Hash) types.Hash
		GetCode(types.Address) []byte
	} {
		return n.fixtures[0].node.Blockchain().State()
	}
	encode := func(p *types.FrameProof12714) []byte {
		t.Helper()
		raw, err := p.Encode()
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	newTx := func(sender types.Address, proofs int, body []types.Frame8141) *types.FrameProof12714 {
		tx := &types.FrameProof12714{ChainID: big.NewInt(1337), Sender: sender, Nonce: state().GetNonce(sender), Fees: types.FrameFeeBudget{MaxFee: big.NewInt(10000000), MaxPriorityFeePerGas: big.NewInt(2)}}
		for range proofs {
			tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeProof12714, Target: &cfg.Proof12714Verifiers.LeanSPHINCS, Data: make([]byte, 64+leanvm.SignatureBytes), Limits: types.FrameGasLimits{Execution: 13300}})
		}
		tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 20000}})
		tx.Frames = append(tx.Frames, body...)
		return tx
	}
	signPQ := func(tx *types.FrameProof12714, indices ...int) []byte {
		t.Helper()
		for i, k := range indices {
			copy(tx.Frames[i].Data[:32], keys[k][:])
		}
		digest, err := tx.SigningHash()
		if err != nil {
			t.Fatal(err)
		}
		for i, k := range indices {
			signed, err := b.SignFixture(seeds[k], digest)
			if err != nil {
				t.Fatal(err)
			}
			copy(tx.Frames[i].Data[64:], signed.Signature)
		}
		return encode(tx)
	}
	pqRaw := func(k int, body ...types.Frame8141) []byte { return signPQ(newTx(alice, 1, body), k) }
	legacyRaw := func(to types.Address, data []byte) []byte {
		toGeth := gethcommon.Address(to)
		tx, err := gethtypes.SignTx(gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: big.NewInt(1337), Nonce: state().GetNonce(alice), GasTipCap: big.NewInt(2), GasFeeCap: big.NewInt(10), Gas: 7000000, To: &toGeth, Value: new(big.Int), Data: data}), gethtypes.LatestSignerForChainID(big.NewInt(1337)), legacyKey)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := tx.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	run := func(name string, fn func(*testing.T)) {
		if !t.Run(name, func(st *testing.T) {
			n.t = st
			defer func() { n.t = t }()
			fn(st)
		}) {
			t.FailNow()
		}
	}
	var token types.Address
	checkBalance := func(owner types.Address, want uint64) {
		t.Helper()
		got := new(big.Int).SetBytes(n.query(token, "balanceOf(address)", walletAddress(owner)))
		if got.Cmp(new(big.Int).SetUint64(want)) != 0 {
			t.Fatalf("token balance %s: got %s want %d", owner, got, want)
		}
	}
	fee := func(r *types.Receipt) *big.Int {
		if r.EffectiveGasPrice == nil {
			t.Fatal("missing fee price")
		}
		return new(big.Int).Mul(new(big.Int).SetUint64(r.GasUsed), r.EffectiveGasPrice)
	}
	run("legacy-assets-before-migration", func(t *testing.T) {
		_, r := n.mine(legacyRaw(factory, walletCall("deploy()")))
		if r.Status != 1 {
			t.Fatal("actual token creation failed")
		}
		value := n.query(factory, "last()")
		if len(value) != 32 {
			t.Fatal("factory result")
		}
		copy(token[:], value[12:])
		if len(state().GetCode(token)) == 0 {
			t.Fatal("factory did not deploy token")
		}
		checkBalance(alice, 1000000)
		n.mine(legacyRaw(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(100))))
		checkBalance(alice, 999900)
		checkBalance(bob, 100)
	})
	run("same-address-migration", func(t *testing.T) {
		data, err := framewallet.MigrationData(keys[0], keys[2])
		if err != nil {
			t.Fatal(err)
		}
		tx := newTx(alice, 1, []types.Frame8141{walletBody(alice, data)})
		tx.Frames[0].Target = &cfg.Proof12714Verifiers.Secp256k1
		tx.Frames[0].Data = make([]byte, 129)
		tx.Frames[0].Limits.Execution = 3100
		copy(tx.Frames[0].Data[12:32], alice[:])
		digest, err := tx.SigningHash()
		if err != nil {
			t.Fatal(err)
		}
		sig, err := gethcrypto.Sign(digest[:], legacyKey)
		if err != nil {
			t.Fatal(err)
		}
		tx.Frames[0].Data[64] = sig[64]
		copy(tx.Frames[0].Data[65:], sig[:64])
		_, r := n.mine(encode(tx))
		if r.FrameResults8141[2].Status != 1 || !bytes.Equal(state().GetCode(alice), framewallet.Runtime()) {
			t.Fatal("migration failed")
		}
		checkBalance(alice, 999900)
		checkBalance(bob, 100)
		n.reject(legacyRaw(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(100))))
		// A fresh, cryptographically valid classical PROOF also loses authority;
		// rejection is not just the ordinary-envelope EIP-3607 code check.
		tx.Nonce = state().GetNonce(alice)
		tx.Frames[2] = walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(100)))
		digest, err = tx.SigningHash()
		if err != nil {
			t.Fatal(err)
		}
		sig, err = gethcrypto.Sign(digest[:], legacyKey)
		if err != nil {
			t.Fatal(err)
		}
		tx.Frames[0].Data[64] = sig[64]
		copy(tx.Frames[0].Data[65:], sig[:64])
		n.reject(encode(tx))
	})
	run("pq-payment-and-business-fees", func(t *testing.T) {
		before, bobBefore := new(big.Int).Set(state().GetBalance(alice)), new(big.Int).Set(state().GetBalance(bob))
		pay := walletBody(bob, nil)
		pay.Value = big.NewInt(17)
		_, r := n.mine(pqRaw(0, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(10))), pay))
		want := new(big.Int).Sub(before, new(big.Int).Add(fee(r), big.NewInt(17)))
		if state().GetBalance(alice).Cmp(want) != 0 || state().GetBalance(bob).Cmp(new(big.Int).Add(bobBefore, big.NewInt(17))) != 0 {
			t.Fatal("PQ payment or fee conservation")
		}
		checkBalance(alice, 999890)
		checkBalance(bob, 110)
	})
	run("approve-spend-and-revoke", func(t *testing.T) {
		approve := walletBody(token, walletCall("approve(address,uint256)", walletAddress(spender), walletAmount(15)))
		approve.Flags = types.FrameAtomicBatch
		pull := walletBody(spender, walletCall("pull(address,address,address,uint256)", walletAddress(token), walletAddress(alice), walletAddress(bob), walletAmount(15)))
		_, r := n.mine(pqRaw(0, approve, pull))
		for _, f := range r.FrameResults8141 {
			if f.Status != 1 {
				t.Fatal("authorized ERC-20 business call failed")
			}
		}
		checkBalance(alice, 999875)
		checkBalance(bob, 125)
		if new(big.Int).SetBytes(n.query(token, "allowance(address,address)", walletAddress(alice), walletAddress(spender))).Sign() != 0 {
			t.Fatal("spent allowance retained")
		}
		n.mine(pqRaw(0, walletBody(token, walletCall("approve(address,uint256)", walletAddress(spender), walletAmount(0)))))
	})
	run("atomic-business-failure-charges-once", func(t *testing.T) {
		before, nonce := new(big.Int).Set(state().GetBalance(alice)), state().GetNonce(alice)
		approve := walletBody(token, walletCall("approve(address,uint256)", walletAddress(spender), walletAmount(99)))
		approve.Flags = types.FrameAtomicBatch
		_, r := n.mine(pqRaw(0, approve, walletBody(reverter, walletCall("fail()"))))
		// EIP-8141 retains executed statuses while rolling back batch state,
		// state gas and logs; successful approval is still reported successful.
		if r.FrameResults8141[2].Status != 1 || r.FrameResults8141[3].Status != 0 || r.FrameResults8141[2].GasUsed.State != 0 || len(r.Logs) != 0 || state().GetNonce(alice) != nonce+1 || state().GetBalance(alice).Cmp(new(big.Int).Sub(before, fee(r))) != 0 {
			t.Fatal("failed atomic body nonce/fee accounting")
		}
		if new(big.Int).SetBytes(n.query(token, "allowance(address,address)", walletAddress(alice), walletAddress(spender))).Sign() != 0 || new(big.Int).SetBytes(n.query(reverter, "writes()")).Sign() != 0 {
			t.Fatal("failed atomic business call leaked state")
		}
		checkBalance(alice, 999875)
		checkBalance(bob, 125)
	})
	run("rotate-primary-and-reject-retired-key", func(t *testing.T) {
		data, err := framewallet.RotatePrimary(keys[1])
		if err != nil {
			t.Fatal(err)
		}
		n.mine(pqRaw(0, walletBody(alice, data)))
		if state().GetState(alice, types.Hash{}) != keys[1] {
			t.Fatal("primary not rotated")
		}
		n.reject(pqRaw(0, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(100)))))
		n.mine(pqRaw(1, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(1)))))
		checkBalance(alice, 999874)
		checkBalance(bob, 126)
	})
	run("restart-and-pq-recovery", func(t *testing.T) {
		roots := []types.Hash{n.fixtures[0].node.Blockchain().State().GetRoot(), n.fixtures[1].node.Blockchain().State().GetRoot()}
		for i, f := range n.fixtures {
			f.close(t)
			n.fixtures[i] = openPQNode(t, &n.configs[i])
			if n.fixtures[i].node.Blockchain().State().GetRoot() != roots[i] {
				t.Fatal("restart changed wallet/assets")
			}
		}
		data, err := framewallet.RotatePrimary(keys[3])
		if err != nil {
			t.Fatal(err)
		}
		n.mine(pqRaw(2, walletBody(alice, data)))
		n.reject(pqRaw(1, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(100)))))
		n.mine(pqRaw(3, walletBody(alice, framewallet.RotateRecovery(types.Hash{}))))
		n.reject(pqRaw(2, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(100)))))
		checkBalance(alice, 999874)
		checkBalance(bob, 126)
	})
	run("zero-primary-fails-with-fee", func(t *testing.T) {
		before, nonce := new(big.Int).Set(state().GetBalance(alice)), state().GetNonce(alice)
		data := make([]byte, 64)
		data[31] = 1
		_, r := n.mine(pqRaw(3, walletBody(alice, data)))
		if r.FrameResults8141[2].Status != 0 || state().GetState(alice, types.Hash{}) != keys[3] || state().GetNonce(alice) != nonce+1 || state().GetBalance(alice).Cmp(new(big.Int).Sub(before, fee(r))) != 0 {
			t.Fatal("invalid rotation changed key or fee semantics")
		}
	})
	run("sponsored-token-payment-with-zero-eth", func(t *testing.T) {
		n.mine(pqRaw(3, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(sponsored), walletAmount(7)))))
		tx := newTx(sponsored, 2, nil)
		tx.Frames[2].Flags = 2
		tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeVerify, Target: &sponsor, Flags: 1, Limits: types.FrameGasLimits{Execution: 20000}}, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(5))))
		before := new(big.Int).Set(state().GetBalance(sponsor))
		_, r := n.mine(signPQ(tx, 5, 4))
		if r.Payer != sponsor || state().GetBalance(sponsored).Sign() != 0 || state().GetBalance(sponsor).Cmp(new(big.Int).Sub(before, fee(r))) != 0 {
			t.Fatal("sponsor/sender charges not separated")
		}
		checkBalance(sponsored, 2)
		checkBalance(bob, 131)
		bad := newTx(sponsored, 2, nil)
		bad.Frames[2].Flags = 2
		bad.Frames = append(bad.Frames, types.Frame8141{Mode: types.ModeVerify, Target: &sponsor, Flags: 1, Limits: types.FrameGasLimits{Execution: 20000}})
		n.reject(signPQ(bad, 5, 3)) // valid proof, wrong sponsor authority
		bad.Fees.MaxFee = big.NewInt(2000000000000)
		n.reject(signPQ(bad, 5, 4))
		// A separately keyed sender and its consenting sponsor cannot rotate
		// Alice's key by targeting her wallet in their own SENDER body.
		attackData, err := framewallet.RotatePrimary(keys[5])
		if err != nil {
			t.Fatal(err)
		}
		attack := newTx(sponsored, 2, nil)
		attack.Frames[2].Flags = 2
		attack.Frames = append(attack.Frames, types.Frame8141{Mode: types.ModeVerify, Target: &sponsor, Flags: 1, Limits: types.FrameGasLimits{Execution: 20000}}, walletBody(alice, attackData))
		_, rejectedBody := n.mine(signPQ(attack, 5, 4))
		if rejectedBody.FrameResults8141[4].Status != 0 || state().GetState(alice, types.Hash{}) != keys[3] {
			t.Fatal("foreign sender rotated another account's authority")
		}
	})
	run("reorg-restores-assets-and-authority", func(t *testing.T) {
		parent := n.fixtures[0].node.Blockchain().CurrentBlock()
		data, err := framewallet.RotatePrimary(keys[1])
		if err != nil {
			t.Fatal(err)
		}
		raw := pqRaw(3, walletBody(token, walletCall("transfer(address,uint256)", walletAddress(bob), walletAmount(23))), walletBody(alice, data))
		a, _ := n.mine(raw)
		checkBalance(bob, 154)
		alternative, _ := n.build(parent, false, 2)
		n.selectBlock(alternative)
		if state().GetState(alice, types.Hash{}) != keys[3] {
			t.Fatal("reorg retained orphan authority")
		}
		checkBalance(bob, 131)
		c, r := n.mine(raw)
		if c.Hash() == a.Hash() || r.TxHash != a.Transactions()[0].Hash() || state().GetState(alice, types.Hash{}) != keys[1] {
			t.Fatal("exact bytes not re-included under restored authority")
		}
		checkBalance(bob, 154)
	})
}
