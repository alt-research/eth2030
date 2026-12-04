# PR #173 re-audit status

> Superseded scope notice (December 3, 2026): merged EIPs #12723 now adds byte-capacity checks and excludes Frames/blob carriers from base FOCIL. The [current follow-up](../eip7805-merged-20261203/README.md) updates native consumers and cache version 4. The dated rules, results and C01/C02 reproductions below remain historical; they are not current unresolved base-rule conflicts. Frame enforcement, omitted-witness composition and Engine lifecycle gaps remain separate.

Baseline: `26b35a5886734f3d0e98a19275a4e6b255439ee5`, targeting merged
PR #172 master `7c3e2036288468ca47116e5f6fefb36880ea605e`.

At the initial remote snapshot the PR was mergeable: nine checks had passed
and seven remained running, with no observed failures. That historical snapshot
was not counted as completed qualification. This review preserves C01/C02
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

## Completed runtime qualification and normative-scope audit

The replacement runtime head `6fa7437b61b35b90aab9b49818c6a964648c07c5`
subsequently passed all 17 hosted checks, including all actual-proof families
and independent Heze acceptance. The English PR retains links, tested merge
identity, artifact digests and the earlier failed attempt separately.

The subsequent [normative-scope audit](NORMATIVE_SCOPE.md) found no additional
consensus defect or duplicate active executor in PR #173. All seven production
changes are classified by authority and scope. Fresh upstream file comparisons
reconcile historical 8250/8037/8038 references and explicitly separate the old
8369 research model from current Informational text. Unmerged proposals remain
unselected as consensus replacements. Mainnet defaults and experimental
recognition gates are unchanged; existing optional experiments are not claimed
to be finalized specifications or safe in every custom composition.

Fresh local validation passes 90 named tests in 12 packages with no skips or
failures, full build and all A–E source checks. This audit changes only scoped
review documents; runtime, tests, tooling, specifications, website and workflows
remain byte-identical to `6fa7437b`. Source hashes, test identities, open upstream
states and qualification limits are recorded in
[NORMATIVE_SCOPE_EVIDENCE.json](NORMATIVE_SCOPE_EVIDENCE.json) and
[NORMATIVE_UPSTREAM.json](NORMATIVE_UPSTREAM.json). Earlier hosted outcomes are
not relabeled as checks of later documentation commits. C01/C02, missing
lifecycle/witness contracts and the Profile 2/canonical-artifact release gates
remain open; this is not blanket Hegota release approval.

## Comprehensive devnet E2E campaign in progress

The user requested complete feature testing and stronger real-devnet E2E
coverage. Inventory includes Hegota A–E and the legacy feature runner. The local
host has neither Docker nor Kurtosis, so actual pinned network runs will use
the repository's hosted Linux workflow. Local native tests and harness
regressions remain independently executable. No historical or superficial
smoke result will be relabeled as a current feature E2E pass.

The campaign adds five explicit native feature profiles plus separate existing
Heze and blob/observer-history lanes. Public-key-only signed stimuli pass 75
named native execution regressions, including actual recent-root publication
then verification, paid rollback, assertion/event opcodes, adoption/recovery and
keyed replay domains. Harness admission independently requires all occurrences,
both peer verdicts, finality, CLI receipt retention and cleanup. Legacy scripts
cannot promote missing RPC/verifiers or absent Frame stimulus to a feature pass.
The old PASS table is reclassified as unqualified smoke descriptions; the
40-profile inventory is [LEGACY_SMOKE_AUDIT.json](LEGACY_SMOKE_AUDIT.json).

[DEVNET_TESTING.md](DEVNET_TESTING.md) documents exact pins, isolated topology,
each profile's assertions, commands and unresolved public composition gates.
Network qualification remains pending actual hosted execution at the new source.

