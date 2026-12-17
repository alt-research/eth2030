# Silver under concurrent EL traffic and Metal contention

## Findings from the review

1. **Important.** In the [previous build](public8288-s4-isolation.md), `services/profiles/src/main.rs:129` gave one connection to each accept thread for the lifetime of its session. Long lived EL connections could occupy every thread before a disconnected Silver client reached the reserved scheduler. The optional `--silver-listen` now splits the original thread budget across two listeners. The test fills all EL sessions, reconnects Silver and proves twice. The two ports reject each other's profile. Both use the existing mTLS policy. Only duty relays should have access to the dedicated address. A client that reaches that address still consumes a connection before the profile check.
2. **Important for qualification.** The earlier `gpu/silver/audit.py:204` assumed a serial EL producer. Two sessions can both report sequence one. Counting the same result twice or sending four requests serially could give a misleading concurrency claim. The mixed check now reconciles the multiset of sequence numbers and proof digests against independent client checks, requires four requests in flight at the same time in every batch, checks both profiles and distinguishes full from boundary calls. It rejects missing receipts, cross slot acknowledgements and unmatched dispatches.
3. **Preexisting.** The test verifier in `services/profiles/verification.py:9` starts a process for every proof. The original four stream run kept this behavior. Slow checks delay the next batch. The optional `--warm` on the load generator retains one independent local verifier per guest. Wrong claims and foreign proofs must fail, followed by a successful check on the same process. The duration measurements below include the original slower path. A separate replay measures the warm path.

