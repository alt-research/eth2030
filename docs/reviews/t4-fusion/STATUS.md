# T4 v6 reduction and overlap trials

## Purpose and scope

The target is a complete proof for a fresh batch of 4,096 signed RC3 records in at most two seconds on four Tesla T4 devices. Each configuration processes the same eight disjoint batches followed by a fixed P1 compatibility case. Within each configuration every request rebuilds all sixteen 256-record leaves and one ordered root. No precomputed proof, prefix, signing key or signer state is provided to the prover. The eight cohorts are reused between configurations to make the comparison deterministic.

Time starts at dispatch of the signed inputs and ends at proof receipt. This includes the 300 ms second-lane offset and the worker's checks. Independent CPU verification after receipt is recorded separately. The first sample includes first use of already started workers. Build time, worker startup, record generation and network consensus are outside this measurement. Warm statistics use requests 2–8 only. Column medians are independent. Each configuration was run once in a fixed order. Small differences between runs can come from machine load and clocks.

The experiment preserves the EIP-8288 requirement to prove the selected claims in order and uses the RC3 representation. It runs in private directories on an isolated host. No changes were applied to the persistent network, RC3 release, default CUDA policy, v6 Guest, verifier, SDK022, legacy 8288 behavior or signing history. The [receipt](receipt.json) identifies the exact worker, devices, inputs, proof digests, checks, table reuse and kernel traces. The experiment uses leanVM-gpu commit `985bfcc0cb262c45dabc90e3da576bce902efde3`. The later GPU commit adds offline tests only.

## Single-device profiling

Nsight Systems captured four repeated leaves and four repeated roots for each arm. These are separate stage replays. The table gives the median of the three warm samples. Per-signature time divides leaf time by 256. Kernel busy time is the union of the process's CUDA kernel intervals clipped to the request. It excludes idle intervals and transfers outside kernels. It does not measure SM occupancy.

| Reduction | Skip µs/signature | Keccak µs/signature | Leaf kernel busy ms | Root kernel busy ms |
| --- | ---: | ---: | ---: | ---: |
| Original | 471.5 | 1039.3 | 482.5 | 841.4 |
| Compact | 457.8 | 1008.9 | 470.3 | 816.3 |
| Expanded table | 647.3 | 1168.2 | 510.7 | 850.9 |

The compact kernel directly accumulates the final 65 field sums using two 64-bit atomic XORs per live contribution. For an 834-task leaf this avoids materializing 1,734,720 bytes per round, or about 19.9 MiB across twelve rounds, plus the corresponding reads. Other row sums remain. The expanded variant handles the sixth lookup bit when staging the tile. It uses 25,840 bytes of static shared memory per block versus 20,880 for compact. Both use 96 registers and 320 threads per block with no reported spills. Eliminating the per-thread mask in this way was slower.

## Four-card direct LPW1 trials

Two logical lanes share one context on each card. GPU 3 owns the root, with wide PCS assistance from GPU 2. Each arm must complete 18 remote openings without recovery, including the P1 case. The original row uses the original kernels within the same experimental worker binary. It is a control for this test, not the released service configuration.

| Run order | First s | Warm leaves s | Warm root s | Warm reply s | Warm range s |
| --- | ---: | ---: | ---: | ---: | ---: |
| Compact | 6.998 | 3.440 | 1.397 | 4.922 | 4.770–5.036 |
| Original | 7.324 | 3.479 | 1.444 | 4.957 | 4.869–5.211 |
| Compact + pairing | 7.211 | 3.642 | 1.504 | 5.269 | 5.100–5.325 |
| Compact + pairing + lookahead | 7.621 | 3.827 | 1.560 | 5.403 | 5.315–5.658 |
| Original + lookahead | 7.485 | 3.707 | 1.549 | 5.265 | 5.150–5.561 |
| Expanded table | 7.610 | 3.969 | 1.594 | 5.564 | 5.348–5.756 |

Pairing combines two independent same-size launches on one GPU. Both streams make inputs visible before sharing pointers. If no partner arrives in 3.5 ms the waiting lane executes alone. If claimed, it waits for completion before recycling storage. The pairing arm recorded 297 paired launches out of 1,728 leaf reductions, covering 34.4% of leaf jobs. The combined arm recorded 385 pairs, covering 44.6%. These percentages include the compatibility request. The synchronization and waiting did not pay off.

