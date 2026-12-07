# Independent PQC/8288 gap audit

Date: 2026-12-07. Scope: our own fresh-genesis private network, with native
ETH2030 EL, our Lighthouse CL/VC, a separately deployed aggregation service,
Dora and telemetry. Existing networks, keys and signing histories remain intact.

## Source and protocol boundaries

The current published [EIP-8288 source](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md)
is pinned for this review at `7188434ff8a816c192663fb8b150ae344ad52fa3`;
SHA256 `6f7a3361e74d349f80d39d420b1a31132b6f2231b4bc3f88ce1d85e03312365e`.
It changes dependency frame mode to 5 and adds dependency proof gas to the
calldata floor. It continues to require exact block-derived claims, a bounded
header-committed proof, local verification availability handling, retained
proof retrieval and recursive mempool wrapper propagation. LEANSTARK dependency
frames remain reserved in its validity constraints.

Our selected `pq8288-87000095-sighash-v1` genesis is an explicit private
composition: eligible SPHINCS PROOF frames can be stripped under a block
aggregate, and full/stripped forms share the user-approved signature-hash ID.
The native SDK stays at 0.19.2 / `17cb5cc6`; no wire-format or transaction-ID
migration is performed on an existing database. This is not a claim that the
published dependency-mode-5 wire format or its gas schedule is activated.

## Findings and acceptance gates

| Priority | Finding | Current implementation / remaining evidence |
|---|---|---|
| P0 | No independent EL transaction proving deployment in the earlier campaign | Added authenticated `pq8288-aggregator`, Compose service, source/SDK/worker receipts, bounded jobs, process cancellation, no signer/database mounts. Native service proof/prune/rejection/recovery tests pass. Fresh process-level chain acceptance remains required. |
| P0 | Remote generation must not become a consensus trust dependency | Every returned artifact is matched to exact claims and verified by the local pinned SDK. Local readiness and verification work with the service offline; generation failure is unavailable, never consensus INVALID. Transport race controls and genuine SDK attacks pass. Multi-process outage/recovery remains required. |
| P0 | CL consensus aggregation can be mistaken for EL transaction aggregation | They are separate pipelines. Acceptance must show both CL finality and a canonical EL block proof tied to this service container's generation log, image, timestamp and exact proof hash. Service counters alone are insufficient. |
| P0 | Complete signing-history recovery | Snapshot now preserves FileDB guard symlinks and all files/modes, requires clean exits, checks both SQLite histories and genesis bindings, and rejects reservation rollback/root replacement. Synthetic lifecycle controls pass; the full cold process rehearsal is pending. |
| P1 | Retained EL startup exceeds existing readiness deadlines | Prior measured 368-second producer / 727-second observer startup is not accepted as passing. Profile a preserved, isolated retained database before optimizing. Keep the existing 180/300-second limits and all corruption/root checks. |
| P1 | Recursive mempool wrapper live wiring | `pkg/core/pq8288/builder.go` currently collects selected full signatures and proves a block aggregate. It rejects aggregate-only input without retained coverage. SDK recursive merge/prune tests do not establish node wrapper admission, transaction/hash resolution, per-peer broadcast state, one-second scheduling, expiry/reorg pruning or builder consumption of retained aggregates. No live production callers for those wrapper operations were found. This remains an implementation gap, separate from the independent proving service. |
| P1 | Fresh observer and historical proof availability | Previous campaign covers retained EL proof bodies, CL envelopes, roots and receipts. Re-run with the standalone service and a newly initialized nonsigning observer, then repeat retained recovery without resetting histories. |
| P2 | Published dependency-frame dialect | Mode 5, its per-declaration execution/floor charges and wrapper transaction semantics require a separately versioned profile and independent vectors before activation. Preserve the existing authorized private composition. Do not silently change live genesis rules. |
| P2 | Generalized STARK schemes | The selected native pipeline proves SPHINCS/XMSS-supported statements. Arbitrary LEANSTARK dependencies are not qualified and remain rejected/reserved; a generic byte envelope cannot establish cryptographic support. |

## Immediate execution order

1. Finish native CL/Dora builds and rehearse our runbook from 128 fresh keys.
2. Reserve workload stages for real service outage/recovery and all three CL
   transports; verify native proofs, finalized receipts, observer sync, Dora
   indexing and telemetry without reusing exhausted wallet nonces.
3. Measure and fix retained startup; verify complete history/root preservation
   under unchanged deadlines, then take and verify a full cold snapshot.
4. Implement and qualify the recursive mempool wrapper pipeline as its own
   reviewable change; full private-network operation does not close that gap.
5. Refresh source-bound normal/race/native evidence, keep every immutable
   expected root and prior test, and require exact-head applicable CI before
   publishing a ready English PR.
