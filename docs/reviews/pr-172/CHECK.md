# Group E development checklist

## Client-owned composition fixes — November 30, 2026

- [ ] Pin the selected rules and keep C01/C02/C04 and unspecified Engine lifecycle changes isolated.
- [ ] C06: enforce explicit, capped, uncompensated sponsorship authorization before the local CLI signs; reject assumptions about durable body repayment and cover policy boundaries.
- [ ] C07: require an explicit frozen research-model identity, prevent production callers, and test historical shape/work semantics without activating Profile 2.
- [ ] C08: diversify local IL selection with fresh entropy and fair sender ordering while preserving canonical bytes, nonce prefixes and blob exclusion; test diversity and native RPC behavior.
- [ ] C03 local boundary: diagnose changes to the retained raw-byte IL set without changing validity, satisfaction or Engine error codes; test set equivalence and preserve the native lifecycle probe.
- [ ] Update source-bound registers, tests, operator/developer documentation and scoped status; distinguish fixed local work from unresolved protocol gates.
- [ ] Run meaningful new regressions, A–E mandatory consumers, full build/vet/tests and relevant race checks; refresh evidence and commit only owned changes.

## Root-cause classification — November 30, 2026

- [x] Reconfirm current EIP/Engine heads and relevant proposal/issue states.
- [x] Pair the actual rules and reproduction conditions for C01/C02; distinguish local evidence from upstream acknowledgment.
- [x] Separate missing specifications, alternative revisions, economic consequences and client-owned policies from cross-EIP rule conflicts.
- [x] Preserve prior execution evidence, references and production code; verify the documentation-only tree and local build.

## Cross-group composition audit — November 30, 2026

Review-only branch: `codex/hegota-composition-audit`, based on published PR
head `4d8fc5c556c00461fb8e4b34e71b28ca62b2c43a`. This audit does not change
the published implementation or select unmerged proposal rules.

- [x] Confirm repository/upstream revisions and distinguish selected rules from discussion-only alternatives.
- [x] Inspect activation, transaction encoding/signing, fee and gas boundaries shared by Groups A–E.
- [x] Inspect code adoption/recovery dependencies, assertion rollback and canonical paymaster isolation.
- [x] Inspect omission/build/import decisions, retained Engine views, witness transport and Profile 2 gates.
- [x] Reproduce suspected contradictions with focused native tests or independent review probes.
- [x] Record confirmed conflicts, intentionally gated compositions and non-conflicting behavior separately; verify builds and commit owned review evidence.

Baseline: merged PR #171 at `cc31afffaa12919bbc08dc854c03af1e1928dc3c`.
Branch: `codex/hegota-e-integration`. Read-only refs and independent A/B/C/D
expected oracles are preserved. Completion requires production consumers and
current-source evidence; unresolved specifications do not become consensus.

