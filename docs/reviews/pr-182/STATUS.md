# Latest code adoption follow-up status

Implemented December 4, 2026 (Asia/Shanghai), from canonical master
`9b7c9bea22d786ccac7a36b66af0699092988fa2` (merged PR #180).
R1 native PROOF/HASCLAIM remains pinned to `c7dc1a49`. This delivers the
selected latest-adoption part of R2 at EIP-8298 `8e888ebe`.

The explicit persisted `eip8298Revision` selects latest deferred adoption;
empty revision retains historical adapters. Unknown, unscheduled and historical
PROOF combinations are rejected. Latest BAL origin tracks actual writes, not
no-op recordings. Same-index protocol calls share creation/deletion, original
storage, refund and access scopes, with code adoption flushed per call.

Native consumers cover pool authority/revalidation, ASSERT rollback in the
selected base Frame profile, P-256 migration/recovery, real two-node
RPC/P2P/Engine build/import/BAL/reorg/restart and snap/2 missing-code completion.
The real leanSPHINCS HTTP-node consumer upgrades the sender wallet, restarts
from disk and authorizes another fresh PQ transaction with the adopted wallet.

Final source `8f7c0f53`: 24,754 full-suite named passes across 249 packages
(21 have no tests); 10,562 race passes across 39 packages; 144 native PQ passes
across four packages without skips. All required A-E/M1/PROOF/adoption consumers
passed. Optional skips (124/120) are explicit inventory, not passes. Main/nested
builds and vet, entrypoint builds, 12 independent baseline cases, seven compiled
semantic removal controls and all 18 PQ subprocess controls passed.
Python checkers passed 174 tests in each normal/optimized mode. Site build/export
passed for 157 pages. Commands, fingerprints and log digests are in
[QUALIFICATION.json](QUALIFICATION.json) and [VALIDATION.json](VALIDATION.json).

[PR #182](https://github.com/alt-research/eth2030/pull/182) targets current master
`3d8126c4` after merging #181. Its new offline tools pass all 16 tests in Python
3.9/3.14, each in normal/optimized mode; no Go or existing-checker bytes changed.
See [MERGE_VALIDATION.json](MERGE_VALIDATION.json) and
[PLAN_PROGRESS.md](PLAN_PROGRESS.md). Hosted results are tracked live on the PR and are not
inferred from local runs. Official release manifests, latest PROOF combined
with keyed/recent-root/ASSERT/SSZ, independent EL/CL, PQ-CL, aggregation/network
integration, registration and PQ DA retain their separate gates. This is an
explicit private composition, not a public release qualification.
