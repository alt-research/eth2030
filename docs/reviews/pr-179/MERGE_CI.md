# PR #179 merge and CI reconciliation

Reviewed December 4, 2026 (Asia/Shanghai). Merge parents are PR head
`8acd44a22cf1a4cdc5aaaab87d8f77bfe5a5876a` and master
`2ecbe5a3` (merged PRs #176 and #177).

## Merge decisions

The five textual conflicts were current-source A/E/M1 evidence, not normative
sources. Selecting either JSON side retained fingerprints and execution results
for a different implementation. The unrefreshed combined tree reproduced
`ValueError: stale E source evidence` in the normal CI checker. Current evidence
is regenerated from complete tests of this combined tree; old review reports
remain dated observations at their original Git revisions.

Preserve both changes to `check_e.py`: #177's merged EIP-7805 consumers and
#179's confirmation-controller/helper ownership. A new mutation regression
requires all three helper files and rejects a report omitting any of their
hashes. Keep the main branch's Frame/blob exclusions, independent final-payload
budget, authenticated request reconstruction, cache v4 and inactive-envelope
type gate, together with the security allowlist, strict decoding and RPC limits.
The PQ decoder bounds, signature-cache and announcement-trie race fixes remain.
No production Go edit was needed beyond the automatic merge.

Preserve upstream's retired Heze/PROOF workflows and bridge-backend lane.
The real PQ job remains enabled on both Linux amd64 and arm64 with native
verification, disabled-backend checks and all subprocess controls. No test,
negative control, source check or activation gate is removed to obtain a pass.
The M0/M1 archive and all 42 PQ source snapshots keep their original bytes.
EIP-8288/8141/8437/8298/Engine and leanVM protocol/bindings pins are unchanged.
Historical 9c7074e0 node execution stays separate from the latest isolated
HASCLAIM/aggregate components; the merge does not activate their composition.

## Validation and reproduction

`MERGE_CI_QUALIFICATION.json` records fresh local counters, commands, source and
log digests. Current A-E/M1 reports bind the combined tree. Native test logs
include every required package/test lifecycle exactly once; the separate
three-repetition reorg run is not appended to that unique qualification log.
Optional main-module fixture skips are inventoried, not counted as passes.
The whitespace check excludes only the byte-identical upstream EIP-7805
snapshot, whose normative blob already contains trailing spaces; its locked
bytes are preserved rather than reformatted.

The native qualification uses real leanSPHINCS signatures, exact-set aggregation,
actual pruning and imported native-node/reorg tests. The subprocess campaign
creates fresh random/public fixtures, re-admits them in new processes, detects
all 18 negative controls and exercises the separately built disabled backend.
A crash or missing verifier is not accepted as proof rejection. The qualifier
rebuilds the current CLI and challenges its verifier before admitting a bundle.

Reproduce the main checks from the repository root (Python 3.14):

```sh
env -u GOROOT GOFLAGS=-p=4 go -C pkg test -json -count=1 -timeout=15m ./... > /tmp/pr179-main.jsonl
env -u GOROOT GOFLAGS=-p=4 go -C pkg build ./...
env -u GOROOT GOFLAGS=-p=4 go -C pkg vet ./...
env -u GOROOT go -C pkg/research/pq8288 test -p=1 -race -tags leanvm -json -count=1 ./... > /tmp/pr179-pq.jsonl
env -u GOROOT go -C pkg test -race -json -count=1 -run '^(TestProof12714DecodeBounds|TestResearchHasClaim8141GasStackAndSelectors|TestSignatureCache_Concurrent.*|TestAnnounceBinaryTrie_(ThreadSafety|ConcurrentReadersHashCaching))$' ./core/types ./core/vm ./crypto ./trie/announce >> /tmp/pr179-pq.jsonl
python3.14 -m unittest discover -s tools/hegota -p 'test_*.py'
python3.14 -O -m unittest discover -s tools/hegota -p 'test_*.py'
python3.14 -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
python3.14 -O -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
python3.14 tools/hegota/check.py
python3.14 tools/hegota/check_b.py
python3.14 tools/hegota/check_c.py
python3.14 tools/hegota/check_d.py
python3.14 tools/hegota/check_e.py
python3.14 tools/hegota/check_native_m1.py
```

[The PQ testing guide](PQ_TESTING.md) contains the native/disabled CLI builds,
bundle re-admission and all subprocess artifact commands. A fresh output
directory is required. Build the website and run `node site/scripts/check-export.mjs`
for static export and current evidence validation.

## Hosted results

The original head's 22 checks all passed, including the previously pending keyed
independent-CL lane. Those runs retain their original source identities. The
new merge's complete required CI and both native Linux artifacts are checked
separately after publication. Their final outcomes are tracked on PR #179.
No new independent-client devnet, combined fork or public activation is claimed.
