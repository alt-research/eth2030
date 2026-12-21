# Silver two second genesis qualification

The implementation is in leanVM-gpu at `74c220cff03fb687e6398d1bba344e1c76cdcdc5` on `codex/silver-remote-s4`. The adapter targets [pq-silver 1fcd5ca37](https://github.com/gattaca-com/pq-silver/tree/1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8), shimvm `bc6b5ac4` and leanVM `bf2fbc09`. The VC changes require both installation with `--pace-vc` and `SILVER_VC_PACE_PREFERENCES=1` on the VC. The proving node uses `SILVER_XMSS_R3`. Default transport and strategy, SDK022, historical 8288 and the P0 profile remain unchanged.

## Reproduction

The [previous two second trial](public8288-s4-scheduling.md) had all six genesis votes in block 2 but only three at the first read. Running the new log check on the archived trial failed with the expected triplet `(0, 6, 3)` for slot, published and ready.

The VC learned 31 current and 32 next epoch proposal duties together. It immediately requested all future preference signatures. Each signer tile works through its own queue. At genesis, attestation data became available at 501 ms. The six signed votes reached the node at approximately 538, 560, 569, 637, 725 and 754 ms. A partial leaf went out at about 584 ms and completed at 651 ms. The first read at 1210 ms still saw three. The block proof for slot 2 consumed the remaining three, explaining the difference between the two audit results.

The pinned clock schedules attestations at 500 ms and aggregator positions at 1200, 1300, 1400 and 1500 ms. The last local aggregator is position three. Before its first sample Silver subtracts the 500 ms gossip clock disparity from that position's deadline. The resulting cold horizon is 1000 ms. A full six vote estimate was about 168 ms. The old reserve of two estimates plus 80 ms triggered the partial leaf before the last three arrivals. There was too little budget to rely on recursion.

## Changes

* In `gpu/silver/pacing.rs`, the optional VC gate allows four upcoming preferences per slot. It shares that allowance across duty responses and repeated polls. It stops before moving the proposal cursor and before signing or reserving a leaf. Future preferences remain in the ordered duty schedule. A backwards clock step cannot refill the budget. This can reduce advance notice to builders for distant proposals. The guard, per key signing queue, signature domains and storage formats are unchanged.
* In `gpu/silver/planning.rs`, the two predictive remote strategies can collect an incomplete committee of at most 32 positions until one full leaf estimate plus 60 ms remains. This includes the original 40 ms local verification reserve. A complete committee releases immediately when it fits. The observed six arrival times now fit before the estimated wake at 772 ms. Missing positions cannot keep moving that wake. The original deadline, position schedule, gossip allowance and verifier remain in effect.
* In `gpu/silver/audit.py`, `--two-second-genesis UNIX_SECONDS` requires a complete first read at genesis, six publications and a full earliest inclusion per slot. It checks the cold deadline, all first aggregator deadlines, the four aggregate headers and coverage of future preferences through the next proposal. The publication burst check uses observed VC timestamps. The planner limit applies when signing requests are admitted.

## Tests and scope

The installer refused a modified proposer before writing the adapter. Without the VC installation option it left the VC tree unchanged. Reinstallation with the option reproduced the built source files. The 99 VC tests passed with pacing disabled and enabled. A cross compiled restart test needed the original PR4 fixture mounted at its compiled path in the Linux VM. Both full runs passed with that fixture, including the existing leaf counter, conflicting request, restart and exhaustion tests.

Eight standalone Rust tests cover the captured cold arrival sequence, the adjacent wake boundary, a missing final vote, an expired verification budget, first request disconnect and token replacement, stale child references, slow verification and the predictive strategies. Seven Python tests cover the evidence checks including negative controls. The coordinator and sidecar passed 29 and two tests respectively. Release Clippy passed with warnings denied. The P0 vectors, separate legacy lab module and focused EL tests matching `8288|LIV3|PIP3` in execution, TxPool, Engine, payload, eth and the RPC API passed.

Each test network used a new genesis, 192 fresh validator keys, a dedicated signing directory, a 700 ms payload lookahead, three geth instances, one proving Silver node and two unmodified Silver peers. Existing signing directories were never initialized or reused. The host ran one shared Apple Metal slot, six threads per Silver worker and a warm standby. The Linux VM reached the CL sidecar via a forwarded Unix socket. A separate local sidecar and certificate carried EL traffic. EL v6 aggregates were independently verified service traffic, separate from transactions included by geth. Small leaves can finish below the GPU threshold. No result establishes a WAN latency bound or CUDA parity.

## Main run

The default predictive strategy and four signer tiles ran with two second slots. All 225 duties from genesis through slot 224 passed the first read check. All 1350 distinct positions appeared in their first eligible canonical blocks through block 226. The audit ignored four later repetitions. The VC published 900 aggregate headers and at most four preferences in any slot. Every proposer through slot 225 had exactly one preference published in advance.

At genesis, the four initial preferences were published by 89 ms. The six attestation publications completed between 549 and 607 ms. The full leaf was verified at 716.196 ms, the slowest complete aggregate in the window. This left about 284 ms before the cold horizon. The first actual read was at 1206 ms and covered six positions.

The active worker was killed before the first request and again at the boundary of slot 64. The standby returned the next verified proof in 56 and 64 ms of server time respectively. Those proofs were used in canonical blocks 2 and 66. These were process failures between requests. The socket test separately drops the first response and verifies reconnection under the original deadline. The full set of 225 canonical proofs matched service output and both peer imports. Four child references and eight GPU trees were used for canonical proofs. Service time for those proofs had a median of 62 ms and a maximum of 274 ms. The second certificate completed 300 independently verified EL calls with 16 records each.

The three nodes finalized epochs 2 through 5 on matching canonical roots. The first complete observations for these epochs were at heads 128, 160, 192 and 224. All 555 peer observations across 185 complete samples had zero sync distance, online execution and optimistic execution disabled.

The final Silver library passed all 225 tests. The VM ran 223 in groups of at most ten. The two real prover tests each ran in a dedicated process to isolate the native prover handle.

A final Metal replay with two Silver cores, the original early-tight fixture and the 7200 ms read covered 1500 of 1500 on all five reads. Silver verified all 52 merges, with 47 child references and 119 GPU trees.

## Single signer control

A second isolated network used the same binaries, one signer tile for all 192 accounts, the same two second slot length and `predict-distribution`. The last genesis attestation was published at 710 ms and the full proof completed at 778.466 ms. The first read at 1204 ms covered all six positions. All 222 positions from slots 0 through 36 were ready at their first reads and included in the first eligible canonical blocks through block 38. All 148 aggregate headers were published. This shorter cross epoch check exercises the signer backlog. It did not run to finality. The small leaves in this control used no GPU trees. The main run and the large replay provide the GPU evidence.

The [evidence index](public8288-s4-genesis.json) records both genesis states, the marker for each worker replacement, finalized roots, run settings, binary hashes and ledger digests. Full logs stay outside Git under the named run directories. The two process failures were injected in the main run only.
