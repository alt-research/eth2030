# PR #173 re-audit status

Baseline: `26b35a5886734f3d0e98a19275a4e6b255439ee5`, targeting merged
PR #172 master `7c3e2036288468ca47116e5f6fefb36880ea605e`.

Review is in progress. The initial remote snapshot is mergeable: nine checks
have passed and seven remain running, with no observed failures. Running checks
are not counted as successful qualification. This review preserves C01/C02
rule-composition boundaries, C03/C04 unspecified lifecycle/witness contracts,
unselected C05 semantics and the Profile 2/canonical-paymaster activation gates.

The HTTP sending regression reproduced a client-owned reporting defect: a
valid included Frame with failed execution lost its JSON receipt and sponsor
budget report. The CLI now preserves that report while retaining a nonzero
exit and identifying paid inclusion. It rejects foreign transaction receipts.
Native IL coverage now exercises fragmented entropy reads and concurrent
request-wide seed consumption; persistence faults verify that diagnostics do
not become a new storage prerequisite or swallow write failures. Qualification
and exact-head CI are pending for these changes.
