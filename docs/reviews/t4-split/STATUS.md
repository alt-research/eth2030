# Four T4s with independent child execution and two root helpers

**The two-second goal is still open.** All changes use private workers. The [receipt](receipt.json) binds the qualified worker, program, reference digests, proof sizes, counters, stage logs and timing samples. No RC3 deployment manifest, Guest, signed history, protocol default or persistent service changed. This is a direct LPW1 measurement. Network and Builder latency would be extra.

## Workload and comparison

Each sequence starts new worker processes with two lanes sharing one context on each of four Tesla T4 cards. Eight successive batches each use 4,096 disjoint, previously signed records from the 32,768-user RC3 corpus. Every request recomputes 16 leaves of 256 records and a 16-child root. A ninth fixed control follows. The independent CPU verifier checks the output, and the comparison requires identical input, proof bytes by SHA-256 and proof length against the stored control for each batch. No prior proof is reused. Only immutable program indices and device tables persist within a run.

The timer starts at the first leaf dispatch and ends when the root reply arrives. It includes the 300 ms delay before the second lane starts, input and child checks, proving, and the worker's proof check. It excludes input preparation, process startup and the independent CPU verification following the reply. The first request includes lazy initialization. Warm statistics cover distinct inputs 2 through 8. Medians for individual stages do not necessarily add to the median total.

| Run in order | First s | Warm leaves s | Warm root s | Warm total s | Warm range s |
| --- | ---: | ---: | ---: | ---: | ---: |
| Checked carry with GKR and PCS | 6.987 | 3.359 | 1.286 | 4.646 | 4.592–4.909 |
| Serial children with PCS | 7.259 | 3.482 | 1.444 | 4.938 | 4.899–5.160 |
| Checked carry with PCS | 7.250 | 3.504 | 1.391 | 4.911 | 4.857–5.452 |
| Checked carry with GKR and PCS again | 7.282 | 3.660 | 1.427 | 5.088 | 5.031–5.386 |
| Missing GKR endpoint with PCS | 8.175 | 3.800 | 1.485 | 5.317 | 5.079–5.454 |
| Checked carry with five-bit kernel and PCS | 8.278 | 3.855 | 1.587 | 5.384 | 5.219–5.699 |

Each row contains eight fresh-input requests plus one reference. The same eight cohorts were replayed across configurations. All 48 fresh-input measurements exceeded two seconds. All 54 root responses matched their references. The five carry-enabled sequences merged all 45 roots with 585 pending states forwarded and zero serial retries. The second two-helper run was slower than the serial reference, so the first run is insufficient evidence for a stable cross-card speedup.

Late driver sampling covered the subsequent replays and fault or narrow-window work. Of 394 card samples at 50% utilization or higher, 363 reported a software power limit and 0 reported a thermal slowdown. This sampling did not cover the first four complete sequences. It cannot establish the cause of the earlier variation. The last two sequences test correctness under different conditions and are excluded from speedup claims.

## What the child loop actually carries

The [previous trial](../t4-work/STATUS.md) stopped at a guard that combined two reasons for replay. Running that guard again in this build reproduces six held outputs, one rejected speculative walk and then serial execution. The successful trial executes iterations 0 and 1 normally, predicts the six ranges over iterations 2 through 14 and leaves the final iteration and suffix to the serial executor. The six segments report 2, 2, 2, 2, 2 and 3 pending Keccak states, with no outstanding free-value hint. The observations establish that each segment can complete independently. They do not establish that every output is subsequently consumed.

Each segment begins with an empty chain map. A read of another segment's token still fails. The original memory, cursor, hint and row checks must all pass before any pending lanes are published. The merge checks the written cell, its identity and the execution-local tag, rejects duplicates within and across maps, and extends the surviving map only after collecting the entire set. The serial suffix can now consume those tokens normally. Original row order, final Keccak ordering, proof generation and verifier are unchanged. A failed walk or merge discards the speculative execution and reruns serially, then disables further short speculation in that worker. No token map is cached across requests.

With the pinned child replay on one device the root Guest execution median fell from 223.129 ms with indices and bulk hints to 131.322 ms with forwarding. The independent profiled control measured 226.968 ms. These are execution-only timings from the last three of four requests per stage. In the carry replay root Commit still took 383.129 ms, PCS open 319.570 ms and bus proving 241.824 ms. Phase timings can overlap. The later host and guard replays experienced different device clocks, so their total request times are not a controlled GPU comparison.

## GPU work and remaining limits

