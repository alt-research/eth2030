# I0–I2 PQ component implementation

This branch implements the independently testable specification, signing and aggregation work from the EIP-8288 pioneer plan. It does not select an interoperable combined fork while the core drafts conflict.

## I0: sources and isolation

The [source lock](../../../specs/hegota/experiments/pq-8288-i0-i2/source-lock.json) archives the exact EIP-8141/8288/8437/8298 candidates and Engine/8512 references, native release/library digests, and old/new EthLib modules. SHA-256 verification and immutable revision checks run in CI. The [EthLib comparison](../../../specs/hegota/experiments/pq-8288-i0-i2/ethlib-comparison.json) separates identical modules, documentation changes and Merkle/signer refactors. Finite Go/native differential tests do not prove formal equivalence to all transitive EthLib code; B05 remains explicit.

The new module is [pkg/research/pq8288](../../../pkg/research/pq8288/README.md). Its Go dependency and checksum locks are independent. The main client module's go.mod/go.sum, node config, generic transaction identity,8504 witness schema and existing public presets are unchanged. The main module exposes only a standalone experimental policy evaluator, never installed by node fork selection.

PR #176's security fixes and PR #177's FOCIL follow-up remain separate open work at the recorded snapshot. This branch does not copy their changes or enable Frame inclusion lists. Implementation started from merged master81ad019f in an isolated worktree and rebased cleanly onto master0cbd16b4 (PR #178, website/domain changes only). The tested client Go tree and dependency lock are identical between those bases.

## I1: authentic signing and account-policy prerequisites

leanVM bindings 0.19.2 generate fresh stateless leanSPHINCS signatures for the actual transaction signing hash. The full 32-byte public key is used. Each signature is independently checked by ETH2030's Go verifier before policy acceptance. The fixture signer is not a wallet/key-custody service; public reproducible seeds must not control funds.

The latest EIP-8141 view is revision-bound and immutable, using the existing native codec for complete encoding, signing and pricing. It rejects READ, denies proof-data reads, computes the specified witness-bound identifying hash, verifies all named protocol claims before publishing a membership set, and compares full verifier/key/message words. Zero in HASCLAIM is literal, not the encoded-message sentinel. Unknown/custom verifiers require pure EVM qualification and are rejected by this named-protocol-only component.

An isolated VM policy runner tests actual 0xb4 stack order/gas,0x08 signing hash,0x0C state gas and undefined0x0B. It evaluates a trusted-key HASCLAIM wallet policy, but has no state/call/approval/fee effects. The latest empty-data default authorization policy is separately tested with real secp signatures. Canonical paymaster sources are locked as upstream artifacts; no replacement runtime or PQ canonical paymaster is installed.

A separate integration test executes a state-changing transaction whose sole authority is a newly generated PQ signature under the already supported 9c7074e0 private profile. It checks body storage, nonce, full proof-frame charge, invalid-proof rollback and replay. It is not relabeled as latest EIP-8141 transaction execution or account migration.

## I2: real exact-claim aggregation

The adapter uses the selected generic native backend, protocol 1. It emits bare proofs, supplies an empty XMSS claim list and verifies exactly the selected SPHINCS claims. Raw signatures and children are checked before proving; returned claims are independently compared with the requested union/subset and verified again. Ownership is scoped to each call, including failure paths. No native handle or trusted validity cache is exposed.

Proving supports raw+child union, real aggregate_only pruning and a tree for more than 16 children. Subset/superset, hidden XMSS, malformed/prefixed/trailing/mutated proofs, wrong child statements, discarded shared claims and invalid raw signatures have rejection tests. A missing/disabled backend returns a separate availability error, never a consensus verdict.

The8288 view implements eligible frame detection, strict complete/stripped encoding, zero-message resolution, message-then-key sort/deduplication, unchanged signing/pricing/observable lengths, canonical 96-byte dependencies, separate header versus wire commitments and exact stripped-frame coverage. It never recovers raw witnesses from an aggregate. Typed views refuse unknown revisions and inappropriate stripping contexts.

The identity conflict has a structural counterexample: changing raw witness bytes can leave the stripped claim/length representation unchanged while changing the latest EIP-8141 ID. These syntactic variants are not asserted to be two valid leanSPHINCS signatures. The normative problem is the absent original witness digest/hash rule in the stripped representation. The API refuses to invent that identity, even though signing and exact-claim verification can be tested independently.

## I0–I2 task disposition

“Implemented” below always means a nonactivated component unless explicitly labeled historical-profile execution. “Gated” rows are not silently counted as full node integration.

