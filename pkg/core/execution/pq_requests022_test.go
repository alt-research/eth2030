package execution

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/pqrequests"
	"github.com/eth2030/eth2030/core/types"
)

// No signature is mocked: the local verifier is deliberately absent. A node
// outage must restore the whole Frame transition before it emits any receipt.
func TestNativePQRequestOutageRestoresFrameStateAndBothGasBudgets(t *testing.T) {
	cfg, db, h := pqGenesisRequestsFixture(t)
	zero := uint64(0)
	cfg.PQ8288 = nil
	cfg.EIP8250Time, cfg.EIP7906Time = &zero, &zero
	cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &zero, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex), Requests: config.PQRequestsNativeProfile}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	pqrequests.ApplyNativePQGenesisRequests(db)
	caller := types.Address{18: 0x81, 19: 0x43}
	db.AddBalance(caller, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	db.SetNonce(caller, 1)
	db.SetCode(caller, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
	address := types.PQGenesisRequestAddresses()[0]
	input := make([]byte, 96+1556)
	input[0] = 1
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: caller, NonceSeq: 1, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{
		{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}},
		{Mode: types.ModeSender, Target: &address, Value: big.NewInt(1), Data: input, Limits: types.FrameGasLimits{Execution: 300000, State: 1000000}},
	}})
	cfg.BindProofTransaction(tx, h.Time)
	db.SetTxContext(tx.Hash(), 0)
	gp := new(gaspool.GasPool).AddGas(h.GasLimit)
	before, budget := db.GetRoot(), *gp
	receipt, _, err := ApplyTransaction(cfg, db, h, tx, gp)
	if !errors.Is(err, dependency8288.ErrUnavailable) || receipt != nil {
		t.Fatal("native Frame outage became a validity result", err, receipt)
	}
	if db.GetRoot() != before || *gp != budget {
		t.Fatalf("native Frame outage retained state/gas: state_equal=%v gas_before=%+v gas_after=%+v", db.GetRoot() == before, budget, *gp)
	}
}
