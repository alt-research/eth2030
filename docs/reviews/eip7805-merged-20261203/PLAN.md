# Merged EIP-7805 follow-up

Source: ethereum/EIPs fa75b0dd6ddc156bc9dddccd1ff21d2cbb703fac,
merged December 2, 2026 as PR #12723. Baseline: ETH2030 master 81ad019f.

Implement the merged base omission predicate and selection exclusions. Size is
the sum of canonical EIP-2718 transaction bytes plus four bytes per transaction,
the finished RLP BAL and requests with nonempty request data. Compare each
otherwise eligible missing transaction independently to 8 MiB minus 4 KiB,
including four bytes for that candidate. Equality fits; only excess excuses it.
Do not execute candidates or update the state, gas or byte budget between checks.

Use validated, final BAL/request bytes, including withdrawals/system calls.
Missing required validation data must not produce a satisfaction verdict.
Preserve EIP-7934 block validity, pre-withdrawal transaction-end state and
execution/state capacity checks. Invalidate the previous satisfaction cache.

Skip Frames and blob carriers as base FOCIL obligations and local IL selections.
Their ordinary pool admission, block inclusion and full execution remain
available under their selected fork profiles. Keep the unmerged enforcing
extension #12394, omitted witness/aggregate composition, EIP-8369 Profile 2 and
Engine issues #1025/#1027 separate; introduce no first-view rule or new errors.

Qualification covers unit boundaries, native build/import/RPC and restart,
selection diversity, funding/nonce cascades, old cache migration, invalid
payload separation and known optional-composition rejection. Historical source
snapshots and qualification records remain unchanged.
