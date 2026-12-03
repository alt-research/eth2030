# Hegota A–E test results

> Superseded scope notice (December 3, 2026): merged EIPs #12723 now adds byte-capacity checks and excludes Frames/blob carriers from base FOCIL. The [current follow-up](../eip7805-merged-20261203/README.md) updates native consumers and cache version 4. The dated rules, results and C01/C02 reproductions below remain historical; they are not current unresolved base-rule conflicts. Frame enforcement, omitted-witness composition and Engine lifecycle gaps remain separate.

Historical campaign recorded November 30, 2026. The subsequent
[second audit](SECOND_DEVNET_AUDIT.md) reproduced incomplete artifact-admission
checks and adds schema-2 raw captures. Results below retain their original
source and admission strength; they do not qualify schema 2. Fresh exact-head
results are maintained in the English PR and require newly executed devnets.

Recorded November 30, 2026. All seven selected private profiles have actual
source-qualified network evidence below. The five Frame lanes cover **58 positive
scenarios and 51 negative controls**. This is per-profile evidence across named
sources, not a claim that one historical matrix passed every lane. Current-head
replacement CI and network outcomes are maintained in the
[English PR #173](https://github.com/alt-research/eth2030/pull/173). A pending run
is never counted as passed or substituted for these immutable records.

[DEVNET_NETWORK.json](DEVNET_NETWORK.json) records the exact tested merge, PR head,
independent CL version, artifact ZIP digest, key raw-file digests, transaction
index, resource ownership and local re-admission. All seven retained ZIP digests
were locally verified. Production Go is unchanged between these network sources
and the follow-up; the separate metrics-test change has fresh full qualification.

| Profile | Actual admitted result | PR head / tested merge | Artifact |
| --- | --- | --- | --- |
| `heze` | Signed inclusion, VALID/false omission, restart/exemptions; 64 bidirectional PQ-byte samples; owned cleanup passed | `ab7c0365` / `f38db000` | [15366781134](https://github.com/alt-research/eth2030/actions/runs/46393970290/artifacts/15366781134) |
| `base` | 11 positive / 11 negative; owned cleanup passed | `958e5817` / `940a4c6c` | [15369950262](https://github.com/alt-research/eth2030/actions/runs/46398627755/artifacts/15369950262) |
| `extensions` | 13 positive / 10 negative; owned cleanup passed | `958e5817` / `940a4c6c` | [15370165128](https://github.com/alt-research/eth2030/actions/runs/46398627755/artifacts/15370165128) |
| `keyed` | 12 positive / 10 negative; owned cleanup passed | `958e5817` / `940a4c6c` | [15369059041](https://github.com/alt-research/eth2030/actions/runs/46398627755/artifacts/15369059041) |
| `local-v1` | 11 positive / 10 negative; owned cleanup passed | `958e5817` / `940a4c6c` | [15368679563](https://github.com/alt-research/eth2030/actions/runs/46398627755/artifacts/15368679563) |
| `pr12041` | 11 positive / 10 negative; owned cleanup passed | `958e5817` / `940a4c6c` | [15369649017](https://github.com/alt-research/eth2030/actions/runs/46398627755/artifacts/15369649017) |
| `history` | Sponsored Frame + blob; 2 original historical envelopes from a new CL; EL restart readback; owned cleanup passed | `958e5817` / `940a4c6c` | [15370067856](https://github.com/alt-research/eth2030/actions/runs/46398627755/artifacts/15370067856) |

Five Frame lanes require both actual Engine VALID/satisfied records, canonical
receipts/state roots, exact payer charges, negative controls and both exact
finalized beacon payload bindings. Quiescent restart retains all tested receipts
and historical state. The CLI retains a paid-failure receipt and exits nonzero;
grant/cap failures occur before signing. Rollback stimuli write distinct new
values, so unchanged-value writes cannot conceal missing rollback.

History uses previously qualified independent CL `a4ceb86e`, containing existing
trusted-anchor fix `d8a064bf`; the other six lanes use `bc56927f`. The third CL
joins at slot 256 and recovers the original sponsored slot 67 and blob slot 162
envelopes. Its image matches the source CLs. Historical receipt, storage, payer
balance, original transaction bytes and ordered commitments survive readback.
The blob charges 131,072 blob gas and both execution/blob fees reconcile.

## Native and harness results

- Fresh full suite after the metrics-test repair: **246 packages completed /
  24,378 named passes / 124 inventoried optional skips / zero failures** at
  `0d35fced`. All A62/B79/C106/D55/E53 consumers pass; optional skips are unchanged.
- Required-consumer race qualification: **36 packages / 1,039 named passes /
  zero skips**, retained at its original unchanged Hegota source. The unrelated
  metrics package separately passes 103 race tests and 9,000 stress repetitions.
- Full build, both entrypoints, vet, 12/12 independent baseline cases and all
  five source checkers pass at their explicitly recorded identities.
- Fresh Python normal and optimized modes each pass **127 specification-tool
  tests and 94 devnet harness tests**. Harness tests are not network evidence.

[DEVNET_LOCAL.json](DEVNET_LOCAL.json) retains complete counts, required consumers,
skip inventory and source identities. [CI_METRICS_FIX.json](CI_METRICS_FIX.json)
retains the actual hosted failure and test-only repair; no production rule was
changed. Historical full/race/proof logs are not relabeled as fresh runs.

## A–E coverage boundaries

Every registered native consumer is required by `DEVNET_LOCAL.json`: A62/B79/
C106/D55/E53, all passing both full and race execution with zero required skips.
The 124 optional skips in the complete suite are inventoried separately.
A successful representative network scenario does not qualify every boundary
criterion or resolve an upstream protocol gate.

| Tasks | Native qualification | Real-network coverage and limit |
| --- | --- | --- |
| A: HGT-001,004–009 | Source locks, activation profiles, baseline, capability and mutation/source gates | Exact image/source checks, independent CL/package, build/startup/finality/cleanup; normative disagreement is not resolved by a successful chain |
| B: HGT-002,003,010 | Canonical codec, approval and introspection boundaries | All five Frame lanes sign canonical envelopes and require actual peer execution; 16 public-prefix and full-width boundary matrices remain native tests |
| B: HGT-011,012 | Execution/state/blob budgets, fees, refunds and journal ownership | Exact payer charges, successful writes/logs, paid failure, changed-value atomic rollback and skipped frames; history lane verifies actual blob charges |
| B: HGT-013–016 | Native dispatch, typed receipts/root, BAL and persistent decoding | RPC submission, canonical receipts and both peers' state roots; historical readback and EL restart. Full BAL serialization and every root/error boundary remain native tests |
| B: HGT-017 | Explicit EIP-8250 schema and nonce domains | `keyed` executes first/successor/single-use transactions, rejects replay and incompatible old schema; no speculative fee-schema combination |
| B: HGT-018,019 | Exact root vector, storage domains and authentication | Actual root publication then aged-root verification and rejection controls; ordinary ECDSA Frame signing. Complete curve/length/introspection boundaries remain native tests |
| C: HGT-020–022 | Public grammar, trace/dependency and expiry/root invalidation | Valid/invalid public transactions, expiry/root controls and explicit profile isolation; all dependency/cache/reorg permutations remain native tests |
| C: HGT-023,024 | Payer exposure, capped-grant policy, fees/replacement | Sponsored writes and paid failure, actual payer reconciliation and CLI grant/cap rejection. Aggregate exposure/replacement/withdrawal matrices remain native tests |
| C: HGT-025,026 | Plain/blob wire, pool ordering and candidate-context revalidation | FOCIL inclusion and original plain/blob historical envelopes. Five feature lanes deliberately inject both isolated EL pools; they do not prove EL gossip |
| C: HGT-027–029 | Actual HTTP RPC, simulation, connected-native peer propagation and restart consumers | Hosted CLI/RPC success/failure, third independent CL backfill and restart history; simulation and plain/blob EL propagation have native consumer coverage, not a new mixed-client devnet claim |
| D: HGT-030–034 | Frozen experimental direct-PQ profile; real verifier vectors; witness RPC/pool/peer/build/import and commitment controls | Heze measures canonical PQ transaction-byte gossip only. Full PQ validity/witness transport through the independent CL remains unavailable; 8504 is not enabled in these feature/history genesis profiles |
| D: HGT-035,036 | Immediate code adoption and account-code-class recovery/migration boundaries | `extensions` executes SETCODEFROM and code-restricted recovery; other lanes cover inactive adoption/default recovery. Deferred adoption remains unselected |
| D: HGT-037 | ASSERT and trace/event semantics, gas and whole-body rollback | `extensions` executes successful event assertions and failing assertions with state/log rollback; other lanes reject inactive ASSERT |
| E: HGT-040–045,047 | Heze SSZ/gossip/Engine/build/satisfaction/fork-choice and retained-view controls | Signed committee delivery, inclusion/finality, VALID/false omission and FULL-parent exclusion, malformed/nonce/gas-fit exemptions and CL restart. Exhaustive external reqresp/fork-digest and public-network behavior remain open |
| E: HGT-046 | Versioned research-only Profile 2 and production-caller rejection | Enforcement intentionally unavailable; no invented pre-execution witness mechanism |
| E: HGT-048 | Native PQ bounds and authenticated pipeline tests | Bidirectional same-host PQ-byte gossip measurements; not full PQ validity, omitted-witness carriage or public-network latency qualification |

## Failures and remaining boundaries

[DEVNET_FAILURES.json](DEVNET_FAILURES.json) preserves the invalid test-genesis
dependency selection, overlapping CLI negative conditions, pre-fix external CL
checkpoint failure and post-restart one-sided callback/sample failure. The first
four fixture/control failures pass at their named replacement sources. History
passes with the existing qualified checkpoint reference. The sampling follow-up
retains raw failed captures and allows an 8–32-slot bounded collection window;
eight samples per direction and 32 total remain mandatory, with strict final
peer-byte/callback admission. Replacement current-head results are tracked in
the PR; the failed source is never relabeled. A missing source callback alone
does not establish peer packet loss.

All 40 legacy profiles are classified in [LEGACY_SMOKE_AUDIT.json](LEGACY_SMOKE_AUDIT.json).
Missing RPC/verifiers/configuration and absent Frame transactions cannot pass.
Historical smoke descriptions are not feature qualification.

**Public release remains blocked.** C01/C02 and the C03/C04 missing contracts,
canonical-paymaster standardization, enforcing Profile 2, aggregate-proof and
complete independent PQ witness transport remain open. Selected experimental
profiles are tested explicitly; default-off does not prove arbitrary combinations
safe. No unsupported composition is enabled to manufacture network coverage.

## Reproduce and inspect

Use [DEVNET_TESTING.md](DEVNET_TESTING.md) for the exact seven-lane workflow,
private genesis dependencies, source pins, commands, topology and cleanup rules.
Use an initialized reference worktree and Python 3.14 for the full local harness.
The local host has no Docker/Kurtosis: hosted Linux runs supply real networks.

Download a listed ZIP with `gh api repos/alt-research/eth2030/actions/artifacts/ID/zip`,
compare SHA-256 with `DEVNET_NETWORK.json`, then inspect `network/evidence.json`,
`features.json`, `engine-0.json`, `engine-1.json` and `admission.json` for Frame
lanes. Re-run `run-hegota-features.py`'s `admit` against the exact source/profile.
For Heze inspect signed-list/omission/exemption records and the raw PQ journals;
for history inspect both original finalized envelope records and restart data.
Raw launch/service logs may contain ephemeral devnet auth; do not print or copy
credentials into review prose.

No expected oracle, reference submodule, transaction encoding or consensus rule
was changed by this testing campaign.
