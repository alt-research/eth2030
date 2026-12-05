package config

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestPrivatePQRequestsExplicitGenesisAuthorityAndHistoricalIsolation(t *testing.T) {
	c := config8288()
	c.PQ8288.Requests = PQRequestsGenesisProfile
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if !c.IsPQRequests(0) {
		t.Fatal("private request profile not selected")
	}
	old := config8288()
	if old.IsPQRequests(0) || MainnetConfig.IsPQRequests(0) {
		t.Fatal("request profile leaked")
	}
	if CheckConfigCompatible(old, c, 0, 0) == nil {
		t.Fatal("request profile reinterpreted stored genesis")
	}
	encoded, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var restored ChainConfig
	if err := json.Unmarshal(encoded, &restored); err != nil || !restored.IsPQRequests(0) {
		t.Fatal(err)
	}
	at := uint64(0)
	c.PQRegistration = &PQRegistrationConfig{Profile: PQRegistrationHeze2f, Time: &at, ValidatorAddress: types.Address{0: 0x84, 19: 1}, BuilderAddress: types.Address{0: 0x84, 19: 2}}
	if c.IsPQRegistration(0) {
		t.Fatal("post-PQ profile produced legacy registrations")
	}
	c.PQ8288.Requests = ""
	if !c.IsPQRegistration(0) {
		t.Fatal("historical registration implementation lost")
	}
	c.PQ8288.Requests = PQRequestsGenesisProfile
	c.PQRegistration.ValidatorAddress = types.PQGenesisXMSSVerifierAddress()
	if c.ValidatePQ8288() == nil {
		t.Fatal("private verifier collision accepted")
	}
}

func TestPrivatePQGenesisRequiresExactEmptyRequestAllocations(t *testing.T) {
	cfg := config8288()
	cfg.PQ8288.Requests = PQRequestsGenesisProfile
	g := &Genesis{Config: cfg, GasLimit: 30000000, Alloc: PQGenesisRequestContractAlloc()}
	if err := ValidateGenesis(g); err != nil {
		t.Fatal(err)
	}
	address := types.PQGenesisRequestAddresses()[0]
	for _, fault := range []string{"missing", "code", "nonce", "storage", "verifier code"} {
		t.Run(fault, func(t *testing.T) {
			g.Alloc = PQGenesisRequestContractAlloc()
			a := g.Alloc[address]
			switch fault {
			case "missing":
				delete(g.Alloc, address)
			case "code":
				a.Code = []byte{0}
				g.Alloc[address] = a
			case "nonce":
				a.Nonce = 0
				g.Alloc[address] = a
			case "storage":
				a.Storage = map[types.Hash]types.Hash{{}: {31: 1}}
				g.Alloc[address] = a
			case "verifier code":
				g.Alloc[types.PQGenesisXMSSVerifierAddress()] = GenesisAccount{Code: []byte{0}}
			}
			before, err := MarshalGenesisAlloc(g.Alloc)
			if err != nil {
				t.Fatal(err)
			}
			if ValidateGenesis(g) == nil || g.Validate() == nil {
				t.Fatal("invalid private genesis allocation accepted")
			}
			after, err := MarshalGenesisAlloc(g.Alloc)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("validation repaired imported allocations")
			}
		})
	}
}
