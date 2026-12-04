# Explicit PROOF mode-3 revision

Authority: EIP-8141 PR12714 at
[75fa26cc90d42dbb34e34fa69e7363ae7cc4c7e0](https://github.com/lightclient/EIPs/blob/75fa26cc90d42dbb34e34fa69e7363ae7cc4c7e0/EIPS/eip-8141.md).
The full draft and five official transaction-hash vectors are pinned under
specs/hegota/experiments/proof-claims-75fa26cc with SHA-256 provenance.

The revision changes PROOF from mode 4 to mode 3. An explicit
proof12714Revision selects this authority; c7dc1a49 and older mode-4 experiments
remain available with their own history. No existing database is silently
upgraded, and mode bytes are never rewritten. Common proof-free envelopes are
a valid shared subset. ASSERT mode 3 remains specific to the historical
signature-list experiment and cannot intercept a mode-3 PROOF envelope.

The native decoder preserves exact six-field RLP bytes. Chain admission chooses
the accepted mode before protocol cryptography or sender state reads. Signing,
identifying hashes, claim extraction, proof-data privacy, frame execution and
pool reservations use the selected statement. Official vector hashes are
checked independently of the native transaction codec. CL wire tests cover both
revisions and retain raw transaction trie roots.

The new tests include actual secp256k1 and leanSPHINCS authorization, wrong key
and mutated signature controls, canonical paymaster reservations/revalidation,
atomic rollback/BAL, two-node RPC/P2P/Engine V5/V6 inclusion and durable restart,
and separately selected deferred adoption. Full/race/build/source receipts are
recorded only after those executions finish.

This is a private native transaction profile. The official pq-devnet-2 transport
comparison selects geth ELs and does not select PROOF, EIP-8288 aggregation,
latest ASSERT, keyed nonce or PQ DC/DA composition. Upstream leaf binding,
restored-key signing history, legacy CL database migration, independent-client
finality and public scale admission remain explicit gates.
