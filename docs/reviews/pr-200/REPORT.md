# Bounded admission for native EIP-8288 verification

Date: 2026-12-10 (Asia/Shanghai). Parent: PR199 at
`620df1b6723b0a81f258d8b970136a7de122f6ac`. Qualified runtime source:
`fd9f46b01b7d49fb6d0a3b4d8dc32262cc1ff80d`. Later commits contain documentation
and qualification receipts only.

## Failure and repair

One local native worker services dependency proofs, header binding, direct
leanSPHINCS and XMSS verification. Previously, another validation arriving while
that single slot was occupied immediately received `ErrBusy`/`ErrUnavailable`.
The Engine caller could therefore fail transiently and its CL could report
`el_offline`, although the proof and immutable verifier were both available.

`Runner.acquireJob` admits up to 16 **waiting** validations, separately from the
unchanged active-worker limit. All four verification actions wait for a released
slot; their original two-minute request deadline includes admission time, and a
shorter caller deadline still applies. Cancellation and shutdown release admission
and drain the tracked jobs. The runner registers jobs while holding its lifecycle
lock, so `Close` cannot race an untracked waiter. JSON encoding occurs after
admission, avoiding a large encoded request for every waiting caller.

Proof generation and readiness retain their existing fail-fast admission. Remote
proof generation retains its separate admission budget. Overflow, process/IPC
failure and cancellation remain availability failures. A genuinely invalid proof
remains `ErrRejected`; availability is never accepted as a successful negative
cryptographic test. This is a bounded contention repair, not a guarantee that an
arbitrarily overloaded or unavailable verifier remains online. Admission is not
promised to be strict FIFO.

## Protocol and existing implementations

The EIP-8288 rules still require exact dependency unions, header commitments and
local proof verification. The implementation changes admission only. It changes
no proof wire format, VK, profile, statement, transaction identity, root, gas
rule, consensus fixture or cryptographic verdict. Both original CPU HTTP v3 and
independent CPU/CUDA HTTP v4 producers remain available. Producer build metadata
does not authorize a proof: the genesis-bound, SHA-pinned local SDK022 verifier
still verifies the exact statement and header binding independently.

The additional workload `--run-id` selects a new evidence directory and stable
96-bit keyed-nonce domains for a new acceptance on an existing genesis. This
fits EIP-8250's uint256 nonce-key format; it changes only test inputs. The original
no-argument paths, keys, binding checks and signed wire layout are unchanged.
It prevents overwriting old image-bound evidence or reusing a consumed single-use
key after an EL upgrade. Reusing an ID resumes its inputs; fresh execution after
wallet state advances requires another ID. See the operator guide's retained
acceptance instructions.

Normative references are the read-only EIP-8288 dependency validation/Engine
requirements and EIP-8250 keyed-nonce encoding, together with the existing private
genesis/profile decisions inherited from PR199. This PR does not claim a new
upstream fork activation or complete conformance to an unrelated draft revision.

## Regression and source qualification

The initial contention/deadline regressions failed against the original runner
with immediate `ErrBusy`; the same assertions pass with this repair. Added tests
cover all four public verification methods, a full waiting queue plus overflow,
pre-cancellation, waiting deadlines without a new process, proving admission,
shutdown/drain and unchanged invalid-proof classification. A race run repeats
the verifier tests ten times. The genuine SDK test queues 16 validations behind
one slot using both one-shot and framed transports, including wrong-statement
rejections, and checks that no admission remains afterward.

| Execution | Result |
| --- | --- |
| Complete main module, default | 25,296 passing test/subtest events; 235 tested packages |
| Complete main module, race | 25,296 passing events; same package coverage |
| Full native SDK campaign, all ten required packages | 2,204 passing events |
| Complete nested PQ module, real SDK, race and `leanvm` tag | 233 passing events; eight packages; zero skips |
| Operator regressions, normal and optimized Python | 105 tests each |
| Source-evidence checker regressions, normal and optimized Python | 182 tests each |
| Vet, actual native/wrapper builds and versions | Passed |
| Locked native/upstream baseline | All 12 cases passed with the original expected roots |

No test was removed, disabled or given a changed expected root. The complete main
runs retain 120 pre-existing environment/optional test exclusions each and 21
packages with no test files; the native package campaign retains six existing
Kurtosis/diagnostic/live-endpoint exclusions. Their actual reasons are recorded,
including in `evidence/hegota-a/skipped-tests.json`; these counts are not presented
as newly executed tests. Real local devnet checks are recorded separately.

Complete default/race/PQ executions, all tracked package input hashes and actual
build/version receipts feed the existing `tools/hegota/requalify.py` workflow.
It verifies the original baseline, archives the previous qualification reports
byte for byte, regenerates source receipts and runs the A–E, M1, proof/adoption,
wallet and Python tamper gates. Those receipts establish their stated source
scope; older network evidence remains explicitly historical.

The first full-module attempt exposed missing Git metadata in an archive. Its
failure log was retained and the full suite rerun from an actual Git checkout.
Two checker attempts correctly failed because reference submodules were absent;
initializing the exact pinned read-only submodules fixed the environment without
changing reference hashes or checks. A new operator-test fixture initially
omitted its captures directory; the fixture setup was fixed and both complete
105-test runs passed. These failures are retained in the local evidence inventory.

## Real CPU/CUDA qualification

