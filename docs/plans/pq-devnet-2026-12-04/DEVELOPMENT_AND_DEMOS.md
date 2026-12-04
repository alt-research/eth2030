# Development sequence, delivery gates and public demonstrations

This document uses IDs from the [240-case baseline catalog](TEST_CATALOG.md). Every stage is a plan; none is initially recorded as complete. G01–G12 are defined in [Research and gaps](RESEARCH_AND_GAPS.md). Performance/soak numbers below are project test budgets, not new EIP rules.

## D0: Version locks, security graph and acceptance entry point

First establish an acceptance system that can fail explicitly. Obtain the **actual target release** and pin EIPs, EELS, CL specs, Engine, fixtures, algorithms, proof protocols, images, genesis/config, launch commands and hardware profiles. The current sources.json is a research snapshot, not a launchable network manifest.

Deliverables:

- A separate manifest/datadir/artifact directory per network, binding profile to chain ID, genesis hash and fork digest. `combined` additionally declares the consensus variant. If both `combined-gasper` and `combined-dc` run, they must be two explicitly identified networks.
- A capability manifest listing accounts, schemes/parameters/encodings, verifiers, aggregation, CL duties, DA, contract authorization, RPC and history individually. Everything starts unqualified; a "fully PQ" switch cannot cover missing entries.
- A harness emitting stable case IDs, positive/negative controls, evidence hashes and run/head identifiers. Establish independent admission and test missing targets, empty execution, fake provers, crashes/timeouts and scope inflation.
- A call-graph inventory of existing `crypto/pqc`, `consensus/pq`, `das/pqblob`, native Node and PR #179 code. Identify actual signature/proof verification points first, avoiding rewrites of existing cryptographic libraries that can be differentially tested.

Exit criteria: all BASE cases and SEC format/trust-dependency/missing-backend controls pass. Each G01–G12 gate has an upstream source, affected cases, owner and closure condition. Open gates do not prevent independent component development, but block readiness/security-completion claims for the affected profile.

## D1: A usable PQ-account lifecycle

**The first vertical result goes deep on one path: Alice creates or migrates an account, signs a call to a public token/storage contract with real PQ cryptography, and a native Node accepts, executes and persists it; another node verifies it and actual CL finality follows.** Record any classical CL/DA dependencies and claim migration only for the layers demonstrated.

| Work | Main location/responsibility | Acceptance |
| --- | --- | --- |
| Latest selected 8141 codec, both hashes, claims, pure verifier, APPROVE, dual gas and receipts | ETH2030 native types/VM/execution/txpool/RPC/builder/importer; reuse the existing December EL plan | All TX cases, especially wrong key/message, valid proof without account approval, gas off by one, body revert and pool/block policy separation. |
| PQ wallet/reference contracts, signing preview and submission tools | Wallet/contracts; real signer and verifier must match parameters, not just names | Account-related KEY cases; APP token, NFT, 1271, batching and long-signature paths. |
| Migration and old-key retirement | Select 8298 or another complete migration design first; do not automatically combine #12803 with the PROOF candidate | Every applicable MIG case; explicitly test legacy transactions, 7702, guardians, proxy admins and recovery bypasses. |
| Sponsorship, nonces, roots and history | Native pool/Node, plus sponsor and explorer | TX-010..020, OPS-001..007 and recovery/restart. Adapter-only success cannot replace the native path. |

Reuse PR #179's real signing, old-profile Node/HTTP, rollback and exact-resubmission tests as regressions, but its 9c7074e0 fixtures do not implement latest revision 040. After #179 merges, first revalidate the combined current-master source tree, then port required interfaces. Private verifier addresses must be explicit in the experimental manifest; the official target ultimately uses published constants.

Exit criteria: one independently reproducible account demo showing the current authorization graph, normal business operations, rejected old-key attacks, rotation and fees on failure. If migration specifications remain incomplete, demonstrate a fresh PQ account first; do not call migration complete while the old key remains valid.

## D2: EIP-8288 from proof files to the network

