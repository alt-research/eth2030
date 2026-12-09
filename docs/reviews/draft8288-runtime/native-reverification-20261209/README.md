# Independent PQC/8288 devnet reverification — December 9, 2026

This is an actual continuation of our own retained native network, with the same
genesis, SDK, verifier, image IDs, signing databases and independent fences.
It is not an external devnet result or a component-only simulation. Private
keys, complete snapshots, credentials and raw signing ledgers remain local.

The deployment is `eip8288-7188434f-pq780d3d1f-il-v1`, SDK
`9d84a9bf3f07f812c6ad7b7126787defa8db61f4`, chain ID 8288. Exact image/source
identities and the initial paired heads are in [initial-runtime.json](initial-runtime.json).
The EL/CL shipping sources remain unchanged; the new code change is in the host
operator's status command. No frozen vector or expected root was changed.
The closing observation has all nine services running, both ELs at block160,
both nonoptimistic CLs at slot621, matching paired hashes, and finalized epoch75.
[Final runtime](final-runtime.json), [machine-readable summary](summary.json).

| Check | Actual result and evidence |
|---|---|
| Initial network | All nine owned services running, no OOM; both ELs at block 113 and both CLs at slot 573 with matching nonoptimistic heads. Finalized epoch had advanced from the preceding checkpoint's 39 to 69. |
| Retained baseline | All 11 original positive cases rechecked against canonical receipts, historical nonce/balance/keyed state, exact original wires, header/MPT and genuine SDK proof/signature controls. [Evidence](baseline-revalidated.json). |
| Retained multi-dependency cases | All three existing mode0/mode1/two-key and mixed-inline wrapper cases passed again, using the corrected six-field Frame helper and unchanged original inputs. |
| Fresh wrapper controls | Ten groups reexecuted against both ELs: corrupted witnesses, duplicates, reserved scheme, unknown reference, and two missing-claim aggregates. Missing-claim failures must be cryptographic rejection. [Evidence](fresh-wrapper-rejections.json). |
| Fresh semantic controls | New current-nonce inputs reject the wrong recent root, expired PROOF, and consumed single-use key on both ELs. Account, recipient and keyed state remain unchanged. [Evidence](fresh-semantic-rejections.json). |
| Fresh mode1 submission | A two-claim mode5 transaction and an inline PROOF transaction were admitted in one wrapper and included successfully at slot 592 / EL block 132. Both EL states and a real two-claim recursive block proof pass. [Evidence](fresh-multi-live-result.json). |
| Aggregation service | New real requests advanced counters from 5/5 to 7/7 completed, with zero failed requests. [Counters](live-aggregation-counters.json). These counters are process-local and reset on restart. |
| Original IL authentication/material | Three independently hashed native IL messages, each retained by both observers, pass SDK signature and changed-message/leaf/signature controls. Three original two-claim materials pass exact dependency digest and SDK proof checks; both actual Engine endpoints accept each original and reject its damaged proof. [Evidence](historical-il-sdk-materials.json). |
| Fresh nonempty IL | Two genuine signed lists at slot 592 carry a newly submitted transaction. Both observers agree, real SDK positive/three negative controls pass, and independently computed message roots match actual builder inputs. [Evidence](fresh-il-sdk.json). |
| Builder | Current-slot requests after block import reject their parent scope; next-slot requests succeed on both peers with a FULL parent. A real external builder is selected at slot 576. Its original bid/envelope, distinct carried leaves, SDK controls and independent complete post-state root all pass. [Scope](builder-current.json), [SDK/state evidence](builder-576.json). |
| PTC | Actual same-slot PTC at 581 has both observers and eight verified payload-present committee positions, including repeated membership positions. SDK positive and changed-message/leaf/signature controls pass. [Evidence](ptc-581.json). |
| Dora inventory | 222 requests: no transport, JSON or template errors. All 19 non-200 responses are classified; valid-parameter retests of both parameterized validator APIs return 200. [Classification](dora-non200-classification.json). |
| Dora original materials | Full detailed audit passes for 17 canonical blocks, including the fresh mode1 and post-recovery mode0 cases. Exact transaction/proof/envelope/header/request bytes and original downloads match retained EL/CL data. [Evidence](dora-17-block-materials.json). All three new transaction HTML pages expose their canonical identities. [Pages](dora-new-transaction-pages.json). |
| Complete stopped recovery | All nine containers exited cleanly. A stopped snapshot verified 9,265 file/content/permission/link entries, then preserved the entire original tree and restored a verified copy into the original empty path. All 1,350 immutable signing reservations and 17 fences matched exactly before restart. This is snapshot restoration, not empty-database synchronization from peers. |
| Used-key preservation | All original reservations and signed roots remain present after new duties. Key/genesis/profile/range bindings are unchanged; counters and independent fences are monotonic. [Evidence](signer-preservation.json). |
| New post-recovery execution | A new raw-witness mode0 transaction declaring two keys succeeds at slot 598, and its block contains the real two-claim recursive proof. All 11 older canonical receipts remain unchanged on both ELs, and an original mode5 block passes its SDK audit again. [New execution](post-recovery-live-result.json). |

