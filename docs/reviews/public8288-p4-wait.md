# P4 paired Builder latency and CUDA recovery

20 December 2026 · [Capture summaries and digests](public8288-p4-wait.json) · [P3](public8288-p3-paired.md) · [P0 profile](../designs/eip8288-public-p0.md)

## Result and scope

In the two matched 16,384-user streams, 32 transactions exceeded 12 seconds before the scheduling change and zero exceeded it afterwards. The largest observed wait fell from 12,008.943 to 11,993.927 ms. **Only 6.073 ms of margin remained.** These are observed send-to-peer times on this network. The Builder can bound voluntary deferral but cannot guarantee peer import by a wall-clock deadline.

The independent experimental P0 genesis and explicit paired CUDA path are still required. The v6 guest, EIP-8141 and EIP-8288 interpretation, dependency and claim encoding, consensus validation, SDK022, legacy 8288, fork selection and signing formats are unchanged. A separate Silver chain exercised concurrent CL load. This does not demonstrate settlement of these transactions by Silver or public multi-host WAN latency.

## What caused the delays

* In the [P3 replay](public8288-p3-paired.md), three eligible groups encountered a two-unit ceiling. Waiting for the eight-second threshold deferred the third group by an extra proposal. Slots 178 and 190 selected origins older than 12 seconds. The original 8,192-user capture reproduced byte-for-byte under the backward-compatible report.
* The first P4 change allows a pair of separately admitted, gas-feasible proof origins to run one opportunity earlier at reduced capacity. A missing, duplicated, displaced or raw input cannot justify this exception. This resolved the reproduced constrained case. The intermediate 16,384-user trial still crossed the target on **full-capacity** proposals 281 and 811. The other node imported their envelopes 253 and 259 ms into the slot. In slot 281, the first transaction group arrived 251 ms into its wave and the earlier proposal took two later groups. The 12-second measurement includes this final import.
* [The final policy](../../pkg/core/dependency8288/public_economy.go) starts from each live transaction's monotonic pool age. It accounts for time until the requested payload timestamp, a further four-second proposal interval and 750 ms for submission, propagation and import. The threshold is at least four seconds. A past or implausibly distant timestamp grants no new timing exception. The policy prioritizes qualifying origins before optimizing bytes. Gas reservations, the proof budget, independent verification and cancellation still apply. Timestamps alone cannot authorize a claim.
* The paired streaming harness requests a 3,000 ms lookahead, up from 2,650 ms. After the 200 ms staging reserve the four-child estimate of 2,650 ms can fit. The actual proposal budget can be shorter. The preload and single-route controls retain their original lookaheads. Both the policy and lookahead changed between the matched runs. Validator sets and proposer order also differ.

## Real EL and Lighthouse results

Two P40s on 10.1.1.16 served two ELs, two Lighthouse BNs and two real VCs on 10.1.1.80. Every run used a fresh disposable validator set. The two ELs had opposite primary routes, a shared preparation directory, PIP3 and LIV3, and local independent validation. A released wave contains 1, 4, 2 or 3 groups of 16 signatures every eight seconds. All latency numbers below start at the original RPC send and end at the other BN's gossip envelope import. Size compares aggregate proof bytes with 5,646 detached signature bytes per distinct user. It excludes transaction and transport overhead.

| Capture | Users | Over 12 s | Max wait, ms | GPU-only selection p95, ms | Bytes saved | Last finalized epoch |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| limited, both capped | 1,024 | 0 | 11,940.930 | 1,168 | −1.122% | 7 |
| asymmetric, one capped | 8,192 | 0 | 11,987.928 | 1,438 | 9.776% | 52 |
| speedlimited, both capped | 1,024 | 0 | 11,937.952 | 1,465 | −1.169% | 7 |
| wide4, automatic, **missed target** | 16,384 | 32 | 12,008.943 | 1,883 | 23.252% | 103 |
| capfinal, both capped | 1,024 | 0 | 11,970.931 | 1,426 | −3.822% | 7 |
| longfinal, automatic | 16,384 | 0 | 11,993.927 | 2,243 | 12.650% | 103 |

