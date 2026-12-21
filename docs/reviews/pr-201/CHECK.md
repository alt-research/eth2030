# Actual GPU proof signature-chain audit

- [x] Preserve and hash the actual 16-signature GPU request/proof and previous raw/pruned/mixed proof artifacts.
- [x] Pin official leanVM tools to the actual proof protocol and verifying key; inspect host and guest statement binding.
- [x] Build an independent audit driver using unmodified official SDK APIs, with no ETH2030 worker or GPU verifier authority.
- [x] Verify every original public signature and the exact aggregate claim set; derive and verify one-claim proofs and reconstruct the aggregate chain.
- [x] Test changed keys/messages, missing/extra claims, altered proof bytes and invalid raw-signature witnesses, including producer-side controls.
- [x] Demonstrate and document the distinction between proof authorization and authentication of a particular signature byte string.
- [x] Add meaningful regressions, execute the audit on actual retained GPU artifacts and preserve exact commands/digests/results.
- [x] Commit the reproducible tools and English evidence report without changing expected roots, existing implementations or private devnet state.
