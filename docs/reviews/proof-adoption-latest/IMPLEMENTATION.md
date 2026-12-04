# Latest EIP-8298 adoption after native PROOF integration

Based on master `9b7c9bea` (merged PR #180). The observed EIP-8298 candidate is
`8e888ebe08b05a45f217ab066331962cc1104a34`, still unmerged. Its existing archived
bytes exactly match the live pinned upstream file. The companion PROOF/HASCLAIM
revision remains `c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a`.
The experiment manifest locks both sources; `refs/` is unchanged.

## Revision and execution authority

Set `eip8298Revision` to the full candidate hash and explicitly set identical
`eip8298Time` and `eip8298DeferredTime`, at/after the selected EIP-8038 schedule.
The revision is persisted in chain configuration and compared symmetrically
against an executed chain. Unknown, unscheduled, immediate or historical-PROOF
combinations fail validation. Empty revision retains historical behavior.
No existing executed database is silently migrated to this candidate.

The existing own-code checks, captured pending code, source validity, gas,
creation-return validation, frame rollback and ECDSA retirement are reused.
The latest profile distinguishes recording from an actual hash write: adopting
an unchanged hash neither writes code nor changes its last non-reverted BAL
origin. The latest EIP's creation/C/cancel/earlier-write examples therefore retain
the correct two-element creation or three-element hash-only adoption entry.

Protocol calls at one BAL index share an EVM's creation, pending-code and origin
journals. Transaction-start storage, refunds and warm accesses span the group;
transient storage is cleared per call. Each call retains the EIP-8037 fixed
execution/state margin. Pending adoption flushes after each successful top-level call; created
source exclusion and final SELFDESTRUCT deletion span the entire pre-execution
or request-queue phase. Pre/post phases remain independent. Historical profiles
retain their existing per-call behavior. Group finalization reconciles the BAL
after deletion; no deleted account retains a code change.

Public validation keeps the ban on executing SETCODEFROM and treats reached
mutable helper code as a dependency. The sender's own regular validation code
may contain the opcode if the validation path does not execute it. Latest own-
code restrictions require no historical proxy quota. Pending retired ECDSA
origins are evicted, while Frame authority and reorg readmission remain available.

## Native acceptance

Tests cover explicit persisted authority and incompatibility; last actual BAL
writes and rollback; shared pre/post protocol-call creation/deletion lifetimes;
P-256 migration/recovery; selected base-Frame ASSERT rollback; public pool
retirement, immutable proxies and mutable-helper invalidation; and real two-node
RPC/P2P/Engine build/import/BAL/reorg/disk restart of a code-adopting transaction.

The native leanVM fixture performs a real leanSPHINCS-authorized wallet upgrade
through HTTP, pool, builder and importer. Restart must preserve adopted wallet
bytes and revision authority; a fresh PQ transaction must still be authorized
by that wallet after restart. Mutated signatures, valid foreign keys, invalid
imported proofs and replay retain fail-closed controls.

The existing snap/2 pivot path is reused. A source can have adopted away its old
code while the adopter still needs it. New scheduler tests require exact-hash
bytecode download before state publication, reject corrupt bytes, verify durable
snapshot readback and avoid fetching intermediate hashes no longer held at the
final target. The unit adapter supplies authenticated final account values; it
does not qualify an independent peer's range-proof verifier or a new network.

## Remaining plan

R1 is delivered by #180. This change completes the selected latest-adoption part
of R2. Latest PROOF combined with keyed nonce/recent-root/ASSERT/SSZ requires its
own selected representation and rules; existing rejection gates remain. The
base-Frame ASSERT test does not activate that PROOF combination.
R0 release manifests, R3 independent EL/CL, R4 PQ-CL, R5/R6 aggregate integration
and R7 registration/PQ DA retain their separate source and acceptance gates.
