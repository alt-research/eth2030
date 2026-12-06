# Full private PQ/8288 devnet acceptance — 6 December 2026

The approved `pq8288-87000095-sighash-v1` fresh-genesis network runs actual native
ETH2030 EL peers, Lighthouse CL/VCs, Dora and an OTLP collector. This is measured
private-profile acceptance, not unmodified public devnet-2/3 interoperability.
No expected consensus roots were changed and no new test skips were introduced.

## Measured execution

| Check | Result | Public evidence |
| --- | --- | --- |
| Entire multiwallet workload | 144/144 successful and finalized on all three peers; three wallet nonces exactly 48; application storage exactly 7 | [AUDIT-144.json](AUDIT-144.json) |
| Genuine aggregation | Every one of 67 nonempty aggregate blocks independently verified by the pinned native SDK; corrupt-proof and changed-claim controls rejected for every block | [AUDIT-144.json](AUDIT-144.json) |
| Exact transaction commitments | Independent Python trie implementation verifies all 201 retained bodies across three peers against unchanged header roots; complete-wire and corrupted-wire controls produce different roots; normal and optimized Python agree | [TRIE-ROOTS.json](TRIE-ROOTS.json) |
| Gossipsub | First 48 transactions; 28 proof-bearing blocks; four blocks with three wallet claims; representative proof 159,824 bytes | [RESULTS.json](RESULTS.json) |
| Waggle | Next 48 transactions; 21 proof-bearing blocks; eleven three-claim blocks; representative proof 158,704 bytes | [RESULTS.json](RESULTS.json) |
| Announce/pull | Final 48 transactions; 18 proof-bearing blocks; fourteen three-claim blocks; representative proof 159,920 bytes | [RESULTS.json](RESULTS.json) |
| Fresh observer | A new third CL/EL caught up through the actual current Frame payloads and retains the same proofs and canonical finalized receipts | [AUDIT-144.json](AUDIT-144.json) |
| Eligible exit | Separate 129-validator campaign finalized all 128 transactions; exit-only validator activated at epoch 0, exited at 86, and reached exited_unslashed with finalized epoch 93 | [EXIT.json](EXIT.json) |
| Recovery | Nine complete signer backups rehashed and both copied SQLite histories checked per backup; normal signer exits; resumed containers have no first-use or unbound-leaf flags | [SIGNER-RECOVERY.json](SIGNER-RECOVERY.json) |
| Explorer | Original slot 84 repaired in place; original SQL/Pebble retained; separate genesis reindex yields exactly 144 unique rows and 144 verified pages with correct IDs, nonces, budgets, receipts, frames and actual inclusion | [EXPLORER.json](EXPLORER.json) |
| Telemetry | Actual wire 0.5/registry 0.10 streams; corrected source-identifying capture passes shape and observed-join checks; early invalid context records are explicitly retained and counted | [TELEMETRY.json](TELEMETRY.json) |
| Resources | Ten native ARM64 services on four shared VM CPUs and 10,404,315,136 bytes RAM; sampled memory bounds, not a cross-client benchmark | [HARDWARE.json](HARDWARE.json), [RESOURCES.json](RESOURCES.json) |

These are sequential functional and recovery checks. The observer joined during
gossipsub; the local Engine budget was corrected after an initial stall; archive
and build-provenance settings were repaired later. Do not interpret these proof
sizes or timings as a controlled transport performance comparison. The two
campaigns have distinct fresh keys; each campaign's transport restarts retain
its own identical genesis and complete signing history.

## Bugs fixed and accepted

- Current CL fork variants were absent from Frame blob-hash parsing. A valid
  historical type-6 payload stopped cold range sync and penalized an honest peer.
  The same observer database recovered after the fix, with original blob and root
  expectations retained.
- Stock explorer PQ block/state schemas retained removed ETH1/deposit fields and
  lacked current request layouts. Separate explicitly selected views preserve
  historical types and match real unchanged CL roots and exact wire bytes.
- Private payload envelopes append a bounded dependency proof. Real empty and
  proof-bearing SSZ/JSON fixtures now round-trip; original XMSS signatures
  independently authenticate their expected message roots. A nonempty transaction
  JSON allocation panic was found and fixed by these fixtures.
- Genesis backfill attempted an all-zero parent RPC. Header-only slot upserts
  later failed to fill execution columns after envelopes arrived. Both paths now
  have actual regression tests; the original SQL fails the new late-payload test.
