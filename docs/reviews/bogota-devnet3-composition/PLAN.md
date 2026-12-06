# Bogota devnet-3 composition plan

## Authority

Follow the official [Bogota devnet-3 specification](https://notes.ethereum.org/@ethpandaops/bogota-devnet-3), EIPs PR12714 merged as `7188434ff8a816c192663fb8b150ae344ad52fa3` (author head `75fa26cc90d42dbb34e34fa69e7363ae7cc4c7e0`), and the current EIP-8250, EIP-7906 and EIP-8272 texts. Record exact content hashes and distinguish unresolved/open proposals from selected rules. Repository reference submodules remain read-only.

## Implementation

Completed: combine the six-field PROOF envelope with the EIP-8250 nonce replacement into the canonical seven-field envelope, including signature and witness-bound identifying hashes, canonical RLP, nonce gas, state persistence and introspection. Select ASSERT mode 4 and keyed-nonce TXPARAM selectors 0x0C through 0x0F only under the latest PROOF profile. Historical signature-list, old PROOF and private aggregation profiles retain their byte/root vectors. Active keyed mode rejects a six-field envelope consistently at type, pool and execution boundaries; the six-field form remains valid before 8250 activation.

Completed: recent-root validation after leading PROOF frames and optional expiry verification, actual contract execution, slot freshness, bounded public validation and candidate/reorg revalidation. Real-signature/SDK tests cover ASSERT rollback and transaction-context visibility together with proof claims, keyed nonce consumption and recent-root checks. EIP-8272 wording PR12822 remains open and is tracked separately from the explicitly selected composition.

Use the explicit fresh-genesis `bogota-devnet3-75fa26cc-v1` selection for the official Frames-only Engine composition. The older Hogota integration also selected FOCIL; the new devnet must not wait for an inclusion-list view when syncing a Gloas/Frames execution target. Persist and compare the selection independently of block hashes. Preserve the existing legacy FOCIL and private aggregation surfaces.

## Qualification and delivery

Use independent authoritative codec/hash vectors, meaningful old-runtime negative controls and full applicable Go tests. Build the actual node image and run local real-cryptography devnet workloads, including restart and retained private 8288/PQC qualification. Never skip tests, rewrite expected roots, reuse used XMSS keys in a new genesis, or reset existing databases. Record limitations honestly. Commit only owned changes; submit the PR with complete evidence and follow CI to success.

The local new-composition runner is an explicit Engine-driven EL network, not validator-driven consensus finality. The retained three-node private network supplies separate actual PQ CL/VC/EL qualification. CI adds native Linux amd64/arm64 process integration while leaving every existing workflow and test gate intact. Preserve failed bring-up evidence: early harness runs omitted target gas/predeploys, and a prior observer used snap rather than full-history sync and exposed the legacy FOCIL-view coupling. Only complete reruns qualify delivery.

Local qualification is complete in `RESULTS.json`: full/race suites, all native SDK packages, both Python modes, 11 inclusions/eight refusals, disk restart, empty-observer replay and retained private consensus recovery. Strict native log admission now requires the new workload package and every scenario while preserving all older requirements. Historical source-bound reports are archived before refreshing current evidence; the original oracle roots remain byte-identical.

The retained network exposed head-dependent committee penalties during prolonged nonfinality. The associated CL PR34 keeps EIP-8529 message rejection and every cryptographic/resource check, and suppresses only the optional score consequence beyond the configured inactivity boundary. It passes all 735 executions of the unchanged network matrix and 70 real-crypto transport tests; actual fork recovery reaches fresh common finality with preserved signing history. Separate Dora PR3 fixes the reproduced empty deferred-payload statistics crash.

Delivery gate: all applicable checks must pass on the final EL/CL PR heads before switching drafts to formal review. Keep the approved private aggregation/request profiles and SDK pin unchanged. Official external-client interoperability, a future standardized 8288 aggregation algorithm, production-scale performance and the observed slow host-mounted archive startup remain separately scoped follow-ups. Image linking must run separately from the live devnet on the measured VM to avoid the reproduced build-time OOM.
