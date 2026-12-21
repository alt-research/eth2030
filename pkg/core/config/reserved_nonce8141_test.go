package config

import (
	"encoding/json"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestReservedNonceKeys8141ExplicitActivationAndPersistedCompatibility(t *testing.T) {
	before := *TestConfigHogota
	zero, activation := uint64(0), uint64(100)
	before.Proof12714Time, before.Proof12714Revision, before.Proof12714Verifiers = &zero, types.LatestProofClaimsRevision, ProofClaimsVerifiers()
	after := before
	after.EIP8141ReservedNonceKeysTime = &activation
	if err := after.Validate(); err != nil {
		t.Fatal(err)
	}
	if before.IsEIP8141ReservedNonceKeys(100) || after.IsEIP8141ReservedNonceKeys(99) || !after.IsEIP8141ReservedNonceKeys(100) || after.IsEIP8250(100) {
		t.Fatal("reserved layout enabled keyed behavior or ignored activation")
	}
	if !after.FrameExtensions(100).ReservedNonceKeys8141 || after.FrameExtensions(100).KeyedNonces {
		t.Fatal("independent layout selector did not reach consumers")
	}
	if CheckConfigCompatible(&before, &after, 1, 99) != nil {
		t.Fatal("unexecuted activation is incompatible")
	}
	for _, pair := range [][2]*ChainConfig{{&before, &after}, {&after, &before}} {
		err := CheckConfigCompatible(pair[0], pair[1], 1, 100)
		if err == nil || err.ForkName != "EIP8141ReservedNonceKeys" {
			t.Fatal("executed layout silently changed", err)
		}
	}
	wire, err := json.Marshal(&after)
	if err != nil {
		t.Fatal(err)
	}
	var restored ChainConfig
	if err := json.Unmarshal(wire, &restored); err != nil || restored.Validate() != nil || restored.FrameExtensions(100) != after.FrameExtensions(100) {
		t.Fatal("persisted layout changed", err)
	}
	for _, mutate := range []func(*ChainConfig){
		func(c *ChainConfig) { c.Proof12714Time = nil },
		func(c *ChainConfig) { c.Proof12714Revision = types.ProofClaimsRevision },
		func(c *ChainConfig) { later := activation + 1; c.Proof12714Time = &later },
	} {
		bad := after
		mutate(&bad)
		if bad.Validate() == nil {
			t.Fatal("invalid reserved-layout prerequisite accepted")
		}
	}
	// Existing active keyed combinations retain their seven-field layout and
	// allow nonempty keys, irrespective of the new optional marker.
	after.EIP8250Time = &zero
	if after.Validate() != nil || !after.FrameExtensions(100).KeyedNonces {
		t.Fatal("existing keyed composition lost")
	}
	if MainnetConfig.IsEIP8141ReservedNonceKeys(100000000000) {
		t.Fatal("unassigned draft activated on public preset")
	}
}
