# Signed 8288 forks and Silver vote retries

On 19 December 2026 two local Lighthouse networks exercised real signed 8288 wrappers with the remote CUDA service. The second ran concurrently with a separate two-second Silver chain, an actual Silver VC and four mixed v6/v7 streams. The [machine-readable capture](public8288-signed-reorg.json) records both branches, receipts, proof hashes, per-node selections, finality and test source revisions. All signing state remains private.

## What this test added

The [4096-slot run](public8288-silver-clock-4096.md) covered sustained load, eight wall-clock crossings and a VC restart. Its signed traffic generator exited through the soak path before the fixed-vector partition scenario. The future-vote HTTP fallback never fired during that run. Here the devnet runner accepts an explicit signed partition mode and an isolated Silver test endpoint induces two complete indexed rejections. Client consensus rules, SDK022, legacy 8288, the P0 profile and defaults are unchanged.

The first partition attempt missed its target. EL1 received the contested wrapper at 03:06:58.584 and its inventory was ready at 03:06:59.138, after block 4 was already accepted at 03:06:59.042. Only the other branch held the transaction. The harness now verifies the first proof before selecting a split and submits within the first 1250 ms of a four-second slot. Both branches must include the contested transaction at equal execution height. The original failed trial was excluded.

## Two signed partition trials

The two ELs remained linked over p0dep while the consensus peers separated. Each trial used four Mode 0 wrappers containing 16 public test signatures each. The signed P0 wallet uses HASCLAIM. The verifying workload independently reconstructs the exact sorted dependency union, transaction hashes, both commitments and the v6 proof. It compares canonical receipts, Engine V3 bytes on both clients and the matching Lighthouse payload envelopes. The minority EL and BeaconNode restart on their original stores while the VCs retain their signing databases.

| Observation | LIV3 then PIP3 | PIP3 then LIV3 |
| --- | ---: | ---: |
| Last common slot before split | 3 | 11 |
| Competing slots with the same transaction | 4 and 5 | 12 and 13 |
| Converged slot | 7 | 16 |
| Agreed slot after observer restart | 12 | 21 |
| Slot containing both new wrappers | 15 | 24 |
| Independent peer admissions | 4 | 4 |
| Shared finalized epochs | 2–5 | 2–5 |

In both trials node 2 switched branches. Its displaced proof still verified by the old execution block hash after restart. Both post-restart wrappers were included in reverse submission order. The verifier reconstructed 32 claims in actual block order. The first pair logged three proof trees and the second reused the same proof digest with zero new trees. Session labels denote configured inventory routes. The clients can complete a selection over LIV3 after PIP3 preparation.

The reverse trial first changed one byte of the final signature while retaining the RLP and dependencies. The RPC returned the explicit invalid-public-input-or-proof error. Neither EL exposed a transaction or receipt. The original signed wrapper then passed admission and finalized. The forward trial used the harness before this negative check was added. Both captures passed the final branch and selection checker.

## Live Silver fault window

One 2080 Ti served Silver v9. Two P40s handled the signed Builder requests and four mixed streams. Automatic guest synchronization stayed enabled. At slots 16 and 48 the loopback fixture returned a complete indexed future-slot rejection for one attestation and one PTC batch respectively, before forwarding any bytes to the node. Only the first response for each batch was synthetic. The real VC resent each body exactly once in its own slot with identical SHA-256. The real node validated the retry. No vote was fabricated by the fixture.

Duties 0 through 127 had all 768 committee positions on first read and in the corresponding duty-plus-two blocks, 767 PTC publications against deduplicated per-slot counts and 512 aggregate headers. The latest complete merge took 848.103 ms from slot start. The GPU supplied 132 replies with a minimum measured margin of 124.097 ms. Four concurrent streams verified 344 proofs across 86 rounds with a maximum send interval of 3012.756 ms. The signed fork test deliberately spaces transactions around a partition. Its timing is not a measurement of sustained five-second P0 cadence.

The three nodes finalized epochs 2 through 5. The 130 rows covering genesis through the last inclusion matched the second read after finality. All 1344 records advanced or retained their compatible state. The earlier 4992 signing files retained their checksums. The stopped guest has 5184 signing files. Both GPU hosts returned 13 health samples with zero service restarts. The three CUDA services remained active.

## Replay

For signed partitions use the existing public8288 CUDA harness, both authenticated relays and the pinned bundle. Set `SILVER_8288_REORG=1`, `SILVER_8288_BATCHES=4` and either `S3_SESSIONS=liv3,pip3` or `S3_SESSIONS=pip3,liv3`. Use fresh data directories. The standard soak and the original fixed-vector test remain available without the new flag.

For the Silver trial, the VM used a local fixture with a fixed genesis path. The portable `gpu/silver/vote_fixture.py GENESIS_JSON` accepts the same isolated chain ID and exposes port 15061 to the VC, forwarding to port 15051 on loopback. The portable extraction was unit tested separately. The capture identifies the exact deployed fixture and the portable version by different hashes.

Replay private Silver records with `python3 -B gpu/silver/retry_audit.py RUN LAB EVIDENCE` from leanVM-gpu. For each signed partition, call `signed_reorg.check_trace` with the corresponding JSON entry in `partitions` from the ETH2030 devnet script directory. Proof verification runs live, while the offline check binds the captured digests and observations. The earlier continuous run, process restart and 2084-transaction captures also replayed byte for byte.


The local suites passed 36 Silver audit tests, 12 mixed-stream tests and 23 EL harness tests. The devnet, research and core public8288 Go packages passed. A separate targeted run recorded 218 passing Go tests and subtests across nine packages covering 8141, 8288, HASCLAIM and Mode 5. The trial reused the verified deployment binaries from the previous qualification. It did not change the runtime implementation or exercise off-site network conditions.
