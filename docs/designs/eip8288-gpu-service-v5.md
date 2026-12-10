# Incremental third-party aggregation

The optional `v5` prover transport connects public dependency arrival to early leaf proofs, recursive parent preparation and exact selected-set closure. It preserves the private genesis profile `eip8288-7188434f-leanvm022-v1`, SDK verification key, proof protocol 5 and every local verification requirement. CPU, HTTP v3 and HTTP v4 remain explicitly selectable. Existing networks do not switch transports automatically.

The normative dependency rules remain the frozen [EIP-8288](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md): complete dependency coverage, exact block dependency commitments, independent aggregate verification and separate wrapper limits. The service's work units, cache policy, quotas and queue deadlines are implementation choices rather than consensus rules. The [service protocol](https://github.com/alt-research/leanVM-gpu/blob/codex/gpu-service-pipeline/crates/prover_service/SERVICE-V5.md) specifies the wire contract.

## Operator selection

Keep the existing genesis and independently pinned local SDK worker. Select these options on the companion service and node:

```text
service:
  --enable-v5 --pipeline-workers 2 --threads 8 --work-quantum 64
  --tenant-token-files /secure/tenants.json

node:
  --dependency8288.worker /usr/local/bin/eth2030-dependency8288-worker
  --dependency8288.worker-sha256 LOCAL_VERIFIER_SHA256
  --dependency8288.worker-transport framed-v1
  --dependency8288.worker-jobs 1
  --dependency8288.prover-url https://PROVER_HOST
  --dependency8288.prover-token /secure/node-a.token
  --dependency8288.prover-api v5
```

The optional remote worker hash is an operator receipt check and can differ from the mandatory local verifier hash. A claimed GPU counter or build revision cannot establish proof validity. Use a named tenant token; keep the service's operator/v4 token private. Terminate TLS/mTLS and restrict backend access before exposing the service to other hosts. The service accepts only public witnesses and proofs; no signer key, seed, history or fence is sent.

## Node behavior

The txpool exposes immutable admitted origins, including standby members, for speculative preparation. This does not advance the includable frontier, change transaction eligibility or bypass normal selection. Two bounded preparation jobs inspect missing exact witness identities, stage their bytes immediately and prove with background priority when sixteen inputs are available or the coalescing wait reaches400 ms. A periodic parent opportunity prevents continuous raw arrivals from starving recursive preparation. Peer artifacts enter the cache only after local SDK verification.

Each node retains a bounded local cache of verified artifacts and exact raw/child identities. Identity binds the complete signature or proof bytes, rather than only a key/message claim. A changed invalid redundant witness cannot inherit a prior valid witness verdict. Cache lineage survives parent composition. Expiry, count and byte budgets bound retained preparation.

The builder substitutes useful locally verified children before partitioning. An exact cached selection is reverified locally, including the independently constructed dependency header commitment, and remains usable during prover outage. A smaller selection still requires exact pruning, even if a prepared parent proves extra claims. Missing raw signatures for an aggregate-only input are never invented.

Remote logical requests retain the native 256-signature/16-child bounds. A transport unit satisfies the advertised work quantum, `raw_count + 16 * child_count`. Large logical requests split into bounded leaves and recursive fan-in, with no reset of the caller's deadline. Every intermediate proof is independently checked by the node. Selected mempool rounds use a one-second budget; builder calls retain their actual enclosing deadline. CPU/v3/v4 scheduling and budgets are preserved.

HTTP v5 first resolves public content IDs, uploads only unknown immutable material in binary form and submits asynchronous jobs referencing those IDs. Presence hints are bounded and reset with the service epoch. One material-miss response permits a bounded repair from caller-owned bytes. Overload, lost jobs and deadline failures remain unavailable; they do not establish cryptographic rejection. The client releases each completed result or cancels a no-longer-needed job without resetting another customer's worker. Two owned cleanup workers and a bounded queue keep normal release traffic outside the independent verification path; shutdown drains them and queue exhaustion applies bounded backpressure. A release is not a billing or verification receipt. V5 response keys/messages require exactly32 byte integers; short, oversized, null and padded arrays are rejected instead of relying on Go's fixed-array coercion.

## Shared-provider accounting

Distinct global dependencies and exact selected work determine proving demand. Identical publicly known inputs can be adopted without retransmitting signatures and identical jobs can share one computation across tenants. Different mempools, subsets and proof layouts reduce sharing. Per-recipient proof egress and node verification still grow with recipients; small proofs can exceed their raw signature inputs in size.

Provider work units are admission estimates, not billing attestations or gas. Each tenant has bounded bytes, request rate, work credits and pending jobs; complete child claim counts also incur charges. Queued inputs and unreleased outputs remain pinned, so overload cannot evict another customer's pending witness. Client cancellation does not reset shared computation. The server's separate watchdog owns stuck-backend recovery.

Each worker group owns one GPU and in-memory jobs/cache epoch. Horizontal deployments require lifecycle affinity. Random load balancing without a shared job/CAS registry produces material misses and unknown jobs. Distributed persistence, billing, cross-GPU coordination and hardware attestation require separate implementations. No WAN capacity or physical T4 deadline guarantee follows from loopback 2080 Ti testing.

## Verification

Run the dependency8288 and txpool suites under the race detector, node/CLI tests and a local node build. Transport doubles cover framing and admission only. The real proof campaigns are explicit and never skip absent prerequisites:

```bash
go test -count=1 -tags dependency8288_native ./core/dependency8288 \
  -run '^TestNativeIndependentProverWrappersAndBlockBinding$'
go test -count=1 -tags 'dependency8288_native dependency8288_incremental' \
  ./core/dependency8288 \
  -run '^TestNativeIncrementalPreparationTreeAndIndependentVerification$'
```

The first campaign selects the external adapter with `DEPENDENCY8288_PROVER_API=v5` and the normal URL/token/receipt variables. The second additionally requires `DEPENDENCY8288_PUBLIC_LOAD_INPUTS`, a public `EL5LOAD1` fixture containing at least 2,256 individually verified records. Both require the separately pinned `DEPENDENCY8288_WORKER`; the first also needs the existing `DEPENDENCY8288_FIXTURES`. They exercise exact wrappers/header statements, early leaves and parent lineage, smaller selected unions, logical 256-input composition, invalid redundant witnesses and cached local verification during simulated transport outage. Keep all expected roots and fixture vectors unchanged.

The sustained provider campaign offers distinct fresh dependencies at 25/s and 50/s, jobs of at most 16, early incremental uploads, recursive parent preparation and a final exact merge every 12 seconds. Every returned proof is checked by a separate CPU-only verifier. Qualification requires at least 60 minutes after warmup, all offered dependencies completed, five-minute completed counts at least offered, no growth in final-thirty-minute backlog and measured round/final-closure limits. Short smoke, parent reuse and cache-hit counts cannot substitute for fresh throughput. The provider campaign is separate from complete EL/CL/builder/Dora transaction inclusion and finality acceptance.
