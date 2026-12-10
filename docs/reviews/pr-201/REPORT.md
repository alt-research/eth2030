# Audit of actual GPU aggregate proofs and signature chains

Date: 2026-12-10, Asia/Shanghai. Scope: the existing private SDK022 EIP-8288 leanSPHINCS path. All three retained CUDA proofs verify with the official published Python tool, all 34 distinct original signature byte strings verify, and the historical incremental proof matches its actual private-devnet transaction dependencies and header commitments. No node implementation, expected root, genesis, signing history or fence changed.

## What the proof establishes

Let `V(pk, m, sigma)` be signature verification and `C` the exact sorted, deduplicated key/message claim set. The aggregate verifier accepts `Verify(P, C)`; it does not take `sigma` as an additional public input. Its intended meaning is verified signature witnesses, or recursively verified children, covering every claim in `C`.

Consequently, these are separate checks:

1. Every retained original byte string satisfies `V(pk, m, sigma) = true`.
2. The actual GPU proof verifies against exactly `C`, including the fixed guest and deferred bytecode claim.
3. Changed keys/messages, omitted/extra claims and damaged proofs do not verify against that same proof.
4. Bad raw witnesses fail input validation, and cannot complete the tested official guest executions when passed past our host precheck.

The stronger assertion “changing an externally attached signature byte string must invalidate the existing proof” is false for this interface. The proof still verifies its unchanged key/message statement, while the changed raw signature fails direct verification. This expected behavior was explicitly checked for every projected claim. It is not evidence that an invalid byte string became a valid signature.

A valid child covering a claim also removes the need to submit a fresh raw signature for it. Our producer's separate policy still checks every raw input before returning a cached result, including a redundant bad signature alongside a valid child. This policy was tested rather than confused with proof semantics.

## Actual sources and official tools

The original GPU worker is SHA-256 `b2d689686d8a1fb9e5498d2cd62089118d81d5128377ec479d54642583dc2f3c`, source `0b76058d9bbb24df521cdad4d62ae810af4b53ee`. Its existing CUDA/compute_75 implementation ran on the RTX 2080 Ti. We did not rebuild or tune it. GPU acceleration covers its existing commitment-tree work; this is not a claim that the entire aggregation computation runs on the GPU.

Verification and projection used unmodified official `py-lean-pq==0.22.0`, proof protocol 5. Both Linux x86_64 and macOS ARM64 wheel hashes were checked against official PyPI metadata; their native library hashes are recorded. An independent Rust driver links only official SDK `9d84a9bf3f07f812c6ad7b7126787defa8db61f4`, with unchanged tracked upstream sources and the committed Cargo lockfile. It links no ETH2030 worker or CUDA verifier.

Both tools use the deployed guest's VK `bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246`. Producer revision labels and successful HTTP responses do not authorize proofs. Verification uses the official guest/claim checks. The exact official `AggregateProof::verify` includes native discharge of the deferred bytecode evaluation claim.

These are independent producer/verifier builds and two verifier architectures. They share upstream cryptographic verifier code; this is not three separately designed verification implementations.

| Retained GPU artifact | Input operation | Claims | Original bytes | Source proof SHA-256 |
| --- | --- | ---: | ---: | --- |
| Latest functional batch | 16 published-fixture signatures | 16 | 163,712 | `b78f48a6d940af4e4347eebc39640e9a77f074605768c700a69fdc353bddb182` |
| Historical parent batch | 16 retained real test signatures | 16 | 163,456 | `2fa0a27aad6242ff0a7756de81cbea5dba9b90e97ad9757abc4bb165ed3542d1` |
| Historical canonical incremental batch | Parent plus one late signature; retain 15 old claims and drop one | 16 | 169,224 | `fc27e723f6c4aeb20a50e0e463137af9b99cd8b0c48d6c7bc7719d2c787e37bf` |

The latest batch was a standalone functional test. The historical parent was not itself included as the rejected same-sender wrapper. The incremental proof was actually included in our private execution block 51 with two senders and eight mode5 dependencies per transaction. These are three actual retained proofs, not replacement artifacts generated for this audit. The incremental service request reconstructed from public originals matches the original recorded input SHA-256 `0f8b882d437986167c8fc9a637865adffc7934c80ab71c7e12ffffefbbc8cf5d`.

