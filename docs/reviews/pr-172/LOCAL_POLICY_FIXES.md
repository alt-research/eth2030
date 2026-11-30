# Client-owned composition fixes

Reviewed November 30, 2026 against the selected source pins and the latest
upstream review recorded in [SPEC_CONFLICT_CLASSIFICATION.md](SPEC_CONFLICT_CLASSIFICATION.md).
This follow-up changes client policies and diagnostics. It does not adopt open
EIP proposals, redefine omission validity, or amend frame rollback or settlement.

| Finding | Delivered behavior | Required regression |
| --- | --- | --- |
| C06: rollbackable repayment | The signing CLI requires an explicit uncompensated grant and a positive uint256 cap on the complete signed `max_fee`. Missing authorization, excess fees, or a mismatched declared payer fail before signing. Both devnet callers explicitly grant a bounded test budget. | `TestSponsorshipPolicyRequiresExplicitCappedGrant`, `TestSponsorshipPolicyDoesNotTrustBodyOrAssertionSuccess`, `TestMakeFrameEnforcesSponsorPolicyBeforeSigning` |
| C07: research/reference confusion | `FillProfile2Reference` requires `LegacyProfile2Reference20261127`. Zero/unknown models fail; results carry their frozen model identity. Its metadata explains the historical execution-plus-state accounting, expiry-only grammar and absence of stateful replay. A package-wide AST check rejects production references, including function aliases. | `TestProfile2ResearchRequiresVersionAndPreservesIsolation`, `TestProfile2ResearchHasNoProductionCallers` |
| C08: correlated local IL selection | Native `GetInclusionList` reads fresh OS entropy per request and visits sender queues round-robin in seeded order. Account-nonce prefixes remain ordered; a blocked head or nonce gap blocks successors. Nonempty keyed replay domains remain independent. Canonical bytes, 8 KiB accounting and blob exclusion reuse the selected encoder. Entropy failure returns an explicit empty list and a local error log. | Four `TestDiverseILSelection*` consumers plus `TestNativeGetILDiversityAndEntropyFailure` |
| C03: unsupported lifecycle assumptions | Persisting a changed exact raw-byte IL set for a known payload emits a warning with old/new diagnostic identities. Ordering and duplicates do not warn. Retention and fork choice still use the last submitted view. No new Engine error, wire commitment or first-view-wins rule is introduced. | `TestBogotaViewDiagnosticsPreserveRetainedSemantics` and the existing native repeated-payload review probe |

The 64-sender/16-seed selection exercise is a bounded local test: its union
covers all 64 senders while one list holds 24 transactions. The real-pool test
uses independently signed typed transactions and independently encoded bytes.
This demonstrates decorrelation and fair traversal, not a network censorship
resistance guarantee. It does not estimate public-network tail latency.

## Operator boundaries

Sponsor operators must explicitly accept gas expenditure without durable body
repayment. `--sponsor-grant --sponsor-max-fee <wei>` is required even for a
dry run that creates a sponsor signature. The cap is per signed envelope, not
an aggregate wallet budget. Simulation, body transfers and successful body
receipts do not authorize credit. No token-backed reimbursement policy is
offered. See the [paymaster guide](../../../pkg/core/framepay/README.md).

Use one authoritative CL view per native EL for the selected Bogotá integration.
Changing the view remains observable and retains the existing local behavior;
the warning does not make arbitrary shared-EL or multi-CL lifecycle semantics
specified. Diagnostic identities are local SHA-256 hashes of framed raw-byte
sets, never consensus commitments or proof of an authenticated CL view.

The explicitly frozen Profile 2 model is based on the selected historical
EIP-8369 source blob `f76c4c162c40865ab48b7c8f7007953d72177841`, available at EIPs
revision `ade9e9cab7e148bba4cd293f916a4a189cd7a8aa`. Its local accounting and
prefix grammar intentionally remain distinct from pending enforcing drafts.
`RequireProfile2Enforcement` still fails unconditionally. Passing reference
tests provides no pool, consensus, claim transport or ePBS activation authority.

## Protocol issues retained in isolation

- C01: pre-execution-only FOCIL checks and runtime Frame validation can produce
  an impossible own-list build under joint activation. Builders still refuse
  unsatisfied publication; no candidate-execution omission exception is added.
- C02: EIP-7934 byte limits do not become an EIP-7805 omission excuse. PR #12723
  remains a proposal; its byte policy is not selected.
- C03: replaying the same payload with different IL views still lacks a fully
  specified upstream lifecycle contract. Diagnostics do not resolve that gap.
- C04: omitted EIP-8504 witnesses still require specified authenticated transport
  and validity composition. Missing witnesses are not an omission exemption.
- C05: current selected EIP-8298 immediate code adoption is preserved. Proposed
  deferred/own-code semantics in PR #12716 remain unselected.
- Profile 2 enforcing claims, canonical diffs, replay budgets, post-reveal ePBS
  duties and conformance vectors remain activation prerequisites. The canonical
  paymaster proposal remains explicitly experimental; no upstream canonical
  runtime is inferred from a locally reproducible artifact.

No expected oracle, reference submodule, consensus rule, fee settlement, ASSERT
rollback or public-pool acceptance rule is changed. Qualification for these
edits is recorded separately from the earlier review-only evidence.

Fresh current-source results are recorded in [LOCAL_POLICY_QUALIFICATION.json](LOCAL_POLICY_QUALIFICATION.json): complete full-suite and mandatory-consumer race runs, 50 compiled controls, tool/devnet checks, builds/vet/baseline and local site build/export. Earlier network/proof runs are not relabeled as this source.
