# Cold public Mode 1 stream

## Different workloads

The [historical 2.959 s result](p0-gpu-compare.md) used protocol 7, eight 512-signature leaves, log inverse rate 1 and a separate scheduler. The [qualified v6 comparison](p1-gpu-compare.md) used sixteen 256-signature leaves, log inverse rate 2 and three GPUs. Its 4,096-signature median was 5.730 s including 4.584 s for leaves and 1.147 s for the root. Keep P0 v6 unchanged.

The [original 1,024-transaction block](large-block.json) needed recursive verification of **64 existing Mode 1 proofs** covering 16 transactions each. Only the two P40s were available to the EL. The RTX 2080 Ti served Silver. The slower preparation took 9.149 s. Its longest lane spent 3.639 and 4.511 s proving two groups of 16 inputs before a 0.999 s root. The other Builder waited another 8.735 s for exclusive admission then replicated the tree. A hit on the finished root took 49 ms. Comparing that hit with full preparation would omit almost all the work.

## Short live procedure

Use the [paired deployment](../../operations/public8288-devnet.en.md) with the explicit policy worker, a new private run directory and the public Mode 1 corpus. Use 128 groups, mixed waves, no preload, no gas or arrival overrides, both full-capacity primary lanes and fresh validator keys. Set `S3_BLOCK_STRESS=1 S3_STREAM=1 P3_GENESIS_LEAD=94`. The extra lead accommodates fresh VC key unlock. The harness uses 60M gas and submits each 64-group inventory on the live chain, starting at 8.25 and 24.25 seconds. No submission precedes genesis. Keep the original first-send timestamp on a definite pre-admission retry.

The stream is for **cooperating Builders on the same host processing an explicitly public corpus**. The harness creates a private run-specific exchange with one subdirectory per genesis. Only these Builders should access it. The opt-in environment variable `ETH2030_PUBLIC8288_STREAM_DIR` enables sharing of public claim bytes and proof material. Never enable it across independent confidential order flows. Region-specific service caches remain separate. The exchange conveys no authorization. Each recipient checks proof validity locally, intersects the inventory with its own admitted origins and proves the exact post-execution statement. Stale files are optional hints. A fresh directory starts a cold test.

## Failure controls

The original six-second idle requirement prevented preparation on a four-second head. The rolling path reserves disjoint groups of eight public proofs, admits only one job per primary, and preserves reduced-capacity and worker-recovery limits. A kernel lock protects each reservation during process stalls. The bounded ring can reuse slots after a crash. The ordinary inventory path remains available without the explicit switch.

The first replay encountered a full pool before slot 2 was imported. A shortened 46 s lead then left validators still unlocking. Both runs terminated before checking a full live stream. In the next run a foreground request displaced an 868 ms in-flight computation and spent 2.220 s on the remote path. Two proposals fell back and the second wave hit the pool limit. The revised planner drains a running job within the existing proposal deadline, refreshes verified peer results and reprices the selection. It can prune the remaining live portion of a rolling subtree together with other children. A launch during coordinator restart returned an EOF before admission. The next launch used the ready workers and fresh chain state.

Measure each transaction through gossip envelope import on the other BN. The report counts a consecutive run at 128 transactions per payload or above and lists actual block sizes. A missed or repeated transaction fails reconciliation. A short head check does not certify the three full release scenarios.

## Candidate execution and journal contention

The first complete two-wave result (f62bea58) landed 2,048 transactions. The first wave included a 912-transaction block, but its preceding 480-transaction candidate expired after planning and before recording final aggregation. The log shows 1.766 s left at selection. Another 176 transactions then took over 12 s to reach the peer, with a 12.685 s maximum. The second wave produced 112, 368, 416 and 128 transactions in adjacent slots. These measurements include fresh live sends and exclude the failed startup trials.

Inspection found the Builder taking live pool locks for policy validation, policy feedback and proof coverage on every transaction. Admission holds the writer lock while staging and persisting the new inventory. The follow-up uses a per-attempt view of immutable origins for homogeneous public candidates, applies the same frame checks against the evolving candidate state and flushes results in order only if head generation and origin still agree. Final proof construction checks membership against the live pool. It also skips building a diagnostic conflict graph when debug logging is off. The comparison measures these changes together, without attributing all elapsed time to one lock.

