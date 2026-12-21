# Public 8288 P3 paired preparation

20 December 2026 · [Capture summaries](public8288-p3-paired.json) · [P2 measurements](public8288-p2-economics.md) · [P0 statement](../designs/eip8288-public-p0.md)

## Scope

Only the independent experimental P0 genesis can opt in. Keep the P2 CUDA, package, persistence, generation, region, session, scheduled and economic settings. Supply both `--public8288.pair-socket` and `--public8288.pair-dir`. The first names a second absolute Unix socket. The second names an existing absolute directory shared by the cooperating EL processes on the same host. Socket aliases detected at startup are rejected. Operators must map distinct sockets to separate physical GPU routes. Distinct paths alone cannot prove physical isolation. The harness uses `S3_PAIR_DIR` and the matching `pair1.sock` and `pair2.sock` beside the two primary sockets.

Removing both options while keeping the other economic settings restores P2. The P1 pool downgrade limit of 256 live transactions still applies before returning to an unscheduled reader. The P0 EIP-8141 and EIP-8288 interpretation, Mode 1 wire bounds, legacy 8288, SDK022, chain activation, default flags, signer databases and journals are unchanged. No changes to Lighthouse or the deployed prover were required.

## Review findings and decisions

* **P2 cold work.** The P2 short initial merge improved time to a small result. Its complete single-GPU average was 18.79 s on the faster card and 27.07 s on the other. Its two-route experiment only ran in the workload driver. P3 runs inside the EL preparer. A full cold inventory consists of 64 independently admitted proofs of 16 claims. Two serial lanes process alternating groups of 16 proofs in parallel. A final four-child join yields a verified 1,024-claim artifact. These intermediate artifacts never become oversized wire wrappers. Proof-only calls use the existing Revision 3 AGG3 operation. The partner independently verifies the output and the primary verifies it again for the expected claim set. Only verified nodes enter the bounded in-memory tree. Reorg and pruning still require exact output verification.
* **Contention.** A single host-local kernel lease bounds cooperating tenants to one background tree at a time. There is no distributed exclusion, FIFO guarantee or cross-tenant proof cache. Lease wait and execution share a 75 s deadline. Each call has at most 15 s. The control protects speculative capacity and can increase the second tenant's wait. A local foreground build cancels its own speculation and uses the primary route directly. The host lease never guards imports, admission or final calls. Already dispatched remote work may finish after cancellation. Existing service scheduling still arbitrates requests from other hosts.
* **Recovery.** Drain both lanes on a transport fault, retain completed children and reassign only missing work to the surviving lane. A lost join can be retried on the other lane. A rejected proof never triggers a redirect. A failed lane cools down for 30 s. When both routes go offline the original wake could be lost indefinitely. P3 schedules one delayed snapshot after a recoverable failure even without new submissions. Fresh admissions can wake it earlier. The retry uses current pool ownership. Process death releases the lease. In-memory age and trees are disposable. Journal replay admits inputs again and starts a fresh local clock.
* **Waiting.** P2 used a 12 s exception based on observed payload timestamps. P3 records monotonic time on successful atomic admission and promotes eligible origins at eight seconds. Duplicate admission cannot refresh age. Removal clears it. The estimator prefers feasible prefixes covering more due transactions. Only a prefix containing due work can take an estimated byte loss. The normal gas, nonce, deadline, execution and final proof checks retain priority. This is a cap on voluntary economic deferral when a feasible prefix exists. Congestion, unavailable routes and block capacity still affect inclusion.
* **Workload.** Genesis bursts settle for 1.2 s with a 15 s cap. Regular bursts retain the 350 ms quiet period and four-second cap. The six-second post-head speculative delay protects moving chains. Cold dual-lane preparation is exercised during preload. The steady mixed waves exercise the foreground Builder and age policy, with at most five cold units per candidate. They do not establish that full cold trees can be made inside a proposal window.

## Failure analysis

