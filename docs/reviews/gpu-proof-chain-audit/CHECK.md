# Actual GPU proof signature-chain audit

- [ ] Preserve and hash the actual 16-signature GPU request/proof and previous raw/pruned/mixed proof artifacts.
- [ ] Pin official leanVM tools to the actual proof protocol and verifying key; inspect host and guest statement binding.
- [ ] Build an independent audit driver using unmodified official SDK APIs, with no ETH2030 worker or GPU verifier authority.
- [ ] Verify every original public signature and the exact aggregate claim set; derive and verify one-claim proofs and reconstruct the aggregate chain.
- [ ] Test changed keys/messages, missing/extra claims, altered proof bytes and invalid raw-signature witnesses, including producer-side controls.
- [ ] Demonstrate and document the distinction between proof authorization and authentication of a particular signature byte string.
- [ ] Add meaningful regressions, execute the audit on actual retained GPU artifacts and preserve exact commands/digests/results.
- [ ] Commit the reproducible tools and English evidence report without changing expected roots, existing implementations or private devnet state.
