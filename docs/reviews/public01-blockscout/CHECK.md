# public-01 Blockscout review

- [x] Compare upstream backend and frontend with the ETH2030 P0 wire profile.
- [x] Query public-01 by tag, height and hash and match receipts to canonical transactions.
- [x] Replay the upstream JSON-RPC converters and isolate the failure with a control.
- [x] Check commitment reconstruction, proof availability and contract read behavior.
- [x] Replay the patched importer, PostgreSQL, worker and Phoenix API with public-01 captures.
- [x] Test proof rebinding, interrupted leases, re-inclusion and canonical return locally.
- [ ] Qualify continuous archive indexing and the separate frontend.
- [ ] Compare live retained bytes against two finalized Lighthouse envelopes and Dora.