* The first P3 matched stream collided with a still-finalizing chain. Its ELs could not bind their RPC ports and readiness queries reached older nodes. Both new signing databases contained zero signed blocks and zero signed attestations. The harness now checks listener availability and child liveness, compares both EL genesis hashes and matches both beacon API genesis times and validator roots to the first 40 bytes of the local Gloas BeaconState before starting either VC. The captured stale identity fails the new check. This run is excluded from the comparison.
* **Foreground timeout loop.** In the first 8,192-user run at `f23146b2`, all receipts finalized but the strict timing check failed. Nine four-second payloads fell back to a parent-based rebuild between 11:56:32 and 11:58:32 UTC+8. The EL1 AGG3 deadline and the P40 A service's profile 6 worker retirement aligned in the same second for all nine events. The service process itself did not restart. The service drops its worker after a timed-out exchange. The original eight-second cooldown did not give the next request a longer execution deadline. Its next cold attempt hit the same budget. One out-of-band 16-record LIV3 call took 4.098 s remotely, longer than the approximately 2.4 s selection window. No further rebuild occurred after that manual intervention. This demonstrates a recovery problem. The trigger of the first latency spike remains unproven.
* **Controlled correction.** At `943f0e4f`, a paired proof-only call with multiple origins that uses at least five sixths of its remaining time and at least 1.7 s caps the next 90 s of planning at two work units. A deadline miss also triggers the cap. One lease-protected recovery job gets up to 15 s outside the payload deadline. It uses two immutable admitted proofs, skips the result cache, verifies locally and discards its output. Planning defers optional dependency work while this job is active. A busy lease skips the probe. A 30 s rate limit applies after it ends. Shutdown cancels and joins the job. There is no direct retry of a rejected result. P2 and unpaired clients retain their original behavior.
* **Independent fault test.** The live test accepted but did not answer the first Unix connection. It replaced only its own temporary socket with a link to the real CUDA endpoint. The one-second request returned no proof. The recovery AGG3 took 1.118 s and the subsequent final AGG3 took 0.965 s. Both executed three trees, with zero raw uploads and no local hit. An independent verifier accepted the final proof. The physical GPU was warm during this transport test. This test did not induce a fresh worker retirement.

## Long replay

Both long trials used the same 8,192 signed public transactions and 512 real input proofs. They have fresh independent consensus histories. The leaf generation pass was outside the foreground timings. Its p50, p95 and maximum were 801, 897 and 1,777 ms per 16-user group. The sum was 413.58 s. The submission pattern repeats 1, 4, 2 and 3 groups at eight-second intervals. The last RPC arrived 1,640 s after genesis. The P0 pool remains limited to 1,024 active transactions.

| Measure | First long trial, rejected | Adaptive rerun |
|---|---:|---:|
| Finalized transactions | 8,192 | 8,192 |
| Final epoch | 52 | 52 |
| Proof blocks | 188 | 183 |
| Optional rebuilds | 9 | 0 |
| Detached signature bytes | 46,252,032 | 46,252,032 |
| Proof bytes | 35,600,880 | 34,847,168 |
| RPC send to peer import p95 | 19.904 s | 11.964 s |
| RPC send to peer import maximum | 35.809 s | 15.914 s |
| Transactions over 12 s | 592 | 32 |

The rerun covered heights 1 through 413 including 230 payloads without proof transactions. The strict report checks consecutive parents, producer, both Engine imports, peer wrapper admission, canonical receipts, local proposal and matching peer gossip envelope for the entire interval. The 182 cross-group proof blocks used proof-only AGG3. One block reused an independently verified leaf. Aggregation p50, p95 and maximum on the 182 were 1,263, 1,586 and 2,050 ms. Builder p95 and maximum were 1,609 and 2,073 ms. The maximum local publication delay was 44.6 ms and the maximum peer envelope import delay was 248 ms. There was no optional fallback in this rerun.

All 147 blocks with 48 claims saved bytes. The 35 blocks with 32 claims and one with 16 lost bytes under the age exception. Net saving was 11,404,864 bytes (24.658%) against detached signatures alone. This excludes wrapper transmission, proof-generation cost, execution overhead and other block bytes. A positive total does not imply a saving on every block.

Age promotion covered 2,624 transactions. The reduced limit applied in 19 planning decisions. In slots 178 and 190 the last 16 users from each of groups 218 and 234 waited over 12 seconds. In the preceding slots the limited route had already selected 32 due users. This is the measured cost of preserving deadline headroom under a burst. The send-to-peer measurement includes submission, local batching, slot alignment and actual peer envelope import. It excludes prior input-proof generation and subsequent finality. Preload measurements separately report elapsed time from genesis. The eight-second priority threshold applies only to the local planning decision.

## Matched stream and cold work

The matched mixed streams used the same 1,024 signed transactions, both P40 routes, a 3,000,000 gas limit, identical cadence and a 2,650 ms lookahead. They were sequential, with different fresh validator sets and potentially different proposer order. The measurements include the effects of the live machines and their services.

| Policy | Proof blocks / heights | Saved bytes | Saving | Final aggregation p95 | Send to peer p95 / max | Users over 12 s |
|---|---:|---:|---:|---:|---:|---:|
| P2 | 25 / 55 | 1,102,992 | 19.08% | 2,021 ms | 19.930 / 23.905 s | 128 |
| P3 | 23 / 53 | 1,409,560 | 24.38% | 1,535 ms | 11.949 / 11.963 s | 0 |

Both reached epoch 7. P3 promoted 320 users under the age policy. Four P3 proof blocks took a loss. This is a small matched sample. The longer run above is the more useful tail measurement.

The cold tests used 64 groups submitted before genesis, a 2,060,000 gas limit and a 2,200 ms lookahead. Each peer prepared its **own** root. Times below are in seconds. Work is measured after the host lease is acquired. Lease wait is separate. Both lanes are serial within a process and a join depends on all four children. Overlap comes from the two lanes' measured call intervals, including transport and verification.

