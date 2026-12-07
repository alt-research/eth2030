# Bogota interoperability and operations status

The user clarified that the primary operations document must start **our own
complete integrated devnet**. The new Chinese runbook covers our native EL,
maintained Lighthouse/VC, fresh private PQ/8288 genesis, explorer, telemetry,
workload, actual proof/receipt/indexing checks, retained restart and backup.
Official network release availability is explicitly separate. All 23 Bash
blocks parse, embedded Python snippets parse, local links resolve, and actual
retained genesis binding and Dora transaction routing pass read-only checks.
A fresh command-by-command rehearsal remains required before final acceptance.

Mainline source is `5719153a7ad086b6f95583a5c2e9c057d74b474e` (merged EL192).
Merged Dora3 and the complete still-open CL34 source remain preserved.

Current official release checks return 404 for both
`tests-bogota-devnet@v3.0.0` and `devnets/bogota/3`. The official infrastructure
tree `47f7792063f517ec052ccfab37d0660a3db77041` contains only network configs
through devnet-2. The public Erigon candidate PR27329 has advanced to
`501b792cfe8f31485b645894a95fd647cf8636e7`, with mode-3 PROOF and keyed identity
support. An isolated checkout is available for independent implementation
qualification; no passing cross-client or official-release claim is made yet.

Next: pin applicable EIP/CL/Engine rules, reproduce interoperability gaps on
independent processes, complete our Gloas Frames activation, then profile and
fix retained startup. Keep the existing private network and every signer history
intact. No expected root, test selection or acceptance deadline is changed.
