# Public 8288 P2 Builder economics

20 December 2026 · [Capture summaries](public8288-p2-economics.json) · [P1 review](public8288-p1-scheduled.md) · [Locked P0 statement](../../pkg/research/public8288/profile.json)

## Activation and compatibility

This is optional Builder policy for the independent P0 genesis. It requires the existing experimental public configuration, persistent datadir, explicit LIV3 or PIP3, `--public8288.scheduled` and the additional `--public8288.economic` switch. Both scheduling switches default to off. The ordinary scheduled path remains available. There is no fork activation change, wire upgrade, SDK022 migration, signer reset, journal format change, Lighthouse patch or GPU service upgrade. P1's downgrade restriction still applies. Drain to 256 live transactions before using the unscheduled reader. The 4,096-user corpus is streamed in waves through the existing 1,024-transaction scheduled pool.

The policy uses the [P0 resolution of EIP-8141 and EIP-8288](../designs/eip8288-public-p0.md). It does not change claim resolution, per-occurrence gas, authorization, independent proof verification or mandatory inclusion processing. All test networks use new consensus keys. The paired experiments replay the same public transaction bytes on isolated networks. No additional signatures from those wallets are needed to replay the corpus.

## P1 review and decisions

* P1's time-only limit can admit five cold origins with 2.2 seconds left. In the initial P2 mixed trial at `5a594d0f` that was too optimistic. Repeated speculative work could also occupy the accelerator during the next request. All 1,024 receipts finalized, with 55 optional proof rebuilds. This trial fails the timing gate.
* A separate first-height issue appeared after expanding the funded account set to 4,096. At `ed067e94` the first empty block took 3,535,580 and 2,619,366 microseconds just to persist on the two ELs. The second height had no regular economic plan and a broadcast was late. The P2 runner now indexes the authenticated genesis trie during initialization and opens independent incremental views for proposal and import. It validates the root even on reopen. This shifts disk work into startup. History writes cannot move fork choice. At `6a46206f` first-height persistence on the other pair was 6,242 and 13,606 microseconds. These are individual measurements on the same host.
* A cached root may be too large for the block. At `789dc4a0` the planner also reserves each frame's execution and state budget before counting it and deducts the larger of intrinsic gas and the calldata floor from execution room. This is an optimistic upper bound for dependency traffic. Other transactions, EVM execution, byte budgets and nonce checks can still reduce actual inclusion. Fee order is retained within each original seal. The final Builder checks and prunes against the executed statement.
* Scheduling evaluates up to 64 ordered origins and 1,024 distinct claims. The estimator deduplicates record identifiers and reads views over verified seals. It counts one unit per proof input left after verified compaction and one per 16 unprepared direct records rounded up. Proof coverage counts claims already represented by proofs, including original Mode 1 leaves. Units reflect how much recursive work remains. A strict subset always needs a prune. An exact verified match costs an estimated 250 ms. Cold costs for one to five units are 1,250, 1,700, 2,080, 2,650 and 3,200 ms. The Builder still reserves 200 ms before the earlier of the payload time and caller deadline. The test lookahead is 2,650 ms for streaming and 2,200 ms for preloads.
* The objective is the largest positive saving among feasible prefixes. Each distinct claim contributes 5,646 detached signature bytes. Exact hits use measured proof length. Other candidates use a per-runner moving average of independently verified local Builder output in six width buckets. The initial byte estimates for up to 16, 32, 48, 64, 128 and larger counts are 170k, 183k, 193k, 210k, 217k and 224k. New samples have 25% weight after the first. The local wait exception allows losses after 12 seconds of payload time in the observed pool. Removal, an earlier timestamp or restart can reset age. This is a bounded batching preference, without a guarantee of inclusion under censorship or sustained overload.
* Trees start with a short merge so a reusable subtree can be verified early. For 64 leaves the fan-ins are 4, 16, 16, 16 and 16. P1 uses 16, 16, 16, 16 and 4. Both require five logical requests. After a non-genesis head the pool defers large speculative preparations during the first six seconds. A timed-out foreground proof limits subsequent selection to exact hits for eight seconds. Existing preemption, cancellation and independent validation remain in force.

