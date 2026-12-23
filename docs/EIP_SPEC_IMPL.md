# EIP Specification & Implementation Traceability

> Current development accounting: November24,2026 at merged master cfd39f3f. Adopted frozen Glamsterdam33-task delivery and5 confirmed follow-ups are complete.48h/larger-scale acceptance and upstream Lodestar approval are deferred outside this progress. Public activation is a separate rollout decision. [Current plan](plans/glamsterdam/NEXT_STEPS_20261124.md). Historical mapped labels below retain their own scope; no whole-public-fork score is promoted.

This index retains the February 22, 2026 inventory outside the explicitly
refreshed scopes. The November 22 update links frozen Glamsterdam acceptance,
refreshes eth/70 and eth/71, and adds the missing CL/supporting obligations.
Frame/FOCIL retain their November 18 paired evidence. Other rows have not
received a new conformance audit. `Complete` is an implementation label within
its recorded scope; it does not establish current-draft or cross-client acceptance.
For current fork placement use the [site tracker](EIP_TRACKER.md); for qualified
results and remaining work use [development progress](PROGRESS.md) and the
[active roadmap](ROADMAP.md). Historical aggregate percentages and EF totals are
not current acceptance scores.

Frame execution is qualified against the pinned seven-field, scalar-nonce draft
and local paymaster candidate. Signed FOCIL, blob history and receiver restart
passed on the paired ETH2030/Lighthouse profile. The fresh CL used a synchronized
EL. Independent EL agreement and the Dora consumer migration remain open; see the
[retained run](verification/frame-8141-20261118-paymaster-history-final.json).

## Glamsterdam (historical inventory)

