# PQ devnet follow-up development plan

## P0: complete the private-network cold-sync gate

1. Keep the approved `pq8288-87000095-sighash-v1` genesis and all existing transaction IDs, headers, trie roots, validator keys and signing histories.
2. Pace historical proof requests per peer while preserving the existing four-per-second server limit, correlation, size bounds and commitment validation.
3. Stage separate proof bytes and availability with block RLP inside one bounded, disposable download-cache record. Replay must still execute and verify every imported block.
4. Require real empty-database observer catch-up from a trusted checkpoint agreed by both producers, with weak subjectivity checks enabled, genesis backfill, all 144 successful receipts, final wallet nonces and unchanged transaction trie roots.
5. Finish Lighthouse PR32 CI, normal merge and post-merge CI; submit this EL fix with negative controls, local/native qualification and live evidence.

## P1: qualify a separate current-EIP genesis profile

The current merged EIPs are pinned at `7188434ff8a816c192663fb8b150ae344ad52fa3` (December 5, 2026). This supersedes the earlier comparison against the local EIP reference; historical acceptance reports remain snapshots of their stated pins.

- [EIP-8141](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8141.md) now uses the six-field proof-frame envelope and PROOF mode 3. Compared with our proof-claims reference `c7dc1a49`, the document changes PROOF from 4 to 3; our active private profile already selects 3. Existing claim-only verifier addresses and witness-bound identifying-hash support must be preserved.
- The approved private aggregation profile still uses the signature hash as its common full/stripped ID. Current EIP-8141 defines an identifying hash that also binds the ordered proof digests. Its aggregation section requires a stripped proof's authenticated digest to occupy that same position and requires the aggregate to bind that digest to a valid proof of the declared length. It explicitly leaves the stripped transaction encoding undefined. Therefore the former statement that the latest EIP has no identifying-hash algorithm is obsolete; the remaining task is a new, explicit wire/SDK contract and corresponding vectors, rather than silently changing the running chain's IDs.
- [EIP-8288](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md) now assigns dependency verification mode **5**, superseding the earlier mode-4 snapshot. The dependency gas charge is included in both intrinsic gas and the calldata floor. The circuit-aligned `DEPS_HASH` and `AGGREGATED_VK` remain unresolved. Our approved private PROOF-based aggregation does not implement that mode-5 dependency-frame profile.
- Define a separately named genesis profile and pin mode numbers, transaction identity, stripped encoding, digest authentication, key order, dependency/circuit digest, gas accounting, verifier key and SDK artifact together. Test full/stripped IDs, changed witnesses, length changes, duplicate/ordered digests, corrupted aggregates, calldata-floor boundaries and normal transaction trie values with independent upstream vectors. Preserve the existing private profile and all historical expectations.

## P2: official devnet interoperability and scale

Retain the devnet-2/devnet-3 differences recorded in `../pq-full-devnet/COMPARISON.md`: our three-node/128-validator, single-implementation, sequential-transport campaign is functional evidence, not the official multi-client scale or a controlled transport benchmark. Qualify official pinned peer combinations with fixed hardware and identical workloads separately. Devnet-3 single-layer/SDK-0.21 work requires a distinct genesis and complete key-generation, leaf-index binding, signing-history recovery, CL/EL/SDK and explorer qualification; it is not an in-place upgrade of these signing keys.

## Reference receipts

- EIP-8141 at the pin above: SHA-256 `36a6a8af100ae864118620a74d744ccfda6972782a061c6f0f9426286f8d0bc3`.
- EIP-8288 at the pin above: SHA-256 `6f7a3361e74d349f80d39d420b1a31132b6f2231b4bc3f88ce1d85e03312365e`.
- The new cache envelope is internal only. No block RLP, proof commitment, consensus root, existing expected value or network timeout changes in this fix.
