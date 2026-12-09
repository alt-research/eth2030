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
| Mode5, wrapper0/1, hash reference | Actual canonical native receipts on both ELs, preserved signed inputs, genuine SDK proof and wire/header/MPT checks | Execute the new two-key/6000-gas mode0/mode1 and mixed multi-transaction wrapper cases |
| PROOF/HASCLAIM, keyed/single-use nonce, ASSERT, recent roots | All11 live positive cases and11 paired rejection controls pass; exact rollback/prefix settlement and consensus-slot storage checked | Keep these artifacts canonical across the completed CL repair/restart |
| Recursive aggregation | Actual service union/pruning and changed-proof/statement controls pass with the pinned SDK | Bind the new two-claim block proofs and exact missing-claim rejection |
| Native CL schema/PTC/producer | Native blocks/envelopes and aggregates publish; both CLs finalize39; registered external builder0 selected at328; full minimal248/mainnet244 network suites pass after preserving all assertions and preset-correct fixtures | Qualify the newer authenticated native PTC SSE source, ship and verify both peers' next FULL-parent bids and original PTC messages |
| Native PQ IL/builder | Complete signed IL/material and builder input/coverage implementations; real fenced builder registration, deposit, selected signed envelope | Recheck full peer coverage, nonempty IL enforcement/cold material, PTC and retained builder journal on the repaired runtime |
| Dora | Source48affe91 deployed; candidate94d34815 adds durable original native PTC messages and honest same-slot slot/PQC/API views; full race/vet/staticcheck/build pass | Ship the exact new candidate, genuinely verify both observers' PTC material, and run native all-surface/detailed-material audits including original downloads and actual registration |
| Recovery/preservation | Full used SQL histories, independent fences, node/explorer data and builder journal retained; current private backup87c79552 | Same-genesis restart and complete empty-store recovery verification with monotonic used leaf/history checks |
| Prover performance | Genuine proofs are available and used in every positive crypto gate | Optimization and the1000ms performance target are deferred by the user; no proving settings or test roots change |
| Delivery | Component qualification and public failed/success evidence are committed locally | Final maintained-base/source-pin check, exact-head applicable CI, then English PRs |

Next actions, in order:

1. Complete network regressions in the repository's documented legacy BLS test
   backend/preset matrix, plus separate real-BLS/genuine-SDK native controls.
   Preserve the original7348573d arbitrary oracle and all52 frozen native fixtures.
   No skipped tests, oracle replacements or production fake-crypto build.
2. Link and smoke both real shipping CL executables from the qualified source,
   then use stopped-only `upgrade-cl` and resume the retained campaign. Require
   both peers' FULL-head bid acceptance and payload-waiter completion.
3. Run `native_multi_workload.py`; require actual two-key aggregate block proof,
   both EL states/receipts and incomplete-proof cryptographic rejection. Keep
   the completed baseline workload's inputs/evidence unchanged.
4. Close actual builder/PTC/PQ IL lifecycle, cold-material and peer checks.
   Derive authority from the signed chain/state and genuine SDK; never inject
   checkpoints, registry entries, account state or signer counters.
5. Run Dora's `pqc_explorer_surface_audit.py --native` and
   `pqc_native022_display_audit.py` against the real functional artifacts.
   HTTP success alone is not data acceptance. Preserve unknown/unavailable
   outcomes and compare original header/envelope/proof/transaction downloads.
6. Qualify retained restart and complete recovery, then update the runtime
   receipts/coverage ledger. Never restore an older used fence over a newer one.
7. Recheck maintained EL/CL/Dora bases and specification pins. Publish the pinned
   beacon-client submodule before recursive Dora CI, run all applicable exact-head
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
