# Two-slot RC3 sender and paired Builder qualification

This follow-up includes the qualification commit from #222. The additional two-slot sender and Builder sources require a separate test run and fingerprint. The previous reports below are those of #222. Merge #222 first and preserve its history.

## Review

The paced sender retains one staged successor separately from the pending submission. It checks fees, live nonces and exact IDs again before promotion. The paired Builder can skip a discretionary wait only for a complete, due singleton after distinct verified observations. It retains gas, age, capacity and deadline constraints. The [live cadence trial](../rc3-sender/public-01-cadence.md) used the original RC3 Builder. The new Builder was tested offline. Use the paced-capable binary for recovery when a stage exists.

Rebuilding only the paced sender overlay on the original RC3 dependencies with Go 1.26.11 reproduced the live SHA-256 `33d0ae89999c654058af93d296b1b445249a9e2014a1ce2eb6c6d5e538593053`. A build from the entire PR tree includes the modified Builder package and produced `76c56d5843bb4f8ee9950e0f1593baccea02efa77d0c055b2e962e6ef2bef4af`. Use the [documented overlay](../../operations/public8288-rc3-sender.en.md#optional-two-slot-pacing-for-public-01) to reproduce the deployment. Both use Linux amd64, CGO disabled, `-trimpath`, `-buildvcs=false` and `-mod=readonly`.

## Cause and correction

The runtime and M1 reports on master at `f739798f` had 14 stale source digests each. The verification report had 19 stale entries. Both CI checks stopped first at `pkg/core/dependency8288/public_capacity_test.go`. The test and its production counterpart were among those stale paths before either PR. The [previous reports](qualification-history/receipt.json) are archived byte for byte. The current reports come from a fresh execution of `tools/hegota/requalify.py` with the pinned repositories and the existing checkers.

## Executed inputs

- Source `940dd3f759c32e09e2b18429fd27b6002ca6c540`, package tree `e9edafcb2a0a5d390e35f12f4044ef0e347a46b3`
- go version go1.26.11 linux/amd64, 4,161 recorded inputs, native and Geth wrapper binaries built with the revision embedded
- [Run receipt](RECEIPT.json) with separate log hashes, source fingerprint, builds, baseline and prior attempts
- [Default and race skips](../../../evidence/hegota-a/skipped-tests.json) are recorded separately. Optional tests do not count as passes.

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
