# December9 live RPC, explorer and cloud source audit

The independent native8288 network retains the same genesis, SDK022, original
transaction wires and signing material. This audit found and repaired actual
RPC/operator/display defects. It does **not** close every remaining EIP8288
lifecycle gate or claim all hosted CI passed. Use the
[cloud source handoff](../../../operations/cloud-native-pq8288/README.md) for the
recommended fixed source tags and the complete script inventory.

## Observed defects and repaired behavior

| Surface | Before | Repaired behavior / regression |
|---|---|---|
| Read parameters | Invalid storage hex read slot0; short hashes/addresses were padded; a string full-transaction flag was ignored | Reject malformed inputs before lookup; retain valid quantity/padded storage keys and exact existing identities |
| `eth_getLogs` | `blockHash` was ignored and returned other blocks' logs; hash plus range was accepted | Exact header/hash lookup, including retained orphan selection; reject hash/range combination; scalar addresses, topic OR and null wildcards remain supported |
| `eth_feeHistory.reward` | Constant suggested priority fee, including empty blocks | Gas-weighted actual effective tips from retained transactions/receipts; empty-block zero rewards; unavailable history is an explicit error |
| JSON-RPC | Invalid envelope/version/ID accepted, notifications answered, some errors lost the caller's ID | Separate parse/request/parameter errors; preserve large IDs; HTTP204 for valid notifications; mixed batches keep valid siblings |
| Engine unknown payload | The real backend returned a plain error, mapped to internal error | Wrap the Engine sentinel; all advertised getPayloadV3–V8 unknown IDs return `-38001` |
| Dora PQC overview | Current native mode5 described using older private mode3 language | Distinguish native mode5 dependencies, inline PROOF and historical private formats |
| Dora historical PTC | Membership unavailable despite retained CL state | Bind the exact block/header/state/slot; retain duplicate committee seats, reject optimistic or mismatched data and preserve unavailable outcomes |
| Dora native slot overview | Default historical payment columns produced0% / Below quorum | Native payment data remains null/unindexed; link to observed same-slot PTC messages without inventing a settlement verdict; use the actual epoch preset |
| First Dora upgrade | Missing backup parent aborted replacement | Create the private parent; reject symlink/non-directory parents; complete retained-data backup before replacement |

