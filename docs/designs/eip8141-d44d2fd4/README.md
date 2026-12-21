# EIP-8141 reserved nonce-key layout

Source: ethereum/EIPs commit `d44d2fd4d748a6b5620529e377349d865e9fc7f0`
(2026-12-07). The adjacent source snapshot and transaction-hash vectors are exact
Git blobs `3e74b7f4257a9591632f924353a3577971ce10cf` and
`ff77b0d09dab425c061c23b1e57181522bbde235`. Historical snapshots and hash
fixtures remain unchanged.

The base payload now reserves an empty nonce_keys list in its seven-field
envelope. This does not activate EIP-8250 keyed sequences or its TXPARAM
selectors. The independent `eip8141ReservedNonceKeysTime` genesis schedule
selects this wire change under the existing latest mode3 PROOF revision. Before
activation historical six-field transactions retain their rules. After activation
six fields or nonempty reserved keys are rejected. Active EIP-8250 combinations
already use the same seven-field layout and retain their existing behavior.

`WithReservedNonceKeys8141` selects construction metadata before signing; it
confers no admission authority. Execution, public admission, shared context and
restart compatibility check actual chain configuration. Reserved-only execution
uses the account nonce and does not expose EIP-8250-only selectors.

All five new original upstream vectors pass exact signature hash, transaction
ID and trie-byte comparisons. Genuine SECP/HASCLAIM, negative signature/layout/
activation/introspection controls, fee settlement, body rollback and account
nonce replay are exercised. A real node test covers RPC/P2P, Engine build/import,
reorg and disk restart; rejected persisted-rule changes do not overwrite history.
See `docs/reviews/draft8288-runtime/reserved8141.json` for exact sources, normal/
race package results, existing unavailable/opt-in cases, failed attempts and scope.

The optional schedule is not enabled on public presets. The final fresh own
network generator must explicitly include it and still requires native CL/EL
proof interoperability, full acceptance and final CI.