Resolve the selected G01/G02 composition first and create fixtures using one codec/claim/hash model. G03 must specify official/experimental addresses and call behavior.

Implementation order:

1. Reuse PR #179's real leanSPHINCS/leanVM signer, exact sets, recursion, union/pruning and independent readmission. Preserve native-availability boundaries and original invalid-proof controls.
2. Implement **builder aggregation** first: select actual transactions → derive selected claims → prove the exact set → write correct commitments/payload proof → verify before another EL imports. Recompute outer roots around invalid proofs so tests reach cryptographic verification.
3. Connect Engine, CL payload/body, historical queries, storage and retention. Then test build/import/full sync across two implementations; two ETH2030 replicas do not replace an independent EL control.
4. Enable **mempool aggregation/8437** next: member encoding, complete-length reconstruction, policy, availability, replacement/eviction and bounded work for malicious aggregates. Separately test selected-8512 per-block proof requests, missing/empty proofs and truncated responses.
5. Test partial stripping, inline obligations, shared-claim pruning, exact-proof rebuilding after reorg and only specification-permitted full-witness paths during prover failures. Add FOCIL/stripped-IL behavior only when the relevant extension is explicitly selected; do not expand base FOCIL's Frame scope.

Exit criteria: every applicable AGG/NET P0 passes with a real two-implementation network and complete current-head artifacts. Publish bandwidth, proving/verification costs and transaction fees separately. If ID/flag/availability composition remains conflicted, continue component experiments and issue reproductions without certifying the new network profile complete.

## D3: Real PQ CL, registration and operational lifecycle

Implement this in CL, validator, keygen and sidecar tools supporting the target network. ETH2030 EL supplies Engine, payloads, registration requests and execution evidence. Sibling repositories such as Lighthouse, Dora and Spamoor need separate commits and pinned revisions; one repository commit cannot represent them all.

Select the target PQ-CL release and compatible SDK set first, establish genesis-only PQ interoperability, then validate registration/migration under a **separate transition profile**. Supplying XMSS keys at genesis does not test a BLS → PQ upgrade.

- Registration: real PoP, owners, queues, fees, requests and CL registry; cover wrong addresses/missing code, replacement, reorg and fork behavior for unregistered participants.
- Signing: complete duty inventory and network/role/slot/epoch/leaf domains; commit-before-sign history, machine failover, backup/restore and key exhaustion.
- Proofs: real leanVM attestation/recursive merge. Address G06's scheduled-leaf proof obligation; supplying a leaf field outside the proof is insufficient.
- Networking: proposers/attesters/aggregators in two independent CL implementations must actually operate, with real PQ user transactions in EL. Verify lag, sync, restart, sidecar failures, PTC/builders and finality.
- Measurement: use committee rotation only if selected by the target release, and execute every stage. A 65,536-validator claim requires real keys, duties, proofs and resource evidence; keep daily account conformance separate.
- Tools: pin the measurement spec and actual collector schema. Check collected records, timestamps and labels rather than only live ports or compatibility with a floating main branch.

Exit criteria: applicable REG/CL P0, stateful-signer KEY cases and corresponding OPS faults pass; G05/G06/G09 close. Report applicability of old sync-committee light clients/bridges separately.

## D4: A separate PQ DC research and acceptance track

PQ DC is not D3 plus a configuration bit and cannot be completed in EL alone. Before selecting the full composition, work on DC state-machine/message boundaries, parameter analysis, proof ABIs and performance experiments. These do not establish an operating complete PQ DC network.

Start the combined network only after selecting real PQ schemes, domains/leaves, proofs, committees, timing, quorum/slashing and transition for both available-chain and finality paths. Cover DC-001..018:

- Message separation, receipt cutoff/tick, view merge, fast/slow locks, veto/expiry and equivocation.
- Accepted-block inclusion, logical height, target/timeout quorums, frontier contests and viable frames/trees.
- Persistence of locks, confirmation and signing state across restart, followed by the awake waiting condition. Expiry of an available-chain lock does not authorize conflicting finality signatures.
- Safety/liveness within explicit network and honest/awake-stake assumptions. Measure head confirmation and finality separately. Claims unverified under the stated conditions stay out of the UI.
- Cross-check transitions, signatures/proofs, finality and rejection decisions against another implementation; complete the onchain user-PQ/8288/DA lifecycle.

