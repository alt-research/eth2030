# Independent PQC/8288 operations status

The task is explicitly our own independent PQC/8288 devnet. Mainline base is
`5719153a7ad086b6f95583a5c2e9c057d74b474e`; merged Dora3 and complete CL34
implementations remain preserved. No CL production code has been changed.

The Chinese runbook covers our native EL, maintained CL/VC, fresh PQ genesis,
8288 worker, Dora, telemetry, workload, proof/receipt/indexing checks, retained
restart and complete backup. All 23 Bash blocks parse; embedded Python and links
are checked. Actual retained genesis binding and Dora transaction routing pass.
Fresh source-to-genesis rehearsal remains required.

Current 8288 proving is real but uses EL-supervised disposable worker processes,
not a separate persistent aggregation container. Runner.Prove checks the exact
canonical claim set and locally verifies every generated proof with the pinned
SDK. The separate CL consensus prover is not an EL 8288 substitute. The new
service must preserve local EL verification, process cancellation, bounded
admission and every previous profile/claim/identity rule.

Next: finish aggregation-service gap audit and explicit deployment, test real
service failure/recovery and finalized transactions, then profile retained
startup. The live private network, complete latest signer histories and all
previous failed acceptance reports remain untouched. No root, test exclusion
or acceptance deadline is changed.

The standalone authenticated proof-generation command and bounded HTTP transport
are implemented. Only proving can use it: readiness and all consensus/XMSS
verification remain local, and every generated result must pass exact-claim
matching plus local native verification. The source-pinned local-worker mode is
preserved. The CLI gap first fails with an unknown service flag, then passes.
Transport/authentication/bounds/cancellation controls pass under race, and the
actual SDK integration proves, recursively prunes, rejects corrupted/subset
proofs, observes real service counters and recovers the same endpoint without
restarting the independent verifier. Deployment, fresh-genesis acceptance,
retained-startup diagnosis and final full-source qualification remain open.

Compose now declares the separate authenticated aggregation container, starts it
before ELs and restarts it cleanly with the network. Fresh manifests require the
service explicitly; retained local-worker manifests keep their original mode.
No signer material or chain database is mounted into the service. Twenty-three
Python lifecycle/identity/token/receipt controls pass normally and under
optimization. Strict generation acceptance binds the actual canonical proof's
SHA256 to the current service container's source image, start time and public
generation log; historical verification remains separately available after a
stateless service restart. All 24 current runbook Bash blocks and embedded Python
parse and all local links resolve. A separate local Docker VM is ready for the
new-genesis rehearsal while the existing private network remains running.

The first fresh-VM EL build fails in dependency download: build containers use
unreachable fallback DNS while VM requests succeed through its reachable proxy.
The failed log is preserved. A small build helper now forwards only predefined
proxy names from the explicitly selected VM, never literal credential values or
unrelated guest environment; it also prevents a conflicting DOCKER_CONTEXT from
overriding the chosen endpoint. The container module-proxy probe passes. Three
new environment/provenance controls bring the current Python total to 26 in both
modes. Rebuilding uses the same source archive and a separate retry log.

Cold-backup review identifies a concrete layout issue in the first runbook:
default copytree follows FileDB's wal-to-data-v2 guard symlink. The replacement
snapshot tool preserves exact link text and permissions, requires every owned
service to have actually exited cleanly before and after copying, checks all
current files and both signer/explorer SQLite stores, and retains incomplete
outputs on failure. Read-only history checks permit append-only reservations
and reject rollback, signing-root replacement or genesis rebinding. URI-special
path characters are encoded before opening SQLite read-only. Thirty-two Python
controls pass normally and with optimization; all 25 current runbook Bash blocks
parse. Actual EL/service image source a8856f60 passes offline binary version and
native SDK readiness. CL and explorer source builds and full process acceptance
remain in progress.

The published 8288 source is rechecked at 7188434f. Our private profile keeps its
authorized signature-hash identity and pinned SDK. The audit distinguishes live
block aggregation from absent node mempool-wrapper admission/broadcast/pruning;
no component or service test is counted as completing that production pipeline.
The genuine service recovery test and both native adversarial subcases are now
mandatory in the source-bound SDK evidence controller. Existing required tests
and immutable expected roots remain unchanged.

A further acceptance gap is fixed: checking a header hash alone did not rebuild
its transaction trie from the actual stripped payload bytes. Capture now uses
an independent Python MPT oracle. The unchanged existing private canonical
block5 root is a new regression input; transaction IDs, reordered, missing,
duplicated and modified wire bytes all fail. The regression first reproduces
the missing check. Existing expected roots remain untouched.

