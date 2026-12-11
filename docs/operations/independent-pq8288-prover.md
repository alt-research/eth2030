# Independent PQ8288 proving service

This integration targets the existing independent SDK022 genesis profile `eip8288-7188434f-leanvm022-v1`. The reference verifier remains the locally pinned SDK worker using proof protocol 5 and VK `bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246`. No genesis, dependency digest, consensus rule, proof format or signing history changes.

## Why prover and verifier builds differ

A prover generates a proof; the node's own verifier determines validity. Their common contract is the proof protocol, exact statement and fixed aggregation VK. They need not share a compiler, source revision, binary hash or hardware. Binary hashes identify software deployments, not mathematical statements.

Local verification remains mandatory. Every generated result is checked against the exact requested claims, then verified by the immutable local executable. The SDK worker also cross-checks the independently constructed header statement. Block processing checks the dependency digest and serialized proof commitment. Authentication and reported build metadata never grant proof authority.

HTTP v4 separates the remote prover's optional build label and reported binary digest from the local SDK revision. No remote build metadata is required unless the operator opts into a reported receipt comparison. A remote receipt is not hardware or software attestation. The local executable pin and genesis-bound VK remain mandatory. A failed or malformed proving response is unavailable work, not evidence that its input transactions are invalid.

Remote proving has its own admission budget. It cannot consume local verification slots while waiting on a GPU or network. `Runner.VerifierReady` checks only local verification; the retained `Runner.Ready` combines verifier and prover readiness for callers that require both.

## Configure the node

Build and start `alt-research/leanVM-gpu`'s `crates/prover_service/eth2030.py` adapter using that branch's [operator guide](https://github.com/alt-research/leanVM-gpu/blob/codex/eth2030-prover-adapter/crates/prover_service/ETH2030.md). The service owns no signing keys. Keep the actual node verifier and its receipt, then add these flags to the existing independent devnet EL command:

```text
--dependency8288.worker /usr/local/bin/eth2030-dependency8288-worker
--dependency8288.worker-sha256 LOCAL_VERIFIER_BUILD_SHA256
--dependency8288.worker-transport framed-v1
--dependency8288.worker-jobs 1
--dependency8288.prover-url http://PROVER_HOST:8391
--dependency8288.prover-token /secure/prover.token
--dependency8288.prover-api v4
```

Use `--dependency8288.prover-worker-sha256 REMOTE_BUILD_SHA256` only when comparing the reported remote build with an operator receipt. The value may differ from the local verifier's digest. Leaving it unset in v4 accepts an unpinned prover implementation while still verifying every proof locally.

The existing v3 service remains supported. Its API selector is empty or `v3`. Its separately configured remote digest can differ from the verifier's; if unset, its previous same-build default is preserved. No automatic fallback or historical protocol-1 reinterpretation occurs.

Use the same 32-byte hex authentication token on the service and node. Readiness is `GET /readyz`, and v4 jobs use `POST /v4/proofs`. Proof protocol 5, local verifier IPC 3 and HTTP API 4 are separate version domains. The node forwards a bounded remaining deadline in `X-Eth2030-Prover-Budget-Ms`, follows no redirects and limits response bytes. A service may cache public material, but it cannot decide state validity, nonce eligibility, active-frontier membership or block inclusion.

## Validate the integration

Run from `pkg/`:

```bash
go test ./core/dependency8288 ./node ./cmd/eth2030
go test -race ./core/dependency8288 ./node ./cmd/eth2030
go build -o /tmp/eth2030 ./cmd/eth2030
```

The unit tests cover independent or absent build metadata, fixed proof identity, separate receipts, local executable pinning, independent admission and verifier readiness during prover failure. A transport double does not establish cryptographic authority.

For real native qualification, first build the unchanged SDK worker and generate its deliberately public test fixtures as described in `pkg/research/dependency8288/README.md`. Set these inputs and run the native campaign:

```bash
export DEPENDENCY8288_WORKER=/path/to/eth2030-dependency8288-worker
export DEPENDENCY8288_FIXTURES=/path/to/public-qualification-fixtures
export DEPENDENCY8288_PROVER_URL=http://127.0.0.1:8391
export DEPENDENCY8288_PROVER_TOKEN_FILE=/secure/prover.token
export DEPENDENCY8288_PROVER_SHA256=ACTUAL_GPU_PROVER_BUILD_SHA256
export DEPENDENCY8288_GPU_REQUIRED=1
go test -tags dependency8288_native ./core/dependency8288 \
  -run TestNativeIndependentProverWrappersAndBlockBinding -v
```

The GPU campaign fails if its external service, CUDA metadata or distinct build is missing. It proves real raw signatures, prunes exact claims and merges a child with a late signature. It also resolves a zero-message declaration to the actual transaction signing hash, aggregates its real public fixture signature and validates the unchanged transaction bytes. Its results pass the original local verifier, wrapper admission, and block/header proof binding. A valid proof also passes with no producer build metadata. A pruned proof under the original full statement and a forged proof with matching service metadata must fail. Service outage must leave local proof verification and verifier readiness usable.

Without the GPU-required setting or external URL, the ordinary native campaign uses a real SDK prover behind a v4 test transport. That covers protocol and cryptographic behavior without claiming GPU execution. `DEPENDENCY8288_PROVER_OUTPUT` optionally exports the public full/pruned/mixed/zero-message artifacts after validation for cross-platform verification.

This change does not qualify the whole devnet, physical T4 execution, WAN deadlines, concurrent GPU leaf scheduling or the planned streaming-upload service. It preserves existing CPU/private aggregation and the node's eligibility, history and publication guards.
