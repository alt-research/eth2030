# PR #173 normative scope and duplicate-work audit

Reviewed November 30, 2026 (Asia/Shanghai). Runtime reviewed:
`6fa7437b61b35b90aab9b49818c6a964648c07c5`; master:
`7c3e2036288468ca47116e5f6fefb36880ea605e`. The subsequent audit commits change
only this review's documentation. Machine-readable observations and fresh local
test identities are in [NORMATIVE_SCOPE_EVIDENCE.json](NORMATIVE_SCOPE_EVIDENCE.json).
Open proposal identities, reviewed discussions and selected interface blobs
are recorded in [NORMATIVE_UPSTREAM.json](NORMATIVE_UPSTREAM.json).

## Decision and limits

No additional consensus implementation defect or duplicate active executor was
found in this review of PR #173. Its seven changed production Go files implement
local signing/selection policy, client reporting, diagnostics and research-model
isolation. There is no PR change to transaction encoding, the VM, execution,
fork configuration, txpool validity rules or read-only references. No new
unmerged consensus alternative is selected by this PR.

This is **not** a finding that all Hegota rules are finalized, all A–E work is
publicly activatable, or every opt-in combination is conflict-free. Existing
experimental implementations of unmerged proposals remain in the repository.
Default-off recognition does not make their specifications settled. C01/C02
remain composition blockers; C03/C04 and Profile 2 still need protocol contracts.
The overall release gate remains blocked, with no release activation selected
and C/D/E `public_complete: false`.

A pinned Draft can specify an unambiguous rule that can be implemented and
tested. That is different from implementing an undefined rule, and neither
implies a Final EIP or an agreed public-network schedule. Where upstream has
not selected a composition, this review retains the selected individual rules
and explicit limitations; it does not invent an exception to make them fit.

## Latest sources and historical precedence

Read-only upstream observations used EIPs master
`b747d44e474129ddc4f70e34eb1e61e7e97f5d8a`, consensus-specs master
`acd70e61537f6522662df0a1c96304a0de59b9f7` and execution-apis main
`1159cb0b4a5e3be2b11ffc6dc2d19d8a13432d0a`. All eight selected Heze files
match current master blob-for-blob. Current `src/engine/bogota.md` also matches
the selected blob. Newer Engine history does not resolve the IL-view lifecycle.
References and selected source locks were not rewritten.

Sixteen relevant EIP files were compared with the selected B–E sources. Three
historical differences need explicit interpretation:

| Source | Observation | Implementation authority and result |
| --- | --- | --- |
| EIP-8250 | The read-only reference retains an old three-fee example; current master uses the EIP-8141 two-field fee tuple. | Native composition already uses the two-field budget and the selected nonce delta. Independent wire goldens and uint256/copy consumers pass. The isolated B oracle is historical provenance, not a second public encoding. See [Group C composition](../../plans/hegota-c/COMPOSITION.md). |
| EIP-8037 / EIP-8038 | B's historical references predate creation/storage-collision and SELFDESTRUCT/recipient clarifications. | C/D's immutable November 27 snapshots match current source and govern the integrated native behavior. Current storage-root collision, rollback, fork-boundary, ACCOUNT_WRITE and recipient-warming consumers pass. Earlier evidence is not permission to restore old behavior. See [selected dependency review](../pr-170/LATEST_DEPENDENCIES.md). |
| EIP-8369 | Current Informational text differs from the old reference's fee, nonce, grammar and budget conventions. | The old helper is explicitly named/versioned research, has no production callers and cannot enable Profile 2 enforcement. It is not current EIP-8369 conformance or an enforcing implementation. |

The evidence file inventories all sixteen current file hashes, selected paths
and comparisons. Snapshot differences must be reconciled by rule and consumer;
silently replacing historical sources or expected outputs would erase evidence.

## Every production change in PR #173

