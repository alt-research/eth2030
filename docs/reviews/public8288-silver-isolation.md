# Public8288 and Silver with isolated compute, 20 December 2026

**The repeat passed the joint gate.** The [full summary](public8288-silver-isolation-4096.json) includes the signed fault control, binaries, audit inputs and private evidence digests. The [interrupted trial](public8288-silver-isolation-interrupted.json) and [previous two full trials](public8288-silver-p0-4096.md) retain their failures. This qualifies one experimental configuration. SDK022, legacy 8288, the P0 profile and protocol defaults are unchanged.

## What changed

* At soft expiry (400 ms), the EL can wait up to 250 ms more for the same signed snapshot while a single leaf is inside PRE3. A caller deadline limits the total to one quarter of the remaining time at entry. Changed witnesses and recursive selections still preempt. A hard timeout cancels the operation.
* Interrupted PRE3 leaves a digest hint for that snapshot, including across a reconnect within a request. With at least 240 ms available, a valid partial INV3 or GET3 inventory can be queried once more after 60 ms. Missing records still need uploading if the worker has lost them. Normal proof verification remains mandatory. This bounds retries without guaranteeing exactly-once remote computation after arbitrary worker loss.
* The earlier missed Silver duty coincided with heavy host swapping. The signed P0 network moved off the Mac hosting Silver. The Silver binaries and duty requirements stayed fixed. This trial combines placement and timing changes, so it cannot attribute the improvement to a single resource or prove that swapping caused the original miss.
* Two Linux preflights stopped before validator operation. Key setup ran too slowly in the first and the second lacked the minimal preset. The isolated run used an optimized development build with lighthouse/spec-minimal, a 120-second startup lead and the pinned Linux native package. The normal lead remains 40 seconds.

### Injected PRE3 delays

On the real CUDA service, fault harness 497e77a0 with EL 83ed629a and Lighthouse b9caf5a4f held eight successful replies across both clients in zero-based batches 3, 7, 11 and 15. Alternating holds to 3.20 and 3.60 seconds produced two late joins and two hard timeouts among 16 signed transactions. At heights 8 and 16, LIV3 GET3 recovered all 16 records each with zero uploads. The maximum selection interval was 4,737 ms. These holds delayed replies after preparation. Unit tests cover publication after an incomplete inventory, malformed replies, cold misses, changed witnesses, cancellation and a lost reply.

### Interrupted trial and Lighthouse fix

The first isolated trial stopped after 136 submissions and 110 canonical P0 blocks. Its first 192 Silver slots passed all 1,152 positions. At P0 slot 69 the peer logged the block at 13:36:45.034 UTC and imported the envelope at 13:36:49.115. The normal envelope receipt was absent. Adjacent canonical slots went from 69 to 71. The two EL acceptance gaps reached 8,367 and 8,018 ms.

A block can enter fork choice between the unknown-root lookup and the queue registration. An earlier notification then finds no waiter. The trace fits that ordering but cannot establish it directly. Lighthouse ae08f7636 rechecks the root after successful registration only for Public8288. A queued notification releases the matching envelope through the existing verification path. The new audit accepts deferred receipts only when the corresponding root is also imported. It still requires agreement across peers.

In the repeat, the peers logged 8 and 16 deferred receipts. All 24 matching imports followed within 81 ms of the logged receipt and 33–103 ms from block receipt. The log does not distinguish which wakeup won. The deterministic queue test covers the ordering itself.

## Placement and inputs

