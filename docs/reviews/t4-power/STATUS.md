# Four T4s under the 70 W device limit

**The two-second objective remains open.** This private benchmark keeps the v6 Guest, F128 layout, proof rate, child and input checks, CPU verification and RC3 corpus unchanged. No GPU clock, power limit, persistent service, signing history, release registry or devnet setting was changed. The [receipt](receipt.json) records the input and output hashes, qualification hashes, independent stage traces, per-request timings, device summaries and scheduling decisions.

## Fresh direct proofs

Every sequence starts new LPW1 processes with two lanes per device. Each of the first eight requests starts with 4,096 signed records from a different part of the same 32,768-user corpus. All 16 leaves and the root are computed again. The ninth request checks a fixed reference. Input preparation, process start and independent CPU verification after receipt are outside the timer. Lazy first-request work, lane delays, child and raw checks, proving, the internal proof check and the reply are inside it. This measures direct worker latency. A remote service would add transport and queuing.

Runs below are in execution order. Each warm column takes a separate median of fresh requests 2 through 8. The final control request does not enter the latency result. Spread is the difference between the last and first card to finish all of its leaves, measured per batch. The median of a sum can differ from the sum of the medians.

| Schedule | First s | Leaf s | Root s | Total s | Warm range s | Spread ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Original 300 ms | 7.363 | 3.372 | 1.336 | 4.701 | 4.602–5.054 | 246.0 |
| Completion feedback | 7.697 | 3.432 | 1.354 | 4.743 | 4.706–5.096 | 205.8 |
| Trial kernels 65,536 rows | 7.650 | 3.659 | 1.420 | 5.087 | 4.947–5.325 | 310.8 |
| Original 180 ms | 7.642 | 3.717 | 1.435 | 5.130 | 5.003–5.536 | 311.4 |
| Original 300 ms repeat | 7.750 | 3.634 | 1.421 | 5.078 | 4.958–5.439 | 245.4 |
| Power-cap feedback | 7.696 | 3.771 | 1.361 | 5.132 | 4.953–5.439 | 430.4 |

All 48 fresh-input timings exceeded two seconds. These are six runs over eight unique fresh batches. Every one of the 54 requests produced the same bytes by SHA-256 and length as its stored reference, passed independent CPU verification and used the expected GPU trees. The 300 ms baseline moved from 4.701 to 5.078 s as the session progressed. SM clock measurements also changed. The two observations alone cannot establish causation. The power-cap run followed the single-device recovery tests. Small differences between these runs do not justify changing the default schedule.

Completion feedback narrowed the median spread from about 246 ms to 206 ms but did not beat the first control on total time. The cap strategy had 430 ms spread and a 5.132 s median. The observations favor retaining the original CUDA paths and fixed 300 ms placement for the next control. The short power history and changing SM clocks make a single run insufficient for promoting a scheduler. A subsequent comparison should interleave cases after the devices have settled and independently time the two streams against the same request boundaries.

## Single-device profile

Nsight Systems captured fixed single-leaf and root replays. For each stage, the first replay on the device was excluded from the median of four. These profiles do not measure the four-card helpers. The original tiled NTT row limit was 262,144. The two other configurations change both reduction and opening kernels and vary only the row limit relative to one another.

| Row limit | Leaf request ms | Leaf GPU busy ms | Leaf Commit ms | Leaf PCS open ms | Root Commit ms | Root PCS open ms |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 262,144 | 872.126 | 471.655 | 124.082 | 104.763 | 384.042 | 311.166 |
| 65,536 | 882.597 | 488.865 | 124.545 | 106.457 | 386.370 | 330.706 |
| 16,384 | 888.131 | 501.198 | 129.182 | 111.760 | 396.807 | 336.264 |

* **Reduction.** The trial gives a block three complete 65-point groups. That avoids expanding a boundary group in two blocks. The measured shared memory fell from 20,880 to 13,080 bytes per block, with 96 registers per thread in both. The 195-thread launch left 29 inactive hardware lanes in the final warp. The leaf kernel increased from 118.401 to 130.178 ms. There is no measured benefit from this alignment.
* **Commit.** Keep the global transform layers intact, then perform local sweeps and hashing in smaller aligned power-of-two row ranges. Root six-layer NTT time barely moved at 111.086, 110.181 and 110.928 ms. The shortest row range raised total Commit time. Smaller tiles did not recover enough locality to justify the additional launches.
* **Opening.** Limit traversal to the live lane, allow an extra coefficient for the shifted source and round the last bit-fold group to a full 16 participating threads. Use the existing shorter product only when all participating inputs fit. The leaf projection kernel increased from 22.502 to 26.683 ms and the root projection from 55.786 to 66.990 ms. The combined changes were measured together. The trial does not identify the individual cost of each branch.