After restoration, both CLs advanced their finalized checkpoint from epoch
**72 to 75**, while retaining matching nonoptimistic heads. The external builder
was selected at all four slots **616–619**. [Finality](post-recovery-finality.json),
[builder selection](post-recovery-builder-selection.json). Post-recovery PTC604
also passes both-observer SDK controls with all eight positions payload-present.
[PTC evidence](post-recovery-ptc-604.json). At slot611, the unmodified pinned
pyspec independently reproduced both complete native state roots, and the actual
proposer signature passed genuine SDK verification.
[Independent state/proposer evidence](post-recovery-independent-state.json).
The original recent-root storage also matches its normative domains and
consensus-slot entry on both ELs at its original block and at the current head.
[Recent-root retention](recent-root-retention.json).
The post-recovery selected builder619 bid/envelope independently pass genuine
SDK positive/changed-message/leaf/signature controls and complete state rooting.
[Builder619 evidence](post-recovery-builder-619.json).

The first conservative comparison of rolling `signed_blocks` and
`signed_attestations` tables flagged removed rows. This is the existing one-epoch
slashing-index pruning policy, not a changed snapshot or a rolled-back native
counter. Every removed record's exact signing root remains in **both** permanent
`signed_leaves` and `xmss_counter_reservations_v022`; retained slot/source/target
lower bounds cover every removed record. The complete stopped copy matched
before startup; live databases need not remain byte-identical as new duties and
normal index pruning run. [Initial comparison](slashing-index-first-comparison.json),
[root-preservation/lower-bound verification](slashing-index-pruning.json).
Do not replace complete native databases and fences with an export of rolling
slashing indexes.

## Status-command defect reproduced and repaired

The aggregator has bounded admission shared by `/readyz` and proof work. During
the new post-recovery mode0 proof, readiness returned HTTP503 and the original
`native_network.py status` aborted before reporting chain progress.

The host command now reports `status=unavailable`, `ready=false`,
`identity_verified=false` and HTTP503 for that probe, while still reporting both
EL/CL heads and finality. It does not label an unavailable response as valid or
ready. Authentication failures and SDK/profile/VK/source identity errors still
propagate; startup and workload gates retain the strict readiness check.

A fresh real recursive union reproduced 82 unavailable probes while chain status
remained visible, then completed with a genuine two-claim proof and returned to
ready. [Live evidence](live-status-backpressure.json). The complete native
operator suite passes **39 tests normally and 39 under `-O`**, with no skips:
[normal log](operator-tests.log.gz), [optimized log](operator-tests-optimized.log.gz).
No prover, worker, SDK, production binary or proving setting was changed.

The first Dora material-audit invocation used the wrong Docker daemon and was
not counted. The corrected source-bound invocation passed. A transaction-page
probe also incorrectly requested JSON from an HTML route; the supported PQC JSON
and original-material routes, plus ordinary transaction HTML pages, were used
for the successful audit. These caller errors are not explorer data failures.

## Scope still open

- Force genuine IL omission/EMPTY behavior and its invalid/unavailable-material
  controls across the real CL/EL pair. Observing signed lists or valid material
  alone does not establish the complete omission predicate.
- Exercise actual missed-package Req/Resp cold fetch. Complete stopped snapshot
  restoration and persisted Dora observations are separate checks.
- Complete remaining reorg/cancellation/fault lifecycle scenarios and final
  maintained-base/source-pin/hosted-CI qualification before review-ready PRs.
- Prover optimization and the 1000ms performance target remain explicitly
  deferred. The functional network continues using 60-second slots.

Repeated workloads must distinguish historical evidence from fresh rejection
tests: after wallets advance, the original negative cases' recorded pre-admission
state is historical. Preserve those records, recheck positive cases at their
original canonical block tags, and create new named current-state negative
inputs, as done here. Never reset a wallet, key history or expected root to make
an old workload appear fresh.

Whole-network/all-CI acceptance remains **false** until the remaining gates close.
