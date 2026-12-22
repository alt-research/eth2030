# Standalone RC3 sender qualification

The original PR failed the same two digest checks as master before adding the sender. This qualification adds the tested sender to the runtime inventory.

## Roadmap integration

[PR 216](https://github.com/alt-research/eth2030/pull/216) changed four website files tracked by Hegota A and E. At `e84a7ffd74b925a00a13077cac993fae92af3438`, the website tree matched master `7e8d8161`. Node 22 passed 18 tests, checked 425 package paths, built the production site and verified the static export. All 60 required Group E tests ran across 11 packages on Darwin arm64 with Go 1.26.8. Including subtests, 128 passed without skips. The normal and optimized Python checks each passed 182 tests.

The [A report](../../../evidence/hegota-a/verification.json) records the website and native log digests separately. The [E report](../../../evidence/hegota-e/verification.json) binds the new website files and targeted Go run. The previous [A](https://github.com/alt-research/eth2030/blob/e84a7ffd74b925a00a13077cac993fae92af3438/evidence/hegota-a/verification.json) and [E](https://github.com/alt-research/eth2030/blob/e84a7ffd74b925a00a13077cac993fae92af3438/evidence/hegota-e/verification.json) reports preserve the original execution evidence. This step leaves the Linux package tree, release pins and signing history unchanged.

## Review

The sender locks the vault directory, persists a signed intent before the single RPC write, and resumes by reading both canonical receipt sets. Explicit rebroadcast reuses the exact saved bytes after checking both nodes for a transaction, receipt and nonce change. The native tests use temporary wallets and the pinned RC3 package. The operator must keep each wallet exclusive to a single writer.

Cross-compiling the Sender 1 sources from Darwin arm64 using Go 1.26.8 reproduced the published Linux amd64 binary byte for byte with SHA-256 `44ede5cbadef9e2284afd2cf0eaaa127e4442ddb451a6b615eaae10c4bbabcff`. A native Linux build with Go 1.26.8 produced `965b0a81876a53491c0dae259e006d937ae6e6d9a578ad58f3c37f395df1031c`. The release digest applies to the distributed binary. The native build is a separate artifact. Both use Linux amd64, CGO disabled, `-trimpath`, `-buildvcs=false` and `-mod=readonly`.

## Cause and correction

The runtime and M1 reports on master at `f739798f` had 14 stale source digests each. The verification report had 19 stale entries. Both CI checks stopped first at `pkg/core/dependency8288/public_capacity_test.go`. The test and its production counterpart were among those stale paths before either PR. The [previous reports](qualification-history/receipt.json) are archived byte for byte. The current reports come from a fresh execution of `tools/hegota/requalify.py` with the pinned repositories and the existing checkers.

## Executed inputs

- Source `73f316b1287634f6ec3eed21ba10e64c260ee3e8`, package tree `8c8ded49bf2d11b61e129faa4248de44174c6558`
- go version go1.26.11 linux/amd64, 4,159 recorded inputs, native and Geth wrapper binaries built with the revision embedded
- [Run receipt](RECEIPT.json) with separate log hashes, source fingerprint, builds, baseline and prior attempts
- [Default and race skips](../../../evidence/hegota-a/skipped-tests.json) are recorded separately. Optional tests do not count as passes.

| Suite | Packages completed | Named test and subtest passes | Skips | Failures |
| --- | ---: | ---: | ---: | ---: |
| full | 262 | 27,464 | 48 | 0 |
| race | 262 | 27,464 | 48 | 0 |
| pq | 8 | 233 | 0 | 0 |
| sender-native | 1 | 8 | 0 | 0 |
| m0-m1 | 2 | 86 | 0 | 0 |
| m1-native | 7 | 257 | 0 | 0 |
| queue.initial | 1 | 5 | 0 | 0 |

The first default run hit the five-second deadline in `TestVerifierContentionWaitsForLocalSlot/verify_header` during concurrent compilation and test execution. The retry separated the physical cores used for the two PRs, included an isolated queue check and reran the entire default suite with four package slots. The failed log digest is retained. No test timeout or assertion was relaxed.

The two binaries reported the expected revision. The 12 native versus upstream cases matched the locked baseline. Go vet, formatting, the pinned Solidity builds, the M0/M1 criteria and the Hegota checks passed. The normal and optimized Python suites each ran 182 regressions. The PQ run used the separate module with `-race -tags leanvm`. The sender native tests also ran with `-race` and the original RC3 package. No live node, signing vault, P0 version lock or release tag changed in this qualification.