- A bid alone could become a false transaction inclusion. Post-ePBS indexing and
  display now require a revealed envelope, retaining orphaned revealed history.
- Private nested fee/limit and receipt fields were not completely decoded. The
  final explorer uses the node's actual budget, both gas dimensions and confirmed
  private display fields while preserving exact RLP and reported identity. The
  first transaction displays 5,067,690 gas limit and 2,279,122 used (44.97%), six
  frames and account nonce 0. Private mode 3 correctly says PROOF/HASCLAIM; public
  ASSERT interpretation remains unchanged.
- The local two-second getPayload HTTP budget repeatedly cancelled three-wallet
  builds. The supported multiplier 3 restores production on this four-CPU VM;
  consensus slots remain six seconds and all proof/signature checks remain active.
- Non-archive CLs cannot supply pruned historical states to an explorer rescan.
  Native --archive reconstructs those states on the retained database. The launch
  profile now enables archive state serving, transaction indexing and persistent
  explorer detail storage from the start.
- Archived source builds lacked Git revision metadata. The CL build now fetches
  only its exact pinned commit, verifies tracked source bytes and emits its real
  full revision in telemetry. Early A/B CL context records fail schema because
  their client revision was empty; their original data and counts remain intact.
  Corrected capture validation is a separately bounded claim, not a relabelled
  historical result. Hardware references point to recorded deployment data.
- Positional CLI arguments could accidentally start a node. The CLI rejects them.
  Workload control also now respects current nonces, pending transactions and
  distinct peer import times; no public pool nonce policy was relaxed.

The first campaign's old monitor recorded 168 already-known submissions and 68
sender-nonce races. Its transactions nevertheless all finalized. The corrected
multiwallet controller has no such ValueError samples; disconnect samples during
controlled restarts remain in the original logs. Source and failed-run evidence
were preserved instead of being replaced by successful outputs.

## Source preservation and checks

CL [PR31](https://github.com/jiayaoqijia/lighthouse/pull/31) passed all 38 applicable
checks and merged into eth2030 at 68331f395de2604118c6e0215eacc66b557d9f3a.
Dora [PR1](https://github.com/jiayaoqijia/dora/pull/1) and
[PR2](https://github.com/jiayaoqijia/dora/pull/2) merged into eth2030; PR2's code
checks passed. Original conditional non-test/release jobs were not forced on.
The original yq Heze/FOCIL/Frame/history lineage and legacy beacon-client pin
79989d2 remain, alongside the separate modern client. Client codec
[PR1](https://github.com/fyInALT/go-eth2-client/pull/1) and
[PR2](https://github.com/fyInALT/go-eth2-client/pull/2) each passed all checks and
merged into the independent pq branch. Historical schema/root fixtures remain
unchanged; no qualification of every old explorer database format is implied.

EL default and race each pass 24,920 named events across 252 completed packages,
zero failures, and the same 124 pre-existing optional skips. The original 12-case
native/upstream baseline retains every root, log hash and gas result. Native SDK
suites, builds/vet, 178 normal/optimized Python checker regressions and the launch
control tests pass. Exact prior A-E/M1/PROOF/adoption/wallet reports are archived;
current reports come from fresh execution logs. Final EL delivery and review/CI
requirements are tracked in [PR189](https://github.com/alt-research/eth2030/pull/189).

## Reproduction and remaining development

Use the [launch instructions](../../../pkg/devnet/pq8288-genesis/README.md).
The live acceptance network remains on loopback RPC 50001/50011/50021, CL HTTP
50152/50252/50352, explorer 50080 and OTLP 50418. The stopped exit campaign's data
remain preserved. Never initialize an existing signing directory as unused.

For independent exact-wire checks, install the normal devnet requirements and
`trie==4.0.0`, then run `audit_transaction_tries.py --root CAMPAIGN --output NEW_JSON`.
It only reads the frozen inventory and authenticated retained Engine bodies.
The public manifest binds the sources and attached artifacts.

[COMPARISON.md](COMPARISON.md) distinguishes the official 8 December devnet-2
target from the still-draft devnet-3. [PLAN.md](PLAN.md) separates completed
private-profile work from official-scale/client interoperability and the future
versioned single-layer/latest-wire implementation.
