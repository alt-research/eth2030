# Latest PQ genesis / EIP-8288 composition status

The user prioritizes a fresh latest-PQ genesis. Migration compatibility is no
longer a prerequisite. The delivery remains native composed 8288/PQC execution,
not merely ordinary PQ empty-block finality.

## Source authority

Rechecked 6 December 2026: consensus-specs pq fe2a31bd; PROOF PR12714 75fa26cc
(now merged); EIP-8288 PR12787 87000095; Engine PR1028 d2a7534c; EIP-8437
PR12784 acf1d0bd. Published EIP-8288 still describes the older dependency-frame
model. The selected candidate uses leanSPHINCS PROOF-frame stripping instead.
Neither authority permits leanXMSS claims to replace EL leanSPHINCS claims.

## Concrete remaining composition decision

Merged PROOF defines the RPC/receipt identifying hash over a signature hash and
ordered witness digests. The 8288 candidate removes those witnesses from stripped
transactions; the aggregate establishes claims, not the removed witness bytes
or their digests. Its PR description proposes a stable hash shared by complete
and stripped forms, but its normative file does not supply that algorithm.
Starting at genesis removes migration concerns; it does not define this hash.

A private devnet could explicitly select the existing canonical signature hash
as its stable RPC/receipt identity from genesis, while the transaction trie
continues to commit to the exact included encoding. This would be a documented
private composition choice, not a claim of unchanged merged-PROOF compliance.
The alternative is preserving the merged witness-bound identity, carrying all
proof frames inline, and limiting aggregation to verified experimental evidence
until the upstream identity rule is specified. The latter is not full stripping.
The user selected the private signature-hash identity explicitly on 6 December.
The branch now implements that rule only under `pq8288-87000095-sighash-v1`,
requires latest mode-3 PROOF at genesis and persists the distinct selection.
Previously executed databases reject profile reinterpretation in both directions.

## Current work

PR186 remains unchanged at b4c68069 and awaits required review; the user will
notify when it is complete. This branch contains all its source. CL integrated
Heze core/oracles, metadata, network contexts and both activation controls are
preserved separately; initial metadata/HTTP and two SDK activation controls pass.
The native Docker VM has been restarted to prepare actual genesis acceptance.
The isolated existing 8288 module is not relabeled as native-node support.

## Codec and authority checkpoint

Independent Python/RLP/Keccak vectors match complete and stripped encodings,
canonical-message resolution, old witness-bound IDs, new private IDs and exact
dependency commitments. Native codec roundtrips retain the included trie bytes,
pricing and unavailable-witness markers. Stripping rejects READ/COMMIT/custom
verifiers, insufficient gas, bad lengths and zero keys; bounded list preflight
rejects excessive stripped-pair arity before typed allocation. No existing vector
or root is changed. Cross-profile pool/execution guards preserve identity.

All core/types, core/config, core/execution and txpool tests pass, and the entire
main Go module builds. This is a codec/config checkpoint, not completed native
aggregate execution, worker isolation, CL proof carriage or composed finality.

## Real disposable-worker checkpoint

The native helper builds directly from the pinned leanVM 0.19.2 module. Each
bounded public-input job gets a disposable OS process; cancellation and Close
kill and join actual work, and a fixed admission budget has no waiting queue.
The runner copies and verifies the executable against its supplied build hash.
Crashes, malformed/oversized responses, wrong revisions and local backend errors
remain unavailable, never a cryptographic rejection. The pinned Rust SDK's two
specific malformed-proof/exact-claim rejection messages are distinguished from
panic, guest-build and unknown failures.

Race-enabled transport tests pass. A real source-built helper proves two fresh
leanSPHINCS signatures, verifies against a separate native consumer, rejects wrong
messages, subsets and version prefixes, recursively discards a claim and rejects
its subsequent use. The native test passes in 5.87 seconds (154,768-byte initial
proof, 184,028-byte recursive proof). These are actual proof bytes, not the unit
transport fixtures. Node/Engine/CL integration remains unfinished.

## Header and proof-availability checkpoint

