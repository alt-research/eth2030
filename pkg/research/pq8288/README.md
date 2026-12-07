# Pinned PQ / EIP-8288 component laboratory

## Current independent devnet integration

The main client now integrates the authorized private
`pq8288-87000095-sighash-v1` profile through `pkg/core/pq8288`, including
transaction-derived exact claims, native aggregate generation/verification,
stripped transactions, retained proof bodies and CL/EL/VC process acceptance.
The source-built `pq8288-aggregator` provides independent public-input proving;
each EL retains its own mandatory local verification and source-pinned worker.
The separate CL consensus prover is not the EL transaction aggregation service.
See [our own full operations guide](../../../docs/operations/our-pq-devnet.zh-CN.md)
and [current service/operations qualification](../../../docs/reviews/pq8288-operations/STATUS.md).

The following I0–I2 notes describe the earlier component baseline and its frozen
evidence boundaries. Statements about missing node activation, disposable
workers or service deployment there are historical, not the current integration
status. The SDK/source locks and historical test evidence remain preserved.

## Historical I0–I2 scope

This independent Go module implements I0–I2 component experiments. Its dependencies are separate from the client module. No node configuration imports it, and no EIP-8141/8288 combination is activated.

The source lock is [here](../../../specs/hegota/experiments/pq-8288-i0-i2/source-lock.json). The review [status](../../../docs/reviews/pr-179/STATUS.md) distinguishes tested components from blocked integration.

## Reproduce

From this directory, with Go1.26.8, cgo and a C compiler:

```sh
env -u GOROOT go mod verify
env -u GOROOT go test -tags leanvm -race -count=1 ./...
env -u GOROOT go build -buildvcs=false -tags leanvm -o /tmp/pq-8288-lab ./cmd/pq-8288-lab
/tmp/pq-8288-lab -out /tmp/pq-8288-example -public-fixture -claims 2
/tmp/pq-8288-lab -verify /tmp/pq-8288-example
```

Output directories must be new. Without `-public-fixture`, seeds come from the OS random source; seeds are never emitted. Public fixture seeds are only for reproducible research and must never control real funds. Each signature uses the actual transaction signing hash. The key is the full 32-byte leanSPHINCS public key.

The backend is leanVM bindings 0.19.2, protocol 1, commit 17cb5cc6. Build with `-tags leanvm`; without it, with cgo disabled, or on an unsupported platform, calls return ErrUnavailable. There is no simulated fallback. Supported native release targets are Linux amd64/arm64 (glibc), macOS amd64/arm64 and Windows amd64 (MinGW). x86 requires AVX2/PCLMULQDQ. The CI matrix requires real Linux amd64/arm64 execution; unavailable native dependencies fail qualification.

## Semantics

- `crypto`: real leanSPHINCS fixture signing, raw verification, exact SPHINCS-only aggregation, union, recursive merge and real subset pruning. Every native handle is scoped/closed; returned artifacts own Go bytes. Proofs are bare, without a version byte. All children are verified, never trusted.
- `draft`: immutable views of the existing shared native transaction codec; latest standalone8141 identifying hash and verified HASCLAIM membership; separate8288 stripping/dependency components. It does not duplicate the native transaction codec.
- `integration`: a fresh PQ-primary signature actually authorizes state-changing execution under the existing 9c7074e0 private profile. This is deliberately labeled historical-profile execution, not activation of latest EIP-8141.
- The main module's isolated `EvaluateClaimPolicy8141` runs the latest membership policy in the existing VM, including 3-gas HASCLAIM and selected TXPARAM semantics. It has no frame approval, fees, state/call effects or native-address handling, and cannot substitute for a transaction processor.
- The tool re-derives hashes, encodings and exact dependency coverage, runs real raw and aggregate verification, rejects false scope/provenance, and tests that a superset is not valid for a subset. The independent Python oracle separately checks RLP, Keccak, signing/identifying hashes, stripped encoding and dependency commitments.

`Strip` constructs a representation; it does not authenticate it. `VerifyBlockProof` authenticates only the exact stripped claim relation. Neither establishes nonce/payment validity or whole-block validity. Inline proofs remain separate obligations. A proof cannot restore raw signatures.

`CheckPublicMempoolDependencyLimit` separately checks the candidate's sixteen
distinct resolved dependencies per public-pool transaction. It applies to both
complete and stripped forms and counts shared claims once. It is not called by
block decoding or dependency extraction, and does not substitute for full 8141
pool validation. `PoolAggregate` is an encoding context, not a pool admission
verdict. The six-blob EIP-7594 transaction limit is preflighted before typed
decoding; it is not the active fork's separate block blob limit.

The8288 candidate does not define complete/stripped identity compatible with latest EIP-8141's witness-bound ID. The API returns explicit errors rather than choosing a hash locally. Native-verifier/BAL/outside-call and adoption compositions remain gated. There is no contract-verifier shortcut: the offline named-protocol verifier API rejects unknown/custom verifiers.

## Resource and update boundaries

