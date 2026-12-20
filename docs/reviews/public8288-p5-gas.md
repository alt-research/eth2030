# P5 paired Builder gas and proof scheduling

20 December 2026 · [Measurements and digests](public8288-p5-gas.json) · [P4](public8288-p4-wait.md) · [P0 protocol](../designs/eip8288-public-p0.md)

## Scope

The two runs on EL commit `87419a2a` each finalized **8,192 independent signed transactions** with the same input file and fresh CL identities. All transactions reached the other node in less than eight seconds. Neither run had a missing proposal, a failed background pair, a proof fallback or a local publication at or above 500 ms. Both passed the original publication checks. The longer trials on intermediate commits each failed one publication check and remain in the evidence.

This is local policy on the explicit experimental P0 paired CUDA route. The [locked profile](../../pkg/research/public8288/profile.json), per-declaration gas charges, block validation, SDK022, legacy 8288, default fork selection and signing formats are unchanged. No proof is skipped for a small block. The real Silver load uses a separate two-second chain. It provides concurrent CL work and does not settle these 8288 transactions.

## Results on the final revision

| Metric | Both tenants pinned to two inputs | Automatic limits |
|---|---:|---:|
| Initial gas limit | 3,000,000 | 3,300,000 |
| Consecutive EL/Lighthouse slots | 412 | 412 |
| Consecutive finalized epochs | 2–52 | 2–52 |
| Proof-bearing payloads | 214 | 206 |
| Profitable payloads | 94 | 102 |
| Slots under the two-input ceiling | 412 | 75 |
| First payload with 64 users | 68 | 3 |
| Total proof bytes | 38,332,736 | 38,401,672 |
| Net bytes saved | 7,919,296 (17.122%) | 7,850,360 (16.973%) |
| Foreground aggregation p50 / p95 / max | 1.163 / 1.441 / 1.673 s | 1.264 / 2.122 / 2.641 s |
| Aggregation p95 excluding 53 exact reuses per run | 1.456 s | 2.216 s |
| Builder p95 / max | 1.465 / 1.696 s | 2.145 / 2.664 s |
| RPC send to peer envelope import p50 / p95 / max | 7.905 / 7.963 / 7.978 s | 3.968 / 7.937 / 7.978 s |
| Max local proposal delay | 36.103 ms | 31.465 ms |
| Max peer envelope import delay | 228 ms | 247 ms |

Savings use 5,646 raw signature bytes per distinct claim, or 46,252,032 bytes per trial. This excludes wrapper transport, headers, off-chain preparation and other transaction bytes. The automatic run saved 1,324,968 bytes across its constrained selections. Precomputation consumes real GPU time. Its per-tenant p95 was 2.715 s and 2.745 s respectively. The foreground numbers include exact reuse. The capped trial retried one definitive pre-admission rejection of group 275, with admission in 101 ms. The automatic trial had zero submission retries. The different gas limits, capacity settings, proposer order and fresh validators confound direct comparisons.

**Profitability is a stream property.** Deadline-driven singleton and pair payloads can still expand the signature bytes. In the capped trial, 53 payloads had 16 claims and 67 had 32. All 94 profitable payloads had 48 or 64. Gas growth is real in this harness. A nominal 3M start does not imply a constant 3M limit. Each trial checked the genesis and all 412 observed gas samples against the canonical chain.

## Review and implementation

* [Selection](../../pkg/core/dependency8288/public_economy.go) still reserves maximum execution gas before taking the optimistic refund. For a full inventory of three or four disjoint Mode 1 leaves it bounds the last reservation gap in both directions. If even the least expensive final reservation cannot fit, it checks that each half fits on a fresh gas budget. With a partial last leaf, it compares two projected proof costs against the cost of keeping a whole leaf available for local reuse. Due work wins. Duplicate, displaced, raw or state-gas inputs cannot grant the split exception.
* A reduced tenant may advance the first two complete origins when a split is unavoidable and the projected loss is at most one raw signature. The time reserve for ingress and peer import increased from 750 to 1,250 ms. Stale timestamps, the proposal deadline, active recovery, local verification and the actual block gas pool remain binding.
* [Preparation](../../pkg/core/dependency8288/public_pair.go) uses the existing v6 service and verified subtree cache. Up to two tenants can each use their warm primary for small waves. Each does at most two serial pair merges. A 64-user candidate can therefore use two verified proof inputs in the foreground. Larger inventories keep the original exclusive dual-lane scheduling and recovery priority. The proof input ceiling is rechecked after execution and compaction. No tenant exchanges private state or cached authorizations.
* The [pool](../../pkg/txpool/dependency8288.go) skips speculative waves that cannot fit even with optimistic next-block gas growth or already contain an aged remainder. The final revision reserves 200 ms of the four-second interval, leaving at most 3.8 s for preparation. A new pair still needs 1.7 s remaining. The first successful pair survives a failed second call. Parent cancellation and a foreground build can shorten this budget.
* The [harness](../../pkg/devnet/public8288/run.py) optionally separates BN/VC and EL/observer CPU sets and verifies each launched process. Both final runs pinned Lighthouse and VCs to cores 0, 1 and their SMT siblings 8, 9 on the EL host. The execution set was 2–5 and 10–13. This is process affinity within the test unit. It does not reserve the entire host. The independent verifier reuses only transactions reconstructed from the same ordered public keys. It recomputes the union and verifies every block proof and both commitments.