With the execution view alone (3668e95d), the next 496-transaction selection started with 1.787 s left. It reached the prover after 526 ms. Input validation took 176 ms and the remote call exhausted the remaining 1.085 s. Subsequent pressure protection reduced capacity, and the pool filled before the second wave completed. This was a failed run. The original estimator priced five proofs at 1.695 s regardless of the transaction count.

The following version (420e4fda) prices a non-exact selection in milliseconds as `900 + 165 * max(2, proof_inputs) + 1.3 * claims`. A one-claim-per-transaction stream of 496 claims and five children now requires 2.370 s, while 272 claims and three children require 1.749 s. Exact proofs keep a separate local verification path. The coefficient is a scheduling estimate for this deployment. It does not change the slot, admission limits, proof validity, canonical transaction order, or peer wait threshold.

## Relay ordering

At 420e4fda, eight consecutive nonempty slots delivered 96, 272, 592, 64, 112, 192, 592 and 128 transactions respectively. All 2,048 receipts succeeded. Two groups (32 transactions) exceeded 12 s. Their slowest peer imports took 12,085.863 ms and 12,003.501 ms. Timing is checked before rounding. The first wave included zero-based group 31 in slot 4 and older group 10 only in slot 5. The relay selected one unknown origin per tick by iterating a Go map. Local arrival priority at the receiver could not reconstruct the original ordering.

The next build (31b10a2f) uses the oldest locally admitted still-live ID per origin at the sending peer. It sends one wrapper per 50 ms tick for the opt-in stream. The 64-entry scheduled inbox and byte ceiling are unchanged. Scheduling hints stay local. There is no new peer timestamp, wire format or priority claim.

## Two cold waves on 31b10a2f

The [capture](cold-stream.json) binds the source, binary hashes, per-block observations, GPU peaks, isolated stream timings, earlier failures and Silver results. The P40 coordinators restarted before launch. No prepared root or pre-genesis inventory was supplied. Both P40s ran the policy worker. Each of 16 background jobs reported five CUDA trees. The Builders imported 9 and 7 verified peer results. The independent Silver network continued on the RTX 2080 Ti.

| EL slot | Successful transactions | Final aggregation (ms) | Peer envelope import after slot (ms) | Longest wait from first send (ms) |
|---:|---:|---:|---:|---:|
| 3 | 128 | 1656.787 | 426 | 4175.928 |
| 4 | 272 | 740.578 | 519 | 7967.517 |
| 5 | 624 | 1373.660 | 740 | 10955.342 |
| 7 | 176 | 713.950 | 413 | 4162.936 |
| 8 | 448 | 1120.889 | 511 | 7802.214 |
| 9 | 400 | 1661.081 | 537 | 9015.087 |

The first burst took 7.020 s to admit, the second 7.108 s. The inventory was empty at slot 6 selection. Each wave produced three successive blocks of at least 128 transactions. All 2,048 distinct IDs matched the submissions. Both execution nodes agreed on hashes, transaction order and successful receipts. Both Lighthouse payload envelopes agreed. The independent v6 verifier reconstructed each candidate and checked the proof and commitments. A final read confirmed the same six block hashes on both nodes. The short run ended before Lighthouse finality. No final aggregation exceeded five seconds, no transaction exceeded 12 seconds, and no optional-proof fallback or capacity reduction was logged. Final aggregation excludes prior GPU preparation. Proof bytes totaled 1,204,448 versus 11,563,008 raw signature bytes, saving 89.58% before other overhead.

All 3,264 Silver voting positions reconciled over the first 544 slots. Three Silver peers agreed on finalized epoch 15. After shutdown the 9,216 earlier signing history files matched their prior digest. These are distinct networks. The experiment demonstrates one cold two-wave result with the specified hardware and public group size. It does not establish sustained service capacity, repeated 1,024-transaction blocks, or a 4,096-signature v6 proof under four seconds.