The 1 MiB proof bound, 87,381 distinct dependencies and 16 children/step are pinned draft inputs.256 raw signatures or256 merge children per job are local proving budgets, not consensus validity limits. Merge builds a tree for more than 16 children. Verification and proving failure never translate directly into an Engine INVALID verdict; this module has no Engine API.

The native prover runs one job per process and retains peak allocator memory. Proving is serialized. Go cancellation does not cancel native work; an eventual bounded worker process is required before service deployment. No unbounded queue or pretend timeout is provided here.

Serialization covers native child import and handle cleanup as well as proving.
Combined claim budgets and prune coverage are checked before native imports.
RLP envelope, frame and stripped-pair arities are bounded before allocating lists.

Evidence schema 1 is a deliberately narrow workload: each row has one
transaction-bound leanSPHINCS PROOF followed by an empty VERIFY, and every row
adds a distinct resolved claim. This is not a restriction on EIP transactions;
shared-claim transactions remain supported by the draft library. Go and Python
reject duplicate/unknown/case-aliased fields, unpaired Unicode surrogates and
duplicate fresh rows. Valid surrogate pairs, literal Unicode and escaped
backslashes are preserved. Native JSON test logs are bounded to 16 MiB and must
contain exactly one complete run of each selected package, with unique test
run/pass lifecycles (including parallel pause/continue); replayed, orphaned or
unfinished events cannot inflate qualification counts.
Full Python qualification checks Go build metadata, the pinned unreplaced SDK,
and a matching rebuild from current sources (`-buildvcs=false -tags leanvm`). It
then re-admits the bundle and challenges both proof paths with invalid bytes and
updated digests. A no-op or stale executable cannot qualify. This evidence
assumes a trusted local compiler/host and authentic test logs; it is not a signed
attestation or a cryptographic audit. Source-only checks remain unqualified.

Changing the bindings or draft pin requires source-lock updates, semantic review and new test/evidence runs. No historical database/hash/cache upgrade is implemented. Broader parameter/security qualification and formal EthLib execution remain separate from finite Go/native differential tests. No devnet, independent EL, mainnet activation or generalized STARK scheme is qualified.

The 3 December latest-spec audit independently re-fetched candidate heads,
published drafts and discussion records. Forty-one upstream archives are bound to
their original Git blob IDs and sizes; the remaining archive is the derived
EthLib comparison. Four accidental extra EOF newlines were removed. The final recheck advanced the
8298 candidate to 8e888ebe and published master to e8e0f375; the older source is
retained and adoption execution remains gated. Earlier
validation records retain their original source-lock digest; see
`docs/reviews/pr-179/LATEST_SPEC_AUDIT.md` and its JSON record for this follow-up.

The 4 December second review rechecks the unchanged candidate heads and records
published master 94433ac7, which adds Draft EIP-8530 without changing the audited
EIP text. CL XMSS migration is separate from this EL SPHINCS-only component.
`docs/reviews/pr-179/SECOND_REVIEW.md` and its JSON record document the evidence
admission fixes, fresh qualification and overlapping validation-file merge
requirements. Previous full-client evidence keeps its original identity.

## Integration and end-to-end coverage

The native `integration` package now connects real signing, latest isolated
claim/policy checks, shared-claim stripping, dependency transport, exact union
and real pruning. Separate tests execute the explicit historical 9c7074e0
wallet, exercise both block gas pools and fee/rollback boundaries, and use the
production HTTP backend with a real node/pool/builder/importer and durable
database reopen. The historical revision is checked before testing; these
results do not activate the conflicting latest combined fork.

From the repository root, build a native and disabled command and run:

```sh
env -u GOROOT go -C pkg/research/pq8288 build -buildvcs=false -tags leanvm -o /tmp/pq-lab ./cmd/pq-8288-lab
env -u GOROOT CGO_ENABLED=0 go -C pkg/research/pq8288 build -buildvcs=false -tags leanvm -o /tmp/pq-disabled ./cmd/pq-8288-lab
python3 tools/hegota/run_pq_8288_e2e.py --binary /tmp/pq-lab --disabled-binary /tmp/pq-disabled --out /tmp/pq-e2e-new
```

The runner generates fresh two-case and public single-case bundles, re-admits
them in new processes and executes eighteen artifact/CLI negatives. Eight
negatives retain correct metadata and hashes but must fail native verification.
Crashes or panic/signal exits are failures, not successful rejection controls.
Both Linux native CI lanes require these paths. See
[PQ_TESTING.md](../../../docs/reviews/pr-179/PQ_TESTING.md) for the coverage map,
complete reproduction commands, validator identities and explicit boundaries.
The HTTP/chain fixture does not start P2P or use an independent CL; the component
subprocess run is not a new 8288 network devnet or whole-block validation.

## Reorg test dependency

The native integration suite also requires Python 3 for its real HTTP
confirmation subprocess. It forces PQ rollback and exact-byte reinclusion on
two native Nodes. This Engine-driven harness does not qualify independent CL
finality; see `docs/reviews/pr-179/REORG_RECOVERY.md` in the repository root.
