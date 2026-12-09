# Independent ETH2030 proving integration

## Current local acceptance (user waived waiting for CI)

- [x] Clean only generated Lean data/caches; retain every verification job, source and expected root.
- [x] Qualify all 15 EL checks at ead38f37, including both genuine native architecture campaigns.
- [x] Record the paired full LeanVM hosted-runner disk failure without presenting it as passed.
- [x] Preserve the previous stopped network and verify its complete private snapshot.
- [x] Build the exact EL shipping image and run a fresh private native PQ genesis.
- [x] Pass fresh CPU baseline and multi-dependency workloads, both EL states and original SDK audits.
- [x] Activate and observe an external builder, finality and real PTC authentication.
- [x] Integrate GPU HTTP v4 on both ELs without replacing their local SDK verifiers.
- [x] Include a two-sender, 16-dependency incremental GPU aggregate with late input and exact pruning.
- [x] Send actual node-originated mode0 work through GPU HTTP v4 and independently audit canonical inclusion.
- [x] Include an exact mode1 proof while the GPU producer is down, rejecting corruption locally on both nodes.
- [x] Audit baseline and additional GPU/builder Dora materials against canonical EL/CL bytes.
- [x] Observe new node proving after the GPU gateway cold restart.
- [x] Cleanly stop and independently verify the complete fresh snapshot and exact empty-path restoration.
- [x] Restore both EL commands to CPU v3 with unchanged local verifier receipts.
- [ ] Resolve the observed CL recovery failure before qualifying old canonical data, new execution and advancing finality.
- [x] Publish exact acceptance results and remaining live IL/fault/performance limitations.

Recovery failed: both CLs reported head 62 before the clean stop; restored CL2
initialized at 56 while CL1 initialized at 62. CL2 subsequently built a competing
branch at 66/67. The stopped CL2 fork-choice export lacks the known slot 59/62
roots that are present in CL1's export. The post-restore canonical-history check
failed; no assertion was relaxed. All nine services were cleanly stopped again,
and the advanced signing histories/fences, original tree and snapshots are
retained. Do not reapply the older snapshot after signing has resumed.

The sections below retain the earlier checklist and its then-current CI gate as
history. The user's later instruction revokes waiting for CI before local tests;
it does not authorize merging with unresolved required checks.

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
