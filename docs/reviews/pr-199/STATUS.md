# Independent EIP-8288 prover integration

## Current result, 2026-12-10

The user waived waiting for CI and confirmed that only generated Lean data and
caches should be cleaned. Every Lean validation job, tracked proof and expected
root is retained. Shipping EL ead38f37 passed all 15 CI checks, including both
genuine native architecture campaigns. GPU 3ff69d05 passed full LeanSPHINCS and
the axiom gate; full LeanVM failed from hosted-runner disk exhaustion after
approximately three hours. It is not qualified, and neither PR is merged.

Fresh private-genesis CPU, GPU HTTP v4, local independent verification, incremental
pruning, node-originated proving, producer outage and cold service restart passed
their actual canonical/state checks. Dora's 14 baseline and 3 additional GPU/builder
blocks matched original canonical materials. The complete network recovery gate
**failed** after exact empty-path restoration: CL2 initialized at 56 rather than
its pre-stop 62 and diverged from CL1. All nine services are now cleanly stopped;
all advanced signing histories/fences and complete snapshots remain local.

See [the acceptance report](local-native-gpu-acceptance.md) and
[public result/receipt hashes](local-native-gpu-acceptance.json). Later sections
are dated historical records; their former wait-for-CI gate is superseded by the
user's instruction. Complete devnet acceptance remains open.

Base: 57e89bdac3825266173c3a378155806875c673e3 (active SDK022 branch). GPU counterpart is stacked on unmerged PR 6 at 5584df95.

Implemented: HTTP v4 accepts independent or absent prover build metadata, while the local verifier executable and genesis-bound proof identity remain pinned. Separate remote proving admission cannot occupy local verification slots. HTTP v3, local IPC v3, proof protocol 5, independent header binding, private aggregation and expected roots remain intact. See [the operator guide](../../operations/independent-pq8288-prover.md).

## Validation on 2026-12-09

On 10.1.1.80, the original SDK worker at `9d84a9bf3f07f812c6ad7b7126787defa8db61f4` was built with Rust 1.100.0 and used unchanged as the local verifier. A separate GPU worker was built from `0b76058d9bbb24df521cdad4d62ae810af4b53ee` using CUDA 12.5.82, compute_75 and the RTX 2080 Ti. Their executable SHA-256 values differ:

- Local verifier: `89db8a95942c96df743eeac4e8b398915e0c06fb8cbd7094aa24058178a40bb0`.
- GPU prover: `b2d689686d8a1fb9e5498d2cd62089118d81d5128377ec479d54642583dc2f3c`.

Passed checks:

- Go 1.26.11: `go test ./core/dependency8288 ./node ./cmd/eth2030` and the same packages with `-race`.
- Full `go test -tags dependency8288_native ./core/dependency8288` with the original native SDK and genuine public qualification fixtures.
- A focused repeat of the final native test on the CPU service after adding zero-message and metadata-free coverage.
- The external-GPU `TestNativeIndependentProverWrappersAndBlockBinding`, including full/pruned/mixed aggregates, zero-message transaction binding, wrapper and block/header validation, absent build metadata, forged-output rejection and verifier availability during prover outage.
- `go build -trimpath -o /out/eth2030 ./cmd/eth2030`.
- GPU repository: 479 Rust workspace tests passed, with five existing upstream slow tests ignored by their unchanged declarations. All 11 new Python adapter cases passed on the actual CUDA worker. The CUDA process/library suite passed 19 Rust tests. No added test is skipped and no expected root was changed.
- GPU repository: `cargo fmt --all --check`, `cargo clippyall`, `cargo docall` and `cargo machete --with-metadata` passed with Rust 1.100.0.
- Five GPU-produced artifacts, including a fresh 16-signature aggregate, passed both exact and independent-header verification on the existing ARM SDK verifier. All five modified dependency digests were rejected. The 16-signature job reported two confirmed GPU trees.
- A parent-death positive/negative control retained the worker input writer: the unbound worker stayed alive and the bound worker stopped. The final adapter suite also verified absolute header deadlines and cold restart after timeout.

A manual CUDA campaign initially used the shared Cargo output path while a concurrent CPU workspace build replaced that binary. It failed the required-CUDA checks. Qualification was repeated successfully with the frozen CUDA binary above; the service privately pins/copies its executable and was unaffected. Future manual campaigns must use separate immutable binary receipts.

## Scope and remaining gates

The current EIP-8288 document and the pinned SDK022 genesis profile are separate authorities. This change improves remote proving for the existing private mode5 profile; it does not claim complete conformance to every subsequent EIP revision. It does not change genesis, transaction wire bytes, gas, guest code, proof encodings or consensus commitments.

