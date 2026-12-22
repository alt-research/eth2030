# Public8288 RC1 latency attribution

The irregular replay missed the 12-second peer deadline while all measured final calls stayed below five seconds. The limiting factor in the late cohorts was the number of proof inputs admitted at each proposal. Both tenants were configured for two work units. The result describes RC1 at EL `6a7a12403`. It does not qualify the adaptive scheduler or the experimental CUDA worker.

## Two workloads

The [GPU comparison](p1-gpu-compare.md) used three cards for EL, including the RTX for the root, two workers per profile and card, and up to 16 leaves of 256 raw signatures. The [joint deployment](../../operations/public8288-devnet.en.md) reserved the RTX for Silver. EL used two P40s and the original v6 worker. Its logged executable digest began with `5a90e13a`. The experimental worker digest begins with `edc4a882`. The [deployment allowlist](../../../pkg/devnet/public8288/cuda_service.py) still names the original.

Each RC1 Mode 1 submission carried an existing proof for 16 users. In the irregular run all 1,265 remote timing events used LIV3 with AGG3 and zero records uploaded. Another 273 calls reused local proofs. These totals include speculative work. The [client](../../../pkg/core/public8288/sidecar.go) opens PIP3 for uploads. An effective LIV3 session for recursion is expected even for a configured PIP3 tenant.

## Results

The [capture summary](rc1-latency.json) binds the input logs by hash. Each pattern included 32,768 users, 2,048 disjoint groups and consecutive finalized checkpoints. The clock for EL payloads advances four seconds per slot. Silver runs separately with two-second slots.

| Pattern | Maximum send to peer | Late transactions | Net bytes saved |
|---|---:|---:|---:|
| Sparse | 8.016 s | 0 | 36,713,192 |
| Staggered | 8.034 s | 0 | 72,781,632 |
| Irregular | 19.152 s | 1,584 | −3,943,744 |

The irregular sender used seed 8288. The [arrival generator](../../../pkg/devnet/public8288/batches.py) releases groups independently across the same mean load window. The mean is 1.25 groups per slot. Bursts reached eight groups in the candidate pool. A work unit can represent a whole prepared subtree. A two-unit limit therefore allows some 48- or 64-user payloads while restricting a cold selection to two groups.

### Group 65 in block 44

| Phase | Elapsed |
|---|---:|
| First RPC attempt to successful admission | 40.318 ms |
| Admission to target slot | 18,916.606 ms |
| Slot to peer envelope import | 195 ms |
| Total | 19,151.924 ms |

The group arrived just after the slot 40 selection. The Builder for slot 41 saw the group. Slots 41, 42 and 43 selected groups 59–60, 61–62 and 63–64 from pools of 112, 96 and 80 transactions. Slot 44 selected 65–66 from 64 transactions. Its 924.902 ms aggregation and 947.675 ms total build were inside the admission-to-slot interval. Adding either again would double-count it. The payload was ready 1.955 s before the target slot.

### All 99 late groups

The analysis uses the successful RPC timestamp for EL2 and logged gossip admission for EL1. It reconstructs the selection cutoff from the timestamp and planning duration. Visible pending groups matched the recorded pool size in all 1,639 slots. No group split across payloads.

For each late group take the last earlier proposal where it was visible and the actual peer import time fell within twelve seconds of first send. This is an observed timing bound. Changing a payload can change its import time.

- The 99 groups map to 73 distinct opportunities. In every case the group had been visible for at least 4.734 s. There were 48–112 transactions available. All 73 selections used both permitted units on 32 due transactions.
- The minimum remaining planning budget was 2.780 s. The two-input estimate was 1.700 s. All 73 payloads finished at least 1.513 s before the slot. No evidence points to a foreground deadline exhaustion in these selections.
- The smallest gas limit in these opportunities was 3,319,374. The [workload transaction](../../../pkg/devnet/public8288/users.go) with a fully nonzero public key has a 49,296 gas floor and a 96,790 execution reservation. Under the [planner](../../../pkg/core/dependency8288/public_economy.go) 64 such transactions require 63 floors plus the final reservation, or 3,202,438. This checks planner feasibility only. Actual execution still controls inclusion.
- For 93 groups the target slot alone was already over twelve seconds after first send. For 92 groups even admission to slot exceeded twelve seconds. Two late groups had an RPC retry. Six groups crossed the threshold during peer import. Irregular RPC p95 was 44.722 ms. The maximum recorded gate wait was 5.953 ms and local verification took at most 40.685 ms.

### Waiting, size and cancellation

There were 588 empty payloads. In 361 of them a nonempty pool yielded no selection. Of those, 334 had only one or two groups. The economic policy can defer a fresh loss until a transaction becomes due. The separate arrival and inclusion rules explain how good aggregation times can coexist with high waiting times.

| Transactions | Proof payloads | Total bytes saved |
|---:|---:|---:|
| 16 | 213 | −16,533,296 |
| 32 | 692 | −1,476,608 |
| 48 | 133 | 11,744,952 |
| 64 | 13 | 2,321,208 |

The 24 unsuccessful timing events were each within one millisecond of a same-node subtree cancellation. All occurred within 50 ms of a plan. The [foreground path](../../../pkg/core/dependency8288/public_tree.go) cancels speculative work. The [tenant report](../../../pkg/devnet/public8288/tenant_ops.py) flags failed timing events even when the canceled work is speculative. No such cancellation mapped to a late group's visible waiting slots or inclusion slot. The log correlation cannot establish request identity. Preserve the alerts and add job identifiers and separate phases before changing any health decisions.

## Capacity sensitivity

The FIFO model keeps local visibility, plan cutoffs and observed peer import times fixed. Immediate dispatch spends available capacity regardless of proof savings. The waiting variant holds fewer than three groups until the oldest reaches the paired age threshold. It assumes each offered batch will fit and complete. It does not simulate execution, changing gas limits, reordered transactions, queue contention, cache state or new proof timings. All scenarios drain the same 2,048 groups.

| Model | Late groups | Maximum wait |
|---|---:|---:|
| Two groups immediately | 54 | 17.477 s |
| Three groups with waiting | 1 | 12.424 s |
| Four groups with waiting | 0 | 10.325 s |

The model identifies a useful experiment. It cannot certify the active Builder. The [adaptive policy](../../../pkg/core/dependency8288/public_pair.go) can allow five units, but the four- and five-input estimates are 2.65 and 3.20 s against roughly 2.8 s available. Small-wave preparation currently requires the reduced limit. The successful 48- and 64-user RC1 aggregates used two units, so their measurements do not establish cold four-input cost.

Re-run the same irregular sequence with the adaptive plan, keeping the RTX dedicated to Silver. Compare the original and separately qualified v6 policy worker on proof-only two-, three- and four-input merges. Capture cold and prepared paths, due groups left behind, capacity reductions, speculative cancellations, final calls and actual peer times. Confirm all three patterns and Silver before changing deployment defaults.

## Reproduce the analysis

Use the three closed EL capture directories containing setup, genesis, submissions, canonical records, heights, checkpoints and both EL and beacon logs. The diagnostic reads archived data and leaves qualification unchanged.

```sh
cd docs/reviews/pr-209
python3 -B rc1_latency.py "$SPARSE" "$STAGGERED" "$IRREGULAR" > /tmp/rc1-observed.json
cmp /tmp/rc1-observed.json rc1-latency.json
python3 -B -m unittest test_rc1_latency
```