GPU 3 owns the root and the transcript. During eligible reduction work GPU 1 rebuilds the prefix rounds and computes partial sums while the owner handles the suffix. During PCS opening GPU 2 performs the eligible split encodes. GPU 0 participates in leaf work. These are parallel operations within their respective stages. No claim is made that the two stages overlap. The root-only threshold covers the observed 174 tasks. The two runs consumed 201 and 206 helper sums covering 34,974 and 35,844 block contributions respectively. Both runs also opened 18 PCS splits without recovery. The counter named dual records both local streams being busy, independent of helper selection.

The [prior reduction matrix](../t4-fusion/STATUS.md) showed that expanding the full table was expensive. This trial instead keeps the same 47 product bits, handles the bit-24 boundary explicitly, and uses ten five-bit windows instead of eight six-bit windows. It removes the high-entry broadcast and masks but increases the window count and live accumulators. Nsight Systems measured the following single-leaf medians on the original and trial kernels.

| Kernel | Registers/thread | Threads/block | Skip ms | Skip µs/signature | Keccak reduction ms | GPU busy ms | Request ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Original | 96 | 320 | 117.439 | 458.75 | 259.496 | 473.553 | 858.810 |
| Five-bit | 128 | 256 | 128.515 | 502.01 | 267.250 | 484.504 | 880.061 |

Keep the original kernel. The single-leaf control also spent 123.973 ms on Commit, 114.591 ms proving the bus and 104.079 ms on PCS opening. Even eliminating the entire skip kernel would leave roughly 356 ms of observed device work per leaf under this profile. With the quickest measured root median of 1.286 s and the existing barrier, only 714 ms would remain for all leaves. At four leaves per GPU an even schedule would allow about 178 ms of device time per leaf if no kernels overlapped. This is a planning estimate, not a hardware lower bound. The remaining effort needs to cover the full leaf pipeline and root Commit and PCS costs. More helper scheduling alone has not demonstrated the required improvement.

## Failure handling and reproduction

The missing-helper run supplies an unbound private GKR socket name. It checks connection failure and owner fallback with zero accepted GKR results while all 18 PCS splits remain active. It does not simulate losing an established connection in the middle of a reply. The GPU peer uses the original ownership and permissions checks and the original local suffix recovery path. Neither a helper nor a failed speculative walk can replace the final independent proof check.

1. Use a dedicated idle four-T4 host. Build the isolated policy worker from leanVM-gpu revision `96875983a90abce0be40f95ac3665125a0cf61fd` with `python3 -B gpu/protocols/t4_split.py`. The later commits through `1a433e4cb` only add tests. Keep the pinned v6 source, F128 donor, CPU worker and v7 comparison binaries from the [preceding setup](../t4-work/STATUS.md). Run `gpu/protocols/check.py --backend cuda --profiles 6 7 --compare-cpu` on each card with private targets. Require the four matching registry hashes recorded here.
2. Use the private scripts in `pkg/devnet/public8288`. Run `t4_peers.py` for `--modes packed --owner 0 --helper 1 --rounds 4` and select `--work control`, `five`, `host`, `short` or `carry`. Profile control and five with Nsight Systems CUDA tracing and use `t4_stage_profile.py` on each SQLite export. These replays use fixed valid packets and are separate from fresh timings.
3. Use `t4_timeline.py HOME TARGET RESULT --registry HASH --rounds 9 --checks 16 --pack-root --offset-ms 300 --fresh-pairs CORPUS CONTROL --peer PCS --wide-pcs`. Select `--work host` for the serial reference, `--work carry` for the checked split and `--work combo` to add five-bit tables. For the two root-helper runs add `--duplex duplex` to carry. Use `--duplex missing` for connection failure. The adapter names and exact registry are in `t4_split.py`. The old service matrix rejects direct-only configurations.
4. Use `t4_split_receipt.py FOLDER` on the original private artifacts. The checked-in receipt contains aggregate timings, counters and file fingerprints. Raw inputs, private logs, CUDA traces and keys are excluded. Driver telemetry was sampled separately, outside the proof checks.

## Regression checks

* The CPU and CUDA profile comparison passed on all four devices for both v6 and v7. The direct results use v6 only.
* The swapped-lane run verified six leaves independently and rejected both invalid requests. The child test compared serial and parallel child checking, including malformed child inputs and a valid request after rejection. The pipeline test rejected 24 invalid batches and verified six valid replies.
* Local tests passed in the isolated worktrees. The public8288 Python suite ran 222 tests, the selected GPU protocol suite ran 31 with the pinned v6 source present, and the service profile suite ran 28. The protocol suite also ran two Rust tests and compiled a separate Rust harness using the inserted carry block. It checked a successful transfer and five failure cases including an existing parent token, a repeated child token, an unwritten cell, an incorrect cell ID and an incorrect execution tag. Each failure left the parent chain map intact.