Whole-devnet acceptance, physical Tesla T4 execution, WAN deadlines, streaming uploads and concurrent leaf scheduling have not been qualified by this change. Existing production devnet services were not restarted. The temporary GPU gateway was stopped, its worker exited and the device returned to zero utilization with no compute processes. Parent branches remain unmerged. Published as draft [EL PR 199](https://github.com/alt-research/eth2030/pull/199), paired with draft [GPU PR 7](https://github.com/alt-research/leanVM-gpu/pull/7). The EL runtime/test commit is `e3013184`; later tracker changes do not alter that tested source. Hosted CI and human review remain pending.

## CI repair in progress

The complete fresh default and race executions on 10.1.1.80 each completed all 256 main-module packages with no failures. All eight native PQ laboratory packages also passed with the real leanVM backend. Vet, both CLI builds, actual version invocations and the native/upstream baseline completed. Runtime/test inputs remain identical to c2030514; workflow and receipt-writer changes have separate validation.

The receipt generator requires complete package and source input inventories, actual default/race/PQ logs, real binary/version receipts, and exact equality with the existing baseline. It preserves earlier reports byte for byte, then regenerates current source records and runs checker tamper controls normally and under Python optimization. No expected root is rewritten. General CI also applies to the stacked PR target.

The paired Lean workflow no longer requires h1 for diff detection and defaults to a hosted proof runner. Swap allocation now checks disk capacity and retains build/log space; all full kernel and Rust/guest checks remain enabled. Hosted gates and full independent devnet acceptance are still pending.

## Fresh source receipts, 2026-12-10

Requalification passed all unchanged A-E/M1/PROOF/adoption/wallet checkers. Each full/default and race execution passed 25,286 named tests across all 256 packages, with the 120 existing optional exclusions recorded with their actual explanations. The separate native PQ campaign passed 233 tests in eight packages with zero skips. Both source-stamped CLI builds report c2030514. All 182 Python checker/tamper regressions passed normally and under optimization.

The eleven previous reports remain byte-identical to their c2030514 Git blobs under `ci-evidence-history/`; their earlier network and mutation campaigns remain historical. `tools/hegota/requalify.py` requires actual complete execution logs, a complete package inventory, unchanged runtime inputs, successful build/version receipts and the unchanged baseline. It rejects failed/incomplete logs, omitted inputs and attempts to replace archived evidence. The unchanged prerequisite inventory independently rejected an initial receipt that omitted PRE test mappings; the final generator requires and records those executed tests too. No checker was weakened.

The locked baseline SHA-256 remains cdc8e4193cf98987edb7da22f04d8fc2efdc41004bb75ecd9ca574cd2dbd1b5b. Runtime, reference and spec files are unchanged from c2030514. General CI now runs for stacked PR targets. The native PQ job has a 60-minute runner budget for release compilation and both complete native campaigns; per-test/consensus deadlines and all assertions remain unchanged.

Paired GPU head 3ff69d05 passed the full LeanSPHINCS build and axiom-footprint check after guarded swap setup. All 56 other checks passed; the complete LeanVM kernel/Rust/guest gate remains running. Neither PR is merged, and full independent devnet acceptance has not started.

## Native CI recovery finding

Both native architecture jobs exposed a real dep5 backlog bug. Slow local verification let correctly paced announcements accumulate in the transport; the receiver interpreted processing-time bursts as wire-rate violations and disconnected pending recovery. The new receiver retains the same admission spacing, packet/cache bounds and all deadlines, waits before admitting more work, and handles already-pending announcements before pacing. It changes no proof verification or consensus root.

The queued-reference regression failed on the old code with `dep5 wrapper rate exceeded`, then passed five times with race enabled. Existing genuine SDK/RLPx, full-wrapper recovery, aggregate-only persistence and history-import tests passed three times per worker transport on x86 (race) and Linux ARM, using the original pinned SDK verifiers. Full default/race/PQ requalification is running again for these two changed Go files. No test or expected value was removed or changed.

## Peer recovery qualification, 2026-12-10

The complete default and race executions each passed 25,287 named tests across all 256 main-module packages after the backpressure fix. All 233 native PQ laboratory tests passed across eight packages, with zero skips. The 120 existing optional main-module exclusions retain their actual explanations. Vet, both source-stamped CLI builds and all twelve unchanged native/upstream baseline cases passed. All 182 Python checker and tamper regressions passed normally and under optimization; every unchanged source and acceptance checker passed.

The tested source is `66a671ab` with the two changed peer Go files recorded in the complete input inventory. Build stamps identify that source base; exact tested file hashes identify the patch. The eleven prior reports from `66a671ab` are preserved byte for byte under `ci-native-recovery-history/` and independently match the original Git blobs. The earlier `ci-evidence-history/` archive remains intact. The locked baseline SHA-256 remains `cdc8e4193cf98987edb7da22f04d8fc2efdc41004bb75ecd9ca574cd2dbd1b5b`.

No native test assertion, consensus deadline, expected root, SDK executable or local verification requirement changed. Final-head hosted CI remains the prerequisite for complete independent devnet acceptance; no network restart is inferred from these execution receipts.
