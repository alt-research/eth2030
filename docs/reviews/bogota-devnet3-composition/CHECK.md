# Bogota devnet-3 composition checklist

- [x] Confirm latest upstream mainline and immutable specification pins.
- [x] Read EIP-8141, EIP-8250, EIP-7906 and EIP-8272 and audit node integration.
- [x] Implement explicitly selected PROOF/keyed-nonce/ASSERT/recent-root composition without reinterpreting existing profiles.
- [x] Add independent codec/hash vectors and execution, pool, persistence, RPC and Engine regressions, including rejection cases.
- [x] Verify original expected roots/vectors and private PQ aggregation remain unchanged.
- [x] Build locally and run affected tests, full applicable tests and race checks.
- [x] Run an isolated local devnet with actual proof verification; check inclusion, replay protection, assertions, recent roots, restart and peer recovery.
- [x] Qualify retained private 8288/PQC behavior with preserved keys and signing history.
- [x] Fix the CL keyed-envelope reader; pass unchanged upstream vectors, independent trie roots, 62 execution-layer units and fresh 735/70 network/real-crypto runs; qualify final-source private finality/history separately.
- [x] Correct Dora's owned shutdown signal and verify actual exit 0, complete database backup and all 16 lifecycle controls in both Python modes.
- [x] Update plan/status/evidence and publish English draft PR192 to run every applicable hosted gate.

Formal review remains gated on every applicable check passing on the final PR head. Track the live result on PR192 and the associated CL PR34; previous commits do not certify later source changes. No original expected root, existing test exclusion or protocol/test deadline was changed. Dora now has an explicit supported shutdown signal and service grace period.
