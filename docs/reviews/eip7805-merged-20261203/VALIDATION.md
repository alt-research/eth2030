# Merged EIP-7805 validation

This is the historical December 3 qualification of `9addfb70`. Its source
manifest is retained at that Git revision. The December 4 merge with PR #176
and its new regression have separate results in
[MERGE_VALIDATION.md](MERGE_VALIDATION.md); current A-E manifests describe that
combined source, not the historical run below.

Executed December 3, 2026 (Asia/Shanghai), on Darwin arm64, Go 1.26.8.
Upstream base: `81ad019f7fe8d1c73cfc09ddd10668157d8edade`.
The source-file manifest and fingerprints identify the tested working tree;
the base revision alone is not the implementation identity.
Machine-readable results and individual control log digests are in
[`QUALIFICATION.json`](QUALIFICATION.json).

| Check | Observed result |
| --- | --- |
| Complete native Go module, uncached tests | 249 packages completed: 228 passed, 21 without runnable tests; 24,603 passing test/subtest events, zero failures |
| Optional full-suite skips | 124 named skips, individually recorded in `evidence/hegota-a/skipped-tests.json`; these are not conformance passes |
| Affected race selection | 26 packages passed, two without runnable tests; 122 passing test/subtest events, zero named skips/failures |
| Final byte and selection race regressions | Three byte/class tests and final diverse-selector tests passed after their fixture additions |
| Compiled semantic removals | All 53 active controls compiled and failed their intended native consumer; no build failure or missing test was accepted |
| A-E source/criterion checks | A: 7 tasks/26 criteria; B: 79 consumers; C: 106; D: 55; E: 59; all selected consumers passed |
| Historical native/direct-Geth baseline | All 12 independently executed cases passed, zero skips |
| Hegota Python controls | 141 tests passed in normal mode and 141 with `-O` |
| Devnet script controls | 98 tests passed in normal mode and 98 with `-O`, using Python 3.14.7 |
| Build/vet | Complete module and both native/wrapper entrypoints built; complete-module vet passed; both `--version` invocations succeeded |
| Website | Clean dependency install and static Next.js build passed |
| Independent frozen vectors | Encoding, semantic, EIP-8250 and PROOF golden checks passed without regenerating expectations |

## Native behavior covered

- Local IL selection, canonical 8 KiB budgets and the legacy pool helper filter
  Frames/blob carriers while retaining later ordinary transactions.
- The builder ignores Frame IL obligations without removing ordinary pool
  execution. A raw IL never supplies an authenticated PQ witness; submitted pool
  witnesses still travel through actual Engine build/import validation.
- An omitted Frame whose VERIFY would revert is excluded. Old version-3 live
  verdicts are recomputed; old compact verdicts require view resubmission.
  Native RPC, import, finalization and restart consumers remain exercised.
- The near-8 MiB test actually builds/imports 128 signed transactions and checks
  the real RLP boundary before testing the new byte-ineligible omission excuse.
- The expected limit is independently fixed at 8,384,512 bytes. A compiled
  one-byte increase of the production limit is detected. Exact byte equality
  fits; one byte over does not. Candidate framing, overflow,
  independent larger/smaller candidates, ordinary block Frame bytes, final BAL,
  typed/nonempty requests and ignored empty/type-only requests are covered.
- A real final system call produces withdrawal requests after user transactions.
  Tests exercise atomic storage, commitment mismatch, missing historical rows,
  pruned BAL reconstruction and unchanged canonical state. Missing/corrupt data
  cannot become a zero-byte satisfaction result.

The complete run's SHA-256 is
`78707b9b4fc0d288d41b08b7d11f1ef0cc01d7f5e6a0629e8bb67615c418895f`.
Source-bound A-E/native-M1 reports were refreshed from this complete passing
run; older network and reference-model observations retain their original scope.

## Controls and retained boundaries

Fourteen older controls depended on superseded Frame IL enforcement,
unauthenticated raw-IL witness recovery or their failed-build retry scenarios.
They are retired, and thirteen controls for the new exclusion/byte/storage rules
are added. Their historical results remain in Git. The pool exclusion removal
mutates both defensive selector layers: removing only one still leaves the
other functioning and cannot demonstrate a missing behavioral check.

An initial local script run used Python 3.9/3.12, which cannot provide the
existing Python 3.14 `compression.zstd` API. Both script-control modes passed
with Python 3.14.7; no test was disabled and no production workaround was added.

The source pins and original M0 baseline are preserved. The archived PR173
Group E register retains SHA-256
`d1b0fe33fa6e196519d5a7198e5b36ea0ba652da9cccded1118ce5159655f3fe`.
Current EIP-7805 bytes match upstream Git blob
`4cb16f55ecb24d368d8f8a907b25857c34e9277e`.

This is local native qualification, including actual RPC and database lifecycle
consumers. No new Docker/Kurtosis, independent-client network or public-fork
activation is claimed. Frame-enforcing extensions, Profile 2, omitted-witness
and aggregate compositions remain isolated. Engine lifecycle gaps are retained
without introducing new error codes, view ownership or consensus rules.

## Reproduction

From the repository root, use the commands in [README.md](README.md). The race
selection and per-control consumers are recorded in `QUALIFICATION.json`.
For existing devnet script controls use Python 3.14 or later:

```sh
python3.14 -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
python3.14 -O -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
npm --prefix site ci --ignore-scripts
npm --prefix site run build
```

All nine primary CI jobs passed for implementation commit `38716c91`
([run](https://github.com/alt-research/eth2030/actions/runs/47098398317)).
The final follow-up only strengthens the independent byte-limit test oracle and
refreshes its complete native/race/control evidence; it changes no production
rule. Hosted checks for the latest PR head are a separate result.

Hosted CI and publication are recorded on the English GitHub PR. They are
separate from the local results above.
