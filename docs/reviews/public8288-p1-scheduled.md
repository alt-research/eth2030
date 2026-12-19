# Scheduled public 8288 aggregation

20 December 2026 · [Measurements and digests](public8288-p1-scheduled.json) · [P0 controls](public8288-user-sweep.md) · [Pinned profile](../../pkg/research/public8288/profile.json)

## Scope and operating limits

The [P0 signed workload](public8288-user-sweep.md) uses 1,024 independent wallets and the existing v6 statement and 90-byte dependency encoding. These experiments reuse the same signed public corpus and 64 previously verified Mode 1 groups. Every network generates fresh consensus test keys. Only EL2 receives the RPC submissions. EL1 must independently admit every group via p0dep/1.

Scheduling requires the independent P0 genesis, persistent storage, the existing experimental public flags, a LIV3 or PIP3 session and the additional `--public8288.scheduled` flag. The switch defaults to off. SDK022, legacy 8288, validator signatures, fork selection, the P0 lock and Lighthouse code are unchanged.

* The pool coalesces bursts for 350 ms, bounded at four seconds. Each scheduled runner retains at most 16 verified nodes in memory. Recursive requests use at most 16 children. Direct records are sorted and prepared in chunks of at most 256. Finished intermediate nodes survive a later failure in the same process. The tree itself is disposable on restart.
* Speculation operates on immutable inputs outside the pool lock. Final selection preempts it. Live, sealed inputs must cover every selected statement before a cached subtree can substitute for inputs. Only the prover may remove claims from a retained proof. Exact hits are verified locally. No cache entry grants transaction authorization.
* For optional dependencies, the Builder reserves 200 ms before the earlier of the slot timestamp and caller deadline. Below one second of remaining proof time it skips optional work. Otherwise the cold budget grows from one to five origins in 300 ms steps. A compact prepared selection can carry up to 64 origins. This is a scheduling heuristic. A timed-out or unavailable attempt rolls back before a rebuild without optional dependencies. Rejection and caller cancellation propagate. Mandatory inclusion lists bypass this optimization.
* The scheduled pool and journal accept 1,024 active transactions across wrappers. An individual wire wrapper still has the 256-transaction limit. The local journal retains its previous schema and recovery checks. Drain the active inventory to at most 256 before disabling scheduling. The prior reader refuses an oversized journal without rewriting it.

## Diagnosis and rejected trials

P0 requested payload preparation about 1.33 seconds before the slot. On the dense first slot, approximately 1.91 seconds of aggregation and another 0.45 seconds of EL persistence left little opportunity for timely publication. Lighthouse recorded five delayed or late broadcasts in the two previous captures. P1 passes the existing Lighthouse lookahead option explicitly in the test harness. The deadline checks stay enabled.

Three unsuccessful preloads are retained with separate genesis roots, log hashes and signing histories. They are excluded from passing totals.

1. P40 B, `p1preload` at `d8903832`. Only 44 of 64 originals reached the peer. The last proof landed at slot 36. A four-item queue could fill when admission and journal writes lagged the 100 ms scheduled relay. P1 now permits up to 64 smaller queued packets while retaining the original 8 MiB queue budget per peer. A full queue still fails closed. The first capture did not log the exact disconnect reason.
2. P40 A, `p1fixed` at `b391b723`. All 64 groups reached EL1, but periodic announcements triggered competing subset proofs. The fourth selection spent 1.258 seconds waiting for the prover and hit the deadline. The observer timed out with 822 of 1,024 receipts finalized. There were 21 optional rebuilds, including 20 deadline errors. On a draining pool P1 now defers repeat pruning of IDs already sent or received on that connection. Removed IDs are forgotten on the next observed snapshot. A new peer or unseen subset can still trigger a prune. After 30 seconds without a decrease normal retry resumes. This suppression uses overall pool progress, so unrelated decreases can also defer redundant sends.
3. P40 B, `p1drain` at `57b9af6b`. The peer spent 1.131 seconds persisting its first block. A speculative build on the old parent lost its inputs during the head update. A new build for the correct parent succeeded in the same slot. All 26 proof slots finalized, but the audit rejected the one optional rebuild. The second P40 A capture with that binary, `p1confirm`, had zero rebuilds. The final preloaded configuration starts preparation 2.20 seconds before the slot, leaving 1.80 seconds for the preceding envelope and head update. Waves retain 2.65 seconds of lookahead for cold work.

