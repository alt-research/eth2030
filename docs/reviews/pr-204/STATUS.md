# Incremental prover qualification

The runtime under review is `61f61df1fb4aa840b51c1b6ed6279e66963938e1`. The last package change was `d88e874d`. Both the Group A and M1 receipts from the preceding branch had nine changed source inputs. The [operator notes](../../designs/eip8288-gpu-service-v5.md#companion-service-compatibility) identify the separate optional HTTP v5 adapter. The SDK022 verifier, earlier transports, P0 pins, genesis, expected roots and signing history remain unchanged.

The three preceding PRs landed on separate parent branches. PR 204 targets `codex/gpu-proof-chain-audit`. Integrating the resulting changes into the wrapper branch and then master is a separate operation.

## Bounded Linux check

The initial source archive lacked Git metadata required by `TestActualBinarySourceAndCompleteCase`. The initial ordinary and race runs were interrupted and excluded. Both suites restarted from the full Git checkout. Builds, vet, the historical baseline and the nested PQ module used the same package files. The input inventory matched both trees. No devnet, sustained GPU load or external service was launched.

The Linux amd64 Go 1.26.11 default and race suites each completed 256 packages with 25,304 passing events, 120 existing test skips and 21 packages without tests. Both binaries were built and invoked with the tested commit stamp. Vet passed and all 12 baseline results matched the locked report. A local macOS build of the native EL also passed.

The parallel nested PQ attempt hit the six-minute cap after 204 passing events. It is excluded from qualification. The [successful Linux amd64 job on this PR](https://github.com/alt-research/eth2030/actions/runs/48625742884/job/149436042902) provides the full original PQ log. The checkout at `a58e1264` has the same Git tree as `61f61df1`. Its artifact SHA-256 matched GitHub's digest. All eight nested packages passed with 233 events and no skips. The log also contains the four workflow control packages. The [receipt](RECEIPT.json) records both sources and the digests of the excluded runs.

The original qualification reports are preserved byte for byte in [qualification-history](qualification-history/receipt.json). This update covers the tested source. It makes no new GPU throughput, long-running devnet, public launch or mainline integration claim.

The default and race jobs used `-p=7` and `-p=13` respectively. The 120 skipped test names match the previous run in each mode. All 182 checker regressions passed in normal and optimized Python. Both previously failing checks passed locally, including all 21 native M1 requirements. The unchanged requalification tool verified the current inputs. All eleven archived reports match their pre-update bytes.
