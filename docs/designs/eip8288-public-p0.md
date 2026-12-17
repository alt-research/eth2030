# Public testnet P0 protocol decision · 17 December 2026

**Decision.** Use `eth2030-8288-p0-v6` on an independent experimental genesis. Freeze
the [machine-readable pin](../../pkg/research/public8288/profile.json) and
[interop vectors](../../pkg/research/public8288/README.md) for integration work.
This decision changes no running network. The 90-byte dependency and the
extended claim lookup below are eth2030 extensions. Ethereum has assigned
neither this encoding nor this verification key.

## Upstream boundary

| Source | Adopted rule | Difference in P0 |
| --- | --- | --- |
| [8141 at 17e50434](https://github.com/ethereum/EIPs/blob/17e50434e1fa956e166e6904da52d7d704b8ed87/EIPS/eip-8141.md) | Seven-field type 6, reserved empty nonce keys, PROOF prefix, length-delimited claims, two signing hash widths, witness-bound transaction ID | Add a distinct Mode 5 declaration after the PROOF prefix |
| [8288 at 7188434f](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md) | Exact dependency union, two wrapper modes, execution and proof charges, payload proof and two header fields | Replace the draft 96-byte triples in this lineage only. Define the two unresolved verifier and digest choices below |
| [8437 at 81a90efc](https://github.com/ethereum/EIPs/blob/81a90efc672bdd6130c813d8dae005e5b3a8ce5b/EIPS/eip-8437.md) | Canonical transaction order, wrapper form and size | The draft mandates 96 bytes. Do not advertise eth/75 for P0 |
| [Gloas payload](https://github.com/ethereum/consensus-specs/blob/d2021d2719235f0df4726a1d330502cb15aa8ea3/specs/gloas/beacon-chain.md) | Base payload and envelope | The dependency field is an experimental extension. Its independent SSZ value root is tested here |
| [leanSPHINCS](https://github.com/ethereum/lean-sphincs/blob/e03316dff00781c6e11a9ddaba15d3f6b63a87d5/formal/Scheme/Spec.lean) | 36-byte public key, 36-byte verifier message, 5,646-byte signature | Use the 8141 padding rule only at the cryptographic boundary |

The current 8288 draft has a 32-byte key slot. Truncating a key loses
information. Hashing the key leaves a historical verifier unable to reconstruct
the raw key needed by this guest from the transaction. [PR 12787](https://github.com/ethereum/EIPs/pull/12787)
uses an earlier claim layout. It remains a proposal. Reserve Mode 5 exclusively
for this extension here. Coactivation with a conflicting COMMIT assignment is
forbidden pending a deliberate version decision ([PR 12869](https://github.com/ethereum/EIPs/pull/12869)).
The [EF overview](https://pq.ethereum.org/briefs/eip8288/) separates direct
proof testing from recursive aggregation.

### Why a distinct declaration is necessary

8141 signs the raw claim and proof length, then includes every actual PROOF
digest in the transaction ID. A proof of a key/message set cannot authenticate
an arbitrary supplied witness digest, the number of occurrences or their frame
order. Two transactions differing only in a proof byte have the same signing
preimage and different IDs. Keep every original Mode 3 proof and execute its
verifier. Never convert an already signed Mode 3 into Mode 5. A future
stripping profile needs a different guest and an authenticated per-occurrence
digest and length mapping. No such guest is assumed here.

## Signed transaction and execution

All integers in the transaction use canonical Ethereum RLP. Concatenation is
written as `||`. Byte lengths below are exact. Hashes use Ethereum Keccak.

1. Parse `06 || RLP([chain_id, [], nonce, sender, frames, fees, blobs])`.
   Apply 8141 shape, gas, fee, blob, sender, approval and execution rules.
   Frames are `[mode,flags,target,[execution,state],value,data]`.
   The grammar is zero or more Mode 3, then zero or more Mode 5, then the
   ordinary 8141 frames. Preserve all ordinary validation obligations.
2. Mode 3 keeps 8141 rules. The leanSPHINCS verifier is address 0x81a3.
   Its data is a 70-byte raw claim followed by exactly 5,646 proof bytes.
   Minimum execution limit is 21,300 including warm entry. Other proof
   verifiers stay inline. In particular, the generic 40-byte sentinel does
   not enable a 40-byte message for this verifier.
3. Mode 5 has absent target (empty RLP string), zero flags, value and state
   limit, and no batch membership. Data is 1 to 256 consecutive 90-byte
   entries. Each is the 20-byte big-endian address 0x81a3 followed by
   `0x24 || 0x20 || PK.seed[18] || PK.root[18] || raw_msg[32]`.
   Require a nonzero key and exact widths. Reject other verifiers, legacy
   triples, contract claims, STARK declarations, unknown flags and trailing
   bytes. No proof or witness digest occupies this frame.
4. Execution limit equals 3,000 times the raw declaration count, charged in
   full with no code execution, extra account access or state charge.
   Add 30,000 per raw declaration to both the intrinsic and floor branches
   before taking the maximum. Duplicates and reverted calls still pay.
   Include the prefix in the 8141 mempool validation budget. A Mode 5 receipt
   succeeds with the declared execution cost and no logs.
5. For signing, replace only Mode 3 data by the RLP list
   `[raw_claim, proof_byte_length]`. Hash type byte and elided payload once
   using Ethereum's Keccak sponge, rate 136, suffix 0x01. Take its first
   40 bytes as H40 and their first 32 as H32. Never hash a substituted
   transaction. Resolve a 32-zero message to H32. Other 32-byte messages
   are literal. Generic inline claims retain 8141's separate 40-zero rule.
6. Transaction ID is `Keccak256(06 || RLP([H32, Keccak256(concat(proof_digests))]))`.
   Each Mode 3 contributes Keccak256 of its proof bytes, including empty
   proofs and duplicates, in frame order. Mode 5 contributes none. The trie
   keeps complete typed transaction bytes. A replacement wrapper or recursive
   proof cannot change the transaction ID.
7. Preserve the original Mode 5 data for frame reads. For this fork only,
   extend HASCLAIM with verified Mode 5 entries of the current transaction.
   Match the full zero-left-padded verifier word and the exact 70 resolved
   bytes including both lengths. Never substitute a zero sentinel in the
   lookup operand. A claim elsewhere in the block grants no authorization.
   No claim bypasses APPROVE. A sender authenticating this transaction must
   require its own H32 and key. A literal application message alone does not
   bind the chain, nonce or other frames.

## From declarations to proof

For each transaction resolve first, sort full 90-byte entries in ascending
unsigned byte order and remove exact duplicates. Apply the same set union
across a wrapper or the **actual** block selection. Retain occurrence order
separately for execution and accounting.

| View | Exact representation |
| --- | --- |
| Resolved entry D | verifier[20] + 24 20 (hex) + key[36] + resolved message[32] |
| Guest claim | key[36] + resolved message[32] + four zero bytes |
| Direct record | guest claim + signature[5646], total 5718 |
| Header block_deps_hash | Keccak256 of concatenated sorted unique D values |
| Header dependency_proof_hash | Keccak256 of the exact returned proof bytes |
| CL field | SSZ ByteList[1048576], including the length mix-in |

The projection is injective **only** on this restricted domain. The inverse
checks the four trailing zeros, removes them and restores the one fixed
verifier and both fixed length bytes. Additional verifiers or variable widths
require a new profile. The guest proves the exact projected set. It does
not consume our header hash directly. Each client recomputes D and the
commitments from the block. The EL also calls the pinned verifier on the
proof with zero XMSS claims and the projected leanSPHINCS set. Checking only
a header hash, a cache ticket, an RPC receipt or the server verdict is insufficient.

Use Revision 3 with proof protocol **6**, the exact full guest IV, source
and format ID in the pin. The protocol-level verification choice is the
fixed verifier implementation and guest program. The IV and transport
fingerprint are identity checks, not interchangeable verification keys.
The [v6 source](https://github.com/leanEthereum/leanVM/blob/c61a17c4349fc810cb3715cf6d7ae71a871da365/bindings/rust/src/aggregate.rs)
canonicalizes claims internally. Check wire order and cardinality before
calling it. The released [Ethereum.LeanPq 0.23.0-beta.3](https://www.nuget.org/packages/Ethereum.LeanPq/0.23.0-beta.3)
accepted the v6 bytes, rejected v7 and verified the pruned subset. An
independent same-number guest rejected v6. This is the interoperability
reason to choose v6. A second protocol cannot be negotiated into consensus
by the prover. A future v7 activation needs its own fork and historical
verifier.

## Admission, assembly and import

* Wrapper RLP is `[tx_bytes_list, mode, [deps, material]]`. Require a nonempty
  list of distinct complete typed transactions with dependencies in strictly
  ascending transaction-ID order. Use full non-blob transactions for this
  first public submission interface. Reject hash-only or blob submissions
  there until reference and sidecar transport are specified. Block rules
  remain independent of this admission restriction. Enforce a 2 MiB complete
  wrapper bound and 1 to 16 distinct dependencies per transaction and union.
  The 16 limit is mempool policy. No extra block cap follows from it.
* Recompute deps exactly. Mode 0 material is one signature per entry in that
  order, checked individually. Mode 1 carries one locally verified recursive
  proof for precisely that union, at most 1 MiB. The wrapper ID hashes the
  entire canonical RLP. Reject missing, extra, duplicate or misordered deps.
  Private capability and network identity must be distinct from dep5/1.
* Early aggregation may combine direct records and independently checked
  children. Select the final exact subset with no dependence on lost raw
  signatures. The service limits of 256 records, 16 children and 8192 claims
  per request are scheduling limits. A provider limit must never invalidate
  a valid imported block. Preserve local full proof bytes for import.
* Append dependency_proof_hash then block_deps_hash to the EL header.
  The Engine payload carries dependencyProof separately from the RLP body.
  At import require the field, bound its size before hashing, reconstruct
  both commitments and blockHash, and enforce empty bytes iff the set is
  empty. Both empty EL hashes are Keccak256 of the empty string. Reject
  completed verification failures and objective encoding or header mismatches.
  A missing local verifier on an otherwise well-formed nonempty payload
  produces SYNCING or an error. Retain proofs at least through weak
  subjectivity. Historical null/pruned, missing and present-empty are distinct.
* CL derives the same commitments from transaction bytes and the supplied
  proof. The SSZ field root alone does not establish block validity. Preserve
  EL validation and normal optimistic/finality rules.

## Compatibility and release conditions

Keep SDK022 / protocol 5, its 96-byte mode, old wire IDs, hashes, DB keys,
journals, validator history and scheduled dispatch intact. No live-chain
migration, signature translation or Orbit change. Select the profile by
chain configuration and historical fork before decoding. Length guessing
fails even for 1440 bytes (15 legacy triples or 16 new entries). Scope all
future caches and sessions by genesis, fork and pinned format. Use separate
data directories, fresh test keys and distinct chain, network and fork IDs.
The vector chain ID 8288001 is a fixture constant only.

P1 must first qualify small batches, pin deployment artifacts and define
network identifiers and EL/CL fork configuration. Require independent full
client execution, EVM claim visibility, fee and inclusion tests, peer sync,
restarts, reorgs, proof retention, builder deadlines and sustained finality
before public launch. The separate proof-frame proposal and upstream
transport can evolve without reinterpreting signed P0 bytes.
