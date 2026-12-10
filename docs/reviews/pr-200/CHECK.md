# Mode5 bounded verification backpressure

- [x] Pin PR199's complete CPU/GPU integration and preserve all profiles, proofs and signing data.
- [x] Reproduce one-slot verification contention with unchanged negative assertions and a genuine before/after live burst.
- [x] Add bounded, cancellable verification admission without increasing worker concurrency or sharing remote-prover slots.
- [x] Cover queue overflow, caller deadlines, process recovery, shutdown/drain and invalid-proof classification with regression/race tests.
- [x] Run complete main/race/native/PQ suites, operator tests and source-evidence gates; retain actual existing optional exclusions and all expected roots.
- [x] Build and identify the shipping image; reproduce the three ARM binaries from the qualified Git checkout; preserve the immutable SDK verifier.
- [x] Upgrade the owned retained-genesis devnet and pass fresh transaction, recursive/multi-key, concurrent validation, Dora and PTC checks.
- [x] Verify finality advances, external builder selection resumes and all old canonical history, signer reservations and 17 fences remain intact.
- [x] Finish the public receipt and publish a separate English PR without waiting for CI or merging.
