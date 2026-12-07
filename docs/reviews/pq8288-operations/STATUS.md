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