New optional paired header commitments match independently generated Python
RLP/Keccak vectors. The exact proof bytes stay outside the RLP block body and
are held as an owned availability record. An explicit empty proof differs from
an unavailable/pruned proof. Copies and actual genesis state allocation preserve
that availability; old headers/genesis remain unchanged. Partial commitments,
8504/8288 mixed commitments and oversized proof attachments are rejected.

The parent also checks the exact requested proving statement and re-verifies
returned proof bytes, rather than trusting worker-returned claims. Race-enabled
types/config/worker tests and repeated actual process proving/pruning pass.
Engine storage/retrieval, native building/import and CL SSZ are still in progress.

## Native execution and final-selection aggregation checkpoint

Block verification derives exact dependencies from validated stripped frames
before deriving commitments. It distinguishes unavailable retained proof data
from completed invalidity. Its opaque evidence authorizes only the designated
protocol verifier's exact message/key pairs and matching block commitments.
StateProcessor checks the proof before pre-execution state changes. EVM execution
requires that evidence for every stripped frame, retains verifier entry/access
semantics and charges the full proof-frame execution limit.

Real SDK/worker acceptance now executes the actual HASCLAIM wallet and contract
SSTORE for complete and aggregate-stripped forms. Both have identical private
transaction IDs, gas and state roots; stripped execution without verified
matching evidence fails without state leakage. The production aggregation helper
operates on the final selected complete transaction set, preserves the original
pooled witnesses and sidecars, and leaves excess local proving work inline.
Builders integrate it after ordinary complete-proof execution and derive the
new trie root and paired commitments. Optional prover failure can retain complete
inline witnesses; aggregate-only input cannot take that fallback.

All affected types/config/worker/VM/execution/builder/pool suites pass; focused
race and real-process crypto/execution controls pass, and the main module builds.
This does not yet establish Engine transport, durable proof retrieval or native
CL/EL/VC composed finality. Those remain the next mandatory gates.

## Engine wire and retained-proof storage components

The selected Engine candidate d2a7534c defines four-parameter newPayloadV7,
getPayloadV8 and payload-body V3 proof retrieval. The older one-object SSZ V7
surface is preserved separately. The private composition keeps the Amsterdam
forkchoice surface; its Hogota gas/PROOF prerequisites do not jointly activate
FOCIL. Historical submission/retrieval methods reject private timestamps.
Strict DATA/QUANTITY, missing/null/empty proof, proof-size and body-range gates
pass alongside all existing Engine/payload/convert tests. Body V3 distinguishes
null historical/pruned proof data from an available empty `0x` proof; older body
method schemas remain unchanged.

New independent proof-record accessors persist a versioned empty/nonempty value
outside body RLP, accept publication batches, verify the header commitment on
read and distinguish local corruption from proof invalidity. Full rawdb race
tests pass, including actual disk close/reopen, unpublished batches, byte
ownership, corruption, oversize and injected write failure. The complete main
module builds. These components are not yet wired through node/chain publication,
proof retrieval, worker startup or CL transport; no paired finality is claimed.

## Native durable-node / Engine composition checkpoint

The private node requires an explicitly SHA-256-pinned real helper before chain
history replay. Its genesis JSON loader now retains the explicit profile. The
worker is connected to the chain processor and production builder, with owned
shutdown/cancellation. Validated publication stores proof bytes in the same
batch as the header/body/receipts/validation marker. Proof retrieval retains
empty-versus-missing semantics and detects local storage corruption; ancient
body reads reattach the separately retained proof record.

Engine reconstruction validates frame conditions before deriving both header
commitments and checking blockHash. Payload output retains proof bytes, older
methods reject private timestamps and local SDK failure returns SYNCING. The
standalone Engine builders/processors also accept the immutable worker explicitly.

The real source-built SDK integration passes across two durable nodes through
actual transaction/Engine HTTP handlers: complete PQ admission, final-selection
stripping, getPayloadV8/newPayloadV7, private stable identity, HASCLAIM execution,
malformed proof rejection, local verifier shutdown, canonical adoption, body-V3
hash/range retrieval and both disk restarts. The 148,728-byte real aggregate,
receipts, application storage and execution roots survive. Missing/oversized proof,
wrong block hash and forbidden historical method controls pass. This harness
has no CL or VC and does not establish composed network finality.

