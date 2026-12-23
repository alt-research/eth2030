# PR 234 Hegota requalification

## Scope

Master at `941acfa7` failed the source check before the public-01 changes. The roadmap updates in #230 and #233 changed six files tracked by both Group A and Group E. They cover the export assertions, roadmap page and timeline, EIP data, and two roadmap data helpers. The site now distinguishes the Glamsterdam scope, Hegota work, the Izar PQ Orbit schedule and EIP-8288 research. The Lane 1 diagnostic also adds two Go files to the tested inputs.

## Fresh execution

Qualified `597ed3d5d1eccbaa9154d9a5fcf1287e291902ef` after merging master. The [archive receipt](qualification-history/receipt.json) binds all 11 prior reports, compared byte for byte with that commit. The new reports come from `tools/hegota/requalify.py`. The checker, baseline, admission rules and protocol pins are unchanged.

- Built and version-checked both EL binaries on Darwin arm64. All 12 baseline cases matched.
- Repeated the full suite with the pinned Geth fixtures present. Default and race executions covered 263 packages each. Both passed the same 27,476 named tests and subtests, including nine Lane 1 cases. The same 49 tests were skipped as previously recorded. The 23 packages without tests are counted separately.
- Passed all 233 named LeanVM race cases, the A–E checks, the 26 Group A criteria, M0/M1 binary and native checks, proof claims, adoption and frame wallet checks. Both Python modes passed 183 checker regressions each.
- Passed 35 site tests, verified 454 file references and checked the 173-page static export again after regenerating evidence.

The [pull request checks](https://github.com/alt-research/eth2030/pull/234/checks) cover the final commit, including Linux-only Engine capture tests that require procfs. This offline qualification makes no new network or GPU availability claim. No live service or signing history was changed.
