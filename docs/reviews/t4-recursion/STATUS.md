# Four T4 recursion and kernel review

## Decision

Keep the RC3 release unchanged. None of the 40 fresh requests across five service runs finished within two seconds. The fastest end-to-end reply was 5.144 s. Even the shortest leaf barrier took 3.581 s. Optimizing only recursive work cannot close the gap on this workload. The new workers and all measurements belong to the isolated EL lab. The persistent network, production service, SDK022, original 8288 behavior, signing history and version lock were untouched.

See the [measurement receipt](receipt.json) for service samples, proof and input fingerprints, builds, GPU telemetry, phase timings and peer counters. The [previous pipeline trial](../t4-pipeline/STATUS.md) describes the client offset and CPU prechecks.

## Whole-service experiment

Each fresh fleet used four loopback Revision 3 coordinators and four Sidecars with eight live sessions. The four Tesla T4 cards shared 16 physical cores and 32 logical CPUs. Each run began with the same 32,768 signed RC3 users split into eight disjoint requests. Every request built 16 new leaves of 256 signatures and one recursive proof. Positive CUDA work counters were mandatory. The ninth batch was the P1 reference and was excluded from all performance summaries. The same users appeared again across variants. There were eight distinct fresh user sets in total.

| Run order | Worker | First use (s) | Warm leaf barrier (s) | Warm root (s) | Warm reply (s) |
| --- | --- | ---: | ---: | ---: | ---: |
| 1 | Previous offset baseline | 9.350 | 3.722 | 1.628 | 5.379 |
| 2 | Root packing | 9.389 | 3.754 | 1.607 | 5.391 |
| 3 | Root packing | 9.467 | 3.879 | 1.631 | 5.531 |
| 4 | Previous offset baseline | 9.301 | 3.915 | 1.647 | 5.549 |
| 5 | Root packing plus alternate tiles | 9.203 | 3.807 | 1.601 | 5.400 |

All warm columns are separate medians of trials 1 to 7. Timing starts at signed record dispatch and includes the 300 ms second-lane delay, leaf and child checks, scheduling, proof construction and reply. It excludes fleet startup, signing, WAN traffic, inclusion and the independent CPU verification after each reply. Root selection used mean measured leaf latency. Every response matched the prior RC3 control by input hash, proof hash and byte count, including the ninth reference. Prior control timings were excluded. Root packing and baseline warm medians pooled across the first four runs were 5.491 s and 5.504 s respectively. The difference is smaller than run-to-run drift. The fifth run was unpaired. All service trials left peer sockets disabled. Cross-card experiments below used direct LPW1 workers.

## Kernel design

The private adapter applies to the pinned two-limb CUDA donor. It preserves the v6 Guest, transcript, statement ordering, child checks, proof verification and log inverse rate 2. The root flag is scoped to a child-only proof. Only its lane-major witness is eligible for forced packing. Leaf uploads retain the automatic policy.

The alternate build changes the Keccak skip tile from 320 threads and six groups to 224 threads and five groups. A tile starting at mixed point 64 spans at most 288 of the 325 available positions. The NTT6 launcher already requires the entire codeword to fit a 32-bit element index. The alternate kernel uses this bound for address arithmetic, specializes division for width 32 and keeps field values at their original width. The SM75 build targets four 256-thread blocks for NTT6. Resource bounds alone do not establish higher throughput.

| SM75 compiler probe | Registers per thread | Shared bytes | Spill stores / loads (bytes) |
| --- | ---: | ---: | ---: |
| Existing skip_sums | 96 | 20,880 | 0 / 0 |
| 256 threads with a three-block target | 80 | 18,280 | 16 / 40 |
| Alternate skip_sums | 96 | 18,280 | 0 / 0 |
| Existing NTT6 | 72 | 16,384 | 0 / 0 |
| Four-block target alone | 64 | 16,384 | 8 / 8 |
| Four-block target and bounded indexing | 64 | 16,384 | 0 / 0 |

The probes used nvcc for SM75. Only the spill-free alternate went through full v6 qualification. The kernel trace below measures the loaded code separately.

## Root parallelism

The host reported peer reads within pairs 0/1 and 2/3. The donor uses private Unix sockets and host staging. No direct CUDA peer-memory path was assumed. Each of eight workers was paired with the opposite lane on the neighboring device. A busy helper can decline. The owner retains the transcript and computes the lower cosets. The helper computes the upper subtree of an extension commitment and supplies queried rows and authentication paths. This work falls under PCS open. It leaves the initial base commitment on one GPU.

Observed leaf and root Keccak task counts were 417 and 174. Only the leaf exceeds the donor's 256-task offer threshold. In the eight-worker GKR run, helpers contributed 112 sums and 36 waits. The measured Keccak phase did not improve. For PCS, the original policy offloaded a 2 MiB message at log domain 21 and rate parameter 8. The opt-in wide mode also accepts exactly the observed 32 MiB extension at log domain 22 and rate parameter 5 on both ends. The worker limits splitting to the root. No general transfer or timeout limit was raised.

In isolated pair tests, the wide split reduced warm root PCS opening from 358.7 to 323.6 ms on GPU 0 and from 359.5 to 305.8 ms on GPU 2. Whole warm root medians changed from 1.674 to 1.746 s and from 1.646 to 1.560 s respectively. Both first wide roots exceeded two seconds. A separate helper shutdown after two successful openings completed the final request locally with identical bytes. This exercises withdrawal between requests. It does not test interruption in the middle of a transfer.

## Eight-worker attribution