GPU-only selections include client and transport time and exclude exact verified leaf reuse. In longfinal, 348 calls performed recursive work and 85 reused verified input proofs. Actual call p50/p95/max were 1.371/2.243/2.585 seconds. All 433 selections together had a 2.125 s p95. The longest measured Builder stage was 2.608 s. This metric excludes time spent forming and preparing a batch. The consecutive 819-slot window covers intentional empty payloads too. No optional proof rebuild or delayed publication was recorded. Of 16,384 transactions, 3,527 were included under a two-unit ceiling across a run with 213 constrained plans. Their worst wait was 11,970.923 ms. A total of 64 transactions finished within the last 50 ms of the target. Net savings were 11,701,456 bytes. In capfinal, 31 pairs and two singletons cost 220,984 bytes more than the detached signatures.

## Service and failure handling

The final EL experiments used the existing Revision 3 service built from leanVM-gpu `020d0412c51e32bd374d0659f29e8b89d0728979` in two isolated instances with one GPU slot each. The process hashes, sidecar, v6 prover and CUDA qualification manifest match the explicit speed bundle. Both GPUs retained independent CPU affinity. The reference's 4,096-signature P13 benchmark used different prover trees, signature sizes and a separate cluster path. The P0 v6 worker uses the qualified experimental PCS pin. No P13 benchmark or kernel gain is attributed to v6.

The limited, asymmetric and cold4 controls used the existing fleet. Its directory label reflects base `f24687517` and the controls' historical harness bundle reports `9bcb4e2cc`. The live coordinator digest differs from that historical bundle. The running fleet's Revision 3 worker source matched the speed checkout, including the Silver GPU-work check. The JSON distinguishes live binary measurements from the harness manifest. Silver continued on the existing RTX 2080 Ti worker. No shared service was restarted.

* The new `groups-p4` driver uses one verified call per active lane, assigning more groups on completion. An eight-group window bounds out-of-order buffering. It preserves original user indices and output order and cancels the other lane on worker or sink failure. It prepared 1,024 leaves for the two large trials in 482 seconds, 453 on the first route and 571 on the second. Two GET3 hits matched the four-group preflight byte-for-byte. The other 1,022 calls uploaded 16 signatures each and reported fresh GPU work.
* A waiting recovery announces priority over speculative inventories without holding a foreground lock. Admission expires after four seconds. A missed lease has a one-second cooldown, an attempted probe has 30 seconds. One bounded 15-second probe gets a separate client, verifier and empty local cache. The active selection may reuse an exact locally checked child during recovery. A strict subset still needs pruning. Neither the probe result nor an expired selection is published as the current payload.
* The disposable builder's v6 prover was terminated once. A validated AGG3 status 3 triggered recovery before the proposal timer expired. The service journal confirmed replacement while the coordinator PID stayed fixed. The probe waited 208 ms, completed in 5.960 s and reported three trees. The next independently verified aggregation took 1.032 s. Private socket timeouts on both devices also recovered. Invalid responses, rejected outputs, cancellation, queue starvation, interrupted tenants and branch changes have separate tests.
* In speedcold the two ELs serialized inventories with the host lease. The two lanes within each inventory ran concurrently. Preparation took 14.740 and 14.301 seconds, plus admission waits. The cold run saved 23.07% after 26 blocks and finalized through epoch 4. Its 1,024 transactions were submitted before genesis. Draining them took many slots, so these waits are reported separately from the streaming target. Cold4 retained the previous fleet as a control.

## Gas fragmentation control

The block gas limit changes with height. In longfinal, block 3 fit 60 transactions, saving 130,160 bytes. The remaining four required a separate proof costing 143,904 bytes more than their signatures. The first full 64-user block at height 67 used 3,154,944 gas with a 3,202,654 limit. The flow became profitable as the limit grew. A policy that waits longer can avoid some of the small proofs at the cost of the observed latency tail.

Two more trials used the same EL build, device routes, ordered first 128 groups of the large corpus, cadence and host affinity. Their EL genesis JSON differed only in `gasLimit`. Each had fresh CL keys. Both reached finalized epoch 14 with no wait over 12 s. The first 100 imported block hashes and counts were matched against independent gas samples.

