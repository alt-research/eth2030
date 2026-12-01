# Hegota M0/M1 status

Published as [Draft PR #175](https://github.com/alt-research/eth2030/pull/175).
The draft tracks the launched M0 baseline and partial M1 scope, not a release.

Started December 1, 2026 (Asia/Shanghai), from merged PRs #173/#174 at
`28506ab19e61f33198d24028a54c53060f9c3269`. Protocol runtime remains based on
PR #173 at `511cbbc768bbc0f8bdc5487a5cb89fcd504cc856`.

M0's launch baseline is delivered. M1 targets EIPs PR #12714 at
`9c7074e01b8698e057aa46363761a902f4e3edd8`, as a pinned experimental proposal.
The devnet-3 tracker records the ACDT #105 direction toward PROOF frames, but
the PR is open and the EELS release baseline remains unassigned. Existing
signature-list and EIP-8504 profiles are not replaced by that observation.

## Delivered scope

The manifest preserves immutable PROOF/adoption/EthLib source bytes, dated
upstream observations, existing baseline digests and reference dependencies.
Three profiles and ten decision entries distinguish implemented baseline,
offline PROOF primitives and the unselected deferred-adoption candidate.
Case/result schemas, independent expectations and a strict runner make the
first experiment portable. See the [plan](../../plans/hegota-m0-m1/PLAN.md) and
[reproduction guide](../../plans/hegota-m0-m1/REPRODUCTION.md).

M1's first slice is a standalone research package and `hegota-lab`, with actual
six-field RLP, signature/wire hashes, static constraints, proof-byte gas pricing,
claim resolution, data-visibility predicate and builtin secp256k1/P-256/
leanSPHINCS verification. Native transaction/pool decoders reject the new wire
format. No native runtime imports this research package. Existing A-E rules,
read-only reference pins and qualification files are unchanged.

EthLib f0e41b61's constants, types and verifier blobs match the older pin;
other module changes are individually recorded. All 26 verification-case
subtrees match, and the new-pin KAT YAML matches the reused mirror's SHA-256.
That supports reference-vector reuse, not an independent formal proof check.

## Validation

- Go 1.26.8: full `go -C pkg build ./...` succeeds.
- Two new packages: 86 named race passes, zero failures/skips; vet succeeds.
- Codec fuzz: 3,520,754 executions in 15 seconds, no failure.
- 14 independent Python wire/hash/pricing goldens and four compiled-CLI cases
  pass, including actual valid/invalid leanSPHINCS and unsupported-verifier rejection.
- Complete existing/new tooling suite: 134 passes in normal and optimized
  Python 3.14; final scoped source/contract checks pass in both modes.
- Existing A/B/C/D/E source qualification checks all pass unchanged.

An initial attempt to extend the existing CI file correctly failed historical
source-bound A/C/E checks. The launch now uses a separate workflow; the original
CI file is byte-identical to the baseline, and all existing checks pass. No
frozen evidence or oracle was regenerated to hide that failure.

Source fingerprints, local log digests and commands are in
[QUALIFICATION.json](QUALIFICATION.json). Hosted outcomes, if any, must be
reported separately for the published head.

## Remaining M1 work

Pure EVM execution and isolated access sets; PROOFPARAM and default account
authorization; payment/receipt execution; public-prefix admission; native
RPC/P2P/Engine/DB consumers; explicit companion compositions; actual migration,
recovery, sponsorship, adoption-revision comparison, reorg/restart and independent
EL/CL devnet qualification remain required. Canonical paymaster/helper artifacts
in #12714 are not the old #12041 runtime. Official verifier addresses and devnet
release pins remain upstream gates.

Every portable result states authorization and transaction validity are
`not_evaluated`. M1 is not complete; no new native runtime, cross-client,
real-devnet, cryptographic-security-level or public-activation qualification is
claimed by this launch.
