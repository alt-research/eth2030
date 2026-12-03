# Root-cause classification of the composition findings

> Superseded scope notice (December 3, 2026): merged EIPs #12723 now adds byte-capacity checks and excludes Frames/blob carriers from base FOCIL. The [current follow-up](../eip7805-merged-20261203/README.md) updates native consumers and cache version 4. The dated rules, results and C01/C02 reproductions below remain historical; they are not current unresolved base-rule conflicts. Frame enforcement, omitted-witness composition and Engine lifecycle gaps remain separate.

Reviewed November 30, 2026 (Asia/Shanghai). This narrows the terminology used in
[the implementation review](COMPOSITION_CONFLICTS.md). Eight findings do not
mean eight conflicts between EIPs.

## Classification rule

A cross-EIP rule conflict requires identifying the selected versions, the
simultaneous activation assumption, a concrete common input, and the rules that
cannot both deliver the required result for that input. An intentional extension
of an older rule is not itself a conflict. Nor are an unspecified combination,
two alternative revisions, a failed economic assumption, or a local policy
weakness. An EIP merged into the source repository is not necessarily scheduled
or active on a public network.

The review uses production source `4d8fc5c556c00461fb8e4b34e71b28ca62b2c43a`
and EIPs `b747d44e474129ddc4f70e34eb1e61e7e97f5d8a`. Engine main now is
`1159cb0b4a5e3be2b11ffc6dc2d19d8a13432d0a`; comparison with the selected
`9e85b16c` changes nullable historical withdrawals in Shanghai/Amsterdam, not
Bogota's IL lifecycle. Issues #1025/#1027 remain open. This classification does
not update the production source lock or claim requalification against every
new upstream change.

## Findings by cause

| Finding | Root cause | Conflict between current selected EIP rules? | Who can close it? |
| --- | --- | --- | --- |
| C01: general Frame in a base FOCIL IL | Pre-execution-only obligation versus execution-dependent Frame validity | Conditional cross-EIP composition conflict; reproduced locally, scope/solution still requires upstream agreement | Enforcing specification/fork composition; clients preserve both checks until a rule is selected |
| C02: transaction fits gas but not block bytes | Omission capacity does not cover an independent block-validity limit | Yes; explicitly acknowledged in upstream #12723 | Upstream eligibility/capacity rule and aligned implementations |
| C03: different ILs for one payload | Verdict context, retention and repeated-call semantics are unspecified | No; interface lifecycle gap plus a local last-view policy | Engine/CL agreement; clients can document and constrain their supported topology |
| C04: omitted PQ witness | No specified authenticated witness carriage/obligation for omitted dependencies | No closed combination exists to contradict; this is a missing extension, with 8504 still a draft PR | PQ/FOCIL/CL/Engine extension and vectors |
| C05: immediate versus deferred adoption | Current EIP-8298 versus its unmerged proposed replacement | No pair of simultaneously selected EIPs; incompatible revisions of one EIP | Upstream revision choice, then coordinated client changes |
| C06: token repayment rolls back but sponsor pays ETH | Application reimbursement depends on rollbackable body state | No; both EIPs consistently require this outcome | Sponsor/wallet authorization policy; a protocol exception needs a separate explicit rule |
| C07: Profile 2 helper differs from pending enforcement | Frozen local research model versus a newer unmerged target | No active consensus conflict; local reference must not be promoted to enforcement | Refresh/isolate the reference; upstream selects the enforcing profile |
| C08: identical fee-ordered ILs | Implementation-defined selection policy has no explicit diversity | No; allowed local strategy | Client policy and diversity measurements, without a consensus change |

## C02: directly confirmed cross-EIP capacity conflict

