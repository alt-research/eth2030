# Experimental mode-5 native backend

This is **not** the historical private `../pq8288` worker. That worker stays on
SDK0.19.2/proof protocol1/IPC2. This independently pinned backend uses SDK0.22.0
at `9d84a9bf3f07f812c6ad7b7126787defa8db61f4`, proof protocol5 and IPC3. Neither
proof format is substituted for the other during retained-chain recovery.

`cargo build --release --locked` builds the standalone worker. Its
serving API accepts public proof material only. `--qualify DIRECTORY` creates
explicitly public deterministic signatures and genuine proofs for qualification;
its fixture seed must never be used for a funded wallet.

Run `bash pkg/research/dependency8288/qualify.sh /absolute/evidence/directory`
with Rust1.99.1 (including rustfmt) and the main module's Go toolchain. This runs
all Rust tests, real direct/recursive/merge/prune/mixed native controls, the Go
native wrapper campaign, and Go race tests. Missing native inputs fail; this
campaign never skips and never substitutes the fault backends used by unit tests.

## Versioned XMSS verification

The public-only IPC3 `verify_xmss` action uses SDK0.22's1556-byte signature,
including its actual little-endian32-bit leaf index. Optional `ExpectedLeaf`
binds an explicitly chosen signing request; ordinary consensus verification
accepts the carried leaf and never reconstructs it from a slot. No signing,
key-generation or leaf-counter action is exposed on this worker.