## Intermediate results and failure analysis

| Trial | Users | Result |
|---|---:|---|
| p5cap | 1,024 | Pilot excluded from mixed acceptance. Silver VC lacked its mnemonic file at the first startup. No signer directory was created. Logs retained, new keys generated and key-file checks added to the private launcher. |
| p5tight | 1,024 | At 3M, both tenants constrained, saved 32,072 bytes (0.555%). P4 lost 3.822% on this corpus. |
| p5room | 1,024 | At 3.3M a cold partner verifier used 1.88 s. A queued speculative attempt started with under 0.8 s left. Worker retirements, three foreground fallbacks and 112 over-target transactions followed. Maximum wait 19.930 s. |
| p5warm | 1,024 | After primary-lane isolation, 3.3M saved 1,128,184 bytes (19.514%) with no fallbacks. This also changed the code relative to p5tight. |
| p5reduced | 16,384 | Commit `c48b4839`. All finalized, 19.043% saved, max wait 8.327 s. Empty slot 381 had a local proposal delay of 501.160 ms. Strict check failed. |
| p5double | 32,768 | Commit `abb4f826`. All finalized through epoch 206, 19.758% saved, max wait 11.850 s. Empty slot 1181 had a local proposal delay of 596.878 ms. Strict check failed. |

“Empty” here describes a proposed block containing zero transactions. Both peers imported these blocks. On 10.1.1.80 the system journal's realtime minus monotonic offset increased 489.751 ms shortly before the first warning and 585.872 ms during the second. Independent two-second GPU telemetry gaps were 2.491 and 2.587 seconds. A discontinuity is consistent with both delays. CPU affinity alone did not prevent them. No clocks or publication thresholds were modified. A continuous run across an external clock step still needs qualification.

The 11.850 s wait was a separate case. Before slot 732 a 1,905,475 µs first pair left less than 1.7 s under the old 3.5 s budget. The proposal used 48 claims and the remaining 16 rolled to slot 733. A new speculative round raced foreground cancellation. This motivated the final budget and stale-tail changes. The final runs replayed the timing boundary in tests and exercised the updated path live. The 32,768-user trial was not rerun on the final commit.


## Concurrent Silver chain and retention

From genesis through slot 7,935 (4 h 24 min 32 s), 192 fresh validators delivered 47,616 of 47,616 committee positions on time, 31,744 aggregate headers and all 47,477 expected payload publications. Weighted PTC sampling can repeat a member, so the last count uses distinct duties per slot. Three nodes agreed on every finalized checkpoint from epoch 2 through 249. Their common ledger through slot 7,968 retained the previously checked prefix. The GPU path recorded 8,108 replies covering 8,624 trees and no reconnects. The slowest reply took 329.342 ms and the minimum measured margin was 102.280 ms.

The signing checks cover 1,344 guard records from slot 35 through the stopped snapshot at 8,106. All 7,680 prior leaf histories and 3,327 prior evidence files retained their digests. The archived manifest now covers 7,872 histories. Remote checks covered 96 new EL/CL files and 112 P4 files. The chain, launch data and signing histories remain in private storage. The three pre-existing GPU services remained active with zero restarts. The temporary test services and VM were stopped.

## Test configuration

* The coordinator used leanVM-gpu `020d0412c51e32bd374d0659f29e8b89d0728979` with the qualified v6 Revision 3 LIV3/PIP3 path on two Tesla P40s. The RTX 2080 Ti served Silver. The P13 benchmark is outside this profile. The 32,768-user input preparation produced 2,048 leaves across the two P40s (988 and 1,060). GPU preparation and selection used PRE3 and SEL3.
* For the final two cases use the same 512-group P3 signed corpus on fresh independent devnets. Set `S3_MODE1_GROUPS` to the signed corpus, `SILVER_8288_BATCHES=512`, `S3_FRESH_TEST_KEYS=1`, `S3_SCHEDULED=1`, `S3_ECONOMIC=1`, `S3_MODE1_WAVE=mixed`, `S3_PAIR_DIR` to the paired service directory, `S3_LOCAL_THREADS=2`, `S3_CL_CPUS=0,1,8,9` and `S3_CUDA_REVISION` to the revision above. Restrict the parent unit to CPUs 0–5 and 8–13. Use `S3_MIXED_GAS=3000000`, `S3_PAIR_LOW_CAPACITY=1,2` and `P3_GENESIS_LEAD=95` for the capped case. Use `S3_MIXED_GAS=3300000`, unset the capacity override and set `P3_GENESIS_LEAD=97` for the automatic case.
* Verification covered 11 Go packages, targeted race checks across seven packages, vet across eight packages and 84 Python tests. Repeated checks covered the second-pair time boundary, stale tails and partial recovery. Two live timeout exercises covered worker recovery. The linked JSON binds the captures to the tested code, executables, locked profile and evidence digests.