| Capture | Initial gas | First 64-user block | Split groups | Proof blocks | Savings | Max wait |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| gasbase | 3,000,000 | 67 | 7 | 60 | 486,808 bytes (4.210%) | 11.940 s |
| gasroom | 3,300,000 | 3 | 0 | 52 | 1,823,304 bytes (15.768%) | 7.950 s |

This small sample illustrates the sensitivity to gas and proposer order. The optional harness limit is local to each generated genesis. No network gas rule changed.

## Reproduction

1. Keep the [P0 lock](../../pkg/research/public8288/profile.json). Use [users.py](../../pkg/devnet/public8288/users.py) with a fresh public test corpus and the pinned package. Run `workload groups-p4 PACKAGE SOCKET_A SOCKET_B 16384` with that corpus on stdin. The sockets must point to distinct, qualified v6 CUDA services.
2. Follow the [paired harness](public8288-p3-paired.md). For the speed bundle, supply the exact service checkout and set `S3_CUDA_REVISION=020d0412c51e32bd374d0659f29e8b89d0728979`. Verify the deployed coordinator, worker and device mapping separately. The harness rejects mixed bundles. For the long stream use 1,024 groups, `S3_MODE1_WAVE=mixed`, PIP3/LIV3, fresh test keys, scheduled and economic mode, the two partner sockets, and a common `S3_PAIR_DIR`. Omit both capacity and gas overrides for the automatic trial.
3. The experimental `--public8288.pair-low-capacity` pins one tenant to two work units. The harness accepts `S3_PAIR_LOW_CAPACITY=1`, `2` or `1,2`. For the two matched 128-group controls set `S3_MIXED_GAS=3000000` or `3300000`. Retain the generated genesis file for [finalized_report.py](../../pkg/devnet/public8288/finalized_report.py).
4. Run the Go package and race suites, vet and `python3 -B -m unittest discover -s devnet/public8288` from pkg. The live recovery test uses the absolute paths described in P3. For the explicit retirement test use only an isolated test process, externally retire its dedicated idle v6 worker and set `P4_RETIRED_WORKER=1`. This requires an actual authenticated AGG3 failure. The normal test simulates an unresponsive connection on a private socket.

## Silver and retention

Three Silver BNs and a real VC with 192 validators ran concurrently on a separate two-second chain. The RTX 2080 Ti on 10.1.1.80 served Silver. Slots 0–6,143 span 3 h 24 min. The audit counted 36,864/36,864 timely positions, 24,576 aggregate headers and 36,759 PTC publications matching the expected per-slot counts after deduplicating validators. Weighted sampling can occupy multiple positions with the same validator. The latest complete merge was 855.966 ms after slot start. The slowest of 6,274 CUDA replies took 307.907 ms. The smallest recorded margin was 117.778 ms.

The original 4,096-slot capture closed through epoch 129. The extension's live PTC duty request began after epochs 128–130. The API returned 400 for those historical requests. The finalized SSZ states at slots 4,128 and 4,160 were retrieved independently from all three BNs. Bytes matched across nodes. Their three-epoch windows agreed on the overlap and epoch 131 matched the live duties. The recovered duty sets for 128–130 were used in the count check. The final ledger of 6,177 slots matched every preceding inclusion snapshot. The three nodes agreed on consecutive finalized roots for epochs 2–193, including the final checkpoint at slot 6,176.

The stopped signer passed a monotonicity and digest check over 1,344 records. All 7,488 earlier Silver leaf files retained their aggregate checksum. Archiving the new chain brought the count to 7,680. A separate 3,143-file historical evidence manifest and all 99 remote P3 artifacts were rechecked. Each of the ten EL/CL trials retained both VC protection databases and passed database integrity and file hash checks. The raw inputs, signer histories, test credentials, service logs and captures remain outside Git. Temporary EL coordinators and relays were stopped. The three existing fleet services retained their original PIDs and zero restarts.

## Validation

The review covered eleven Go packages, targeted race tests in seven packages, vet on the changed paths, 15 repeated race runs for contention, canceled recovery, crash leases and age ordering, and 81 Python tests. See the machine-readable capture for source and binary digests. The final gas comparison commit only changes the experimental Python harness. The long paired run used EL commit `c52e25b9`. The intermediate over-target stream is retained under `wide4`. A real-time service target would need more margin than the last few milliseconds observed here, particularly with a slow peer or a longer queue.
