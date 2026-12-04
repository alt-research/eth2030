# PR #179 PQ integration and end-to-end testing

The subsequent master reconciliation and current CI verification are recorded
in [MERGE_CI.md](MERGE_CI.md). Results below retain their original sources.

For the subsequent deterministic short-reorg repair, current coverage and
separate native-EL versus independent-CL scopes, see
[REORG_RECOVERY.md](REORG_RECOVERY.md) and `REORG_VALIDATION.json`. The 137/158
counts below describe the preceding run, not the reorg follow-up.

Reviewed 4 December 2026 (Asia/Shanghai). This extends the previously qualified
component tests with real cross-component and subprocess paths.
`PQ_INTEGRATION_VALIDATION.json` binds the observed sources, test logs, tools,
binaries and artifacts. Earlier validation records retain their original run
identities. Current-head CI is separately authoritative at
https://github.com/alt-research/eth2030/pull/179/checks.

## Specification authority

The five unmerged candidate heads are unchanged: 8141 `040e94a4`,8288
`87000095`,8437 `acf1d0bd`,8298 `8e888ebe`, Engine `d2a7534c`. Published master
is `edba685d`; its changes since the previous pinned observation add Draft
8530 and distinguish/rename 8483 validator/builder constants, without changing
the four audited published EIPs. The lock now records that observation; its
forty-two archived sources and five candidate revisions are unchanged.