- [x] Re-read current EIP-7805/8369, Heze consensus/Engine specifications, dependencies, histories and discussions; reconcile all nine E tasks with current normative clauses.
- [x] Inventory existing FOCIL primitives, prototypes, native/alternate backend wiring, validation, persistence, build/import and CL interfaces; avoid duplicate implementations.
- [x] HGT-040: record exact selected scope, timing, branch identity, execution-versus-satisfaction and Engine responsibilities.
- [x] HGT-041: implement normative IL types, storage, exact bytes, duplicate/equivocation/late/reorg/pruning behavior.
- [x] HGT-042: implement selected Engine methods, versions, capabilities, schemas and unsupported-version rejection.
- [x] HGT-043: implement builder updates/rebuild/cancellation/deadlines and sequential transaction validity without deadlocks.
- [x] HGT-044: implement merged independent pre-execution presence/validity/reservation rules, type-3 exclusion and no candidate execution; enforce EIP-7934 on actual blocks.
- [x] HGT-045: connect actual native node storage/build/import/results and document alternate backend behavior.
- [x] HGT-046 (reference predicates and enforced D04 gate; activation is NOT complete): implement all defined AA-VOPS requirements and only activate a complete normative profile; preserve explicit D04 gates for undefined rules.
- [x] HGT-047 (local native/CL adapter; external HGT-070/080 qualification remains open): qualify gossip-to-fork-choice consumers and all normative omission/full/invalid/late/branch exceptions.
- [x] HGT-048 (bounded local measurements; network tail latency and omitted witnesses remain unqualified): measure selected PQ IL capacity/propagation/verification budgets without inventing protocol limits or proof propagation.
- [x] Add positive/negative native unit/integration consumers and criterion-level immutable-source coverage for every task.
- [x] Run local builds, vet, appropriate full/race tests, A/B/C/D regressions and source-bound E qualification.
- [x] Update website/GitHub Pages roadmap and progress to match demonstrated results and actual release gates; build/check exports and UI.
- [x] Inspect base drift, conflicts and duplicated work; commit/push and publish English PR #172.
- Hosted exact-head results are tracked in [PR #172](https://github.com/alt-research/eth2030/pull/172) check runs and its English description.

## Completion re-audit — November 27, 2026

- [x] Confirm latest EIP/Heze/Bogotá source blobs and discussions against the frozen scope.
- [x] Recheck every HGT-040–048 clause against actual consumers; distinguish implementation from unresolved activation/external prerequisites.
- [x] Exercise untested validity, byte/gas, request, retention, fork-choice, replacement/cancellation and persistence boundaries.
- [x] Fix all reproducible specification deviations and add independent negative/positive regressions.
- [x] Refresh source-bound A–E evidence, website progress and scope limitations; preserve independent expected oracles.
- [x] Run appropriate local build/vet/full/race, source-bound, compiled-removal and website checks.
- Publication and exact-head hosted CI are tracked in the English PR #172 description; frozen local artifacts do not pre-claim hosted outcomes.

## End-of-transaction state audit — November 27, 2026

- [x] Reconfirm current source revisions/discussions and every Group E clause.
- [x] Verify the EIP-7805 last-transaction state boundary against withdrawals and post-execution system calls.
- [x] Reproduce and fix any import/build disagreement with independent native regressions.
- [x] Recheck request, exact-byte, frame gas, RLP and authenticated cache boundaries for additional missing rules.
- [x] Refresh source-bound evidence and website progress; run required build/full/race/control checks.
- [x] Commit owned source and qualification artifacts; publish to the existing English review.
- Publication and exact-head hosted CI are tracked in the English PR description; the frozen local snapshot does not pre-claim hosted outcomes.

## Pre-execution validity and complete-consumer audit — November 27, 2026

- [x] Reconfirm all current normative sources/discussions and the nine-task register.
- [x] Audit pre-execution Frame nonce, aggregate fee and gas checks before unavailable-witness handling, including build/import agreement.
- [x] Review all remaining Heze wire/store/request, Engine, builder, omission and CL decision boundaries for missing defined rules.
- [x] Reproduce confirmed gaps before correction; share existing execution rules and add positive/negative native consumers.
- [x] Refresh source-bound A–E evidence and website progress, preserving expected oracles and read-only refs.
- [x] Complete local build/vet/full/race/control/website qualification and commit owned artifacts.
- Publication and exact-head hosted results are tracked in the English PR description; this local snapshot does not pre-claim hosted outcomes.

## Independent completion pass — November 27, 2026

- [x] Recheck upstream heads, source content and discussion updates against the published head.
- [x] Review all nine tasks across authenticated store/requests, wire, builds, omission evaluation and fork choice.
- [x] Reproduce any new defined-rule gaps before fixing; retain existing expected oracles and explicit specification gates.
- [x] Run proportionate source/native/build checks, update scoped status and publish owned changes with English PR evidence.

## Remaining Group E delivery - November 28, 2026

- [x] Reconcile latest upstream changes with the remaining activation and integration prerequisites.
- [x] Identify and pin the independent Heze CL source and executable network/test path.
- [x] Implement and execute the selected specification-defined two-pair integration and bounded network resource controls in hosted CI.
- [x] Inspect raw network consumers and recompute transport statistics; retain exact unavailable prerequisites and update repository progress and English review evidence.

## Late upstream EIP-7805 rebase review — November 28, 2026

- [x] Detect latest EIPs head `fbc43ec3` and read the complete merged EIP-7805 rebase.
- [x] Review upstream PR #12470 history/discussion and all changed EL/CL clauses against the selected implementation.
- [x] Reproduce and correct independent pre-execution-only omission checks, type-3 handling, dimensional capacities and predicate-version-3 migration; preserve actual builder execution.
- [x] Refresh source pins, all 43 consumers, 39 fresh compiled controls, evidence and website claims without editing read-only refs or independent expected oracles.
- [x] Complete source-bound local qualification and prepare publication with exact-head hosted checks required by the English PR.
- Final publication-head CI outcomes are recorded in the PR check runs and English description; this frozen local record does not pre-claim those outcomes.

- [x] Final documentation audit: update the current composition/tooling guide to 43 consumers, 39 controls and merged rules; explicitly label pre-rebase audit narratives as historical.

## Fresh completeness audit — latest upstream after 7d06fc8a

- [x] Compare current upstream EIP/Heze/Engine sources and read the complete changed EIP and discussion.
- [x] Review all nine task mappings and actual runtime consumers, including EIP-2718 byte accounting at exact limits.
- [x] Reproduce any newly confirmed gaps, correct them and add independent native regressions without changing expected oracles.
- [x] Refresh source-bound qualification and website progress where evidence or scope changes.
- [x] Complete local builds/full/race/42 controls, all A–E source checks and website review; prepare owned publication and the English PR.
- Final publication-head hosted results are tracked separately in the English PR; the frozen local record does not pre-claim them.

## Final builder publication contract audit

- [x] Reproduce a statically valid omitted Frame whose runtime VERIFY fails being published by its own requested builder.
- [x] Enforce Bogota's MUST-satisfy requirement before publishing a completed payload; retain independent import validity and same-ID failed-request retry.
- [x] Verify a real pool state transition makes the same requested IL buildable on retry, and preserve post-system omission regressions.
- [x] Refresh all source-bound local/full/race/43-control/site evidence and prepare the final publication.
- Final exact-head hosted outcomes are recorded separately in the English PR; this frozen local record does not pre-claim them.