Selected [EIP-7805, Execution Layer](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-7805.md#execution-layer)
checks an omitted transaction's pre-execution validity and remaining execution/
state capacity. It has no block-byte exemption. Independently,
[EIP-7934, Block Size Cap](https://eips.ethereum.org/EIPS/eip-7934#block-size-cap)
makes an RLP block larger than 8 MiB invalid, regardless of gas.

For a payload B and missing transaction T, choose valid preconditions and enough
remaining gas, but an encoded B close enough to the byte limit that B plus T is
too large. Omitting T fails the current IL check; appending T violates block
validity. Upstream [#12723](https://github.com/ethereum/EIPs/pull/12723) explicitly
describes this same stuck-builder case and proposes a size exemption. The PR is
open, not merged. Our native size regression independently reproduces the
boundary and deliberately does not apply the proposed exemption.

This proves a failure for the fixed payload/candidate combination. It does not
prove that no alternative satisfying block can be constructed, or that the
chain necessarily halts. Replacing other transactions changes the input.
The cross-specification defect is that the stated inclusion obligation does
not fully account for actual payload appendability.

## C01: conditional Frame/FOCIL composition conflict

Selected EIP-7805 explicitly evaluates omitted candidates without executing them.
[EIP-8141, Behavior](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-8141.md#behavior)
requires a VERIFY revert or exceptional halt to invalidate the transaction.
Under simultaneous Frame/FOCIL activation, the current native path applies the
base omission predicate to decoded canonical Frames; it does not exclude them
just because Profile 2 enforcement is disabled.

A funded Frame can pass pre-execution structure, nonce, fee and reservation
checks while its account's VERIFY always reverts. For an otherwise valid payload
with sufficient remaining capacity, omission returns VALID/false. Inserting the
Frame cannot produce a valid payload. The current native tests reproduce both
the omission result and the builder's correct refusal to publish an unsatisfied
own-view result.

The reproduction is our evidence; it is not an assertion that an upstream
author has endorsed a particular fix. [#12394](https://github.com/ethereum/EIPs/pull/12394)
is an open enforcing proposal, and [the restricted-profile forum suggestion](https://ethereum-magicians.org/t/eip-7805-committee-based-fork-choice-enforced-inclusion-lists-focil/21578/19)
is not an adopted replacement. A transaction-class/eligibility boundary and
bounded validation procedure must be selected upstream. Client-specific pool
admission cannot define the consensus omission boundary for all committee ILs.

As for C02, this is conditional on the chosen activation and payload capacity.
Filling capacity or changing the payload can change the obligation. This review
does not claim an unconditional network-wide liveness failure.

## Why the other findings need different treatment

**C03 is missing interface semantics.** Current Bogota specifies a verdict for
the submitted IL and later use of a retained IL, but does not resolve all
different-view retries. [#1025](https://github.com/ethereum/execution-apis/issues/1025)
and [#1027](https://github.com/ethereum/execution-apis/issues/1027) discuss the
alternatives. Our reproduced false/true/false sequence observes the current
last-view implementation. It does not establish two contradictory EIP clauses,
nor a CL accepting an invalid fork-choice decision.

**C04 is a missing composition.** The [8504 draft](https://github.com/ethereum/EIPs/pull/12672)
defines witnesses for exactly the dependencies of included block transactions.
The selected FOCIL/Engine interface carries canonical IL transaction bytes.
Neither defines the required authenticated omitted-witness path. Adding an
extra omitted witness to the existing block union is not an implicit solution.
The unavailable error is a conservative implementation boundary, not proof that
two complete finalized specifications contradict each other.

**C05 is a revision decision.** The active optional implementation follows
immediate adoption. Open [#12716](https://github.com/ethereum/EIPs/pull/12716)
proposes deferral and own-code restrictions. Both cannot define the same fork's
SETCODEFROM semantics, but we have not selected both. The remaining application
compatibility concerns matter even though they are not cross-EIP contradictions.

**C06 is an economic consequence of consistent semantics.**
[EIP-7906](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-7906.md)
expressly restores execution-body state while retaining the payment-approved
prefix and gas charge. EIP-8141 does not guarantee irreversible token repayment
from a later body frame. If a sponsor assumes that guarantee, its policy needs
correction. Clients must not make body repayment survive a revert or erase gas
payment just to avoid the sponsor's loss.

**C07/C08 include work we own.** The Profile 2 helper is local research and has
no native enforcement caller; keeping its version and scope explicit is our
responsibility. Fee-ordered IL selection is also our strategy. Neither should
be deferred indefinitely on the grounds that an EIP first needs fixing.
The complete new Profile 2 protocol still requires an enforcing specification.

## Exclusions and resolved historical drift

- EIP-8250 changes the base nonce encoding intentionally. The current example
  now uses the same two-field fees as EIP-8141; the old three-field example is
  no longer an unresolved current conflict.
- EIP-8369 is Informational and expressly does not activate consensus rules.
  Its current fee and single-use nonce wording has been repaired. Its remaining
  root-prefix/model alignment and open enforcing PRs must not be mistaken for
  already active competing consensus rules.
- Pool reservation against max_fee and approval-time collection of max_cost
  serve different purposes. That distinction is not a fee contradiction.
- Canonical paymaster runtime standardization is an unresolved artifact/version
  decision. Our local and PR-12041 recognition profiles are mutually exclusive.
- EIP-8151 intentionally changes state dependence. Existing off-chain caches,
  bundlers or cross-chain fault-proof assumptions can become incompatible;
  this is not, by itself, proof of contradictory EL consensus requirements.
  In particular, [ERC-7562 OP-062](https://github.com/ethereum/ERCs/blob/master/ERCS/erc-7562.md)'s
  stateless-precompile assumption needs separate bundler-policy coordination
  when applying state-dependent recovery.
- The published runtime and all earlier test/probe evidence are unchanged.
  This document classifies those observations; it adds no new execution or
  exploit-reproduction claim.

Prioritize C01/C02 as upstream rule-composition work, C03/C04 as missing protocol
contracts, C05 as a version choice, and C06-C08 as explicitly scoped policy/model
work. Keep implementation defects separate whenever a failing conformance case
against a selected, unambiguous rule is actually found.