## Constructed proof chains and results

For each original proof, the official tool first verifies every available original witness and the full exact aggregate statement. It then uses the original verified GPU artifact as the only child to produce 16 single-claim projections. Each projection verifies its single expected key/message pair and rejects changed key/message statements. Finally, the official tool merges those 16 children into a new complete aggregate and verifies the original full claim set again.

```mermaid
flowchart LR
    S[Original public signatures] --> D[Official direct signature verification]
    G[Actual retained GPU proof plus exact claims] --> V[Official aggregate verification]
    V --> P[16 official single-claim projections]
    P --> C[Verify every original claim and its negative controls]
    P --> R[Official recursive merge]
    R --> F[Verify exact original full claim set]
```

The delivered DAG contains 55 proof nodes: three original GPU roots, 48 projections, three recombined roots and the retained parent attached to the incremental request. All proof nodes and original raw witnesses were verified again in fresh processes on Linux x86_64 and the local Mac ARM64. The sealed bundle's verifier needs no GPU, producer, node or network access. [CLAIMS.md](CLAIMS.md) gives the per-claim signature/projection fingerprints; full values and proof bytes are in the bundle.

| Check | Executed result |
| --- | --- |
| Distinct original signature byte strings, including the separate inline witness | 34 valid |
| Exact single-claim projections | 48 valid |
| Recorded per-claim/global official negative controls | 591 rejected as expected |
| Official low-level bad-witness batches | 48 `ProvingFailed`, with healthy positive batches before and after |
| Actual unchanged CUDA service input/cache controls | 19 refusals; positive outputs before/after verified officially |
| Current structural, custody, readiness and hash-role regressions | 18 passed normally and under Python `-O`; no skips |
| Final sealed-bundle verification | Linux x86_64 and macOS ARM64 passed |

The 591 controls include three signature-byte mutations per selected witness, exact-statement key/message changes, missing/extra claims, wrong signature-family placement, damaged deferred/VM/tail proof bytes, invalid raw aggregation, valid-child-plus-invalid-duplicate inputs and uncovered projections. Only the official cryptographic rejection type counts as a negative pass; timeouts and unrelated failures propagate.

The 48 lower-level tests change the final authentication-path byte of one signature at a time in otherwise healthy 16-witness batches. The driver confirms the raw signature is invalid, then still passes it to official low-level aggregation. It requires `ProvingFailed`, rather than a host length/shape rejection, and proves the same healthy full batch before and after. This exercises guest execution refusal beyond our worker's preprocessing.

The CUDA API checks first prime the result cache with a healthy 16-signature batch that confirms two GPU trees. Sixteen corrupted witnesses, a changed key, a changed message and a bad duplicate alongside the valid child are refused. The final healthy request returns the same officially verified cached proof, with zero new GPU trees. HTTP 503 is only producer-input evidence; the official signature/guest checks establish the cryptographic negatives. The temporary loopback service was shut down and the GPU returned to idle.

The independent official stable CPU prover recreated byte-identical proofs for both raw batches. Its raw reconstruction of the incremental statement verifies too, but differs from the original recursive-child proof, as expected for a different aggregation operation. Both statements are exact and valid.

## Transaction and header association

The original incremental proof covers exactly the 16 dependency declarations reconstructed from both retained transaction wires, including resolution of the first transaction's zero-message declaration to its actual signing hash. The private Frame identities match the original receipts and block transaction list. Official Rust Keccak and the existing independent Python decoder agree with the original header:

- Private execution block: `0x8528b13264daea6532915adaf406ed4ae641fda6f47240c229f47f40563d51b2`, height 51.
- Dependency-proof Keccak-256: `1b5dad3518ad56da19a4a9dbad7ab2c67d31e01a3c8845fb14d3f1dd710c62cb`.
- Exact dependency-set digest: `735aad4abef5ab9afad364c6f3cfd497dedaef54acd0023d1a399caa8192a21f`.