| File under `pkg/` | Classification and authority | Boundary checked |
| --- | --- | --- |
| `core/framepay/sponsorship.go` | Local signing policy. Selected EIP-8141 and EIP-7906 permit paid execution failure and rollback of body repayment. | An explicit grant and fee cap authorize signing. This stricter wallet policy is not a transaction-validity rule, compensation guarantee or pool exception. Shared structure validation is reused. |
| `cmd/send-frame/main.go` | Local authorization and client reporting. | Authorize the complete unsigned envelope before signing; preserve paid failure JSON while returning nonzero. Reject foreign/malformed receipts. The displayed aggregate status is the existing client formatter, not a new consensus receipt encoding. |
| `core/eips/inclusion_selection.go` | EIP-permitted local selection policy. EIP-7805's IL-building section leaves strategy to implementers. | Seeded sender rotation preserves account-nonce prefixes, canonical bytes, blob exclusion and the 8 KiB budget through the existing encoder. Random selection is allowed, not mandated by the EIP. |
| `node/backend/engine_backend.go` | Native application of that local policy. | Fresh OS entropy per request; complete reads serialized for concurrent callers. Entropy failure returns an empty local list. Omission and execution checks are unchanged. |
| `node/backend/inclusion_view_diagnostics.go` | Local diagnostics around existing storage. | A byte-set digest is a log identity, not a wire/state commitment. Existing last-submitted-view retention remains unchanged and is not presented as upstream-resolved semantics. Diagnostic reads cannot turn a successful write into failure or swallow write errors. |
| `node/backend/engine_bogota.go` | Routing existing writes through the diagnostic wrapper. | Same stored record and write operation; no new verdict database, payload-validity rule or fork-choice rule. |
| `focil/vops_reference.go` | Research isolation. EIP-8369 is Informational; its enforcing extension remains unselected. | Unknown/zero research model rejected; historical limitations exposed; production references, including aliases, rejected by the AST guard. No eligibility/enforcement activation switch is added. |

The validator pause/restart change is test infrastructure. In the deliberately
EL-isolated topology it verifies stable matching verified heads and retained
decisions across restart, then resumes both validators, including on failure.
It does not claim live-chain catchup or change SYNCING/VALID decisions. Consumer
registers, qualification records and guides describe these scopes; they do not
add another protocol implementation. Website source is unchanged by this PR's
follow-up review.

Primary clauses: [EIP-7805 IL building](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-7805.md),
[EIP-8141 behavior](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-8141.md),
[EIP-7906 rollback](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-7906.md)
and [Informational EIP-8369](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-8369.md).

## Activation and experimental boundaries

- Default node configuration selects mainnet. Mainnet and the inspected public
  presets have no Hegota timestamp. EIP-8250/8151/8298/7906/8504 extension
  timestamps are nil by default. Explicit development configurations can enable
  selected rules; default-off is not proof that every custom composition is safe.
- `--experimental-frame-paymaster-v1` and
  `--experimental-frame-paymaster-12041` default to false and are mutually
  exclusive. They select local recognition/admission profiles, not privileged
  VM semantics. Ordinary deployed bytecode can still execute under the selected
  base rules without being recognized as an experimental paymaster.
- The PR-12041 runtime is an explicitly selected pinned proposal, not a
  standardized canonical mainnet artifact. EIP-8504 remains an explicit optional
  experimental profile; its unmerged proposal does not settle all assignments,
  aggregate-proof or EIP-7807/FOCIL compositions. Configuration rejects the
  unspecified EIP-8504/SSZ-block combination.
- `RequireProfile2Enforcement()` always returns `ErrProfile2NotSpecified`.
  `FillProfile2Reference` has no production caller. Its historical execution
  plus state accounting is not promoted to an enforcing budget.
- Group C's `8250-public.public_activation: true` means the explicitly selected
  public-pool/native profile, whose activation requires `EIP8250Time` with a nil
  default. It does **not** mean mainnet scheduling or overall release approval.

## Open upstream questions remain open

The full reproductions and classification remain in
[SPEC_CONFLICT_CLASSIFICATION.md](../pr-172/SPEC_CONFLICT_CLASSIFICATION.md).
This audit rechecked current PR state and discussion rather than treating an
editor approval, review suggestion or proposed patch as a merged rule.

