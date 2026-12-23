# Overlapping child preparation with fresh leaves on four T4s

**The two-second target remains open.** The v6 root can consume independently prepared child work. The time before Guest execution shrank, while most of the request still ran after the last leaf. Keep the RC3 deployment and client defaults unchanged.

This is a private direct LPW1 experiment. It uses the same v6 Guest, leaf shape, output encoding, proof rate, checked inputs and pinned F128 CUDA donor as the [power trial](../t4-power/STATUS.md). No earlier proof, signature cache, speculative output, devnet state or new signing operation contributes to a fresh request. The measured worker is isolated from the running operator network.

## What overlaps

The pinned verifier returns a summary after checking an execution. The original child decoder discarded it. Later the prover walked the same transcript to recover that summary for the guest witness. The private worker keeps the result of full verification until it can build the child hints. It can also compute the fresh bytecode point's row sums while other leaves are still running.

1. On completion of a leaf the dispatcher saves it in its original position. It sends the first N completed frames to a private socket on the future root owner. Each frame includes a generation, slot, statement and proof. The preparation threads run outside the prover pool. They can contend with ongoing leaf work, including through the pool's dispatch lock.
2. A child must pass the original claims ordering, execution verification and deferred-value checks. Only then can the worker derive the witness and optionally the fresh row sums. The new fields belong to the in-memory proof object. The wire format still contains just the deferred claim and the proof.
3. After all leaves return the dispatcher sends the complete ordinary root request. A prepared child is usable only for an exact byte match at its position in that generation. The one-shot data is shared through the proof object's clones, checked against the parent-computed public input and consumed at most once. Changed input discards it. Missing work follows the regular full verification path. The ordinary transcript replay remains available when preparation is absent.
4. The root still establishes complete coverage, reconstructs the ordered public inputs and batches fresh and carried claims. This batch absorbs the ordered child data before deriving its challenges. In this implementation the Guest trace, root Commit, bus proving and PCS opening follow that dependency. Neither a partial root commitment nor an early GPU opening is treated as valid. GPU 3 owns the root, GPU 1 assists eligible Keccak work and GPU 2 assists PCS opening. Every result passes the worker's own proof check and an independent CPU verifier.

## Sixteen leaves of 256 records

Each sequence starts fresh workers. The first eight requests use disjoint previously signed records from the same 32,768-user corpus. The same eight inputs are compared across schedules. Every request rebuilds all 16 leaves and one root. A ninth fixed reference is included in validation and excluded from the latency columns. Timing includes dispatch, the 300 ms second-lane offset, all proving work, checks in the worker and the reply. It excludes input preparation, starting the processes and the independent CPU check after receipt. The first measurement includes lazy initialization.

The table follows execution order. Other than first response, each timing is a separate median of requests 2 through 8. The lead-in runs from the start of the root worker request to the start of Guest execution, including checking missing children and assembling the parent inputs. Ready counts include the ninth control. The numerator counts acknowledgements observed before the last leaf returned and the denominator counts attempted preparations.

| Mode | First s | Warm leaf s | Warm root s | Total s | Warm range s | Lead-in ms | Ready | Hits |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 12 with hints and sums | 7.273 | 3.354 | 1.277 | 4.716 | 4.561–4.816 | 59.4 | 108/108 | 108 |
| No preparation | 7.585 | 3.447 | 1.368 | 4.834 | 4.704–4.989 | 90.0 | – | 0 |
| 12 with hints | 7.679 | 3.552 | 1.378 | 4.957 | 4.898–5.109 | 71.4 | 108/108 | 108 |
| 12 with checks only | 7.731 | 3.654 | 1.474 | 5.149 | 4.994–5.321 | 89.1 | 108/108 | 108 |
| On-demand hints and sums | 7.897 | 3.714 | 1.410 | 5.140 | 5.035–5.330 | 71.8 | – | 0 |
| No preparation again | 7.565 | 3.714 | 1.463 | 5.165 | 5.039–5.507 | 90.3 | – | 0 |
| 15 with hints and sums | 7.649 | 3.661 | 1.326 | 5.037 | 4.887–5.180 | 56.3 | 135/135 | 135 |

All 56 fresh-input measurements exceeded two seconds. These represent seven schedules over eight distinct fresh cohorts. All 63 roots including the controls matched the reference proof length and SHA-256 and passed independent CPU verification. All 63 roots retained the checked six-way child-loop merge with no serial retries.

The initial serial comparison took 90.0 ms before Guest execution. Preparing just the checks early still took 89.1 ms. The witness and row-sum path without early submission took 71.8 ms, and advancing 12 of those jobs took 59.4 ms. Moving work before the barrier and eliminating repeated work are distinct effects. This series is too small and the GPU clocks too variable to assign precise speedups to either.