## Cold comparison

Same 1,024 signed users, same 64 leaves and two complete measurements per configuration. Times are seconds. “First” is the first verified subtree call. P1 emits 256 claims there and P2 emits 64. Device throughput is computed from full preparation, including the recursive joins.

| Route | Local policy | First, mean | Full runs | Claims/s from mean | Root bytes |
|---|---|---:|---:|---:|---:|
| P40 A | P1 | 6.391 | 22.637 / 27.548 | 40.8 | 191,968 |
| P40 A | P2 short first | 2.512 | 27.161 / 26.974 | 37.8 | 207,416 |
| P40 B | P1 | 5.181 | 19.697 / 19.057 | 52.8 | 191,968 |
| P40 B | P2 short first | 2.051 | 18.917 / 18.668 | 54.5 | 207,416 |
| A + B | Two parallel lanes | — | 14.556 / 15.629 | 67.8 | 191,968 |

The single-device short merge improves time to a smaller reusable unit. Full preparation took 7.9% longer on A and 3.0% less time on B. The complete short-first root cost an additional 15,448 bytes. For each pass the independent verifier accepted the full result and the 40-claim prune, and rejected the prune against the full statement. The standalone B prune took 629 and 638 ms on P2. These are small samples and neither full cold tree fits a proposal window.

The two-route driver at `6727313a` splits the same 64 inputs into four 16-child tasks and joins their local artifacts on B. Both roots have the same SHA-256 as the single-card P1 control. Average time fell to 15.093 seconds, 22.1% below the faster single-card P1 mean. The second GPU is additional capacity. There is no claim of better per-GPU efficiency. The first driver attempt at `846444a6` incorrectly tried to put 256 distinct claims in a wire wrapper and was rejected. The limit remains 16 distinct dependencies and 256 transactions. Only local artifacts cross the two lanes in the corrected comparison. The single-card benchmark binary is from `61ab9db6`. Neither benchmark adds a second route to a live node.

The independent 4,096-wallet leaf run produced 256 GPU-verified input proofs. Median and p95 per 16 were 787 and 898 ms. Total measured leaf aggregation was 204.40 seconds. That work precedes replay and is excluded from the final-call metrics.

## Finalized measurements

All rows below passed the checks for their workload. Earlier rejected attempts are recorded separately. Each 4,096-user replay uses the same 4,096 transactions, so the two runs cannot be added to claim 8,192 independent users. The two matched runs share the same 1,024-user corpus and genesis time. They used different cards and fresh consensus keys.

| Capture | Policy and workload | Proof blocks / heights | Final epoch | Final call p95 / max, ms | Proof bytes | Saved |
|---|---|---:|---:|---:|---:|---:|
| controla | P1 two groups | 64 / 64 | 9 | 1462.9 / 1600.6 | 11,680,816 | -102.04% |
| controlb | P1 five groups | 26 / 26 | 4 | 1897.5 / 1990.0 | 5,031,120 | 12.98% |
| mixeda | P2 mixed 4,096 before gas estimate | 95 / 205 | 26 | 1879.3 / 2290.1 | 17,940,840 | 22.42% |
| repeatb | P2 mixed 4,096 with gas estimate | 95 / 205 | 26 | 1408.6 / 1665.4 | 17,945,688 | 22.40% |
| preloada | P2 preload 1,024 | 26 / 26 | 4 | 1206.4 / 1331.4 | 4,461,088 | 22.84% |
| densea | P2 five groups | 26 / 29 | 4 | 1906.8 / 2150.5 | 4,991,248 | 13.67% |
| matcheda | P2 matched 1,024 | 24 / 55 | 7 | 1892.0 / 1953.0 | 4,524,664 | 21.74% |
| matchedb | P1 matched 1,024 | 32 / 51 | 7 | 1769.9 / 1964.6 | 5,985,208 | -3.52% |