No signature, statement, proof format, verifier rule, consensus deadline, SDK022 behavior, historical 8288 configuration or [P0 profile](../../pkg/research/public8288/profile.json) changed. No changes to the guest, formal statement or historical signer records were needed. The [index](public8288-s4-pressure.json) records source, binary and private evidence digests. The proving node uses the [pinned Silver base](https://github.com/gattaca-com/pq-silver/tree/1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8) with the same adapter and pacing changes as the previous run.

## Experiment

A fresh independent genesis used 192 fresh keys. The guest ran three geth nodes and three Silver nodes, including two stock proof verifiers. CPUs 0 through 2 hosted the nodes. CPUs 3 through 5 served the VC and four signer tiles. The guest had 12 GiB RAM without swap. Keep both VC flags from the previous qualification, one persistent directory for delivery and leaf records, and the 700 ms payload lookahead. The controlled network has a six position committee. Signing material covers slots through 1023. The run ends with room for two inclusion slots, ledger collection and a controlled stop. It does not test key rotation.

One physical Apple GPU hosted all provers. The coordinator used `--gpu-slots 2 --reserve-silver --max-sessions 8 --silver-listen 127.0.0.1:39448`, a qualified Silver worker and four Silver threads. Each sidecar used its own certificate. Four EL sessions occupied all four regular connection threads. Two v6 and two v7 producers started together with 16 signed records each, rotated through 128 records and checked every response locally. This is proving service traffic alongside geth. It does not demonstrate public 8288 transaction inclusion. The Silver stream stayed live across the entire voting interval.

A separate compute workload submitted short Metal command buffers with at most two outstanding. It checked the thermal state on each iteration. The AGX device counter was sampled about every half second. Each window excludes its first 700 ms from the device utilization statistics. These samples include the whole device. Command buffer durations are timestamp spans and may overlap. The synthetic workload makes saturation independent of the number of trees in small live Silver proofs.

At seven slot boundaries a controller suspended the coordinator, two sidecars, four worker processes, three geth nodes, three Silver nodes and the VC. Both controllers checked process identities and stopped states, then resumed their own processes. The overlap below is the intersection of the host and guest stop intervals using their wall clocks. The test simulates a scheduling pause across all fourteen processes. The operating systems, clocks, monitor and competing Metal workload kept running. It does not test a frozen kernel, suspended laptop, storage failure or physical device reset. Missing an entire signing window cannot be repaired retroactively.

## Voting slots 0 through 991

The chain passed the voting and finality checks over 33 minutes and 4 seconds. The independent EL producer missed its five second batch interval target 2 times. The combined command returns a failure for that target. Keep the voting result separate from the EL cadence verdict.

| Check | Observed |
| --- | ---: |
| First read positions including genesis | 5952 / 5952 |
| Distinct voting positions in the earliest canonical blocks | 5952 / 5952 |
| Aggregate header acknowledgements | 3968 / 3968 |
| Payload acknowledgements against distinct assignments | 5936 / 5936 |
| Canonical proofs matched to the service and both stock peers | 992 / 992 |
| Matching consecutive finalized epochs | 2 through 29 |
| Healthy node observations | 2412 / 2412 |
| Four stream EL batches | 657 |
| Verified EL calls including boundary calls | 2628 |
| Verified EL calls wholly inside the window | 2624 |

All three nodes agreed on the ledger through block 993. The votes point to the matching canonical root and all six positions were present at the first possible inclusion two slots later. The JSON field `first_read_votes` excludes the six genesis positions. Each finalized root matched the canonical header at the corresponding epoch start. The last head blocks had yet to finalize. Live proofs referenced 32 children and reported 64 Metal trees. Small committees often need no device tree work.

The PTC comparison uses distinct assigned validators per slot. The genesis SSZ covers the first two epochs. Later assignments matched across all three duty APIs. HTTP receipts bound publication times and cannot distinguish senders within a batch. The latest genesis PTC receipt came at 1746.008 ms. This is later than the 1500 ms fallback trigger in the pinned client. The observation establishes in slot acknowledgement only. It cannot establish a send before that trigger. The exact per slot counts, six ordinary publications, four aggregate headers and one advance preference per future slot were checked separately.

## Pressure and recovery

| Slot | Common stop in ms | Local import in ms | Last vote receipt in ms | Complete merge in ms | Resume to merge in ms |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 125 | 131.029 | 182.529 | 322.893 | 426.412 | 274.274 |
| 222 | 182.21 | 239.944 | 371.469 | 479.287 | 277.484 |
| 421 | 236.608 | 272.197 | 469.725 | 586.02 | 330.531 |
| 425 | 276.711 | 337.904 | 510.139 | 611.042 | 309.506 |
| 540 | 305.214 | 354.102 | 535.856 | 656.715 | 331.511 |
| 710 | 320.173 | 374.755 | 529.799 | 839.841 | 494.59 |
| 882 | 350.933 | 396.069 | 617.906 | 842.38 | 466.382 |

The eight pressure windows totalled 270.0 seconds. In 472 of 499 samples device utilization was at least 95%. The minimum window median was 99%. Device recovery count increased by 0. No guest swap was in use. The minimum observed available guest memory was 3085944 KiB.

The slowest complete merge took 842.38 ms, leaving 357.620 ms before the first 1200 ms deadline. The genesis merge took 748.85 ms against a cold limit of 1000 ms. The VC logged 6 interrupted polls when resumed and kept driving the beacon link. No VC restart was needed. A 388 ms block signature warning at slot 882 included the suspension. The VC recorded 0 negative publication responses, 0 conflict refusals and 0 delivery pauses. Receipt snapshots at slots 79 and 1006 covered the same 192 key identities and 1344 checksummed records. Counters and duties never decreased. Unchanged populated duties retained the same root. This does not detect restoration of a whole older signing directory.

| Coordinator measurement | Calls | p99 in ms | Maximum in ms |
| --- | ---: | ---: | ---: |
| CL queue | 1034 | 0.469 | 0.783 |
| CL worker | 1034 | 283.263 | 507.429 |
| EL queue | 2628 | 765.159 | 2214.88 |
| EL worker | 2628 | 445.428 | 903.599 |

The queue timer includes hashing and admission. The worker timer excludes transport to the service and independent client verification. The CL dispatch sample includes work through the ledger capture. All dispatched calls completed within their service budgets. A separate instance ran the service regression suite alongside the network around slots 455 to 479, including the eight stream tests.

## EL batch intervals

The first four requests were already in flight at genesis. The first began 131.941 ms before genesis. The check separately counts requests wholly within the window and rejects a first batch completed before genesis. All batches showed four overlapping requests. The minimum four way overlap was 107.598 ms. The producer waited for independent verification of all four results before proceeding.

| After sequence | Time to next batch in ms | Idle after the last verification in ms |
| ---: | ---: | ---: |
| 150 | 5072.13 | 0.713 |
| 151 | 5482.632 | 0.617 |

The original auditor rejected the first batch because its start preceded genesis. Rechecking with explicit boundary accounting showed the cadence failure. The revised producer rechecks the start time after waking. The published report retains the failed five second cadence gate and the original producer hash. The maximum idle time after verification was 1701.753 ms. EL service time, local verification and batch interval are distinct measurements.

## Supplemental real device checks

A second coordinator instance on the same device exercised the shared and reserved paths. A paused v6 worker caused a short duty to expire on the shared path. On the reserved path the duty completed and a queued v7 request expired. Both EL profiles recovered. The tests covered worker replacement, reconnect, full child replay and eight simultaneous streams. The split configuration proved across a CL reconnect with all four EL connections occupied. Suspending the test coordinator and its workers for 350 ms expired a buffered request with a 150 ms absolute budget. The next valid request succeeded. The service rejected wrong claims and proofs for a different guest before accepting valid proofs again.

After the live chain stopped, a separate 44 second run with warm local verifiers completed 60 independently verified requests in 15 batches. The maximum start interval was 3010.761 ms. The median local verification time was 6.911 ms on v6 and 6.745 ms on v7. During a 35 second Metal pressure interval, 63 of 64 device samples reached 95% utilization. A concurrent early arrival Silver replay achieved five first reads of 1500 positions each. This result is limited to the replay. The long network run used the original verifier process per call. The late arrival replay ran separately using the same Silver service. Both use the pinned 7200 ms read.

| Replay | Scheduler | First reads | Merges | Reused children | Metal trees |
| --- | --- | ---: | ---: | ---: | ---: |
| Early tight with concurrent EL traffic | predict-merge-time | 7500 / 7500 | 43 | 38 | 104 |
| Late | predict-distribution | 7500 / 7500 | 57 | 52 | 148 |

## Compatibility and reproduction

The VC suites passed 105 cases per mode with pacing disabled, ordinary pacing and protected pacing. The pinned Silver suite passed 225 cases including the two real prover cases. The adapter passed 10 tests, the auditor passed 12, the coordinator passed 32 and the sidecar passed two. Release Clippy passed with warnings denied. The EL tests covered P0, configuration including SDK022, the targeted 8288, LIV3 and PIP3 paths and the historical pq8288 module. The serial 640 slot report from the previous build reproduced byte for byte. The earlier 420 slot prefix still verified. The original failed 985 slot run was left intact.

Use leanVM-gpu `8b69a06359c4fba621555aa0ecc37cb4d00732ea` for the runtime and auditor. The additional negative CLI tests at `f783ab7093b89c7f7d01ce397288a0fe63d53f22` exercise the same binary. See `gpu/silver/README.md` for the two listener setup. Run the commands below with `LOGS` pointing at the private evidence directory named in the index. The first command checks votes, timing, PTC and finality. The second adds the dispatch and producer checks and must report the two cadence exceptions and exit with status one on this ledger.

```sh
python3 -B gpu/silver/audit.py 991 --logs "$LOGS" --ptc "$LOGS/ptc.json" --two-second-genesis 1797528772
python3 -B gpu/silver/audit.py 991 --logs "$LOGS" --ptc "$LOGS/ptc.json" --two-second-genesis 1797528772 --reserved --mixed
```

All pressure and recovery settings are experimental. Physical contention can still delay both lanes. These results set no upper bound for other hosts or longer outages. Keep the dedicated listener and VC protection opt in. No claim of sustained performance at 1500 votes per two second slot is made.
