# I0–I2 status

Updated 4 December 2026 (Asia/Shanghai). PR #179 remains a nonactivated component
laboratory: https://github.com/alt-research/eth2030/pull/179.

## PQ integration and end-to-end follow-up

The short-reorg follow-up now adds a bounded exact-byte confirmation controller
to every keyed positive case and requires independent CL finality before the
next case is signed. Schema-3 independent admission checks each lifecycle and
finalized bid. Matching prefinality peer receipts alone cannot advance the run.

The real PQ HTTP/subprocess test forces A inclusion, competing empty B rollback
and C reinclusion on two native Nodes. It verifies nonce/payment/storage rollback,
unchanged signed bytes, invalid-proof import rejection, exactly-once settlement,
canonical receipt replacement, replay rejection and finalized rewind protection.
Its EL-only finality scope is explicitly inadmissible as independent CL evidence.
The targeted race test passes three repetitions; the complete native/shared race
run passes 141 named tests without skips/failures. Fresh complete main regression
has 24,603 named passes and the same 124 explicit optional skips. No production
Go or EIP execution rule changed. See REORG_RECOVERY.md and REORG_VALIDATION.json;
final-head hosted results remain a separate publication gate.

The preceding review added explicit latest-component aggregate lifecycles,
historical-profile PQ authorization/rollback/settlement cases and a real-node
HTTP/pool/build/import/file-database restart test. The historical fixture fails
if the selected 9c7074e0 revision changes. It does not compose latest 040 and
8288 into consensus. A subprocess runner generates new OS-random PQ fixtures,
re-admits artifacts, checks eighteen negative/CLI scenarios and a separately
built cgo-disabled backend. Eight cryptographic negatives retain valid RLP,
hashes and metadata, forcing native rejection beyond shallow checks.

The evidence checker previously counted any nonzero probe exit as rejection;
it now requires the normal CLI error exit and diagnostic. Crashes, panic/signal
exits, empty failures and success-looking output fail qualification. New native
integration criteria and e2e workflow/tool hashes are mandatory source bindings.
Both Linux CI architectures execute the new e2e step and retain its artifacts.

Local validation: 137 native/shared named race passes across eight packages,
zero skips/failures; 158 Python tests in each mode, including 17 PQ tests per
mode; native/default/no-cgo tests, build/vet/module verification, main build and
A–E/M0/M1 record validators pass. See PQ_TESTING.md and
PQ_INTEGRATION_VALIDATION.json. Main-client Go sources/dependencies and prior
A/M1/full-suite identities are preserved. Four standalone indirect test-module
dependencies reuse the main client's existing pinned versions.

Five candidate heads remain unchanged/unmerged. Published master observation
is now edba685d. The latest 8141 EELS-address discussion still calls 0x81a1–0x81a3
temporary placeholders; no addresses or protocol rules were adopted from it.
PR #176/#177 heads and evidence-only overlap remain as previously recorded;
their future merged tree must be requalified. B01–B08, latest node/migration
integration and the new 8288 devnet remain gated.

Current-head hosted checks are linked above; the following sections preserve
earlier review results rather than relabeling them as this run.

## Earlier independent reviews

The second independent review rechecked published EIPs, candidate discussions
and overlapping PRs. Current pins remain 8141 040e94a4,8288 87000095,8437
acf1d0bd,8298 8e888ebe and Engine d2a7534c. Published master advanced to
94433ac7 by adding Draft EIP-8530 after EIP-8483; these consensus-layer PQ paths
are not activated here. Forty-one upstream files match their original Git blobs
and sizes; four extra archive EOF newlines were corrected, and the prior 8298
source is retained. See SECOND_REVIEW.md/JSON for current evidence and
LATEST_SPEC_AUDIT.md/JSON for the previous audit.

This review closes two additional evidence defects: replayed/incomplete native
test logs could qualify, and unpaired Unicode escapes were interpreted
differently by Go and Python. Admission now requires unique complete package
and test lifecycles and Unicode scalar strings in both readers. The fresh race
run has 112 unique named passes across eight packages, with no skips/failures;
Python normal/optimized suites each pass 153 tests. Real two-case generation,
two-/256-case readmission, negative proof controls, disabled/native controls,
build/vet and A–E/M0/M1 record checks pass. No main-client Go source changed in
this review, and its earlier full-suite evidence is preserved.

The follow-up fixes early allocation in both laboratory and node-facing
six-field decoding, separates the sixteen-distinct-dependency public-pool check
from block validity, and repairs two data races found by the full suite:
signature-cache lookup/promotion and announcement-trie hash caching. No
signature/trie algorithm, valid transaction encoding or consensus rule changed.
The earlier no-op-runner false positive, JSON parser disagreement and native
prover ownership fixes remain covered.

Previous complete validation at 6bf32936: 24,603 named main-module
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
Their shared evidence paths require new combined-tree qualification on merge,
not choosing a JSON side; see SECOND_REVIEW.md.

Historical initial evidence remains in VALIDATION.json and REVIEW_VALIDATION.json.
The branch was based on master81ad019f and rebased onto website-only master
0cbd16b4. The inherited PR178 website fingerprint issue was checked and corrected
without relabeling native runs; see SITE_BASELINE_RECHECK.json.
