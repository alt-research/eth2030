# Forkchoice block lookup regression

## Public-01 before deployment

Read-only requests to the existing public endpoint on 2026-12-22 at 17:58 UTC returned the following transaction counts with `fullTx=false`. For each row all three requests returned the same block hash. The height and hash queries returned identical ordered transaction hashes.

| Tag | Block | Hash | By tag | By height | By hash |
| --- | ---: | --- | ---: | ---: | ---: |
| safe | 4119 | `0x7158751c679969db6b37a13271e84b4f542d31c0c33c4ed41f19d171a22559b4` | 0 | 16 | 16 |
| finalized | 4111 | `0x4d222a54f6bb8bb08412cf08229dc9f35beccd03d60f491aded84678f56f6fdb` | 0 | 16 | 16 |

The node created the HTTP RPC backend before assigning the Engine backend. Header lookup used the chain's published safe and finalized blocks, while body lookup depended on the captured nil Engine pointer. The header formatter then returned an empty transaction list. On the original implementation the node regression at `c209d2ca` failed with the expected safe hash and zero transactions for a block containing one signed transaction.

## Resolution and coverage

The chain now supplies both headers and blocks. For a tagged request, the HTTP API uses the resolved header hash to look up the body and receipts across a concurrent forkchoice update. The direct API returns transaction hashes when a body is available and full transactions were not requested. Existing header-only fallback and history pruning rules still apply.

From `pkg/`, run the focused checks with

```sh
go test -count=1 -race ./node ./rpc ./rpc/ethapi -run '^(TestRPCForkchoiceBlockBodies|TestForkchoiceRPCPinsResolvedHash|TestEthDirectAPIForkchoiceHashes)$'
```

The HTTP test uses a fresh local key and temporary chain. It drives Engine V4 through two competing heads with the same finalized parent and reopens the persisted database. It compares hash-only and full responses by tag, height and hash, plus counts, indexed transactions and receipts. It checks missing markers and the safe fallback to persisted finality until the next forkchoice update. Separate tests model a changed canonical selection between reads, exercise both receipt selector forms and check the pruned-body error.

No live node was restarted. No signer, key store, existing signing history or release pin was changed. The observations above are pre-deployment evidence. After a planned upgrade, compare each returned tag hash with `eth_getBlockByHash` using the same transaction mode on both ELs. Use blocks with transactions so an empty response cannot pass by coincidence.

## Source qualification

The tested revision was `d0fa772bcf9ddf70da2fca45248a5f348df615dd` with package tree `384a99c1471b786dcfdad18856e64dc2aef57327`. The build used `go version go1.26.8 darwin/arm64`. Both binaries reported the tested revision. The full vet run passed and all 12 native versus upstream baseline cases matched the checked-in results.

| Suite | Packages | Passed tests and subtests | Skipped | Failed |
| --- | ---: | ---: | ---: | ---: |
| Default | 262 | 25563 | 129 | 0 |
| Race | 262 | 25563 | 129 | 0 |
| LeanVM race | 8 | 233 | 0 | 0 |

Both Go runs passed all three new regressions. The separate LeanVM run covered `pkg/research/pq8288` under `-race -tags leanvm`. Its JSON log SHA-256 was `b2b895c7ef630fdf9ba32c2d6bc2cd6d54c34d685dddee3f1c9441ab1d539c96`. The Hegota checker suite passed 183 tests in normal mode and 183 in optimized mode.

See the [build and suite receipts](../../../evidence/hegota-a/verification.json), [skip explanations](../../../evidence/hegota-a/skipped-tests.json) and [prior report hashes](qualification-history/receipt.json). Skips are excluded from pass counts. The previous 11 reports remain byte-identical in the archive.

### Supplemental checks

The clean runs skipped 81 more tests per suite than the previous qualification. All 81 passed separately on the same package tree in both modes. The totals above retain the original skips. The 48 previously skipped cases per suite remain outside this qualification.

- With `refs/go-ethereum` checked out at the pinned `0cba803fbafb12e9daaea53b76de847842ab3055`, rerunning `./core/eftest ./core/vm` covered all 80 missing fixture cases.
- Running `TestFileDBLegacyAliasesDoNotResurrectAfterDelete` with a case-sensitive temporary HFSX volume covered the one filesystem-dependent skip.

| Supplemental run | Log SHA-256 |
| --- | --- |
| Geth fixtures | `f344c3807281d179502e5b3e1e1ca2f8e60920dff05ef67e1570a0f51446b2a4` |
| Geth fixtures with race detection | `f1e27f4628c4c30600797ebdc2b1e0cede12cc047b12340060894fd7936ed84e` |
| Case-sensitive rawdb | `505003d970e47306e75cb7b72b96a8dd5a7a3f8002752f19996c9b29d0c06c9e` |
| Case-sensitive rawdb with race detection | `56604525eead5280b30394150fb2589bd14d75426aaac49b5cb9c658ddcbb381` |