All native nested-module packages pass (integration 57.249 seconds). The full
main module builds, node/Engine/CLI suites pass, and full chain/rawdb/worker race
suites pass, including atomic publication failure tests. CL private SSZ/Engine,
peer proof fetching and actual CL/EL/VC process acceptance remain mandatory.

## Native encrypted peer proof synchronization

EIP-8408 was rechecked at published 13cf5884 and EIP-8512 at published deb6de1d;
the normative texts match the archived candidates used here. Both are now pinned
beside the private vectors. Only explicitly configured private genesis nodes
advertise the additional eth/73 and eth/74 capabilities. Older capability lists,
wire forms and implementations remain available.

Indexed-cell requests validate bounded canonical mask tables before lookup and
preserve indexed response form, including the empty response and reindexing
truncated replies. The scheduler continues to emit shared requests, as EIP-8408
permits; an indexed response cannot satisfy a shared/unsolicited request. Real
KZG cells and proofs retain the requested transaction/index order.

Proof exchange implements the assigned 0x16/0x17 packets with 32-request limits,
per-peer serving quotas, the 2 MiB soft prefix limit and size checks before
hashing. Replies bind to peer/request/header, distinguish unavailable data from
an available empty proof, reject replay/overlong/tampered replies atomically and
leave local disk errors as unavailable. The block fetcher obtains the separate
proof before handing a candidate to execution.

The actual source-built SDK integration now starts a third fresh durable node,
negotiates eth/74 over real encrypted RLPx TCP, fetches the finalized block's
header/body/proof separately and executes it with its native worker to the same
state, nonce, storage and receipt identity. Full eth race tests (including real
indexed KZG serving) and backend race tests pass. The whole main module builds.
This is an EL protocol/processor acceptance, not CL/VC process finality.

## Full EL qualification at 0c156f51

The entire main Go module completed: 24,897 named tests passed across 230 tested
packages; 21 packages have no tests. Its 124 inherited optional/environmental
skips remain unchanged; no new skip or ignore was added. All five native nested
module packages also completed with race detection and leanVM enabled: 170 named
tests passed, zero failed and zero skipped. The source-built worker and encrypted
three-node peer catch-up ran inside that native acceptance. Hosted exact-head CI
and CL/VC process finality are still required; these counts do not replace them.

## Remaining latest-PQ request admission gap

The fe2a31bd PQ branch's new request families 0x07/0x08/0x09 are validator
preregistration, builder preregistration and voluntary exit, not three new
deposit formats. Existing deposit/withdrawal/consolidation requests retain their
wire sizes and use zero-prefixed XMSS public keys. CL already decodes/applies all
ten families, but EL does not yet supply the three new signed-request contracts.
The completed EIP-8483 legacy BLS-to-PQ PoP contracts remain preserved; they are
not substitutes for post-PQ preregistration/exit ownership checks. This is a
release gap for full PQC acceptance even when genesis starts directly at PQ.

## Genuine XMSS ownership worker

Local helper protocol 2 adds exact 2,404-byte XMSS verification through the
pinned leanVM 0.19.2 public C ABI. Completed verification rejection (status 1)
remains distinct from panic (status 2), unknown status and local process failure;
only the former can reject ownership. Network profile/proof versions are
unchanged. Protocol 1 helpers are rejected rather than silently lacking the new
operation. Native acceptance signed one fresh random key at unused leaf 5 and
verified it across an actual disposable process. Different key/message,
corruption and length controls reject; shutdown remains local unavailability.
Worker race tests, native/default helper tests and the native helper build pass.
EVM admission, request contracts and CL/process acceptance remain outstanding.

## Native latest-PQ request admission

