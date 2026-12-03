# Second independent PR #179 review

Reviewed 4 December 2026 (Asia/Shanghai), against worktree base `f9f18685`.
`SECOND_REVIEW.json` records source, tool, log and artifact identities. Prior
validation records retain their original identities and results.

## Current specification authority

The five candidate heads are unchanged: 8141 `040e94a4`,8288 `87000095`,8437
`acf1d0bd`,8298 `8e888ebe`, and Engine `d2a7534c`. They remain unmerged Draft
proposals. Published master advanced from `e8e0f375` to
[`94433ac7`](https://github.com/ethereum/EIPs/commit/94433ac718cc93de3a0cc1ce674c019ccd4d1d5f)
by adding Draft EIP-8530 only; the four audited published EIPs did not change.
The source lock updates the observation without changing candidate pins,
archived source bytes or component rules.

[EIP-8530](https://github.com/ethereum/EIPs/blob/94433ac718cc93de3a0cc1ce674c019ccd4d1d5f/EIPS/eip-8530.md)
proposes consensus-layer XMSS signatures, STARK aggregation and migration using
8483 registration. It does not authorize XMSS claims in the current 8288
SPHINCS-only execution-layer aggregate. No CL fork, registration contract or
request type was added here.

Recent 8141 discussions still leave protocol-address outside-call failure scope,
warmness, delegation, BAL and SELFDESTRUCT beneficiary handling open. The
TXPARAM 0x0B suggestion is still a comment, not a changed selector table. The
8288 PR body's identity proposal does not reconcile the normative stripped
encoding with 8141's witness-bound transaction ID.

The latest [8298 replies](https://github.com/ethereum/EIPs/pull/12716#discussion_r4787138438)
explain why source code must precede the adopting transaction; merely disabling
SELFDESTRUCT would not preserve code availability. Other replies confirm
same-code DELEGATECALL by code hash, grouping system calls at one BAL index, and
charging the source-access cost even when warm. Those explanations agree with
the already locked `8e888ebe` text. The [migration discussion](https://ethereum-magicians.org/t/eip-8298-setcodefrom-code-reuse-instruction/28779/24)
still requires revising the type-4 migration flow: adoption takes effect after
the transaction, so splitting calls within that transaction does not run the
new code. No migration flow was invented in this review.

The latest 8141/8288/8437 forum records retain their earlier post counts and
last-post times. 8141 post 190 remains a state-budget design warning, not an
adopted fallback or cap. All B01–B08 gates remain unchanged.

## Confirmed defects and fixes

| Finding | Reproduction and correction |
| --- | --- |
| Replayed or incomplete native test evidence was accepted | Concatenating the authentic 109-pass log twice produced 218 passes and still qualified. Admission now requires exactly one started/completed execution of each of the eight selected packages, one run/pass lifecycle per test, valid pause/continue transitions, and completion of every started test. Unexpected packages, replay, orphan passes, duplicate completions, unfinished tests, skips/failures, unknown actions and logs over 16 MiB are rejected. Unique passes are counted. |
| Unicode escape handling disagreed between Go and Python | A real bundle with timing keys `\ud800` and `\udc00` passed the independent oracle but failed native JSON admission because Go replaced both with U+FFFD. Both tools now reject unpaired surrogates in all string values and object keys. Paired escapes, literal Unicode, U+FFFD and escaped backslashes remain accepted. This is the local evidence schema, not a new EIP wire restriction. |

Regression tests include realistic synthetic lifecycle controls, replayed logs,
invalid Unicode names/values, valid scalar controls and an explicit log budget.
Synthetic test records only test the checker; native qualification uses the
fresh real run. The native Unicode regression is a mandatory owned test.

The review also traced immutable transaction views, claim normalization,
exact-set verification, child import/cleanup locking, union/prune budgets,
metadata ownership and disabled-backend behavior. No further confirmed defect
was found in those paths. Finite checks do not establish full reference
equivalence or a cryptographic security audit.

## Overlap and merge discipline

PRs [#176](https://github.com/alt-research/eth2030/pull/176) (`f086b91f`) and
[#177](https://github.com/alt-research/eth2030/pull/177) (`9addfb70`) have no
production Go or Go-test file overlap with #179 at this observation. Their
functional fixes were not copied and FOCIL Frame inclusion remains disabled.

They do overlap validation outputs, including
`docs/reviews/pr-175/NATIVE_QUALIFICATION.json`,
`evidence/hegota-a/{runtime,skipped-tests,verification}.json`, and
`evidence/hegota-e/verification.json`. These are independent source-bound runs,
so an eventual merge must requalify the combined tree and preserve old run
identities. Selecting one JSON side or copying its source fingerprints would
not validate the merged client. Current PR #179 remains independently tested
against its recorded master base; no unmerged dependency is required.

## Validation and boundaries

The fresh native race log contains 112 unique named passes across eight
packages, with no skips or failures. Normal and optimized Python tooling each
pass 153 tests. Native/default/cgo-disabled module controls, build/vet/module
verification, main-client build and targeted shared-source vet pass. The new
two-case bundle is generated using real signing/proving, re-admitted and
challenged with both digest-preserving invalid-proof controls. The existing
256-case bundle is re-admitted; a new 256-case proving measurement is not
claimed. A–E and M0/M1 validators pass without changing their source-bound
historical records.

This review changes the standalone JSON reader and Python evidence admission;
main-client Go source/dependencies are unchanged from `6bf32936`. The previous
complete main normal/race runs (24,603 named passes and 124 explicit optional
skips each) remain identified by `LATEST_SPEC_AUDIT.json` and
`SHARED_SAFETY_VALIDATION.json`. They are not relabeled as new runs.

Hosted results must be read for the actual pushed head at
https://github.com/alt-research/eth2030/pull/179/checks. Green results for
`6bf32936` are historical. The proof protocol, signature algorithms, candidate
wire/hash rules and consensus activation are unchanged. Latest-profile node
execution, full migration, I3–I6 and a new 8288 devnet remain gated.
