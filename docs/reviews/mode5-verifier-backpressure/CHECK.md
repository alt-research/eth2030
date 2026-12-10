# Mode5 bounded verification backpressure

- [ ] Pin PR199's complete CPU/GPU integration and preserve all profiles, proofs and signing data.
- [ ] Reproduce one-slot verification contention and Engine availability errors with unchanged negative assertions.
- [ ] Add bounded, cancellable verification admission without increasing worker concurrency or reserving local capacity for remote proving.
- [ ] Cover queue overflow, caller deadlines, process failure, shutdown/drain and invalid-proof classification with regression/race tests.
- [ ] Run the relevant native CPU/GPU interface suites and required full-source checks without dropping existing tests or changing expected roots.
- [ ] Build and identify the actual shipping image while retaining the immutable SDK verifier.
- [ ] Deploy safely to the owned local devnet and rerun concurrent validation, transactions, canonical-history and signer/fence preservation checks.
- [ ] Record exact results and submit a separate English PR without waiting for CI or merging it.
