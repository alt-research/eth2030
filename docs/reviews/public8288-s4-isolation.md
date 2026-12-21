# Silver isolation on a shared Metal device

The [previous review](public8288-s4-restart.md) found four failed first reads at slots 421, 422, 423 and 425. Late imports, signer delay, swap use and proof timeouts overlapped. The old timings included independent verification in the EL caller. They did not measure GPU queue time separately. This run isolates work before dispatch and measures each stage separately. It cannot assign the earlier failure to a single cause.

The [evidence index](public8288-s4-isolation.json) covers leanVM-gpu runtime commit `e86d9471c181c88e9e00233abfdfaebb428de8ea` and auditor commit `214f183184e633b9e208c28f8938b7eb0d07f71b` on `codex/silver-remote-s4`. The base client is [pq-silver 1fcd5ca37](https://github.com/gattaca-com/pq-silver/tree/1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8). The [P0 profile](../../pkg/research/public8288/profile.json), SDK022, historical 8288 rules and runtime defaults are unchanged.

## Operator choices

* Start the accelerated coordinator with the pinned Silver worker, `--gpu-slots 2 --reserve-silver` and four Silver threads. Give EL and Silver distinct mTLS certificates and sidecars. A running EL proof cannot be preempted. One logical slot accepts Silver duties only. EL v6, EL v7 and standby warmup share the other. Checker concurrency and per certificate limits still apply. This reserves coordinator capacity on one physical GPU. Memory bandwidth, device scheduling and host stalls remain shared.
* Use the staged installer with `--pace-vc` and set both `SILVER_VC_PACE_PREFERENCES=1` and `SILVER_VC_PROTECT_DUTIES=1` for the WOOF VC. Admit optional preferences during 800 to 999 ms on this network and defer them while a proposal or envelope is outstanding. At genesis also allow the first 200 ms. Both windows share a persisted allowance of two. The ordinary pacing allowance remains four. This limits new work before leaf reservation. Existing signed work, receipts, conflict handling and consensus deadlines retain their original semantics.
* The VM used six virtual CPUs and 12 GiB RAM. Three geth processes with `GOMAXPROCS=2` and three Silver nodes ran on CPUs 0 through 2. The VC and four signing tiles ran on CPUs 3 through 5. Use persistent storage native to the VM for this fresh signing directory. Preserve the entire directory across restarts. Reusing a key with fresh leaf records or restoring an old directory is unsafe. No existing directory was moved or reset.

## Cold start and setup

A separate preflight with a stale forwarding socket and no early preference window failed. The beacon node rejected six genesis attestations with `StartupFloorUnset`. Its floor latched at 838.760 ms. The qualification used a fresh socket, new genesis and 192 fresh keys, with the early window enabled. The node synchronized before genesis and latched its floor at 41.579 ms. The stock startup check remains mandatory. The early window alone cannot guarantee readiness on an unsynchronized host. Both signing histories were retained.

The proving Silver node used a 700 ms payload lookahead. Two stock peers verified the proofs. A separate EL producer cycled through eight signed batches of 16 v6 records with 450 ms idle after independent verification. This exercises the shared service while geth runs the devnet. It does not establish end to end inclusion of public 8288 transactions. PTC counts use distinct validators per slot from the genesis SSZ window for epochs 0 and 1 and matching responses from three duty APIs thereafter. A batch response gives a count without identifying each sender.

## Genesis through voting slot 639

The voting interval lasted 21 minutes and 20 seconds. It includes every slot from genesis and the two additional blocks required to check inclusion. All nodes returned the same canonical ledger through block 641. Each proof digest from blocks 2 through 641 matched service output and both stock peers imported its block after a positive proof verdict.

| Check | First 512 slots | All 640 slots |
| --- | ---: | ---: |
| Accepted attestations and positions available at first read | 3072 / 3072 | 3840 / 3840 |
| Distinct positions on the canonical root at slot plus two | 3072 / 3072 | 3840 / 3840 |
| Aggregate header acknowledgements | 2048 / 2048 | 2560 / 2560 |
| Payload acknowledgements against distinct assignments | 3063 / 3063 | 3829 / 3829 |
| Continuous matching finalized epochs | 2 to 14 | 2 to 18 |
| Independently verified EL calls wholly inside the window | 699 | 871 |

The JSON field `first_read_votes` excludes the six genesis positions. The total in `canonical.first_read_positions` includes them. All 518 successful polling rounds showed three healthy nodes. Seven initial HTTP 503 responses ended before the first successful poll, 14 seconds before genesis. Each finalized root matched its canonical slot. The last observed checkpoint was epoch 18 at head 640. Later head blocks still await finality.

| Measurement in milliseconds | p99 | Maximum |
| --- | ---: | ---: |
| Local block import from slot start, excluding genesis | 100.916 | 144.974 |
| Last ordinary attestation acknowledgement from slot start | 317.630 | 612.707 |
| First complete merge from slot start | 468.317 | 706.277 |
| CL dispatch queue | 0.374 | 0.934 |
| CL worker call | 248.853 | 363.783 |
| EL dispatch queue | 1.022 | 1.062 |
| EL worker call | 560.797 | 2546.253 |
| EL proof request including transport | 570 | 2549 |
| Independent EL verification | 1682 | 2757 |

Queue measurements include hashing and admission. Worker measurements cover coordinator calls and exclude client verification. The dispatch sample includes all 660 Silver calls and 986 EL calls through the capture, including calls outside the voting interval. The 871 in window EL calls had a median proof request of 127 ms and median independent verification of 802 ms. The longest idle interval between verified calls was 980 ms, including a new EL session. The controlled serial workload checks consecutive tree counts against dispatch sequences. A saturated physical GPU or an unbounded tenant burst requires separate testing.

The slowest complete merge occurred at genesis, before the 1000 ms cold limit. Every merge beat the first 1200 ms aggregator deadline. At slot 40 a 231 ms attestation signature warning coincided with a complete merge at 632.858 ms. Maximum logged signer waits were 238 ms for attestations and 412 ms for payload attestations. There were no negative publication responses, conflicting signature refusals or preference pauses. All future proposer preferences through slot 640 were acknowledged ahead of time. Available guest memory stayed above 3 GiB in the samples. Swap usage stayed at zero.

## Controlled contention

Pause only the v6 worker on the test host from about one second before the target slot for 3.6 seconds. The requests started partway through each pause. The CL lane completed two operations during each pause with 25 to 26 microseconds in queue.

| Target | Pause in ms | EL request in ms | CL sequences | Complete merge in ms |
| --- | ---: | ---: | --- | ---: |
| 421 | 3604 | 2525 | 430, 431 | 268.231 |
| 425 | 3610 | 2549 | 434, 435 | 229.583 |

Across slots 421 through 426 local block import took at most 64.269 ms from slot start and complete merges took at most 291.843 ms. This fault isolates EL worker starvation. It does not recreate a machine wide scheduling stall, storage failure or physical GPU hang. CPU allocation, VM memory, storage placement and scheduling changed together. The passing result applies to this combined configuration.

The VC kept its original leaf and delivery formats. Two checks at receipt slots 289 and 644 verified the same 192 key file identities and all 1344 checksummed records. Counters and duty numbers never decreased and roots stayed fixed for unchanged populated duties. These snapshots do not establish protection against restoration of an entire old directory. This run kept the VC live. The restart suite covers the persisted budget and receipt reuse. The previous report covers a live VC crash.

## Independent checks

Small live proofs often use zero device trees. The 640 canonical proofs referenced 16 children and reported 32 Metal trees. Separate five round Metal replays used the standard 7200 ms read and two prover cores. These runs check incremental and recursive aggregation. They do not show that 1500 votes fit a two second slot.

| Distribution | Strategy | First read positions | Merges | Child references | Trees |
| --- | --- | ---: | ---: | ---: | ---: |
| Early tight | predict-merge-time | 7500 / 7500 | 47 | 42 | 111 |
| Late | predict-distribution | 7500 / 7500 | 54 | 49 | 141 |

The late curve was `600:0,2600:96,5500:99.75,5900:100`. All merges settled and the adapter verified each result. In a separate real Metal service test, stopping the v6 worker blocked a short CL deadline on the shared slot. With reservation, Silver completed while v6 was stopped and v7 expired in the EL queue. Both EL profiles recovered. The service suite also exercised worker replacement, reconnect, child proof replay, two tenants and eight concurrent streams.

The VC passed 105 tests in each of three modes covering disabled pacing, ordinary pacing and protected pacing. The Silver suite passed 225 tests including two real prover cases. Ten adapter tests, ten auditor tests, 32 profile tests and two sidecar tests passed. The staged installer preserved the original VC without its optional flag. The EL checks covered the P0 profile, configuration with SDK022, targeted execution, pool, Engine, payload, eth and RPC paths and the historical pq8288 module.

## Reproduction

Run the following at the auditor revision with `LOGS` pointing to the private evidence directory named in the index. Use the complete coordinator log captured before the replay sessions. Each replay has its own service slice.

```sh
python3 -B gpu/silver/audit.py 639 --logs "$LOGS" --ptc "$LOGS/ptc.json" --two-second-genesis 1797526607 --reserved
for name in replay late
do
    python3 -B gpu/silver/audit.py 1500 --replay "$LOGS/$name-events" "$LOGS/$name.log" "$LOGS/$name-server"
done
```

The index stores public hashes and aggregate counts only. The private evidence includes test outputs, timing samples, peer logs, proof hashes and the per position ledger. Recheck the preserved previous network through slot 419 without `--reserved` using its original genesis timestamp of 1797523527. Its 2520 first reads and earliest positions still pass. The previous full run still fails. No recovery interval was substituted for the new genesis window.
