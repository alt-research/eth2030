# ETH2030 next-stage development plan

## Independent native PQC/8288 scope — December9,2026

This is our own fresh-genesis network, profile
`eip8288-7188434f-pq780d3d1f-il-v1`, chain8288, with two ELs, two CLs,
two VCs, an independent8288 aggregation service, a role-bound native builder
and Dora. The older release plan below retains its original scope; this section
tracks the subsequently adopted native work. Operator commands and per-step
checks are in [our English native runbook](operations/our-native-pq8288-devnet.en.md).

The source contract is [EIP8288](https://eips.ethereum.org/EIPS/eip-8288)
7188434f, [EIP8141](https://eips.ethereum.org/EIPS/eip-8141) 1f9cc159
(the d44d2fd4 transaction layout/gate is unchanged),
[EIP8250](https://eips.ethereum.org/EIPS/eip-8250),
[EIP7906](https://eips.ethereum.org/EIPS/eip-7906),
[EIP8272](https://eips.ethereum.org/EIPS/eip-8272) and consensus780d3d1f.
SDK022 is9d84a9bf; SDK019 and the older private aggregation profiles remain
separate and preserved. The selected circuit VK/dependency digest is our
explicit private genesis composition while draft constants remain TBD.
Scheme0x11 is reserved and must be rejected under the current draft.

| Area | Evidence already obtained | Remaining release gate |
|---|---|---|
| Mode5, wrapper0/1, hash reference | All three two-key/6000-gas mode0/mode1 and mixed wrapper cases rerun successfully; a new mixed mode1 wrapper succeeds at slot592 and a new mode0 case after complete restoration at598, with genuine two-claim block proofs and both EL states | Remaining reorg/fault lifecycle matrix; preserve original wires and IDs |
| PROOF/HASCLAIM, keyed/single-use nonce, ASSERT, recent roots | All11 original positive cases revalidated at canonical historical block tags; new current-state recent-root, expiry and consumed-key rejection pairs pass without state effects | Retain full lifecycle/fault coverage; do not treat cached negative records as fresh execution |
| Recursive aggregation | Live service counters5/5 advance to7/7; original and new two-claim block proofs, exact missing-claim rejection, and a fresh genuine recursive union pass | Remaining scheduler/reorg/cancellation lifecycle controls; performance is deferred |
| Native CL schema/PTC/producer | CL shipping a959681b remains deployed; native PTC581/604 pass both-observer genuine SDK controls with all8 positions payload-present; external builder576 and independent complete state/proposer roots pass; finality advances39 to69 before recovery and72 to75 after it | Retain explicit EMPTY/fault and remaining latest-boundary controls |
| Native PQ IL/builder | Three historical signed lists and three two-claim materials pass independent roots/SDK and both real Engine endpoints; two fresh nonempty signed lists at592 match both observers and actual builder roots; external builder selected616–619 after recovery | Force actual IL omission/EMPTY decisions and missed-package Req/Resp cold fetch |
| Dora | Shipping85ab9f5c is deployed;222 surface requests have no transport/JSON/template errors, all19 non-200 routes remain classified, all18 nonempty PQC blocks and71 original downloads match; exact native PTC seats and unindexed settlement display are corrected | Retain data/reorg/fault lifecycle coverage; optional disabled surfaces do not become implemented features |
| Recovery/preservation | All9 services cleanly stopped;9,265-entry complete snapshot restored at the original empty path; all1,350 reservations and17 fences match before restart, immutable signed roots remain and counters/fences advance; new mode0 execution, old receipts and finality72 to75 pass | Remaining fault scenarios and empty-database peer synchronization are separate; rolling slashing indexes prune normally while permanent native history is retained |
| Prover performance | Genuine proofs are available and used in every positive crypto gate | Optimization and the1000ms performance target are deferred by the user; no proving settings or test roots change |
| Delivery | Component qualification and public failed/success evidence are committed locally | Final maintained-base/source-pin check, exact-head applicable CI, then English PRs |

The latest [RPC/explorer/cloud source audit](reviews/draft8288-runtime/native-rpc-audit-20261209/README.md)
adds382 paired EL requests,50 Engine requests,16 unchanged independently verified
proof replies, all18 nonempty PQC blocks, exact historical PTC committees and
fresh original SDK controls. The new14,310-entry stopped snapshot qualifies
source/SDK-bound EL replacement; the first-use Dora backup path is repaired.
The [cloud handoff](operations/cloud-native-pq8288/README.md) contains RC2 source
pins and60 scoped script/config hashes. All102 operator tests and affected
RPC/Engine/Dora race checks pass; final CI and the lifecycle gates above remain
open. No prover settings or expected roots change.

Earlier full restoration evidence remains in the [December9 reverification report](reviews/draft8288-runtime/native-reverification-20261209/README.md).
The host `status` command now preserves EL/CL progress during an aggregation
readiness503, explicitly reporting unavailable/unverified; strict startup and
workload gates are unchanged. The original39-case status qualification passed normally and
under -O, and82 real busy probes reproduced that repaired behavior; the current
operator suite has102 passing cases in both modes. The four RC2 tags and exact
Dora gitlink are now public; fresh remote source checks pass. After this repair,
both peers finalize83→87, all2,203 old immutable signing records remain within
2,416 current records,17 independent fences remain monotonic, and the final cold
comparison validates the rolling builder manifest/body commitments before resume. No SDK,
prover, genesis or expected-root changes were made.

Next actions, in order:

1. Complete network regressions in the repository's documented legacy BLS test
   backend/preset matrix, plus separate real-BLS/genuine-SDK native controls.
   Preserve the original7348573d arbitrary oracle and all52 frozen native fixtures.
   No skipped tests, oracle replacements or production fake-crypto build.
2. Preserve the qualified shipping binaries and complete restored signer state.
   Complete stopped recovery, new finalized checkpoints and consecutive external
   builder selection have passed; retain those artifacts during further faults.
3. Keep the completed baseline, all three multi-dependency cases and fresh
   mode1/mode0 execution evidence unchanged. Use current-state inputs for fresh
   negative controls, rather than resetting old histories or wallet nonces.
4. Close actual builder/PTC/PQ IL lifecycle, cold-material and peer checks.
   Derive authority from the signed chain/state and genuine SDK; never inject
   checkpoints, registry entries, account state or signer counters.
5. Run Dora's `pqc_explorer_surface_audit.py --native` and
   `pqc_native022_display_audit.py` against the real functional artifacts.
   HTTP success alone is not data acceptance. Preserve unknown/unavailable
   outcomes and compare original header/envelope/proof/transaction downloads.
6. Complete remaining fault scenarios and update the runtime receipts/coverage
   ledger. Stopped copy/restore, post-recovery finality and immutable history
   checks have passed; never restore an older used fence over a newer one.
7. Recheck maintained EL/CL/Dora bases and specification pins. Keep the now-published exact native
   beacon-client gitlink10a1cbd1 available for recursive Dora CI, run all applicable exact-head
   hosted checks, and open English PRs after local acceptance. Required independent
   review remains a repository protection gate.

Current whole-network/hosted-CI acceptance remains **false**. The successful
11-case transaction gate and source-bound reports are retained under
[the native evidence directory](reviews/draft8288-runtime/native-canonical-20261209/).

Latest PQ follow-up check: upstream `pq` is now901d0903. Its PTC denominator
refactor preserves the block's actual committee-size threshold; progressive
LIMIT annotations move rejection to the SSZ type boundary without changing
valid roots. Keep all52 frozen fixtures and the already used private genesis.
Request/operation lists are already bounded; qualify the exact native
aggregation-bit and mainnet indexed-attester SSZ limits before claiming latest
wire conformance. EIP8531 naming replaces the placeholder exit labels without
changing the compared selected request layout. [Exact comparison record](reviews/draft8288-runtime/upstream-pq-901d0903.json).

The December9 EIP8141 update1f9cc159 changes only its normative leanSPHINCS
reference to leanVM f26be5b1. All52 files of that crate, including its tests and
encodings, are byte-identical to our pinned SDK0229d84a9bf and local source;
the production source tree is905086ff. No SDK/prover settings, genesis, layout
gate or expected roots change. [Exact comparison record](reviews/draft8288-runtime/upstream-eip8141-1f9cc159.json).

## Previously completed release scope


Updated November24,2026. The adopted frozen Glamsterdam node scope is complete and merged:33/33 original task IDs plus5/5 confirmed follow-ups. There is no active confirmed implementation TODO in this reviewed scope. [Current ledger and plan](plans/glamsterdam/NEXT_STEPS_20261124.md) · [Progress](PROGRESS.md).

48h/larger-scale acceptance and upstream Lodestar approval are deferred by the user and excluded from development progress. Their absence is not converted to acceptance. Original04 exact historical attribution remains unknown. Public activation is a separate network rollout decision, using already implemented timestamp/genesis/override and persisted compatibility paths. No new public fork parameters or future formats are adopted here.

Continue on a concrete newly observed defect or a specifically adopted next scope. Research/later-fork service work below has its own contracts and does not reopen the completed Glamsterdam denominator.

## Separate later-fork and service sequence

1. Select an independent source with the same seven-field Frame/Bogotá envelope, nonce/gas/receipt/Engine contract. Keyed-nonce experiments require a separately versioned profile. Verify actual state/receipt roots, signed verdicts and restart, not just a same-implementation pair.
2. Integrate Dora's upstream-shaped SSZ decoder into real epoch/receipt/statistics consumers; test competing roots, pruning, event loss, Req/Resp recovery, persisted restart and rebuild before removing retained-view adapters.
3. Qualify ordinary and delegated/sponsored workload services, paymaster ABI and production cutover against explicit source pins.
4. Extend CL skipped-slot/VC/remote-signer/redundant-BN and alternate-peer coverage beyond the profiles already measured.
5. Continue public binary layout/witness/key lifecycle and application-specific proof/native-rollup acceptance independently.

Keep each major function on a separate branch/PR, preserve unrelated dirty work, commit exact edited files and verify actual source/runtime identities. Retain failed attempts separately. Existing recovery/backup instructions remain in [the operator runbook](operations/glamsterdam-recovery.md); a new scale campaign declares its own limits rather than changing an existing measured budget.

[Current roadmap](ROADMAP.md) · [Progress](PROGRESS.md) · [Detailed findings](audits/merged-glamsterdam-20261122/README.md)