| Capture | EL1 work | EL2 work | Waiting peer | Outcome |
|---|---:|---:|---:|---|
| Initial paired | 14.831 | 16.861 | EL1, 16.186 | Five verified calls per peer |
| Partner absent | 27.363 | 28.000 | EL1, 27.412 | Each repaired two missing children on A |
| Both unavailable, A restored | 27.417 | 28.126 | EL1, 26.257 | One new snapshot per peer after 31.2 s without another admission |
| Adaptive paired | 12.624 | 14.290 | EL1, 13.664 | Five verified calls per peer |

The adaptive average was 13.457 s, or 76.1 claims/s during preparation. It was 28.4% below the faster P2 single-card mean from the [earlier isolated driver](public8288-p2-economics.md). This comparison uses an extra GPU and different runs. The two independent peer roots duplicate work for the same transaction set. End-to-end user throughput cannot be inferred from the cold compute rate. The root is a local artifact. The final block still needs a gas-constrained proof for the actual executed transactions.

The final cold calls overlapped for 10.066 s and 9.373 s on EL1 and EL2 respectively. GPU samples at 250 ms intervals showed nonzero activity on both P40s in three paired observations. Utilization samples cannot attribute a kernel to a specific proof. The call logs bind the work to the submitted proofs. The final preload took 26 proof blocks to clear the gas-constrained pool. The last peer import was 104.138 s after genesis. All four preload chains finalized through epoch 4.

## Silver and retention

The three Silver peers and a real VC with 192 validators ran continuously through all nine trials. The first two watchers each saw six startup errors before their first good sample 46 s **before** genesis. There were no further polling errors. The independent 2,048-slot close and the extended 3,072-slot close agreed across their common roots and finality windows. The Silver audit used the local GPU repository at `3fd2bc6e7`. It checked all six committee positions per slot from genesis, paired GPU receipts with the replicated ledger and checked real VC duty timing. It found **18,432 of 18,432** positions on time, 3,144 CUDA replies, 3,360 trees and zero reconnect slots. The slowest CUDA response took 285.234 ms. The smallest measured margin was 103.924 ms. All three peers agreed through 96 consecutive finalized epochs, 2 through 97. After epoch 97, a fresh ledger read through slot 3,104 matched all 3,074 rows of the inclusion window.

All 192 new signing histories used the separate 8,192-leaf range. The earlier 7,296 leaf files and 3,001 evidence files matched their original digests. The final two preference snapshots both recorded slot 3,183. A separate comparison of the full 1,344 signer records between those snapshots showed 87 advances and no regression. The prior distinct-slot snapshot also passed the regular transition check against shutdown. The archived total was 7,488 leaf files. Remote verification covered 107 retained P2 files and 99 P3 files across nine runs, including both failed trials. The P3 signing databases were preserved and checked using read-only SQLite copies. Neither the raw databases nor credentials are included in the summaries.

## Reproduction and evidence boundaries

* Keep the P0 profile locked. Generate a fresh public signed corpus with [users.py](../../pkg/devnet/public8288/users.py) and verify leaf groups with the P2 workload driver. The 8,192-user limit applies only to streamed workload input. Replay those groups with [run.py](../../pkg/devnet/public8288/run.py) using two independent ELs, two Lighthouse BNs and two VCs with 32 fresh validators per chain. Use `S3_SCHEDULED=1`, `S3_ECONOMIC=1`, `S3_MODE1_WAVE=mixed`, the paired directory and the existing fresh-key CUDA setup. Cold trials use 64 groups, wave 5, preload enabled and at least 150 s of genesis lead. Use [finalized_report.py](../../pkg/devnet/public8288/finalized_report.py) on the closed capture. The [paired checks](../../pkg/devnet/public8288/paired_report.py) reject missing CUDA work, invalid wait exceptions and overlapping host leases.
* EL1 used P40 A as primary and B as partner. EL2 reversed them. The one-route trials deliberately restored only A. The two EL peers share a host lease. The 4 s Lighthouse networks ran concurrently with a **separate** Silver 2 s network using the RTX 2080 Ti. This tests simultaneous load on three devices. Single-chain integration and sustained single-device saturation remain untested here.
* The capture field `setup.service` and its binary digests identify the pinned `9bcb4e2cc` harness bundle. The actual local Unix aliases went to the `f24687517` fleet. The deployed profile service executable differs. The checked v6 prover, sidecar and CUDA qualification digest agree with the harness. The separate `deployed` object records the observed service and worker hashes. Systemd service start times precede these runs. Service restart counts do not count individual child worker retirements.
* Tests include eleven Go packages, seven packages with targeted race checks, vet, 74 Python tests and a process-kill lease test. Run `TestPublicPairLiveRecovery` with absolute `P3_RECOVERY_GROUPS`, `P3_RECOVERY_PACKAGE` and `P3_RECOVERY_SOCKET` on an isolated CUDA route. All raw corpora, credentials, logs, chain directories, signing state and evidence manifests remain out of git.
