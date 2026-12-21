# Incremental third-party aggregation

The optional `v5` prover transport connects public dependency arrival to early leaf proofs, recursive parent preparation and exact selected-set closure. It preserves the private genesis profile `eip8288-7188434f-leanvm022-v1`, SDK verification key, proof protocol 5 and every local verification requirement. CPU, HTTP v3 and HTTP v4 remain explicitly selectable. Existing networks do not switch transports automatically.

The normative dependency rules remain the frozen [EIP-8288](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md): complete dependency coverage, exact block dependency commitments, independent aggregate verification and separate wrapper limits. The service's work units, cache policy, quotas and queue deadlines are implementation choices rather than consensus rules. The [service protocol](https://github.com/alt-research/leanVM-gpu/blob/c553bb3eb8e48202378506d893de6b06bcb264f2/crates/prover_service/SERVICE-V5.md) specifies the wire contract.

## Companion service compatibility

The measured HTTP v5 adapter is pinned to leanVM-gpu commit `c553bb3eb8e48202378506d893de6b06bcb264f2`. Its [companion PR](https://github.com/alt-research/leanVM-gpu/pull/8) closed without merging. Provision that reviewed snapshot or verify a compatible replacement before selecting v5. Verify the deployed worker and configuration separately. The historical run does not qualify another build.

The adapter exposes `/v5/readyz`, `/v5/materials`, `/v5/materials/resolve`, `/v5/jobs` and per-job polling and cancellation. The separate [Revision 3 Sidecar](https://github.com/alt-research/leanVM-gpu/blob/020d0412c51e32bd374d0659f29e8b89d0728979/services/profiles/README.md) serves different proof profiles. Do not point this SDK022 HTTP client at a Public8288 v6 lane. Keep existing CPU or legacy HTTP deployments on their selected transport until a matching adapter is available.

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

Content IDs bind the service request and cache identity to exact bytes. They do not add a witness-byte commitment to the unchanged STARK public statement. The native proof establishes its exact key/message claims; it is not hardware attestation, a customer receipt or evidence of which internal compute path ran. The node verifies direct witnesses before retaining their preparation lineage, and independently verifies all consumed aggregate statements and header commitments. A third-party provider remains replaceable without granting its metadata consensus authority.

## Shared-provider accounting

Distinct global dependencies and exact selected work determine proving demand. Identical publicly known inputs can be adopted without retransmitting signatures and identical jobs can share one computation across tenants. Different mempools, subsets and proof layouts reduce sharing. Per-recipient proof egress and node verification still grow with recipients; small proofs can exceed their raw signature inputs in size.

Provider work units are admission estimates, not billing attestations or gas. Each tenant has bounded bytes, request rate, work credits and pending jobs; complete child claim counts also incur charges. Queued inputs and unreleased outputs remain pinned, so overload cannot evict another customer's pending witness. Client cancellation does not reset shared computation. The server's separate watchdog owns stuck-backend recovery.

The recursive two-child service now keeps four ordered private credits and refills each response independently. It does not wait for a complete pair before dispatching new work. Only one speculative recursive background job is reserved at a time, leaving progress for newly arriving rounds; final and raw jobs retain bounded fair admission. The coordinator verifies returned child proofs before admission. Native cache IDs are optimistic hints, with one verified reimport after an actual miss and no extension of the caller deadline. A customer's output-storage refusal fails that job without discarding independent customers' results.

The default is `--pipeline-scheduling rolling` for qualified recursive two-child workers. `--pipeline-scheduling batches` preserves the coordinator/child batch scheduler. CPU services and older workers retain the compatible batch path. A rolling worker owns its private pipe continuously; legacy v4 proving needs a separate worker group, while its readiness endpoint remains a nonintrusive snapshot. Existing v4-only deployments do not change mode automatically.

Each worker group owns one GPU and in-memory jobs/cache epoch. Horizontal deployments require lifecycle affinity. Random load balancing without a shared job/CAS registry produces material misses and unknown jobs. Distributed persistence, billing, cross-GPU coordination and hardware attestation require separate implementations. No WAN capacity or physical T4 deadline guarantee follows from loopback 2080 Ti testing.

## Transport and customer capacity budgets

An uploaded raw dependency occupies 7,804 bytes before record framing. A job references that exact object by a 64-character content ID; a node with a presence hint sends no witness again. Parent and final jobs similarly reference verified proof objects already held by the service. Their proof bytes are downloaded for mandatory independent node verification, so reduced upload does not eliminate proof egress.

| Fresh global dependency rate | Raw ingress with no sharing | Identical workload followed by 100 nodes with successful resolution | Distinct workload from 100 nodes |
| --- | ---: | --- | --- |
| 25/s |195,100 bytes/s|Approximately one global witness upload; customer metadata, resolution and proof deliveries still multiply|2,500 dependencies/s and19.51 MB/s raw ingress|
| 50/s |390,200 bytes/s|The same sharing assumption;50/s execution remains subject to qualification|5,000 dependencies/s and39.02 MB/s raw ingress|

The 100-node columns are planning examples, not measured acceptance. They exceed the current 64-token group limit and require several routed groups or an additional shared control plane. Identical claims alone are insufficient for sharing: witness bytes, selected sets and recursive shapes must match. For illustration, a200-kB binary proof becomes roughly267 kB in base64 before JSON claims and headers; four deliveries/s to100 recipients consume about107 MB/s even if proving is shared. Actual proof size varies with the statement. Off-host deployment therefore needs a separately measured egress budget, not just a GPU count.

Advance uploads become useful only after the signature and its exact message exist. They do not predict an unsigned transaction, a future state-dependent statement or the final selected set. The node stages admitted public witnesses, proves early subsets and prepares parents; the builder then freezes its actual set and locally verifies the exact final proof. Upload, resolve, queueing, computation, download and local verification all consume the same caller deadline. The provider's one-second round cap excludes pre-submission upload time; node and load measurements must also retain arrival-to-verified time.

For a commercial service, allocate customer admission credits against measured **unique** work and reserve final-merge headroom before offering deadlines. The sum of configured token-bucket rates is not a capacity reservation; `capacity=2` counts private children, not customers or dependencies/s. Mixed work can additionally use the coordinator CPU pool and both child pools, up to twice the configured proving threads. On overload, reject bounded work early with429/503 and let the caller use its independent local cache or configured fallback rather than extending its deadline. The existing node does not silently replace a selected v5 backend with a different prover.

Current group limits also bound retained job records, owned object metadata, pinned inputs and response allocations. Shared public bytes do not remove per-customer accounting or these limits. Hundreds of customers, cross-group jobs and durable retries need a separate routing/CAS layer with stable request ownership, shared public objects and explicit worker-group admission; that layer is not implemented here. Signing keys and local verification remain outside that control plane.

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
