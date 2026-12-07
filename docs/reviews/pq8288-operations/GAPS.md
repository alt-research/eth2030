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
| P0 | No independent EL transaction proving deployment in the earlier campaign | Added authenticated `pq8288-aggregator`, Compose service, source/SDK/worker receipts, bounded jobs, process cancellation, no signer/database mounts. Native service proof/prune/rejection/recovery tests pass. Fresh128-validator process acceptance passes:57 genuine on-chain block aggregates, exact service generation receipts and3 verified/finalized peers. See RESULTS.md. |
| P0 | Remote generation must not become a consensus trust dependency | Every returned artifact is matched to exact claims and verified by the local pinned SDK. Local readiness and verification work with the service offline; generation failure is unavailable, never consensus INVALID. Transport race controls and genuine SDK attacks pass. Actual service-only clean outage/restart passes: offline historical native verification and fresh service generation recover without EL/CL/VC restart. |
| P0 | CL consensus aggregation can be mistaken for EL transaction aggregation | They are separate pipelines. Actual acceptance shows CL finality and canonical EL proofs tied to four service instances' generation logs, image, timestamp and exact proof SHA256 across outage recovery and three transports. Counters alone remain insufficient. |
| P0 | Complete signing-history recovery | Snapshot now preserves FileDB guard symlinks and all files/modes, requires clean exits, checks both SQLite histories and genesis bindings, and rejects reservation rollback/root replacement. Full11-service cold snapshot, three native-volume archives, empty-target restore, same-history cold resume and post-cold subset checks pass. The stopped-only history CLI rejects live host inspection. |
| P1 | Retained EL startup exceeds existing readiness deadlines | Prior measured 368-second producer / 727-second observer startup is not accepted as passing. Complete preserved large-observer readiness now18.473s on native storage; whole cold network resume15.248s; restored new snapshot node3.177s. Import/preparation is timed separately. Original180/300-second limits and corruption/root checks remain unchanged. |
| P1 | Recursive mempool wrapper live wiring | `pkg/core/pq8288/builder.go` currently collects selected full signatures and proves a block aggregate. It rejects aggregate-only input without retained coverage. SDK recursive merge/prune tests do not establish node wrapper admission, transaction/hash resolution, per-peer broadcast state, one-second scheduling, expiry/reorg pruning or builder consumption of retained aggregates. No live production callers for those wrapper operations were found. This remains an implementation gap, separate from the independent proving service. |
| P1 | Fresh observer and historical proof availability | Previous campaign covers retained EL proof bodies, CL envelopes, roots and receipts. Fresh nonsigning observer and three-peer historical acceptance pass. Each peer retains all59 workload envelopes/requests; complete cold restore re-verifies144 receipts,227 headers/wire roots and57 native aggregates. Old201-root/67-proof evidence remains intact. |
| P2 | Published dependency-frame dialect | Mode 5, its per-declaration execution/floor charges and wrapper transaction semantics require a separately versioned profile and independent vectors before activation. Preserve the existing authorized private composition. Do not silently change live genesis rules. |
| P2 | Generalized STARK schemes | The selected native pipeline proves SPHINCS/XMSS-supported statements. Arbitrary LEANSTARK dependencies are not qualified and remain rejected/reserved; a generic byte envelope cannot establish cryptographic support. |

## Next implementation plan

The independent service/build/genesis/three-transport/outage/cold-recovery gates
above are complete locally; exact final-head hosted checks still gate a ready
English PR. The runbook intentionally starts our own independent network.
The remaining implementation order is:

1. **Private mempool-wrapper codec and admission.** Define the private version
   explicitly, retain shared full/stripped IDs, bind wrapper statements to exact
   transaction-derived claims, resolve referenced hashes to real transactions,
   and reject absent coverage. Add immutable independent vectors for ordering,
   duplicates, unknown references, malformed proofs and byte/claim limits.
2. **Retained aggregate ownership.** Store only locally verified statements;
   preserve exact proof/claim provenance across restart, expiry, eviction and
   canonical reorg. Unavailable workers must not turn valid transactions into
   consensus INVALID. Missing retained coverage must never authorize stripping.
3. **Actual peer propagation.** Wire per-peer wrapper tracking, bounded missing-
   transaction resolution, recursive replacement/merge, one-second scheduling
   and expiry/reorg pruning into real node P2P paths. Test multi-hop propagation,
   duplicate floods, absent transactions, cancellation and peer restart using
   native proofs rather than a standalone SDK demonstration.
4. **Builder consumption and pruning.** Select locally verified retained
   aggregates for the actual chosen transaction set, prune to the exact needed
   statement, preserve unrelated full witnesses, and keep the dependency/header
   commitments derived from the final wire representation. Test partial
   coverage, overlap, replacements and stale/reorged wrappers on real nodes.
5. **Separate mode5 genesis profile.** Pin the published source and independently
   derive full/stripped/wrapper IDs, dependency proof gas and calldata floor
   vectors before adding a new explicit private profile. Never migrate this
   retained chain silently, replace expected roots, or upgrade SDK0.19.2 in place.
6. **Full process and CI gates for that work.** Start another fresh campaign,
   with a mandatory genuine aggregation service, reserved fresh workloads,
   canonical/finalized wrappers, observer/restart/reorg checks and complete
   signing-history backups. Keep all current normal/race/native/root controls.

Generalized LEANSTARK remains reserved/unqualified. The post-PQ genesis path
uses XMSS consensus keys and private XMSS-owned preregistration/exit requests;
legacy BLS-state migration and EIP-8483 registration/PoP implementation and tests
are retained, but are not prerequisites to starting this fresh PQ genesis.
The runbook does not claim post-quantum replacement of all network transport
identity/encryption primitives.