The encoding/log rules follow [EIP1474](https://eips.ethereum.org/EIPS/eip-1474)
and [EIP234](https://eips.ethereum.org/EIPS/eip-234). Envelope/notification behavior
follows the [JSON-RPC2 specification](https://www.jsonrpc.org/specification).
Unknown payload uses the [Engine common error table](https://github.com/ethereum/execution-apis/blob/main/src/engine/common.md#errors).
Fee percentiles were cross-checked against geth1.17.10's actual gas-weighted
implementation. No expected transaction/header/state root was changed.

## Actual qualification

- Both ELs:191 cases each,382 requests before and after.360 replies stay exactly
  equal; changes are the advancing head, intentional validation/log/fee fixes and
  correct ID propagation. The16 account/storage proof replies remain identical
  and independently verify against historical header state roots.
- Engine:50 after-repair requests, including JWT rejection, capabilities,
  retained payload bodies, unknown IDs and the authenticated `eth` read surface.
  Additional paired controls cover filter create/read/poll/uninstall, exact
  one-block logs, weighted2-wei native tips, empty-block rewards, notifications,
  mixed batches, exact large IDs and ordinary positive `eth_call`.
- CL:38 initial requests cover both peers' spec/forks/genesis, head/block,
  exact historical state, validators/balances/finality and PTC.36 positive calls
  succeed; two intentionally missing headers return404.
- Every one of the18 nonempty canonical PQC inventory rows is independently
  checked, including original builder preregistration at217 previously outside
  the narrower17-block inventory. Fifteen aggregate blocks pass real SDK proof,
  changed-proof/statement and proposer controls; three inline blocks pass their
  actual original witness and changed-message/signature controls.
- The20 transaction identities, dependencies, proof commitments, signatures and
  requests match both EL/CL peers. All71 original public downloads remain exact
  after replacement. All18 historical PTC pages recover the exact8-seat committee
  and preserve repeated positions. Slot598's two distinct original votes, seen
  by both nodes, cover8 seats and pass genuine SDK controls.
- The final Dora image passes222 public surface probes with no transport,
  malformed JSON or template errors. All18 native overview pages use an explicit
  unavailable settlement statement; genesis and missed-slot controls render.
  The19 non-200 probes remain the same classified cases listed below.
- A fresh post-restart proposer and PTC696 pass genuine SDK positive and
  changed-message/leaf/signature rejection controls. SDK/prover configuration
  is unchanged. Read-only verification does not increment the external prover's
  restarted job counters; the UI explicitly explains that distinction.

Local tests:102 operator cases normally and under `-O`;11 Dora auditor cases;
1125 RPC,1091 Engine/backend and391 Dora affected-package passing race test events,
including subtests, with zero failures/skips. Affected vet and actual shipping
image builds pass. [Qualification bindings](local-qualification.json) preserve
exact local log digests; these are not hosted-CI results.

The stopped source snapshot contains14,310 inventory entries and all9 clean
service identities. The guarded EL replacement checks all three actual Go
executables and exact worker/offline-signer SHA256; Dora replacements retain full
explorer archives and check SQLite integrity. A final clean stop independently compares the three complete signing databases:
all2,203 prior immutable signed roots/reservations remain within2,416 current
records, all17 fences/bindings agree and counters advance monotonically. The
builder's mutable manifest checkpoint matches its actual SHA256-bound manifest
and body;16 old plans have become finalized/prunable, while permanent signed
history remains. Both peers finalize83→87 before this cold check and resume at
87 afterward. The network is running again. See the
[history comparison](final-history-preservation.json) and
[finality/resume record](finality-and-resume.json).

Private snapshots, keys, secrets,
full signing databases and authorization headers are not published.

[Shipping bindings](shipping-bindings.json) identify the actual images. The
deployed EL586a91a1 has the same Go sources as the corrected cloud RC2; subsequent
EL changes concern operator backup handling and documentation. The CL source
tag1c850f9a adds qualification documentation to the actual a959681b shipping
code. The final Dora85ab9f5c image includes the exact native overview/missed-slot
repair. A source tag does not claim a prebuilt registry image or a completed
cloud-host architecture/fresh-genesis acceptance run.

## Classified non-200 explorer probes

| Category | Paths | Meaning |
|---|---|---|
| Missing required query parameters | `/api/v1/validator_names`, `/api/v1/validators/status` |400; parameterized forms succeed |
| Disabled submission UI | `/builders/submit_deposit`, `/builders/submit_exit`, `/validators/deposits/submit`, `/validators/submit_consolidations`, `/validators/submit_withdrawals` |404; disabled optional forms, not failed native request execution |
| Disabled/unavailable telemetry and attester views | `/epoch/38/attesters`, `/epoch/38/attesters/node`, `/slot/310/arrival`, `/slot/310/attesters`, `/slot/310/attesters/node`, `/slot/310/tracoor`, `/slot/310/waves` |404; retain configuration/coverage limits |
| Deliberately invalid or absent material | `/pqc?before=bad`, slot310 blob0 and execution proof0 |400; the sample block contains neither blob0 nor that execution proof |
| Unsupported optional summary | `/validators/summary`, `/validators/summary?json` |404; not presented as an implemented feature |

The surface inventory does not infer data correctness from HTTP200. The detailed
original-material and actual rendered browser checks provide that separate
evidence. The browser confirms native mode5 wording and recovered PTC seats;
the original false Below-quorum verdict is removed from actual native overviews.

## Preserved failures and remaining gates

The first Docker build failed downloading three public Go dependencies (EOF/TLS
timeout); the identical source/input retry succeeds. The actual first Dora backup
failure is retained and covered by corrected first-use and unsafe-parent tests.
A fresh *sparse* test checkout initially omitted required original fixture
directories; fetching those exact tracked paths restores all101 original RC1
tests without modifying a fixture. RC2 has102 cases. A new audit harness initially
assumed an installed historical filter's first poll was empty; the existing
implementation/tests correctly return its requested historical logs on the
first poll, then empty. The harness now checks that established behavior. The final cold observer also
initially treated the builder's rolling manifest checkpoint as immutable, then
used a plan ID where the implementation addresses payload files by body hash.
The corrected read-only check follows the pinned journal source: the stored
current checkpoint/body hashes must match exactly, all permanent signing rows
remain, and only finalized plan-cache entries may disappear. No stored root is
modified. The first12-minute finality observer expires; later unchanged83→87
checkpoint advancement is actually observed and recorded.

Forced live IL omission/EMPTY, actual missed-package Req/Resp cold fetch,
remaining builder/reorg/cancellation/fault lifecycle controls, actual cloud-host
qualification and final applicable exact-head hosted CI remain open. No test is
skipped, no expected root is rewritten and no prover tuning is introduced.
Whole-network/final-CI acceptance remains **false**; no PR or protected-branch
merge is claimed by this source release.

The [original-material record](native-original-materials.json),
[RPC comparison](rpc-coverage.json), [input regression samples](invalid-input-before-after.json),
[explorer surface classification](explorer-surfaces.json),
[fresh proposer](fresh-proposer.json), [fresh PTC](fresh-ptc.json) and
[snapshot/upgrade receipt](snapshot-upgrade.json) contain only sanitized evidence.
