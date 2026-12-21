# Private native devnet and independent GPU prover acceptance

The independent prover path passed fresh live execution, but **complete devnet
acceptance failed at retained CL recovery**. No test was skipped, expected root
changed, local verifier replaced or PR merged. The user explicitly waived waiting
for CI and limited Lean cleanup to generated data/caches; all validation jobs and
tracked proof sources remain enabled. The
[public result manifest](local-native-gpu-acceptance.json) records exact source,
image, worker, block and evidence hashes. Private snapshots, tokens, keys and
complete used signing histories remain local.

## Deployment and CI boundaries

The fresh independent network used EL ead38f37, CL a959681b and Dora 85ab9f5c,
the existing private SDK022 genesis profile, proof protocol 5 and unchanged
mandatory local verifier IPC 3. Both ELs temporarily used GPU HTTP v4 on the
RTX 2080 Ti host, then returned to the normal CPU HTTP v3 route. The immutable ARM
verifier and external CUDA prover have different executable hashes, recorded in
the manifest. No validator, builder or wallet signing secret moved to the GPU
service.

All 15 EL checks passed at the shipping commit, including both native architecture
jobs. The paired GPU full LeanSPHINCS and axiom checks passed, while full LeanVM
ended after approximately three hours with hosted-runner disk exhaustion. The
failed run is retained and is not a mathematical pass or a diagnosed proof
failure. No CI wait or retry was used as a prerequisite for this campaign.

Local ignored Lean generation/cache paths were empty after scoped cleanup. The
complete 222-entry GitHub cache inventory contained no `lake-*` entries, and the
owned remote task tree had no `.lake` directories. No unrelated caches, tracked
proofs, jobs, failed runs or historical qualification reports were deleted. Data
on the terminated disposable hosted runner was no longer accessible; no reclaimed
disk capacity is claimed for that runner.

## Live checks that passed

- Fresh CPU baseline: 11 positive cases and 11 rejection controls, including
  PROOF/HASCLAIM, keyed and single-use nonces, ASSERT, recent roots and their
  composition. All 3 multi-dependency cases passed, including mixed inline PROOF
  and mode5. Both ELs confirmed actual receipts and state; original SDK, header,
  MPT and native proposer authentication checks passed.
- Sixteen genuine signature claims produced two confirmed CUDA trees. The
  original ARM SDK verified exact claims and independent header binding; changed
  statements and corrupt proofs failed. A subsequent incremental job reused the
  child, retained 15 old claims, added one late signature and pruned one old claim.
- Two different senders carried 16 mode5 dependencies in one canonical wrapper;
  one transaction also retained inline mode3 PROOF. Both keyed domains consumed
  their sequence exactly once, scalar nonces stayed unchanged and both recipients
  received their actual transfers. These are two admitted transactions, not 16
  same-sender pending transactions. The earlier same-sender 16-transaction wrapper
  correctly hit EIP-8250's retained one-pending-Frame-per-sender policy; that guard
  was not removed.
- A new mode0 transaction caused an actual node-to-HTTP v4 proving request and
  became canonical on both ELs. After terminating the GPU service, both nodes
  still rejected corrupt mode1 proof material and included a precomputed exact
  mode1 proof using mandatory local verification. A genuinely cold service
  restart then completed another new node-originated mode0 job and inclusion.
- Native PTC auditing verified original XMSS signatures and modified-message,
  leaf and signature rejection. Repeated committee positions do not represent
  distinct signing validators. The external builder was activated through actual
  finalized registration and selected at slot 48. Both CLs advanced finality to
  epoch 5 before the recovery rehearsal.
- Dora matched 14 baseline blocks and 3 additional GPU/builder blocks, including
  original proof/wire/envelope downloads, transaction identities, claim unions,
  header commitments and authentication facts. The registered-surface sweep
  found no transport, invalid-JSON or template errors. Its non-200 responses are
  preserved: missing validator lookup parameters, malformed pagination, disabled
  submission/summary pages, absent blob/proof fixtures and unconfigured arrival
  data. The validator APIs passed with real `indices=0,1` parameters. Not every
  registered route is claimed to be a successful data surface. The normal CPU
  aggregator panel was not relabelled as the independent GPU service.

## Recovery failure and retained evidence

Before stopping, both ELs agreed on 61 independently checked headers and 22 complete
receipts each, and both CLs reported nonoptimistic head 62 and finalized epoch 5.
All nine services stopped cleanly. A complete 4,763-entry snapshot was independently
verified, the original tree was preserved and restoration into the original empty
path matched every file, permission and link.

Runtime restoration did not preserve the observed CL heads: CL1 initialized at 62,
CL2 at 56. CL2 subsequently produced a competing 66/67 branch while CL1 remained
at 62. The unchanged post-restore historical-canonical check failed because EL2
did not expose all prior heights. It did not proceed to a passing new execution
or finality result. No expected value was adjusted to accept the new fork.

The supported database inspector was run against separate copies of the stopped
CL databases. The exported, decompressed CL2 fork-choice record lacks the known
native block roots at 59 and 62 that CL1's record contains. Both clients had
reported head 62 immediately before shutdown. This localizes the investigation
to shutdown/persisted fork-choice completeness and subsequent recovery; it does
not yet prove the exact cause. The recovered bytes were not patched.

The network was cleanly stopped again. All 17 independent fences are present and
no counter is below the original snapshot. Eleven fences advanced after restart;
their high-water values and complete used histories are preserved. The old
snapshot must not be reapplied to the now-advanced signers. The original preserved
tree and complete snapshot remain separate local evidence. The temporary GPU
gateway, worker and monitor exited; the observed device returned to 0% utilization,
17 MiB memory and no compute processes.

## Next acceptance work

1. Reproduce the CL persistence loss with a regression that checks the full
   persisted fork-choice inventory and head before/after an actual clean stop.
   Preserve native IL verdicts, parent payload choice and every existing schema.
2. Fix the cause in a separate CL iteration, verify its build and tests, then
   repeat complete runtime recovery with current histories and monotonic fences.
   Re-run historical canonical receipts/materials, new execution and newly
   advancing finality; exact file-copy success is insufficient.
3. Complete live authenticated IL omission/EMPTY, genuine cold package-fetch and
   builder fault/recovery campaigns. Their earlier unit tests and positive traffic
   do not close these live gates.

The raw 16-claim service job took approximately 0.265 s and the incremental job 0.291 s
on this 2080 Ti/CUDA 12.5.82 deployment. These exclude complete inclusion latency.
The 200 ms GPU observations peaked at 8% utilization and 1,266 MiB device memory;
this small campaign does not establish saturation. The raw aggregate was 163,456
bytes versus 123,840 bytes for 16 raw signatures, so no bandwidth saving at this
batch size is claimed. Small node jobs can use the SDK's CPU fast path even with
a CUDA-enabled gateway. A 60-second functional slot establishes no mainnet deadline
or throughput result. Physical Tesla T4, WAN performance, streaming uploads and
concurrent leaf scheduling remain unqualified or unimplemented as specified by
the existing service guide.
