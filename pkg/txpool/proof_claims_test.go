package txpool

import (
	"fmt"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/framepay"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

func TestProofClaimsPoolHelperReservationAndRevalidation(t *testing.T) {
	testProofClaimsPoolHelperReservationAndRevalidation(t, types.ProofClaimsRevision)
}

func TestProofClaimsPoolHelperReservationAndRevalidationMode3(t *testing.T) {
	testProofClaimsPoolHelperReservationAndRevalidation(t, types.LatestProofClaimsRevision)
}

func testProofClaimsPoolHelperReservationAndRevalidation(t *testing.T, revision string) {
	pool, db, _ := framePoolFixture(t)
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Revision = revision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	pool.SetForkRules(&cfg, 100)
	payer := types.Address{19: 0x93}
	db.SetCode(payer, framepay.RuntimeProofClaims())
	db.SetCode(framepay.ProofClaimsHelper, framepay.HelperProofClaims())
	owner := framePoolAddress(t, 2)
	db.SetState(payer, types.Hash{}, types.BytesToHash(owner[:]))
	db.AddBalance(payer, big.NewInt(100000000))
	makeTx := func(senderKey int) *types.Transaction {
		p := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: framePoolAddress(t, senderKey), Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(2)}}
		for _, key := range []int{senderKey, 2} {
			data := make([]byte, 129)
			a := framePoolAddress(t, key)
			copy(data[12:32], a[:])
			p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeProof12714, Target: &cfg.Proof12714Verifiers.Secp256k1, Data: data, Limits: types.FrameGasLimits{Execution: 3100}})
		}
		p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeVerify, Flags: 2, Data: nil, Limits: types.FrameGasLimits{Execution: 1000}}, types.Frame8141{Mode: types.ModeVerify, Flags: 1, Target: &payer, Data: nil, Limits: types.FrameGasLimits{Execution: 30000}})
		p, err := p.WithProofClaimsRevision(revision)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			p.Frames[i].Mode = p.ProofMode()
		}
		h, err := p.SigningHash()
		if err != nil {
			t.Fatal(err)
		}
		for i, key := range []int{senderKey, 2} {
			k, _ := gethcrypto.HexToECDSA(fmt.Sprintf("%064x", key))
			s, err := gethcrypto.Sign(h[:], k)
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[i].Data[64] = s[64]
			copy(p.Frames[i].Data[65:], s[:64])
		}
		return types.NewFrameTransaction12714(p)
	}
	db.SetState(payer, types.Hash{31: 2}, types.BytesToHash(big.NewInt(98000000).Bytes()))
	first, second, third := makeTx(1), makeTx(3), makeTx(4)
	for _, tx := range []*types.Transaction{first, second} {
		if err := pool.AddRemote(tx); err != nil {
			t.Fatal("canonical reservation", err)
		}
	}
	if err := pool.AddRemote(third); err == nil {
		t.Fatal("pending withdrawal not reserved")
	}
	pool.Remove(first.Hash())
	if err := pool.AddRemote(third); err != nil {
		t.Fatal("reservation was not released", err)
	}
	db.SetCode(framepay.ProofClaimsHelper, []byte{0})
	pool.Reset(db)
	if pool.Count() != 0 {
		t.Fatal("changed helper retained canonical exception")
	}
}

type proofClaimsNonceReads struct {
	*state.MemoryStateDB
	reads int
}

func (s *proofClaimsNonceReads) GetNonce(a types.Address) uint64 {
	s.reads++
	return s.MemoryStateDB.GetNonce(a)
}

func (s *proofClaimsNonceReads) GetBalance(a types.Address) *big.Int {
	s.reads++
	return s.MemoryStateDB.GetBalance(a)
}
func (s *proofClaimsNonceReads) GetCode(a types.Address) []byte {
	s.reads++
	return s.MemoryStateDB.GetCode(a)
}

func TestProofClaimsInvalidProtocolProofRejectsBeforeSenderState(t *testing.T) {
	testProofClaimsInvalidProtocolProofRejectsBeforeSenderState(t, types.ProofClaimsRevision)
}

func TestProofClaimsInvalidProtocolProofRejectsBeforeSenderStateMode3(t *testing.T) {
	testProofClaimsInvalidProtocolProofRejectsBeforeSenderState(t, types.LatestProofClaimsRevision)
}

func testProofClaimsInvalidProtocolProofRejectsBeforeSenderState(t *testing.T, revision string) {
	pool, db, _ := framePoolFixture(t)
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Revision = revision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	pool.SetForkRules(&cfg, 100)
	sender := framePoolAddress(t, 1)
	data := make([]byte, 129)
	copy(data[12:32], sender[:])
	p := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(2)}, Frames: []types.Frame8141{{Mode: 4, Target: &cfg.Proof12714Verifiers.Secp256k1, Data: data, Limits: types.FrameGasLimits{Execution: 3100}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 1000}}}}
	p, err := p.WithProofClaimsRevision(revision)
	if err != nil {
		t.Fatal(err)
	}
	p.Frames[0].Mode = p.ProofMode()
	observed := &proofClaimsNonceReads{MemoryStateDB: db}
	pool.state = observed
	if err := pool.AddRemote(types.NewFrameTransactionClaims(p)); err == nil {
		t.Fatal("invalid secp proof accepted")
	}
	if observed.reads != 0 {
		t.Fatalf("invalid protocol proof forced %d sender state reads", observed.reads)
	}
}
