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
