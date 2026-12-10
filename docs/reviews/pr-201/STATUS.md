# Actual GPU proof signature-chain audit

Completed against three original retained CUDA proofs using official
`py-lean-pq==0.22.0` and unmodified official Rust SDK
`9d84a9bf3f07f812c6ad7b7126787defa8db61f4`, proof protocol 5.

All 34 distinct original signature byte strings and all 55 proof nodes verified.
The official tool constructed 48 single-claim projections and three recombined
roots. All 591 enumerated cryptographic negative controls passed. The official
low-level prover refused 48 bad-witness batches beyond our host precheck, with
healthy full positives before and after. The unchanged CUDA worker passed 19
input/cache refusal controls and its healthy outputs passed official verification.
Eighteen structural/custody/readiness/hash-role tests passed normally and under
Python `-O`, with no skips or changed expected roots.

The original incremental proof matches the exact 16 dependencies of two actual
historical devnet transactions and their unchanged header commitments. The
embedded inline PROOF witness also verified officially and is correctly reported
outside the GPU aggregate. The sealed public bundle verified without network or
GPU access on Linux x86_64 and locally on Mac ARM64; its tampered-proof and
unexpected-file controls fail closed. Source proofs, signatures and profile/VK
remain unchanged. No current devnet or signing state was modified.

The earlier PR200 SHA-256/Keccak explanation was corrected on its own branch in
commit `7408e7c1`. The audit report preserves the initial harness and delivery-seal
failures with their actual causes. See [REPORT.md](REPORT.md), [CLAIMS.md](CLAIMS.md)
and [RECEIPT.json](RECEIPT.json) for precise scope, per-claim fingerprints, the
portable artifact hash and formal-security limits. Existing proof validity does
not authenticate an arbitrary attached signature byte string. No universal
forgery-impossibility, quantum-security theorem or production qualification is
claimed. Hosted CI is not a substitute for these executions and is not awaited.

Published as [PR201](https://github.com/alt-research/eth2030/pull/201), stacked on
PR200. Runtime/package files remain byte-identical to the parent branch. No merge
or CI wait was performed.