The complete native campaign uses the original CPU verifier
`89db8a95942c96df743eeac4e8b398915e0c06fb8cbd7094aa24058178a40bb0`.
An additional external HTTP v4 run uses the existing independent CUDA producer
`b2d689686d8a1fb9e5498d2cd62089118d81d5128377ec479d54642583dc2f3c`.
The actual Go consumer passed raw aggregation, exact pruning, late signatures,
wrapper verification, block/header binding, zero-message transaction resolution,
forged-result rejection and producer-outage/local-verification controls.

A fresh 16-signature request containing published-fixture keys/messages only
confirmed two GPU proof trees on the RTX 2080 Ti. The independently pinned CPU
worker accepted its exact 16-claim proof. Request plus local verification took
1,308.9 ms in this small functional check; this is not a GPU kernel benchmark,
throughput target or WAN latency qualification. The temporary loopback service
was stopped afterward. CUDA/compute_75 binaries were unchanged; no T4 hardware
execution is claimed.

## Owned local devnet

The retained nine-service network uses the same genesis, advanced signing
histories, independent fences and builder journal. All three new ARM Go shipping
binaries reproduce exactly from the qualified checkout and identify the frozen
source commit. Image
`sha256:0b2b1181576149e8e043686a3772cbe169dc218cb82b927f57d80ab812613ea5`
retains the original SDK worker and offline signer byte for byte. CL and Dora
images are unchanged. Both ELs retain the existing CPU v3 producer route.

A complete stopped snapshot (15,563 entries) was verified before the supported EL
upgrade. The first upgrade attempt correctly rejected a generated compose-file
permission mismatch (0600 versus 0644), with identical content. Regenerating through
the supported operator under `umask 077` preserved the original private mode and
passed the exact snapshot guard. No history, fence or database was edited or
restored. The old snapshot must not be restored after signing has resumed.

The same read-only real XMSS burst produced 29 availability errors in 48 requests
before the upgrade and zero errors in 48 requests afterward, with no wrong
verdicts in either run. Another 160 requests during the real workload all returned
their expected valid/invalid results. Both peers continue to use one local worker.

Fresh acceptance uses `verifier-fd9f46b0`: all 11 positive transaction combinations,
11 paired rejection controls, recursive service union/pruning and three multi-key
wrapper cases (four more transactions) passed. Genuine SDK proof/proposer checks,
independent headers/MPTs and paired canonical receipts/state passed. Dora's exact
proof, transaction and signed-envelope downloads match both peers for all 14 new
workload blocks. Slot 260 PTC authentication passed original SDK checks and changed
message/leaf/signature rejection controls, with eight of eight positions reporting
payload present. The old external builder bid/envelope and nonempty IL signatures
remain verifiable; a new self-build's empty bid is correctly rejected as an
external builder signature. Finality advanced from epoch 29 to 33 without changing any history. Its real
checkpoint advanced the builder journal from finalized slot 232 to 264, naturally
releasing the 16-candidate backpressure. External builder 0 was selected at slot
280, and then included a fresh mode1 transaction at slot 282. The new bid/envelope,
aggregate, proposer, exact statement and Dora downloads passed independent
verification, including changed-message/leaf/signature controls. No journal record
or signing history was deleted to manufacture capacity.

The extra transaction brings fresh execution to 16 transactions and Dora coverage
to 15 new workload blocks. Final paired capture at head 283 contains 278 canonical
CL headers, 274 EL headers and 40 identical receipts. All old canonical data is
unchanged. All three signer databases retain every old signed leaf and counter
reservation; all 17 fence/counter bindings remain unchanged and monotonic, with
total next-leaf high water advancing from 2,428 to 2,715. Across 231 five-second
paired health samples (462 peer observations), neither CL reported EL offline,
optimistic execution or syncing.

The CPU v3 service completed 18 proofs with zero failures. Its last output is
byte-identical to both the submitted mode1 wrapper proof and the canonical slot
282 proof downloaded again from Dora during the follow-up audit. The same bytes
have SHA-256 `1b258e49944b620db3de07b8c128ec7a1fb8e477e6f888c7de9fdc8035bbd2dc`
and Keccak-256 `25f13f3e27016f08b632d51f869edb423868162d275ee66dfe68c2795f4eba0d`.
The latter is the unchanged header `dependencyProofHash`.

Correction from the follow-up GPU proof-chain audit: the extra receipt-construction
check compared a SHA-256 service log with a Keccak-256 header commitment. The first
version of this report incorrectly explained that mismatch as different proofs.
The actual bytes are identical. The corrected receipt names both hash algorithms
and records the byte comparison. The failed script/log remain inventoried; no
product test, expected root or original native negative assertion changed.

After restart, all 249 old CL headers, 246 EL headers and 24 receipts were unchanged
on both peers. Final canonical, signer-history/fence, health and resumed-builder
observations are recorded in `RECEIPT.json`. Private campaign files, tokens,
validator seeds, databases and snapshots are excluded from repository evidence.

## Publication

Published as [PR200](https://github.com/alt-research/eth2030/pull/200), targeting
PR199’s branch. Hosted CI was not awaited and no merge was performed. The source
qualification generator was rerun after moving evidence into this numbered review
directory; original archived reports and all baseline roots remained unchanged. Runtime source remains the qualified frozen commit; subsequent report
and PR-number changes do not imply a different deployed binary.
