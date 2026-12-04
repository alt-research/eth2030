# Merged EIP-7805 implementation follow-up

Normative source: [EIPs #12723](https://github.com/ethereum/EIPs/pull/12723),
merged December 2, 2026 as
`fa75b0dd6ddc156bc9dddccd1ff21d2cbb703fac`; EIP file blob
`4cb16f55ecb24d368d8f8a907b25857c34e9277e`.
The December 4 reconciliation with PR #176 is documented in
[MERGE_VALIDATION.md](MERGE_VALIDATION.md). Historical validation below retains
its original source/date.

The byte-identical snapshot is
[`eip-7805.md`](../../../specs/hegota/upstream/2026-12-03/eip-7805.md).
The read-only reference submodules and historical snapshots are unchanged.
M0 retains its original Group E bytes in
[the archived PR173 register](../../../specs/hegota/experiments/m0-m1/baselines/group-e.json);
its preserved digest is unchanged and is not replaced with the new profile.

## Implemented rules

- Canonically decode IL entries, then skip malformed entries, type 3,
  any blob carrier and every Frame envelope in base omission checking.
- Filter the same excluded classes from local GetIL/selection helpers and the
  builder's IL obligation queue. The CL can still carry arbitrary transaction
  bytes. Excluded transactions remain subject to their ordinary pool and
  block execution rules; an IL cannot supply an unauthenticated PQ witness.
- Preserve the pre-withdrawal transaction-end state and independent EIP-8037
  execution/state capacity. Never execute an omitted candidate.
- Evaluate every otherwise eligible missing transaction against the same final
  payload: canonical EIP-2718 transaction lengths plus four bytes each, final
  RLP BAL, and nonempty execution requests including their type byte.
- Skip only if `payload_size + len(T) + 4 > 8,384,512`. Equality fits.
  Do not accumulate hypothetical IL reservations or substitute RLP block size.
- Continue enforcing EIP-7934 on block construction/import. The new budget is
  an omission rule, not a smaller block-validity limit or a larger block cap.

## Final data and database upgrades

Final requests are stored atomically with execution validation and BAL data.
Reads check canonical wire structure and the header's request commitment.
Authenticated empty requests and unavailable historical requests are distinct.

If an older database lacks requests or its BAL has been pruned, size calculation
replays the accepted block from authenticated parent state, including withdrawals
and final system calls. It checks resulting state/BAL/request commitments and
does not execute an IL candidate, select a canonical branch or mutate live state.
Unavailable/corrupt data yields an error, never an invented zero-byte payload.

Satisfaction cache version 4 supersedes the previous predicate. Retained live
views are recomputed; compact old verdicts need the CL to resubmit its view,
following the existing unavailable-result path. Completed version-4 verdicts
retain ordinary restart/finalization behavior.

## What remains isolated

- Base Frame exclusion does not implement enforcing PR #12394 or Profile 2.
- EIP-8504's omitted witness and future aggregate/FOCIL compositions remain
  unspecified; exclusion provides no proof-authentication shortcut for blocks.
- Engine issues #1025/#1027 remain open. The existing last-view behavior and
  diagnostics remain; no new error code, first-view policy or view protocol is
  introduced.
- Alternative adoption/PQ profiles, public activation, independent-client
  qualification and public-network resource guarantees are separate.

The historical C01/C02 cases are now recorded as issues addressed upstream.
The old source-bound reproductions remain in Git. C03/C04 are protocol gaps,
C05 is an alternative revision, and C06-C08 remain scoped economic/model/policy
work; the new omission scope does not turn those into conflicting rules.

## Verification

The current Group E register pins the new source and requires native consumers
for class exclusions, exact capacity boundaries, final BAL/request accounting,
authenticated request storage, historical reconstruction and cache migration.
Integration cases keep normal Frame/PQ pool execution and block validation.
Previously enforcing Frame-IL tests now assert the merged exclusion.

Semantic-removal controls were updated where old controls enforced superseded
rules or raw-IL witness recovery. Each active control must compile and fail its
intended test. No missing test, compilation failure or stale result is a pass.

Run from the repository root:

```sh
env -u GOROOT go -C pkg test -json ./... -count=1 -timeout=10m > /tmp/7805-go.jsonl
python3 tools/hegota/check_e.py --log /tmp/7805-go.jsonl --write
python3 -m unittest discover -s tools/hegota -p 'test_*.py'
python3 tools/hegota/e_negative_controls.py --output /tmp/7805-controls
env -u GOROOT go -C pkg vet ./...
env -u GOROOT go -C pkg build ./...
```

Actual validation results and limitations are recorded in
[`VALIDATION.md`](VALIDATION.md). Earlier A-E/PR175/devnet evidence is not
relabeled as a new network run. This follow-up does not activate a public fork.
