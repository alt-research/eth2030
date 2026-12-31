# Fresh v6 proof work on four Tesla T4 devices

## Scope

This experiment targets the interval from dispatching a complete batch of 4,096 already signed RC3 records to receiving one recursive v6 proof. It retains the pinned EIP-8288 representation, dependency ordering, 16-child limit, proof rate, v6 Guest and independent validation. The protocol, SDK022, old 8288 path, default policy, signing keys and histories, and persistent devnet were left alone.

Each configuration uses the same eight disjoint RC3 cohorts in order. Each request generates sixteen fresh 256-record proofs and one root. A ninth request replays the fixed P1 vector for compatibility. The first response includes initialization at first request after worker startup. The warm median and range use requests 2 through 8 only. Input generation, worker startup and independent CPU verification after reply are outside these timings. The [receipt](receipt.json) includes the reference digests, registry pins, verification times and per-configuration results. All measurements are single sequences on one host. Treat small differences as inconclusive.

## Previous evidence and design choices

The [worker matrix](../t4-matrix/4096.md) and leanVM-gpu's `gpu/OPTIMIZATIONS.md` distinguish the F128 v6 policy adapter from the older v7 measurement and later F192 workers. This run retains the pinned v6 Guest and F128 layout. The [pipeline](../t4-pipeline/STATUS.md), [recursion](../t4-recursion/STATUS.md), [batch](../t4-batch/STATUS.md) and [fusion](../t4-fusion/STATUS.md) trials favored a 300 ms offset, two lanes per device, immutable twiddle reuse and root-only packing. This trial therefore keeps those settings, the original Keccak kernel and the original CPU nonce search. It does not stage proofs before the timer, change the tree, use a higher proof rate, or carry child checks between requests.

The apparent duplicate work between raw input checks and leanSPHINCS witness construction includes an independent assembly verifier in the pinned binding. The verifier still runs on each input, including duplicates. The Guest and final proof checks also remain in place. The new worker only changes the following private options.

* **Index reuse** binds an immutable lookup index to the exact static aggregation program. It retains instruction offsets, hint lists, stream names and single-pop candidates. It creates fresh stream bindings, cursors, loop eligibility, execution tags, memory, and trace for each call. A different program cannot hit this index. This avoids recreating a 524,288-slot lookup table and indexing 48,052 lists on every request.
* **Bulk hint handling** resolves each consecutive run of same-name entries once, preserving every entry and the original order. It applies to leaf and child inputs.
* **Short child loops** allow the existing parallel executor to try the 16-entry child metadata stream. Its normal minimum is 19 entries. Prediction, bounds, transition checks and the existing serial retry remain mandatory.
* **Sparse NTT** tests a warp-wide zero check before a butterfly product in the 32-lane kernels. It preserves the second update, transpose barrier and active warp participation. The original kernels are separately selectable.

## Direct LPW1 results

Direct requests use the original wide PCS trial with the root on GPU 3 and a helper on GPU 2. All configurations required 18 remote openings with zero recovery across the nine requests. The stock control is the previous private binary with its original kernels selected.

| Configuration | First s | Warm leaves s | Warm root s | Warm reply s | Warm range s |
| --- | ---: | ---: | ---: | ---: | ---: |
| Index reuse and bulk hints | 7.049 | 3.436 | 1.402 | 4.881 | 4.725–5.035 |
| Stock | 7.274 | 3.469 | 1.434 | 4.888 | 4.798–5.185 |
| All four options | 7.483 | 3.648 | 1.599 | 5.233 | 5.100–5.499 |

The index and bulk arm built exactly four indices for 153 executions (144 leaves and nine roots). The roughly 8 ms difference in medians is within the observed variation. With all options active, each of the nine roots tried six segments and fell back to serial execution, bringing the index use count to 162. The compact fusion kernel from the previous trial was disabled in every arm.

## Isolated stage measurements

Each run uses four leaf and four root replays. The root input includes completed child proofs solely for measuring the root. The table shows the median for the last three samples of each kind. Each replay checks the fixed proof digest and uses the independent CPU verifier. Only the two NTT runs are under Nsight Systems, so compare their kernel timings within that pair.

| Configuration | Leaf execution ms | Root execution ms | Leaf request ms | Root request ms |
| --- | ---: | ---: | ---: | ---: |
| Control under Nsight | 79.525 | 230.051 | 856.027 | 1479.686 |
| Sparse NTT under Nsight | 80.521 | 228.963 | 865.373 | 1519.666 |
| Index only | 76.336 | 223.218 | 867.101 | 1513.633 |
| Bulk only | 93.437 | 228.477 | 896.139 | 1537.674 |
| Short loop only | 78.248 | 323.050 | 864.199 | 1602.751 |

During the initial commitment, the sparse NTT changed leaf `ntt6` from 37.328 to 37.764 ms and root `ntt6` from 109.477 to 112.644 ms. Root spread increased from 23.202 to 28.627 ms. The actual zero distribution did not yield an observable gain. The trace measures kernel time and does not count skipped products.

## Revision 3 service