Fresh [campaign local qualification](DEVNET_LOCAL.json) now passes 246 completed
Go packages / 24,378 named passes / 124 inventoried optional skips; every
A62/B79/C106/D55/E53 consumer also passes the fresh 36-package race run with
1,039 named passes and zero skips. Builds, both entrypoints, full vet, 12/12
differential cases, 125 source-tool tests in each Python mode and 86 devnet
harness tests in each mode pass. Source records are refreshed with explicit
historical proof/control identities; no old network run qualifies the new matrix.

Tool-only follow-ups now pass 90 devnet harness tests in each Python mode.
Rollback stimuli write distinct application values. The qualification wrapper
also handles the pinned package's actual native `--override.genesis=PATH` or
split startup interface, preserves the original genesis, forwards termination
to the proxy/native process group, and cleans its temporary copy. The immutable
[launcher source](https://github.com/ethpandaops/ethereum-package/blob/c4a8e15d40f0965f3728f776d72f1954440ad96b/src/el/geth/geth_launcher.star)
establishes that startup route; intercepting only positional init was insufficient.
Joined/split/missing/duplicate arguments, passthrough, exit and signal regressions
cover the repair. All Go files remain byte-identical to the qualified native
source; the hosted matrix must execute the repaired wrapper before qualification.

The harness now additionally binds each tested transaction to both exact
finalized beacon bids and both execution finalized heights. It waits for a
published recent root to become strictly older than both canonical heads and
drains in-flight proposals before restart instead of assuming a fixed sleep
proves stability. The ordinary and optimized devnet harness suites pass 91
tests; the native Go source and its complete/race qualification remain unchanged.

At PR head `f2b71dfb` (tested merge `5c5d0406`), hosted Heze and keyed lanes
passed, while extensions correctly failed native genesis validation because
the test profile omitted the EIP-8038 prerequisite schedule. Base/local-v1/
PR12041 each executed nine actual peer transaction scenarios before a CLI
negative-control expectation failed: both grant and cap were absent, so the
CLI correctly rejected the cap first. The real CLI HTTP reproduction confirms
nonzero exit, empty output and zero submissions. These are test setup/control
defects, not authorization bypasses or invented protocol exceptions.

[DEVNET_FAILURES.json](DEVNET_FAILURES.json) preserves exact failed source,
artifact hashes and observed cleanup. [DEVNET_CLI_REPRO.json](DEVNET_CLI_REPRO.json)
is explicitly a local HTTP unit reproduction, not network qualification. Frame
feature/history profiles now select the existing prerequisite gas schedule and
the CLI controls isolate one missing authorization condition at a time, retaining
actual stderr/exit records. Fresh ordinary/optimized harness runs pass 93 tests.
The repaired matrix remains pending; failed runs are not relabeled as passes.

The repaired `ab7c0365` / merge `f38db000` run passes Heze and all five feature
lanes (58 positive scenarios / 51 negative controls). All six ZIP digests were
verified and raw artifacts locally re-admitted. History fails honestly: the
selected CL predates the already-published trusted-checkpoint envelope fix and
repeatedly requires absent slot 191 while processing anchor slot 192. Sponsored
Frame slot 68 and blob slot 162 execute; original-envelope backfill is unqualified.
Owned cleanup succeeds. The failure ledger preserves this attempt.

Only history now selects the existing, independently built and previously
qualified descendant `a4ceb86e`; the other six CL pins remain unchanged. The
selected Heze anchor initialization and existing upstream regression establish
the boundary. No CL source or native consensus rule is edited, and the actual
new history run must pass before it is qualified. Wrong-source/pre-fix-image
regressions enforce the separate reference identity.

The next head's ordinary CI exposed an independent asynchronous metrics-test
race in `das/teragas`: delivery occurs before post-send counters are incremented.
The repair joins the existing worker after the last successful receive before
reading final metrics, also covering throughput/latency with explicit I/O errors.
Production Go, EIP implementations and consensus rules are unchanged. The
hosted failure and local validation remain in `CI_METRICS_FIX.json`. The active
external CL build is retained before publishing this test-only follow-up.

The metrics-only follow-up passes a fresh complete 246-package native run /
24,378 named passes / the same 124 optional skips. Every A62/B79/C106/D55/E53
consumer passes again; the existing required-consumer race remains at its
unchanged source. The metrics package passes 103 race tests and the three
affected tests pass 9,000 race repetitions. The full local build passes.

At `958e5817` / merge `940a4c6c`, all five feature lanes pass again. Heze's
functional checks pass, but PQ-byte sampling fails: peer 0 makes zero injected
PQ callbacks, peer 1 makes 28. Peer 0's last IL callback precedes restart. This
shows absent source callbacks, not proven peer packet loss. The old raw SSE
capture was lost on failed admission; exact sample counts cannot be invented.
The harness now retains raw capture on failure and waits within a declared
8–32-slot window for unchanged bidirectional thresholds. Polling readiness
cannot waive strict final peer admission. Production sources remain unchanged.

## Delivered campaign records and live publication tracking

All seven selected private profiles have actual source-qualified evidence: Heze
at `ab7c0365`, and the five feature lanes plus corrected-reference history at
`958e5817`. The history artifact ZIP was independently digest-verified; the
observer joins at slot 256 and recovers original slot 67/162 envelopes, followed
by successful EL restart receipt/storage/settlement readback and owned cleanup.
The record explicitly does not claim that one historical matrix passed all
seven lanes. Production sources agree across these heads.

[DEVNET_RESULTS.md](DEVNET_RESULTS.md) documents every A–E task range, what is
actually network-qualified, what retains native coverage, exact commands and
remaining specification/release boundaries. [DEVNET_NETWORK.json](DEVNET_NETWORK.json)
retains source-bound artifacts/digests and all case indexes. Fresh ordinary and
optimized Python runs pass 127 tool tests and 94 devnet tests; all five source
checkers pass. Full native/race/build qualifications retain exact source identity.

The metrics-only and strict sampling/capture follow-ups are prepared for
publication after the actual history run and independent CL cache completed.
Their replacement-head CI/network outcomes are tracked in the English PR, never
pre-claimed here. Upstream conflicts, missing contracts and optional-artifact
gates remain isolated; no public-complete claim or consensus edit is made.

## Second devnet and latest-specification re-audit in progress

Reconfirmed PR head `18dbeb94`, master `7c3e2036` and mergeability. The earlier
23-check result is historical evidence, not a substitute for this review.
This pass audits scenario identity/counts, paid-revert storage, state/fee/nonce
readback admission, historical envelope/finality binding and current upstream
specification identities. Unsupported compositions remain isolated.

The second audit reproduced feature-artifact false positives and corrected exact
scenario identity, raw state/fee/nonce validation, two-peer/rejection/restart
captures, reverting-contract storage and immediate code-adoption stimulus.
Independent raw admission now covers Heze and observer/blob history as well.
All source changes are test utilities, tests, evidence or documentation; shared
production consensus code is unchanged. The latest-source comparison covers
34 published EIPs, the canonical asset, eight Heze files and selected discussions;
8250's obsolete example is resolved upstream, while Informational Profile2 and
all unresolved composition/artifact gates remain isolated. See
[SECOND_DEVNET_AUDIT.md](SECOND_DEVNET_AUDIT.md). New hosted qualification is
required; no earlier version-1 capture is promoted to a version-2 pass.

Fresh second-audit local qualification passes 246 completed packages / 24,380
named passes / 124 inventoried optional skips, every A62/B79/C106/D55/E53
consumer, 36 required race packages / 1,039 named passes with zero skips, and
77 supplemental fixture/BAL race passes. Builds and affected vet pass. Python
normal and optimized modes each pass 128 specification-tool tests and 98 devnet
tests. Logs and exact source identities are in SECOND_DEVNET_LOCAL.json; the
original campaign records remain historical. Publication-head schema-2 network,
proof and CI completion is tracked live in the English PR after push.
