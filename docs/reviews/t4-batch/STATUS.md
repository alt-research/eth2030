# T4 batch proving and original-kernel PCS

## Scope

These are isolated experiments with four idle Tesla T4 devices on the same 32-vCPU host as the [previous recursion trial](../t4-recursion/STATUS.md). All builds ran under private targets. The service trial used four loopback Revision 3 coordinators, two LPW1 sessions per card and four Sidecars. The persistent network, signing keys and signing histories were not accessed. The RC3 release, v6 Guest, SDK022, legacy 8288 behavior, v7 worker and default service settings remain unchanged.

The EIP-8288 block validity and builder workflow sections require the final proof to cover the selected dependencies. This exercise uses the pinned RC3 representation and ordered claims, with no EIP or consensus changes. Each request starts with 4,096 signed records, dispatches 16 separate 256-record leaves and creates one root. The 256-record cap belongs to the pinned service profile. Child verification, signature checks, guest computation and output proof verification remain enabled. The [receipt](receipt.json) binds the GPU revisions and registries, individual measurements, work counts and proof digests.

## Four live service configurations

| Order | Configuration | First reply (s) | Warm leaf barrier (s) | Warm root (s) | Warm reply (s) | Warm range (s) |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1 | Separate contexts | 9.252 | 3.622 | 1.547 | 5.209 | 5.051 to 5.343 |
| 2 | Shared context and tables | 7.946 | 3.612 | 1.577 | 5.185 | 5.097 to 5.389 |
| 3 | Shared context only | 7.972 | 3.714 | 1.601 | 5.339 | 5.254 to 5.481 |
| 4 | Per-process tables | 9.386 | 3.845 | 1.613 | 5.450 | 5.376 to 5.655 |

Each run launched a new fleet. The first request includes first proof initialization. Service startup, transaction signing, internet latency and independent CPU verification are outside the reply timer. All runs use the same 300 ms second-lane delay inside the timer and choose the root from measured leaf latencies. Each warm column is an independent median over seven additional disjoint batches. A ninth P1 replay checks a known 207,416-byte proof and is excluded from timings. The eight signed sets are identical across configurations, for 32,768 distinct users in all. Every one of the 36 replies matched the historical RC3 reference by ordered input SHA-256, proof length and proof SHA-256, and passed independent verification. That reference supplies no timing samples.

Combining the changes reduced first-use latency by 1.306 s (14.1%) and warm median by 24 ms (0.46%). The shared variant won four of seven paired warm requests. This is insufficient evidence for a sustained throughput improvement. First-use leaf time dropped from 7.698 to 6.342 s. Sharing just the context gave 6.362 s. The observations suggest that avoiding repeated per-process initialization matters more than table generation on the first request. Each variant ran once. Card clocks, run order and power limits confound small differences. Median busy clocks ranged from 1,200 to 1,245 MHz for control and from 1,080 to 1,125 MHz for the combined run.

### What was reused

A private coordinator directory supplies one socket per device. The first worker serves one local LPW1 lane and a second lane through a proxy. The two synchronous lanes share one guest initialization, CPU pool, GPU context and loaded module. Each has its own CUDA stream, device pool, sequence numbers and CUDA tree counters. Only two fixed-size raw leaves may prove concurrently. The exclusive proof gate covers roots and other sizes. This experiment moves serialization into the worker and retains the paired allocator arena until exit. The native code is for this isolated worker only. A context owner failure affects both sessions. Recreate the entire private fleet with a fresh directory for a restart. Independent proxy replacement and sharing across tenants have not been qualified.

The optional device table cache keys on the entire twiddle basis, domain and rate. A table becomes visible to both streams only after completion. Entries remain immutable for the worker lifetime, bounded by 12 entries and 64 MiB of device allocation capacity per owning process. Misses still compute locally and concurrent first misses can build the same table. There is no caching of signatures, witness rows, Fiat-Shamir challenges, proofs or verified children. The donor's original Keccak and NTT kernels and block dimensions are retained.

