# Two-slot RC3 sender and paired Builder qualification

This follow-up includes the qualification commit from #222. The additional two-slot sender and Builder sources require a separate test run and fingerprint. Merge #222 first and preserve its history.

## Roadmap integration

[PR 216](https://github.com/alt-research/eth2030/pull/216) changed four website files tracked by Hegota A and E. At `076f3b0101ceab9f280dec726a2938b355fe69d3`, the website tree matched master `7e8d8161`. Node 22 passed 18 tests, checked 425 package paths, built the production site and verified the static export. All 60 required Group E tests ran across 11 packages on Darwin arm64 with Go 1.26.8. Including subtests, 128 passed without skips. The normal and optimized Python checks each passed 182 tests.

The [A report](../../../evidence/hegota-a/verification.json) records the website and native log digests separately. The [E report](../../../evidence/hegota-e/verification.json) binds the new website files and targeted Go run. The previous [A](https://github.com/alt-research/eth2030/blob/076f3b0101ceab9f280dec726a2938b355fe69d3/evidence/hegota-a/verification.json) and [E](https://github.com/alt-research/eth2030/blob/076f3b0101ceab9f280dec726a2938b355fe69d3/evidence/hegota-e/verification.json) reports preserve the original execution evidence. This step leaves the Linux package tree, release pins and signing history unchanged.

## Current qualification after the RLPx recovery fix

The [amd64 native job](https://github.com/alt-research/eth2030/actions/runs/51091252845/job/157761567998) exposed a race in the Mode 5 test setup. A reference expanded before eviction could put the verified wrapper back in the observer pool. Later references then resolved locally, so the observer had no reason to request recovery.

The test now evicts at most one such re-admission while waiting for the sender to record a request for the original round. The sender lock protects the check and eviction against the full response. A round change or further re-admission fails the test. The 30-second deadline, final pool and proof checks, peer implementation and production defaults are unchanged.

A temporary Go overlay paused the receiver between expansion and admission until eviction. That ordering reproduced the original failure and passed after the fix. With the overlay removed, both `serve-one` and `framed-v1` passed three times each over RLPx with the native worker. Both also passed the native recovery test under `-race`.

- Tested source `cfb96123cc992b8301231ce5af7c5278fc226012`, package tree `94a837d05293ba24c0b09ef00a90a0b53edd1c0a` on Linux amd64 with Go 1.26.11.
- [Current run receipt](RLPX_RECEIPT.json) includes control log digests and independent suite results. Both binaries, vet and all 12 baseline comparisons passed.
- Default and race each completed 262 packages with 27,468 named passes and [48 named skips](../../../evidence/hegota-a/skipped-tests.json). PQ passed 233, the native sender passed 11, M0/M1 passed 86 and native M1 passed 257. Both Python modes passed 182 regressions each.
- [Initial PR 223 reports](rlpx-history/receipt.json) and [inherited PR 222 reports](qualification-history/receipt.json) are preserved separately.

## Review

The paced sender retains one staged successor separately from the pending submission. It checks fees, live nonces and exact IDs again before promotion. The paired Builder can skip a discretionary wait only for a complete, due singleton after distinct verified observations. It retains gas, age, capacity and deadline constraints. The [live cadence trial](../rc3-sender/public-01-cadence.md) used the original RC3 Builder. The new Builder was tested offline. Use the paced-capable binary for recovery when a stage exists.

Rebuilding only the paced sender overlay on the original RC3 dependencies with Go 1.26.11 reproduced the live SHA-256 `33d0ae89999c654058af93d296b1b445249a9e2014a1ce2eb6c6d5e538593053`. A build from the entire PR tree includes the modified Builder package and produced `76c56d5843bb4f8ee9950e0f1593baccea02efa77d0c055b2e962e6ef2bef4af`. Use the [documented overlay](../../operations/public8288-rc3-sender.en.md#optional-two-slot-pacing-for-public-01) to reproduce the deployment. Both use Linux amd64, CGO disabled, `-trimpath`, `-buildvcs=false` and `-mod=readonly`.

## Cause and correction

The runtime and M1 reports on master at `f739798f` had 14 stale source digests each. The verification report had 19 stale entries. Both CI checks stopped first at `pkg/core/dependency8288/public_capacity_test.go`. The test and its production counterpart were among those stale paths before either PR. The [inherited PR 222 reports](qualification-history/receipt.json) are archived byte for byte. Each qualification used a fresh execution of `tools/hegota/requalify.py` with the pinned repositories and the existing checkers.

## Initial qualification at 940dd3f7

- Source `940dd3f759c32e09e2b18429fd27b6002ca6c540`, package tree `e9edafcb2a0a5d390e35f12f4044ef0e347a46b3`
- go version go1.26.11 linux/amd64, 4,161 recorded inputs, native and Geth wrapper binaries built with the revision embedded
- [Initial receipt](RECEIPT.json) with separate log hashes, source fingerprint, builds, baseline and prior attempts
- [Default and race skips](rlpx-history/evidence/hegota-a/skipped-tests.json) are recorded separately. Optional tests do not count as passes.

| Suite | Packages completed | Named test and subtest passes | Skips | Failures |
| --- | ---: | ---: | ---: | ---: |
| full | 262 | 27,468 | 48 | 0 |
| race | 262 | 27,468 | 48 | 0 |
| pq | 8 | 233 | 0 | 0 |
| sender-native | 1 | 11 | 0 | 0 |
| m0-m1 | 2 | 86 | 0 | 0 |
| m1-native | 7 | 257 | 0 | 0 |
| queue.initial | 1 | 5 | 0 | 0 |

The first default run hit the five-second deadline in `TestVerifierContentionWaitsForLocalSlot/verify_header` during concurrent compilation and test execution. The retry separated the physical cores used for the two PRs, included an isolated queue check and reran the entire default suite with four package slots. The failed log digest is retained. No test timeout or assertion was relaxed.

The two binaries reported the expected revision. The 12 native versus upstream cases matched the locked baseline. Go vet, formatting, the pinned Solidity builds, the M0/M1 criteria and the Hegota checks passed. The normal and optimized Python suites each ran 182 regressions. The PQ run used the separate module with `-race -tags leanvm`. The sender native tests also ran with `-race` and the original RC3 package. No live node, signing vault, P0 version lock or release tag changed in this qualification.
