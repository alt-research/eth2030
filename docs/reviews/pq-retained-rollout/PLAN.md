# PQ devnet follow-up plan

## Private genesis functional acceptance

The approved `pq8288-87000095-sighash-v1` network completes the original workload, native proof aggregation, all three transports, cold EL recovery, CL genesis backfill/archive reconstruction and a complete retained-history restart. Original roots, IDs, key material and complete signing histories remain preserved. Final hosted delivery is gated independently by the associated PRs and merge-commit checks.

## Current EIP profile

Keep [the latest pinned EIP plan](../pq-proof-sync/PLAN.md). Merged EIPs at `7188434ff8a816c192663fb8b150ae344ad52fa3` define EIP-8288 dependency mode **5** and EIP-8141's witness-bound identifying hash. The current private profile uses its explicitly approved common signature-hash ID. Do not silently replace its wire format or transaction identity.

A new genesis profile must pin mode numbers, stripped encoding, ordered proof digests/declared lengths, signature identity, circuit dependency digest, verification key and gas accounting together. EIP-8141 still leaves the stripped encoding undefined; EIP-8288 leaves the circuit-aligned `DEPS_HASH` and `AGGREGATED_VK` unresolved. Preserve the existing implementations and immutable root/gas vectors while adding independent vectors for the newly specified profile.

## Official devnet interoperability

The [pq-devnet-2 note](https://notes.ethereum.org/@ethpandaops/pq-devnet-2), refreshed December 6, targets December 8 with 65536 validators on 182 nodes, eight CL implementations and Geth ELs. It pins consensus 66f143ec, SDK 0.19.2, ERC-8517/8519 and telemetry wire 0.5/registry 0.10.0, and runs three otherwise identical transport trials. Our private network has three nodes, 128 validators, one EL/CL implementation, a frozen fe2a31bd-based consensus profile and sequential transport workloads. Functional acceptance does not establish official wire interoperability, scale or transport performance.

The [pq-devnet-3 note](https://notes.ethereum.org/@ethpandaops/pq-devnet-3) was a December 5 draft when inspected: launch TBD, proposed single-layer keys/SDK 0.21, and unresolved signature/timing details. Its page could not be refreshed through the web fetcher on December 6; do not present that snapshot as a new confirmed launch. Qualify the final published pins separately, including fresh key derivation, keystore/tooling, leaf binding, recovery history, CL/EL/SDK and explorer behavior. Used two-layer signing keys must not be silently converted into the draft single-layer profile.

## Performance qualification

Measure startup on native VM/container storage against the current shared filesystem. The retained full restart takes 317 seconds; one 760 ms first-duty broadcast delay remains visible and its block finalizes canonically. Trace bounded database recovery and first-duty work before choosing an optimization. Keep protocol and test deadlines unchanged. Run official-sized fixed-hardware trials with identical keys/layout/workload for each transport; retain cancellations, late duties and failures in the evidence.