## Controlled selections

The two Tesla P40 routes run independently. A uses two tenant endpoints for the two ELs. B uses a shared endpoint. Neither selection spans multiple GPUs. An RTX 2080 Ti serves the independent Silver chain concurrently. The experiment uses the existing CUDA service revision `9bcb4e2cc`. The initial local sweep precedes the journal and relay fixes. Its binary digest is retained separately. The repeat uses the final Go source at `48c54d0c` and drives the table below. Each route exercises 64 leaf proofs and 37 selections, including direct Mode 0, recursive Mode 1, and removal of every fourth transaction. Verification accepts the selected union and must reject each pruned proof for its old union.

| Users | Recursive proof bytes | Added recursive preparation (s) A / B | Final selection (ms) A / B | Prune 25% (ms) A / B |
|---:|---:|---:|---:|---:|
| 16 | 168,272 | 0.000 / 0.000 | 809.673 / 798.543 | 752.641 / 748.603 |
| 32 | 182,408 | 0.000 / 0.000 | 1018.370 / 864.782 | 1008.110 / 856.868 |
| 64 | 209,048 | 0.000 / 0.000 | 1399.594 / 1221.145 | 1492.356 / 1317.796 |
| 128 | 216,128 | 3.749 / 2.632 | 15.479 / 8.948 | 850.770 / 621.880 |
| 256 | 200,048 | 4.060 / 2.910 | 8.687 / 9.127 | 936.470 / 669.676 |
| 512 | 185,984 | 7.557 / 5.286 | 11.762 / 15.736 | 839.489 / 612.098 |
| 1,024 | 197,944 | 13.310 / 9.187 | 13.601 / 16.122 | 945.333 / 886.480 |

The preparation column charges only work added at that width. The recursive 1,024-user step starts with an existing 512-user tree. Leaf generation, the independent check after selection and subsequent block processing are outside the 2.4-second final-selection timer. The 16-user recursive path uses a single existing child and can include a cold verifier start. The figures are individual runs, with no claim about a production percentile.

The repeat spent 53.409 / 51.750 seconds creating the 64 leaf proofs, then 28.675 / 20.016 seconds in the four recursive preparation steps. P0 took 26.912 / 18.287 seconds for the unprepared 1,024-user selection with leaves already available. Moving the work earlier makes the final call short. A cold batch still takes multiple slots. The slowest final selection across all widths and modes on the repeat took 1.492 / 1.318 seconds. Each initial and repeat selection stayed below 2.4 seconds.

The 1,024-user recursive proof uses 197,944 bytes against 5,781,504 raw signature bytes (96.58% saved). The P0 recursive proof used 191,968 bytes. Removing every fourth transaction leaves 768 claims and 169,168 proof bytes. Direct preparation at 1,024 took 13.827 / 9.454 seconds and the final direct call took 11.088 / 18.029 ms. On this corpus the first observed gains were at 33 users for direct and 34 for recursive, with only 116 bytes saved at 34 for recursive. The same inputs on two routes do not establish a universal crossover.

## Finalized EL and Lighthouse results

Each run has two ELs, two beacon nodes and two validator clients, with four-second slots and eight slots per epoch. The observer checks ordered receipts, Engine bodies, historical envelopes, commitments, reconstructed statements and independent v6 verification. For each proof block the closed-capture audit also requires successful proof-only CUDA recursion, both Engine acceptances, local proposal and envelope agreement, matching gossip block and envelope at the other beacon node, and consecutive finalized checkpoints beyond the last proof slot. The audit rejects any optional rebuild, nonconsecutive proof slots, a local delay of 500 ms or more, Lighthouse delay warnings or a matching peer import outside the slot. The final preload audit also requires each EL to finish its own 64-group root before genesis.

| Capture | P40 | Finalized epochs | Blocks | Proof bytes | Savings | Aggregation p95 / max (s) | Local / peer block / peer envelope max (ms) |
|---|---|---|---:|---:|---:|---:|---:|
| p1pairs | A | 2–9 | 64 | 11,680,816 | -102.04% | 1.400 / 1.615 | 42.9 / 51.0 / 726.0 |
| p1dense | B | 2–4 | 26 | 5,031,120 | 12.98% | 1.903 / 1.912 | 40.4 / 53.0 / 1135.0 |
| p1confirm | A | 2–4 | 26 | 4,445,472 | 23.11% | 0.924 / 0.974 | 40.2 / 51.0 / 1173.0 |
| p1b | B | 2–4 | 26 | 4,446,496 | 23.09% | 0.980 / 1.004 | 37.2 / 49.0 / 1245.0 |
| p1a | A | 2–4 | 26 | 4,447,392 | 23.08% | 0.865 / 1.072 | 34.7 / 44.0 / 1203.0 |

