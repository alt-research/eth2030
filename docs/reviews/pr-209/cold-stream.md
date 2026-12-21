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