These runs repeatedly prove the fixed P1 records. Each line excludes the first of three requests. Each leaf phase is the median of 32 individual leaves. Each root phase and reply is the median of two observations. The direct runner uses a fixed root on GPU 3. Results are diagnostic and separate from the disjoint signed service trials.

| Build and settings | Leaf Keccak (ms) | Root Commit (ms) | Root PCS open (ms) | Reply (s) |
| --- | ---: | ---: | ---: | ---: |
| Original tiles | 430.6 | 377.2 | 310.5 | 5.187 |
| Root packing | 404.5 | 378.1 | 321.7 | 5.087 |
| Root packing and GKR helper | 460.8 | 390.1 | 324.6 | 5.146 |
| Root packing and PCS helper | 431.1 | 397.3 | 310.2 | 5.189 |
| Alternate tiles | 516.6 | 429.2 | 360.0 | 5.581 |
| Alternate tiles and root packing | 537.0 | 439.2 | 368.1 | 5.590 |
| Alternate tiles, root packing and wide PCS | 525.3 | 437.8 | 296.0 | 5.458 |

The last two runs showed a 72.0 ms reduction in root PCS opening. The owner reported six completed openings over three roots and 101,056,512 input bytes including the smaller extension. The initial Commit was essentially unchanged. The alternate tile configuration did not outperform the original in this direct comparison. Separate runs can differ in clocks, CPU contention and ordering.

## Nsight Systems check

A separate isolated replay on GPU 0 traced four leaf and four root requests per build, with packed root upload and no helper. The table gives median summed kernel durations in each phase across the last three requests of each type. Kernel and copy times may overlap. The exported SQLite data joins process ID and UTC request windows and excludes the CPU verifier.

| Phase | Kernel or copy | Original (ms) | Alternate (ms) |
| --- | --- | ---: | ---: |
| Leaf Keccak reduction | skip_sums | 139.899 | 148.300 |
| Leaf Keccak reduction | pack_products | 50.675 | 50.775 |
| Root Commit | ntt6 | 152.251 | 161.041 |
| Root Commit | hash_leaves | 75.801 | 80.711 |
| Root Commit | Host to device | 20.482 | 21.216 |
| Root PCS open | lane_dots | 70.760 | 72.797 |
| Root PCS open | hash_leaves | 49.106 | 50.746 |

CUDA launch metadata confirmed the intended register and shared-memory changes. Neither modified kernel ran faster in this trace. Other kernels also slowed, so the experiment cannot attribute the entire difference to the new code. Keep the existing tile shapes. A follow-up should isolate the wide PCS split on the original tiles and measure it under competing tenants before considering a service change. The larger opportunity is the leaf stage. With a 1.6 s root, 16 leaves would have to finish in roughly 0.4 s for a two-second reply. A true full-batch result must include all those leaves.

## Reproduction and validation

Use a separate clean checkout for each GPU revision. The previous worker is `5f3a7bc82f7edeab5d0bded1fa226c65a233d686`. The root-only experiment is `ea706bc9ca24d01be1568f6e82d7f6435f23b8d8` and the alternate is `0ff079ea053703d89e509c073b9ca4ddbafb7776`. Build the latter two with `python3 -B gpu/protocols/t4_recursion.py` in the private v6 CUDA policy environment. Use the existing pinned CPU and v7 builds. Run `gpu/protocols/check.py --backend cuda --profiles 6 7 --compare-cpu` separately on every GPU. Both candidates yielded identical registry hashes across all four cards for their respective builds.

From `pkg/devnet/public8288` in an isolated T4 lab, set the paths to the pinned inputs described in the previous trial. For the baseline omit the two final switches below. For the first experiment omit only the final switch.

```sh
RAYON_NUM_THREADS=3 python3 -B t4_matrix.py "$LAB" "$RESULT" \
  --layout el --resident --sizes 4096 --candidate shared --checks 16 --threads 0 \
  --lanes 2 --rounds 9 --rc3-corpus "$CORPUS" --pipeline-worker "$WORKER" \
  --offset-client "$OFFSET_CLIENT" --pack-root --tiles
python3 -B t4_fresh.py "$RC3_CONTROL" "$RESULT"
```

For direct profiling use the alternate registry from the receipt. The stage captures contain three identical AGG3 frames each from the P1 reference. The leaf is the first 256 records. The root uses all 16 verified child statements and proofs in order. The receipt binds the capture hashes. These files and the signed corpus stay in the lab.

```sh
T4_PRECHECK=2 python3 -B t4_timeline.py "$LAB" "$WORKER/target" wide.json \
  --registry "$REGISTRY" --checks 16 --offset-ms 300 --rounds 3 --pack-root --peer PCS --wide-pcs
python3 -B t4_intervals.py wide.json
nsys profile --trace=cuda --sample=none --cpuctxsw=none --export sqlite -o replay \
  python3 -B t4_peers.py "$WORKER/target" "$CAPTURES" trial --registry "$REGISTRY" --modes packed
python3 -B t4_stage_profile.py trial replay.sqlite
```

Both worker builds passed the independent CPU check, the serial and parallel child tests, malformed child and thread settings, 24 invalid raw batches and six matching valid responses after recovery. In each service series the wrapper exited during the transition to fault checks after writing the complete measurements. The standalone fault jobs were rerun under the lab lock and passed. The first alternate timeline invocation lacked the P1 reference file. It emitted no usable timings. The rerun used the original reference and verified every response. No failed invocation contributes timing data. All four GPUs reported zero memory use and zero utilization after the final checks.

Local checks passed for 201 public8288 tests, 22 protocol and build adapter tests and 28 profile service tests. The release files and deployed services were not updated.
