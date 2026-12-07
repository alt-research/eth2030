# Bogota interoperability and operations checklist

Source base: merged EL PR192 (`5719153a`). Preserve the complete private
`pq8288-87000095-sighash-v1` implementation and retained signing histories.

- [x] Write a complete build-to-genesis runbook for our own EL, CL, VC, Dora and telemetry, with verification commands for every stage. Shell/Python syntax, relative links, actual retained genesis binding and Dora transaction routing are checked; fresh end-to-end rehearsal remains an acceptance gate below.
- [ ] Pin the current official Bogota devnet-3 scope, EIPs, client sources, genesis and test-release availability. Distinguish released interoperability from proposed scope.
- [ ] Reproduce cross-client failures against independently implemented, source-pinned clients before changing protocol code.
- [ ] Complete Gloas Frames activation and Engine/payload/transaction compatibility required by the selected official composition.
- [ ] Require genuine signatures/proofs, transaction inclusion, matching state/receipt/trie commitments, bidirectional gossip/import and common validator-driven finality.
- [ ] Exercise retained restart and fresh observer synchronization across client implementations.
- [ ] Profile retained database startup; fix the measured cause without deleting history, bypassing validation or extending existing acceptance deadlines.
- [ ] Add meaningful regressions; preserve all existing expected roots, vectors and test selections.
- [ ] Verify the retained private 8288/PQ network and all durable signer bindings/reservations after changes.
- [ ] Run appropriate local builds, normal/race/native SDK tests, independent controls and full local devnet acceptance.
- [ ] Update plans, STATUS and source-bound evidence; publish English PRs only after applicable exact-head CI is green.

Never initialize an existing validator's signing history or copy an older history
over a newer one. The live private campaign is not a disposable test directory.