New [8141 discussion](https://github.com/ethereum/EIPs/pull/12714#discussion_r4789058659)
explicitly describes EELS addresses `0x81a1` through `0x81a3` as temporary
placeholders. A later [devnet question](https://github.com/ethereum/EIPs/pull/12714#discussion_r4789176876)
does not assign final addresses. Tests retain explicit private `0x1001` through
`0x1003` assignments; they do not install public constants. A bot's auto-merge
comment on 8298 is not a merged specification: its observed API state remains
open with no merge timestamp. Comments are not adopted consensus rules.

Current HASCLAIM, signing/identifying hash and aggregate components retain their
own immutable candidate identities. Historical node execution is **9c7074e0**,
and the fixture checks `FrameProof12714Revision` explicitly before running.
It fails after a profile revision change until reviewed, rather than silently
relabeling the old wallet as latest HASCLAIM execution.

## Coverage map

All native paths below use fresh real leanSPHINCS signatures and the selected
leanVM SDK. Synthetic Python fixtures only test encoding/orchestration; they
cannot qualify cryptography. Existing unit tests are retained as independent
layer checks, while new tests exercise the boundaries between those layers.

| Obligation | Executed path and expected outcome |
| --- | --- |
| Signing and full-word authority | Existing Go/native differential and latest HASCLAIM tests; new account failures distinguish a valid signature under a foreign key from authority held in wallet storage. |
| Transaction/message binding | Reject proof mutation, an unrelated explicitly signed message, unsigned body changes, wrong chain and future nonce; the latter two are re-signed so stale crypto is not their rejection reason. |
| Full proof charge and entry gas | Reject a correctly re-signed transaction with 13,299 proof-frame gas. Successful/reverting-body transactions retain the full 13,300 proof charge. |
| Approval and activation | A valid PQ signature with a wallet that never APPROVEs is insufficient. A disabled historical profile rejects the transaction. Latest combined activation continues to return `ErrComposition`. |
| Atomic rejection | `TestPQExecutionAuthorizationFailuresAreAtomic` checks twelve cases for unchanged state root, nonce, balance and both block gas pools, including insufficient escrow and independent state-capacity exhaustion. |
| Body failure and settlement | `TestPQExecutionBodyRevertChargesAndNextNonce` writes storage/emits a log then reverts; storage/logs/state gas roll back, the valid nonce is consumed, and payer charge/proposer tip match the fixture's explicit base fee and priority fee. Replay fails and a freshly signed next nonce executes. |
| HTTP and actual pool | `TestPQHistoricalNodeHTTPBuildImportRestart` uses the production RPC handler/backend and a real Node's txpool/database. Mutated signatures and valid foreign-key signatures fail; the valid transaction is admitted and selected by the real builder/pool validation methods. |
| Import validity | Building must not mutate canonical state. A block with a bad PQ proof has its transaction root recomputed first: import must reach proof rejection, leave head/state unchanged and never mark the block validated. The subsequent valid block imports normally. |
| Durable history | Close/reopen the actual node on its file database. Compare the complete transaction/receipt RPC results, canonical head, root, nonce, wallet balance and application storage. Replay remains rejected after reopening. |
| Latest claim/policy components | `TestPQDraftAggregateLifecycleIntegration` authenticates latest-040 complete views before independently testing the aggregation candidate. A shared transaction has duplicate transaction-bound claims and a committed explicit-message proof that must remain inline. |
| Strip and transport | Real complete inputs become stripped bytes and are decoded again. Signing hash, gas budget, logical frame length and reconstructible complete length remain equal. Complete-copy/latest-ID requests fail explicitly for missing witnesses. Partial stripping is valid in the block context and rejected as a fully stripped pool aggregate form. |
| Canonical statement | Resolve, sort and deduplicate the real claims, encode/parse the 96-byte dependency entries, distinguish header versus wire commitments, and reject reserved scheme 0x11, duplicate and unsorted entries. |
| Union and pruning | A real child aggregate plus a fresh raw signature proves the exact selected union. Changing selection requires a real proving/pruning step; shared claims remain covered. Supersets, omitted claims and corrupted/prefixed proofs fail. |
| Inline validity remains mandatory | With a proof for the selected stripped set, corrupt an unrelated inline signature. Aggregate-relation verification still succeeds while independent account/proof authorization fails. This guards against calling an aggregate helper a whole-block validator. |
| Scheme and resource boundaries | Existing tests reject hidden XMSS, wrong protocol statements, malformed/trailing proofs and local input budgets; source locks bind protocol 1 and SDK 0.19.2. No broader STARK/XMSS rule is selected. |
| Backend unavailable | Required stripped claims return `ErrUnavailable`, never a consensus INVALID verdict. A separately built cgo-disabled CLI rejects real bundles with its availability diagnostic. Empty stripped sets need no proof/backend. |
| Artifact subprocess lifecycle | `run_pq_8288_e2e.py` generates two real cases from OS-random fixture seeds and one public deterministic case, reads them in new processes, checks independent encodings and binds the native verifier to a rebuild of current sources. Seeds are not emitted. |
| Negative artifact controls | Eighteen controls cover signature mutation/swap, fee mutation, aggregate mutation/subset, pruned superset, a prefixed proof, dropped/duplicate cases, scope inflation, Unicode/duplicate-key ambiguity, missing/oversized proofs, existing output, contradictory CLI mode and invalid claim counts. |
| No shallow cryptographic false positives | Eight of those controls still pass the independent RLP/hash oracle because their metadata/digests are updated. Real native verification must reject them. Valid input passes through the same executable and filesystem interfaces. |
| No crash-as-rejection false positives | A negative control must return CLI exit 1, an error diagnostic and no success prefix. Exit 0, panic exit 2, signals, empty failures and success-looking output fail the checker. Python tests include actual subprocess exit cases. |
| Evidence completeness | The qualifier requires all four new integration parents and their named controls in complete, unique package/test lifecycles; it binds new test files, standalone dependency locks, the e2e tool/tests and workflow. Both Linux native CI architectures must run the e2e step and upload its report/positive bundles. |

The historical HTTP fixture instantiates a real Node and uses its actual chain,
file database and pool, exposed through the production RPC backend/handler on a
local HTTP test server. Optional journal, broadcast, MEV and proving services
are absent in that adapter. The harness drives the builder and fork choice; it
does not start P2P or use an independent CL. Canonical request contracts are
allocated before genesis, without STOP substitutes. This is HTTP/chain e2e,
not a new network devnet, independent-client result or finality qualification.

The artifact manifest's key describes a fixture, not trusted on-chain wallet
state. Its successful standalone policy check cannot establish authorization
for an arbitrary existing account. The separate historical node test checks
that trust boundary against the wallet's persisted authorized key.

## Reproduce

From the repository root, using Go 1.26.8 and a supported cgo platform:

```sh
env -u GOROOT go -C pkg/research/pq8288 test -p=1 -race -tags leanvm -json -count=1 ./... > /tmp/pq-native.jsonl
env -u GOROOT go -C pkg test -race -json -count=1 -run '^(TestProof12714DecodeBounds|TestResearchHasClaim8141GasStackAndSelectors|TestSignatureCache_Concurrent.*|TestAnnounceBinaryTrie_(ThreadSafety|ConcurrentReadersHashCaching))$' ./core/types ./core/vm ./crypto ./trie/announce >> /tmp/pq-native.jsonl
env -u GOROOT go -C pkg/research/pq8288 build -buildvcs=false -tags leanvm -o /tmp/pq-lab ./cmd/pq-8288-lab
env -u GOROOT CGO_ENABLED=0 go -C pkg/research/pq8288 build -buildvcs=false -tags leanvm -o /tmp/pq-disabled ./cmd/pq-8288-lab
python3 tools/hegota/run_pq_8288_e2e.py --binary /tmp/pq-lab --disabled-binary /tmp/pq-disabled --out /tmp/pq-e2e-new > /tmp/pq-e2e.json
python3 tools/hegota/check_pq_8288.py --bundle /tmp/pq-e2e-new/random-two-case --binary /tmp/pq-lab --log /tmp/pq-native.jsonl
python3 -m unittest discover -s tools/hegota -p 'test_pq_8288*.py'
python3 -O -m unittest discover -s tools/hegota -p 'test_pq_8288*.py'
```

Choose a new output directory for every run. Native-only integration tests are
selected by the `leanvm`/cgo/platform build tags. A default/no-cgo run alone is
not native qualification. CI treats an unavailable required native backend as
failure, not a skip. Reproducing the optional main-module historical full suite
is separate from these component commands.

## Results and limits

Fresh local native/shared race qualification has 137 unique named passes across
eight packages, zero failures/skips. All 158 Python tooling tests pass in normal
and optimized modes; the PQ-only suite has 17 tests per mode. Default/no-cgo
tests, native build/vet/module verification, main-client build and A–E/M0/M1
record validators pass. Subprocess e2e passes all eighteen negative controls,
the disabled backend control, both positive workloads and the rebuilt-runner
identity/invalid-proof challenges.

The final integration package run replaces its initial run in the combined
qualification log; the record preserves both log hashes and the replacement
rule. Other module packages and shared checks each occur once. No historical
logs are renamed as fresh executions. Main-client Go source and dependencies
are unchanged from `9d640370`; prior complete main normal/race evidence and
A/M1 records retain their identities. Only the standalone test module adds four
indirect dependencies, at the main client's existing versions, to instantiate
the real node in tests; the CLI has no new node dependency.

PRs #176/#177 retain the same observed heads and no production Go/Go-test file
overlap with this PR. Their shared validation paths still need fresh
combined-tree qualification when merged. No functional fixes were copied.

B01–B08 remain closed. Full latest-profile node execution, generalized pure-EVM
verifier integration, stateful wallet migration/recovery, latest 8298 adoption,
new 8437/Engine transport, FOCIL stripped inclusion, I3–I6 and a new 8288 devnet
remain unqualified/gated as documented in IMPLEMENTATION.md. These tests do not
resolve their rules. Finite tests do not prove full EthLib equivalence,
cryptographic security, production key custody or network/prover capacity.
