# PQ historical proof synchronization checklist

- [x] Preserve the original observer databases and rejected stale-genesis attempt.
- [x] Bootstrap the new observer from a finalized checkpoint agreed by both producers, with weak subjectivity checks enabled and genesis backfill requested.
- [x] Reproduce full-sync failure against the merged EL: proof retrieval exceeds the existing four-requests-per-second serving policy.
- [x] Review EIP-8288 block proof commitments, empty proof rules, separate proof storage and historical retrieval requirements.
- [x] Add downloader pacing without weakening serving admission, proof bounds or validation.
- [x] Preserve proof availability and bytes across the bounded execution download cache; block RLP intentionally omits the proof.
- [x] Add wire-level rate-limit, cancellation, cached-proof replay and byte-budget regressions; demonstrate the tests fail on the original implementation.
- [x] Run local builds, relevant default/race tests and native PQ integration.
- [x] Repeat actual empty-execution-database observer catch-up and verify all original receipts, state and 201 transaction trie roots; CL historical backfill remains a separate gate.
- [ ] Submit the fix and follow every applicable CI check; merge normally after required reviews.
