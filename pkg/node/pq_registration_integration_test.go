package node

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
	gethcommon "github.com/ethereum/go-ethereum/common"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestPQRegistrationRealPoPThroughEngineActivationAndRestart(t *testing.T) {
	for _, profile := range []string{config.PQRegistrationHeze2f, config.PQRegistrationDraftEdba} {
		t.Run(profile, func(t *testing.T) {
			const token = "pq-registration-integration"
			var genesis map[string]any
			if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
				t.Fatal(err)
			}
			validator := types.HexToAddress("0x8483000000000000000000000000000000000001")
			builder := types.HexToAddress("0x8483000000000000000000000000000000000002")
			at := uint64(24)
			registration := &config.PQRegistrationConfig{Profile: profile, Time: &at, ValidatorAddress: validator, BuilderAddress: builder}
			spec := genesis["config"].(map[string]any)
			spec["amsterdamTime"] = 0
			spec["pqRegistration"] = registration
			alloc := genesis["alloc"].(map[string]any)
			excess := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(2))
			for address, code := range map[types.Address][]byte{validator: eips.PQValidatorRegistrationRuntime(), builder: eips.PQBuilderRegistrationRuntime()} {
				alloc[address.Hex()] = map[string]any{"balance": "0", "nonce": "0x1", "code": "0x" + hex.EncodeToString(code), "storage": map[string]string{(types.Hash{}).Hex(): types.BytesToHash(excess.Bytes()).Hex()}}
			}
			key, err := gethcrypto.HexToECDSA(fmt.Sprintf("%064x", 1))
			if err != nil {
				t.Fatal(err)
			}
			sender := gethcrypto.PubkeyToAddress(key.PublicKey)
			alloc[sender.Hex()] = map[string]string{"balance": "1000000000000000000"}
			rawGenesis, err := json.Marshal(genesis)
			if err != nil {
				t.Fatal(err)
			}
			makeCfg := func() *Config {
				cfg := makeTestConfig(t)
				cfg.EngineAuthToken = token
				cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
				if err := os.WriteFile(cfg.GenesisPath, rawGenesis, 0600); err != nil {
					t.Fatal(err)
				}
				return &cfg
			}
			pc, rc := makeCfg(), makeCfg()
			producer, receiver := newTestNode(t, pc), newTestNode(t, rc)
			source, destination := track4NodeRPC(t, producer, token), track4NodeRPC(t, receiver, token)
			var fixture map[string]string
			raw, err := os.ReadFile("../core/execution/testdata/eip8483/real-leanxmss-pop.json")
			if err != nil {
				t.Fatal(err)
			}
			if err = json.Unmarshal(raw, &fixture); err != nil {
				t.Fatal(err)
			}
			decode := func(name string) []byte {
				b, err := hex.DecodeString(fixture[name])
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			expected := make([][]byte, 2)
			for i, address := range []types.Address{validator, builder} {
				pq := decode("xmss_pubkey")
				if i == 0 {
					pq = append(pq, bytes.Repeat([]byte{0x42}, 32)...)
				}
				data := append(append(decode("bls_pubkey"), pq...), decode("signature")...)
				target := gethcommon.Address(address)
				transaction, err := gethtypes.SignTx(gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: big.NewInt(1337), Nonce: uint64(i), Gas: 2_000_000, GasFeeCap: big.NewInt(2000000000), GasTipCap: big.NewInt(1), To: &target, Value: big.NewInt(500000000000000), Data: data}), gethtypes.LatestSignerForChainID(big.NewInt(1337)), key)
				if err != nil {
					t.Fatal(err)
				}
				raw, err := transaction.MarshalBinary()
				if err != nil {
					t.Fatal(err)
				}
				var hash types.Hash
				source.call(t, "eth_sendRawTransaction", &hash, "0x"+hex.EncodeToString(raw))
				expected[i] = append(append(sender.Bytes(), decode("bls_pubkey")...), pq...)
			}
			parent := producer.Blockchain().Genesis().Hash()
			var prefork types.Hash
			beacon := types.Hash{31: 0x84}
			var built struct {
				ExecutionPayload  payload.ExecutionPayloadV5
				ExecutionRequests []string
			}
			for _, timestamp := range []uint64{12, 24} {
				var fc payload.ForkchoiceUpdatedResult
				attrs := map[string]any{"timestamp": fmt.Sprintf("0x%x", timestamp), "slotNumber": fmt.Sprintf("0x%x", timestamp/12), "withdrawals": []any{}, "prevRandao": types.Hash{}, "suggestedFeeRecipient": types.Address{19: 1}, "parentBeaconBlockRoot": beacon, "targetGasLimit": "0x1c9c380"}
				source.call(t, "engine_forkchoiceUpdatedV4", &fc, payload.ForkchoiceStateV1{HeadBlockHash: parent}, attrs)
				if fc.PayloadID == nil {
					t.Fatal("no registration payload")
				}
				source.call(t, "engine_getPayloadV6", &built, fc.PayloadID)
				if timestamp == 12 {
					prefork = built.ExecutionPayload.BlockHash
					if len(built.ExecutionRequests) != 0 || len(built.ExecutionPayload.Transactions) != 2 {
						t.Fatal("prefork PoP transactions missing or drained early")
					}
				} else {
					v, b, _ := registration.RequestTypes()
					if len(built.ExecutionRequests) != 2 {
						t.Fatalf("registration output count %d", len(built.ExecutionRequests))
					}
					for i, kind := range []byte{v, b} {
						want := "0x" + hex.EncodeToString(append([]byte{kind}, expected[i]...))
						if built.ExecutionRequests[i] != want {
							t.Fatalf("Engine lost registration type %d", kind)
						}
					}
					corrupted := append([]string(nil), built.ExecutionRequests...)
					corrupted[0] += "00"
					var invalid payload.PayloadStatusV1
					destination.call(t, "engine_newPayloadV5", &invalid, built.ExecutionPayload, []types.Hash{}, beacon, corrupted)
					if invalid.Status != "INVALID" {
						t.Fatalf("changed requests commitment accepted: %+v", invalid)
					}
					if built.ExecutionPayload.GasUsed != 0 {
						t.Fatal("system drains charged block gas")
					}
				}
				for _, rpc := range []track4RPC{source, destination} {
					var status payload.PayloadStatusV1
					rpc.call(t, "engine_newPayloadV5", &status, built.ExecutionPayload, []types.Hash{}, beacon, built.ExecutionRequests)
					if status.Status != "VALID" {
						t.Fatalf("registration payload rejected: %+v", status)
					}
					rpc.call(t, "engine_forkchoiceUpdatedV4", &fc, payload.ForkchoiceStateV1{HeadBlockHash: built.ExecutionPayload.BlockHash}, nil)
					if fc.PayloadStatus.Status != "VALID" {
						t.Fatal("registration head selection failed")
					}
				}
				parent = built.ExecutionPayload.BlockHash
			}
			// Replay an alternative activation from the pre-fork parent. Draining
			// one branch must not consume another branch's pending registrations.
			var alternate struct {
				ExecutionPayload  payload.ExecutionPayloadV5
				ExecutionRequests []string
			}
			var altFC payload.ForkchoiceUpdatedResult
			source.call(t, "engine_forkchoiceUpdatedV4", &altFC, payload.ForkchoiceStateV1{HeadBlockHash: prefork}, map[string]any{
				"timestamp": "0x24", "slotNumber": "0x3", "withdrawals": []any{}, "prevRandao": types.Hash{}, "suggestedFeeRecipient": types.Address{19: 1}, "parentBeaconBlockRoot": beacon, "targetGasLimit": "0x1c9c380"})
			if altFC.PayloadID == nil {
				t.Fatal("alternative activation build failed")
			}
			source.call(t, "engine_getPayloadV6", &alternate, altFC.PayloadID)
			if len(alternate.ExecutionRequests) != 2 || alternate.ExecutionRequests[0] != built.ExecutionRequests[0] || alternate.ExecutionRequests[1] != built.ExecutionRequests[1] {
				t.Fatal("alternative branch lost pending registrations")
			}
			var altStatus payload.PayloadStatusV1
			destination.call(t, "engine_newPayloadV5", &altStatus, alternate.ExecutionPayload, []types.Hash{}, beacon, alternate.ExecutionRequests)
			if altStatus.Status != "VALID" {
				t.Fatalf("alternative activation rejected: %+v", altStatus)
			}
			for _, head := range []types.Hash{alternate.ExecutionPayload.BlockHash, parent} {
				destination.call(t, "engine_forkchoiceUpdatedV4", &altFC, payload.ForkchoiceStateV1{HeadBlockHash: head}, nil)
				if altFC.PayloadStatus.Status != "VALID" {
					t.Fatal("activation reorg failed")
				}
			}
			wantRoot := receiver.Blockchain().State().GetRoot()
			if err := receiver.Stop(); err != nil {
				t.Fatal(err)
			}
			receiver = newTestNode(t, rc)
			if receiver.Blockchain().CurrentBlock().Hash() != parent || receiver.Blockchain().State().GetRoot() != wantRoot {
				t.Fatal("persisted registration state/head lost")
			}
			if err := receiver.Stop(); err != nil {
				t.Fatal(err)
			}
			// Genesis allocations stay identical, but an active wire registry
			// cannot be replaced on restart under the same genesis hash.
			if profile == config.PQRegistrationHeze2f {
				registration.Profile = config.PQRegistrationDraftEdba
			} else {
				registration.Profile = config.PQRegistrationHeze2f
			}
			changed, err := json.Marshal(genesis)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(rc.GenesisPath, changed, 0600); err != nil {
				t.Fatal(err)
			}
			if changedNode, err := New(rc); err == nil {
				_ = changedNode.Stop()
				t.Fatal("active registration registry changed on restart")
			}

		})
	}
}
