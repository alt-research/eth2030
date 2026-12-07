# Experimental mode-5 native backend

This is **not** the historical private `../pq8288` worker. That worker stays on
SDK0.19.2/proof protocol1/IPC2. This independently pinned backend uses SDK0.22.0
at `9d84a9bf3f07f812c6ad7b7126787defa8db61f4`, proof protocol5 and IPC3. Neither
proof format is substituted for the other during retained-chain recovery.

`cargo build --release --locked` builds the standalone disposable worker. Its
serving API accepts public proof material only. `--qualify DIRECTORY` creates
explicitly public deterministic signatures and genuine proofs for qualification;
its fixture seed must never be used for a funded wallet.

Run `bash pkg/research/dependency8288/qualify.sh /absolute/evidence/directory`
with Rust1.99.1 (including rustfmt) and the main module's Go toolchain. This runs
all Rust tests, real direct/recursive/merge/prune/mixed native controls, the Go
native wrapper campaign, and Go race tests. Missing native inputs fail; this
campaign never skips and never substitutes the fault backends used by unit tests.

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
