# Silver scheduling and vote coverage

## Scope

The implementation is in leanVM-gpu on `codex/silver-remote-s4` at `c9632a3e87ca4a1aec7faa46b7f3156f026906ca`. It targets [pq-silver 1fcd5ca37](https://github.com/gattaca-com/pq-silver/tree/1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8), shimvm `bc6b5ac4` and leanVM `bf2fbc09`. The installer checks the original module, prover client, planner and dependency revisions before applying its hooks. Silver still selects `predict-merge-time` by default. The timing changes require `SILVER_XMSS_R3` and apply to aggregate proofs under the two predictive strategies. The operator must still opt into XMSS v9 with the worker hash. P0, EL signing, SDK022 and legacy 8288 are unchanged.

## Review findings and changes

1. **High. Partial last merge.** In the [prior S4 replay](public8288-s4.md), three votes arrived after the default planner had sent the last merge of slot 1. All remote operations succeeded, so a count of successful requests concealed the missing votes. An upstream hold reserves one ticker step. A delayed wake can lose the remaining fit budget. In `gpu/silver/planning.rs`, `start` advances held work by up to 80 ms and `collect` combines small additions against a fixed first wake. The collection limit is half the planned cost, capped at 120 ms. It ends sooner for a full batch or a shrinking horizon. The original duty cutoff and local verification still apply.
2. **High. Forecast split.** An intermediate Metal run selected only one of two waiting votes with 1498 claims already covered. It returned 1499. In the distribution strategy, `finish` lets Silver consume a tail of at most 32 in one merge if the remaining budget after dispatch margin fits the full estimate but less than three estimates. The normal forecast still governs larger batches and ample budgets. A two vote boundary test covers the exact fit and the adjacent refusal case.
3. **High. Small committee and signer delay.** An initial leaf can spend its remaining time reserving a recursive merge for a committee that fits in one pass. The remote planner estimates a full leaf for up to 32 positions and releases complete committees immediately when they fit. Under two second slots with one VC signer tile, epoch work also delayed the source votes. The first reads at 32, 64 and 96 covered 1, 1 and 0 despite six publications at each. A proof scheduler cannot recover an input that has not arrived. The controlled networks below use four stock signer tiles with 48 fresh keys each. No VC code, leaf state or signing rules changed.
4. **High. Mixed queue.** An earlier certificate turn could start a long EL job before a much closer CL cutoff. In `services/profiles/src/scheduler.rs`, `Queue::pick` orders urgent work by deadline if a Silver duty is eligible on one shared GPU. A waiting final enters the aged queue after three bypasses. Certificate rotation, round and background aging, checker lanes and EL only ordering remain. A running kernel is nonpreemptible. A stopped EL prover can still exhaust a waiting duty's budget.

## Real Metal replays

The host used Apple Metal and an arm64 Linux VM. The VM reached a local mTLS sidecar over a forwarded Unix socket. The coordinator served v6, v7 and XMSS v9 with one shared GPU slot and six threads per Silver worker. Each invocation of `pq_replay` used two cores and the standard 7200 ms read. The late fixture contains `votes=1500` followed by `600:0,2600:96,5500:99.75,5900:100`. The table sums five independent slot reads per invocation. All requests settled and Silver verified every returned proof.

| Arrival curve | Strategy | Votes | Merges | Child references | GPU trees |
| --- | --- | ---: | ---: | ---: | ---: |
| early-tight | predict-merge-time | 7500/7500 | 44 | 39 | 103 |
| early-tight | predict-distribution | 7500/7500 | 60 | 55 | 152 |
| late | predict-merge-time | 7500/7500 | 48 | 43 | 114 |
| late | predict-distribution | 7500/7500 | 65 | 60 | 165 |

The earlier S4 results on the first curve were 7497 votes in 58 merges with 126 trees under the default strategy and 7500 in 77 with 183 trees under the distribution strategy. The first corrected default run reached 7500 in 54 merges with 123 trees. These counts vary with timing. The four final runs cover 30000 replayed positions, including reuse of the same fixture across strategies.

## Failure and concurrency checks

The release suites passed 29 coordinator and two sidecar tests. Clippy passed with warnings denied. Five standalone adapter tests and six audit tests passed. The pinned Silver library passed all 225 tests. To fit the VM, 223 ran in groups of at most ten with one test thread. The other two need real proofs. They passed separately with two cores and the worker's signed fixture. The underlying prover permits only one handle per process.

A 32 request burst tested tenant admission, cancellation and draining. Eight simultaneous Metal streams over two certificates used four EL sessions and four Silver sessions. Eight EL results verified independently and all four recursive outputs matched across referenced and expanded children. The service rejected an expired duty while an EL process held the sole GPU slot. Both tenants subsequently completed work. A killed Silver worker, reconnect, unavailable child reference, replay of a full child, wrong profile and mismatched claims were exercised. EL selective FIN3, reselection, isolation, expiry and cancellation passed.

## Network checks

Each isolated network used one adapted node, two stock verifying peers, three geth instances and a stock VC with 192 new validators. The coordinator used a separate certificate for EL work. Each v6 call aggregated 16 signed records and underwent independent local verification. These calls exercise the service alongside the chain. They are separate from transaction inclusion in geth.

The audit matches all three canonical roots, nonoptimistic execution, attestation heads, proof hashes and both stock peer verdicts and Gossip imports. It checks six publications and the claims available at the first aggregate read. It counts each committee position only in the earliest eligible canonical block at duty slot plus two. It requires at least three consecutive nonzero finalized epochs with matching canonical checkpoint roots, zero sync distance, EL online and no regression.

### Two second slots

The intermediate adapter before the distribution specific correction used the default strategy with 700 ms payload lookahead. All 1350 positions from slots 0 through 224 appeared in the first eligible blocks. The audit ignored six additional inclusions one slot later. First reads covered 1344 of 1344 after genesis. The genesis read covered three of six. Four signer tiles removed the epoch boundary delay in this run. The final service provided all 225 canonical proofs from blocks 2 through 226. The second certificate completed 70 verified v6 calls. Terminating the active worker between requests produced a successful standby result in 68 ms, used in block 23. The three nodes agreed on consecutive finalized epochs 2, 3, 4 and 5. The 186 complete samples had no optimistic execution, offline EL or sync distance.

### Three second slots

The final binary used the default strategy. Silver rejected the original 700 ms payload lookahead before the first node started. A new isolated genesis used 1050 ms to keep preparation in the allowed phase. The VC and four signer tiles used fresh keys. This run explicitly required a complete first read at genesis. The service completed 384 independently verified v6 calls, 358 of which started after genesis. The active Silver worker was terminated between requests. The warm standby produced the proof in block 24 with a 78 ms server time. The coordinator replenished its standby. The audit found no failed verdict, refused worker call or logged node error during the qualification window. Initial connection attempts while geth was starting and inability to raise thread priority caused startup warnings.

For slots 0 through 192, the first reads and first eligible canonical inclusions each covered 1158 of 1158 positions. Five later repetitions added no credit. All 193 proofs matched the coordinator and both peers through block 194. Server time for canonical proofs had a median of 60 ms and a maximum of 242 ms. Five proofs used child references and ten GPU trees in total. All 237 complete three node samples showed online execution, zero sync distance and no optimistic execution. The first matching finalized checkpoints for epochs 2, 3 and 4 were observed at heads 128, 160 and 192.

### Reproduction and limits

See `gpu/silver/README.md` and `gpu/silver/audit.py` in the implementation checkout. The [evidence index](public8288-s4-scheduling.json) binds the fixture runs, source revision, binary digests, genesis files, checkpoint roots and raw log digests. The two second network used the intermediate Silver binary listed under that run. The final binary produced all four replay rows and the three second run. The coordinator and worker digests are common. The private local evidence directories are named after each run. Logs, credentials and signing directories stay outside Git.

The Go package `research/public8288`, the separate `research/pq8288` module, and tests matching `8288|LIV3|PIP3` in execution, TxPool, Engine, payload, eth and the RPC API passed. Twenty repetitions of the mixed queue burst passed. A modified upstream planner was rejected by the installer. Reinstallation from the pinned tree matched the compiled source tree.

This qualification covers a controlled local Metal service and three clients on one VM. Small XMSS leaves can fall below the GPU threshold. The replay checks require actual GPU work. The test cannot establish zero loss for arbitrary arrival times, WAN delays, sustained overload, another VC topology, CUDA or a public network. The incomplete two second genesis read remains a reason to distinguish first reads from on chain inclusion. No default changes follow from these measurements.
