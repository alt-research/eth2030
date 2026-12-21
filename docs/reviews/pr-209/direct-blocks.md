# Consecutive 1,024-transaction public payloads

## Scope

A four-second slot requires sustained service of 256 transactions per second. The 60M gas test genesis can fit the 1,024 distinct one-signature users of this workload. More expensive wallets and unrelated transactions will reduce capacity. The previous [Mode 1 experiment](cold-stream.md) handled already aggregated 16-user origins. Its 64 proofs per inventory require substantial recursive work. This experiment starts from individual signed P0 transactions, with four fresh 256-record GPU inputs and one four-child merge. It dedicates both P40s and the RTX 2080 Ti to the EL. It does not measure concurrent Silver voting or the throughput of third-party Mode 1 proofs.

## Controlled setup

Use a fresh private native Lighthouse pair and the [public devnet procedure](../../operations/public8288-devnet.en.md) with P0, the policy worker, and the ordered PIP3/LIV3 pair. Set the following overrides on the paired launcher only.

- Generate the signed corpus once from the package and workload binary with `python3 -B devnet/public8288/users.py "$build" 4096 "$corpus"` from the EL module. Keep the resulting public signed input separate from validator data.
- Use `S3_BLOCK_STRESS=1 S3_STREAM=1 S3_MODE1_WAVE=mixed S3_MODE1_PRELOAD=0 SILVER_8288_BATCHES=256 P3_GENESIS_LEAD=94`. Set the existing corpus option `S3_MODE1_GROUPS` to the signed file. The explicit `S3_DIRECT_SOCKET` selects the direct decoder for this run. Leave gas and arrival overrides unset.
- Route that socket to a third pinned v6 CUDA service on the RTX with the first tenant's identity, region and generation 1. The harness checks three distinct live instance IDs. The P40s take one leaf each. The RTX takes two and constructs the root. One-use inputs go directly through AGG3 without creating selection tickets. Each lane keeps its session and local verifier across offers. Signatures enter this first tenant's proving service.
- The harness creates separate private `ETH2030_PUBLIC8288_BUNDLE_SOCKET` endpoints on the two ELs. This interface requires the paired stream configuration. Restrict it to cooperating local users handling public order flow. It is a local Builder input, outside JSON-RPC and peer propagation. The two ELs independently verify all 64 ordinary Mode 0 wrappers and the full aggregate. The existing pool remains capped at 1,024. A full inventory waits for the prior one to drain, stages against one head generation, and commits one journal update. Gas selection, execution, final statement validation and block import remain in force.
- Offers start 2.75 seconds after genesis at four-second intervals. Admission opens 3.75 seconds after each scheduled offer to avoid racing the preceding candidate snapshot. The proposer lookahead in this trial is 2,100 ms. A late GPU reply consumes the original time budget. The observer counts from the scheduled offer through the first matching canonical read on both ELs. It checks receipts, the two Lighthouse envelopes, commitments and the exact proof independently after two shared finalized checkpoints. Fresh VC keys are used on every genesis.

## Short-run controls

The initial trial on bb0a8413 paid for first-use GPU initialization and session tickets. Offers took 6.089, 5.451, 4.508 and 3.353 seconds to become ready, including queue delay. Only two 1,024-transaction blocks landed, at slots 5 and 7. The first waited 18.837 seconds through observation by both ELs. The second and fourth admissions expired. The first block spent 36.5 ms reusing its root. Staging spent 682 ms persisting on the producer and 713 ms on the other node.

For the follow-up, retain the GPU processes, use a fresh EL pair with empty caches and a new Lighthouse genesis, and require 20 actual AGG3 responses for the four batches. Reuse the public signed transactions. One-use leaves require no mutable selection state. Keep the four-second proposal cadence. Cache wire sizes only inside a single atomic pool stage and hash journal wrappers once per sort. Public stream prefix simulations clone candidate accounts on first access while the parent is quiescent. A local Apple M5 microbenchmark with 1,024 populated accounts and two touched per prefix measured 475,957 versus 1,776 bytes allocated per call. This isolates scratch state overhead only.

## Follow-up on 5d1bca84

Both ELs observed the following consecutive canonical payloads. Each consumed 50,479,104 of 60,000,000 gas. The last two columns use the same scheduled offer clock. The peer measurement ends at the matching gossip envelope import. The dual EL measurement includes the observer's polling delay.

| Slot | Transactions | Offer to root ready (s) | Builder aggregate (ms) | Peer (s) | Both ELs (s) |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 3 | 1,024 | 3.031 | 29.216 | 10.108 | 10.215 |
| 4 | 1,024 | 3.071 | 42.480 | 10.336 | 10.462 |
| 5 | 1,024 | 2.903 | 33.063 | 10.078 | 10.344 |
| 6 | 1,024 | 2.803 | 27.791 | 10.162 | 10.274 |

Each full root required five GPU requests. All 20 completed with positive tree counts, no CPU fallback and no reported local or remote cache hit. The service used LIV3 for the inline AGG3 requests. Peak sampled GPU utilization in the offer window was 100%, 97% and 31% on the two P40s and the RTX respectively. The final Builder aggregate column measures reuse after execution. Total proof size was 765,472 bytes, 96.69% below 23,126,016 raw signature bytes before other block overhead.

All four proposals came from the first Builder. The second node imported all four. Both nodes logged one exhausted redundant peer admission retry across a head change. Lighthouse logged early attestation topics without subscribers. This two-peer test does not establish lossless gossip, alternating producer performance, a process-cold latency bound or a sustained throughput guarantee.

The two Lighthouse nodes reported matching finalized epochs 2 and 3 at slots 32 and 40. The observer re-read all four canonical hashes, verified successful receipts on both ELs, matched both historical Engine responses with the corresponding CL envelopes and independently checked each proof and both commitments. The launcher exited successfully. The [retained summary](direct-blocks.json) binds the build, service, worker, signed corpus, checkpoints and per-block timings. The run directory on the EL host is `/project/p8288-full-63c5/burst02`. Keep signing history private. Only disposable service identities were retired.
