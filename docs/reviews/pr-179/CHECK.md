# I0–I2 implementation checklist

## Deterministic reorg recovery follow-up

- [x] Recheck immutable EIP sources and distinguish test confirmation policy from consensus validity.
- [x] Replace unstable receipt/nonce progress with bounded canonical-finality confirmation and exact-byte resubmission.
- [x] Preserve orphan/submission observations; reject conflicting nonce consumption, wrong receipts, invalid proofs and finalized rewinds.
- [x] Add deterministic PQ fork/revert/re-inclusion integration and HTTP/chain end-to-end controls.
- [x] Exercise deterministic short reorgs against real PQ HTTP nodes; require finality/recovery evidence in the keyed devnet lane and independently admit it.
- [x] Refresh only affected source-bound evidence using actual checks; preserve prior failed/passing run identities.
- [x] Verify local builds/tests and prepare same-branch publication with an English PR description.

- [x] Start from upstream master in an isolated worktree; preserve existing work.
- [x] Lock candidate sources, exact dependencies, conflicts and activation gates.
- [x] Add real pinned leanSPHINCS signing/verification and leanVM aggregate adapter.
- [x] Implement canonical dependency extraction and complete/stripped research forms.
- [x] Exercise exact claims, recursive union and real pruning; reject invalid artifacts.
- [x] Exercise fresh PQ transaction authorization and specified latest EIP-8141 components without activation.
- [x] Add independent crypto/source conformance, meaningful negative tests and reproducible tooling.
- [x] Verify build, tests, race/vet where applicable and artifact provenance.
- [x] Document every I0–I2 task disposition and remaining specification blockers.
- [x] Commit, push and prepare an English PR with validated scope.

This branch does not activate unresolved 8141/8288 compositions, change public consensus presets, or claim a devnet run.

## Follow-up bug review

- [x] Reproduce and close qualification false positives, including a successful no-op verifier.
- [x] Bound RLP list parsing before allocating attacker-selected item counts.
- [x] Align Go/Python evidence schema and fresh-case admission controls.
- [x] Serialize native child allocation with proving and preflight resource bounds.
- [x] Add regression tests, repeat native/disabled builds and record review evidence.
- [x] Commit and push fixes; monitor current-head checks on PR #179.

## Latest-spec consistency audit

- [x] Re-fetch published EIPs, candidate heads and latest discussion records.
- [x] Compare immutable source bytes and document authority/conflict boundaries.
- [x] Audit every implemented 8141/8288 component against the current candidate text.
- [x] Fix all independently specified mismatches and add boundary regressions.
- [x] Revalidate real native proofs, source qualification and disabled builds.
- [x] Commit and push; update the English PR and monitor current-head CI.

## Shared decoder follow-up

- [x] Reproduce over-allocation through both direct and node-facing six-field decoding.
- [x] Preflight the existing frame/blob limits before shared typed decoding; retain valid boundary encodings.
- [x] Run the full main suite/build/vet, native M1 criteria and shared-safety PQ qualification.
- [x] Bind changed shared sources to fresh evidence without relabeling old runs.
- [x] Push the shared fix and monitor the new head's CI.

## Race-detector follow-up

- [x] Reproduce signature-cache Get/Add data race and identify stale-node promotion after Remove/Purge.
- [x] Make lookup/promotion/value copying atomic; add concurrent churn and LRU integrity regression.
- [x] Fix announcement-trie hash-cache writes under shared read locks; exercise Root/Prove/export concurrently.
- [x] Re-run complete normal/race suites and bind fresh evidence, retaining the failed-run identity.

## Second independent conformance review

- [x] Recheck upstream heads, published changes, discussions and overlapping PR files.
- [x] Audit normalization, artifact ownership, verification paths and evidence admission boundaries.
- [x] Fix confirmed gaps without selecting unresolved protocol rules; add regression tests.
- [x] Revalidate builds, native/default controls and documentation against current sources.
- [x] Prepare the English review and source-bound validation record for same-branch publication.

Publication gate: push this review and inspect the actual head's hosted checks
at https://github.com/alt-research/eth2030/pull/179/checks. CI results in older
records apply only to their recorded heads; this checklist is not a CI result.

## PQ integration and end-to-end coverage review

- [x] Recheck latest EIP text/discussions and PR overlap without changing unselected protocol rules.
- [x] Map real PQ signing, policy authorization, execution, aggregation, stripping, pruning and evidence admission to existing tests.
- [x] Add missing cross-component integration tests with real signatures/proofs, explicit profile identities and failure/rollback controls.
- [x] Add subprocess end-to-end coverage with current binaries, independent readmission and meaningful tamper controls; require it in CI.
- [x] Fix reproduced implementation defects and test all supported/disabled backend paths.
- [x] Document coverage, source-bound validation and remaining specification/devnet boundaries.
- [x] Prepare reviewed commits and English PR metadata for publication; use the current-head hosted-check gate above.
