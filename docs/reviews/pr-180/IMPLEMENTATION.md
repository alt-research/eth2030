# Latest native PROOF and HASCLAIM

Based on canonical master `c1b84f18` and EIPs PR #12714 at
[`c7dc1a49`](https://github.com/lightclient/EIPs/blob/c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a/EIPS/eip-8141.md),
observed December 4, 2026. The candidate remains unmerged. The complete text,
both paymaster sources and five upstream hash vectors are archived with digests
in `specs/hegota/experiments/proof-hasclaim-native/manifest.json`.

## Selecting the node profile

Set `proof12714Revision` to the full `c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a`
in genesis alongside the existing explicit `proof12714Time`, prerequisite gas/
Hegota schedules and the fixed `proof12714Verifiers` assignments 0x81a1/0x81a2/0x81a3. Empty
revision preserves the historical `9c7074e0` runtime; unknown or unscheduled
revisions fail configuration validation. Public network presets remain unchanged.

The latest candidate uses provisional devnet verifier addresses `0x81a1/0x81a2/0x81a3`; latest
configuration and native VM setup reject other assignments. The reproducible
paymaster uses secp verifier `0x81a1` and explicitly private helper `0x7411`.
The helper deployment remains an experiment assignment. Historical 9c7074e0
artifacts/addresses and source locks are unchanged. The intermediate 0dc509b2
EIP text is retained separately, not accepted as an interchangeable revision.

The revision is persisted as chain authority and checked symmetrically for
compatibility. Do not change an executed chain's revision or reinterpret its
historical IDs. Use a separately initialized datadir for another experiment.
There is no implicit old-database/hash migration.

## Native consumers

The shared six-field codec and signed/trie bytes are retained. Latest identifying
hashes bind the signing hash to every ordered proof digest, including duplicates,
empty proofs and committed proofs. They are not hashes of the pooled wrapper.
The two-item identifying preimage never replaces the transaction trie payload.

`DecodeTxRLP` remains a structural/historical reader without chain authority.
Callers constructing latest transactions use `NewFrameTransactionClaims`, or
bind with the selected `ChainConfig` before using IDs. Actual pool ingress,
P2P response matching, Engine parsing, block execution/import and historical
live/ancient body reads perform that binding. Binding is monotonic; a separately
cached legacy hash cannot poison the latest cache. No nonce/fee bump or signed
byte change is introduced by binding. A latest-bound transaction is rejected by
a historical-profile pool/executor. Historical default decoding remains unchanged.

The VM installs HASCLAIM at `0xb4` with cost 3 and verifier/key/message operand
order. All 96 bytes are matched; high verifier bits are not truncated and literal
zero is not a message sentinel. Only successfully verified leading proof frames
populate the transaction's claim set. Duplicate claims do not multiply authority.
PROOFPARAM and READ are absent. TXPARAM(0x0b) returns the current frame state gas;
0x0c is undefined. Proof data is
unreadable, including zero-length copies; default VERIFY authorization requires
empty data and the trusted secp claim over the canonical signing hash.

Protocol verifiers are separate from the active precompile map. Ordinary call
depth/balance preconditions precede reserved-address dispatch. Non-PROOF frame
entry still charges access before dispatch and follows the paid BAL boundary,
including exceptional halts; PROOF evaluation itself adds no verifier BAL entry. They execute
only as PROOF targets, with warm entry access, actual signature verification and
full declared proof charge. They read no state and add no BAL entry. Ordinary
CALL/CALLCODE/DELEGATECALL/STATICCALL and non-PROOF targets halt exceptionally;
delegation to a claim-only verifier executes empty code after ordinary delegation
access charges, including when that address has stored code. It never invokes
the verifier or the default account code; frame approval requirements still apply.
Other valid transaction types sent directly to a verifier fail execution with
ordinary nonce/fee settlement. Child CALL-family instructions return zero,
consume forwarded gas and let the parent continue.
SELFDESTRUCT can transfer to a verifier beneficiary under the ordinary gas and
BAL rules; that transfer does not invoke a verifier or populate the claim set.
Contract verifiers retain pure execution, separate access sets, cold entry and
delegation rejection; an active ordinary precompile cannot serve as a verifier.
Pure STATICCALL rejects the state-reading EIP-8151 ecRecover path. Protocol
secp verification continues to use pure mathematical recovery. Existing EIP-8151
may therefore be explicitly selected with this revision; other unresolved
companion combinations remain rejected.

Public admission verifies named protocol claims before sender-state access,
then uses the real prefix executor, dependency tracing, gas/work limits and
reservation/revalidation paths. Mutable SETCODEFROM-bearing proof verifiers
remain rejected when EIP-8298 is active, with instruction-aware scanning. The
latest paymaster uses HASCLAIM, empty pay data, exact runtime/helper recognition,
and the existing withdrawal/reservation dependency rules. Its source still
requires a secp owner; a PQ sender does not make every sponsor PQ.

RPC submission and lookups, split receipts/log IDs, ordinary complete/blob
transport, block building/import, reorg selection and disk replay use those
same bytes and selected identity. Existing blob/gas/journal implementations
are reused, not duplicated.

## Acceptance and limits

The source-bound `QUALIFICATION.json` requires all 15 latest main-module consumer
parents in fresh complete and race logs, plus real leanSPHINCS native execution
and an actual PQ HTTP/pool/builder/import/durable restart consumer.
The checker is required by main CI. Both existing native Linux PQ jobs also
require both latest PQ consumers and their valid-foreign-key/invalid-import rejections. Hashes are
checked against all five upstream vectors, not locally generated expectations.

Native execution covers failed/default/trusted claims, full-word matching,
proof/precompile/pure-context limits, exact gas/nonce/fee/BAL outcomes, paid body
rollback, and primary/recovery authority across adoption and P-256 rotation.
The real two-node RPC/P2P/Engine test compares exact bytes, IDs, receipts,
state and historical body readback through reorg and durable restart. The
adoption variants retain their existing independently pinned immediate/deferred
semantics; this does not select the latest EIP-8298 candidate.

This delivers the selected latest native PROOF/HASCLAIM node path. It does not
activate EIP-8288 aggregation/stripping, EIP-8437 aggregate wrappers, keyed nonce/
recent-root/ASSERT/SSZ composition, Frame-enforcing FOCIL, enforcing Profile 2,
PQ-CL duties, PQ registration or PQ DA. Existing blockers and public/independent
client devnet gates remain open. Two ETH2030 nodes and an Engine-driven test are
not an independent EL/CL release qualification.
