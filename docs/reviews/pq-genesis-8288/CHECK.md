# Latest PQ genesis / EIP-8288 composed devnet

User scope: launch directly at the latest protocol from genesis. Historical
startup and scheduled migration are not release prerequisites. Preserve their
implementation, existing tests and immutable expected roots.

- [x] Preserve the entire PR184/PR186 implementation at b4c68069 in this isolated branch; leave reviewed PR186 unchanged.
- [x] Recheck latest PQ fe2a31bd, merged PROOF 75fa26cc, 8288 candidate 87000095, aggregate networking acf1d0bd and Engine d2a7534c.
- [x] Identify that the existing two-node PQ control explicitly excludes 8288 and its isolated laboratory does not activate node consensus.
- [x] Select and freeze the explicit private genesis profile, stable signature-hash identity, and independent Python complete/stripped codec vectors.
- [ ] Wire exact leanSPHINCS dependency derivation and real protocol-version-1 leanVM verification/proving into the native client.
- [ ] Integrate optional stripping, native execution/authorization, block commitments, Engine carriage and durable proof retrieval.
- [ ] Wire CL latest-PQ genesis, proof SSZ carriage, publication/history/sync, real SDK consensus and protected validator keys.
- [ ] Run two native EL/CL/VC pairs to nonoptimistic common finality with actual PQ transactions, negative proof controls, restart and peer catch-up.
- [ ] Qualify all three CL aggregate transports and committee rotation, independent proof verification, affected full/race tests and builds.
- [ ] Submit English PRs, require all applicable checks at their actual heads, and merge normally without bypassing review.
