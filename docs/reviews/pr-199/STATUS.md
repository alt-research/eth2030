# Independent EIP-8288 prover integration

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
