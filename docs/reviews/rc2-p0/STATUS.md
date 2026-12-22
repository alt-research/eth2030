# Post-RC2 admission and proof economics

Private lab, 22 December 2026 UTC. The [RC2 release](../rc2-trial/STATUS.md) remains at `b56a78bee2a80f01aa18efe30cae6e4c6142bbc2`. The runtime under test was built from a clean checkout of `ae9f37a4da4ddd9d5cfd3903ab011d71b90c4163`. The [receipt](receipt.json) binds execution, consensus, verifier and GPU service artifacts to this follow-up. The [P0 protocol](../../designs/eip8288-public-p0.md), SDK022, legacy 8288 and default selection are unchanged.

## Admission

The earlier timeout included queueing behind the previous head. The sync callback and Engine each refreshed the pool, even for the same block. A generation change could force peer admission to repeat native verification. Staging also scanned every previous entry for each distinct payer and sender.

The public path now binds refreshes to the full head hash and immutable chain configuration. Reusing a verified P0 origin requires the same configuration and active frame extensions. Installation checks the current state and inventory under the pool lock. A private append-only index accelerates disjoint senders and payers. Collisions use full resource checks. A journal failure still prevents publication. A real 16-transaction Mode 1 proof failed atomically on a competing branch with a conflicting final nonce, then succeeded after returning to the original branch. Changing the rules invalidated reuse.

Both runs used two Builders, two Lighthouse nodes, fresh validator sets and the same 4,096-user corpus. Each producer received the same private order flow. The open-loop offer schedule, 7.5 s admission deadline and 12 s waits stayed in force.

| Input | Slots | Transactions | Longest dual wait | Longest peer wait | Maximum final call | Proof bytes | Finalized epochs |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- |
| Mode 1 | 9–12 | 4 × 1,024 | 10.771 s | 10.596 s | 33.884 ms | 767,744 | 2–3 |
| Mode 0 | 6–9 | 4 × 1,024 | 10.767 s | 10.511 s | 34.115 ms | 765,472 | 2–3 |

The first Mode 0 run also produced four full blocks but its two-second sampling missed activity on the first P40. The paired check rejected that trace. The table uses a fresh run with 200 ms telemetry. Both runs and their signing histories were retained.

The longest Mode 1 preparation including queueing was 5.101 s. The Builder reused the exact verified root. Its final call is measured separately. The slowest successful Mode 1 admission had 430 ms left. Neither producer logged a peer retry. These runs measure dual ingress. Single-ingress propagation of a full inventory is still unqualified.

## Concurrent sparse workload

Two P40s served the EL tenants. A separate RTX 2080 Ti ran Silver with 2 s slots and a live VC. The test retained the previous 3,000,000 gas control, 64 recursive origins of 16 transactions and the mixed arrival cadence. A healthy Builder can defer one exact loss-making leaf when another four-second opportunity fits the local age estimate with a 350 ms allowance. Cooling, reduced capacity, pruning and stale timestamps retain their earlier policy. The allowance uses local pool age. Submission and peer import are measured separately.

| Signatures per proof | Blocks | Net bytes saved |
| ---: | ---: | ---: |
| 16 | 10 | −776,416 |
| 32 | 3 | −8,056 |
| 48 | 16 | +1,258,720 |
| Total | 29 | +474,248 |

Three deferrals reduced total proof bytes to 5,307,256 against 5,781,504 raw signature bytes. The previous run lost 2,664 bytes. The 1,024 transactions reached the peer in 3.933 s at the median, 7.933 s at p95 and 11.890 s at maximum. 48 exceeded 8 s. None exceeded 12 s. The smallest observed margin was only 110 ms. The longest final aggregation took 1.380 s. A profitable finalized sample was independently replayed with the pinned verifier. Both ELs and Lighthouse advanced through finalized epochs 2–7. The configured PIP3 and LIV3 tenants both used LIV3 for the actual aggregate calls. Separate live handoff and recovery tests passed.

The Silver audit covered slots 0–255, all 1,536 committee positions and all 1,532 assigned PTC duties. There were 256 CUDA replies, a maximum of 190.789 ms and no reconnects. The three nodes finalized the same roots through epoch 9. Signing records advanced monotonically. The ledger prefixes at slots 63, 127, 191 and 255 matched the final ledger. All 9,600 pre-existing leaf files retained their original digest. The watcher emitted three connection resets after shutdown. The finality checker replayed the full raw log and accepted only that terminal suffix after three matching, healthy finality reports.

## Reproduction and limits

Use the [deployment guide](../../operations/public8288-devnet.en.md) with separate fresh paths and validators. For this short diagnostic, check out the tested runtime revision separately, pin the RC2 service and worker revisions, and use the first 64 approved recursive groups with `SILVER_8288_BATCHES=64` for sparse traffic. Use the reporting revision `0165c88f` for extended per-install measurements and `b020e51f` for the full Silver watcher replay. Keep the complete original logs, journals, signing databases and sampling traces private.

From `pkg/`, run the following checks. The opt-in native test needs the Linux v6 verifier package and a preverified group file.

```bash
go build -mod=readonly ./cmd/eth2030
go test -mod=readonly ./txpool ./core/dependency8288 ./node ./node/backend ./core/block ./devnet/public8288/... ./research/public8288
go test -mod=readonly -race ./txpool ./core/dependency8288 -run 'TestBundleIndex|TestPublic(Bundle|Head|Exact|Deferred|Wait|Pair)'
P0_REBASE_GROUPS="$RUN/recovery.jsonl" P0_REBASE_PACKAGE="$RUN/build/n.nupkg" go test -count=1 -run '^TestPublicRebaseLive$' ./txpool
python3 -B -m unittest discover -s devnet/public8288
```

Keep public admission closed until the [launch gates](../../operations/public8288-devnet.en.md#public-release-checklist) pass. The three full 32,768-user campaigns on dedicated GCP T4s, sustained full-block traffic and single-ingress propagation need separate evidence. The full-block pair used all three GPUs for EL work. Only the sparse campaign ran concurrently with Silver.
