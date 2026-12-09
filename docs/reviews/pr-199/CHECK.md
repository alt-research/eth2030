# Independent ETH2030 proving integration

- [x] Create GPU branch from unmerged PR 6 and a separate EL branch from the active SDK022 source.
- [x] Read the pinned and current EIP-8288 rules and document protocol/build boundaries.
- [x] Separate remote proving identity from the immutable local verifier.
- [x] Add an explicit authenticated API for independent prover builds, preserving v3 and the local worker IPC.
- [x] Implement bounded GPU-worker translation, verified child reuse, exact keep, timeouts and cold recovery.
- [x] Test input validation, forged output rejection, remote failures and legacy compatibility.
- [x] Run actual GPU-to-EL verification and mode5 wrapper/header integration on 10.1.1.80.
- [x] Build, review, commit separately and publish stacked changes without merging parent PRs.
- [ ] Complete hosted CI and human review before considering either branch for merge.

## CI repair and complete devnet gate

- [x] Re-run full default/race/PQ native tests and preserve the original historical reports.
- [x] Regenerate source evidence only from fresh complete logs, real builds and unchanged baseline vectors.
- [x] Verify source tampering, missing-test and incomplete-log rejection.
- [ ] Resolve paired Lean memory and runner routing, with all kernel checks retained.
- [ ] Observe all required checks passing on both final PR heads.
- [ ] Then run complete independent devnet acceptance with mandatory local verification.

- [x] Reproduce the native x86/ARM RLPx recovery failures with a failing queued-reference regression.
- [x] Preserve the admission frequency and all crypto/timeout assertions while pacing backlog processing.
- [x] Run race regressions five times and actual SDK/RLPx recovery three times per transport on x86 and ARM.
- [x] Re-run complete suites and regenerate evidence for the peer backpressure change before final CI.
