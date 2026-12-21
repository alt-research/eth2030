# Adaptive Public8288 pair trial

The [RC1 diagnosis](rc1-latency.md) linked 1,584 late transactions to selection pressure. The post-RC1 plan allows up to five work units on healthy routes. The observed 2.8 s planning window generally admits four cold inputs. Keep the limit at two under pressure and allow only exact hits during recovery probes.

## Deployment and local verification

The [deployment guide](../../operations/public8288-devnet.en.md) describes the explicit worker selection. We checked the running Linux executables through the process filesystem. Both coordinators matched `0f00ac8c`, both worker processes matched `edc4a882` and all four relays matched `5181e9ad`. The P40 with a two-lane PCIe link packed witnesses. The P40 with a sixteen-lane link used the ordinary transfer path. Each card ran one worker. No Silver workload ran on the RTX in these trials.

We used two disjoint sets per width, reversed cold and prepared order on the second set, and repeated on each card. Each pass used a new local runner, a running remote service, pre-signed groups of 16 and independent local verification. Times below are ranges in milliseconds. A prepared final can reuse a local proof. Preparation consumes additional GPU time and can run on both Builders.

| Inputs | Users | Cold final | Background preparation | Prepared final |
|---:|---:|---:|---:|---:|
| 2 | 32 | 576–923 | 533–703 | 19–21 |
| 3 | 48 | 775–836 | 517–563 | 510–630 |
| 4 | 64 | 821–919 | 1,186–1,248 | 621–701 |
| 5 | 80 | 879–1,285 | Outside speculative policy | — |

The 28 roots passed verification. Two-input proofs still cost 182,952–183,496 bytes for 180,672 bytes of raw signatures. Preserve the normal wait for a third group and the bounded due-time exceptions. Healthy routes can now stage two to four complete disjoint leaves within the existing lease, gas and age checks. The five-input trial measures recursion only. It does not imply that 80 users fit at genesis gas.

## Cold restart during preemption

In the first live run a foreground selection interrupted an in-flight native verification. The previous cancellation callback killed the local process. The next selection took 1,864,042 µs for input validation and 819,579 µs remotely, triggering a capacity reduction. The controller now permits up to 80 ms to drain one verification frame on explicit speculative pair displacement. A completed canceled response cannot authorize a proof or cache insertion. A stall retires the process. Rejection, malformed frames, transport loss, ordinary cancellation and deadlines keep their failure semantics.

Ten injected displacements during real native verification kept the same process. Subsequent verifications took 11,722–12,876 µs. Separate child-process tests cover rejection, malformed responses, shutdown and a stuck worker. Both live route recovery and partner handoff tests passed. A local job number connects pair timing to the verified subtree. Only explicitly displaced speculative work is counted separately in tenant health.

## Replaying the closed RC1 load

The replay verifies 2,048 original leaves and checks all transaction IDs against each capture. It runs the Go economic planner with empty preparation caches, equal-fee arrival order, the original producing node, its local arrival timestamps and measured gas limits. For previously empty slots the model uses genesis gas and a 200 ms reserve. Age is rebased to the current three-second floor. The peer import offsets are held fixed. This isolates selection and omits execution, repricing from new proofs, GPU contention and new propagation times.

| Pattern | Users selected | Over 12 s | Maximum modeled wait |
|---|---:|---:|---:|
| Sparse | 32,768 | 0 | 7.974 s |
| Staggered | 32,768 | 0 | 8.004 s |
| Irregular | 32,768 | 0 | 10.363 s |

Run from the EL checkout. Supply the original captures, the sealed JSONL corpus and the pinned native package. The trace directory must be new.

```bash
python3 -B docs/reviews/pr-209/rc1_latency.py "$SPARSE" "$STAGGERED" "$IRREGULAR" \
  --planner-directory "$TRACES" > "$RUN/observed.json"
cmp "$RUN/observed.json" docs/reviews/pr-209/rc1-latency.json
cd pkg
P3_PLANNER_CORPUS="$GROUPS_FILE" P3_PLANNER_TRACES="$TRACES" P3_RECOVERY_PACKAGE="$PACKAGE" \
  go test -count=1 -v ./devnet/public8288 -run '^TestPublicPlannerReplay$'
P3_DRAIN_PACKAGE="$PACKAGE" go test -count=1 -v ./core/public8288 -run '^TestLivePairVerifierDrain$'
```

## Live scope

Both trials used fresh isolated validator sets, two ELs, two Lighthouse nodes, two VCs and the same 32 sealed groups with irregular seed 8288. The EL slot was four seconds. The [capture summary](adaptive-pairs.json) records the source, binary and log digests. These runs do not qualify all three 32,768-user workloads with concurrent two-second Silver duties. The public launch gate stays closed.

| EL | Max validation | Max aggregation | Max build | Max send to peer | Net proof savings | Capacity reductions |
|---|---:|---:|---:|---:|---:|---:|
| `3555a254` | 1,864 ms | 2,737 ms | 2,760 ms | 10.190 s | 487,864 bytes | 1 |
| `d53c7b60` | 54 ms | 942 ms | 965 ms | 10.184 s | 498,392 bytes | 0 |

Each chain finalized epochs 2 through 4 with 512 distinct users, 13 proof blocks and 11 cross-group blocks. Neither exceeded five seconds per final aggregation or twelve seconds to the peer. Both had 176 users above eight seconds. Both used one 64-user block, six 48-user blocks, four 32-user blocks and two 16-user blocks. In the second run the preparation completed before the competing selection, so the ten forced interleavings provide the direct regression check. The maxima from these two runs cannot establish a sustained speedup. The temporary relays, GPU services and tunnels were stopped. Both signing histories and closed captures remain on the client host.
