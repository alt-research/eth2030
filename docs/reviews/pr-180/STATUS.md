# Native PROOF/HASCLAIM history and current qualification

Update 2026-12-05: mode-3 head 75fa26cc is separately selectable alongside
c7dc1a49. Current-source qualification covers both revisions; the following
original implementation narrative retains its historical identity. See
[post-merge audit](../post-merge-pq/STATUS.md) for current execution counts and gates.

Implemented on canonical master `c1b84f18`; PR [#180](https://github.com/alt-research/eth2030/pull/180)
targets master. Reviewed December 4, 2026 (Asia/Shanghai).

The final observed EIPs PR #12714 candidate is pinned to full revision
`c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a`. The final upstream delta clarifies
ordinary transaction settlement, child CALL-family failures, delegated empty
code, access/BAL rules and provisional devnet address assignments. Earlier
`44613661` implementation/results retain their prior Git/log identities; fresh
full/race/PQ execution follows the final behavior changes in `8742fbb0`.
See [IMPLEMENTATION.md](IMPLEMENTATION.md) for selection and exact boundaries.

Latest claims run through transaction identity, VM authorization, public
pool/paymaster, RPC/P2P/Engine, native block build/import, reorg and durable
restart. Real leanSPHINCS HTTP-node tests reject bad signatures, valid foreign
keys and invalid imported proofs. Provisional protocol addresses are
`0x81a1/0x81a2/0x81a3`; the private paymaster helper uses `0x7411`.
Genesis revision selection is explicit; historical/public presets are unchanged.

Fresh final-revision local full suite: 24,726 named passes across 249 packages
(21 have no tests). Affected race suite: 10,502 named passes across 38 packages.
Separate native leanVM suite: 139 named passes across four packages, no skips.
All 334 A-E, 21 selected M1, 15 latest main consumer parents and both latest
real PQ parents passed. Optional fixture skips (124/120) are explicit inventory,
not passes. Builds/vet, both entrypoints, 12 baseline cases, five compiled
semantic removal controls and all 18 PQ subprocess artifact controls passed.
Python checker suites passed 171 tests in each normal/optimized mode, and the
157-page website build/export checks passed.
See [QUALIFICATION.json](QUALIFICATION.json) and [VALIDATION.json](VALIDATION.json)
for actual commands, source identities and log digests.

Final-head hosted checks are tracked live on PR #180; this publication snapshot
does not infer hosted success from local execution. No aggregate activation,
keyed/ASSERT/recent-root/SSZ composition, full M1 completion, public fork or
independent EL/CL devnet qualification is inferred from this integration.
