# Replaying the public 8288 P0 vectors

See the [protocol decision](../../../docs/designs/eip8288-public-p0.md) and
[version pin](profile.json). The [P2 replay and example genesis](../../../docs/reviews/public8288-p2.md)
exercise the opt-in EL path. The keys derive from public fixture seeds. Never use them for funds or validators.

## Readers

Run from this directory using the repository Go toolchain and Rust 1.88+.

```sh
go test -mod=readonly -count=1 -v .
cargo test --locked
```

The Go tests decode typed transactions with go-ethereum RLP, check the
extended signing preimage, recompute the two wrapper IDs and exercise the
existing SDK022 triple parser. The independent Rust reader uses separate
RLP, sponge and SSZ code. Both recompute IDs, the resolved set, guest claims,
per-occurrence proof charges and header fields. Both reject the same 19
malformed inputs. These are offline readers for the fixture subset. Full
Lighthouse and eth2030 runtime acceptance is a later gate.

For native verification, download the pinned upstream public test reference
and the published Ethereum.LeanPq package once. The harness checks both
SHA-256 digests before loading them. It uses the package's native verifier
and the upstream Python implementation. No GPU, chain or service is needed
for the first replay.

```sh
inputs=$(mktemp -d)
curl -fsSL https://raw.githubusercontent.com/ethereum/lean-sphincs/e03316dff00781c6e11a9ddaba15d3f6b63a87d5/evm/sphincs.py -o "$inputs/sphincs.py"
curl -fsSL https://api.nuget.org/v3-flatcontainer/ethereum.leanpq/0.23.0-beta.3/ethereum.leanpq.0.23.0-beta.3.nupkg -o "$inputs/native.nupkg"
python3 -B qualify.py "$inputs/sphincs.py" "$inputs/native.nupkg"
```

For a fresh service replay use a clean leanVM-gpu checkout at the pinned
service commit. Follow its [build steps](https://github.com/alt-research/leanVM-gpu/blob/b4af241c23980a750c070fe83d82e52008378442/services/profiles/README.md)
through the three Metal profile builds, qualification with `--port` and
release workspace build. Set SERVICE to the absolute path of that checkout.

```sh
python3 -B qualify.py "$inputs/sphincs.py" "$inputs/native.nupkg" --service "$SERVICE" --backend metal
```

This launches disposable loopback mTLS identities, a Unix socket relay,
coordinator and two real workers. It replays all bytes by default. The
explicit `--write` option is only for intentional fixture regeneration
with the service. Reproduction requires exact artifact bytes. Other valid
proofs of the same statement can have different hashes.

## Corpus

* [vectors.json](fixtures/vectors.json) has seven typed transactions in
  fixture order. The chain ID, sender and dummy VERIFY frame are for hashing,
  without an account state transition. Hex strings omit the 0x prefix.
  The cases cover empty dependencies, full inline proof, zero sentinel,
  literal message, duplicate declarations, mixed inline and aggregate
  claims, and a second key sharing a literal message. Wire data precedes
  sentinel resolution. The mixed case uses the same resolved message in
  both modes and still requires the full inline witness.
* Take the union of all seven cases for the example block. For each
  wrapper retain the five dependency transactions sorted by transaction
  hash. For Mode 0 take the last 5646 bytes of each 5718-byte row in
  [records.bin](fixtures/records.bin). Mode 1 takes [v6.proof](fixtures/v6.proof).
  The first 72 bytes of each record reconstruct the service statement.
  [v7.proof](fixtures/v7.proof) proves that statement under the other guest.
* [invalid.json](fixtures/invalid.json) maps the fault to a complete typed
  transaction. Reject before accepting any proof. The separate Go mutation
  changes one inline signature byte while preserving the signing hash.
* [payloads.json](fixtures/payloads.json) rows give case name, local set,
  received proof, header set, header proof, verifier availability and
  expected result for the dependency check. The subset drops the first
  resolved entry. Changed flips the last proof bit. Oversized is 1048577
  zeros. Unchecked means reject on size before hashing. These checks
  assume other block rules already passed. SYNCING models local unavailability.

## Observations on 17 December 2026

On macOS arm64 the 16-claim Metal run produced 167632 v6 bytes and
179736 v7 bytes. Independent v6 native verification accepted the former,
rejected the latter and rejected a changed proof, subset, extra claim and
changed padding. The two service workers rejected each other's outputs.
The native verifier accepted a rotated claim list with a duplicate because
the set was unchanged. Go independently rejects such wire encodings.
The wrong same-version guest rejected the v6 bytes. AGG3 with one external
child and zero raw records produced an independently verified one-claim
subset. It failed verification against the original full set as required.
The upstream Python verifier accepted the direct signatures and rejected
a changed message suffix. All 12 payload checks passed on both replay paths.

**Open integration issue.** A fresh four-record Metal job produced a valid
standalone proof with zero GPU Merkle trees. The pinned coordinator requires
positive GPU work and returned Unavailable (3) for this same request.
Reproduced by `check_small`. Preserve this distinction from Invalid (1).
P1 needs a qualified same-guest small-batch route or explicit CPU lane
tested against real deadlines. No CUDA, WAN throughput, full-node or
sustained finality claim follows from these runs.