These runs use the same new binary with the experimental options disabled or with just the two host options enabled. They use four isolated loopback coordinators, four Sidecars, eight LPW1 sessions and adaptive root placement with local PCS. They are separate from the fixed-root LPW1 series and from live network testing.

| Configuration | First s | Warm leaves s | Warm root s | Warm reply s | Warm range s |
| --- | ---: | ---: | ---: | ---: | ---: |
| Options off | 8.057 | 3.738 | 1.661 | 5.423 | 5.157–5.557 |
| Index reuse and bulk hints | 7.935 | 3.762 | 1.761 | 5.472 | 5.228–5.677 |

Both arms ran the same full shape. With the index enabled, all four cards built exactly one index and used it 37, 38, 40 and 38 times, respectively. Median active SM frequencies (MHz, samples at or above 50% utilization) were 997.5, 1065, 1147.5 and 1065 in the control and 1005, 1005, 1110 and 1050 in the candidate. Clock differences and single-run variation preclude attributing the 49 ms regression solely to the code.

## What the two-second target requires

All 45 full responses (27 direct and 18 through the service, including five P1 replays) matched the reference input and proof digests and proof sizes. Independent CPU verification passed. All 40 fresh measurements exceeded two seconds. The fastest fresh response took 4.725 s. The service's host trial spent 3.762 s in the leaf stage alone.

With the best direct median of 1.402 s at the root, the current serial dependency would leave about 598 ms for sixteen leaves. That is about 6,850 signatures per second, compared with roughly 1,192 observed. This estimate assumes unchanged root time. The 223 ms measured in VM execution on the separate root replay also limits what an interpreter-only change can buy. The next candidate should reduce device time across multiple expensive phases and measure the full leaf and root separately before another service run. The timing goal remains open. Keep the existing RC3 release and leave these switches off.

## Recovery

The main worker passed the swapped-lane test with six independently verified leaves and two invalid requests rejected. The parallel child test matched the serial proof and the CPU check. With raw precheck widths 1, 2 and 4, all 24 malformed batches were rejected and all six valid responses matched and verified. The initial recovery launcher exited before a request when the host lock was busy. It was rerun with bounded lock acquisition. The diagnostic build compiled during the untimed recovery tests and waited for exclusive devices for its GPU checks.

## Why short recursion fell back

The separate diagnostic worker recorded `held` at all six segment boundaries on the first 16-child root. The pinned executor refuses to merge a segment with live Keccak chains or, except for the last segment, a pending hinted value. The final segment therefore had a live chain. The counter cannot distinguish the two cases on the other five segments. This is a dependency across the selected split, and increasing the thread count cannot validate that merge.

The diagnostic worker stops speculating on this short loop for the rest of the process after its first failed split. The existing serial replay still validates the failing request. All four roots matched the fixed proof and passed independent verification. The initial attempt spent 335.753 ms executing the Guest. The following three executions took 230.259, 230.774 and 229.775 ms with no more retries. The median returned to 230.259 ms from 323.050 ms with repeated attempts. That recovers overhead introduced by the experiment. It does not improve on the original 230.051 ms reference. The guard has only been exercised in an isolated worker replay.

## Reproduction

1. Use the private `leanVM-gpu` worktree at `3405ef7b2e6721a38abe9510b89bc67bfdf7d9cc`. Build with `gpu/protocols/t4_work.py` using the same pinned donor history and offline dependencies as the previous four-card experiment. Use separate private CUDA targets and compare v6 and v7 against the CPU on every device. The three direct runs select `--work host`, the [previous worker](../t4-fusion/STATUS.md) with no fusion options, and `--work all`, in that order.
2. Run `t4_timeline.py` with the matching registry, `--rounds 9 --checks 16 --pack-root --offset-ms 300 --fresh-pairs CORPUS CONTROL --peer PCS --wide-pcs`. Use the same RC3 corpus and pinned P1 control as the earlier run. Do not use cached leaves or partial proofs.
3. For stage attribution use `t4_peers.py` with `--owner 0 --helper 1 --modes packed --rounds 4` and the named work options. Use CUDA tracing and `t4_stage_profile.py` for the control and sparse pair. For the service run use `t4_matrix.py` with `--layout el --resident --sizes 4096 --candidate shared --checks 16 --threads 0 --lanes 2 --rounds 9 --pack-root --batch shared`, the pinned offset client, private pipeline worker, corpus and `--work control` or `--work host`.
4. For recovery use the GPU repository's `test_t4_batch.py`, `test_v6_children.py` and `test_t4_pipeline.py`. For the isolated short-loop diagnostic build `gpu/protocols/t4_guard.py` at `ae513928c0100470ae55cd9deecfbeb958a38ff8`, then qualify on all four devices and run the packed stage replay with `--work short`.
5. Reconcile the retained logs with `python3 -B pkg/devnet/public8288/t4_work_receipt.py RUN_ROOT`. The first checkout's artifacts are in `lab1`, the diagnostic artifacts are in `lab2`. The receipt contains timings and hashes only. It excludes the signed corpus, guest witness data and proof bodies.
