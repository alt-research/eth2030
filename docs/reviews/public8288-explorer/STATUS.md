# Public8288 explorer RPC

## Block size and proof history

The native block formatter reports the byte length of the canonical block RLP as a hex quantity in both transaction modes. This includes the extended header and excludes the separately retained dependency proof. Header-only responses omit the block size. See [EIP-1474](https://eips.ethereum.org/EIPS/eip-1474), [EIP-8288](https://eips.ethereum.org/EIPS/eip-8288) and the [public P0 lock](../../designs/eip8288-public-p0.md).

The experimental read method `eth_getBlockAggregation8288` takes a 32-byte block hash and an optional boolean `includeProof` that defaults to false. For example, request a summary from a locally upgraded EL retaining the block.

```json
{"jsonrpc":"2.0","id":1,"method":"eth_getBlockAggregation8288","params":["0xe9048434b15910c32c67e3ee504f62eeba09bcb72f01b078d1415830df3aae7d",false]}
```

- The response includes `profile`, `blockHash`, `blockNumber`, `blockDepsHash`, `dependencyProofHash` and the sorted union of full 90-byte records in `dependencies`. Hashes and byte strings are DATA. Counts and sizes are QUANTITY.
- `declarations` counts Mode 5 occurrences before deduplication. `uniqueClaims` counts distinct records. `inlineProofs` counts Mode 3 frames separately.
- When `proofAvailable` is true, `proofBytes` reports the retained length and setting the second argument to true also returns `dependencyProof` (at most 1 MiB). An explicitly retained empty proof is `0x` and requires zero dependencies. An unavailable record omits both fields. A binding failure returns an error. Reads never invoke a signer or prover.
- Unknown blocks, inactive profiles and headers without both commitments yield null. A known body outside the history horizon returns a pruning error. A backend without this extension returns method not found. A retained side branch can be queried by hash. Recheck canonicality by number before counting a result.

## Public-01 replay on 2026-12-23 UTC

We read public-01 (chain ID 8288002) through [its RPC](https://eth2030-rpc.alt.technology), resolved finalized samples by height and hash, and reconstructed Mode 5 plus Mode 1 transaction wire from full fields. The existing endpoint still reported 792 bytes and could omit transactions on a tagged lookup. No node was restarted.

| Height | Hash | Transactions | Unique claims | Replayed RLP bytes |
| ---: | --- | ---: | ---: | ---: |
| 11607 | `0xcd26f6f5a91fd5c7066045f5a131e78b21239df9957f039066fb55ea468a0448` | 16 | 16 | 3249 |
| 11951 | `0xe9048434b15910c32c67e3ee504f62eeba09bcb72f01b078d1415830df3aae7d` | 16 | 16 | 3249 |
| 14423 | `0xa435cfdf8b7517ef7461be86c07408d7033b62fe082b81b02534cc4b2b14ec14` | 16 | 16 | 3249 |

Local replay decoded each block, rebound the public revision, matched all 48 transaction IDs and the three block hashes and dependency commitments, and checked both RPC transaction representations. The read backend simulated absent proof storage. Public RPC supplied the proof commitments only. SSH to the client host timed out before the banner. Direct Lighthouse envelope and live retained-proof verification remain outstanding. The separate regression uses the pinned seven-case vector and real v6 proof in the repository.

## Source qualification

The tested revision was `ad29eca9203f527213bcb7988997d41015052dcb` with package tree `c9044913223c36d6c8ef936252f764ae58c0450b`. The build used `go version go1.26.8 darwin/arm64`. Both binaries reported the tested revision. The full vet run passed and all 12 native versus upstream baseline cases matched the checked-in results.

| Suite | Packages | Passed tests and subtests | Skipped | Failed |
| --- | ---: | ---: | ---: | ---: |
| Default | 262 | 27467 | 49 | 0 |
| Race | 262 | 27467 | 49 | 0 |
| LeanVM race | 8 | 233 | 0 | 0 |

Both Go runs passed the new explorer regression. The separate LeanVM run covered `pkg/research/pq8288` under `-race -tags leanvm`. Its JSON log SHA-256 was `a801ed2a0a818a345fcf3ac5ac39111de7ddbd3468922339a113a9d67a724f60`. The Hegota checker suite passed 183 tests in normal mode and 183 in optimized mode.

See the [build and suite receipts](../../../evidence/hegota-a/verification.json), [skip explanations](../../../evidence/hegota-a/skipped-tests.json) and [prior report hashes](qualification-history/receipt.json). Skips are excluded from pass counts. The previous 11 reports remain byte-identical in the archive.

## PR #227 review after master integrated #226

The merge at `007290b5` changed four tracked site artifacts in Hegota A and E. The package tree and all tested runtime inputs match `ad29eca9`. The repository qualification tool checked those inputs and reused the recorded full, race and LeanVM runs, binaries, baseline and vet log. It archived the [pre-merge receipts](post-226-history/receipt.json) and ran both 183-test checker modes again. All 29 site tests, the production build and static export checks passed on the merged tree. Both compiled and script-level Hegota checks passed.

A second public RPC read at 06:51 UTC matched 16 successful receipts, transaction IDs and the dependency union for block 15711 (`0x7069c7a7eea0b11c8eeb38239836caa4460584b991f7e8de03560b82cf55e92d`). Local replay returned 3,249 bytes. The deployed RPC still reported 792 and rejected the new method with -32601. This observation does not establish availability of raw proof data.
