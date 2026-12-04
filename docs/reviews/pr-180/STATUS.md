# Latest native PROOF/HASCLAIM status

Implemented December 4, 2026 (Asia/Shanghai), on canonical master `c1b84f18`.
The observed EIPs PR #12714 candidate is pinned to full revision
`44613661f29dd3f1323f4d8abe425edfec9a4d6f`; the intermediate `0dc509b2`
source remains a separate archive. See [IMPLEMENTATION.md](IMPLEMENTATION.md)
for profile selection, native consumers and exact boundaries.

Latest claims now run through transaction identity, VM authorization, public
pool/paymaster, RPC/P2P/Engine, native block build/import, reorg and durable
restart. Real leanSPHINCS HTTP-node tests cover bad signatures, valid foreign
keys and invalid block imports. Fixed protocol addresses are `0x81a1/0x81a2/0x81a3`;
the private paymaster helper uses `0x7411`. Genesis selection is explicit.

Local full suite: 24,700 named passes across 249 packages (21 have no tests).
Affected race suite: 10,476 named passes across 38 packages. Separate native
leanVM suite: 139 named passes across four packages. Mandatory consumers all
passed; optional skips are inventoried separately. Python checker suites passed
171 tests in each normal/optimized mode; devnet tooling passed 101 in each mode.
Builds/vet, 12 baseline cases, three compiled semantic removal controls and
real PQ artifact/disabled-backend controls passed. See
[QUALIFICATION.json](QUALIFICATION.json) and [VALIDATION.json](VALIDATION.json)
for source identities, commands, log digests and scope.

[PR #180](https://github.com/alt-research/eth2030/pull/180) targets canonical master.
At publication, final-head hosted CI is pending and tracked on the PR.
The first hosted main job identified the same single gofmt indentation found
in the final local review. It is corrected in `4ac01def`; gofmt-normalized source
equality, the chain package, builds/vet and entrypoint builds were rechecked.
The full/race log identities are retained, not relabeled as new runs. No aggregate activation,
keyed/ASSERT/recent-root/SSZ composition, full M1 completion, public fork or
independent EL/CL devnet qualification is inferred from this integration.
