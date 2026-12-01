# Pinned PROOF-frame primitives

This package is M1's first offline implementation slice, selected explicitly
as `proof-12714-9c7074e0`. Its authority is EIPs PR #12714 at
`9c7074e01b8698e057aa46363761a902f4e3edd8`. It is not imported by the node,
RPC, pool, Engine or production executor.

Implemented: canonical six-field RLP, signature-hash proof elision and optional
digest commitment, static fields, intrinsic/floor and execution/state reservation,
claim resolution/visibility predicate and actual builtin verifier inputs for
secp256k1, P-256 and leanSPHINCS. secp/P-256 enforce low-s and key binding.
Verification failure consumes all supplied precompile-call gas.

`VerifyBuiltins` checks only leading builtin claims. It cannot authorize the
sender or payer, consume a state nonce or execute a frame. An explicit-message
KAT can prove a claim without authorizing the transaction. The returned
precompile gas excludes frame-entry access and the full declared proof-frame
charge. No receipt or full-transaction gas claim follows from it. `FrameData`
is a tested visibility predicate, not a wired EVM opcode.

The proposal's three precompile addresses remain TBD. Every verification request
must supply three distinct local addresses. The local harness reserves addresses
below `0x0200` to avoid ordinary/RIP overlap; that extra guard is experiment
configuration policy, not a proposed assignment or an EIP validity constraint.
No address is installed in the native precompile maps.

leanSPHINCS reuses the real `crypto/leansphincs` verifier. The new proposal pins
EthLib `f0e41b61`; M0 archives its used source modules, compares Git blobs with
the prior pin and records all 26 identical verification-case directory trees.
The archived new-pin known-answer YAML is SHA-256 identical to the reused
leanVM-mirror case. Module changes are recorded individually; these observations
are not a proof of whole-program equivalence or a rerun of EthLib's Lean build.
The 26-case adapter tests retain all expected outcomes, including malformed
decoding cases. No signature generation or key-lifetime guarantee is introduced.

Native pure-context execution, PROOFPARAM, default account validation, payment,
public admission, migration, networking and persistence remain M1 work. Existing
8504 and signature-list rules are unchanged. The accompanying
[plan](../../../../docs/plans/hegota-m0-m1/PLAN.md) makes those boundaries explicit.
