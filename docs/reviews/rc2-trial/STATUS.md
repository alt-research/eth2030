# RC2 deployment rehearsal on 22 December 2026 UTC

**Hold public admission.** The three-GPU run exposed an admission timeout and a net increase in proof bytes under sparse traffic. This is a bounded lab result. The [release checklist](../../operations/public8288-devnet.en.md#public-release-checklist) remains open.

The [machine-readable receipt](receipt.json) records the tested revisions, artifact hashes, measured waits, proof accounting and finality. Retain the underlying private captures separately.

## Scope and provenance

The [RC2 inventory](../../operations/public8288-v6-20261222-rc2.json) was fetched from the operations tag at `c21ed81b`. All eleven source tags, commits and pinned file digests matched in an empty checkout. The runtime remained `b56a78be`. The EL, workload and block-zero utility were built for Linux amd64 on macOS. The client hosts used copies of the digest-checked Linux Lighthouse, lcli, GPU and NuGet artifacts. This was a fresh deployment on existing machines. Existing services on other ports remained installed. The two EL GPU workers used a private SSH forward through the controller. No measurements on T4 hardware were obtained.

The lab used two P40s and one RTX 2080 Ti. New directories, tenant certificates, regions, genesis states, validator keys and guard stores were used. Only pre-signed transaction inputs were reused. The cross-compiled Go test binary and test2json ran both live recovery and handoff tests on the client host, which lacked a Go installation. Both tests passed on the new plan. The coordinator also required the v7 fixture at startup even though EL requests used v6 only.

## Full blocks

| Input | Outcome | Longest offer to proof | Longest observed dual EL wait |
| --- | --- | ---: | ---: |
| Mode 0 | Four consecutive 1,024-transaction blocks at slots 12–15, both producers, finality 2–3 | 3.211 s | 11.015 s |
| Mode 1 | Two confirmed 1,024-transaction blocks, then direct admission timed out | 5.291 s | 11.281 s for the completed pair |

Mode 0 used 765,472 proof bytes for 4,096 users. Its largest Builder final call took 31.878 ms. The mode pair failed. Only the mixed window had complete two-host GPU telemetry. The short runs used local order flow to both producers. They cannot establish single-ingress public propagation.

In Mode 1 all four GPU preparations returned. The second EL timed out on the third admission at 7.519 s. Both ELs timed out on the fourth. The second EL also logged three peer retries exhausted after head generation changes. The [socket handler](../../../pkg/txpool/public_bundle.go) starts its 7.5 s budget at accept. The elapsed time includes sequencing and state checks. The three-retry [peer path](../../../pkg/node/public8288_peer.go) is separate. The trace cannot assign the entire delay to head changes or the GPU. Capture queue, verification, head revalidation and installation times separately, then reproduce both modes with the original deadlines.

## Concurrent smoke test

The two P40s served the two EL clients with two Lighthouse beacon nodes, two VCs and 32 validators. The third card switched to an isolated Silver fleet after the EL-only burst. The paired sparse smoke used the first 64 signed groups of the locked corpus, 3M gas and a 100 s lead. All 1,024 users finalized across 32 proof blocks. Lighthouse checkpoints advanced through epochs 2–7. Peer wait peaked at 7,938.936 ms with zero waits over 12 s. The longest final call was 1,701,748 µs. All 13 new final aggregations used LIV3 across the two tenants. The test cannot establish sustained PIP3 operation. The workload verifier reproduced the saved sample commitment. Both closed Lighthouse signing databases matched the 23/9 split.

| Signatures per block | Blocks | Raw signature bytes minus proof bytes |
| ---: | ---: | ---: |
| 16 | 13 | −1,010,352 |
| 32 | 6 | −14,736 |
| 48 | 13 | +1,022,424 |
| Total | 32 | −2,664 |

The comparison covers proof bytes only. Inspect the low-volume deadline and gas policy before repeating the sparse run. Retain the 12 s wait gate, the 5 s final-call gate and the positive net savings gate.

## Silver finality and signing history

Three ARM64 geth instances ran with three Silver beacon nodes and one VC on a fresh two-second network. The rebuilt geth binary matched the historical digest. The GPU fleet passed four public preflight proofs and the Silver prover became ready 51 seconds before genesis.

The first 256 slots covered the complete sparse smoke window. The reconciler matched 1,536 committee positions, 1,024 aggregate headers and all 1,532 scheduled PTC publications. PTC counts deduplicate validator indices for each slot. There were 261 CUDA replies and no reconnects in this window. The minimum measured response margin was 113.643 ms. All three peers agreed on finalized epochs 2 through 9. The 289-row tail reproduced the original 258-row inclusion prefix byte for byte.

The stopped VC passed monotonicity checks for 1,344 guard records across 192 keys. This run used fresh state. The first guard snapshot was taken at slot 20. An in-run and a post-stop digest of 9,408 pre-existing leaf files matched. A pre-genesis baseline for this invocation was unavailable. Capture that baseline before key generation for a full release trial. The Builder clock trace showed no measured step in the overlap. The VM time service remained active but reported unsynchronized. The bridge sampled both clocks. A clean synchronization check remains open.

## Reporting checks

The GCP T4 profile is an offline reporting option. Both report modes retain the historical lab layout by default. The new checks reject repeated UUIDs, changed worker assignments, missing activity, time gaps, other device models and mixed layouts. Raw UUIDs stay in the private capture. The 155 Python tests passed both normally and with optimization enabled. The public8288 devnet and research Go tests and local workload build passed. These checks do not establish CUDA performance on T4 hardware.

## ARM64 execution client

The [reproduction script](reproduce-geth.sh) retrieved upstream geth `cdc57cb556ea12251971d2a222376ba993d84c96` and the preceding v1.17.11 tag. A pinned Go 1.27.5 Alpine container built both variants. The ordinary checkout gave `vcs.modified=false`. Two independent build caches yielded the same clean binary. Applying the pinned Docker context exclusions removed 495 test files and the tests/testdata gitlink from the build context. Git then reported a modified workspace. This reproduced the historical ARM64 binary byte for byte. All three Silver ELs ran that reproduction. The historical artifact was left untouched. A new container also passed both digest checks with the checked-in script.

## Remaining launch gates

1. Repeat the full Mode 0 and Mode 1 pair with complete telemetry. Resolve Mode 1 admission and retry exhaustion. Demonstrate external RPC ingress to one EL and peer propagation.
2. Qualify three identical T4s on GCP. Keep two dedicated EL lanes and a separate Silver lane, verify the driver and actual workload margins and repeat all three 32,768-user patterns. The short smoke does not measure a full release window. No T4 speed equivalence is inferred from the lab run.
3. Rehearse restart, reorg, failover and cold recovery against the release binaries. Supply an independent client replay, public network identity, reviewed allocation, custody process, authenticated artifact distribution, discovery and operator services as specified in the [launch review](../pr-212/STATUS.md).