The complete default suite finds the existing snap cancellation race: request
cancellation can close a healthy multiplexed peer after a successful message
handoff. A deterministic gated-transport regression reproduces it before the
fix. Request cancellation now abandons its wait independently, with one admitted
write goroutine per peer and the unchanged five-second transport write budget.
Fifty uncached race repetitions of cancellation controls pass; the initial
failed full-suite log remains preserved and final full runs will be repeated.
The retained observer backup is copied with its guard intact, leaving the live
network untouched. Its isolated baseline FileDB open measures175.526 seconds;
CPU profiling and WAL-read attribution are in progress.

CPU profiling attributes87% of sampled work to WAL recovery, chiefly serial
materialized-value open/read/close and small positional journal reads, rather
than eager value loading. Bounded16-way recovery checks keep index publication
single-threaded, join every worker before errors, and process values above64KiB
serially. Existing materialized comparisons are limited to expected bytes plus
one, avoiding allocation growth from corrupt oversized files. The first isolated
candidate measures75.063 seconds versus175.526 baseline on the same preserved
155k-file observer backup; this is a storage-only measurement, not whole-node
readiness. A64KiB metadata reader skips historical value gaps. Its first race
run catches accidental shared cache use during parallel value reads; that
experiment is stopped and its copy quarantined. Independent positional value
reads fix the race, and the complete rawdb race suite passes35.801 seconds.
A fresh APFS-cloned original backup is used for the corrected measurement.
No original WAL, guard, root, skip or readiness deadline is changed.

Historical proof capture now remains independent of aggregation-service transport
availability while deployment/SDK identity errors still fail closed. Strict
generation capture requires the live source-bound service. The runbook reserves
36/72/108/144 transaction stages and preserves the existing private inline-witness
fallback without counting it as aggregate generation. Historical captures no
longer demand a proof generated by a newer service instance.

The same full retained155k-file backup opens in1.532 seconds on native Docker
storage using the original FileDB binary, versus175.526 seconds on the host
shared mount. Native volume import is a separate262-second preparation cost,
not included in node readiness. Shared-mount follow-ups remain170.971/221.079
seconds and are not claimed to solve whole-node startup. Explicit owned native
EL storage is added while preserving legacy bind campaigns. Cold snapshots now
include complete volume tar archives with guarded-path, full-digest and role
checks. Empty-volume recovery writes only EL data, never signer material;
actual volume export/restore and process-level readiness qualification remain
pending. Complete main default tests pass25,017 named cases; all233 real SDK
cases pass with zero SDK skips, and full race/source qualification continues.

Fresh own genesis d998d818 with128 unused PQ validators is prepared and started
on the isolated service VM, using the real98ec972c EL/aggregator image, D60 CL
and8c79 Dora builds. The first36 of144 frozen transactions are reserved for the
initial service instance. Capture also compares the final application call in
each proof-bearing block with its fixed historical slot value; receipt success
alone no longer substitutes for the workload's actual state effect. Genesis
activation, observer catch-up and finalized proving acceptance are in progress.
# Latest measured retained-node and signer results

The complete old observer native-volume recovery reached JSON-RPC in 18.473 seconds under the unchanged 300-second budget. All 144 exact receipts, three nonce-48 wallets, 201 unchanged headers/wire trie roots and 67 genuine SDK proofs (including corrupt-proof and changed-claim controls) passed. The isolated node stopped with exit 0; no signer keys were mounted. The earlier internal-network published-port failure remains retained as a failed attempt.

Live host-side SQLite inspection is not valid while a VM signer is writing. After preserving open descriptors and complete latest files, both signers were stopped normally. Same-VM full integrity checks passed, latest histories exactly matched the forensic clones, and all reservations from both previous restart backups were preserved (9,046/9,137 current reservations; 128 genesis bindings). Signers resumed with unchanged containers and no initialization flags. The history-check CLI now requires a selected campaign with clean stopped signers before opening SQLite, and checks their identity again afterwards; integrity and subset requirements are unchanged.


The comprehensive fresh process workload passes across three peers: 144 exact successful receipts per peer, nonce48 for all three wallets, 57 native on-chain aggregate blocks and two permitted complete-inline witness blocks. Every distinct workload block has matching retained canonical CL roots, envelope proof/wire and exact serialized private requests/hash; each representation has genuine SDK positive/corrupt/changed-claim controls. The unchanged strict aggregate check intentionally rejects inline blocks; the original all-aggregate attempt remains a failure record, not a changed oracle.

Full cold backup of all11 cleanly stopped services and all three native EL volumes passes. Dora full SQLite integrity, all144 indexed hashes, transaction page HTTP200 and nonempty telemetry pass. All three empty target volumes on an independent daemon restore successfully; a real repeat restore refuses the nonempty targets. The rehearsal exposed a cold-resume helper defect (live RPC queried before restart); the fix requires exact clean stopped service identities and restores collector/Dora as well as nodes. All49 controls pass in normal/optimized Python; actual cold resume and isolated recovered-node evidence continue below in the final results.
