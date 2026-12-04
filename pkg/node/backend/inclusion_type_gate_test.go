package backend

import (
	"math/big"
	"testing"

	blockpkg "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// EIP-7805 step 3 skips envelopes rejected by the current chain. The security
// allowlist must apply before an inactive prototype reaches the I+ policy gap.
func TestMerged7805OmissionRespectsSecurityTypeGates(t *testing.T) {
	cfg := *config.TestConfigHogota
	cfg.ChainID = big.NewInt(1337)
	zero := uint64(0)
	cfg.IPlusTime = &zero
	key, err := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	to := gethcrypto.PubkeyToAddress(key.PublicKey)
	db := state.NewMemoryStateDB()
	eips.ApplyBuilderRequestGenesis(db)
	db.AddBalance(types.Address(to), big.NewInt(1_000_000_000_000_000_000))
	genesis := types.NewBlock(&types.Header{Number: new(big.Int), GasLimit: 30_000_000, BaseFee: big.NewInt(1), Root: db.GetRoot()}, &types.Body{})
	bc, err := chain.NewBlockchain(&cfg, genesis, db, rawdb.NewMemoryDB())
	if err != nil {
		t.Fatal(err)
	}
	builder := blockpkg.NewBlockBuilder(&cfg, bc, nil)
	child, _, err := builder.BuildBlockWithResult(genesis.Header(), &blockpkg.BuildBlockAttributes{Timestamp: 12, GasLimit: genesis.GasLimit()})
	if err != nil {
		t.Fatal(err)
	}
	if err := bc.InsertBlock(child); err != nil {
		t.Fatal(err)
	}
	n := newTestBackendNode(t)
	n.blockchain = bc
	b := NewEngineBackend(n)
	t.Cleanup(b.Close)
	localTo := types.Address(to)
	var disabled [][]byte
	for _, tx := range []*types.Transaction{
		types.NewTransaction(&types.AATx{Sender: localTo, MaxFeePerGas: big.NewInt(1), MaxPriorityFeePerGas: big.NewInt(1), SenderValidationGas: 21_000, SenderExecutionGas: 21_000}),
		types.NewLocalTx(cfg.ChainID, 0, &localTo, new(big.Int), 21_000, big.NewInt(1), big.NewInt(1), nil, nil),
	} {
		raw, err := tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		disabled = append(disabled, raw)
		decoded, err := types.DecodeBlockTransaction(raw)
		if err != nil || cfg.ValidateBlockTransactionType(decoded, child.Number(), child.Time()) == nil {
			t.Fatal("fixture must be a canonical but disabled envelope", err)
		}
		if satisfied, err := b.CheckPayloadInclusionList(child.Hash(), [][]byte{raw}); err != nil || !satisfied {
			t.Fatalf("disabled type %d became an omission obligation: satisfied=%v err=%v", tx.Type(), satisfied, err)
		}
	}
	// The same payload still owes a valid ordinary transaction; type gating is
	// not a blanket exemption for the whole IL view.
	signed, err := gethtypes.SignTx(gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: cfg.ChainID, Gas: 50_000, GasFeeCap: big.NewInt(2), GasTipCap: big.NewInt(1), To: &to}), gethtypes.LatestSignerForChainID(cfg.ChainID), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if satisfied, err := b.CheckPayloadInclusionList(child.Hash(), append(disabled, raw)); err != nil || satisfied {
		t.Fatalf("valid ordinary omission lost enforcement: satisfied=%v err=%v", satisfied, err)
	}
	// An explicitly enabled research type still needs its own omission policy.
	cfg.ExperimentalAATx = true
	aa, err := types.NewTransaction(&types.AATx{Sender: localTo, MaxFeePerGas: big.NewInt(1), MaxPriorityFeePerGas: big.NewInt(1)}).EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.CheckPayloadInclusionList(child.Hash(), [][]byte{aa}); err == nil {
		t.Fatal("enabled research envelope silently acquired an omission policy")
	}
}