Exit criteria: G07 closes; every applicable DC P0 and each P1 supporting public performance claims completes. ETH2030 must not fill undefined rewards/slashing/fork mappings with its own default consensus rules. PQ Gasper acceptance cannot be renamed PQ DC acceptance.

## D5: Real PQ DA and rollup data paths

Select the complete 8479/8521/8141/8288 composition, encoding and LeanDA statement first. Before G08 closes, existing Merkle/crypto modules support component experiments only.

Implement in sequence: actual blob publication → encoding and commitment → independent sample/column requests → Merkle and encoding-proof verification → threshold reconstruction → CL/EL availability outcomes → an actual rollup consumer using finalized data. Test withheld data, incorrect encoding with correct membership, missing proofs, cross-block replay, reorg, retention and late-joining nodes.

Exit criteria: every applicable DA P0 passes and cross-layer obligations agree with NET/AGG. Disclose any remaining KZG, old BLS light clients or curve-based ZK proofs; PQ user signatures do not establish PQ security for the entire application.

## D6: Combined network, public experience and incident drills

D1–D5 outputs do not add up to completion. Start the final profile from a clean environment, rerun every applicable P0 and execute the eight stories below. P1 becomes mandatory when publishing corresponding performance/scale numbers; missing results mean those numbers are not published. Set project hardware/workload/latency/error budgets before testing, without moving thresholds after failure.

Recommended topology: at least two independent CL implementations, ETH2030 and an independent reference EL for the target fork, independent verifier/admission, controllable prover/aggregator, a late-joining observer and actual DA producer/consumer. Without a second compatible EL/CL, record an interoperability release gate rather than inventing multi-client results.

Run at least the project's 24h mixed-workload soak, inserting deterministic short reorgs, network delays, prover/sidecar failures, restart/catch-up, disk failures and key rotation. Real PQ user operations must remain present throughout. Establish consistency among current-head node state, user assets/authority, data and finality.

### Demonstration contracts and user assets

These are test fixtures to develop, not deployed addresses. Each release records source/bytecode/ABI/hash/address in its manifest; no address and code match means no demo. Use public test keys or newly generated per-run test keys. Do not ask users to import real assets/seeds into the experimental network.

| Fixture | Purpose and checks |
| --- | --- |
| `PQWallet`, `PolicyWallet` | Trusted PQ key/policy, 1271, batching, rotation, recovery and explicit migration selection; audit all owner/guardian/module/upgrade powers. |
| `DemoERC20`, `DemoERC721`, `DemoERC1155` | Transfers, approvals/revocation and receiver callbacks. Deploy legacy permits and PQ-aware adapters separately; do not silently alter the original standard. |
| `DemoDEX`, `DemoVault`, `DemoLending` | Swap/LP, deposits/withdrawals, borrowing/repayment/liquidation against the same state. Price-source and admin algorithms belong in the security graph. |
| `PQMultisig`, `SessionPolicy`, `GovernanceTimelock` | Independent-key counting, scoped sessions, governance/upgrades and revocation. Aggregate signature count is not authorized-person count. |
| `DemoSponsor`, selected canonical-paymaster fixture | Gas payer/balance reservations, limits, fees on failure, withdrawal and reorg. Canonical runtime must match selected-spec code. |
| `OracleAdapter`, `BridgeHarness`, `RollupConsumer` | External authorization and finality/DA consumption. Disclose deployments still relying on classical cryptography; no unconditional PQ labels. |
| `Reverter`, `ReentrantReceiver`, invalid verifier/prover | Negative controls reaching deep verification, demonstrating absence of empty execution, shallow-format-only rejection and always-true-verifier false positives. |

### Step-by-step scripts for eight public stories

