# Bogota devnet-3 composition checklist

- [ ] Confirm latest upstream mainline and immutable specification pins.
- [ ] Read EIP-8141, EIP-8250, EIP-7906 and EIP-8272 and audit node integration.
- [ ] Implement explicitly selected PROOF/keyed-nonce/ASSERT/recent-root composition without reinterpreting existing profiles.
- [ ] Add independent codec/hash vectors and execution, pool, persistence, RPC and Engine regressions, including rejection cases.
- [ ] Verify original expected roots/vectors and private PQ aggregation remain unchanged.
- [ ] Build locally and run affected tests, full applicable tests and race checks.
- [ ] Run an isolated local devnet with actual proof verification; check inclusion, replay protection, assertions, recent roots, restart and peer recovery.
- [ ] Qualify retained private 8288/PQC behavior with preserved keys and signing history.
- [ ] Update plan/status/evidence, commit exact owned files and submit an English PR; follow every applicable CI check to success.
