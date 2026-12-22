
A separate start was stopped at head zero. The lab generator used chain ID 7401195 while the new genesis used 7401196. The VC refused RANDAO reveals. The failed signing directory and partial EL trial remain separate. The new preflight matched the original successful registry, rejected the failed one at index zero and checked all 192 entries of the fresh 7401196 inventory before enabling the next VC. No previous signing database was reset.

| EL replay | Users | Proofs | Nonpositive | Bytes saved | Maximum peer wait | Maximum final call | Finalized epochs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Initial staggered | 2,048 | 38 | 0 | 4,145,912 | 7.966 s | 1.637 s | 2–13 |
| Initial sparse | 2,048 | 60 | 35 | 601,632 | 7.942 s | 1.816 s | 2–14 |
| Repeat staggered | 2,048 | 38 | 0 | 4,145,912 | 7.961 s | 1.734 s | 2–13 |
| Repeat sparse | 2,048 | 60 | 35 | 601,632 | 7.976 s | 1.813 s | 2–14 |

Each repeated trial saved the same number of bytes as its first run. Staggered used a 3.3 million initial gas limit and combined two leaves followed by one leaf four seconds later. It produced 24 proofs with 48 signatures and 14 with 64. Sparse used the 3 million gas control and waves of one, four, two and three leaves eight seconds apart. The two profiles differ in both capacity and arrival times.

| Sparse signatures | Proofs | Net bytes saved |
| ---: | ---: | ---: |
| 16 | 22 | −1,711,360 |
| 32 | 13 | −27,688 |
| 48 | 20 | +1,574,400 |
| 64 | 5 | +766,280 |

The Builder can defer a complete losing 16- or 32-signature candidate only with adequate capacity and an estimated second of margin after the next opportunity. When the projected age is already 7.6 s at the proposed slot, adding four seconds leaves only 0.4 s for transit. The measured campaigns triggered zero additional deferrals. The older 64-group sparse control reached 11.890 s. The new longer run uses more groups and has a different gas trajectory. The observed improvement does not isolate the effect of the code change. Do not claim per-block gains for arbitrary sparse arrivals.

Both configured tenants served traffic. The measured mixed aggregation calls used LIV3. PIP3 handoff and recovery were exercised separately. No EL peer admission retries were exhausted. The captures include independent re-verification of profitable finalized samples.

## Checks and limits

The [receipt](receipt.json) includes the baseline failure, aborted boot and repeated window. The repeated run used the pinned bridge from leanVM-gpu `bab9747e`, launcher `f0b75dae` and inventory checker `e9a4d2a7`. Reporting at `126bcf3b` reproduced the original verified full and mixed reports with the additional margins and proof-size breakdown. Private raw captures include all duty logs, signing snapshots, ledgers and sampled GPU activity.

The final 512-slot window passed the pinned audit from genesis. All 3,072 committee positions, 2,048 AggregateHeaders and 3,058 assigned PTC publications matched. The 512 CUDA replies had a maximum latency of 189.814 ms and minimum margin of 106.258 ms. There were no in-window reconnections. Three nodes shared consecutive finalized checkpoints 2–17. The final ledger matched the eight captured prefixes. The three pre-existing signing inventories of 9,792, 9,984 and 10,176 files were each unchanged across their respective trials.

During shutdown after the VC had exited and epoch 17 was final, the bridge logged an exchange timeout on sequence 618. The recovery probe completed. The [receipt](receipt.json) records this separately from the 512-slot window.

Local checks included macOS and Linux builds, Go tests for the public client, dependency handling, TxPool, node, backend, block, public devnet and pinned research packages, targeted race tests, vet and 168 Python tests. The live checks included tenant handoff and recovery, a real v6 nonce conflict across branches and local verifier replay.

The lab does not qualify public admission. It does not demonstrate three T4s, sustained full blocks during Silver GPU use, single-ingress propagation, the full 32,768-user campaigns or resilience to simultaneous loss of both clock transports. Keep RC2 tags and default selection unchanged.