In the 15-child run all 135 early submissions finished before the barrier. The median lead-in fell to 56.3 ms, only 3.1 ms below the 12-child run. Across the full matrix the parent reused 459 socket submissions, including the check-only group. Prepared summaries avoided 576 transcript replays across the four witness-enabled groups, including their on-demand children.

## Critical path

| Mode | Child checks and preparation ms | Execute Guest ms | Commit ms | Bus ms | Keccak ms | PCS open ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 12 with hints and sums | 33.9 | 149.4 | 376.9 | 194.7 | 95.8 | 268.5 |
| No preparation | 26.1 | 131.7 | 400.3 | 208.6 | 98.0 | 277.2 |
| 12 with hints | 30.0 | 134.4 | 425.5 | 226.6 | 99.3 | 293.4 |
| 12 with checks only | 26.2 | 133.6 | 478.5 | 224.7 | 103.1 | 309.1 |
| On-demand hints and sums | 45.4 | 129.3 | 447.4 | 215.4 | 103.5 | 306.9 |
| No preparation again | 26.5 | 133.1 | 461.5 | 221.6 | 103.5 | 322.2 |
| 15 with hints and sums | 31.4 | 131.2 | 418.8 | 213.9 | 100.0 | 287.3 |

The checked-summary path removes an extra transcript replay for each successfully prepared child. It does not avoid the corresponding full verification. Each early job's measured duration includes verification, preparation and contention. Jobs run concurrently, so adding their durations would overstate the time saved. The receipt includes both client acknowledgements and exact parent hits. Near the barrier a job can finish too late and its output will be discarded.

The first two groups reached median SM clocks of roughly 1,228 and 1,202 MHz during leaves. The two following groups measured about 1,118 and 1,093 MHz. All cards retained their 70 W limit. The measurements are consecutive on one machine. Changes in clock, host contention and run order preclude attributing all differences between total medians to the new code. The final wider preparation run followed the recovery checks on a single card.

Even the quickest warm leaf median was 3.354 s. Advancing all root work would still leave that leaf barrier above the 2 s objective. With the current 1.277 s root median from the same group, leaves have a budget of only 723 ms. More aggressive preparation cannot recover the missing seconds. The next decision should be based on isolated leaf throughput at sustained clocks, with the root's commitment and opening measured separately. The present evidence supports retaining prepared witnesses for experiments only.

## Verification and reproduction

* The qualified worker was built from leanVM-gpu `3a4b1b98a577c79a9b6e11e6426eaae81e68364c` with `python3 -B gpu/protocols/t4_stream.py` in the existing isolated v6 policy setup. Four independent CUDA comparisons against CPU profiles 6 and 7 produced the registry in the [receipt](receipt.json). Subsequent worker repository commits add tests and initialize the test-only forged child without metadata. Comparing generated sources showed only the test fixture changed.
* Use the harness under `pkg/devnet/public8288`. Run `t4_peers.py` in packed mode with four rounds and `--work stream` for the fixed single and root replays. For the fresh sequences use `t4_timeline.py HOME TARGET OUTPUT --registry HASH --rounds 9 --checks 16 --pack-root --offset-ms 300 --fresh-pairs CORPUS CONTROL --peer PCS --wide-pcs --duplex duplex --placement fixed`. Append the work mode in `t4_stream_receipt.CASES`. Add `--early --ahead N` only where N is nonzero. The label serial disables advance submission and reuse of the verifier summary. The standard checked six-way child loop from the [split trial](../t4-split/STATUS.md) remains enabled throughout.
* Reconcile the private logs with `t4_stream_receipt.py FOLDER`. The checks bind each output to its reference, confirm the actual owner, devices, tree counts, helper participation, carry events, worker settings, root phase times and NVML sampling windows. No signed input or proof payload is included here.
* The private recovery test on the pinned root capture rejected a future generation, duplicate, invalid position, damaged proof, stale generation and a changed final child. It sent an incomplete socket frame, tested a valid child at the wrong index and restarted with prepared work outstanding. The worker accepted only the matching slot, recovered after rejection and returned three independently CPU-verified roots identical to the reference. The paired-lane test verified six leaves with two rejected requests. The pipeline rejected 24 malformed batches and produced six matching valid replies. The serial and parallel child-check tests agreed.
* Local validation passed 232 public8288 tests, 37 GPU protocol tests and 28 profile tests, including the Rust harnesses for cloned preparations, changed inputs, pairing, and the earlier child-generation checks. The local source comparison used the pinned v6 archive. CUDA builds and executions ran on the dedicated remote host.
* The original timing runs used the harness from eth2030 commit `1925c6be` on branch `codex/t4-v6-stream`. Use the complete branch for the separate recovery test and receipt generator. No operator release or default path was updated.
