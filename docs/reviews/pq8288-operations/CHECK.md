# Independent PQC/8288 devnet services and operations

Base: merged EL192 (`5719153a`). Preserve the complete authorized
`pq8288-87000095-sighash-v1` implementation and retained signing histories.
The user explicitly scopes this work to our own independent devnet.

- [x] Write our own build-to-genesis EL/CL/VC/Dora/telemetry runbook with per-stage verification; syntax, links, actual genesis binding and Dora transaction routing checked.
- [ ] Complete a fresh command-by-command rehearsal from source builds and new genesis.
- [x] Audit and document EL 8288 aggregation separately from CL PQ consensus aggregation; identify the absent standalone proving deployment.
- [x] Provide an explicitly deployed aggregation service with genuine SDK proving, bounded admission/cancellation, source identity and health checks.
- [x] Keep exact-claim cryptographic verification local to each EL; external proof generation must never bypass consensus verification.
- [ ] Exercise service failure/restart, actual transaction inclusion, proof/dependency commitments, peer propagation, finalized receipts and fresh observer recovery.
- [ ] Profile and fix retained database startup without deleting history, skipping verification or extending acceptance deadlines.
- [ ] Preserve every existing expected root/vector/test selection and all prior private signing histories, leaf/root reservations and genesis bindings.
- [ ] Complete builds, meaningful normal/race/native tests, local devnet acceptance, source-bound evidence and exact-head CI before English PR submission.

- [ ] Use explicitly owned native Docker EL volumes to avoid measured shared-filesystem startup cost; preserve legacy bind campaigns.
- [ ] Export all stopped EL volumes into verified full snapshots and restore only empty owned volumes, preserving every file/guard and latest signer history.
- [ ] Compare identical retained backup on both filesystems and qualify whole-node restart/recovery under original deadlines.
# Latest signer-history inspection control

- [x] Preserve open SQLite descriptors and complete latest signer directories before investigating the live host inspection failure; both VCs exited normally.
- [x] Verify full SQLite integrity in the writer VM: 9,046/9,137 leaf reservations and 64 genesis bindings per VC; complete forensic copies equal current histories and both prior restart baselines are subsets.
- [x] Resume identical signer containers without initialization, replacement histories or genesis changes.
- [x] Require clean stopped signers before CLI history inspection, and reject process identity changes during inspection; 43 Python controls pass.

- [x] Add comprehensive frozen-workload acceptance for exact three-peer receipts, CL envelope proofs/requests and independent request/header/wire commitments.
- [x] Keep strict chain aggregate capture unchanged; separately verify permitted complete-inline fallback using exact frozen wire and isolated genuine SDK proving/verification. Preserve the first strict all-aggregate failure as evidence of that representation boundary.
- [x] Reorder the own-network runbook into one executable path: limit36 before start, one monitor at a time, service outage/recovery, three transports, complete workload, cold explorer/history inspections and full native-volume backup.
- [x] Pass 47 operations controls in normal and optimized Python, including unchanged identity vectors; parse all30 Bash blocks and embedded Python.


- [x] Reproduce the full stopped-network restart failure before any mutation, then support clean cold recovery without RPC probes; reject missing/unclean/partially live states and resume collector/Dora without initialization. All49 operations controls pass normally and under -O.