`testdata/xmss-kat-97ce1a2d.json` is the unchanged published consensus-specs
[known-answer vector](https://github.com/ethereum/consensus-specs/blob/97ce1a2d340024498c9f22fa02a6830f9211c41e/tests/core/pyspec/eth_consensus_specs/utils/xmss_kat.json).
Its seed is public test material and is not used to sign another message.
Rust and mandatory native Go qualification verify the genuine vector, actual
leaf binding, changed message/key/path/leaf, range overflow and refusal of the
historical2404-byte shape. This primitive is not a claim that the new CL schema,
durable counter, PQ IL or latest registration contracts are already activated.

## Independent aggregation service

Build the service from the main Go module with
`go -C pkg build -o /absolute/bin/dependency8288-aggregator ./cmd/dependency8288-aggregator`.
It is separate from `pq8288-aggregator`, which retains its IPC2/proof1 backend.
Create an owned0600 file containing32 random hex-encoded bytes, then run:

```sh
/absolute/bin/dependency8288-aggregator \
  --listen 127.0.0.1:8390 --worker /absolute/bin/eth2030-dependency8288-worker \
  --worker-sha256 ACTUAL_BUILD_SHA256 --token-file /absolute/private/mode5.token --jobs 1
/absolute/bin/dependency8288-aggregator health --url http://127.0.0.1:8390 \
  --worker-sha256 ACTUAL_BUILD_SHA256 --token-file /absolute/private/mode5.token
```

Health must report the exact profile, SDK revision, proof protocol5, IPC3,
native VK and worker receipt. The authenticated proving endpoint is
`POST /v3/proofs`; it accepts bounded public proving jobs only. Verification,
XMSS signing, secrets and counter allocation are not service actions. Admission
is bounded before reading large bodies. Requests have a two-minute deadline;
shutdown cancels native work and drains the HTTP server. Tokens are never logged.

For a genesis explicitly selecting this mode5 profile, configure the EL with
`--dependency8288.worker`, `--dependency8288.worker-sha256`,
`--dependency8288.prover-url` and `--dependency8288.prover-token`. Both ends
currently pin the same-platform worker executable receipt. The EL still owns
its separate local verifier and verifies every returned exact-keep proof.
Wrong service identity, changed claims, malformed proof or service downtime
remain availability failures; an authenticated server is not crypto authority.
Already available aggregates can still be verified locally during prover failure.

These commands qualify the independent service. They do not create a complete
new1556-byte CL genesis; the new schema/counter/IL/builder acceptance gates in
the development plan must be completed before claiming that network works.

## Explicit experimental statement binding

EIP8288 at7188434f still leaves `DEPS_HASH` and `AGGREGATED_VK` TBD. This project
profile, `eip8288-7188434f-leanvm022-v1`, is an explicit choice for an independent
fresh-genesis devnet, not a published official parameter assignment.

Wrapper dependencies remain canonical `(scheme,message,key)` triples. The
structured dependency hash parses their fixed-width message/key records,
reorders bijectively to the native guest's sorted `(key,message)` records and
uses its exact `Keccak256(concat(key||message))` digest. Empty claims hash the
empty string. This is **not** `Keccak256(concat(message||key))`, and is not the
old private dependency digest. Only scheme0x10 is valid; scheme0x11 is reserved.

The SDK's native VK, binding its bytecode and proof-system version, is
`bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246`.
The VM public input is Keccak256 of these fixed-width fields:

```
VK32 || Keccak256(empty_XMSS_claims) || dependency_digest32 ||
absent_DA_digest32 || deferred_bytecode_claim
```

The deferred claim is the SDK wire prefix: `log2(stacked_bytecode.len)` point
coordinates and one value, each a16-byte little-endian field element. The rest
is the native execution proof. Header-only verification uses the exact public
input above and then checks the deferred polynomial value against the pinned
program. The all-zero point and general evaluation paths are both checked;
omitting this final deferred check would be unsound. No guest, crypto algorithm,
SDK source, expected root, or original oracle is patched.

Complete-claim admission additionally calls the SDK's own `AggregateProof::verify`
and the header-only verifier. Children are verified before aggregation, output
claims must equal the requested exact keep set, and generated proofs are locally
reverified. Errors from process failure/cancellation/unavailable proving remain
unavailable; only native verification rejection is cryptographic invalidity.

The caller pins both executable SHA256 and genesis VK. This library does not
enable a public preset or claim that full node/CL/pool/IL integration is qualified.

## Offline public wallet fixture

`--public-sphincs-fixture MESSAGE_JSON` accepts one JSON array of32 message
bytes (maximum4096 input bytes) and outputs a signature under the deliberately
public `--qualify` SPHINCS seed. It accepts no secret/key parameter and is not
an IPC or HTTP action. Mandatory native wallet component tests use it to sign
the exact transaction signature hash. Never use this public key for funds.
The serving API continues to accept only public proving/verification material.

## Explicit reusable worker sessions

The same pinned binary retains `--serve-one` and also supports
`--serve-framed-v1`. Framed IPC has a four-byte big-endian length followed by
one exact JSON request/response. Requests are bounded at64 MiB and responses at
32 MiB before allocation; zero, oversized or truncated frames terminate the
stream. IPC3, SDK/proof identity, native VK and cryptographic checks are unchanged.
No signing or private-key operation is added to serving.

`NewPersistentRunner[WithProver]` keeps at most the configured job count of
private hash-verified child processes. Startup readiness warms each session;
ordinary jobs reuse its SDK program/thread pool. Cancellation, timeout, broken
framing/JSON or a wrong receipt closes the pipes, kills the child and waits for
exit before its slot can be reused. Shutdown drains active and idle sessions.
A well-shaped native negative verification result retains its INVALID/REJECTED
classification and may reuse the process; local transport failures remain
unavailable. Proof generation still undergoes independent local verification.

The EL flag `--dependency8288.worker-transport framed-v1` and aggregation-service
flag `--worker-transport framed-v1` select this mode explicitly. Empty/`serve-one`
EL configuration and the service's `serve-one` default preserve retained worker
compatibility. Unsupported modes fail, with no automatic protocol fallback.
Our new-genesis runner must select `framed-v1` at both ends and record the actual
worker receipt and startup transport log. Component transport doubles do not
establish native proving speed; cold/warm/changed-round measurements remain
mandatory before reporting the1000ms aggregation target as achieved.

## Offline operator helper and independent native genesis

`dependency8288-offline-signer` is a separate executable with only `public-key`
and `sign` commands. Its bounded binary stdin is respectively32-byte private
seed or seed+32-byte public message; the proof worker IPC is unchanged and never
accepts secrets or signing actions. `default-run` retains the original worker.
The operator-facing `dependency8288-devnet` Go CLI creates fresh protected
stateless wallet seeds, public-only EL/CL genesis inputs and signed mode5
wrappers or latest PROOF transactions. It uses the existing immutable reference
wallets, exact native helper SHA256, latest reserved nonce-key layout and public
prefix bounds. ASSERT uses mode4 alongside latest mode3 PROOF.

The own-network runbook is `docs/operations/our-native-pq8288-devnet.zh-CN.md`.
The native EL build is `pkg/devnet/pq8288-genesis/Dockerfile.native-el`; the old
profile build and retained data remain separate. `qualify.sh` builds/tests both
Rust binaries and requires fresh-key mode5/PROOF scalar/keyed signing, actual pool
admission and transfer execution. The additional `dependency8288_cl` backend
requires actual native `lcli` and its own config; paired qualification runs both
backend tags with no missing-input skip. Neither receipt alone accepts a full
network, actual builder activation, native Dora or final hosted CI. Prover
optimization and the1000ms performance target are deferred by user instruction.
