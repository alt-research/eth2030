# Silver EL batch cadence and local verifier recovery

## What delayed the next batch

The [previous 992 slot experiment](public8288-s4-pressure.md) recorded starts 5072.130 ms and 5482.632 ms apart after batches 150 and 151. Idle times after verification were just 0.713 ms and 0.617 ms. The load generator waited for all four independent checks and launched a new process per proof. This put process startup on the critical path. The earlier ledger still fails with those two exceptions and reproduces the original summary byte for byte. Comparing runs with different genesis states and pressure schedules does not isolate every source of latency.

## Review of the opt in producer

Line references below refer to leanVM-gpu `78ec76cc2`. The fixes and tests are in `251eeaa7e6ae4971c3761efec75a592b3aba5c35`.

1. **High.** In `services/profiles/mixed.py:26–41`, a partial reply could repeatedly refresh a ten second socket timeout. The other stream waited on an unbounded lock. With `--warm`, each version has one active slot and one waiting slot. Excess requests fail immediately. The four calls share one monotonic deadline 4900 ms from the batch tick. Relay IO, waiting, verification and retry use the remaining time. The first local exchange has at most 600 ms. The check rejects late responses. Process creation, cleanup and OS scheduling can still delay the caller.
2. **High.** At `services/profiles/mixed.py:34–47`, a disconnect ended the experiment and a stopped process could block teardown. The caller now closes the failed socket, kills and reaps the old worker, verifies the replacement descriptor and retries the identical statement and proof once with a fresh sequence. Timeout, EOF and socket failure qualify for recovery. A rejection is final. A stale sequence or malformed acknowledgement discards the worker and fails the request. A second transport failure fails the check. No partial batch advances the producer.
3. **Measurement.** In `gpu/silver/audit.py:265`, the earliest start of a batch could hide a late individual stream. The mixed audit checks each stream as well as consecutive batch starts and both edges of the voting window. A gap of exactly 5000 ms fails. It still requires four overlapping calls, matching sequence and proof receipts, one tree per request and all local checks before the next batch. The evidence index also records per stream maxima and the time to the last verification.

The preflight found a local variable shadowing the deadline helper. It was corrected before genesis. The command without `--warm` retains the original verifier per call. No change to the default scheduler, statement, guest, consensus rules, SDK022, historical 8288 or [P0 profile](../../pkg/research/public8288/profile.json) was required.

## Controlled experiment

The [evidence index](public8288-s4-cadence.json) binds private network `warm-734p4Mm8SO` to the source, binaries, producer and raw evidence digests. The pinned Silver source was `1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8`. Three geth nodes and three Silver nodes ran in a six CPU guest with 12 GiB RAM. Two stock peers checked the proving node. The VC used four signer tiles on CPUs 3 through 5 with `SILVER_VC_PACE_PREFERENCES=1` and `SILVER_VC_PROTECT_DUTIES=1`. Nodes used CPUs 0 through 2 and the payload lookahead was 700 ms.

A fresh genesis used 192 new keys with XMSS leaves and VRF slots 0 through 2047. The run crossed slot 1024 within that range. It did not rotate keys. Historical signing directories were left intact. The live signing records remain on the guest. The two snapshots compare seven records per key for monotonic progress and stable roots at unchanged positions.

The coordinator used `--backend metal --gpu-slots 2 --reserve-silver --max-sessions 8 --silver-threads 4 --silver-listen 127.0.0.1:39448`. Separate authenticated sidecars carried Silver and EL traffic. Two v6 and two v7 streams occupied the four regular sessions. The producer targeted three seconds between starts, rotating 128 signed records in requests of 16. All four results were independently checked locally. The EL measurements cover aggregation service traffic alongside geth. Public 8288 transaction inclusion was outside the experiment.

## Results from genesis

Slots 0 through 1151 span 38 minutes and 24 seconds. Two captures of blocks 0 through 1153 agreed byte for byte. All 6912 voting positions were present at first read, including the six at genesis. The same number appeared in canonical blocks at the earliest permitted inclusion slot, two slots after each duty. Both stock peers verified all 1152 proofs. The six claim merge finished by 705.365 ms in every slot. The three nodes agreed on consecutive finalized roots from epoch 2 through 34. All 2793 node observations were healthy.

| Last voting slot | Earliest positions | PTC acknowledgements | Verified EL calls | Finalized epoch |
| ---: | ---: | ---: | ---: | ---: |
| 255 | 1536 | 1527 | 684 | 6 |
| 511 | 3072 | 3058 | 1364 | 14 |
| 767 | 4608 | 4592 | 2048 | 22 |
| 991 | 5952 | 5933 | 2644 | 29 |
| 1023 | 6144 | 6124 | 2728 | 30 |
| 1151 | 6912 | 6892 | 3068 | 34 |

The VC recorded 4608 aggregate header acknowledgements. PTC sampling can repeat a validator. For every slot, the publication count matched the number of distinct assigned validators. The first two epochs came from genesis SSZ. Later assignments and dependent roots agreed across all three duty APIs. The VC logs show counts per slot and cannot independently identify each recipient. The only PTC acknowledgement at or beyond 1500 ms was at genesis, at 1648.097 ms. Every acknowledgement fell within the two second slot. Response times give an upper bound on publication time. The evidence cannot establish that every send occurred before 1500 ms.

