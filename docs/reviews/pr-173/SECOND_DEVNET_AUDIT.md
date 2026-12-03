# Second A–E devnet and specification audit

> Superseded scope notice (December 3, 2026): merged EIPs #12723 now adds byte-capacity checks and excludes Frames/blob carriers from base FOCIL. The [current follow-up](../eip7805-merged-20261203/README.md) updates native consumers and cache version 4. The dated rules, results and C01/C02 reproductions below remain historical; they are not current unresolved base-rule conflicts. Frame enforcement, omitted-witness composition and Engine lifecycle gaps remain separate.

Reviewed November 30, 2026. This audit supersedes the **artifact-admission
strength** of the earlier campaign, not its original run identities. Historical
ZIPs remain evidence of what their original source actually checked. They do
not contain the new version-2 captures and must not be relabeled as passing
version-2 qualification. Current publication-head hosted results are maintained
in the [English PR](https://github.com/alt-research/eth2030/pull/173).

## Latest source compatibility

[LATEST_SOURCES.json](LATEST_SOURCES.json) compares all 34 distinct published
EIPs referenced by A–E and the relevant fee prerequisites, the paymaster asset,
eight Heze files and selected open discussions. EIPs master was
`4921e3152206def7607c068505c659970702042b`; consensus-specs master was
`279647e7af6418a92ff40e7cfca7af5821e27422`. Reference submodules and historical
independent oracles remain unchanged. Fresh changed-file snapshots live under
`specs/hegota/upstream/2026-11-30/pr-173/`.

| Upstream difference | Implementation decision |
| --- | --- |
| [EIP-8250 PR 12741](https://github.com/ethereum/EIPs/pull/12741), merged: correct the obsolete three-fee example to EIP-8141's two-field tuple | The existing native codec already uses `[max_fee, max_priority_fee_per_gas]`. The example disagreement is resolved upstream; the historical nonce oracle remains provenance, not an alternative public encoding. No consensus change is needed. |
| [EIP-8369 PR 12740](https://github.com/ethereum/EIPs/pull/12740), merged: Frame budget checks, key zero, single-use MAX_NONCE_SEQ and replay-time maximum-cost collection | Still Informational. The explicitly versioned historical research model is not current conformance and has no production callers. Profile2 enforcement continues to fail closed pending a Standards Track extension. No new eligibility rule is activated. |
| EIP-7928: queue metadata slots use standard read/write rules; correct the example's omitted pre-system name | Existing native system execution and tracker reconciliation already comply. A new native regression independently checks EIP-7002/7251 post-execution phase, unchanged writes, restored writes, actual diffs and queue reads. |
| Heze p2p interface: explicit BeaconBlocksByRoot v2 fork context table and BeaconBlocksByHead v1 section | No new EL block-validity or IL rule. Exhaustive independent CL reqresp/fork-context qualification remains HGT-070/080 work; these seven lanes do not claim BeaconBlocksByHead coverage. |
| Historical B EIP-8037/8038 snapshots | Later C/D normative snapshots are byte-identical to the current source. Preserve historical provenance; do not revert the shared executor to the older oracle. |

Other selected published EIP bytes and the current CanonicalPaymaster asset
match the selected sources. Draft EIP-8504 still uses the explicit frozen
unmerged PR 12672 profile; it is not a published-final specification. PRs
12723/12394/12716/12672/12041 remain unmerged at the recorded heads. Engine
issues 1025/1027 remain open. C01/C02, C03/C04, canonical paymaster, enforcing
Profile2 and aggregate-proof/deferred-adoption composition gates remain open.

## Reproduced false positives and repairs

The original feature admission accepted a second CLI paid-revert in place of
CLI success: its set of case names and total count still matched. It also
accepted zeroed charge, wrong storage and a 99-step nonce jump in saved readback
fields. This exposed an evidence-validation defect, not proof of an incorrect
node transition.

Version 2 requires exact `(origin, case, keyed sequence)` occurrence counts,
including both CLI outcomes and the keyed successor. Both actual peer readbacks
are retained. The same pure validator re-evaluates live RPC and saved artifacts:
receipt/block/height/root/timestamp binding, payer and sender balance changes,
actual execution charge, account/keyed nonce domains, application storage,
recovery and adoption. Independent admission receives the manifest from the
fixture binary built at the tested source; an editable saved manifest cannot
define its own oracle. It also checks raw rejection nonce/absence observations,
every restart readback and actual empty owned-container/volume inventories.

Paid-revert previously inspected only the unrelated successful application's
slot. The reverting contract now starts at 7, attempts to store 1 and reverts;
both native and network checks require its own slot to remain 7. Atomic rollback
checks that slot as well as the distinct changed-value application slot.

The EIP-8298 fixture now checks loaded-code continuity with CODESIZE, makes a
same-transaction STATICCALL to itself and requires the adopted program's return
value 42 before storing a marker. A deferred implementation cannot pass merely
by publishing the expected code at transaction end. The source returns 42
without writing storage; only the original continuing frame writes the marker.
Inactive profiles must retain their original code and zero marker.

## Independent Heze and history admission

The workflow previously checked summary flags for these two lanes. Both now
have version-2 independent artifact validators that survive Python `-O`.

Heze rechecks exact finalized bids and canonical EL blocks/receipts, isolated
committee-to-proposer inclusion, actual two-peer Engine and CL omission views,
FULL-parent exclusion, quiescent restart retention, malformed/nonce exemptions
and actual declared-gas capacity with an included filler and omitted candidate.
PQ measurements are recomputed from the saved selected stimulus, raw signed
observations and callbacks with unchanged sample/bidirection/byte requirements.
Summary values cannot substitute for raw controls.

History binds each original transaction to both source CLs and the later-joining
observer's exact finalized block/header, original canonical bytes and ordered
commitments. Both original EL finalized heights and canonical tested blocks are
retained. It rechecks dual-resource blob fees, actual sponsor settlement, peer
readbacks, historical storage and all restart data. Observer image identity and
source label must match the pinned CL. The native codec extracts canonical
EIP-2718 bytes from the blob pooled submission: its sidecar wrapper is not a
block transaction. A trusted checkpoint, later finalized slot, unrelated bid or
copied success flag alone cannot qualify backfill.

## Coverage and verification boundary

The complete criterion-to-layer mapping remains in
[DEVNET_RESULTS.md](DEVNET_RESULTS.md), with native
A62/B79/C106/D55/E53 mandatory consumers. The 40 historical profiles remain
smoke-only. Representative network scenarios supplement full native boundary
matrices; they do not qualify every possible fork combination. Full PQ witness
transport, external CL reqresp/fork-digest coverage, mixed-client/public tails,+unselected experimental combinations and live-chain restart catchup remain
explicitly unqualified.

Regression tests mutate scenario roles, raw state/fees/nonces, peer captures,
rejection observations, cleanup, finality/bids/roots, historical bytes, blob
commitments, omission responses, gas-fit controls, restart data and PQ reports.
These are meaningful negative controls in ordinary and optimized Python.
Local results are recorded in `SECOND_DEVNET_LOCAL.json`; real-network outcomes
must come from the new exact-head workflow and its version-2 artifacts. Earlier
network/proof identities are retained separately, never promoted by a docs edit.
