package journal

import (
	"bytes"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

// Codec-only public inputs: no cryptographic acceptance is claimed here.
func journalPrivateFrame(t *testing.T, key byte) *types.Transaction {
	t.Helper()
	verifier := types.ProofClaimsVerifierAddresses()[2]
	data := make([]byte, 64+7740)
	data[0] = key
	p := &types.FrameProof12714{ChainID: big.NewInt(1337), Sender: types.Address{19: key}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{{Mode: types.ModeProofClaims75fa, Target: &verifier, Data: data, Limits: types.FrameGasLimits{Execution: 13300}}, {Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}}}}
	p, err := p.WithProofClaimsRevision(types.LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	tx := types.NewFrameTransaction12714(p)
	if err := tx.BindPQ8288(); err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestFrameWitnessLookupPreservesFullCodecAndStreamsOversizedUnrelatedLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "transactions.rlp")
	j, err := NewTxJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	first, second, remote := journalPrivateFrame(t, 1), journalPrivateFrame(t, 2), journalPrivateFrame(t, 3)
	if err := j.Insert(first, true); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(append(bytes.Repeat([]byte{'x'}, 1<<20), '\n')); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := j.Insert(second, true); err != nil {
		t.Fatal(err)
	}
	if err := j.Insert(remote, false); err != nil {
		t.Fatal(err)
	}
	legacy := makeJournalTx(0, 1)
	if err := j.Insert(legacy, true); err != nil {
		t.Fatal(err)
	}
	wanted := map[types.Hash]struct{}{first.Hash(): {}, second.Hash(): {}, remote.Hash(): {}, legacy.Hash(): {}}
	found, err := j.LookupFrameWitnesses(wanted)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 2 {
		t.Fatal("unexpected local Frame selection", len(found))
	}
	for _, original := range []*types.Transaction{first, second} {
		restored := found[original.Hash()]
		if restored == nil || restored.UsesPQ8288() {
			t.Fatal("lookup invented network identity")
		}
		if err := restored.BindPQ8288(); err != nil {
			t.Fatal(err)
		}
		before, err := original.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		after, err := restored.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		if restored.Hash() != original.Hash() || !bytes.Equal(before, after) || restored.Inner().(*types.FrameTx8141).ProofProfile12714().IsStripped8288(0) {
			t.Fatal("lookup changed private ID or original witness bytes")
		}
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := j.LookupFrameWitnesses(wanted); !errors.Is(err, ErrJournalClosed) {
		t.Fatal(err)
	}
}