The latest 4,096-user replay, `repeatb`, finalized all 256 submitted groups. Its 95 proof blocks saved 5,180,328 bytes from a 23,126,016-byte detached baseline. Of these, 74 had positive savings and 21 aged batches incurred a loss. Eight used an exact original leaf and 87 used GPU recursion. Across 205 heights the Builder deferred a nonempty pool 90 times. Planning p95 was 371 microseconds. Final Builder time including verification peaked at 1,689 ms. Maximum local proposal delay was 37.5 ms and the last peer envelope import delay was bounded by 248 ms. The before-and-after long replays differ in hardware and proposer schedule. Their elapsed-time difference cannot be attributed to the gas estimator alone.

On the matched stream, P2 reduced final proof bytes by **24.40% relative to P1**, moving from 3.52% expansion to 21.74% savings against detached signatures. It took four more slots to finish (16 seconds) and the p95 call was slower. The policy deliberately trades some inclusion latency for fewer proofs. This effect depends on demand and gas limits. For example, the P1 two-group run expanded total bytes by 102.04%.

In `preloada`, both independent ELs prepared a verified root 63.228 and 57.610 seconds before genesis. The first 40-user selection required a real prune with 1,072,928 microseconds of aggregate work. It saved 55,056 bytes. The first estimate was 32,840 bytes and a later estimate was 54,992. Every proof block used one prepared input. Twenty-one original wrappers were split across finalized blocks. The last three users incurred a loss after aging. The dense, non-preloaded P2 run split 13 groups and used 29 slots for the same volume.

## Silver and retention

From slot zero through 1,535, all **9,216 of 9,216** Silver committee positions were present. The three-node ledger and CUDA receipt audit recorded 1,596 replies, 1,776 trees, zero reconnect slots, a 279.222 ms slowest reply and 125.945 ms minimum margin. The counts of aggregate headers and payload publications are separate counters. Zero missed positions refers specifically to the Silver inclusion audit. Lighthouse evidence covers finalized transactions, proposal slots, receipt and envelope checks. It does not assert that every BLS attestation propagated across a two-node network.


All three nodes agreed on consecutive finalized roots at epochs 2 through 49. The final 1,569-row snapshot agrees with every earlier captured prefix, including the original 1,057-row checkpoint. Ten live guard snapshots and one post-stop check cover 192 signers and 1,344 records, from slot 35 to 1,647. All checks passed. The original 7,104 signing files and 2,902 evidence files retain their digests. The new set brings the signing-file count to 7,296. The eight prior P1 EL/CL manifests (80 files) and all ten current capture manifests were rechecked remotely. Both validator SQLite histories for each new EL/CL capture passed integrity checks and were preserved. The temporary networks and relays were stopped. All three existing CUDA services remained active with zero restarts.

The EL executable under test for the completed P2 policy is from `789dc4a0`. The later commits through `6727313a` change the lab comparison driver and tests only. The Lighthouse fork remained at `c4c749484` and the deployed CUDA service at `9bcb4e2cc`. The full locked profile digest, per-run EL and Lighthouse executable hashes, genesis hashes, CPU runtime settings, report digests, signed-history counts and rejected-trial summaries are in the accompanying JSON.

## Local checks

The following checks passed from `pkg` on the final code. The Go tests cover 11 packages, including legacy PQ8288 and types. Six packages received targeted race checks. Python discovery ran 69 tests. A concurrent race run during CLI editing saw the new command before its implementation had been written and failed compilation. The final complete runs below supersede that attempt.