| Original tasks | Delivered work / remaining boundary |
| --- | --- |
| F01–F02 | Isolated current-master branch, overlap register; no changes copied from PRs #176/#177 |
| F03 | Immutable source/profile/crypto manifest and typed artifact identity; combined chain profile remains gated |
| F04–F06 | B01 identity counterexample and explicit errors; native address/BAL/outside-call rules remain upstream gates |
| F07 | Source/test/coverage controls, this full task disposition and conflict register; no blanket EIP-complete claim |
| A01 | Immutable candidate views of shared codec; full node/persisted profile transition gated |
| A02–A04 | Verified full-word membership, actual isolated HASCLAIM VM tests, READ/data denial and selected TXPARAM controls; old active profile preserved |
| A05 | Latest empty-data default policy tested; exact canonical paymaster sources locked, runtime/helper/node adoption gated with new profile |
| A06–A07 | Offline named protocol verification with entry-gas check; existing pure EVM implementation preserved; latest native/contract dispatch and call/BAL integration gated |
| A08 | Five upstream identifying/signing hash vectors plus independent Python checks; generic pool/RPC/rawdb hash remains old profile until B01/B02 resolve |
| A09–A10 | Real signer, fresh Go/native differential checks, trusted-key policy and historical-profile state-changing PQ execution |
| A11 | Fresh funded regular-code PQ account fixture; latest adoption, migration/rotation/recovery network lanes remain separate gated work |
| A12 | Revision/binary/source-bound experiment artifacts; no undefined DB/hash migration or cache reuse |
| C01–C02 | Pinned Go/native adapter, protocol/CPU preflight, cgo-disabled behavior, scoped ownership and serialized proving |
| C03–C06 | Eligibility, resolved/canonical dependencies, strict stripped forms, shared signing/pricing and length invariants |
| C07–C10 | Actual exact claims, recursive union/pruning/tree, shared-claim controls, nonaggregatable inline exclusions |
| C11 | Revalidate every artifact against derived claims; no trusted cache. Go/native and independent Python oracle controls |
| C12 | Reproducible operation benchmarks,256-case proof exercise and verifier RSS sample on named hardware; no selected consensus-bound/slot-budget qualification |

## Remaining activation gates

| Gate | Reason |
| --- | --- |
| B01 | Latest8141 witness-bound identifying hash cannot be computed by the supplied8288 stripped representation; upstream must define composition/activation |
| B02 |8288 still names PROOFPARAM/READ/callable verifier behavior; latest EIP-8141 uses HASCLAIM/noREAD/claim-only native verifier |
| B03 | Inline/stripped native verifier access, warmness and BAL must share agreed rules/vectors |
| B04 | Outside-PROOF protocol-address call/halt scope, delegation and beneficiary access remain under review |
| B05 | Selected algorithm/reference/transitive qualification beyond finite Go/native corpus; no full EthLib runtime execution claimed |
| B06 | Exact released API/capability/CL schema and retention tuple remains unselected |
| B07 | FOCIL plus stripped Frames requires CL availability/deadline/capacity/excusal rules |
| B08 | Latest8298/adoption/code-availability composition must be reconciled before migration activation |

I3 builder/import/storage/API/CL/sync integration and I4/I5 devnets are not implemented by this branch. Full latest I1 node integration is also gated, rather than replaced with laboratory success. Future changes must retain these distinctions.

## Reproduction and evidence

The module README gives build and artifact-generation commands. The dedicated [workflow](../../../.github/workflows/pq-8288-i012.yml) requires real Linux amd64/arm64 native tests, disabled-backend controls, VM policy tests and independent bundle readmission. Required native tests/packages must finish, with no skips. Metadata/digest-only success does not qualify proofs.

The checker rejects stale/missing tests, skipped/failed/truncated logs, wrong package owners, altered sources, wrong algorithms/profiles, dropped cases and inflated scope. The Go bundle tests additionally mutate valid-digest cryptographic artifacts to ensure checks are not merely hashing bytes. Python uses a separate RLP/Keccak implementation and rejects duplicate JSON keys.

Local results are in [VALIDATION.json](VALIDATION.json). Hosted results belong to the actual pushed source and are tracked separately. Historical PR #175 evidence was not rewritten to claim new experiments.

## Preliminary measurements

On an Apple M5 with24GiB RAM and2 native threads, the256-case component exercise produced214,100aggregate bytes versus1,981,440raw signature bytes alone. Two-case aggregation produced155,472bytes, exceeding its15,480raw signature bytes. These are proof-byte comparisons, not total network savings. The256-case aggregate proving step took about3.45seconds; fresh signing/key generation and Go policy checks took about61.37seconds separately. The complete process peaked near3.59GiB RSS; verification-only peaked near284MiB. Native allocators retain peak pages, which supports using a bounded worker before network service integration.

The three one-operation microbench samples are preliminary local observations, not slot-budget or production throughput qualification. Full raw/builder/mempool network comparisons remain I4/I5 work.
