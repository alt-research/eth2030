# P6 Public8288 clock recovery and small proofs

21 December 2026 · [Capture digests and metrics](public8288-p6-clock.json) · [P5](public8288-p5-gas.md) · [P0 profile](../../pkg/research/public8288/profile.json)

**Qualification remains open.** EL `c756d2f4` and Lighthouse `9f57dcd95` passed a complete 32,768-user staggered replay. The original arrival pattern exposed both a wait overrun and a missing peer admission. The follow-up with EL `c076b042` stopped reporting at height 1,212 when both remote GPU hosts went offline. No successful result here certifies that last EL revision over a full replay.

## What the complete trials measured

Two P40s on 10.1.1.16 served the paired v6 CUDA path with leanVM-gpu `020d0412c51e32bd374d0659f29e8b89d0728979`, Revision 3 PIP3 and LIV3. An RTX 2080 Ti on 10.1.1.80 served the concurrent Silver devnet. Each EL trial had a fresh two-node Lighthouse chain with four-second slots, isolated BN/VC CPU affinity and local verification. Silver ran separately with two-second slots. Its votes measure concurrent CL service under load and do not finalize the EL transactions.

| Measurement | Staggered | Original P5 arrival pattern |
|---|---:|---:|
| Signed users / groups | 32,768 / 2,048 | 32,768 / 2,048 |
| Initial block gas | 3,300,000 | 3,000,000 |
| Consecutive payload slots | 1,637 | 1,640 |
| Finalized epochs | 2–205 | 2–206 |
| Peer wrapper admissions | 2,048 | 2,047 |
| Proof-bearing blocks | 614 | 838 |
| Blocks with a positive saving | 614 | 391 |
| Proof bytes | 112,226,496 | 150,109,680 |
| Saved bytes | 72,781,632 (39.340%) | 34,898,448 (18.863%) |
| Maximum local proposal delay | 92.013 ms | 339.368 ms |
| Maximum send to peer envelope import | 8.057 s | 12.087 s |
| Transactions over 8 s / 12 s | 208 / 0 | 3,776 / 176 |
| Strict result | Pass | Fail |

Both runs used the same immutable signed input digest and a two-input foreground ceiling per tenant. Savings compare each block proof with 5,646 bytes per distinct signature (185,008,128 bytes total). They exclude headers, transaction framing, transport, preprocessing and GPU costs. Gas limits grow with the chain. Arrival timing and initial gas both changed, so the table does not isolate either effect.

The staggered trial produced 408 blocks of 48 signatures and 206 of 64. Foreground aggregation p50 / p95 / max was 1.069 / 1.412 / 1.640 s. Builder p95 / max was 1.436 / 1.663 s. The 1,228 asynchronous preparation rounds had p95 / max 2.255 / 2.763 s. All 614 blocks used compaction. No preparation failed and no proof fell back. Thirty groups retried once after a definitive pre-admission refusal. All were admitted within 145 ms. The 2,048-user pilot used the previous Lighthouse binary and overlapped Silver for only part of its run. It is excluded from the full acceptance result.

The control's block figures are diagnostic. The canonical transaction multiset matched the signed submissions, both engines accepted every proof-bearing block and the checkpoints were contiguous. The strict reconciler rejected the trial because group 1106 was absent from the peer admission log. Neither inclusion nor successful gossip of other groups substitutes for that missing record.

## Review findings and changes

