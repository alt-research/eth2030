# Short-reorg recovery and PQ lifecycle validation

The subsequent master reconciliation and current CI verification are recorded
in [MERGE_CI.md](MERGE_CI.md). Results below retain their original sources.

Reviewed 4 December 2026 (Asia/Shanghai). This follow-up fixes the keyed
acceptance harness; it does not change transaction validity or fork choice.
Exact fresh run identities are in `REORG_VALIDATION.json`. Older reports retain
their original identities and results.

## Reproduced defect

In [the original keyed attempt](https://github.com/alt-research/eth2030/actions/runs/47176005134/attempts/1),
both ELs included recover transaction
`0xbc3719e9a596a6867beaa003a7d17b44c5337731cf760173585a9bfebbeb19e4`
in block 72, hash `0x0e37572c6c943985ff0f31646746aeca6030ec8dee3080f867c5e1ce3498dc1c`.
The runner sampled public nonce 6 for the following transaction. A nonfinal
CL reorg then selected empty block
`0x54c5e25b8123fcd2690bbf57c96ed613f519a8bb65426ca3ac0afcb7e7975278`,
returning the nonce to 5. The EL correctly rejected the stale transaction.
Matching receipts on two peers had been mistaken for a durable prerequisite.
The [failed artifact](https://github.com/alt-research/eth2030/actions/runs/47176005134/artifacts/15762720236)
and the unchanged-source rerun are historical evidence, not this repair.

## Bounded confirmation policy

Each keyed positive case, including the keyed successor, now uses one shared
confirmation controller. It binds the original complete raw bytes and hash,
checks each receipt's exact canonical block/index/transaction, and records
provisional inclusion, orphaning, exact-byte submission and final confirmation.
The next case is signed only after both peers pass an independent CL finality
fence and complete state/receipt readback. The fence requires nonoptimistic
finalized checkpoint blocks, sufficiently advanced EL finalized pointers and
the exact transaction-slot finalized execution bid from both CLs.

Only the current in-flight transaction may be resubmitted, using the identical
original witness and nonce. An exact transaction already pending is awaited.
A known/nonce submission race requires independent presence of that same
transaction in the canonical chain or pool. Signature/other validation errors,
transport errors, foreign receipts, finality errors and changed finalized
readbacks fail. Recovery never re-signs, changes fees/nonces, extends expiry,
chooses fork choice or relaxes a negative control. A case has a 600-second
deadline and a 256-event limit. Timeouts are failures.

An explicit HTTP 404 for a provisional transaction's beacon slot means that
slot is absent on the currently observed branch and permits another canonical
observation. Other HTTP errors, missing checkpoint endpoints and a 404 during
final campaign validation remain failures.

Keyed artifacts use schema 3 and require source-bound per-case confirmation
records. Independent admission rejects missing or reordered lifecycle evidence,
changed raw-byte digests, incorrect finalized blocks, optimistic/stale fences
and EL-only harness evidence. The existing final campaign, negative cases,
Engine journals, restart and cleanup checks remain mandatory. Other historical
profiles retain schema 2 and their existing submission path.

## Deterministic real PQ coverage

`TestPQHTTPReorgRollbackAndExactReinclusion` starts two real native Nodes with
production HTTP RPC backends, actual pools, builder, importer and file DBs.
A Python subprocess runs the same confirmation controller used by keyed
devnet acceptance. Fresh real leanSPHINCS authorization is executed under the
explicit historical **9c7074e0** profile.

1. Submit the same complete PQ transaction to both pools; build/select block A.
   Wait until the subprocess has actually observed A on both peers.
2. Import/select valid competing empty block B. Assert both states roll back
   nonce, payment and application storage and expose no canonical orphan receipt.
3. Require exact-byte resubmission into both pools. Build C on B. Recompute the
   transaction root of a corrupted-proof C and require native import rejection
   without changing B's head/state.
4. Import/select/finalize valid C. Require both orphan observations and final
   C confirmations. Compare canonical receipts, the full proof charge, one nonce
   consumption and exactly one payer charge. Reject replay and prevent stale
   fork choice from rewinding finalized C.

This harness drives fork choice through the actual Engine backend. It does
not start an independent CL or P2P. Its finality scope is deliberately
`native-el-harness-only`; independent devnet admission rejects it. The hosted
keyed lane separately runs two EL/CL pairs and must record independent CL
finality for every case. A naturally observed short reorg is retained when it
occurs; a clean hosted run does not claim a forced CL reorg. The deterministic
HTTP test proves recovery without depending on a random CI reorg or job rerun.

Synthetic Python tests cover no-finality timeouts, pending transactions,
submission races, invalid proofs/errors, changed/foreign receipts, exact bid
binding and false-finality admission. They qualify orchestration only.

## Specification and activation boundaries

[EIP-8250](https://eips.ethereum.org/EIPS/eip-8250) requires validity against
actual pre-state and payment-scoped nonce consumption; a prefinality receipt
does not override those rules. Phase-0 fork choice preserves finalized
checkpoints. Confirmation here is a test sequencing policy consistent with
those obligations, not an added consensus condition or transaction field.
The recent-root usable window remains 8,191 slots; no window was extended to
accommodate waiting for finality.

Latest observed unmerged candidate heads remain EIP-8141 `040e94a4`, EIP-8288
`87000095`, EIP-8437 `acf1d0bd`, EIP-8298 `8e888ebe` and Engine `d2a7534c`.
Latest HASCLAIM/aggregate component tests remain isolated from historical node
execution. B01–B08, public activation, latest combined node execution and a new
8288 devnet remain gated. No verifier address, hash identity, migration rule or
stripping/availability rule was inferred from unresolved discussion.

## Reproduction

Python 3 is required for the native HTTP/subprocess integration test.

```sh
python3 -m unittest discover -s tools/hegota -p test_transaction_confirmation.py
python3 -O -m unittest discover -s pkg/devnet/kurtosis/scripts -p test_hegota_feature_e2e.py
cd pkg/research/pq8288
env -u GOROOT go test -race -tags leanvm -count=3 -run '^TestPQHTTPReorgRollbackAndExactReinclusion$' ./integration
env -u GOROOT go test -race -tags leanvm -json -count=1 ./... > /tmp/pq-native-reorg.jsonl
```

The source checker owns the new test and all three subtests, controller, driver
and unit tests. Both hosted native architectures execute the required path.
See `PQ_TESTING.md` for the additional shared-package, artifact subprocess and
current-build qualification commands.