The two chains used independent genesis states and fresh test keys. Silver started at Unix time 1797688378. The four-second signed network started 96 seconds earlier. EL 83ed629a, Lighthouse ae08f7636, CUDA service 9bcb4e2cc, Silver audit tree 3fd2bc6e7 and EL audit 256281f2 were used. The deployed Lighthouse SHA-256 is 622593afd43a524b84f48bbcefa492644f20adb50f6ff92fef9705e9fd39e293. See [controls and commands](../../pkg/core/public8288/README.md#measuring-public-builder-latency).

| Host | Work | Logical CPUs | Memory |
| --- | --- | --- | --- |
| Mac, 8-vCPU Silver VM | 3 BN and 3 Geth nodes, real VC with four signing threads and 192 validators | nodes 0–2, VC 3–7 | 12 GiB, no guest swap |
| 10.1.1.80 | 2 EL, 2 Lighthouse BN, 2 VC and workload | 0,1,8,9 | 14 GiB high, 16 GiB max, no cgroup swap |
| 10.1.1.80 | Silver RTX 2080 Ti service | 2–7,10–15 | separate service |
| 10.1.1.16 | P40 Builder, second P40 for four v6/v7 streams | 2–4,10–12 and 5–7,13–15 | separate services |

There were 543 live thread and memory samples per placement, spanning both ends of the window. Builder memory peaked at 5,332,553,728 bytes with zero high, max or OOM events. Minimum sampled guest available memory was 1,701,984 KiB. The guest root had about 570 MiB free. Chain data and logs used the separate data disk. Both GPU hosts supplied 544 health samples each with no service restarts. Automatic clock synchronization was active. Sampling cannot establish exclusive use of the physical host between observations.

## Full 4,096-slot repeat

Every adjacent interval must be strictly below 5,000 ms. The entire signed trace and Silver overlap both passed. There were 2,048 submissions, selections and canonical P0 slots inside the Silver window.

| Measurement | Result |
| --- | ---: |
| First reads complete / on-time committee positions | 4,096 / 24,576 |
| Scheduled PTC publication counts matched | 24,490 / 24,490 |
| Consecutive finalized Silver epochs | 2–129 |
| Matching slots re-read through inclusion after epoch 129 | 4,098 / 4,098 |
| Four-stream batches / verified proofs | 2,727 / 10,908 |
| Maximum mixed interval / duration, ms | 3,011.278 / 2,164.752 |
| P0 transactions finalized / signatures | 2,084 / 33,344 |
| Consecutive finalized P0 epochs | 2–261 |
| Maximum submission / admission interval, ms | 4,007.128 / 4,074.209 |
| Maximum selection / inclusion interval, ms | 4,580 / 4,000 |
| Maximum EL1 / EL2 acceptance interval, ms | 4,488 / 4,419 |

Slot 1,856 had six new votes by 293.616 ms. The first read was complete and slot 1,858 carried all six positions for that head. A later vote cannot repair a first-read miss. PTC uses per-slot counts of distinct scheduled validators. The publication logs do not identify each individual author.

All 2,084 verified selections matched their exact prepared snapshot. The final path uploaded zero records. There were 1,489 idle decisions, 576 normal joins and 19 late joins. No hard timeout occurred in the full run. The 4,580 ms peak ended at selection 1,656. That LIV3 request waited 577,775 µs, spent 6,289 µs remotely and 14,901 µs verifying locally, for 599,612 µs total. The full Builder maximum across all blocks was 650,309 µs. The normal pip3,liv3 policy negotiated one PIP3 then 2,083 LIV3 selections. The sole transition took 3,998 ms. This workload gives limited evidence about repeated switching.

## Checks and retention

Go package and compatibility checks, the full core/block package, race checks and native verification isolation passed. The local harness passed 50 tests and the Silver suite passed 36. Locked Lighthouse checks and nine envelope tests passed. The Linux build, service placement, both signed EL histories and the complete finality tail were checked separately.

The interrupted trial preserved 6,144 older signing files and added 192. The repeat preserved those 6,336 files and all 2,670 earlier evidence files by hash. Its separate 192 histories brought the total to 6,528. Stop-time guards covered all 192 keys. The closed P0 captures and slashing databases matched their remote digests. Private histories and captures stay outside Git. Only these trial processes and tunnels were stopped. The three GPU services remained active.
