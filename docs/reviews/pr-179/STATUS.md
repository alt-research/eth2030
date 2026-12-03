# I0–I2 status

Follow-up review in progress: the qualification wrapper accepted a no-op executable;
RLP allocation limits, evidence parser agreement and native proving ownership are
being audited. These are local tooling/resource issues, not permission to resolve
the B01–B08 consensus composition gates.

Updated 3 December 2026 (Asia/Shanghai). Started from upstream master81ad019f; rebased cleanly onto website-only master0cbd16b4.

The independently verifiable source-lock, fresh PQ signature/policy and real leanVM aggregation components are implemented and locally validated. This is a nonactivated component delivery. Full latest I1 node/pool/RPC/persisted-profile integration remains gated; I3–I6 and new devnets are not claimed complete.

Local validation: 79 native/VM test-subtest passes across 5 packages, zero skips/failures; 24,598 main-module test-subtest passes, 124 known optional skips, 228 passing packages and 21 packages without tests. Main build/vet, independent-module native/disabled build, vet, module verification and disabled/cgo-off tests pass. Python normal/optimized suites each pass 146 tests. Existing A–E and historical M1 checkers pass without rewriting their evidence. A 256-case fresh PQ exercise produced and verified real aggregates. See IMPLEMENTATION.md and VALIDATION.json for exact scope and measurements.

All B01–B08 composition gates remain recorded. No public schedule, generic transaction identity,8504 schema, main Go dependency lock, canonical paymaster runtime or FOCIL inclusion exception changed. PR #176/177 work is not duplicated.

Published as PR #179: https://github.com/alt-research/eth2030/pull/179. The branch was pushed to fyInALT:codex/pq-8288-i0-i2. Hosted checks are pending. Hosted results will be tied to the actual pushed head, separately from these local observations.

The first hosted main CI failed on a stale website-checker digest inherited from the PR178 master domain switch. The current site was rebuilt and its export assertions passed; the A/E website artifact digests and source-specific follow-ups were updated. No historical native run was relabeled. See SITE_BASELINE_RECHECK.json.