### Core EIPs

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 7928 | Block Access Lists (BALs) | Complete | [EIP-7928](https://eips.ethereum.org/EIPS/eip-7928) | `bal/types.go`, `core/chain/block_access_list.go`, `engine/payload_bodies.go` | `core/chain/block_access_list_test.go`, `engine/payload/bodies_json_test.go`, `node/frame_8141_integration_test.go` |
| 7702 | Set Code Authorization | Complete | [EIP-7702](https://eips.ethereum.org/EIPS/eip-7702) | `core/eip7702.go`, `core/types/tx_setcode.go`, `core/vm/precompile_7702.go`, `p2p/setcode_broadcast.go` | `core/eip7702_test.go`, `core/vm/precompile_7702_test.go` |
| 7701 | Native Account Abstraction | Complete | [EIP-7701](https://eips.ethereum.org/EIPS/eip-7701) | `core/types/tx_aa.go`, `core/vm/eip7701_opcodes.go`, `core/vm/aa_executor.go`, `core/aa_entrypoint.go` | `core/vm/eip7701_opcodes_test.go` |
| 8070 | Sparse Blob Pool | Complete | [EIP-8070](https://eips.ethereum.org/EIPS/eip-8070) | `txpool/blobpool.go`, `txpool/sparse_blobpool.go`, `das/sparse_blobpool.go` | `txpool/blobpool_test.go`, `txpool/sparse_blobpool_test.go` |
| 7685 | Execution Layer Requests | Complete | [EIP-7685](https://eips.ethereum.org/EIPS/eip-7685) | `core/types/request.go` | `core/withdrawal_test.go` |
| 7708 | ETH Transfers Emit Log | Complete | [EIP-7708](https://eips.ethereum.org/EIPS/eip-7708) | `core/vm/eip7708.go`, `core/vm/eip7708_deep.go` | `core/vm/eip7708_test.go` |
| 7918 | Blob Base Fee Floor | Complete | [EIP-7918](https://eips.ethereum.org/EIPS/eip-7918) | `core/blob_gas.go` | `core/blob_gas_test.go` |

### Additional frozen Glamsterdam obligations (2026-11-22)

These were already included in the accepted 33-task program but absent from the
older site/index. Empty local implementation cells identify companion-CL rules,
not missing EL features; their actual source and process consumers are in the
[frozen reconciliation](reviews/glamsterdam-final-campaign/TASK_RECONCILIATION.json).
They do not invent new positions in the November 2 Strawmap drawing.

| EIP | Title | Status | Spec | Implementation | Tests |
| --- | --- | --- | --- | --- | --- |
| 7688 | Progressive SSZ proofs | Complete | [EIP-7688](https://eips.ethereum.org/EIPS/eip-7688) | | `devnet/kurtosis/qualification/reference/reference-progressive-state-proofs.py` |
| 8045 | Exclude slashed proposers | Complete | [EIP-8045](https://eips.ethereum.org/EIPS/eip-8045) | | Companion CL frozen transition suite |
| 8061 | Validator churn | Complete | [EIP-8061](https://eips.ethereum.org/EIPS/eip-8061) | | Companion CL frozen transition suite |
| 8246 | Balance-preserving SELFDESTRUCT | Complete | [EIP-8246](https://eips.ethereum.org/EIPS/eip-8246) | `core/vm/selfdestruct_8246.go` | `core/vm/selfdestruct_8246_test.go`, `core/execution/selfdestruct_8246_test.go` |
| 8282 | Builder deposits/exits | Complete | [EIP-8282](https://eips.ethereum.org/EIPS/eip-8282) | `core/eips/eip8282.go` | `core/eips/eip8282_test.go`, `core/execution/builder_requests_8282_test.go` |
| 8189 | snap/2 | Complete | [EIP-8189](https://eips.ethereum.org/EIPS/eip-8189) | `node/snap2_runtime.go`, `core/chain/snap_pivot.go` | `node/snap2_runtime_test.go`, `core/chain/snap_indexed_restart_test.go` |
| 8136 | Partial data columns | Complete | [EIP-8136](https://eips.ethereum.org/EIPS/eip-8136) | | `devnet/kurtosis/scripts/reference_partial_columns.py` |

### Glamsterdam gas implementation

Current scheduled gas EIPs use the canonical Amsterdam admission, opcode and settlement paths below. The 4500-base exploratory helpers are deprecated compatibility APIs. EIP-7904 is informational; its earlier draft code is not a current gas-schedule requirement.

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 7904 | Compute Gas Cost Analysis (informational; earlier draft code retained) | Complete | [EIP-7904](https://eips.ethereum.org/EIPS/eip-7904) | `core/vm/precompiles.go` (lines 582-641), `core/vm/gas.go` (lines 72-79) | `core/vm/glamsterdan_gas_test.go` |
| 7778 | Block Gas Accounting without Refunds | Complete | [EIP-7778](https://eips.ethereum.org/EIPS/eip-7778) | `core/execution/amsterdam_message.go`, `core/block/builder.go`, `core/chain/blockchain.go` | `core/eip7778_test.go`, `core/execution/amsterdam_fees_test.go`, `core/block/builder_integration_test.go` |
| 2780 | Resource-Based Intrinsic Transaction Gas | Complete | [EIP-2780](https://eips.ethereum.org/EIPS/eip-2780) | `core/gas/amsterdam_intrinsic.go`, `core/execution/amsterdam_message.go` | `core/gas/amsterdam_intrinsic_test.go`, `core/eftest/signed_native_test.go` |
| 8037 | State Creation Gas Cost Increase | Complete | [EIP-8037](https://eips.ethereum.org/EIPS/eip-8037) | `core/vm/amsterdam_state_gas.go`, `core/vm/amsterdam_create.go`, `core/execution/amsterdam_message.go`, `core/execution/system_calls.go` | `core/vm/amsterdam_state_gas_test.go`, `core/execution/amsterdam_system_gas_test.go`, `core/eftest/signed_native_test.go` |
| 8038 | State-Access Gas Cost Update | Complete | [EIP-8038](https://eips.ethereum.org/EIPS/eip-8038) | `core/vm/amsterdam_gas_table.go`, `core/gas/amsterdam_intrinsic.go` | `core/vm/amsterdam_bal_gas_test.go`, `core/gas/amsterdam_intrinsic_test.go`, `core/eftest/signed_native_test.go` |
| 7623 | Calldata Floor Pricing | Complete | [EIP-7623](https://eips.ethereum.org/EIPS/eip-7623) | `core/eip7623_floor.go` | `core/eip7623_test.go` |
| 7976 | Increase Calldata Floor Cost | Complete | [EIP-7976](https://eips.ethereum.org/EIPS/eip-7976) | `core/gas/amsterdam_intrinsic.go`, `core/execution/amsterdam_message.go` | `core/gas/amsterdam_intrinsic_test.go`, `core/execution/amsterdam_fees_test.go`, `core/eftest/signed_native_test.go` |
| 7981 | Increase Access List Cost | Complete | [EIP-7981](https://eips.ethereum.org/EIPS/eip-7981) | `core/gas/amsterdam_intrinsic.go`, `core/execution/amsterdam_message.go`, `txpool/txpool.go` | `core/gas/amsterdam_intrinsic_test.go`, `core/eftest/signed_native_test.go` |
| 7997 | Deterministic CREATE2 Factory | Complete | [EIP-7997](https://eips.ethereum.org/EIPS/eip-7997) | `core/eip7997.go` | `core/eip7997_test.go` |
| 7610 | Revert Creation Non-Empty Storage | Complete | [EIP-7610](https://eips.ethereum.org/EIPS/eip-7610) | `core/vm/eip7610.go` | `core/vm/eip7610_test.go` |
| 7954 | Increased Max Code Size | Complete | [EIP-7954](https://eips.ethereum.org/EIPS/eip-7954) | `core/vm/eip7954.go`, `core/vm/eip7954_deep.go` | `core/vm/eip7954_test.go`, `core/vm/eip7954_deep_test.go` |

### Glamsterdam Opcodes

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 7939 | CLZ Opcode | Complete | [EIP-7939](https://eips.ethereum.org/EIPS/eip-7939) | `core/vm/opcodes.go` (CLZ=0x1e), `core/vm/instructions.go` (opCLZ) | `core/vm/new_opcodes_test.go` |
| 8024 | DUPN/SWAPN/EXCHANGE | Complete | [EIP-8024](https://eips.ethereum.org/EIPS/eip-8024) | `core/vm/opcodes.go`, `core/vm/instructions.go` | `core/vm/new_opcodes_test.go` |
| 7843 | SLOTNUM Opcode | Complete | Draft | `core/vm/opcodes.go` (SLOTNUM=0x4b) | `core/vm/new_opcodes_test.go` |

### Glamsterdam P2P

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 7975 | Partial Block Receipt Lists (ETH/70) | Complete | Draft | `eth/protocol.go`, `eth/handler.go`, `p2p/ethproto/protocol.go` | `eiptest/eip7975_test.go`, `eth/handler_test.go` |
| 8159 | Block Access List Exchange (ETH/71) | Complete | Draft | `eth/protocol_extended.go`, `p2p/ethproto/protocol.go` | `eiptest/eip8159_test.go` |

---

## Hegotá scope on 17 December 2026

The [fork decisions](EIP_TRACKER.md#fork-placement-baseline) determine scheduling.
Status describes ETH2030 implementation. PRs #61 and #173 covered earlier Frame
profiles. The [21 December draft](https://github.com/ethereum/EIPs/blob/19ca3abf6cd6c1ded15cc53ac2dfc9f414987ab0/EIPS/eip-8141.md)
requires SHAKE256, while the P0 profile at cd45a7ff uses legacy Keccak.
PR #186 tested EIP-8483 contracts at edba685d7f. EIP-8163 is informational.

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 8141 | Frame transactions | Partial | [EIP-8141](https://eips.ethereum.org/EIPS/eip-8141) | `core/types/frame_8141.go`, `core/types/public8288.go`, `core/execution/frame_8141.go`, `core/vm/frame_8141.go`, `core/framepay/`, `txpool/frame_8141.go`, `engine/bogota.go`, `cmd/send-frame/main.go` | `core/types/frame_reserved8141_test.go`, `core/execution/frame_8141_test.go`, `core/execution/frame_paymaster_test.go`, `txpool/frame_paymaster_test.go`, `node/frame_8141_integration_test.go`, `node/frame_blob_rpc_test.go` |
| 7851 | SETSELFDELEGATE | Planned | [EIP-7851](https://eips.ethereum.org/EIPS/eip-7851) |  |  |
| 8151 | Account-code-restricted ecRecover | Partial | [EIP-8151](https://eips.ethereum.org/EIPS/eip-8151) | `core/vm/ecrecover_8151.go` | `core/vm/ecrecover_8151_test.go`, `txpool/frame_signers_8151_test.go` |
| 8163 | EXTENSION opcode reservation | Referenced | [EIP-8163](https://eips.ethereum.org/EIPS/eip-8163) |  |  |
| 8015 | Remove legacy beacon deposit fields | Planned | [EIP-8015](https://eips.ethereum.org/EIPS/eip-8015) |  |  |
| 8365 | Disallow new 0x00 validators | Planned | [EIP-8365](https://eips.ethereum.org/EIPS/eip-8365) |  |  |
| 8483 | Post-quantum key registration | Partial | [EIP-8483](https://eips.ethereum.org/EIPS/eip-8483) | `core/eips/eip8483.go`, `core/config/pq_registration.go` | `core/eips/eip8483_test.go`, `core/execution/pq_registration_pop_test.go`, `node/pq_registration_integration_test.go` |

## Izar and subsequent research

[ACDC #194](https://github.com/ethereum/pm/blob/master/.github/ACDbot/artifacts/acdc/2026-12-22_194/tldr.json)
scheduled PQ Orbit for Izar. The [transition plan](https://pq.ethereum.org/plan/)
places transaction aggregation after Izar on the Orbit path, pending leanVM.
The statuses below describe local evidence as of 23 December 2026.

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 8558 | Post-Quantum Orbit Consensus | Planned | [EIP-8558](https://eips.ethereum.org/EIPS/eip-8558) |  |  |
| 8288 | In-mempool signature and proof aggregation | Partial | [EIP-8288](https://eips.ethereum.org/EIPS/eip-8288) | `core/types/public8288.go` | `core/vm/public8288_test.go` |

## Historical proposals and other tracker entries

FOCIL remains long-term research. Its [Heze prototype results](reviews/pr-173/SECOND_DEVNET_AUDIT.md)
cover EIP-7805. The EIP-7547 evidence below covers list validation and block
satisfaction. EIP-7742, EIP-7898 and EIP-8077 have scoped local tests at cd45a7ff.

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 7805 | FOCIL (Fork-Choice Enforced Inclusion Lists) | Substantial | [EIP-7805](https://eips.ethereum.org/EIPS/eip-7805) | `focil/heze/types.go`, `focil/heze/store.go`, `focil/heze/validation.go`, `focil/heze/forkchoice.go`, `focil/profile1.go`, `focil/vops_reference.go`, `engine/bogota.go`, `node/heze_inclusion.go`, `node/backend/engine_bogota.go`, `core/block/inclusion_queue.go` | `focil/heze/heze_test.go`, `focil/profile1_test.go`, `focil/vops_reference_test.go`, `node/heze_integration_test.go`, `node/frame_8141_integration_test.go`, `node/bogota_deferred_integration_test.go` |
| 7742 | Uncoupled Blob Count | Partial | [EIP-7742](https://eips.ethereum.org/EIPS/eip-7742) | `core/types/header.go`, `core/gas/blob_gas.go`, `core/gas/blob_schedule.go` | `core/gas/blob_schedule_test.go` |
| 7898 | Uncouple execution payload from beacon block | Partial | [EIP-7898](https://eips.ethereum.org/EIPS/eip-7898) | `engine/api/uncoupled.go` | `engine/api/uncoupled_test.go` |
| 7706 | Separate fee market for calldata | Complete | [EIP-7706](https://eips.ethereum.org/EIPS/eip-7706) | `core/gas/calldata_gas.go`, `core/gas/multidim.go`, `core/gas/multidim_gas.go` | `core/gas/multidim_test.go`, `core/gas/calldata_gas_test.go` |
| 7999 | Multidimensional Gas Extension | Complete | Draft | `core/multidim.go` | `core/multidim_test.go` |
| 6404 | SSZ Transactions | Substantial | [EIP-6404](https://eips.ethereum.org/EIPS/eip-6404) | `core/types/tx_ssz.go`, `core/types/block_ssz.go` | `core/types/tx_ssz_test.go`, `core/types/block_ssz_test.go` |
| 7807 | SSZ execution blocks | Substantial | [EIP-7807](https://eips.ethereum.org/EIPS/eip-7807) | `core/types/block_ssz.go` | `core/types/block_ssz_test.go` |
| 7745 | Trustless log and transaction index | Complete | [EIP-7745](https://eips.ethereum.org/EIPS/eip-7745) | `core/types/log_index.go` | `core/types/log_index_test.go` |
| 7916 | SSZ ProgressiveList | Complete | [EIP-7916](https://eips.ethereum.org/EIPS/eip-7916) | `ssz/progressive_list.go`, `ssz/progressive_encoder.go` | `ssz/progressive_list_test.go`, `ssz/progressive_encoder_test.go` |
| 8077 | Transaction announcements with source and nonce (eth/XX) | Partial | [EIP-8077](https://eips.ethereum.org/EIPS/eip-8077) | `eth/announce_nonce.go` | `eth/announce_nonce_test.go` |
| 7691 | Blob Throughput Increase | Complete | [EIP-7691](https://eips.ethereum.org/EIPS/eip-7691) | `core/gas/blob_schedule.go`, `core/gas/blob_gas.go` | `core/eip7691_test.go`, `core/gas/blob_schedule_test.go` |
| 7495 | SSZ ProgressiveContainer | Complete | [EIP-7495](https://eips.ethereum.org/EIPS/eip-7495) | `ssz/progressive_container.go`, `ssz/progressive_list.go`, `core/types/execution_ssz_fields.go` | `ssz/progressive_reference_test.go`, `ssz/progressive_captured_test.go` |

---

## I+ (historical inventory)

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 8079 | Native Rollups | Substantial | [EIP-8079](https://eips.ethereum.org/EIPS/eip-8079) | `rollup/execute.go`, `rollup/anchor.go`, `rollup/native_rollup.go`, `rollup/bridge.go` | `rollup/native_rollup_test.go`, `rollup/execute_test.go` |
| 7251 | Max Effective Balance (2048 ETH) | Complete | [EIP-7251](https://eips.ethereum.org/EIPS/eip-7251) | `consensus/validator.go`, `consensus/consolidation.go`, `consensus/consolidation_manager.go` | `consensus/consolidation_test.go`, `consensus/validator_test.go` |
| 7549 | Attestation Committee Index | Complete | [EIP-7549](https://eips.ethereum.org/EIPS/eip-7549) | `consensus/eip7549.go`, `consensus/attestation.go`, `consensus/attestation_aggregator.go` | via consensus tests |
| 4762 | Verkle Gas Cost Changes | Complete | [EIP-4762](https://eips.ethereum.org/EIPS/eip-4762) | `core/vm/eip4762_gas.go`, `core/state/access_events.go` | `core/vm/eip4762_gas_test.go` |
| 8025 | Execution Proofs | Substantial | [EIP-8025](https://eips.ethereum.org/EIPS/eip-8025) | `witness/block_witness.go`, `witness/producer.go`, `witness/verifier.go` | `witness/verifier_test.go` |
| 7864 | Binary Merkle Trie | Substantial | [EIP-7864](https://eips.ethereum.org/EIPS/eip-7864) | `trie/bintrie/bintrie.go` | `trie/bintrie/*_test.go` |
| 7594 | PeerDAS | Complete | [EIP-7594](https://eips.ethereum.org/EIPS/eip-7594) | `das/types.go`, `das/custody_manager.go`, `das/column_builder.go`, `das/column_sampling.go` | `das/*_test.go` |

---

## J+ (historical inventory)

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 7732 | Enshrined PBS (ePBS) | Complete | [EIP-7732](https://eips.ethereum.org/EIPS/eip-7732) | `epbs/types.go`, `epbs/bid_escrow.go`, `epbs/commitment_reveal.go`, `engine/server.go`, `engine/legacy_builder_retired_test.go` | `epbs/*_test.go` |
| 7547 | Inclusion Lists | Partial | [EIP-7547](https://eips.ethereum.org/EIPS/eip-7547) | `core/types/inclusion_list.go`, `core/eips/inclusion_list.go`, `engine/inclusion_list.go` | `core/eips/inclusion_list_test.go` |

---

## K+ (historical inventory)

| Feature | Related EIPs | Status | Implementation | Tests |
|---------|-------------|--------|----------------|-------|
| Quick Slots (6-sec) | Framework-level | Functional | `consensus/quick_slots.go` | `consensus/quick_slots_test.go` |
| SSF (Single-Slot Finality) | Framework-level | Functional | `consensus/finality.go` | `consensus/finality_test.go` |
| 4-Slot Epochs | Framework-level | Functional | `consensus/quick_slots.go` (SlotsPerEpoch=4) | `consensus/quick_slots_test.go` |
| 1-Epoch Finality | Framework-level | Functional | `consensus/finality.go` (singleEpochMode) | `consensus/finality_test.go` |
| 1M Attestations/Slot | Framework-level | Functional | `consensus/attestation_scaler.go`, `consensus/parallel_bls.go`, `consensus/committee_subnet.go`, `consensus/batch_verifier.go` | `consensus/attestation_scaler_test.go`, `consensus/batch_verifier_test.go` |
| Mandatory 3-of-5 Proofs | Framework-level | Functional | `proofs/mandatory_proofs.go`, `proofs/mandatory.go` | `proofs/mandatory_test.go` |
| Canonical Guest | Framework-level | Substantial | `zkvm/canonical.go`, `zkvm/canonical_executor.go` | `zkvm/canonical_test.go` |
| CL Proof Circuits | Framework-level | Functional | `consensus/cl_proof_circuits.go`, `light/cl_proofs.go` | `consensus/cl_proof_circuits_test.go` |

---

## L+ (2029, ~80% complete)

| Feature | Related EIPs | Status | Implementation | Tests |
|---------|-------------|--------|----------------|-------|
| Endgame Finality | Framework-level | Functional | `consensus/endgame_finality.go`, `consensus/finality_bls_adapter.go` | `consensus/endgame_finality_test.go` |
| PQ Attestations | PQC suite | Functional | `consensus/pq_attestation.go`, `consensus/pq_chain_security.go` | `consensus/pq_attestation_test.go` |
| Attester Stake Cap | Framework-level | Functional | `consensus/attester_cap.go`, `consensus/attester_cap_extended.go` | `consensus/attester_cap_test.go` |
| APS Committee Selection | Framework-level | Functional | `consensus/aps.go` | `consensus/aps_test.go` |
| Blob Streaming | Framework-level | Functional | `das/streaming.go`, `das/streaming_proto.go` | `das/streaming_test.go` |
| Custody Proofs | Framework-level | Functional | `das/custody_proof.go`, `das/custody_verify.go` | `das/custody_proof_test.go` |
| 1 ETH Includers | Framework-level | Functional | `consensus/one_eth_includers.go` | `consensus/one_eth_includers_test.go` |
| jeanVM Aggregation | Framework-level | Functional | `consensus/jeanvm_aggregation.go` | `consensus/jeanvm_aggregation_test.go` |
| Secret Proposers | Framework-level | Functional | `consensus/secret_proposer.go`, `consensus/vrf_election.go` | `consensus/secret_proposer_test.go` |
| Distributed Block Building | Framework-level | Functional | `consensus/dist_builder.go`, `engine/distributed_builder.go` | `engine/distributed_builder_test.go` |

---

## M+ (2029+, ~75% complete)

| Feature | Related EIPs | Status | Implementation | Tests |
|---------|-------------|--------|----------------|-------|
| Gigagas L1 (1 Ggas/sec) | Framework-level | Functional | `core/gigagas.go`, `core/gigagas_integration.go` | `core/gigagas_test.go` |
| Canonical zkVM | Framework-level | Substantial | `zkvm/riscv_cpu.go`, `zkvm/canonical_executor.go`, `zkvm/proof_backend.go` | `zkvm/riscv_cpu_test.go` |
| Gas Futures Market | Framework-level | Functional | `core/vm/gas_futures_long.go`, `core/gas_market.go` | `core/gas_market_test.go` |
| PQ Transactions | 7932, 8051 | Partial | `core/types/pq_transaction.go`, `crypto/pqc/pq_tx_signer.go` | `core/types/pq_transaction_test.go` |
| Sharded Mempool | Framework-level | Functional | `txpool/sharding.go`, `txpool/shared/` | `txpool/sharding_test.go` |
| VDF Randomness | Framework-level | Functional | `crypto/vdf.go`, `consensus/vdf_consensus.go` | `crypto/vdf_test.go` |
| Private L1 Shielded | Framework-level | Functional | `crypto/shielded_circuit.go`, `crypto/nullifier_set.go` | `crypto/shielded_circuit_test.go` |

---

## Pre-Glamsterdam Foundational EIPs (All Complete)

### Frontier-Constantinople

| EIP | Title | Spec | Implementation | Tests |
|-----|-------|------|----------------|-------|
| 150 | Gas Cost Changes | [EIP-150](https://eips.ethereum.org/EIPS/eip-150) | `core/vm/gas_table.go` | `core/vm/gas_table_test.go` |
| 152 | BLAKE2b Precompile | [EIP-152](https://eips.ethereum.org/EIPS/eip-152) | `core/vm/precompiles.go` (blake2F) | `core/vm/precompiles_test.go` |
| 170 | Contract Size Limit | [EIP-170](https://eips.ethereum.org/EIPS/eip-170) | `core/vm/gas_table.go` (MaxCodeSize) | via vm tests |
| 196 | BN256 Point Addition | [EIP-196](https://eips.ethereum.org/EIPS/eip-196) | `core/vm/precompiles.go` (bn256Add) | `core/vm/precompiles_test.go` |
| 197 | BN256 Pairing Check | [EIP-197](https://eips.ethereum.org/EIPS/eip-197) | `core/vm/precompiles.go` (bn256Pairing) | `core/vm/precompiles_test.go` |
| 1108 | Istanbul BN256 Repricing | [EIP-1108](https://eips.ethereum.org/EIPS/eip-1108) | `core/vm/precompiles.go` | via vm tests |

### Istanbul-London

| EIP | Title | Spec | Implementation | Tests |
|-----|-------|------|----------------|-------|
| 1153 | Transient Storage | [EIP-1153](https://eips.ethereum.org/EIPS/eip-1153) | `core/vm/instructions.go` (opTload, opTstore) | `core/vm/instructions_test.go` |
| 1559 | EIP-1559 Fee Market | [EIP-1559](https://eips.ethereum.org/EIPS/eip-1559) | `core/types/transaction.go` (DynamicFeeTx), `core/fee.go` | `core/vm/gas_accounting_test.go` |
| 2200 | SSTORE Gas Metering | [EIP-2200](https://eips.ethereum.org/EIPS/eip-2200) | `core/vm/evm_storage_ops.go`, `core/vm/gas_table_ext.go` | `core/vm/gas_table_test.go` |
| 2537 | BLS12-381 Precompiles (9x) | [EIP-2537](https://eips.ethereum.org/EIPS/eip-2537) | `core/vm/precompiles_bls.go`, `crypto/bls12381.go` | `core/vm/precompiles_bls_test.go` |
| 2718 | Typed Transaction Envelope | [EIP-2718](https://eips.ethereum.org/EIPS/eip-2718) | `core/types/transaction.go`, `core/types/transaction_rlp.go` | `core/types/fuzz_test.go` |
| 2929 | Cold/Warm Storage Gas | [EIP-2929](https://eips.ethereum.org/EIPS/eip-2929) | `core/vm/gas_eip2929.go`, `core/state/access_list.go` | `core/vm/gas_table_test.go` |
| 2930 | Access List Transactions | [EIP-2930](https://eips.ethereum.org/EIPS/eip-2930) | `core/types/transaction.go` (AccessListTx) | via types tests |
| 2935 | Historical Block Hashes | [EIP-2935](https://eips.ethereum.org/EIPS/eip-2935) | `core/eip2935.go` | `core/eip2935_test.go` |
| 3529 | Reduced Gas Refunds | [EIP-3529](https://eips.ethereum.org/EIPS/eip-3529) | `core/vm/gas_table.go`, `core/vm/evm_storage_ops.go` | `core/vm/gas_table_test.go` |
| 3540 | EOF Container Format | [EIP-3540](https://eips.ethereum.org/EIPS/eip-3540) | `core/vm/eof.go` | `core/vm/eof_opcodes_test.go` |

### Shanghai-Cancun

| EIP | Title | Spec | Implementation | Tests |
|-----|-------|------|----------------|-------|
| 3855 | PUSH0 Opcode | [EIP-3855](https://eips.ethereum.org/EIPS/eip-3855) | `core/vm/evm_stack_ops.go` | via vm tests |
| 3860 | Limit/Meter Init Code | [EIP-3860](https://eips.ethereum.org/EIPS/eip-3860) | `core/vm/gas_table.go`, `core/vm/evm_create.go` | via vm tests |
| 4444 | History Pruning | [EIP-4444](https://eips.ethereum.org/EIPS/eip-4444) | `core/rawdb/history.go`, `p2p/portal/history.go` | `p2p/portal/history_test.go` |
| 4788 | Beacon Root in EVM | [EIP-4788](https://eips.ethereum.org/EIPS/eip-4788) | `core/beacon_root.go` | `core/beacon_root_test.go` |
| 4844 | Blob Transactions + KZG | [EIP-4844](https://eips.ethereum.org/EIPS/eip-4844) | `core/types/blob_tx.go`, `core/vm/precompiles.go` (kzgPointEval), `crypto/kzg.go` | `core/types/blob_tx_test.go`, `crypto/kzg_integration_test.go` |
| 4895 | Beacon Chain Withdrawals | [EIP-4895](https://eips.ethereum.org/EIPS/eip-4895) | `core/types/withdrawal.go`, `engine/withdrawal_processor.go` | `core/withdrawal_test.go` |
| 5656 | MCOPY Opcode | [EIP-5656](https://eips.ethereum.org/EIPS/eip-5656) | `core/vm/instructions.go` (opMcopy) | `core/vm/instructions_test.go` |
| 6110 | On-Chain Deposits | [EIP-6110](https://eips.ethereum.org/EIPS/eip-6110) | `core/eip6110.go`, `core/types/deposit.go` | `core/eip6110_test.go` |
| 6780 | SELFDESTRUCT Restriction | [EIP-6780](https://eips.ethereum.org/EIPS/eip-6780) | `core/vm/purges.go`, `core/vm/instructions.go` | `core/vm/purges_test.go` |

### Prague

| EIP | Title | Spec | Implementation | Tests |
|-----|-------|------|----------------|-------|
| 7002 | Withdrawal Requests via EL | [EIP-7002](https://eips.ethereum.org/EIPS/eip-7002) | `core/eip7002.go` | `core/eip7002_test.go` |
| 7069 | Revamped CALL (EXTCALL etc.) | [EIP-7069](https://eips.ethereum.org/EIPS/eip-7069) | `core/vm/eof_opcodes.go`, `core/vm/evm_call_handlers.go` | `core/vm/eof_opcodes_test.go` |
| 7212 | P256VERIFY Precompile | [EIP-7212](https://eips.ethereum.org/EIPS/eip-7212) | `core/vm/precompiles.go` (p256Verify), `crypto/p256.go` | `core/vm/precompiles_test.go` |
| 7480 | EOF Data Section Access | [EIP-7480](https://eips.ethereum.org/EIPS/eip-7480) | `core/vm/eof_opcodes.go` | `core/vm/eof_opcodes_test.go` |
| 7516 | BLOBBASEFEE Opcode | [EIP-7516](https://eips.ethereum.org/EIPS/eip-7516) | `core/vm/instructions.go` (opBlobBaseFee) | `core/vm/instructions_test.go` |
| 7620 | EOF EOFCREATE/RETURNCONTRACT | [EIP-7620](https://eips.ethereum.org/EIPS/eip-7620) | `core/vm/eof_opcodes.go` | `core/vm/eof_opcodes_test.go` |
| 7698 | EOF Creation Transaction | [EIP-7698](https://eips.ethereum.org/EIPS/eip-7698) | `core/types/tx_eof.go` | via types tests |
| 7825 | Transaction Gas Limit Cap | [EIP-7825](https://eips.ethereum.org/EIPS/eip-7825) | `core/gas_cap.go` | `core/gas_cap_extended_test.go` |

---

## Post-Quantum Cryptography (PQC Suite)

| EIP | Title | Status | Spec | Implementation | Tests |
|-----|-------|--------|------|----------------|-------|
| 7932 | PQ Algorithm Registry | Referenced | [EIP-7932](https://eips.ethereum.org/EIPS/eip-7932) | `crypto/pqc/pq_algorithm_registry.go` | `crypto/pqc/pq_algorithm_registry_test.go` |
| 8051 | PQ Signature Gas Costs | Referenced | [EIP-8051](https://eips.ethereum.org/EIPS/eip-8051) | `core/types/pq_tx_validation.go` | via pqc tests |
| - | ML-DSA-65 (FIPS 204) | Real impl | FIPS 204 | `crypto/pqc/mldsa_signer.go` | `crypto/pqc/mldsa_signer_test.go` |
| - | Dilithium3 | Stub | CRYSTALS-Dilithium | `crypto/pqc/dilithium.go` | `crypto/pqc/dilithium_test.go` |
| - | Falcon-512 | Stub (Sign) | FALCON | `crypto/pqc/falcon.go` | `crypto/pqc/falcon_test.go` |
| - | SPHINCS+-SHA256 | Stub (Sign) | SPHINCS+ | `crypto/pqc/sphincs.go` | `crypto/pqc/sphincs_test.go` |

---

## Infrastructure EIPs

| EIP | Title | Status | Implementation | Tests |
|-----|-------|--------|----------------|-------|
| 778 | Ethereum Node Records | Complete | `p2p/enr/enr.go` | `p2p/enr/enr_test.go` |
| 1186 | eth_getProof | Complete | `rpc/api_proof.go`, `rpc/eth_api_state.go` | via rpc tests |
| 1459 | DNS-Based Discovery | Complete | `p2p/dnsdisc/client.go` | `p2p/dnsdisc/client_test.go` |
| 2124 | Fork ID | Complete | `p2p/forkid.go` | `p2p/forkid_test.go` |
| 4337 | AA Entry Point (predecessor) | Referenced | `core/aa_entrypoint.go` | via core tests |

---

## go-ethereum Integration

The `pkg/geth/` adapter package bridges ETH2030 to go-ethereum v1.17.0:

| Component | File | Description |
|-----------|------|-------------|
| Type conversion | `geth/types.go` | Address, Hash, uint256, AccessList, Log conversion |
| Chain config | `geth/config.go` | Fork-aware ChainConfig mapping (Frontier-Prague) |
| Pre-state | `geth/prestate.go` | Create go-ethereum StateDB from ETH2030 accounts |
| State transition | `geth/transition.go` | ApplyMessage, MakeBlockContext, EffectiveGasPrice |
| Block processor | `geth/processor.go` | GethBlockProcessor with custom precompile injection |
| Custom precompiles | `geth/extensions.go` | 13 ETH2030 precompiles injected via SetPrecompiles() |
| Precompile adapters | `core/vm/precompile_adapters.go` | Exported wrappers for unexported precompile types |
| EF test runner | `core/eftest/geth_runner.go` | 36,126/36,126 tests passing (100%) |

### Custom Precompile Injection

| Category | Count | Addresses | Fork |
|----------|-------|-----------|------|
| Glamsterdam repricing | 4 | 0x06, 0x08, 0x09, 0x0a | Glamsterdam |
| NTT | 1 | 0x15 | I+ |
| NII (Number-Theoretic) | 4 | 0x0201-0x0204 | I+ |
| Field arithmetic | 4 | 0x0205-0x0208 | I+ |

**Note**: go-ethereum's `operation` struct is unexported, so 26 custom opcodes (CLZ, DUPN, APPROVE, TXPARAM*, EOF, AA) remain ETH2030-native-EVM-only.

---

## Roadmap Feature Coverage Matrix

All 65 roadmap items mapped to their EIP and implementation status:

### Consensus Layer (22 items)

| # | Feature | EIP(s) | Status | Key Implementation |
|---|---------|--------|--------|-------------------|
| 1 | Fast confirmation | - | **Complete (adopted CL FCR)** | Companion CL signed FCR and native Engine safeBlockHash; `consensus/fastconfirm/fast_confirm.go` is only the legacy utility |
| 2 | Quick slots (6-sec) | - | Functional | `consensus/quick_slots.go` |
| 3 | 1-epoch finality | - | Functional | `consensus/finality.go` |
| 4 | 4-slot epochs | - | Functional | `consensus/quick_slots.go` |
| 5 | Endgame finality | - | Functional | `consensus/endgame_finality.go` |
| 6 | Fast L1 finality (sec) | - | **Partial** | `consensus/endgame_engine.go` |
| 7 | Modernized beacon specs | - | Functional | `consensus/unified_beacon_state.go` |
| 8 | Attester stake cap | - | Functional | `consensus/attester_cap.go` |
| 9 | 128K attester cap | - | Functional | `consensus/attester_cap.go` |
| 10 | APS | - | Functional | `consensus/aps.go` |
| 11 | 1 ETH includers | - | Functional | `consensus/one_eth_includers.go` |
| 12 | Tech debt reset | - | **Partial** | `consensus/tech_debt_reset.go` |
| 13 | PQ attestations | 7932 | Functional | `consensus/pq_attestation.go` |
| 14 | jeanVM aggregation | - | Functional | `consensus/jeanvm_aggregation.go` |
| 15 | 1M attestations/slot | - | Functional | `consensus/attestation_scaler.go` |
| 16 | 51% attack recovery | - | Functional | `consensus/attack_recovery.go` |
| 17 | Distributed building | - | Functional | `consensus/dist_builder.go` |
| 18 | VDF randomness | - | Functional | `crypto/vdf.go` |
| 19 | Secret proposers | - | Functional | `consensus/secret_proposer.go` |
| 20 | PQ pubkey registry | 7932 | Functional | `crypto/pqc/pubkey_registry.go` |
| 21 | PQ available chain | - | Functional | `consensus/pq_chain_security.go` |
| 22 | Real-time CL proofs | 8025 | Functional | `consensus/cl_proof_circuits.go` |

### Data Layer (12 items)

| # | Feature | EIP(s) | Status | Key Implementation |
|---|---------|--------|--------|-------------------|
| 23 | Sparse blobpool | 8070 | **Complete** | `das/sparse_blobpool.go` |
| 24 | Cell-level messages | 7594 | Functional | `das/cell_messages.go` |
| 25 | EIP-7702 broadcast | 7702 | Functional | `p2p/setcode_broadcast.go` |
| 26 | BPO blobs increase | 7691 | Functional | `das/rpo_slots.go` |
| 27 | Local blob reconstruction | - | Functional | `das/blob_reconstruct.go` |
| 28 | Decrease sample size | 7594 | Functional | `das/sample_optimize.go` |
| 29 | Blob streaming | - | Functional | `das/streaming.go` |
| 30 | Short-dated blob futures | - | Functional | `das/blob_futures.go` |
| 31 | PQ blobs | - | **Partial** | `das/pq_blobs.go` |
| 32 | Variable-size blobs | - | Functional | `das/varblob.go` |
| 33 | Proofs of custody | - | Functional | `das/custody_proof.go` |
| 34 | Teragas L2 | - | **Partial** | `das/teradata.go` |

### Execution Layer (31 items)

| # | Feature | EIP(s) | Status | Key Implementation |
|---|---------|--------|--------|-------------------|
| 35 | Glamsterdam repricing | 7778,2780,8037,8038,7623,7976,7981 | **Complete** | `core/gas/amsterdam_intrinsic.go`, `core/execution/amsterdam_message.go`, `core/vm/amsterdam_gas_table.go` |
| 36 | Optional proofs | 8025 | Functional | `proofs/optional.go` |
| 37 | Hegotá repricing | - | Functional | `core/hogota_repricing.go` |
| 38 | 3x/year gas limit | - | Functional | `core/gas_limit.go` |
| 39 | Multidim pricing | 7706,7999 | Functional | `core/multidim_gas.go` |
| 40 | Payload chunking | - | Functional | `core/payload_chunking.go` |
| 41 | Block in blobs | - | Functional | `core/block_in_blobs.go` |
| 42 | Announce nonce | 8077 | Functional | `eth/announce_nonce.go` |
| 43 | Mandatory proofs | - | Functional | `proofs/mandatory_proofs.go` |
| 44 | Canonical guest | - | Substantial (real RV32IM receipts; Ethereum STF guest remains) | `zkvm/canonical.go` |
| 45 | Canonical zkVM | - | Functional | `zkvm/riscv_cpu.go` |
| 46 | Long-dated gas futures | - | Functional | `core/vm/gas_futures_long.go` |
| 47 | Sharded mempool | - | Functional | `txpool/sharding.go` |
| 48 | Gigagas L1 | - | Functional | `core/gigagas.go` |
| 49 | BALs | 7928 | **Complete** | `bal/` |
| 50 | Binary tree | 7864 | **Complete** | `trie/bintrie/` |
| 51 | Validity-only state | - | Functional | `core/vops/` |
| 52 | Endgame state | - | Functional | `core/state/endgame_state.go` |
| 53 | Native AA | 7701,7702 | Functional | `core/vm/aa_executor.go` |
| 54 | Misc purges | 6780 | Functional | `core/state/misc_purges.go` |
| 55 | Tx assertions | - | Functional | `core/tx_assertions.go` |
| 56 | NTT precompile | - | Functional | `core/vm/precompile_ntt.go` |
| 57 | Precompiles in zkISA | - | Functional | `core/vm/zkisa_precompiles.go` |
| 58 | STF in zkISA | - | Functional | `zkvm/stf.go` |
| 59 | Native rollups | 8079 | Functional | `rollup/` |
| 60 | Proof aggregation | - | Functional | `proofs/aggregation.go` |
| 61 | Exposed zkISA | - | Functional | `zkvm/zkisa_bridge.go` |
| 62 | AA proofs | - | Functional | `proofs/aa_proof_circuits.go` |
| 63 | Encrypted mempool | - | Functional | `txpool/encrypted/` |
| 64 | PQ transactions | 7932,8051 | **Partial** | `core/types/pq_transaction.go` |
| 65 | Private L1 shielded | - | Functional | `crypto/shielded_circuit.go` |

---

## Historical coverage summary (retained)

The following legacy inventory totals are retained historical data, not current mapped roadmap counts or a new conformance run. Current official-scope Glamsterdam implementation labels are 20/20, including independent current EIP-7495 qualification in PR159. The executable canonical Ethereum STF guest remains later research outside that denominator. The extension record distinguishes exact source and test receipts.

| Metric | Value |
|--------|-------|
| Roadmap items: COMPLETE | 12/65 |
| Roadmap items: FUNCTIONAL | 48/65 |
| Roadmap items: PARTIAL | 5/65 |
| Roadmap items: MISSING | 0/65 |
| EIPs: Complete | 58 |
| EIPs: Substantial | 5 |
| Total unique EIPs referenced | 94+ |
| EF State Tests (go-ethereum backend) | 36,126/36,126 (100%) |
| Custom precompiles (geth-injected) | 13 |
| Test functions | 18,066 |
| Source files | 986 |
| Test files | 916 |
| Total LOC | ~702K |

## November 24 extension scope

EIP-7732 is complete for the adopted signed Gloas development contract; this is not whole-public-fork qualification. EL #155 and Lighthouse #17 connect signed CL FCR to native Engine safeBlockHash and repair crash durability. EL #156 replaces synthetic canonical proof checks with pinned real RV32IM execution receipts and native proof RPC. An executable canonical Ethereum STF guest remains a separate, unfinished broader roadmap item. See [the extension record](reviews/glamsterdam-extensions-20261124/STATUS.md).