* **Clock recovery.** P5's monotonic proposer sleep retained a deadline set before a realtime step. The Public8288 VC now requests at most 25 ms of sleep before sampling the slot clock again, including before genesis. Early timers still wait for the boundary. Rollback retains the highest dispatched slot and forward jumps poll only the current slot. Normal profiles, slashing protection and the 500 ms rejection threshold are unchanged. A step of 489.751 ms before the boundary is recoverable. The second P5 step of 585.872 ms landed 492.114 ms into the next slot. The clock test preserves that actual age. Less than 8 ms remains in this case, so no broadcast guarantee is possible.
* **Independent timing.** The [host sampler](../../pkg/devnet/public8288/clock_trace.py) brackets wall time with monotonic reads every 10 ms and records discontinuities, long gaps and periodic samples. No step of at least 5 ms was detected across the completed trials. The historical jump cases are deterministic fault tests. No host time service or publication cutoff was changed.
* **Small pairs.** The [paired preparer](../../pkg/core/dependency8288/public_pair.go) can now stage two full, disjoint 16-claim proof leaves at the reduced ceiling when their predicted loss is at most one signature. A third arrival can then join the verified pair within two inputs. A cached loss has no new admission privilege. State, gas, coverage, capacity and actual verification remain binding. Repeated preparation does not fold the same pair twice. With no additional arrivals a due 16- or 32-claim payload can still expand. P0 requires a valid proof even in that case.
* **Slow admission.** Group 850 took 921.685 ms to enter the pool and missed the first build. Its peer age at the next decision was about 3.8 s. The old four-second floor deferred it again to slot 683. The new [live time projection](../../pkg/core/dependency8288/public_economy.go) reserves two seconds for ingress and peer import, floors the eligible age at three seconds and applies the same floor to speculative work. Historical timestamps retain the eight-second policy. The failed control's eleven over-limit groups and elapsed times are in the JSON.
* **Peer revalidation.** The original log does not identify why group 1106 was absent. The [paired receiver](../../pkg/node/public8288_peer.go) now retries transient pre-admission failures within the existing serialized worker. It checks the original bytes again, makes at most three attempts, stops scheduling new attempts at 750 ms and records the reason. A rejected proof, generic admission or persistence failure, cancellation or failed final attempt does not admit a wrapper. The journal and wire formats are unchanged.

## Silver and signing history

The first Silver network covered both full runs from genesis with 43,008 of 43,008 timely positions over 7,168 slots. It published 28,672 aggregate headers and all 42,873 distinct scheduled PTC duties. Three nodes agreed on consecutive finalized checkpoints 2–225. The ledger re-read through slot 7,200 matched the prior snapshots. There were 7,339 GPU replies, no reconnects and a 108.253 ms minimum margin.

The second network used fresh keys. Only the pre-outage prefix was audited through 2,400 slots, with 14,400 positions and 14,354 distinct PTC publications, finalized through epoch 76. Both hosts closed the monitoring sessions around 04:24 CST on December 21. The final EL sample contained height 1,212 with 24,112 transactions counted across observed blocks. There is no complete receipt, timing, peer or finality report for this repeat. The Silver worker subsequently refused work and finality stopped advancing. The local services were stopped and their chain data retained. Remote validator databases were left in place and could not be copied or rechecked after disconnection.

For each Silver network all 1,344 signing guards were compared across snapshots and after stopping. Prior leaf manifests matched, advancing from 7,872 histories to 8,064 and then 8,256 with the two new validator sets. Earlier evidence manifests matched as well. Local copies of the three completed EL trials include both validator databases with SQLite integrity checks. No previous signed history was reset.

## Reproduction and remaining gate

Use the [P5 configuration](public8288-p5-gas.md) with the same 2,048 Mode 1 groups, `SILVER_8288_BATCHES=2048`, `P3_GENESIS_LEAD=185`, `S3_PAIR_LOW_CAPACITY=1,2` and the CPU partition from P5. The control uses `S3_MIXED_GAS=3000000` and no stagger flag. The staggered run explicitly sets `S3_MIXED_GAS=3300000` and `S3_STAGGERED=1`. The control releases 1/4/2/3 leaves eight seconds apart. The second mode releases 2/1/4/3 at offsets 0.25, 4.25, 12.25 and 20.25 s in each 32-second cycle. Its last eight leaves are two groups of four. The strict report rejects mistimed submissions and any non-positive block on that mode. It does not change the default stream.

Local verification covered 11 Go packages, seven packages under the race detector, eight vet targets, repeated timing and revalidation tests, and 88 Python tests. The latest reconciler reproduced both successful P5 reports and both successful P6 reports byte for byte. Lighthouse passed locked offline cargo check, three proposer clock tests and a minimal optimized development build. SDK022, legacy 8288, P0 pins and default fork selection remain unchanged.

Before release, retrieve the interrupted logs and protect the existing remote validator databases when the hosts return. Recheck the fleet and accelerator identities. Run both full patterns on the final revision with fresh isolated genesis and independent validator keys. Require every submitted wrapper at the peer, complete finality, zero waits above 12 s, zero late broadcasts, no fallback, all Silver positions and PTC duties, and positive savings on every staggered proof. Retain the separate 8 s counts and any host steps.
