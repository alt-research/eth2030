# I0–I2 status

Additional shared-decoder follow-up: a 90,036-byte six-field envelope caused the
node-facing route to allocate 10,000 frames before later validation. The shared
codec now preflights existing frame/blob counts. Both direct and generic entry
tests reject oversized collections with 3–5 allocations and preserve valid
boundary bytes. Full main/M1 validation and fresh source evidence are in progress.

Latest-spec consistency audit: re-fetched the published EIPs and all five
candidate/Engine heads; revisions remain unchanged. Fixed early blob-count
validation, added a separate sixteen-distinct-dependency public-pool component
check, corrected four extra archive EOF newlines and bound forty original Git
blobs/sizes in the source lock. SDK/EthLib/Engine lock checks are stricter.
102 native/VM named tests pass with race checks and no skips/failures; all 151
Python tooling tests pass in both modes. Native build/vet/module verification,
disabled controls and two-/256-case readmission pass. See LATEST_SPEC_AUDIT.md
and LATEST_SPEC_AUDIT.json. Current-head CI is tracked at the PR checks link;
old green runs and source-lock hashes remain historical evidence. No activated
consensus rule, public pool admission path or canonical-paymaster runtime changed.

Follow-up bug review completed locally: fixed a reproduced no-op-verifier false
positive, premature RLP/JSON allocations, native child ownership outside the
proving lock, Go/Python evidence schema disagreement and source-lock omission
checks. See BUG_REVIEW.md and REVIEW_VALIDATION.json. The updated run has 99
native/VM named passes with zero skips/failures and nine PQ Python tests in each
mode; native build/vet, module verification, disabled controls and two-/256-case
artifact readmission pass. Fixes were pushed in fc6376b9. Hosted status for the
follow-up is tracked at https://github.com/alt-research/eth2030/pull/179/checks;
the historical 21 green checks at 98c3b37d are not this follow-up's CI evidence.
The B01–B08 composition gates are unchanged.

Updated 3 December 2026 (Asia/Shanghai). Started from upstream master81ad019f; rebased cleanly onto website-only master0cbd16b4.

The independently verifiable source-lock, fresh PQ signature/policy and real leanVM aggregation components are implemented and locally validated. This is a nonactivated component delivery. Full latest I1 node/pool/RPC/persisted-profile integration remains gated; I3–I6 and new devnets are not claimed complete.

Local validation: 79 native/VM test-subtest passes across 5 packages, zero skips/failures; 24,598 main-module test-subtest passes, 124 known optional skips, 228 passing packages and 21 packages without tests. Main build/vet, independent-module native/disabled build, vet, module verification and disabled/cgo-off tests pass. Python normal/optimized suites each pass 146 tests. Existing A–E and historical M1 checkers pass without rewriting their evidence. A 256-case fresh PQ exercise produced and verified real aggregates. See IMPLEMENTATION.md and VALIDATION.json for exact scope and measurements.

All B01–B08 composition gates remain recorded. No public schedule, generic transaction identity,8504 schema, main Go dependency lock, canonical paymaster runtime or FOCIL inclusion exception changed. PR #176/177 work is not duplicated.

Published as PR #179: https://github.com/alt-research/eth2030/pull/179. The branch was pushed to fyInALT:codex/pq-8288-i0-i2. Hosted checks are pending. Hosted results will be tied to the actual pushed head, separately from these local observations.

The first hosted main CI failed on a stale website-checker digest inherited from the PR178 master domain switch. The current site was rebuilt and its export assertions passed; the A/E website artifact digests and source-specific follow-ups were updated. No historical native run was relabeled. See SITE_BASELINE_RECHECK.json.