For the 144 leaves and nine roots including P1, the shared run recorded 39 builds, 368 same-stream hits and 358 cross-stream hits out of 765 table lookups. The other cached run recorded 57 builds and 708 same-stream hits. With caching disabled the table counters are disabled. Every measured service configuration retained all 153 proof jobs and positive CUDA work per job. A separate smoke test swapped two distinct leaves between lanes and mixed valid and invalid requests. Both invalid requests were rejected with zero attributed GPU trees. Six valid responses verified independently, with identical proof bytes and stream-specific tree counts for each input across lanes.

## Original-kernel PCS experiment

A separate build of the previous root packing worker enables the larger extension split while keeping the donor launch geometry and kernels. All arms below run that exact binary with eight independent worker processes, the same root packing, a fixed root on card 3 and the P1 batch. The private Unix socket helper uses host staging. The owner retains transcript order and the lower cosets. The wider mode admits the additional extension of log domain 22 and rate parameter 5. This does not change the v6 log inverse rate of 2. Each arm has one excluded first use followed by three timed reproofs.

| Order | Helper | Warm leaf barrier (s) | Root Commit (ms) | Root PCS open (ms) | Root (s) | Reply (s) |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1 | None | 3.515 | 374.7 | 315.4 | 1.503 | 5.018 |
| 2 | Wide | 3.590 | 382.9 | 273.6 | 1.497 | 5.096 |
| 3 | Standard | 3.566 | 391.6 | 311.0 | 1.536 | 5.087 |
| 4 | Wide | 3.651 | 410.5 | 283.9 | 1.539 | 5.190 |
| 5 | None | 3.696 | 417.7 | 362.2 | 1.642 | 5.338 |

The order brackets the wide trials with local controls. Each wide arm had eight successful remote openings over four roots, 134,742,016 input bytes and zero recovered openings. Standard PCS had four openings and 8,388,608 bytes. Pooling the six warm roots per variant, the median moved from 1.556 to 1.512 s. The corresponding end-to-end medians were 5.145 and 5.152 s. The local base commitment remains a distinct cost. Phase medians use raw Rust intervals and need not sum to the wall-clock median.

## Combined fresh batches

These direct LPW1 requests combine the shared worker, original kernel shapes and both scheduling variants. They bypass coordinator and Sidecar transport and always merge on GPU 3. All arms use eight fresh batches followed by the same reference as the service. The timing starts before sending the signed records, including the second-lane hold when enabled. Each trial uses its own worker fleet. No precomputed leaf or tree is supplied.

| PCS helper | Second-lane delay | First reply (s) | Warm leaf barrier (s) | Warm root (s) | Warm reply (s) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Local | 300 ms | 7.685 | 3.779 | 1.618 | 5.409 |
| Wide | 300 ms | 7.519 | 3.741 | 1.554 | 5.261 |
| Wide | 0 ms | 7.578 | 3.868 | 1.567 | 5.440 |

Both wide runs returned 18 remote openings with 303,169,536 input bytes each and no recoveries. The auxiliary device performs an extra NTT encode for each successful upper commitment. Replay of all per-lane logs confirmed exactly 18 additional encodes on GPU 2 in each wide run and none on the other devices. All 27 combined requests were CPU verified. The proof and input hashes matched the signed controls. These three runs used different process lifetimes in one fixed run order, so the 148 ms local-to-wide difference at 300 ms is indicative. The same measurement needs replication on the full service before deploying cross-card work.

## Decision and remaining work

Keep the release unchanged. The best evidence for a useful change is the smaller first-use cost of one context per card. The measurements support retaining the 300 ms hold as a control in future trials. Table reuse alone did not translate into a reliable warm speedup. The limited PCS benefit does not resolve the leaf throughput problem.

The fastest service leaf barrier took 3.504 s, before any root processing. The combined-context service proved about 1,134 signatures per second in its median leaf stage. With its observed 1.577 s root and the existing barrier, a two-second reply would require over 9,600 signatures per second during leaf processing. Even optimistic perfect lane utilization at unchanged per-call costs would be insufficient. Summing the sixteen observed leaf call durations and dividing by eight gives a median 3.116 s of work per lane in that configuration. That is a scheduling estimate, not a hardware lower bound. The next performance investigation should measure changes to the dominant leaf kernel work per signature, especially Keccak reduction, with the same CPU verifier and input order.

