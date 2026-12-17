# Public 8288 P1 qualification · 17 December 2026

The [Go adapter and replay](../../pkg/core/public8288/README.md) use the
[unchanged P0 pin](../../pkg/research/public8288/profile.json) from eth2030
9b77ddba and leanVM-gpu b4af241c23980a750c070fe83d82e52008378442.
Measured locally on Darwin arm64, Go 1.26.8, Python 3.9.6, real Metal
workers, a Unix socket Sidecar and a loopback mTLS coordinator. The P0
harness first reproduced a valid four-record standalone proof, zero GPU
trees and service status 3. The remedy is explicit routing in the P1
adapter. Direct legacy service callers retain that behavior.

## Native replay

All five tagged Go cases passed with the race detector. Counts below are
per request. GPU tree counts are the pinned service counters. Proof sizes
are recorded only after local v6 acceptance.

| Case | Observed result |
| --- | --- |
| Small raw jobs | 1, 4, 8 and 15 records returned 168224, 161400, 170352 and 168496 bytes respectively using the local CPU process. A 4-to-1 selection also verified |
| P0 cold prepare | 16 uploaded, 1 Metal tree. Selection uploaded zero more and returned exactly the original 167632 bytes |
| Connection lost after preparation | 16 restored, zero uploaded. The 15-claim selection required 2 GPU trees |
| Changed candidate | 16 restored, 1 uploaded. Selection of 3 claims verified |
| External child without raw data | Pruned the full proof to one claim with 2 GPU trees. The subset failed full-set verification as required |
| External child plus fresh record | 1 uploaded. The 3-claim result verified |
| Two leaves | Prepared 256 and 16 records, 5 trees. Full 272-claim result was 185088 bytes, 3 additional trees |
| Increment across both leaves | 272 restored, 1 uploaded. Selected 3 claims from the two original leaves and the new tail, 165624 bytes and 2 trees |
| EL adapter recreation | New connection restored all 16 records with zero upload |
| Sidecar and coordinator restart between PRE3 and SEL3 | Empty inventory, 16 reuploaded within the request, 1 tree and identical P0 proof |
| Persistent cache recovery | Exact proof usable offline after client recreation. Invalid new witness, foreign child and stale superset failed. A v7 cache entry was discarded and replaced from 16 remote hits |
| Faults | Wrong generation, foreign provider output, unavailable local verifier and invalid commitments rejected as expected. A killed verifier and a cancelled CPU job recovered on subsequent calls |

The P0 full proof SHA-256 is
`464a3442876c062cc38c704772969d11bebaea56b49199ed5e8d12f9da32133a`.
The 16-record input SHA-256 is
`7d2e16e5954ca8765e10b2f4d611c0c7a7cbda8a61679187b830a2b060bf92c8`.
The harness checks equality against the fixture and separately opens the
local verifier without a prover route. The supplemental public key and
messages are generated only for this test.

## Regression scope

Six untagged adapter tests passed under the race detector, including wire
scope, inventory padding, bad metadata, cancellation, queue and cache
bounds. Build, tagged go vet and Python lint passed. P0 Go and Rust readers
passed. A fresh Go run over core/dependency8288, core/types, txpool, node,
rpc/ethapi, eth and engine/... passed 2447 top-level tests. Three Kurtosis
genesis tests, two native diagnostics and Track4LiveDevnet skipped for
environment reasons. No SDK022 native-tag qualification, CUDA deployment,
WAN throughput run, runtime fork change or EL/CL devnet is claimed here.

Next integration work includes transaction parsing and claim visibility,
node opt-in, builder scheduling and deadline qualification. Keep activation
off pending those gates. No existing chain state or signing history was used.
