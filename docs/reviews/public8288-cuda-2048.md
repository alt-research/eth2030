# Silver and public 8288 on three dedicated GPUs

**Passed on 18 December 2026.** Trial `cuda2048-a4` ran from Silver genesis at 19:07:34 to 20:15:50 China time, followed by finality checks. See the [measurements, commits and SHA-256 hashes](public8288-cuda-2048.json) and [deployment topology](public8288-cuda.md).

The [follow-up clock recovery run](public8288-silver-clock.md) repeats this test with automatic synchronization enabled and deliberate clock jumps.

## What ran

Two independent networks ran concurrently. The Silver network used three geth instances, an adapted Silver node, two stock Silver peers and one real VC controlling 192 new validators. The RTX 2080 Ti on host 80 served Silver v9. Silver used two-second slots and the existing signing protections. The dedicated guest ran with six virtual CPUs and 12 GiB of RAM.

The four-second P0 network used two eth2030 nodes, two Lighthouse nodes and their validators. EL2 admitted signed wrappers and EL1 received them over P2P. Two independent Builder sessions used LIV3 and PIP3 on P40 index 0 on host 16. P40 index 1 ran four concurrent streams against alternating v6 and v7 fixtures. Warm Metal builds independently verified the mixed CUDA responses on the client. Only the signed wrappers count toward the on-chain results.

## Silver results

* All 2,048 duties from 0 through 2047 produced six VC attestations and six claims at first read. All 12,288 voting positions appeared on the original head at duty plus two. Both stock peers logged successful proof verification and gossip import. The three-node ledger covers blocks 0 through 2049.
* All 8,192 aggregate headers and 12,247 payload attestations were published. PTC counts use distinct validator indices per slot because weighted selection may repeat a member. The first two epochs came from genesis state. The three APIs agreed on the remaining duties.
* Setup and fixture preparation took 918.790 ms before the timed preflight. The six-key probe took 140.381 ms including local verification. The node reported prover readiness 119 seconds before genesis. The first complete merge at genesis took 808.418 ms, also the maximum. Its budget was one second. The remote receipts cover 2,122 calls, including additional block merges. Maximum relay round trip was 245.965 ms and minimum margin to the client deadline was 160.328 ms.
* All three nodes agreed on each finalized epoch from 2 through 65. The first watch ended at 62. An overlapping watch reached epoch 65 at head slot 2144. A second canonical capture through checkpoint slot 2080 matched all 2,050 original rows, including the last two inclusion blocks.
* Snapshots at slots 35 and 2159 covered 1,344 signing records. The private checksums of all 4,224 pre-existing leaf files matched before and after the run. With the new validators the stopped guest retained 4,416 files. Each attempt kept its own chain, keys and signing history.

## Execution results

All 1,060 signed wrappers reached both ELs and finalized in 1,060 blocks with 16,960 signatures. The two Builders selected 768 and 292 blocks. Independent historical v6 verification matched the Engine proofs on both nodes. Finalized epochs 2 through 133 were consecutive. There were no nonce retries or redeliveries. The overlapping Silver window contained 1,024 submissions, selections and inclusion slots.

| Maximum consecutive interval | Full P0 run in ms | Silver window in ms |
| --- | ---: | ---: |
| Submission | 4009.982 | 4009.982 |
| Admission | 4024.131 | 4024.131 |
| Builder selection | 4762 | 4153 |
| Inclusion | 4000 | 4000 |
| EL1 acceptance | 4292 | 4292 |
| EL2 acceptance | 4269 | 4269 |

No interval reached 5,000 ms. The mixed workload completed 1,364 batches and 5,456 verified proofs. Maximum send interval across batches, individual streams and window edges was 3,017.652 ms. The slowest full batch took 1,101.338 ms. The measurements describe this topology. Shared GPU contention, arbitrary clock changes and higher offered load remain separate tests.

## Failures and operating constraints

1. The first attempt exhausted the remote deadline at genesis. The verifier probe now calls leanVM setup before timing. A public fixture can warm a retired worker on a new session without replaying a validator duty.
2. In the second attempt a 500 ms clock-offset threshold rejected fresh samples starting at slot 423. Blocks 425 through 428 lacked proofs. The relay now measures both endpoints per request, bounds the clock conversion by the sample round trip and charges measurement time to the original budget. Local monotonic deadlines and proof verification remain in force.
3. In the third attempt Lima corrected guest time by about 240 ms. Silver rejected slot 1044 as a future proposal and finality stopped at epoch 30. The fourth run temporarily stopped guest time synchronization and the Lima guest agent, used explicit SSH forwards and measured guest time separately. No admission or slashing check changed. The underlying response to a live guest clock step remains a portability limit.

Host 80 had 2.58 GiB free on the system volume. Clearing the Go build cache and moving six inactive Cargo build directories to the project volume freed about 7.18 GiB. The transfer was verified and the original paths retained as symlinks. The minimum sampled free space was 9.75 GiB. The system volume still shows 98% usage. Keep large builds on the project volume. All three user services remained active with zero restarts across 48 samples per host. They were left running. The temporary networks stopped after verification. Guest services were restored and the initially stopped VM was shut down.

## Replay

Use the private retained inputs and the audit commit in the measurements. The service ran upstream `9bcb4e2cc` with the opt-in harness at `040d5c32b`. Commit `40d7cb38a` integrates the separate tail check into the offline audit. The recorded EL build predates the CUDA harness changes. The intervening changes under pkg were confined to the Python harness and tests. SDK022, the legacy 8288 behavior, the P0 profile and defaults were unchanged.

```sh
python3 -B "$GPU_REPO/gpu/silver/cuda_audit.py" "$RUN" "$SILVER_LAB" "$EVIDENCE"
python3 -B pkg/devnet/public8288/check_soak.py "$EVIDENCE/p0" 1060 1797592054 1797596150
```

The public summary omits keys and raw signing state. The private inputs include relay receipts, the two ledger captures, both watches, the PTC roster, VC and node logs, checkpoint samples, signed transaction metadata and signer checksums. Local checks passed 29 Silver tests, 12 mixed workload tests, 14 P0 harness tests and the Go packages devnet/public8288 and research/public8288.
