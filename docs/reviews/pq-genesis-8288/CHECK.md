# Latest PQ genesis / EIP-8288 composed devnet

User scope: launch directly at the latest protocol from genesis. Historical
startup and scheduled migration are not release prerequisites. Preserve their
implementation, existing tests and immutable expected roots.

- [x] Preserve the entire PR184/PR186 implementation at b4c68069 in this isolated branch; leave reviewed PR186 unchanged.
- [x] Recheck latest PQ fe2a31bd, merged PROOF 75fa26cc, 8288 candidate 87000095, aggregate networking acf1d0bd and Engine d2a7534c.
- [x] Identify that the existing two-node PQ control explicitly excludes 8288 and its isolated laboratory does not activate node consensus.
- [x] Select and freeze the explicit private genesis profile, stable signature-hash identity, and independent Python complete/stripped codec vectors.
- [x] Wire exact leanSPHINCS dependency derivation and real protocol-version-1 leanVM verification/proving into the native client.
- [x] Integrate optional stripping, native execution/authorization, block commitments, Engine carriage and durable proof retrieval.
- [x] Wire CL latest-PQ genesis, proof SSZ carriage, publication/history/sync, real SDK consensus and protected validator keys.
- [x] Run two native EL/CL/VC pairs to nonoptimistic common finality with actual PQ transactions, negative proof controls and restart; qualify fresh third-EL proof import over encrypted RLPx in the native integration campaign.
- [x] Qualify all three CL aggregate transports and committee rotation, independent proof verification, affected EL full/race tests and builds; track remaining CL matrix/hosted CI separately.
- [ ] Submit English PRs, require all applicable checks at their actual heads, and merge normally without bypassing review.

### Disposable native prover/verifier

- [x] Build a source-pinned real leanVM helper with a bounded single-job protocol.
- [x] Terminate and join actual native work on cancellation/close; bound concurrency, input and output.
- [x] Keep SDK panic/build/local failures separate from completed cryptographic rejection.
- [x] Pass race-enabled transport fault controls and actual source-built signature/prove/verify/prune/rejection acceptance.
- [x] Integrate the worker into native building/import and validate full block commitments and retained proof availability.

- [x] Add paired private header commitments with independent immutable Python/RLP/Keccak vectors.
- [x] Keep proof bytes outside the RLP body, distinguish empty from unavailable, preserve owned proof availability through actual genesis allocation.
- [x] Check the worker's returned proving statement and re-verify its proof; repeat real process and race controls.

- [x] Derive exact block dependencies before commitments and verify opaque protocol-specific claim evidence.
- [x] Enforce proof availability/validity before StateProcessor mutations and require matching verified evidence for stripped EVM execution.
- [x] Execute a real SDK-authorized HASCLAIM wallet and contract write with equal inline/aggregate gas, ID and state root; reject absent evidence without state leakage.
- [x] Integrate production final-selection aggregation into builders, preserving complete pooled witnesses, sidecars and optional inline fallback.
- [x] Wire the pinned worker through native node/chain lifecycle and qualify actual Engine/proof storage/CL/P2P composition.

- [x] Add the source-selected provisional Engine V7/V8/body-V3 wire surfaces without replacing historical SSZ V7 or body schemas.
- [x] Test fork/method intervals, strict parameter encoding, invalid/missing/oversized proof distinctions and exact empty/null availability.
- [x] Add versioned, commitment-checked proof records outside body RLP with batch and real disk/restart/error/corruption race coverage.
- [x] Connect those components to actual node reconstruction/publication, retention/retrieval and the CL private payload schema.

- [x] Require the actual pinned worker before node startup/replay; retain explicit genesis JSON profile authority.
- [x] Publish retained proof with validated data atomically and reattach it on historical/ancient reads.
- [x] Carry built proof bytes through Engine and derive commitments before hash checks; local SDK failure is SYNCING.
- [x] Pass two real durable-node Engine HTTP aggregation/import/adoption/restart with the actual source-built SDK.
- [x] Pass full nested native packages, main-module build, node/Engine/CLI suites and chain/rawdb/worker race suites.
- [x] Complete peer proof fetching and CL private SSZ/Engine integration, then qualify independent CL/VC processes.

### Proof availability during EL peer synchronization

- [x] Read EIP-8408/8512 and preserve all older eth/72 transport behavior.
- [x] Gate eth/73 indexed cells and eth/74 proof exchange on the explicit private node profile.
- [x] Validate bounded canonical indexed tables before serving, preserve shared-form scheduling.
- [x] Correlate proof replies to peer/request/header, distinguish unavailable entries and validate every commitment before delivery.
- [x] Fetch retained proofs before execution and test actual peer catch-up with the native verifier.

