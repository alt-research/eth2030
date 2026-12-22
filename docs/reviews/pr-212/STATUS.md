# Public8288 launch review for PR 212

**Decision on 22 December 2026 UTC — hold external admission.** This review covers the opt-in P0 v6 implementation on top of [#209](https://github.com/alt-research/eth2030/pull/209). A successful merge would allow a new private rehearsal. It would not authorize public admission.

## Review findings

| Finding | Change and coverage |
| --- | --- |
| An intervening peer admission could replace a wrapper between the read-side fit check and the write lock without changing the head. | Recheck live origins under the installation lock. Retry against the original deadline. Check cancellation before starting the journal write and retain in-memory publication after a successful commit. Added a same-head conflict regression. |
| The workload imported a research package directly, failing the M1 isolation gate. | Use the existing native known-answer vector for startup. The corpus equality and warm-lane tests still check the proof and all three routes. |
| The short runs used a 60M gas limit, while the operator template supplies 30M. | At 30,000 proof gas per dependency, 1,024 one-dependency users require at least 30.72M before other costs. The ceremony now offers explicit `--full-blocks` at all four stages. Default genesis bytes remain unchanged. Local block-zero checks with the same allocation produced equal state roots and different block hashes. |
| A closed report previously trusted the saved wait and the identity of files in the archive. | Match all four waits to the dual EL observations, check the genesis and configuration digests, compare the beacon registry root and time, and require the measured test profile. Both original archives reproduced the published results byte for byte. |
| Historical tags may only exist in a local checkout. | The [guide](../../operations/public8288-devnet.en.md) fetches the RC2 tags and checks both tag objects and resolved commits against the release inventory. Publication and independent authentication of the candidate artifacts are separate release tasks. |

## What the captures establish

[Raw per-block measurements](../pr-209/full-inventories.json) refer to EL `07ca60cd`. Each of two runs used 32 fresh validators and two eth2030 instances. The two producers alternated for four slots, each including 1,024 transactions. The longest dual EL wait was 11.048 s. Mode 1 took up to 5.340 s from offer to proof including queueing, with only 135 ms of local admission slack. Builder final calls reused verified roots and took at most 35.214 ms. These runs used resident workers, the same order flow on two local sockets and a single proving tenant. Mode 1 began with existing group proofs. The evidence supports neither a cold 4K-in-4s claim nor a public throughput guarantee.

## Opening gates

| Who needs to act | Evidence required before opening |
| --- | --- |
| Release coordinator | Pin the reviewed EL, CL, lcli, verifier, coordinator, CUDA worker and deployed Sidecar per platform. Publish authenticated digests, exact gas policy, unique network identity and fork schedule. Check both EL genesis replies and both beacon roots against the approved manifest. The current isolated profile uses chain/network ID 8288002. Do not reuse the trial allocation or signer directories. |
| Consensus operators | Choose a controlled validator set or a participant-supplied registry. Pinned lcli generates all keys locally. Participant registration needs a separate ceremony. Verify custody, distinct assignments, slashing histories, restart and signer fencing. |
| EL and Builder operators | Rerun the candidate with external `eth_sendDependencyWrapper8288` ingress on one EL and propagation over `p0dep/1`. Exercise both modes, mixed traffic, pruning, peer catch-up, a reorg, restarts and unavailable verifiers. Prove canonical receipts and advancing shared finality across hosts without prefeeding both pools. |
| GPU service operators | Verify live process hashes and distinct devices. Exercise both tenants under contention, recovery and handoff, deadline cancellation and queue limits. Measure offer-to-proof, Builder final call and first-send-to-peer inclusion separately. Recheck the narrow Mode 1 admission margin. |
| Interoperability partners | Produce an independent [P0 corpus receipt](../../../pkg/research/public8288/INTEROP.md), replay blocks and demonstrate live negotiation, sync and import. Two copies of eth2030 share one implementation. |
| Network operators | Provision bootnodes, reachable peer endpoints, RPC method and rate policies, allocation and faucet rules, explorer, monitoring and incident ownership. Keep administrative and Engine endpoints private. |
| Joint trial coordinator | Complete the three 32,768-user arrival patterns with two EL GPUs and a separate Silver GPU. Reconcile every Silver duty, signing archive, device trace and finality interval using the [joint procedure](../public8288-joint.md). This gate applies to the planned joint release claim. |

## Validation scope

The candidate source is `b56a78bee2a80f01aa18efe30cae6e4c6142bbc2`. Local checks covered EL, workload and block-zero builds, 151 devnet tests, two interoperability tests, targeted Go race checks, the isolated M0/M1 checks and deployment shell syntax. No public network was started. Existing operator data, SDK022, legacy 8288 rules, P0 pins and activation defaults were retained.

[Linux receipt](RECEIPT.json) — Go 1.26.11 on Linux amd64. All 4,091 tested inputs matched the review tree. Default and race executions each completed 261 packages with 25,540 passing events, 125 named skips and 23 packages without tests. The isolated leanvm PQ race run passed 233 events across eight packages without skips. Both binaries reported the tested revision. Vet and the historical baseline passed. The Hegota evidence checks passed 182 tests in both normal and optimized Python. The [previous eleven reports](qualification-history/receipt.json) are archived byte for byte.

The skip inventory includes live CUDA recovery, handoff and width checks. Keep those gates open. No fresh live GPU trial or long campaign is inferred from the Linux suites or the read-only replay of the two previous captures.

## RC2 source distribution

The [RC2 inventory](../../operations/public8288-v6-20261222-rc2.json) binds eleven annotated source tags across eth2030, Lighthouse and leanVM-gpu. The common tag is `public8288-v6-20261222-rc2`. Use the eth2030 `-ops` tag for the guide and manifest. Use the unsuffixed tag for the EL. The CUDA worker, Silver fleet, Silver tools and archived inputs have independent tags in the private GPU repository.

Fresh shallow fetches from the three upstream repositories resolved all eleven source tags. Local staging built the EL, workload and block-zero utility from the fetched EL and passed the public8288 Go devnet tests. The research and dependency Go tests, 151 Python devnet tests, 11 GPU launcher tests and 39 Silver tests passed. Both Silver overlays applied to the pinned upstream checkout and matched the inventory. Cargo metadata resolved for the staged projects. These checks cover source distribution only. The [RC2 follow-up](../rc2-trial/STATUS.md) reproduces the historical Silver geth and a separate clean build, and records the remaining launch blockers from the live rehearsal.

Keep external admission on hold pending the platform artifact checks, new live GPU evidence and the launch gates above. No signing histories, credentials or private artifacts are part of the release.
