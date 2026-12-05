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

### Disposable native prover/verifier

- [x] Build a source-pinned real leanVM helper with a bounded single-job protocol.
- [x] Terminate and join actual native work on cancellation/close; bound concurrency, input and output.
- [x] Keep SDK panic/build/local failures separate from completed cryptographic rejection.
- [x] Pass race-enabled transport fault controls and actual source-built signature/prove/verify/prune/rejection acceptance.
- [ ] Integrate the worker into native building/import and validate full block commitments and retained proof availability.

- [x] Add paired private header commitments with independent immutable Python/RLP/Keccak vectors.
- [x] Keep proof bytes outside the RLP body, distinguish empty from unavailable, preserve owned proof availability through actual genesis allocation.
- [x] Check the worker's returned proving statement and re-verify its proof; repeat real process and race controls.

- [x] Derive exact block dependencies before commitments and verify opaque protocol-specific claim evidence.
- [x] Enforce proof availability/validity before StateProcessor mutations and require matching verified evidence for stripped EVM execution.
- [x] Execute a real SDK-authorized HASCLAIM wallet and contract write with equal inline/aggregate gas, ID and state root; reject absent evidence without state leakage.
- [x] Integrate production final-selection aggregation into builders, preserving complete pooled witnesses, sidecars and optional inline fallback.
- [ ] Wire the pinned worker through native node/chain lifecycle and qualify actual Engine/proof storage/CL/P2P composition.

- [x] Add the source-selected provisional Engine V7/V8/body-V3 wire surfaces without replacing historical SSZ V7 or body schemas.
- [x] Test fork/method intervals, strict parameter encoding, invalid/missing/oversized proof distinctions and exact empty/null availability.
- [x] Add versioned, commitment-checked proof records outside body RLP with batch and real disk/restart/error/corruption race coverage.
- [ ] Connect those components to actual node reconstruction/publication, retention/retrieval and the CL private payload schema.

- [x] Require the actual pinned worker before node startup/replay; retain explicit genesis JSON profile authority.
- [x] Publish retained proof with validated data atomically and reattach it on historical/ancient reads.
- [x] Carry built proof bytes through Engine and derive commitments before hash checks; local SDK failure is SYNCING.
- [x] Pass two real durable-node Engine HTTP aggregation/import/adoption/restart with the actual source-built SDK.
- [x] Pass full nested native packages, main-module build, node/Engine/CLI suites and chain/rawdb/worker race suites.
- [ ] Complete peer proof fetching and CL private SSZ/Engine integration, then qualify independent CL/VC processes.

### Proof availability during EL peer synchronization

- [ ] Read EIP-8408/8512 and preserve all older eth/72 transport behavior.
- [ ] Gate eth/73 indexed cells and eth/74 proof exchange on the explicit private node profile.
- [ ] Validate bounded canonical indexed tables before serving, preserve shared-form scheduling.
- [ ] Correlate proof replies to peer/request/header, distinguish unavailable entries and validate every commitment before delivery.
- [ ] Fetch retained proofs before execution and test actual peer catch-up with the native verifier.

- [x] Implement private-gated eth/73 indexed-cell serving and eth/74 proof exchange while retaining old capabilities.
- [x] Pass full eth/backend race suites, including bounded canonical tables, real KZG order, unavailable/empty/prefix/replay/tamper controls.
- [x] Execute a separately downloaded real aggregate on a third fresh durable node over actual encrypted RLPx eth/74.
- [ ] Complete the CL/EL/VC process campaign and exact-head full qualification before opening the composed PRs.