The optional genesis `pq8288.requests = "pq-fe2a31bd-xmss-v1"` subprofile now
allocates and validates three exact compiler-frozen EVM request runtimes. Their
private addresses, calldata ABI, chain/role/record ownership domain, bounded
queues, fee targets and XMSS precompile assignment are documented in
`pkg/core/pqrequests/contracts/README.md`; none is presented as a published
upstream deployment. This profile emits fe2a31bd types 0x07/0x08/0x09 with exact
96/64/32-byte records and 64/4/16 per-payload caps, and stops producing legacy
registration lists. Historical EIP-8483 implementations/configurations remain.

Actual random-key SDK signatures at distinct unused leaves pass the production
disposable verifier and real EVM admission. Wrong chain/key, signature,
credentials and VRF root, cross-role statements, fee and input-width controls
reject without state leakage. Independent Geth EVM execution matches admission
and drain state. Queue fee/inhibitor/capacity, required code and atomic withdrawal
rollback controls pass. Local SDK failure survives caught nested calls and RPC
precompile-map rebinding; transaction state, fees, nonce and both gas budgets are
restored. Native building aborts on that local failure rather than dropping work.

The new native Engine HTTP campaign executes all three requests as sender frames
in one PQ wallet transaction, builds a real aggregate (149,816 bytes in the
observed run), checks exact requests, imports/adopts it on two durable nodes,
restarts both and executes an encrypted eth/74 download on a third fresh node.
All node state/receipt/proof comparisons pass. Affected core/node race suites,
the full main-module build and frozen-runtime regeneration pass. Full current
source qualification and independent CL/VC process finality remain release gates;
the earlier 0c156f51 full-suite counts are not relabelled as this source.

## Fresh process bootstrap tools

`pq-genesis-keys` now generates fresh ERC-8517 validator accounts, encrypted
ERC-8519 keystores and genuine SDK range-VRF roots/31-sibling slot-zero records.
It writes no seed plaintext, never signs consensus messages and refuses reused
output directories. Its native race tests independently decrypt/rederive SDK
identities and VRF artifacts and match the published derivation vector.
`pq-devnet-genesis` prepares actual private EL genesis/public CL input and a
genuinely signed PQ wallet transaction carrying the three request families;
its disposable request keys are separate from all consensus accounts. Native
race acceptance loads the advertised genesis into a real node and executes the
transaction, checking storage and exact request records. These commands prepare
the independent-process campaign; they do not yet claim its finality outcome.

At source 88a184d9 the complete main module passes 24,911 named tests across 231
tested packages, with the same 124 inherited skips and 21 no-test packages. All
five then-existing native packages pass 203 named tests with race detection and
zero skips/failures. Native vet and disabled-backend suites pass. The two new
bootstrap command packages separately pass their genuine native race tests;
final combined-source qualification remains required after campaign fixes.

## Live production-coordinator correction

The independent CL/EL/VC campaign produced and propagated a real PQ block, then
stalled because the native execution-sync coordinator demanded a Bogotá list
verdict for every Hogota-timestamp payload. The private profile already selects
Amsterdam FCU V4 without a CL inclusion-list parameter; its Hogota gas/PROOF
prerequisite does not select FOCIL. `applyExecutionTarget` now matches that
explicit Engine selection. A new real node/chain/coordinator regression failed
with the observed unresolved-view error before the fix and passes afterwards.
It uses an empty block and a readiness-only process fixture that rejects all
crypto operations; it makes no claim of signature/proof acceptance. Genuine SDK
acceptance remains in the native suites and live processes. The original
deferred Bogotá wire/restart test also passes with race detection, including
its mandatory unresolved-list rejection. The native EL binary builds locally.
Live recovery and final combined-source qualification are still being measured.

The live nodes recover with their original datadirs and reach matching
non-optimistic finality. Submitting the real PQ wallet transaction then exposed
a second interoperability defect: the new private V7 positional-request handler
used Go's generic `[][]byte` JSON decoder (base64), while Engine Prague and the
provisional V7 contract require hexadecimal DATA. A canonical three-family wire
regression fails before the repair. The handler now reuses the existing strict
`parseExecutionRequests`; malformed, duplicate, unordered, null and empty-data
controls pass. The genuine two-node/restart/encrypted-peer campaign also passes
with hexadecimal requests, correcting its earlier Go-to-Go test encoding.
Live transaction inclusion and CL request application are still being measured.

