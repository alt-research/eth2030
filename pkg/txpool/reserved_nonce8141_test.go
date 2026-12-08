package txpool

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestReservedNonceKeys8141PoolAdmissionActivationAndHeadRevalidation(t *testing.T) {
	pool, db, _ := framePoolFixture(t)
	cfg := *config.TestConfigHogota
	zero, at := uint64(0), uint64(100)
	cfg.Proof12714Time, cfg.Proof12714Revision, cfg.Proof12714Verifiers = &zero, types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
	cfg.EIP8141ReservedNonceKeysTime, cfg.EIP8250Time = &at, nil
	sender := framePoolAddress(t, 1)
	makeTx := func(reserved bool) *types.Transaction {
		t.Helper()
		p := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: sender,
			Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(2)},
			Frames: []types.Frame8141{
				{Mode: types.ModeProofClaims75fa, Target: &cfg.Proof12714Verifiers.Secp256k1, Data: make([]byte, 129), Limits: types.FrameGasLimits{Execution: 3100}},
				{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 1000}},
			},
		}
		copy(p.Frames[0].Data[12:32], sender[:])
		var err error
		p, err = p.WithProofClaimsRevision(types.LatestProofClaimsRevision)
		if err != nil {
			t.Fatal(err)
		}
		if reserved {
			p, err = p.WithReservedNonceKeys8141()
			if err != nil {
				t.Fatal(err)
			}
		}
		hash, err := p.SigningHash()
		if err != nil {
			t.Fatal(err)
		}
		key, err := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
		if err != nil {
			t.Fatal(err)
		}
		sig, err := gethcrypto.Sign(hash[:], key)
		if err != nil {
			t.Fatal(err)
		}
		p.Frames[0].Data[64] = sig[64]
		copy(p.Frames[0].Data[65:], sig[:64])
		return types.NewFrameTransaction12714(p)
	}
	historical, reserved := makeTx(false), makeTx(true)
	root := db.GetRoot()
	pool.SetForkRules(&cfg, 99)
	if err := pool.AddRemote(reserved); err == nil {
		t.Fatal("reserved layout admitted before activation")
	}
	if err := pool.AddRemote(historical); err != nil {
		t.Fatal("historical layout before activation", err)
	}
	pool.SetForkRules(&cfg, 100)
	pool.Reset(db)
	if pool.Get(historical.Hash()) != nil {
		t.Fatal("activation retained historical wire schema")
	}
	if err := pool.AddRemote(historical); err == nil {
		t.Fatal("old layout admitted after activation")
	}
	if err := pool.AddRemote(reserved); err != nil {
		t.Fatal("reserved empty keys incorrectly require EIP8250", err)
	}
	if pool.Count() != 1 || db.GetRoot() != root || db.GetNonce(sender) != 0 {
		t.Fatal("admission mutated live state or lost pending transaction")
	}
	db.SetNonce(sender, 1)
	pool.Reset(db)
	if pool.Count() != 0 {
		t.Fatal("account nonce change did not evict reserved transaction")
	}
	db.SetNonce(sender, 0)
	if err := pool.AddRemote(reserved); err != nil {
		t.Fatal("account nonce reorg did not permit re-admission", err)
	}
	pool.SetForkRules(&cfg, 99)
	pool.Reset(db)
	if pool.Count() != 0 {
		t.Fatal("fork rollback retained future wire schema")
	}
}