The original skip kernel, Commit and PCS opening together account for about 347 ms of an 872 ms leaf replay. Removing one of these costs could not by itself close the observed gap. With a 1.336 s root and a barrier before it, a two-second request allows 664 ms for 16 leaves. That is 166 ms per leaf on four equally loaded devices if their work does not overlap within a device. The observed 472 ms of device work per isolated leaf is a comparison point, not a formal lower bound. The next performance target is to reduce the work of the whole leaf and the independent root commitment and opening together. Reusing an earlier proof or starting the timer after a leaf is built would change the workload.

## Device observations

| Schedule | Leaf power W | GPU busy % | SM MHz | Power cap % |
| --- | ---: | ---: | ---: | ---: |
| Original 300 ms | 56.65 | 64.0 | 1183 | 72.6 |
| Completion feedback | 56.99 | 65.4 | 1182 | 73.0 |
| Trial kernels 65,536 rows | 57.82 | 66.9 | 1152 | 75.4 |
| Original 180 ms | 57.55 | 66.5 | 1075 | 75.0 |
| Original 300 ms repeat | 59.02 | 69.5 | 1096 | 76.8 |
| Power-cap feedback | 57.33 | 62.7 | 1109 | 75.2 |

The sampler checks the 70,000 mW limit on every card. It drains timestamped NVML power and GPU utilization samples in the background to avoid overrunning a short ring. The driver did not supply clock history on this host. The sampler instead reads SM clocks and the software power-cap bit, recording the host timestamp for each pair. The receipt includes maximum sample gaps. Phase boundaries use wall-clock timestamps checked against monotonic elapsed time. After CPU verification a final buffer drain is outside the timer. All direct groups include background sampling, which has overhead. Sampling is too coarse for attributing a cap event to an individual kernel.

Each device metric is weighted by time using the nearest sample in the phase. The table takes each card's warm median, then the median across cards. The cap column estimates the fraction of sampled time with the software power-cap flag active. It does not mean that average power exceeded 70 W. The adaptive policies use the preceding batch's raw sample means, available before dispatch. The balance policy advances a card's second lane by 60% of its previous delay relative to the median completion time, within 120–360 ms and with a 200 ms minimum at 63 W or more. The cap policy ranks late cards first and offsets them in 30 ms steps, starting at 210 ms for cards with a cap flag on at least half their readings or at least 63 W, otherwise at 120 ms. The first batch uses 300 ms under both policies. No scheduling choice can omit a leaf, reorder the child statements or bypass verification.

## Reproduction and checks

1. Build the private policy worker at leanVM-gpu revision `0e3c084ac9aa133040017df3f8bb7313d3b22072` using `python3 -B gpu/protocols/t4_power.py` in the [split setup](../t4-split/STATUS.md). The later commit `5bcf042ba` adds tests. Compare both CUDA profiles with the independent CPU profiles on each of the four idle cards. Check that every registry digest matches the one in the receipt.
2. In `pkg/devnet/public8288`, use `t4_peers.py` with `--owner 0 --helper 1 --modes packed --rounds 4`. Set `--work` to `reference`, `tuned` and `tight` in order. Export CUDA traces using Nsight Systems, then run `t4_stage_profile.py`. The baseline uses the checked child loop from the preceding trial and original CUDA paths.
3. For the direct runs use `t4_timeline.py HOME TARGET RESULT --registry HASH --rounds 9 --checks 16 --pack-root --offset-ms 300 --fresh-pairs CORPUS CONTROL --peer PCS --wide-pcs --duplex duplex --work reference --placement fixed`. Run the cases in `t4_power_receipt.py`, changing placement to `balance` or `cap`, work to `tuned`, or the offset to 180 as listed. The worker owner remains on GPU 3, with GKR on GPU 1 and PCS on GPU 2 when the helpers accept work. All direct comparisons preserve the original proof shape.
4. Exercise the combined worker options with the lane-swap, child and invalid-batch tests. Six leaf responses passed independently, both invalid lane requests were rejected, and the serial and parallel child proofs matched. The pipeline rejected all 24 invalid batches and returned the expected six valid replies. Local tests passed across 228 public8288, 35 GPU protocol and 28 profile tests plus the embedded Rust checks.
5. Use `t4_power_receipt.py FOLDER` to validate the original private artifacts. It checks timing and coverage, dispatch decisions, card counts, worker logs, helper activity, input and proof fingerprints, fallback and profile checks. Raw records, keys and driver traces remain outside the repository.