The signing snapshots at preference receipt slots 79 and 1166 passed all 1344 record comparisons. No conflicting signature refusal or negative publication appeared. Slot 1024 had a full merge at 253.434 ms and a PTC acknowledgement at 298.743 ms.

## EL cadence and recovery

All 767 batches passed, with 1534 requests per version. The first started 1.911 ms after genesis and the last finished 2230.938 ms before the window closed. Minimum four way overlap was 107.653 ms. The largest gap on any individual stream was 3012.310 ms. The intervals after batches 150 and 151 were 3004.881 and 3000.005 ms. All 3068 requests completed entirely within the voting window.

| Milliseconds | Median | p99 | Maximum |
| --- | ---: | ---: | ---: |
| Consecutive batch starts | 3004.455 | 3010.433 | 3012.170 |
| First send to last verification | 471.365 | 1771.202 | 2328.350 |
| v6 send to proof | 322.735 | 952.415 | 2291.982 |
| v7 send to proof | 322.788 | 966.444 | 1951.954 |
| v6 local check including wait | 5.218 | 14.447 | 1600.698 |
| v7 local check including wait | 5.182 | 12.707 | 1376.316 |

Each injected failure targeted the local verifier child of the producer after checking its parent and executable. The coordinator recorded no failed dispatch. The producer recorded exactly four replacement processes. In batch 149 one v7 request had already completed when the worker stopped. The second v7 request triggered recovery. Separate paired tests exercised two simultaneous checks after each type of fault on both versions.

| Slot | Fault | Batch | Longest affected check in ms | Batch completion in ms | Next start interval in ms |
| ---: | --- | ---: | ---: | ---: | ---: |
| 58 | v6 exit | 40 | 809.968 | 1072.826 | 3000.094 |
| 222 | v7 suspension | 149 | 1376.316 | 1771.202 | 3003.347 |
| 425 | v6 suspension | 284 | 1600.698 | 2328.350 | 3004.764 |
| 515 | v7 exit | 345 | 780.685 | 1007.409 | 3000.744 |

Across ten competing Metal workloads the physical device utilization median was 100% in every window. Of 642 samples after the initial 700 ms of each window, 543 reached 95% or more. No device recovery counter increase was observed. The small live Silver proofs used 32 child references and 64 trees. Independent competing work supplied additional GPU pressure.

Nine coordinated pauses stopped the coordinator, four service workers, two sidecars, three geth nodes, three Silver nodes and the VC. Host and guest pauses overlapped for 125.113 to 350.970 ms. Nine interrupted polls were logged and the VC recovered. The kernels, clocks, local producer and competing Metal work continued. These measurements cover this host and workload. They provide no guarantee under a frozen OS, sustained device failure or a pause longer than a duty window.

## Regression checks and reproduction

Eight verifier tests cover capacity, queue expiry, failure after a partial reply, fragmented responses, shared deadlines, rejection, malformed acknowledgements and the loss of two workers. The 12 audit tests include a stalled stream hidden by the other callers. The 14 handoff tests, 10 adapter tests, 32 coordinator tests and two sidecar tests passed. Release Clippy passed with warnings denied. Each VC mode passed 105 tests. The pinned Silver suite passed 225 tests including both real prover cases.

The real Metal service checks covered reserved dispatch while v6 was stopped, v7 queue expiry, CL reconnection with the EL listener full, two tenants across eight streams, invalid proofs and full child replay. The EL regression covered the P0 and configuration packages, targeted 8288, LIV3 and PIP3 tests in six packages and the historical pq8288 module.

After the network stopped, both independent Metal replays reached 1500 positions on each of five first reads. The early tight replay used 51 merges, 46 child references and 120 trees. Late arrivals with `predict-distribution` used 59 merges, 54 references and 151 trees. These separate replays used a 7200 ms read window. The live network used six positions per two second slot.

To repeat the checks, use the tested leanVM-gpu checkout and set `LOGS` to the private evidence directory named in the index. The index contains hashes for 83 artifacts. The signing material stays outside the report. For a new run, follow `gpu/silver/README.md` and use fresh isolated signing state. The command below assumes the existing signed EL fixture and the running isolated experiment with its own genesis.

```sh
python3 -B services/profiles/mixed.py "$EL_SOCKET" "$RECORDS" --region "$REGION" --backend metal --warm --start "$GENESIS" --stop "$((GENESIS + 2304))"
```

The offline checks below use the captured genesis. The three JSON outputs reproduced the stored results byte for byte.

```sh
python3 -B gpu/silver/audit.py 1151 --logs "$LOGS" --ptc "$LOGS/ptc.json" --two-second-genesis 1797532064 --reserved --mixed
for run in replay late
do
  python3 -B gpu/silver/audit.py 1500 --replay "$LOGS/$run-events" "$LOGS/$run.log" "$LOGS/$run-server"
done
```