- [x] Implement private-gated eth/73 indexed-cell serving and eth/74 proof exchange while retaining old capabilities.
- [x] Pass full eth/backend race suites, including bounded canonical tables, real KZG order, unavailable/empty/prefix/replay/tamper controls.
- [x] Execute a separately downloaded real aggregate on a third fresh durable node over actual encrypted RLPx eth/74.
- [ ] Complete the CL/EL/VC process campaign and exact-head full qualification before opening the composed PRs.

### Latest PQ request-family completeness

The fe2a31bd PQ specification preserves existing deposit/withdrawal/consolidation
wire formats with zero-prefixed XMSS keys. Its new 0x07/0x08/0x09 families are
validator preregistration (pubkey/withdrawal credentials/VRF root), builder
preregistration (pubkey/withdrawal credentials) and voluntary exit (pubkey).
The system contracts must verify XMSS ownership before emitting those records.
Historical 0x05/0x06 registration lists remain in CL only for a pre-fork parent;
a PQ-from-genesis EL must not continue producing them.

- [x] Read the latest PQ/EIP-8205 request and signed-binding authorities and freeze any still-unspecified private ABI/domain choices explicitly.
- [x] Add genuine XMSS verification with fail-closed local verifier failure handling, bounded admission/queues and exact 0x07/0x08/0x09 encodings/caps.
- [x] Bind the new allocations/profile at genesis and disable legacy registration production for the private PQ profile while preserving historical implementations.
- [x] Qualify real signed requests through EL processing, CL application, replay/restart and independent negative controls.

- [x] Extend the pinned disposable helper to genuine XMSS verification, retaining completed rejection versus native panic/local unavailability.
- [x] Accept an actual nonzero-leaf SDK signature and reject different key/message, corrupted and incorrectly sized signatures; fail closed after worker shutdown.
- [x] Connect that verifier to private EVM admission and preserve local failure through caught nested calls before queue integration.
- [x] Match genuine admission and bounded FIFO drainage against independent Geth EVM state without changing historical oracle roots.
- [x] Execute all three signed requests within a real PQ wallet transaction, aggregate it, import/restart two durable nodes and download/execute it over encrypted eth/74 on a third fresh node.
- [ ] Require the new current-source full-module/native qualification and CL/VC finality before publication/merge.

### Fresh independent-process campaign

- [x] Generate never-signed ERC-8517 accounts and encrypted ERC-8519 keystores, genuine SDK range-VRF roots/slot-zero branches, and public genesis inputs without writing seed plaintext.
- [x] Start two independent current CL/EL/VC pairs with strict current-profile verification and durable signing history; record actual build/source/genesis receipts.
- [x] Require non-optimistic common finality, committee rotation, real aggregate transaction/request execution, restart and all three aggregate transports.

- [x] Reproduce the live production coordinator's unintended Bogotá list-view requirement with a failing empty-private-block regression; align it with the already-selected private FCU V4 contract and retain the original deferred-FOCIL regression.
- [x] Reproduce nonempty CL request DATA failing the private V7 handler's accidental base64 decoder; reuse the existing strict hexadecimal request decoder and require canonical wire encoding in the native Engine campaign.
- [x] Reproduce loss of a confirmed private transaction from the public pool after canonical rollback; recover exact complete witnesses from the existing local journal under bounded streaming and normal current-head admission.
- [x] Expose both private header commitments through hash-only/full-transaction block RPC and new-head formatting, checking the unchanged independent old/new header vectors and real node restart reads.

- [x] Pass independent actual gossipsub aggregate retrieval/SDK verification and full retained-directory restart into waggle, including fresh common finality and corrupted-proof/changed-claim controls.
- [x] Finish announce-pull fresh common finality and publish public process receipts without any signing secrets/history.
- [ ] Qualify remaining current CL suites and exact PR-head CI before normal merges.

- [x] Refresh source-bound A-E/PROOF/adoption/wallet/M1 evidence from actual current full/race/native executions after PR188 detects stale fingerprints; preserve all checker guards and archive the exact prior reports.
- [x] Qualify bounded explicit Engine request/build timeouts locally with full/default/race/native suites and actual retained-chain recovery; preserve the eight-second default and every crypto/cancellation/replacement/close assertion. Require hosted Linux acceptance separately.

- [x] Pass all 177 Hegota Python regressions in ordinary and optimized modes, all source/report validators, the 12-case independent baseline, current builds/vet and immutable runtime checks.
- [ ] Require PR188 and PR30 applicable checks at their current heads, required review and normal merges; preserve all original branch ancestry.

- [x] Extend the strict PQ log admission inventory with explicit mandatory worker/genesis/private-node tests; retain unknown-package, missing, skip/replay/incomplete-run rejection. Fresh full Python modes pass 178 cases and genuine SDK bundle/complete log readmission passes 215 actual native/shared events.