The live signed transaction is accepted by both ELs after the DATA repair, but
late-slot ePBS proposals can be reorganized away. Canonical rollback restored
the sender nonce without restoring its full public-pool witness. A real signed
inline-PROOF node regression reproduces this loss. Private canonical reorgs now
recover locally admitted complete Frame inputs from the existing transaction
journal, bind/check their private IDs and run normal current-head admission.
They never fabricate a stripped witness or change block validity. Lookup streams
past oversized unrelated lines, bounds records/results and ignores remote/non-Frame
entries; its codec and race controls pass. The node reorg regression now retains
the exact original bytes and ID. Historical mode-3 RPC/P2P/reorg and deferred
Bogotá regressions still pass, and the complete main module builds. Live recovery
and final source-wide qualification remain outstanding.

The live reorg recovery is now observed twice, preserving the complete submitted
transaction without re-signing. Both ELs subsequently select the same successful
transaction in canonical block 208 (`0xe4b33c2a42d8e21d07ffc421ba8285299be4d1853fd90e48a67a4500dd8e134c`),
with nonce 1 and application slot zero equal to 7. Both CLs store the exact
validator and builder preregistration bindings. Minimal-preset expiry is correctly
8 epochs (mainnet 8,192), matching the pinned reference presets. Common finalized
EL height 241 and CL epoch 49 advance beyond that transaction's block. These are
observations from the gossipsub phase, not completion of the remaining transports.

Block RPC formatting also omitted the two new commitments even though the actual
RLP header contained them. A failing independent-vector regression identifies the
omission. Hash-only/full-transaction block responses and header notifications now
expose `dependencyProofHash` and `blockDepsHash`; older header JSON/hashes remain
unchanged. RPC race suites and genuine node/Engine/restart/peer tests pass with
the new public header checks. Final source-wide CI and process-restart/transport
qualification remain required.


## Independent aggregate verification and transport restart

The current EL source 89886250 includes upstream master 9b9b612f, which contains
merged PR186. Its full main module passes 24,916 named tests, 231 tested packages,
124 inherited skips and 21 no-test packages. All seven nested native packages
pass 207 named tests with race detection and zero skips/failures. Earlier source
qualification remains recorded above rather than being relabelled.

Two independent CL/EL/VC pairs run from 128 fresh encrypted consensus accounts
with source CL0395116e and EL89886250. They use strict current-profile verification
without an unbound-leaf flag. Public Engine body retrieval returns the identical
149,816-byte nonempty aggregate and actual stripped transaction on both ELs.
Independent Python RLP/Keccak reconstruction matches the transaction ID, exact
sorted claims, dependency commitments and 25-field block hash. The actual pinned
SDK verifies those exact claims; corrupted proof and changed-claim controls reject.
Both nodes retain successful block-208 receipts, nonce 1 and application slot 7.

Gossipsub reaches common finalized epoch 64. A clean restart of all six processes
preserves original datadirs and complete latest signing histories, changes the
CL/VC transport to waggle and produces new common finalized epoch 70. The same
proof/receipts remain retrievable and independently verifiable. The receipt helper
checks actual process argv and requires post-restart finalized epochs; retained
pre-restart finality alone does not qualify a transport. Announce-pull acceptance,
remaining current-source CL matrix and hosted exact-head CI are still pending.

Announce-pull subsequently passes the same genuine SDK proof/negative controls
after another full six-process clean restart, with fresh common finalized epoch
74. Both CLs retain finalized blocks demonstrating two committees (slot 96,
bits 0x03), one (slot 160, 0x01), and four (slot 224, 0x0f), with identical roots.
`PROCESS-ACCEPTANCE.json` records public source/build/genesis/checkpoint/header,
receipt and request-application observations, including the limitations of the
single-transaction/unknown-exit campaign. The measured public minimal config and
read-only verifier/restart procedure are checked in under
`pkg/devnet/pq8288-genesis`. The Python immutable-vector/restart controls pass in
ordinary and optimized modes. Current-source CL matrix and hosted exact-head CI
remain outstanding; this network result does not relabel those pending gates.


## Hosted cold-prover deadline correction

