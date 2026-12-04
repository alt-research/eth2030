# PQ completion campaign status

Started December 4, 2026 (Asia/Shanghai) on merged PR #182.
The D0–D6 catalog remains an obligation inventory, not preexisting pass evidence.
Current work verifies upstream authority and implements the remaining native
account lifecycle before connecting selected aggregation/network interfaces.
Undefined upstream consensus/proof combinations require explicit source closure;
they are not filled in with local consensus defaults.

The new immutable leanSPHINCS primary/recovery wallet, one-way EOA migration
bootstrap and storage-free PQ sponsor are implemented. The real native campaign
passes ten sequential stages: legacy ERC-20 deployment/holdings, same-address
migration and old-key rejection, PQ ETH/token payments, approve/spend/revoke,
atomic business rollback and fees, rotation and revoked-key rejection, two-node
restart/recovery, invalid rotation with fees, zero-ETH sponsored token payment
and exact-byte reorg reinclusion with asset/authority rollback. Both nodes use
actual HTTP, pool, builder, execution, Engine forkchoice and disk databases.
This is EL acceptance; independently signed CL finality remains outstanding.

Final local execution passes 24,756 named main-module tests/subtests, 10,564
named tests/subtests under race across 40 packages, and 155 real-PQ nested-module
tests/subtests. The main suite explicitly skips 124 optional tests/subtests;
race skips 120. These skips are not passes. Both main entrypoints and the full
main module build; main and native-module vet pass. All 177 Python admission
tests pass in both normal and optimized modes. Twelve independent historical
baseline cases pass. The demo Solidity artifact rebuild is byte-identical.

Two compiled negative controls fail for their intended behavioral assertions:
bypassing HASCLAIM admits a retired classical claim, and removing the wallet's
self-call check lets a foreign sender rotate another wallet. Neither failure
is a build error. The positive native log retains 34 replica import records,
24 actual business readbacks and seven rejected operations. These are native
EL records, not independent CL finality. QUALIFICATION.json binds the executed
consumer and source files; VALIDATION.json records commands and log hashes.

The user confirmed `jiayaoqijia/lighthouse:eth2030@e021d1bb` as the CL target.
The committed upstream PQ integration is published as Lighthouse draft PR #24.
Workspace/all-targets checks, four node regressions and the independent 40-block
Python replay pass. The complete selected real-crypto reference run records
1,082 passes, 15 legacy upgrade SSZ load errors, 176 crypto-mode skips and 20
known skips. Static SSZ records 7,011 passes and 369 unsupported helper cases.
Legacy database compatibility and paired-network qualification remain open.
See CL_MERGE.md and the CL PR for independent source/build/evidence pins.

The libp2p dependency integration preserves partial-peer repair and upstream
PQ accounting at `3bf763f9`; 199 focused tests and nightly formatting pass.

Remaining gates are explicit: the selected EIP-8288 wire format does not close
latest-PROOF witness-digest identity composition, XMSS aggregate leaf binding
remains upstream-open, and independent CL finality, public-network identity,
PQ DC/DA selection, the wider application catalog and scale/soak acceptance
are unqualified. The December 8 notes describe a genesis-only PQ CL network
using geth ELs; they do not certify this additional EL wallet experiment.

Published EL PR: https://github.com/alt-research/eth2030/pull/183.
All 12 hosted checks passed at head 6ad6eaf3, including real PQ amd64/arm64.
The CL-status documentation follow-up will run fresh checks. Review tracking moved here from the branch-named directory;
this follow-up changes the admission report path and documentation only.
