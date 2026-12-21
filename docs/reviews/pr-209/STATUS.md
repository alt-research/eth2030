# Public8288 master alignment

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
