# Blockscout on public-01

Review date 2026-12-23 UTC. This is an integration assessment. No deployment, client restart, transaction submission or signing was performed.

**Decision.** Keep Dora for consensus and the signed payload envelope. Use Blockscout for execution blocks, transactions, accounts and contracts. A small profile-specific backend change is required before indexing. A UI extension alone cannot fix the first failed batch. Do not change the signed format, globally rewrite the EL API or silently skip unsupported transactions.

## Follow-up implementation and evidence

The local Blockscout branch `eth2030` at `0c8edbdad5` implements the P0 and P1 backend paths on v12.2.0. See that repository's STATUS.md for staging flags and reproducible tests. Its dedicated public-01 nonce SQL is required before first sync. The four targeted suites passed 400 tests. Additional PostgreSQL replays preserved all 144 transactions, 144 payers and 288 frame results. Repeating 17040–17047 retained exactly 64 transactions. A reorg test displaced, re-included and restored a 16-transaction block with a different payer on the competing branch.

The public endpoint changed during the review. At 08:51:23 UTC, finalized and by-number queries agreed for 17469 with hash `0x204117b1a77f41cb68e88e7c689fc0d6de900440b639be8301cf21d0191f3abd`, 16 transactions and 3,249 EL bytes. Height 17047 also returned the corrected size. The gateway now permits metadata requests and rejects the raw-byte flag. A fresh 17469 capture passed the local API and worker replay.

| Block | Unique claims | EL-reported proof length | Signature byte delta |
| --- | ---: | ---: | ---: |
| 17047 | 16 | 167824 | -77488 |
| 17469 | 16 | 167664 | -77328 |

Only the metadata matched for these live samples. The byte and consensus tests used the separate P0 proof and simulated consensus responses. The no-sender identity call still failed with -32015. Live receipt of raw proofs, full archive sync, contract reads and frontend delivery remain open.

## Initial findings before the backend patch

The public RPC was `https://eth2030-rpc.alt.technology`. At 08:20:41 UTC the head was 17069, safe was 17055 and finalized was 17047. These are observations at a point in time, not a health check for subsequent deployments.

| Identity | Value |
| --- | --- |
| Chain ID | 8288002 (`0x7e7702`) |
| Genesis | `0x877c98ab8270e784505e0b135bba22b1d0db6b12bdd31f3054c18a7e26fecffd` |
| Execution block 17047 | `0x1bab02b057269433826fe1931c294efa221ab6e81d63ab35b43f767eb199a008` |
| First transaction | `0x0383df76d4198250c9bf027006cb7be14d149ba33398131c72668986fb444ce1` |
| Dependency commitment | `0xc949c2d7010291792769aed48b43321c16c4bf8a23732adaa9de30ec269e1209` |
| Proof commitment | `0xe76d75ef9638d024817fc591801bee227e037192b611a67ebd8322f8cb7d943a` |

