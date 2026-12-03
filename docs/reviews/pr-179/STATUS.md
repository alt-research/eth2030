# I0–I2 status

Updated 4 December 2026 (Asia/Shanghai). PR #179 remains a nonactivated component
laboratory: https://github.com/alt-research/eth2030/pull/179.

The latest-spec audit re-fetched published EIPs and candidate discussions, then
caught 8298 advancing during the audit. Current pins are 8141 040e94a4,8288
87000095,8437 acf1d0bd,8298 8e888ebe and Engine d2a7534c. Published master
advanced to e8e0f375 by adding Draft EIP-8483; that consensus registration path
was not activated. Forty-one upstream files now match their original Git blobs
and sizes; four extra archive EOF newlines were corrected, and the prior 8298
source is retained. See LATEST_SPEC_AUDIT.md and LATEST_SPEC_AUDIT.json.

The follow-up fixes early allocation in both laboratory and node-facing
six-field decoding, separates the sixteen-distinct-dependency public-pool check
from block validity, and repairs two data races found by the full suite:
signature-cache lookup/promotion and announcement-trie hash caching. No
signature/trie algorithm, valid transaction encoding or consensus rule changed.
The earlier no-op-runner false positive, JSON parser disagreement and native
prover ownership fixes remain covered.

Fresh local validation after all executable changes: 24,603 named main-module
passes in both complete normal and race suites, zero failures, 124 explicit
optional named skips in each, 228 passing packages and 21 packages without
tests. Build/vet and both entrypoint builds/version controls pass. The PQ and
shared-safety qualification has 109 named passes across eight packages with no
skips/failures. Python tooling passes 151 tests in each mode. Native/disabled
controls, module verification, two-/256-case readmission and A–E/M1 checkers
pass. Fresh A/M1 evidence is bound to the changed shared source files; previous
report/log identities are retained in SHARED_SAFETY_VALIDATION.json.

Current-head hosted results are tracked at
https://github.com/alt-research/eth2030/pull/179/checks. Earlier green heads are
historical results, not this follow-up's CI evidence.

Full latest I1 node/pool/RPC/persisted-profile integration, I3–I6 and a new 8288
devnet remain gated. B01–B08 are unchanged: witness-bound identity versus
stripping, native-verifier address/call/BAL semantics, reference qualification
and adoption composition must be resolved before activation. The public-pool
count helper is not pool admission. State-changing native integration still
explicitly selects 9c7074e0; no new canonical-paymaster runtime, public schedule
or FOCIL inclusion exception was installed. PR #176/177 fixes are not duplicated.

Historical initial evidence remains in VALIDATION.json and REVIEW_VALIDATION.json.
The branch was based on master81ad019f and rebased onto website-only master
0cbd16b4. The inherited PR178 website fingerprint issue was checked and corrected
without relabeling native runs; see SITE_BASELINE_RECHECK.json.