Lookahead submits complete children over a private Unix socket while other leaves are still proving. It verifies each child with the existing v6 verifier. Only exact statement and proof bytes at the same position in the current generation can be reused. The final request still includes every child. Late, changed or missing entries follow the original verification path. The original-kernel arm reused 135 of 144 checks, with 133 acknowledgements before the last leaf arrived. The combined arm reused 132 with 130 acknowledgements before the barrier. The recursive Guest and polynomial commitments still depend on all children. The measured root time did not decrease. These direct trials do not enable lookahead in a remote coordinator.

## Revision 3 service

The service trials use four local Revision 3 coordinators, four paired Sidecars, two lanes per device and the adaptive root dispatcher. Both runs use the same signed inputs as the direct trials. They leave the private PCS helper and early verification channel disabled. This is isolated service testing, with no live chain traffic.

| Configuration | First s | Warm leaves s | Warm root s | Warm reply s | Warm range s |
| --- | ---: | ---: | ---: | ---: | ---: |
| Stock | 8.144 | 3.702 | 1.538 | 5.278 | 5.141–5.685 |
| Compact | 8.009 | 3.709 | 1.636 | 5.331 | 5.195–5.693 |

The original and compact median SM clocks (MHz) across cards 0–3 were [1005, 1020, 1170, 1095] and [1020, 1035, 1110, 1035.0] for samples with at least 50% GPU utilization. Clock samples are observational. This trial does not establish a repeatable speedup.

All 72 full requests (54 direct and 18 through the service) passed independent CPU verification and matched the control's input digest, proof digest and proof length. None of the 64 fresh-batch measurements met the two-second goal. There were eight distinct fresh cohorts. The remaining eight measurements were compatibility requests. The per-request timings and GPU configuration identifiers are in the receipt.

## Decision

Keep all variants experimental. The fastest direct configuration still spent 3.440 s forming its leaves alone. Its warm median work per lane (sum of sixteen elapsed leaf calls divided by eight) was 3.000 s. This estimate includes contention. Even if a scheduling improvement eliminated the difference between that figure and the observed barrier, the leaf stage alone would still exceed the target at current per-call costs. Four times the single-leaf compact kernel busy time is about 1.88 s per card before the dependent root. This is a sizing estimate based on isolated playback. Concurrent kernels, different clocks and different input distributions can change throughput.

A follow-up should prioritize reducing the total work for each leaf and root. Under the current data dependencies, a 1.397 s root would leave about 603 ms for the entire 4,096-record leaf stage. That requires about 6,790 signatures/s across the four cards versus the measured 1,191 signatures/s. The present evidence does not justify a new release pin or a two-second service claim.

## Reproduction and checks

* Use a dedicated checkout of the GPU revision recorded above. Run the private adapter `gpu/protocols/t4_fusion.py` with the existing v6 build prerequisites. Qualify the v6 and v7 profiles against the CPU verifier in four isolated targets, one per device. The four registries must agree.
* Run `t4_peers.py` under Nsight Systems in packed mode for four rounds with the original, compact and full kernels. Process the SQLite exports with `t4_stage_profile.py`. Save the profile summaries as `nsbase.recheck`, `nscompact.recheck` and `nsfull.recheck` next to the matching replay directories.
* For `t4_timeline.py`, use the pinned registry with `--rounds 9 --checks 16 --pack-root --offset-ms 300 --fresh-pairs CORPUS CONTROL --peer PCS --wide-pcs`. Trial names and flags are in `t4_fusion_receipt.VARIANTS`. Pairing uses `--wait-us 3500`, lookahead uses `--early`. Trial directories and output files must be fresh.
* Run the existing private `t4_matrix.py` EL corpus experiment with `--candidate shared --checks 16 --threads 0 --lanes 2 --rounds 9 --resident --sizes 4096 --pack-root --batch shared`, the pinned pipeline worker, offset client and RC3 corpus. Set `--fusion stock` or `--fusion compact`. The service controls do not use pairing or speculative verification.
* Run `test_t4_batch.py` with `T4_FUSION=compact T4_WAIT_US=10000` for the separate rejection and swapped-lane check. The paired worker verified six valid leaves, rejected two invalid requests and executed 22 paired launches. The Rust coordination tests cover late completion, single execution, stale generations, duplicates, changed inputs and malformed frames.
* Use `t4_fusion_receipt.py RUN_DIRECTORY` with the private logs and the pinned control named `old1.json`. It reconciles the nine ordered inputs, proof hashes and sizes, workload counts and service identities. The receipt omits the signed records and proof bodies.