| Boundary | Current state and required treatment |
| --- | --- |
| C01: EIP-7805 + EIP-8141 | Base pre-execution omission checks can oblige a Frame whose VERIFY cannot execute successfully. Profile 2 being disabled does not remove Frames from base FOCIL. Keep the existing reproduced boundary and refuse unsatisfied own-view publication; do not invent a new eligibility class. |
| C02: EIP-7805 + EIP-7934 | Gas-fit does not imply byte-fit. [EIPs #12723](https://github.com/ethereum/EIPs/pull/12723) remains open/unmerged. Discussion addresses Frame reservation and payload/BAL size bounds; it is not authority to apply its proposed exemption. |
| C03: repeated payload with different ILs | [Engine #1025](https://github.com/ethereum/execution-apis/issues/1025) and [#1027](https://github.com/ethereum/execution-apis/issues/1027) remain open. Keep the documented last-view choice and warning; do not adopt proposed first-view error semantics. |
| C04: omitted PQ witness | An authenticated omitted-witness transport/obligation is unspecified. Retain explicit unavailable results, not a missing-witness omission exemption. |
| C05: EIP-8298 adoption | Current selected rule is immediate adoption. [EIPs #12716](https://github.com/ethereum/EIPs/pull/12716) remains open and discusses deferred effects, own-code restrictions and source/BAL consequences. Do not run both revisions or switch semantics from comments. |
| Profile 2 | [EIPs #12394](https://github.com/ethereum/EIPs/pull/12394) remains open. Latest discussion still proposes scope, fee, approval and replay changes. Claims, replay overlays, budgets and post-reveal duties require a selected enforcing specification; retain the enforcement error. |
| EIP-8504 | [EIPs #12672](https://github.com/ethereum/EIPs/pull/12672) remains open. The author's latest substantive response explicitly describes alternative PROOF designs and a choice still needing agreement. Experimental direct support is not an agreed combined protocol. |
| Canonical paymaster | [EIPs #12041](https://github.com/ethereum/EIPs/pull/12041) remains open. A locally pinned implementation does not close runtime standardization or select a public fork artifact. |

C01/C02 are conditional composition failures, not a claim that every possible
block is impossible or the network necessarily halts. C03/C04 are missing
contracts, and C05 is a version choice; they should not all be mislabeled
conflicts between two finalized EIPs. Sponsor repayment rollback is instead
consistent execution behavior, addressed here by explicit local authorization.

## Duplicate-work and qualification checks

Master was fetched and remained at the recorded base. `git cherry` reports no
already-applied equivalent patch. The new selector delegates encoding to
`SelectTransactionsForInclusionList`; the sponsor policy delegates structure
validation; both Engine write sites use the same existing persistence path.
No second authoritative transaction decoder, VM or Heze executor was added.

The older `pkg/engine/backend.go` can expose GetIL through
`InclusionListBackend` and retains its permitted selection strategy. It does
not implement the native `bogotaBackend` capability for newPayloadV6/FCUV5.
Different local IL strategies are allowed. Legacy FOCIL helpers, historical
oracles and immutable review records are not duplicate active consensus paths
introduced by this PR and were not deleted to simplify the audit.

Fresh checks for this documentation audit passed: 12 Go packages, 90 named
passes, zero failures/skips, full local build and all five A–E source checks.
The 90 include child tests, not 90 new test functions. No runtime/tooling/spec/
website/workflow files changed after the reviewed runtime, so no redundant
production path or implementation-mirroring test was added.

Earlier full/race/semantic-removal evidence retains its identity in
[QUALIFICATION.json](QUALIFICATION.json). Hosted 17/17 success applies to PR
head `6fa7437b`, tested merge `ececbd1bbbe88d7119a33c2da4295490f41da531`, including
[actual proofs](https://github.com/alt-research/eth2030/actions/runs/46348719389)
and [independent Heze](https://github.com/alt-research/eth2030/actions/runs/46348719395).
Those outcomes are not relabeled as runs of these later documentation commits.
The English PR records subsequent publication-head status separately.
