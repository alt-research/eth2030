# Hegota M0/M1 checklist

Baseline: merged PR #173, `511cbbc768bbc0f8bdc5487a5cb89fcd504cc856`.
Scope: start the versioned protocol research baseline (M0) and the pinned
PROOF-frame/account-migration implementation (M1). Existing qualified profiles
remain independently reproducible. Public activation is not selected.

- [ ] Reconcile current EIP, PR, discussion and devnet identities; preserve exact sources.
- [ ] Define experimental profile identities, incompatibilities, case/evidence format and decision register.
- [ ] Read the complete selected PROOF-frame revision and dependent rules; inventory reusable paths and genuine deltas.
- [ ] Implement a separately selected pinned PROOF profile without changing existing default semantics.
- [ ] Cover encoding, hashes, static constraints, verifier behavior, pure execution, introspection, gas and admission.
- [ ] Exercise real account authorization/migration, failure, replay, recovery, sponsorship and upgrade boundaries.
- [ ] Evaluate the selected SETCODEFROM revisions separately; retain unresolved upstream and composition gates.
- [ ] Add meaningful independent vectors, negative cases and source/evidence validation.
- [ ] Run focused regressions, complete local build and appropriate broader checks.
- [ ] Record exact results, remaining M1 qualification work and public release gates in STATUS.md.
- [ ] Commit owned changes with English documentation and commit messages.
