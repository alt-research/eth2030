# PQ devnet test-plan status

Date: 4 December 2026 (Asia/Shanghai).

Research and test-plan documentation completed. This directory plans a
user-visible PQ Ethereum devnet; it does not activate EIPs, change consensus
rules or report execution of the planned devnet cases.
The starting merged ETH2030 revision is `2ecbe5a3040f231fa70f11c4e9930499305a945d`.
PR #179 is separately observed at `8acd44a22cf1a4cdc5aaaab87d8f77bfe5a5876a`,
open/unmerged at the initial observation. Local December devnet planning in the
primary checkout is additional context, not a claim about merged functionality.

Deliverables: README, research/gap review, development/demo guide, 240-case
human-readable and JSON catalogs, 65-source reading inventory (51 immutable
text/code snapshots), twelve explicit specification/qualification gates and
eight public user demonstration stories. All 240 case results remain
`not_run`; twenty currently have explicit `blocked_by_spec` readiness for the
unselected complete DC/freeze compositions. Other readiness remains conditional
on the selected profile and the listed gates.

Validation: unique case IDs and group coverage, source/gate references,
Markdown/JSON identity, document links, downloaded SHA-256 and implementation
reading hashes pass. The unchanged merged main module builds locally with
`env -u GOROOT GOFLAGS=-p=4 go build ./...`. This is compilation, not PQ
cryptographic qualification or a devnet run. See VALIDATION.json.

The plan distinguishes PQ Gasper from PQ DC, historical genesis-only devnets
from registration/migration, and real PR #179 components from combined network
activation. EIP-8512 missing/empty proof handling, ERC-4337/counterfactual
compatibility, user-authorized replacement versus reorg resubmission, and
independent recovery authority are included explicitly. No production Go or
read-only refs were changed.
