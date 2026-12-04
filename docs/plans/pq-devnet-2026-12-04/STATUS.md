# PQ devnet test-plan status

Date: 4 December 2026 (Asia/Shanghai).

The remaining Chinese research, development/demo and baseline-catalog prose
has been translated into English, including all 240 baseline cases, fourteen
group descriptions and twelve gate descriptions in the machine-readable JSON.
IDs, source pins, profiles, priorities, phases, readiness and result states are
unchanged. This is a translation of the original snapshot, not a new upstream
review or a change to consensus rules.

Translation validation is recorded in
[TRANSLATION_VALIDATION.json](TRANSLATION_VALIDATION.json): no Chinese remains
in this plan directory; Markdown rows match JSON; only permitted prose fields
changed in the baseline data; document links and the existing tooling checks
pass. The unchanged main Go module builds locally.

Earlier native-run evidence below is historical and binds the pretranslation
catalog/controller hashes. Current admission correctly rejects that stale
binding; use its original revision for historical readmission or make a new
run. This translation did not rerun PQ native integration or devnet acceptance,
and does not rewrite historical artifact hashes.

The ecosystem coverage and script organization follow-up is complete within its
stated scope. The catalog now contains 366 acceptance obligations: the original
240 plus 126 version-specific ecosystem extensions in fourteen families. Each
extension specifies user/contract behavior, a state/result oracle, a negative
control, deployment pins, authorization dependencies and required evidence.
Related baseline assertions are linked for execution reuse, without presenting
them as independent experiments.

All 366 catalog results remain `not_run`. All 126 ecosystem transaction drivers
remain `not_implemented`. Their development sequence is explicit in
[RUN_SCRIPTS.md](RUN_SCRIPTS.md). This work does not claim completed application
compatibility or a running fully qualified PQ network.

The Python CLI provides catalog validation/export, complete profile planning,
read-only two-EL/two-CL network preflight, a reviewed historical native PQ
integration adapter, and independent artifact admission. It rejects incomplete
native execution, skipped tests, invalid parent/subtest lifecycles, stale or
unreviewed sources, malformed RPC replies, inconsistent roots/finality, wrong
contract bytes, stale controls and modified evidence. Contract reads are bound
to an EIP-1898 canonical block hash. Preflight and native results explicitly
report zero ecosystem cases passed and `full_pq_qualified: false`.

Ecosystem-tooling validation recorded before translation:

- Sixteen tooling unit/subprocess integration tests in both normal and Python
  optimized modes, including synthetic HTTP negative controls. These exercise
  orchestration, not network cryptography.
- Catalog integrity, baseline relationships, generated Markdown identity,
  local links, English updated documentation and whitespace checks.
- Actual native `go test -mod=readonly -p=1 -race -tags leanvm -json -count=1
  ./integration` at reviewed source commit
  `8acd44a22cf1a4cdc5aaaab87d8f77bfe5a5876a`: all thirty required parent/subtests
  passed, followed by independent source-bound artifact readmission. This
  remains the historical `9c7074e0` native EL profile and includes real PQ
  authorization/aggregation plus HTTP restart and short-reorg rollback/exact
  reinclusion controls. It is not a latest-8141/8288, CL, DC or DA qualification.
- The unchanged merged main Go module builds with
  `env -u GOROOT GOFLAGS=-p=4 go build ./...`.

[ECOSYSTEM_VALIDATION.json](ECOSYSTEM_VALIDATION.json) records commands, toolchain,
counts, run identity and evidence digests. Full raw native evidence remains in
the reported temporary local run directory and needs external archival for
long-term retention. The new CI workflow runs the offline tooling checks only;
hosted CI was not executed in this local task.

The original research/source baseline remains in
[VALIDATION.json](VALIDATION.json) and [sources.json](sources.json): 65 sources,
51 immutable text/code snapshots, twelve gates, eight public demos, and twenty
baseline obligations explicitly blocked by missing selected specifications.
The merged reading/build baseline is
`2ecbe5a3040f231fa70f11c4e9930499305a945d`; the separate native component commit
above does not imply it is merged or selected for a new network.

Draft conflicts and incomplete compositions remain isolated. No production Go,
legacy precompile behavior, consensus rules or read-only refs were changed.
Legacy PQ smoke output is explicitly excluded from qualification.

## PR #181 hosted CI runner compatibility

The initial hosted run failed during Python 3.9 installation because
`ubuntu-latest` resolved to Ubuntu 26.04, for which the official manifest had
no Python 3.9 x64 binary. Its failure also cancelled the other matrix job.
The workflow now pins Python 3.9 to Ubuntu 24.04 and Python 3.14 to Ubuntu
26.04, both listed in the official
[Python versions manifest](https://raw.githubusercontent.com/actions/python-versions/main/versions-manifest.json).
Disabling matrix fail-fast preserves independent evidence from both jobs.
The fix changes runner selection only; it does not weaken tests or qualify
any native/network feature. Current hosted outcomes are tracked in
[PR #181](https://github.com/alt-research/eth2030/pull/181/checks).