```sh
go test -p 2 ./core/types ./core/pq8288 ./core/chain ./core/block ./core/public8288 ./core/dependency8288 ./txpool ./node ./node/backend ./cmd/eth2030 ./devnet/public8288
go test -p 2 -race ./core/dependency8288 ./core/chain ./core/block ./node ./txpool ./devnet/public8288 -run 'Public|Economic|Schedule|P1|Sweep|Mode1|Journal|History|Restart'
go vet ./core/dependency8288 ./core/chain ./core/block ./node ./txpool ./cmd/eth2030 ./devnet/public8288
python3 -B -m unittest discover -s devnet/public8288
```

## Measurement boundaries

The RTX 2080 Ti handles real Silver VC traffic on a three-node, 192-validator, two-second-slot network. The two P40 cards handle separate devnet workloads with two ETH2030 ELs, two Lighthouse BNs and two real Lighthouse VCs each, four-second slots, eight slots per epoch and 32 fresh consensus validators. The chains run concurrently, with different CPU sets, genesis validators and histories. They do not share a consensus or finality domain. GPU work includes idle gaps between workloads. The EL group cadence is intentionally eight seconds per wave. This is not a five-second continuous-ingress test.

Only EL2 receives the submitted Mode 1 wrappers. EL1 must admit each original over p0dep/1. The observer checks each receipt, transaction index, execution hash, proof bytes from both retained envelopes, projected statement and commitments using an independent v6 verifier. The mixed/economic report also checks every finalized height from 1 through the last transaction, including empty payloads, disk-recorded parent links, the two Engine imports, local proposal below 500 ms and matching peer block and gossip envelope within the slot. It rejects optional rebuilds, deadline misses, delayed broadcasts and missing plans. In the 16-wallet-per-wrapper fixture an idle, zero-tree trace is allowed only for the same exact signed transaction set and identical leaf proof digest. Every recursive result needs an AGG3 trace without a CPU fallback. The two older P1 controls use the original consecutive proof-block checks.

**Bytes** compare the final proof field to 5,646 detached signature bytes per unique claim. They exclude frame data, P2P wrappers, transport, intermediate proofs, headers and gas. Gas charging remains per declaration. These byte savings do not measure fees, profit or total network bandwidth. **Time** measures the Builder's final proof call, including reuse and pruning. Builder totals include independent block checks. Leaf generation, speculative preparation and admission are separate. Percentiles use nearest rank. The `mixed` workload repeats 1, 4, 2, 3 groups every eight seconds at a 3M initial gas limit. The five-group workload starts at 2.06M and the two-group workload at 1.4M.

## Reproduction

Build `./cmd/eth2030` and `./devnet/public8288` from the Go module in `pkg`. Use only disposable consensus keys and the locked v6 package and CUDA routes. With a fresh signed user corpus, `workload groups-p2 PACKAGE SOCKET 4096` reads the public records on stdin and emits 256 verified leaves as JSON lines. The 256-leaf run starts from different keys than the P1 controls.

* For cold comparisons, feed exactly the same 64 leaf lines to `workload cold-p2 PACKAGE SOCKET` for each device and `workload cold-pair-p2 PACKAGE SOCKET_A SOCKET_B` for the pair. Order on each single device is P1, P2, P2, P1. Both start with a fresh local runner on each pass and a resident remote service. The timer starts after admission. The two-route driver uses an explicit lab-only pair, verifies all four 256-claim local artifacts again at the collector, then verifies the 1,024-claim root independently. No additional GPU route is configured in production nodes.
* For isolated Lighthouse tests, use [run.py](../../pkg/devnet/public8288/run.py) with the P1 signed Mode 1 setup, `S3_ECONOMIC=1` and `S3_MODE1_WAVE=mixed` for streaming. The preload test uses `S3_MODE1_WAVE=5`, `S3_MODE1_PRELOAD=1`, 64 groups and a 150-second genesis lead. The Python observer preserves all height records in each new capture. Run [finalized_report.py](../../pkg/devnet/public8288/finalized_report.py) with that directory after the two nodes stop. Capture summaries contain source, executable and evidence digests. Raw logs, public corpora, receipts, key material and signing databases stay outside git.
