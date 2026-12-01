# Hegota M0/M1 checklist

Baseline: merged PRs #173/#174, `28506ab19e61f33198d24028a54c53060f9c3269`;
protocol runtime `511cbbc768bbc0f8bdc5487a5cb89fcd504cc856`.
Scope: start the versioned protocol research baseline (M0) and the pinned
PROOF-frame/account-migration implementation (M1). Existing qualified profiles
remain independently reproducible. Public activation is not selected.

- [x] Reconcile current EIP, PR and devnet identities; preserve exact source snapshots and dated discussion observations.
- [x] Define experimental profile identities, incompatibilities, case/evidence schemas and R01-R10 decision register.
- [x] Review selected primitive clauses and referenced parameters; inventory reusable paths and genuine native deltas.
- [x] Implement a separately selected offline PROOF primitive profile without changing existing default semantics.
- [x] Cover six-field encoding, hashes, static constraints, builtin verification, visibility predicate and gas reservation.
- [ ] Integrate native pure execution, PROOFPARAM/default authorization and admission under an explicit private profile.
- [ ] Exercise real account authorization/migration, failure, replay, recovery, sponsorship and upgrade boundaries.
- [x] Pin both SETCODEFROM revision identities and define the migration comparison matrix; retain unresolved gates.
- [ ] Execute that comparison in the native EVM without mixing revision semantics.
- [x] Add 14 independent goldens, actual builtin verification/negative cases and source/evidence controls.
- [x] Run focused race/vet, full local build, fuzz, tooling regressions and existing A-E source checks.
- [x] Record exact results, remaining M1 qualification work and public release gates in STATUS.md.
- [x] Commit owned launch changes with English documentation and commit messages.

M0's launch baseline and M1's initial primitive slice are delivered. Unchecked
items remain required for full M1 completion; no native-account or network
qualification is inferred from this checklist.
