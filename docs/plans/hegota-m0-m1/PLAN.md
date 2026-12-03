# M0 and M1: executable Hegota protocol research

Started December 1, 2026 (Asia/Shanghai). Integration baseline:
`28506ab19e61f33198d24028a54c53060f9c3269`, including merged PRs #173 and #174.
The launch preserved the PR #173 runtime; the native campaign adds explicitly selected experiment adapters. The original checkout and
other feature worktrees are not implementation targets for this branch.

## Milestones and authority

M0 establishes an immutable-source inventory, mutually exclusive experiment
identities, a decision register and portable case/result contracts. M1 follows
with PROOF-frame execution and account lifecycle validation. Completing M0
does not complete M1. Implementation, offline primitives, native execution,
network qualification and public scheduling have separate evidence.

[The devnet-3 tracker](https://github.com/ethereum/execution-specs/issues/4069)
records that ACDT #105 selected the direction toward PROOF frames. EIPs PR
[#12714](https://github.com/ethereum/EIPs/pull/12714) remains open at
`9c7074e01b8698e057aa46363761a902f4e3edd8`; EELS #4105 is open, and the devnet
release base/tag has not been assigned. This is a concrete experimental target,
not authority for a public activation. The tracker also lists the proposed
SETCODEFROM revision #12716, which remains a separate candidate.

The complete PROOF text, deferred-adoption text and directly used EthLib
verification modules are archived under
[`specs/hegota/experiments/m0-m1`](../../../specs/hegota/experiments/m0-m1).
`manifest.json` binds immutable source URLs, Git blobs, SHA-256 and dated PR
observations. Existing A-E source locks and read-only `refs/` retain their pins.

## Reuse and genuine deltas

| Surface | Existing implementation reused | PROOF delta / integration gate |
| --- | --- | --- |
| Cryptography | Real secp256k1/P-256 libraries and Go leanSPHINCS verifier | Named verifier envelopes, low-s, key binding, full failure gas; TBD addresses remain explicit local choices |
| Frame fields | `types.Frame8141`, fee and gas-budget result structures | Six-field encoding removes `signatures`; proof signing data becomes an RLP list |
| Proof data | Existing hash primitives | Leading mode-4 claims, length/digest commitment, zero-message resolution, readable encoded-data predicate |
| Native EVM | Existing frame approval, journals, 2D gas, BAL and ordinary calls | Pure execution, isolated access sets, PROOFPARAM, new default code and full frame charging are implemented under an explicit private profile |
| Public pool | Existing prefix tracing, payer reservation and invalidation | Leading proofs, proof verifier dependencies and new paymaster/helper semantics are implemented under an explicit private profile |
| Network / storage | Existing typed envelopes, native Engine, receipts and DB replay | Native consumers support explicit six-field profiles; official devnet vectors and transition rules remain external gates |
| Migration | Existing immediate adoption and 8151 controls | Independent #12716 selector and lost-key failure cases; no protocol bypass |

The standalone research package is the adapter for the new wire semantics;
it does not add a second authoritative node decoder or executor. Never infer
mode-4 meaning solely from its number. The six-field envelope and EIP-8504's
seven-field dependency format are mutually exclusive. A seven-field keyed
PROOF envelope could collide with existing base readers and therefore needs
an explicit composition decision before native recognition.

## M1 delivery sequence

1. **Protocol primitives (initial slice).** Six-field RLP, wire/signing hashes,
   static constraints, proof-byte pricing, claim resolution/visibility and the
   three actual builtin verifiers. Independent goldens and negative controls.
   Portable offline runner; explicit exclusions in every result.
2. **Native isolated execution.** Pure opcode restrictions (including nested
   calls and rejection of later opcodes), active-precompile-only STATICCALL,
   delegation rejection, per-proof access sets, full declared proof charge,
   PROOFPARAM and default authorization. Preserve ordinary transaction behavior.
   Bind block gas schedule and verifier addresses in an explicit private profile.
3. **Account lifecycle and admission.** Real signed EVM tests: account/key
   migration, alternate recovery, foreign verifier/key/message, authority scope,
   replay, sponsor approval, paid body failure and revalidation. Reconcile the
   proposed canonical paymaster plus helper with #12041 rather than treating
   its old artifact as compatible. Full public-prefix trace coverage is required.
4. **Native consumers and persistence.** RPC, pool, P2P, builder/import, receipts,
   blobs, disk replay, reorg/restart and fork transitions. Freeze selected
   8250/7906/8272 compositions; unsupported combinations fail explicitly.
5. **Independent network qualification.** Consume released EELS fixtures when
   available; add an independent EL and compatible CL. Run signed positive and
   negative scenarios through actual binaries. Missing data is not a pass.

No M1 stage inherits a prior stage's qualification. In particular, verifying a
claim under another key may be perfectly valid while authorizing the sender
with that claim would be a wallet defect. A successful builtin-only result
does not inspect account code, payer state, nonce state or execution.

## Account migration experiment matrix

Each row requires native execution before it can become an M1 lifecycle pass.

| Scenario | Required observations |
| --- | --- |
| Empty account / default authorization | Trusted secp verifier, target-padded key, zero message, exact proof index; wrong index/key/verifier must reject |
| EIP-7702 delegate to regular PQ account | Storage and authority before/after adoption, nonces, code visibility and later valid PQ authorization |
| Recovery / key rotation | Authorized recovery succeeds; foreign key, module or session authority cannot silently upgrade account code |
| Lost ECDSA key | Existing delegate may lack an adoption route under #12716; preserve the failure as evidence, not an automatic protocol bypass |
| Immediate / deferred adoption | Same setup and operation across separate revisions; nested observations, per-frame writes, source mutation, reverts and atomic rollback |
| Sponsorship | Self-paid and sponsored success, bad approval, insufficient budget, paid body revert, exact receipts and payer charge |
| Reorg / restart / upgrade | Canonical bytes/hash, nonce and pool restoration, witness availability and recoverable account authorization |

The detailed candidate semantics remain sourced to their own revisions.
Experiments can propose amendments, but only a selected specification may
change the native protocol rules. M2's FOCIL/Engine composition work remains
separate; no omission exception or Profile 2 enforcement is introduced here.

## Portable evidence and review

Every case identifies schema, case ID, profile and raw transaction bytes.
Every result identifies normative revision, request digest, evaluated scope,
hashes/gas, builtin outcomes and explicit unevaluated authorization/validity.
The checker requires equality with frozen oracle expectations, rather than a
self-declared `completed` label. Source and expected-result mutations must fail.

Preserve historical failures and explain changes to inputs or interpretations.
Future benchmark reports must bind source, binary/image digests, host, seed,
workload, deadlines, raw samples and tails. Two instances of ETH2030 are not
independent EL implementations. No benchmark claim is made by this initial slice.

## Follow-up acceptance

M0's launch baseline is complete when all source identities, profiles, decisions,
portable contracts, independent goldens and checker controls are committed and
reproducible. M1 is complete only after sequence items 1-5 qualify, including
all required account scenarios, selected revisions and independent devnet
evidence. Track actual results and remaining work in the scoped
[review status](../../reviews/pr-175/STATUS.md).


## Native campaign progress

The native execution, account-fixture, admission, persistence and separate
adoption-revision adapters are implemented and locally tested. The current
[status](../../reviews/pr-175/STATUS.md) and source-bound native qualification
record supersede the launch-only implementation inventory. The offline CLI
continues to report primitive-only scope. Private two-pair devnet evidence is
tracked separately, and independent-EL/official-release acceptance remains
required before the full M1 milestone can be marked complete.