PR188's first Linux amd64 and arm64 SDK jobs retain complete JSON artifacts.
The new three-request native campaign reaches actual proving, then exceeds the
fixed eight-second Engine construction/request budget on cold two-core runners.
It does not fail a cryptographic or root comparison. The node now exposes a
bounded local `--engine.timeout` (zero retains eight seconds, maximum two minutes)
and forwards it consistently through actual backend construction, payload waiting
and HTTP request handling. The ordinary default remains eight seconds. New
configuration/CLI/adapter and real short-deadline wait regressions cover the
bounds; original cancellation/replacement/close controls remain intact.
The genuine native campaign explicitly selects sixty seconds and a bounded
seventy-five-second HTTP client budget, retaining every aggregate, request,
state/receipt, restart and encrypted-peer assertion. This changes no consensus
clock, verifier or expected root. Fresh complete source qualification and hosted
Linux results remain required after this correction.


## Final local qualification after the budget repair

At unchanged executable sources through c2d70479 (plan-only descendant bdaa152b),
the complete default and complete race module each pass 24,919 named cases across
231 tested and 21 no-test packages. Both retain exactly the original 124 skipped
optional cases; no new skip or removed test is introduced. All seven genuine SDK
packages pass 207 race cases without skips/failures, including the full actual
request/aggregate/Engine/restart/encrypted-peer assertions with the explicit
bounded budget. Current native/default/CGO-disabled suites, vet/build/version
checks and the independent 12-case Geth baseline also pass.

Current A-E, native M1, PROOF, adoption and wallet qualification reports are
regenerated from those complete actual logs. All their required consumers pass
in both main modes and the real SDK module. Exact previous A reports are archived
under `evidence/hegota-a/history/pre-pq-genesis-9b9b612f`; historical source/run
identities remain unchanged. All 177 Hegota Python regressions pass in ordinary
and optimized mode. Every current source/report validator passes, including
runtime/helper/workflow hashes and all original acceptance guards.

The new EL binaries restore both original roughly 750-block histories and resume
the existing announce-pull CL/VC processes. Fresh common finality reaches epoch
118, and both retain the same finalized successful transaction, nonce/storage and
independently verified nonempty aggregate/negative controls. The public process
receipt appends this source-specific follow-up without relabelling earlier
transport captures. The updated genesis-first plan is
`docs/plans/pq-devnet-2026-12-04/GENESIS_8288_2026-12-06.md`.

CL's complete local release execution covers all 2,138 cases: 2,128 pass and the
ten Web3Signer cases initially fail because the test PATH omitted the installed
Java 25. All ten are rerun together from the original unchanged-code test binary
with correct JAVA_HOME/Cargo manifest environment and pass, with zero filtering
or ignores in that rerun. The complete initial log remains failed; it is not
relabeled as a single green run. Six original release ignores remain unchanged.
Current-head hosted CL/EL CI and ordinary review/merge are still required.


## Strict complete-package log admission

The repaired Linux amd64 job passes its genuine native/default/race/shared suites
and generates/verifies real two-claim aggregate/pruned artifacts. Its final
admission step exposes an outdated explicit package inventory, which did not
include the new worker and two fresh-genesis utilities. The inventory now names
each package and its mandatory actual test cases, plus genuine worker, ownership
and both native private-node campaigns. No arbitrary-package allowance replaces
the guard. A new regression rejects each missing package and substitution of an
unrelated passing case; existing skip/replay/unfinished/unknown-package controls
remain. Both complete Python modes pass 178 cases. A freshly compiled real SDK
lab generates/re-admits a real bundle, and the strict controller admits the actual
207 native plus eight shared race events. Public `LOG-ADMISSION.json` records
that result; synthetic controller unit records are never qualification evidence.

Only controller/report files change in this follow-up. All qualified Go source
hashes remain identical after the separately documented exact gofmt-only spacing
correction. That correction also passes all 719 execution race cases. Previous
full/default/race/native runs keep their actual source identities; no new root,
ignore, source-check bypass or historical promotion is introduced. Current-head
Linux CI and ordinary required review remain release gates.