| Story | User actions | Evidence downloadable at the end |
| --- | --- | --- |
| SHOW-001 Fresh account | Alice creates a PQ wallet → Bob receives ETH/tokens → inspect finality and actual fees | Parameters/public-key commitment, signing message/raw transaction, real verifier outcome, canonical receipt/state and CL finalized binding. |
| SHOW-002 Migration | Legacy Alice holds test assets → migrates → a tester attacks with the public old key → Alice pays using the new PQ key | Before/after authorization graphs, actual reasons for rejecting the old key, same-address assets and new-payment outcomes. This is not an actual quantum break. |
| SHOW-003 DApps | Approve/swap → NFT → vault → multisig/governance; also show one incompatible legacy permit | Contract source/bytecode/admin, each business outcome, correct failure reason and explicit compatibility scope. |
| SHOW-004 Sponsorship | A user without ETH signs only the business intent → sponsor pays gas within limits → over-budget/unauthorized requests fail | Sender/payer separation, balance reservation/charging, business trace and failure controls. |
| SHOW-005 8288 | Process the same transaction set inline and aggregated → another node imports → the public independently checks the exact proof | Complete/stripped bytes, claims, real proof, commitments, Engine/CL/history, with bandwidth and fees listed separately. |
| SHOW-006 Failure | Ensure both endpoints observe A → switch to empty B → reinclude original bytes in C → stop/restart node or prover | Deterministic fault timeline, orphan/nonce/payment/storage rollback, exactly-once charging and actual finality of C. |
| SHOW-007 Full-stack PQ DC/DA | Publish actual blob and contract transactions → 8288 → PQ DA sampling/reconstruction → both PQ DC duties → finality | Independent evidence at every layer. While gates such as G06/G07/G08 remain open, label this undelivered; do not substitute an old network. |
| SHOW-008 Agility and disclosure | Show a controlled algorithm-risk alert → identify affected accounts/apps/nodes → rotate keys/release under approved policy → revalidate | Impact inventory, authorization continuity, old-algorithm rejection, asset/data preservation, explicit old/new profile boundaries and complete failure history. |

### User-facing completion page

Generate the page from current validation artifacts rather than manually entering "100% PQ":

- Current network/manifest and source, algorithms/parameters/encodings, prover/verifier identities.
- Six dependency classes: `execution authorization / administration and recovery / internal application authorization / consensus / DA / external proofs and transport`, separately labeled verified, classical dependency, not run, unsupported or specification-blocked.
- Every test ID's result, last-run head, downloadable evidence, first failure and reproduction command.
- Current quorum/stake/network assumptions and audit/formal scope. Devnet results do not establish mainnet adoption, economic security or absolute cryptographic security.

Show an experimental PQ capability for a layer only after all mandatory items in the relevant composition pass. Do not hide blocked/unsupported/not_run with pass/(pass+fail); show total obligations, applicable scope and all status counts together.

## Upstream iteration and incident response

On every EIP, CL spec, EthLib/leanVM, key-format or application-verifier update, first locate affected case IDs through the impact map. Distinguish editorial, wire, statement, state-transition, key-lifecycle and security-assumption changes. Wire/statement/parameter changes require a new compatibility matrix and negative cross-version tests. Deployed consensus changes require a newly selected fork/restart, not a hot edit to the running algorithm registry.

For new cryptanalysis, record the public conclusions, applicable parameters, attack model, known implementations and the project's actual exposure, then perform reproducible experiments and external review. Immediate actions can include pinning affected versions, testing authorized key/policy rotation, isolating unapproved experiments and updating disclosures. A headline does not authorize automatically freezing user funds, restoring an old ECDSA backdoor or changing consensus.

Recommended development packages, in order: D0 manifests/admission; D1 PQ wallet/native user lifecycle; D2 builder aggregation; D2 Engine/CL/P2P availability; D3 signer/registry/CL interop; D4 PQ DC adapter locked to selected specifications; D5 PQ DA; D6 application/failure demonstrations. Each package includes actual outcomes for this directory's case IDs and remaining gates, preventing broad scaffolding from being mistaken for a working secure path.
