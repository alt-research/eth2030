# Post-merge PQ and PROOF gap audit

EL target: alt-research/eth2030 master at 181dfcfe074a8070c021df8032517fefbd1d43be.
CL target: jiayaoqijia/lighthouse eth2030; determine actual merged ancestry independently of PR state.

- [ ] Confirm actual EL/CL mainline ancestry and destinations of stacked merged PRs.
- [ ] Recheck the official three-network plan and latest PROOF, aggregation and WOOF draft revisions.
- [ ] Inspect current transport selection, native EL activation, artifacts and paired-network coverage.
- [ ] Separate current hosted CI results, local qualification, historical passes and unresolved source/spec gaps.
- [ ] Verify the merged EL build and identify which existing CL qualification applies to the current runtime tree.
- [ ] Publish an evidence-backed priority list and update task tracking without changing runtime behavior.

## User-authorized completion and latest PROOF drift

- [x] Detect that merged CL #26/#27 targeted feature branches rather than eth2030.
- [ ] Publish all retained CL ancestry and independently selectable aggregate/signature profiles to eth2030.
- [x] Recheck EIP-8141 head 75fa26cc: PROOF changes from mode 4 to mode 3; companion drafts and official vectors also change.
- [ ] Add an explicitly selected latest PROOF revision while retaining historical mode-4 profiles and refusing cross-profile/composition aliases.
- [ ] Verify latest upstream hash vectors, native execution/authorization, pool/Engine boundaries and historical compatibility.
- [ ] Retain explicit upstream leaf-binding, legacy database, deployment and scale qualification gates.