The second transaction also carries an inline PROOF signature. Its actual embedded bytes and signing hash verify with the official signature tool, but its claim is **outside** the 16-claim GPU aggregate. This witness must not be counted as aggregate coverage. The existing node's inline authorization remains a separate required validation step. The audit covers current EL leanSPHINCS artifacts; it does not claim GPU aggregation of CL XMSS signatures or a reserved leanSTARK dependency scheme or general on-chain leanPCS verification.

This association uses historical canonical evidence and the existing independent Python private-Frame decoder. It is not a fresh live-devnet execution or public-client interoperability claim. The current devnet, its CPU route and its advanced signing histories were left untouched.

## Limits of the security conclusion

These executions establish that all observed original signatures and proofs are valid and that the enumerated invalid witnesses/statements are rejected. They do not prove a universal theorem for every possible adversarial signature or prover.

The desired computational security argument needs correct guest signature checks, complete coverage of each output claim, valid recursive composition, the fixed expected statement/VK, hash assumptions, signature unforgeability and the proof system's relevant knowledge/extraction guarantees. Merely saying that some signature exists is insufficient as an authorization argument: extraction/knowledge and the actual verification program matter.

The pinned upstream formal limitations explicitly leave assumptions about the random permutation and recursive composition, cover classical adversaries, and do not prove Rust equality to the formal specification. They also distinguish an extracted valid execution from the committed one. No full Lean run, quantum-security theorem, universal forgery impossibility, T4 hardware test or production-readiness qualification is inferred from these tests.

DAG hashes record reproducible input/output custody. The public proof does not certify which GPU ran, which particular raw signature byte string was used, or unique historical provenance. If proof-only authentication of a specific signature byte string is required, a signature commitment must be constrained into the public statement, with a corresponding circuit/VK/protocol decision or separate proof. Adding an unverified metadata hash beside the present proof is insufficient. The present audit instead preserves the exact public bytes, pins their hashes and verifies them directly with official tools, without altering the existing protocol.

## Corrections and reproducibility

The earlier PR200 report compared a service SHA-256 digest to an Ethereum header Keccak-256 commitment, then incorrectly described the mismatch as different proof bytes. Re-downloading slot 282 from Dora confirms identical proof bytes. The report and receipt were corrected on PR200 in commit `7408e7c1`; expected roots and runtime code are unchanged. The two hash roles now have explicit names and regressions.

Two new API-harness attempts stopped before successful completion: one expected the wrong refusal text, another connected before service startup completed. Their logs remain in the evidence. The final harness requires pinned readiness and the deployed refusal schema; the full final input/control run passed. No failed proof or unavailable service was counted as a cryptographic pass. A first delivery seal also included a generated Python bytecode cache; read-only verification correctly rejected its changing digest. Only this non-authoritative cache was removed, bytecode generation was disabled, and unexpected-file rejection was added. Final sealed-bundle verification passed on both architectures, and altered-proof/unexpected-file bundle controls were rejected. Original proof/signature/root bytes were unchanged.

[RECEIPT.json](RECEIPT.json) anchors the public bundle, original proof digests, tool/library provenance and actual result files. The committed [tools and public test corpus](../../../tools/pq8288-audit/README.md) reproduce the audit; generated proof chains and the two official platform wheels are in the delivered bundle. No private key, token, database or snapshot is included.

Official references: [aggregate statement and coverage](https://github.com/leanEthereum/leanVM/blob/9d84a9bf3f07f812c6ad7b7126787defa8db61f4/crates/aggregation/src/lib.rs), [full proof verification including deferred evaluation](https://github.com/leanEthereum/leanVM/blob/9d84a9bf3f07f812c6ad7b7126787defa8db61f4/crates/aggregation/src/proof.rs), [official Python API](https://github.com/leanEthereum/leanVM/blob/9d84a9bf3f07f812c6ad7b7126787defa8db61f4/bindings/python/README.md), [formal limitations](https://github.com/leanEthereum/leanVM/blob/9d84a9bf3f07f812c6ad7b7126787defa8db61f4/formal/LIMITATIONS.md), [EIP-8288](https://eips.ethereum.org/EIPS/eip-8288).