The worker is experimental and shares a failure domain across both local sessions. A production design would need independent admission accounting and paired restart supervision. No changes were made to the deployment manifests or operator hosts.

## Reproduction

Use the same isolated host, RC3 public corpus, control report, pinned CPU verifier, v7 installation and offset adapter as the [pipeline trial](../t4-pipeline/STATUS.md). Keep all temporary keys, captures, qualification records and output directories separate from any deployed chain. Use clean checkouts with unqualified v6 targets. The commands below assume the CUDA toolchain and pinned sources are already present.

| Checkout | GPU commit | Private build |
| --- | --- | --- |
| WIDE | `53127f46e8370f1b30b6af42593c23af363b3579` | `python3 -B gpu/protocols/t4_recursion.py --original-tiles` |
| DUAL | `ad7101d5a29875c8197c026ae39bc7c9883cb07b` | `python3 -B gpu/protocols/t4_batch.py` |

The two registry hashes are experimental checks in `t4_batch.py` and do not update the RC3 policy. Compare the CUDA profiles against CPU on each device before timing. Each card needs its own output directory for concurrent qualification. The runs used the same v6 guest and original F128 donor with the repository's existing v6 policy adaptations.

```sh
export LEANVM_V6_CUDA_POLICY=1
for card in 0 1 2 3
do
  CUDA_VISIBLE_DEVICES=$card T4_PRECHECK=2 T4_PACK_ROOT=1 RAYON_NUM_THREADS=4 \
    LEANVM_V6_CHILD_CHECKS=8 python3 -B gpu/protocols/check.py \
    --backend cuda --profiles 6 7 --compare-cpu
  sha256sum target/protocols-v6-policy/cuda-qualified.json
done
```

Run the next commands from the eth2030 `pkg/devnet/public8288` folder. Use a fresh output path for every run. The private lab requires exclusive use of the cards. The input variables denote paths to the lab, checkouts, offset adapter, corpus and the previous 9-request RC3 control. The timing helper validates the control file SHA-256, GPU identities and input order.

```sh
export RAYON_NUM_THREADS=3
for mode in control shared paired tables
do
  python3 -B t4_matrix.py "$LAB" "$OUT/$mode.json" --layout el --resident \
    --candidate shared --checks 16 --threads 0 --lanes 2 --rounds 9 --sizes 4096 \
    --rc3-corpus "$CORPUS" --pipeline-worker "$DUAL" --offset-client "$OFFSET_CLIENT" \
    --pack-root --batch "$mode"
  python3 -B t4_fresh.py "$CONTROL" "$OUT/$mode.json"
done
```

The original-kernel PCS test uses the WIDE target. Omit both peer switches for local execution and omit only `--wide-pcs` for the standard split. The combined experiment uses DUAL. Use the indicated registry digest from the receipt for each checkout.

```sh
T4_PRECHECK=2 python3 -B t4_timeline.py "$LAB" "$WIDE/target" "$OUT/fixed.json" \
  --registry "$WIDE_REGISTRY" --rounds 4 --checks 16 --pack-root --offset-ms 300 \
  --peer PCS --wide-pcs
python3 -B t4_intervals.py "$OUT/fixed.json"
python3 -B t4_timeline.py "$LAB" "$DUAL/target" "$OUT/combined.json" \
  --registry "$DUAL_REGISTRY" --rounds 9 --checks 16 --pack-root --offset-ms 300 \
  --fresh-pairs "$CORPUS" "$CONTROL" --peer PCS --wide-pcs
```

The paired run disables per-process phase intervals because two streams can overlap in one process. Its worker logs independently count table hits, launches and peer work. Use the separate regression script from GPU commit `b04b9537f` with the DUAL target for lane swapping and rejection tests. Local validation passed 208 public8288 tests, 24 GPU protocol and adapter tests and 28 service profile tests.

The cached worker also passed the serial and parallel child verification regression and rejected all 24 invalid raw batches across precheck widths. The six valid responses around those failures matched and passed independent verification. All four GPUs reported zero utilization and zero allocated MiB after the tests.