- Replayed the upstream [v12.2.0 transaction converter](https://github.com/blockscout/blockscout/blob/v12.2.0/apps/ethereum_jsonrpc/lib/ethereum_jsonrpc/transaction.ex#L348-L565) at `3326adfa878e0b929e85bea4e052c4ab1084cd46`. The backend ran in Ethereum mode with the actual block, transaction and receipt modules, selected RPC helpers and a Unix timestamp shim in isolated Elixir. This did not exercise the full application, PostgreSQL, the HTTP API or a browser.
- Heights 16033, 16079, 16127, 16135, 16143, 17041, 17043, 17045 and 17047 contained 144 type-6 transactions. All 144 raised `FunctionClauseError` in `EthereumJSONRPC.Transaction.do_elixir_to_params/1`. Block 17046 alone converted successfully. The consecutive 17040–17047 batch failed as soon as it included a frame transaction.
- Every sampled transaction had empty `nonceKeys`, a `nonceSeq` and no traditional `nonce`. Supplying `nonceSeq` as an in-memory compatibility field changed the result to 144 successful conversions and the batch to 8 blocks, 64 transactions, 0 conversion errors. This control does not establish correct indexing. The [EL serializer](https://github.com/alt-research/eth2030/blob/c4b7c49ee9a40c4291736555cf913266d01d35df/pkg/rpc/types/types.go#L852-L874) intentionally omits the legacy field.
- Matched all 144 receipts by execution hash, transaction hash and index. All succeeded and had a payer and two frame results. The standard conversion retained the outer status but lost all 144 payer fields and 288 frame results. The block projection also dropped `blockDepsHash`, `dependencyProofHash`, `slotNumber` and `blockAccessListHash`.
- Reconstructed the sampled transaction IDs and the nine sorted dependency unions. At 17047 each transaction contributed one Mode 5 entry followed by a Mode 1 VERIFY frame. The 16 resolved entries were distinct and reproduced the dependency commitment. No proof bytes were obtained. The VERIFY frame does not identify the off-chain wrapper mode, GPU model or proving time.
- The finalized tag at 17047 returned zero transactions while the identical hash by number and by hash returned 16. The public size was 792 bytes and local EL block RLP reconstruction gave 3,249 bytes. Neither measures the aggregate proof. Recheck the [EL upgrade procedure](https://github.com/alt-research/eth2030/blob/202934a400e39688b99170a2f0bfdfd1e928c72a/docs/operations/public01-el-upgrade.en.md) on the actual indexing endpoint. Use tags as pointers and fetch bodies by hash.
- Block receipts, individual receipts, transaction lookups, historical balance, code and log spot checks responded. Full historical coverage, traces, pending subscriptions and WebSocket delivery are unqualified. The public gateway rejected `eth_getBlockAggregation8288` with HTTP 403 and JSON-RPC -32601. This says nothing about retention on the private EL.
- [Ordinary contract reads](https://github.com/blockscout/blockscout/blob/v12.2.0/apps/ethereum_jsonrpc/lib/ethereum_jsonrpc/contract.ex#L249-L265) can omit `from`. Calling the identity precompile with `0x1234` at 17047 and latest failed with -32015 (insufficient balance) without a sender. Explicit zero value or gas price did not fix it. A funded sender address returned `0x1234`. Investigate the EL call path separately and test real token metadata before enabling these features. Do not substitute a funded sender globally since it changes `msg.sender`.

### Read-only checks for operators

Run against the private indexing endpoint, then compare the same execution hash on the other EL. Historical proofs may have expired. Repeat the proof check on a fresh nonempty finalized block.

```bash
set -eu
: "${INDEX_RPC:?set the private read-only EL URL}"
rpc() {
  curl -fsS -H 'Content-Type: application/json' "$INDEX_RPC" \
    --data "$(jq -nc --arg method "$1" --argjson params "$2" \
      '{jsonrpc:"2.0",id:1,method:$method,params:$params}')" |
    jq 'if .error then error(.error.message) else .result end'
}
rpc eth_chainId '[]'
rpc eth_getBlockByNumber '["0x0",false]' | jq .hash
H=0x1bab02b057269433826fe1931c294efa221ab6e81d63ab35b43f767eb199a008
rpc eth_getBlockByHash "[\"$H\",true]" |
  jq '{hash,size,blockDepsHash,dependencyProofHash,count:(.transactions|length),sample:.transactions[0]}'
rpc eth_getBlockReceipts '["0x4297"]' | jq '{count:length,sample:.[0]}'
rpc eth_getBlockAggregation8288 "[\"$H\",false]"
rpc eth_call '[{"to":"0x0000000000000000000000000000000000000004","data":"0x1234"},"0x4297"]'
```

## P0 — accurate execution indexing

Use the upstream Ethereum/geth path and gate the adapter on explicit operator selection, chain ID, genesis, fork activation and the [locked eth2030-8288-p0-v6 rules](../../designs/eip8288-public-p0.md). A type byte alone cannot identify the legacy or public profile. Preserve normal Ethereum and older 8288 behavior. The Kurtosis service entry in [full-feature.yaml](../../../pkg/devnet/kurtosis/configs/full-feature.yaml) only requests a generic service.

1. Capture the original transaction, receipt and block extensions before generic conversion. Normalize both full blocks and individual transaction lookups. Derive a compatibility nonce only for the supported empty-key profile. Preserve the exact sequence with unsigned 64-bit range and serialize large numbers as strings. Audit database integer widths, unique and replacement queries, nonce sorting, exports and API pagination. Reject unsupported key spaces explicitly instead of folding them into a sender/nonce pair. See the [transaction model](https://github.com/blockscout/blockscout/blob/v12.2.0/apps/explorer/lib/explorer/chain/transaction.ex#L393).
2. Match the receipt to the same block hash, transaction hash and index before [merging](https://github.com/blockscout/blockscout/blob/v12.2.0/apps/indexer/lib/indexer/block/fetcher/receipts.ex#L97). Store an inclusion record per execution hash and transaction hash. Persist ordered frames with their results, sender, payer, nonce fields, fees and per-entry offsets. Keep role-aware address associations. Re-inclusion can change payer results and proof context. Reconcile canonical flags on reorg and make replay idempotent.
3. Give frame transactions a distinct category in query filters, the [API](https://github.com/blockscout/blockscout/blob/v12.2.0/apps/block_scout_web/lib/block_scout_web/views/api/v2/transaction_view.ex#L996-L1007) and [frontend](https://github.com/blockscout/frontend/blob/915f5412e5e902ac88c911911884284d7ef52589/src/slices/tx/pages/details/info/parts/TxDetailsTo.tsx#L28-L82). Null outer `to` must not imply contract creation. Do not invent a single recipient or recover a sender from placeholder V/R/S. Show frame targets individually. Use receipt gas used times effective gas price for the sampled non-blob execution fee. The frame `fees.maxFee` is a total budget.
4. Use a dedicated PostgreSQL database and a private read-only archive EL or a bounded replica. Keep the Builder, validator and signing services out of the indexing path. Use the second EL for sampled comparisons. Start with polling and bounded catch-up. Follow [Blockscout node requirements](https://docs.blockscout.com/setup/requirements/node-tracing-json-rpc-requirements) before enabling additional fetchers.

Suggested **staging overrides** after patching, in addition to normal Blockscout database, chain and private RPC settings. These are not a production launch command.

```dotenv
BLOCK_RANGES=17040..17047
ETHEREUM_JSONRPC_RECEIPTS_BY_BLOCK=true
ETHEREUM_JSONRPC_MAX_RECEIPTS_BY_BLOCK=2048
INDEXER_CATCHUP_BLOCKS_BATCH_SIZE=2
INDEXER_CATCHUP_BLOCKS_CONCURRENCY=1
INDEXER_DISABLE_INTERNAL_TRANSACTIONS_FETCHER=true
INDEXER_DISABLE_PENDING_TRANSACTIONS_FETCHER=true
```

Test a 1,024-transaction block separately. The default 1,000 receipt threshold can send larger blocks down the individual receipt path. Check RPC payload limits and timeouts before increasing concurrency. Remove the bounded range for a fresh genesis-to-head sync. Keep unsupported features visibly disabled.

## P1 — proof provenance

- Read [the EL aggregation method](https://github.com/alt-research/eth2030/blob/c4b7c49ee9a40c4291736555cf913266d01d35df/pkg/rpc/ethapi/dependency8288.go#L48-L129) asynchronously with `[executionHash,false]`. Validate profile, hash, height and both commitments. Cache one result per block hash. Retain counts, sorted dependencies, availability and byte length. Retry unavailable data outside canonical indexing. Use `[executionHash,true]` only on the private service for retained bytes. Do not expose raw node APIs or call the prover on page load.
- Keep inline Mode 3 proofs separate. The pinned leanSPHINCS form has a 70-byte claim and a 5,646-byte inline proof. A Mode 5 frame contains 1–256 entries of 90 bytes each, with verifier address 0x81a3 padded to 20 bytes, length bytes 0x24 and 0x20, a 36-byte key and a 32-byte message. Resolve the zero message using that transaction's signing hash. Keep original occurrences and resolved values. Sort and deduplicate full resolved entries for the block commitment only. Link each occurrence to its specific transaction and frame.
- Resolve the **current** beacon root from the corresponding canonical Lighthouse header. Do not use the parent beacon root or assume height equals slot. Confirm execution hash equality in [Dora RC3](https://github.com/alt-research/eth2030/blob/4afc6e5e479e177238c057abf496c277163a0ce5/docs/operations/public01-dora-upgrade.en.md) at `/slot/{root}/pqc?format=json`. Compare `/slot/{root}/pqc/proof` with the matching signed envelope's payload. Confirm length, the 1 MiB bound and Keccak-256 against `dependencyProofHash`. Store the bytes once by digest and retain the block-to-proof association. A mismatched branch must never populate the canonical page.
- Distinguish no claims, metadata pending, unavailable/pruned, commitment present, dependency set matched, proof bytes matched, and mismatch. Mark independent verification only after a separate v6 verifier actually succeeds. Never infer verification, GPU usage or latency from the commitment. If desired, join deployment telemetry separately by correlated job and finalized block.

## P2 — public pages and acceptance

| Page | Minimum content |
| --- | --- |
| Transaction list and detail | Frame type, sender and payer, nonce sequence, actual fee, ordered frames, results, inline versus aggregate claims and link to the exact block proof |
| Block | Execution RLP bytes separately from proof bytes, declarations, unique claims, inline proofs, both hashes, availability, proof download and Dora link |
| Address | Sender, payer and frame-target roles with deduplicated transaction counts |
| Statistics | Coverage and missing data, proof length and signed byte delta against `5646 × unique Mode 5 claims` for this profile. Exclude framing and inline proofs. Show negative values and omit unknown savings. |

Release gates for the candidate:

1. Import the eight-block window into PostgreSQL. Require eight canonical blocks, 64 transactions, 64 receipts, 128 frame results and zero spurious contract creations. Check 17047 in the database, API, UI and against both ELs. Compare sender and payer separately with a sponsored fixture.
2. Test mixed Mode 3/5, repeated entries, different senders, literal and sentinel messages, failed frames, empty blocks, unsupported profiles, large nonces, normal contract creation and legacy transactions. Compare the pinned fixtures and Dora for both positive and negative byte savings.
3. Replay competing execution hashes at one height, transaction re-inclusion, restart, late proof retrieval, pruning, RPC denial and mismatched bytes. Require correct canonical links and no double-counting. Resume missing proof jobs independently of block sync.
4. Backfill from genesis, catch up to head, observe two additional finalized epochs and cross-check two fresh nonempty finalized slots against both ELs and the corresponding Lighthouse envelopes. Verify real contract reads, token metadata and logs. Qualify trace and pending support separately before advertising them.

The initial isolated replay establishes the upstream failure. The follow-up section records the patched results and remaining gates.
