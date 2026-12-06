# PQ devnet development plan after whole-network acceptance

## P0 — approved private fresh-genesis profile

Completed functional work: native EL/CL/VC genesis, genuine PQ wallet and consensus
signatures, full/stripped identity, all aggregate blocks with negative controls,
exact wire trie commitments, current registration/request consumption, eligible
exit, three transports, cold peer sync, durable signer recovery, complete explorer
indexing and corrected telemetry. Existing implementations, original roots and
failure evidence remain preserved. This profile is explicit and versioned.

Delivery uses CL/Dora eth2030 and the EL mainline. CL31, Dora1/2 and both independent
beacon-client codec PRs are merged. EL189 carries reproducible launch tooling and
source-bound results; its final exact-head checks and required independent review
must pass before normal merge. No protection bypass or self-approval substitutes
for that gate.

## P1 — official-profile interoperability and measured scale

Freeze the final official devnet-2 consensus/config/image/SDK pins before claiming
its compatibility. Use a separately named fresh-genesis profile when they differ
from the approved private identity, Engine/header, request or wire rules. Retain
the current fully PQ profile and all original fixtures as separate regressions.

Add independent client/EL validation at the selected common feature boundary,
then increase toward the official 65,536 validators, 182 nodes and eight CLs.
The current three ETH2030 EL peers are not independent EL implementations.
Performance campaigns must keep topology, hardware quotas, prover threads,
archive settings, timeout budgets and measurement source versions fixed across
transport runs. Include full committee-rotation cycles, common workload,
measured error/loss/unavailable-hook counts, native schema validation and an
explicitly reported soak window. Do not infer official-scale performance from
this local functional campaign.

## P2 — devnet-3 single-layer and latest 8141/8288 wire profile

Wait for the draft's final signature parameters, bindings release, generation
ranges, WOOF timings and deployment pins. Implement SDK 0.21 single-layer XMSS
behind a separate key/proof/version boundary, including full 2^32-leaf tooling,
range validation, encrypted-key metadata, restart/recovery and signature-domain
controls. Never reinterpret old two-layer upper caches or lose complete history.
Fresh genesis remains the required launch route; old BLS startup migration is
not a prerequisite for this project's accepted devnet.

Implement the newer seven-field 8141/signature envelope and 8288 mode 4,
96-byte dependency triples, absent target and selected scheme 0x10 against
independent vectors. Resolve the normative dependency-hash/circuit contract
before activating it; reserved 0x11 must continue to reject until specified.
Freeze transaction identity, exact-byte trie commitment, retained proof bodies,
header/Engine/request schemas and aggregate claims as one versioned composition.
Do not silently change the already running private genesis rules.

Required acceptance remains end to end: real SDK keys/signatures, complete and
stripped submission, independent claims/header/trie checks, invalid proof/claim
controls, multiple wallets, all selected transports, fresh observers, common
nonoptimistic finality, eligible exits, full explorer/index recovery and current
telemetry. Preserve every existing profile's implementation and immutable tests.
