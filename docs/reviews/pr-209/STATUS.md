# Public8288 master alignment

## Full inventories on 21 December 2026 UTC

The [deployment guide](../../operations/public8288-devnet.en.md#four-consecutive-full-blocks) and [closed-run records](full-inventories.json) supersede the single-producer result for the short test. Use EL and workload `07ca60cd`, offline checks `c5874f93`, Lighthouse `61e72a58`, coordinator `020d0412` and CUDA worker `2554692b`. Both trials used two P40s and one RTX 2080 Ti on the first tenant, two EL/BN pairs, 16 validators per VC, fresh registries and no Silver workload.

| Input | Slots | Max offer to proof | Max Builder final call | Max dual EL wait | Max peer envelope wait | Proof savings | Finalized epochs |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- |
| Mode 0 | 6–9 | 3.093 s | 35.214 ms | 11.048 s | 10.833 s | 96.69% | 2 → 3 |
| Mode 1 | 12–15 | 5.340 s | 29.107 ms | 11.044 s | 10.801 s | 96.68% | 2 → 3 |

- The initial recursive trial missed the first target. Serial wrapper checks followed the GPU work. Overlapping those checks alone still produced slots 6, 7, 9 and 10. Peer persistence for block 7 took 1.554 s. The slowest dual wait was 15.243 s. Both failed runs remain separate from the two accepted captures.
- Split Mode 1 framing overlaps verification with remote proving. Each local ingress now allows one following inventory to verify while the previous request waits to install. Ordered admission rechecks the head and fork settings and persists the complete group. No new public wire mode or activation default was introduced.
- Each accepted trial had 3 fresh probes and 20 workload AGG3 calls with no CPU fallback or cache hits. Both producers used full candidates. Seven peer admission retries across both trials recovered without exhaustion. The admission margin in Mode 1 was only 135 ms. The two-node network still emits low-peer warnings and a pre-genesis timer warning.
- Eight Go package suites, targeted node tests, five targeted race suites and 148 Python tests passed. Both Linux amd64 binaries were built locally. Closed, checkpointed VC archives matched all 64 distinct validator identities across the two runs. The checks do not count all Silver duties or qualify the long mixed workload. SDK022, legacy 8288, the P0 lock and pre-existing signing histories remain unchanged.


The draft incorporates master `3208ac8a` after [PR 210](https://github.com/alt-research/eth2030/pull/210). Commit `3b5077df` preserved both histories in the two root trackers. The only package changes relative to the previous PR 209 head `12a0d813` are the finality pipeline and its tests in `f9f33156`. The P0 profile, SDK022, older network configuration, activation defaults and signing histories are unchanged.

## Concurrent finality

The [upstream race job](https://github.com/alt-research/eth2030/actions/runs/50761504736/job/156641774938) reported concurrent reads and writes of the slot vote count. On Linux amd64, 35 repetitions of the existing concurrent submission test reproduced the race against the merged source. The threshold check could also let concurrent callers execute the same finalized block more than once before a result was published.

The fix reserves the current execution attempt per slot and snapshots the timing and vote count under the pipeline mutex. Callers that observed the same threshold wait for completion without holding the global lock. A failed attempt releases the slot for retry. Finality is published once, and the callback runs after the lock is released. Pruning defers an executing slot. The voting threshold, BLS verification, block execution and [EIP-8025 proof checks](https://eips.ethereum.org/EIPS/eip-8025) retain their existing policy.

The corrected build passed 35 repetitions under the race detector, covering concurrent voting, a failed execution followed by successful retry, a reentrant callback, independent slot progress and pruning during execution.

## Requalification on 21 December 2026

Linux amd64 used Go 1.26.11 with 4,070 inputs checked against the local tree. The complete ordinary and race suites, isolated PQ suite, builds, vet and baseline ran in parallel under a six-minute wall-clock cap. The run finished in 319 seconds. All binary, log and input inventory hashes were checked after transfer. The [receipt](RECEIPT.json) identifies the tested commit and outputs.

| Check | Outcome |
| --- | --- |
| Main Go module, default | 25,511 passing events across 238 tested packages, 23 packages without tests, 122 named skips |
| Main Go module, race detector | Same package and event counts, zero failures |
| Nested PQ module, race detector and leanvm tag | 233 passing events across eight packages, zero skips |
| Native and upstream wrapper builds | Both reported the expected source revision |
| Historical baseline and vet | All 12 baseline cases unchanged, vet passed |
| Local macOS verification | Native EL and block-zero builds, pinned block-zero hash and 125 Public8288 Python tests passed |

The two additional skips compared with PR 204 were `TestPublicPairLiveRecovery` and `TestPublicPairLiveHandoff`. The previous eleven reports are archived [with their original digests](qualification-history/receipt.json). The Group A and M1 checks use the new source inventory and complete execution logs. This includes the two finality pipeline files changed after the master merge.

The 125 Public8288 Python tests passed. The evidence checker suite also passed all 182 tests in normal and optimized Python. The two previously failing source checks now pass locally.

## Release scope

Public admission remains on hold. The [operator guide](../../operations/public8288-devnet.en.md) covers the independent client, public genesis, signer custody, peer and infrastructure checks. The live CUDA recovery and handoff tests require separate routes. No devnet, live GPU campaign or signing service was launched in this review. The [joint qualification](../public8288-joint.md) remains separate.

## Post-merge P0 rerun

GitHub merged #209 as `6a7a12403e67b84787236f9daabd80002f6cd149`. The tree matches the reviewed `7abf5725`. The private campaign `cuda-p0-6a7a1240` uses the merge as its EL source, the existing v6 service `020d0412c51e32bd374d0659f29e8b89d0728979`, the existing Lighthouse build and the unchanged P0 package. The relay change is in the separate Silver worktree at `327f5699f` with stricter receipt checks at `bab9747ea`. No protocol lock or network default was changed.

Two old Cargo build caches on the 2080 Ti host were reclaimed, increasing root space from 12 to 34 GiB. The run uses the separate /project volume with 236 GiB available at staging. The Silver VM data disk was expanded to 60 GiB. Fresh 192-key sets were generated for two independent Silver windows. The first manifest covers 8,448 previous signing files.

Both P40 coordinator and worker executable hashes matched the pinned v6 profile. The four live Linux relay executables matched `5181e9ada34d53e9addc88e5cde39f9826b1fe48a4bc84ae0567d41b823e6a75`. TestPublicPairLiveRecovery and TestPublicPairLiveHandoff passed on the merge, and the four Silver preflight proofs verified. The first 64 slots passed strict reconciliation with 384 positions, 384 PTC publications and no sequence reset. This checkpoint does not qualify the joint campaign.

### Source candidate public8288-v6-20261221-rc1

The [English deployment guide](../../operations/public8288-devnet.en.md) and [reference inventory](../../operations/public8288-v6-20261221-rc1.json) cover the merge, minimal Lighthouse, the CUDA v6 coordinator, the protocol 9 Silver fleet and the instrumented Silver relay. The source tags select the tested commits in their own repositories. The separate eth2030 operations tag selects the documentation. The inventory digest is `8fd156f8defa07354155cd718d8ff860bd4dda48f675b883061dc202f82a8bc9`. These local annotated tags do not authorize a public genesis or image publication.

The post-merge sparse EL trial finalized 32,768 users at epoch 206. Both tenants recorded zero final calls above five seconds. The 5,120-slot Silver checkpoint matched 30,720 committee positions and 30,639 PTC duties with no relay reset. Full joint qualification is tracked separately.

### RC1 qualification paused on 21 December 2026 UTC

Public admission stays on hold. The three EL patterns each finalized 32,768 users, with no final aggregation over 5 seconds. Joint qualification failed. The following rows describe the completed EL trials only.

| Pattern | Final epoch | Proof blocks | Blocks without savings | Net bytes saved | Peak peer wait | Transactions over 12 s |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Sparse | 206 | 828 | 427 | 36,713,192 | 8.016 s | 0 |
| Staggered | 205 | 614 | 0 | 72,781,632 | 8.034 s | 0 |
| Irregular | 205 | 1,051 | 905 | −3,943,744 | 19.152 s | 1,584 |

The irregular trial used seed 8288. The 76 blocks with late transactions comprised 48 blocks with 16 late transactions out of 32, 23 with 32 out of 32, and five with 16 out of 16. Block 44 had the longest wait. All 24 failed final timing events were followed by subtree cancellations. Their scheduled slots mapped to 20 blocks with 32 transactions and four with 48. None of these slots carried a late transaction. This establishes a timing correlation only.

The first 7,168-slot Silver duty audit passed with no session reset. The collector ran again after closing and replaced six early snapshots with copies of stopped state. The last online and stopped preference slots were also equal. Retain this evidence as failed. The prior 8,448 signing files were unchanged. A one-shot collector with exclusive snapshot creation and an earlier final online capture passed the independent 4,096-slot Silver check for irregular traffic, including 24,507 PTC publications and finality through epoch 129. The EL wait gate still failed. The replacement sparse run was stopped at operator request after 145 submitted groups. All 8,832 earlier signing files matched the pre-run manifest. No partial capture can qualify a release.

## P0 adaptive capacity and pinned service comparison

The new paired tenant plan leaves both Builders on independent adaptive limits. A live plan with the old fixed flag or a stale capacity environment override fails validation. The RC1 irregular archive still passes the original plan and profile binding check and fails if labeled adaptive. Each new qualification must observe a normal window for both Builders. The historical joint qualification remains failed.

Replaying the gas and time budget of block 44 in a synthetic four-group planning test selected 64 transactions, 32 under pressure, and 64 after recovery. Both core package suites passed. Targeted race tests, the paired devnet and node checks, the local eth2030 build and 131 Python tests passed.

[Three-device comparison](p0-gpu-compare.md) and [raw results](p0-gpu-compare.json) cover 24 verified Revision 3 requests for complete batches. The locked v6 worker lacks several v7 CUDA optimizations. Neither profile met four seconds at 4096 signatures. This comparison isolates service performance. The adaptive Builder has not yet completed a fresh mixed EL/CL/VC qualification.

## Experimental v6 CUDA comparison

The [three-device comparison](p1-gpu-compare.md) and [captured matrix](p1-gpu-compare.json) cover the isolated policy-f128 build in leanVM-gpu `2554692b7`. Each board passed the CPU comparison and both hosts reproduced the same registry. All 24 verified roots matched their P0 proof digests. The v6 median at 4,096 signatures improved from 18.617 to 5.730 seconds. All three trials exceeded four seconds. Even the v7 control took a median 5.208 seconds. The large cold batch remains outside the five-second service budget.

The qualification used two P40s and one RTX 2080 Ti. The experiment resolved device memory pressure with per-worker cache limits and used packed transfers only on the narrow PCIe link. The temporary services and credentials were retired. No active worker registry, release manifest, default, SDK022, signing history or protocol lock changed. The mixed-load release gates remain open.

## RC1 latency investigation

The [closed-log analysis](rc1-latency.md) reproduces the 99 late groups from 76 payloads. The last observed opportunity for each group was one of 73 slots with 48–112 pending transactions and both work units consumed by 32 due transactions. The [replay](rc1-latency.json) found no overlapping cancellation in those groups' waiting slots. A four-group FIFO model cleared this queue within the time bound. This is a sensitivity result only. The adaptive two-P40 service still needs mixed-load qualification with Silver on the third GPU.

## Adaptive paired service trial

The opt-in CUDA worker has its own executable and manifest checks. Live deployments and closed archives must agree on the worker and adaptive capacity. Healthy Builders can prepare disjoint pairs under the existing speculative lease. A foreground cancellation is tracked separately from a final AGG3 failure. The five targeted Go packages and 136 Python tests passed locally. Live evidence is tracked separately from release qualification.

## Native preemption and adaptive replay

[Trial results](adaptive-pairs.md) and [capture digests](adaptive-pairs.json) cover two P40s, 28 verified recursion trials, live disconnect and partner handoff, ten forced native verifier preemptions and two independent 512-user EL/CL/VC runs. The second run reached finalized epoch 4, with maximum aggregation 942 ms, maximum peer wait 10.184 s and no capacity reductions. Five Go packages, targeted node tests, race checks, 138 devnet Python tests and four RC1 capture tests passed. Replaying all three RC1 traces through the cold Go planner left zero pending or over-deadline users. Full three-pattern live qualification with Silver remains outstanding. The P0 lock, SDK022, historical 8288 path, fork defaults and signing histories are unchanged.

## Three-GPU adaptive qualification in progress

Runtime source `41afb79819d5fd94b8c9bdd4172b45734ce1a403` passed the paired live recovery and handoff checks before the first trial. The two P40 processes use the explicit v6 policy worker. Silver uses the independent RTX 2080 Ti fleet and new validator material. The run records a baseline of 9,024 prior leaf files. Results remain provisional until the closed chain and Silver evidence have been reconciled. The deployment guide now selects the matching bundle when checking the worker override.

## Short large-block stress result

Scope changed to a short two-burst test. The three 32,768-user runs remain open. [Block evidence](large-block.json) covers a fresh paired Mode 1 network with 4 s slots and two P40s alongside a separate 2 s Silver network on an RTX 2080 Ti. The EL runtime stayed at 41afb798. The opt-in harness was built at 0b3dcc24.

- The first block included 1,024 successful transactions from 64 prepared groups of 16. Both ELs agreed on the block and receipts. Both Lighthouse nodes agreed on the envelope and later finalized a checkpoint at slot 16. The block used 50,479,104 of 60,000,000 gas. The proof saved 5,589,568 bytes (96.68%) relative to signature bytes alone. Peer envelope import took 701 ms from slot start.
- Each Builder prepared the batch before genesis. Preparation took 7.710 and 9.149 s excluding queue time. The 49.335 ms final call hit the prepared result. All 18 nonempty blocks had final aggregation calls below 5 s (maximum 1.144448 s). This does not establish a sub-5 s cold proof.
- The second 1,024 transactions arrived over 7.201 s and landed in 17 blocks of 48 or 64. The planner selected three or four cold groups within its remaining budget despite hundreds of pending candidates. The live burst saved 2,303,880 bytes but **failed** the 12 s target. From submission to peer envelope import, 864 transactions exceeded 12 s, p95 was 58.054 s and maximum was 61.333 s. The checkpoint captured by the independent verifier does not cover the last slot (19).
- The original observer failed its local replay on block 1 due to a 512-entry cap. A separately built verifier at bfacabbf checked all 18 blocks using the scheduled inventory bound for multi-user replay. The original observer did not complete. Go devnet tests and 139 Python tests passed across the harness changes.
- Silver reconciled 2,304 voting positions over the first 384 slots. All three nodes reported finalized epoch 11 before shutdown. The guest lacked confirmed external NTP synchronization. This short run does not certify a long soak. The 9,024 prior leaf files matched their baseline. SDK022, legacy 8288, P0 versions and protocol defaults were unchanged.

## Cold stream short check passed

The [two-wave review](cold-stream.md) and [machine-readable evidence](cold-stream.json) record 2,048 successful transactions on 31b10a2f with two cold P40 workers, independent Silver duties on the RTX 2080 Ti and the explicit public exchange. Two three-slot runs peaked at 624 and 448 transactions per block. Maximum send-to-peer wait was 10.955342 s, p95 was 10.388185 s and zero exceeded 12 s. Peak final aggregation was 1.661081 s. Both ELs and both Lighthouse nodes agreed at the head. No new Lighthouse finality claim was made. Silver reconciled 544 slots and reached finalized epoch 15. All 9,216 earlier leaf files matched after shutdown.

The six Go package suites, targeted race tests for the stream, relay, node and pool, 141 Python tests and the Linux amd64 builds passed. SDK022, legacy 8288, P0 pins and protocol defaults remain unchanged. The separate three-pattern release qualification stays open.

## Consecutive full direct blocks passed the short trial

The [controlled experiment](direct-blocks.md) on 5d1bca84 included all 4,096 transactions in slots 3 through 6. The maximum dual-EL observation delay was 10.463 seconds rounded up to milliseconds. Peer gossip import reached 10.336 seconds. Lighthouse finalized epochs 2 and 3. The [evidence](direct-blocks.json) includes the failed control, all four final block hashes, binary digests and measured GPU activity.

Seven Go suites, targeted race tests, 142 Python tests and both Linux builds passed. Retain the Mode 0 local ingress as opt-in. Mode 1 throughput, cold worker startup and alternating producers remain separate acceptance targets. SDK022, legacy 8288, signing histories, P0 pins and protocol defaults are unchanged.
