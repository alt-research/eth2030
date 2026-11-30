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
not become a new storage prerequisite or swallow write failures. The Engine
guide now correctly documents parameterless, pool-generated GetIL and the
separate legacy/authenticated ingress paths. No consensus path was changed.

Fresh [local qualification](QUALIFICATION.json) passes: 245 completed packages /
24,303 named passes; A62/B79/C106/D55/E53 mandatory consumers in 35 race packages /
964 named passes, zero required skips; 13 focused race passes; all 54 compiled
semantic removals; 123 tooling tests in each Python mode; 70 devnet tests; full
build/vet, both entrypoints and 12/12 differential cases. All A–E source checks
pass after the final evidence refresh. Optional full-suite skips remain
inventoried. Expected oracles and read-only references are preserved.

Website source is byte-identical to the prior published qualification; that
build/export retains its original identity. Old-head CI outcomes do not qualify
the new source. Publication-head CI completion and links are maintained in the
[English PR description](https://github.com/alt-research/eth2030/pull/173), rather
than inferred from this frozen local report. The review follows those checks
after publication and fixes actionable failures without changing the gates.

## Hosted CI restart-fixture failure

At published head `c5b1610a`, the independent Heze run failed the invalid-IL
control after a CL restart. Both positive inclusion/finality and negative
VALID/false omission had already passed. Artifacts show the restarted side
missing parent payloads while its EL has deliberately zero peers; later
SYNCING results were correct. The runner now quiesces both validator services,
requires matching verified heads to settle, verifies retained decisions and
unchanged heads after restart, then resumes producers, including on failures.
Live-chain catchup is explicitly unqualified. The frozen Go qualification
remains byte-identical; fresh Python and source checks qualify this harness
change, followed by a new publication-head network run.

Fresh harness qualification passes 125 Python tests in each mode, the complete
local build and all A–E source checks. [CI_RESTART_FIX.json](CI_RESTART_FIX.json)
records the failed run, selected artifact digests, precise repair and preserved
Go-source equivalence. A new exact-head hosted run is required; it is not
pre-claimed here.