The first two captures use two or five 16-user groups every eight seconds and gas limits of 1.40M and 2.06M. The other three preload all groups starting 110 seconds before genesis. Both final networks used the same Linux binaries and the harness at `48c54d0c`. The four full trees were ready 63.2 to 75.9 seconds before genesis. The final two trials had zero optional rebuilds and zero late broadcast warnings. Timestamps for gossip use UTC logs on the same host. Local API arrival, remote block reception and completion of remote envelope import measure different events. These two-node tests have limited peer fan-out.

The denominator is 5,646 signature bytes per included user. Proof bytes exclude transaction bodies, dependency metadata, transport, gossip, and preprocessing. A positive result measures signature replacement only. The 2.06M gas limit deliberately splits the preloaded batch across multiple blocks. The test measures a 1,024-user inventory, a separate 1,024-user proof benchmark and on-chain pruning into smaller selections. It does not establish one 1,024-user block every slot or public-network propagation.

## Silver and history checks

The separate two-second chain used three Silver nodes and 192 fresh validator keys. Slot 0 through 831 covered 4,992 of 4,992 scheduled positions on time. The three nodes agreed on every finalized checkpoint from epoch 2 through 24, with overlapping observations and matching ledger prefixes. Epoch 24 finalizes the boundary at slot 768. Later slots in the inclusion audit were still in the finality tail. The slowest measured CUDA response took 275.085 ms. The smallest measured margin was 201.333 ms. The Silver and Lighthouse chains ran independently.

All eight Lighthouse captures, including rejected trials, retained separate slashing histories. The two previous P0 capture manifests, 6,912 older Silver leaf files and 2,830 older evidence files were checked again. The new 192 signing histories were archived separately. No private signing material is published. The report includes the digests of the public workload and logs and the sanitized setups.

## Reproduction

Ten Go packages, five focused race suites, vet on the changed packages and 66 Python tests passed. The closed captures were checked again using the reporter at `ccb352f4`.

From `pkg`, use the [P0 prerequisites](public8288-user-sweep.md) with isolated service sockets, private working directories and fresh test keys. Generate one corpus for all routes. Retain the first 64 verified leaf rows as the shared groups file. Run the two sweeps concurrently in separate work directories.

```sh
umask 077
go build -o "$BUILD/workload" ./devnet/public8288
"$BUILD/workload" sweep-p1 "$BUILD/n.nupkg" "$SOCKET" 1024 \
    <"$CORPUS" >"$WORK/sweep.jsonl" 2>"$WORK/timing"
python3 -B devnet/public8288/sweep_report.py "$WORK/sweep.jsonl" "$WORK/timing"
head -n 64 "$WORK/sweep.jsonl" >"$WORK/groups"
```

Set the existing CUDA bundle, paired relay sockets, build and service paths, unused ports and an empty capture directory for each chain. Use the following additions for preload. For wave tests set `S3_MODE1_PRELOAD=0` and choose `S3_MODE1_WAVE=2` or `5`. Each observer must close successfully before the report.

```sh
export S3_FRESH_TEST_KEYS=1 S3_SESSIONS=pip3,liv3 S3_LOCAL_THREADS=2
export SILVER_8288_BATCHES=64 S3_MODE1_GROUPS="$WORK/groups"
export S3_SCHEDULED=1 S3_MODE1_WAVE=5 S3_MODE1_PRELOAD=1 P3_GENESIS_LEAD=150
TZ=UTC python3 -Bu devnet/public8288/run.py "$BUILD" "$SERVICE"
python3 -B devnet/public8288/finalized_report.py "$CAPTURE"
go test ./core/types ./core/pq8288 ./core/block ./core/public8288 ./core/dependency8288 \
    ./txpool ./node ./node/backend ./cmd/eth2030 ./devnet/public8288
go test -race ./core/dependency8288 ./core/block ./node ./txpool ./devnet/public8288 \
    -run 'Public|Schedule|P1|Sweep|Mode1|Journal'
python3 -B -m unittest discover -s devnet/public8288
```
