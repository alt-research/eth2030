package backend

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestPayloadIDBindsNativeILMaterialsWithoutChangingAbsentMaterial(t *testing.T) {
	digest, err := dependency8288.DependenciesHash(nil)
	if err != nil {
		t.Fatal(err)
	}
	source := func(nonce uint64) *dependency8288.VerifiedInclusion {
		t.Helper()
		tx := types.NewTransaction(&types.LegacyTx{Nonce: nonce, GasPrice: big.NewInt(1), Gas: 21000, Value: new(big.Int)})
		wire, err := tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		// No declared dependencies means no native proof is required. This
		// establishes crypto coverage only, not signature/state/IL eligibility.
		v, err := dependency8288.VerifyInclusionProof(t.Context(), nil, [][]byte{wire}, digest, []byte{}, types.FrameExtensions{Dependency8288: true})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	attrs := &block.BuildBlockAttributes{Timestamp: 12}
	base, err := generatePayloadID(types.Hash{31: 1}, attrs, 1)
	if err != nil {
		t.Fatal(err)
	}
	attrs.DependencyInclusions = []*dependency8288.VerifiedInclusion{}
	empty, err := generatePayloadID(types.Hash{31: 1}, attrs, 1)
	if err != nil || empty != base {
		t.Fatal("absent material changed existing payload identity", err)
	}
	attrs.DependencyInclusions = []*dependency8288.VerifiedInclusion{source(1)}
	first, err := generatePayloadID(types.Hash{31: 1}, attrs, 1)
	if err != nil {
		t.Fatal(err)
	}
	attrs.DependencyInclusions = []*dependency8288.VerifiedInclusion{source(2)}
	second, err := generatePayloadID(types.Hash{31: 1}, attrs, 1)
	if err != nil || first == second || first == base {
		t.Fatal("different IL material collided with a build generation", err)
	}
	attrs.DependencyInclusions = []*dependency8288.VerifiedInclusion{new(dependency8288.VerifiedInclusion)}
	if _, err := generatePayloadID(types.Hash{31: 1}, attrs, 1); err == nil {
		t.Fatal("unverified material acquired a cached build identity")
	}
}
