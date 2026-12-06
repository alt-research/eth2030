# PQ historical proof synchronization status

EL cold sync passed on native Linux ARM64 with the real pinned worker: all three peers retain 144 successful receipts and finalized wallet nonces of 48, and reached common nonoptimistic finalized epoch 307. All 201 independent transaction trie checks match the original roots. Original observer databases and all signer keys/histories remain retained. The worker digest is unchanged.

Both new defects are reproduced by tests against the original implementation: serving-quota exhaustion and separate proof loss/undercounting in execution staging. Pacing and a jointly bounded internal cache record correct them without changing block RLP, proof verification, expected roots, serving quotas or network timeouts.

The complete default and uncached race suites each passed 24,930 named cases across 252 completed packages; the same 124 optional exclusions remain. All 210 genuine SDK cases in seven packages and 178 Python checks in both normal/optimized modes passed. Builds, vet, checker gates and the unchanged independent 12-case root/log/gas baseline passed. Twelve original reports are retained byte-for-byte under `evidence/hegota-a/history/pre-proof-sync-fd6f2a7b` before source-bound replacements were generated from actual logs.

CL historical backfill is not accepted by this EL report: its existing explicit `UnsupportedPq` guard was reproduced after checkpoint startup and is being corrected separately. Current chain-head convergence does not imply archive reconstruction. Lighthouse PR32 flow-control CI and this EL PR190's final CI/review remain delivery gates.

The latest merged EIP comparison and separate-profile development plan are in `PLAN.md`; historical reports keep their original reference pins and are not silently rewritten.
