# Post-merge PQ and PROOF gap audit

EL target: alt-research/eth2030 master at 181dfcfe074a8070c021df8032517fefbd1d43be.
CL target: jiayaoqijia/lighthouse eth2030; determine actual merged ancestry independently of PR state.

- [x] Confirm actual EL/CL mainline ancestry and destinations of stacked merged PRs.
- [x] Recheck the official three-network plan and latest PROOF, aggregation and WOOF draft revisions.
- [x] Inspect current transport selection, native EL activation, artifacts and paired-network coverage.
- [x] Separate current hosted CI results, local qualification, historical passes and unresolved source/spec gaps.
- [x] Verify the merged EL build and identify which existing CL qualification applies to the current runtime tree.
- [x] Publish an evidence-backed priority list and complete the user-authorized implementation work.

## User-authorized completion and latest PROOF drift

- [x] Detect that merged CL #26/#27 targeted feature branches rather than eth2030.
- [x] Publish all retained CL ancestry and independently selectable aggregate/signature profiles to eth2030.
- [x] Recheck EIP-8141 head 75fa26cc: PROOF changes from mode 4 to mode 3; companion drafts and official vectors also change.
- [x] Add an explicitly selected latest PROOF revision while retaining historical mode-4 profiles and refusing cross-profile/composition aliases.
- [x] Verify latest upstream hash vectors, native execution/authorization, pool/Engine boundaries and historical compatibility.
- [x] Retain explicit upstream leaf-binding, legacy database, deployment and scale qualification gates.

## Native EL and selected PQ CL process integration

- [x] Finish all three fixed-source CL/geth transport controls at common finalized epoch 2.
- [x] Preserve all 38 observed CL fork branch heads, explicitly separating archived authority from runtime compatibility.
- [x] Detect native EL launch failure on the selected package discovery flags; do not count geth controls as native EL acceptance.
- [x] Read the pinned discovery protocol/API and connect explicit discovery flags to an actual authenticated UDP service.
- [x] Add CLI/config and loopback discovery/lifecycle regressions.
- [x] Rebuild a source-identified native EL image and repeat ordinary PQ CL Engine integration.
- [x] Requalify affected native sources, update PR184 and keep unsupported composition/security gates explicit.

## 2026-12-05: CI and remaining CL/security follow-up

- [ ] Diagnose PR184 current-head CI failures and fix configuration scope without weakening Gloas allocation tests or changing the executed control genesis.
- [ ] Re-run affected tests and source-bound admission, then follow current-head hosted checks.
- [ ] Update the paired CL compatibility/build and ERC-8519/SDK plan with exact authorities, implementation and remaining acceptance requirements.
