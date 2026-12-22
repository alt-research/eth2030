# Public8288 v6 CUDA service comparison

The experimental v6 prover returned 4,096 signatures in a median **5.730 s** on two Tesla P40s and one RTX 2080 Ti. All three returns exceeded four seconds. Keep the default installation and the release candidate unchanged.

## Scope and compatibility

The [capture](p1-gpu-compare.json) records the workers, actual process hashes, environment, per-device transfer probes, GPU observations and 24 service results. Compare it with the [original capture](p0-gpu-compare.json) and [P0 workload](p0-gpu-compare.md). The workload reuses public signed records. No live signer, validator state, SDK022, legacy transaction path or fork configuration participated.

The review used the leanVM-gpu optimization matrix at `origin/gpu-agg` revision `c3ad4ec4a` and the local aggregate-speed line. The ordinary upstream v6 worker uses legacy-f128. The distinct 6-port guest cannot substitute for v6. P7 uses policy-f128. The P11 and P13 workers have a different extension field, record size and scheduling switches.

The candidate is leanVM-gpu `2554692b7`. The v6 source remains `c61a17c43`. The adapter uses P7's pinned `2c5a2af0d` prover for NTT sweeps, constraint batches, device-resident GKR and OOD work, reusable buffers and lossless transport. It preserves the v6 guest, verifier, transcript, CPU nonce search, emitted evaluation order and original witness words. The P7 nonce hook and Keccak reconstruction are incompatible with that layout. The service uses 256 records per leaf, at most 16 children, and log inverse rate 2. The historical 2.959 s experiment used 512 records per leaf and log inverse rate 1.

All 24 proof digests, sizes, public input digests and claim digests match the original profile and trial. The unchanged original workers independently verified every root. Each profile keeps its own proof bytes. The GPU and CPU checks also cover the upstream v6 fixture, recursive selection, incorrect claims, guest mismatches and cross-profile rejection. The first development candidate emitted extra evaluations and failed verification. Only the version using the original v6 column selection advanced to fleet measurements.

## Three repetitions per cell

All times below are medians in seconds. Timing starts at leaf scheduling on open LIV3 sessions and ends after receiving the AGG3 root. The timer includes cross-host transport and child proof processing. Setup and a separate invocation of the original verifier are outside it. No leaf from an earlier trial is submitted for reuse.

| Signatures | P0 v6 | Candidate v6 | P0 v7 | Same v7 worker with fleet tuning | Independent v6 verification |
|---:|---:|---:|---:|---:|---:|
| 512 | 4.825 | 1.730 | 1.970 | 1.546 | 1.767 |
| 1,024 | 4.720 | 1.798 | 1.777 | 1.537 | 1.719 |
| 2,048 | 8.895 | 2.842 | 3.407 | 2.681 | 1.767 |
| 4,096 | 18.617 | 5.730 | 6.325 | 5.208 | 1.668 |

The three v6 returns at 4,096 were 5.739, 5.730 and 5.724 s. The middle result spent 4.584 s on leaves and 1.147 s on the root. The 3.25-fold improvement combines prover and fleet changes. The v7 control also improved with the fleet changes. Closing the remaining v6 to v7 gap alone would still leave the batch above four seconds. The next target is concurrent leaf throughput and root cost. A separate incremental benchmark should report the preparation lead time.

## Transfer and scheduling

Each probe sent one fixed 256-record leaf to LPW1 four times per mode. The table uses the median of the last three. Each device produced the same proof across modes. The original verifier checked the result. The automatic policy uses link width times maximum speed and selects direct transfer on all three boards.

| Device and link | Automatic | Direct | Packed | Fleet choice |
|---|---:|---:|---:|---|
| P40, PCIe ×2 | 1.693 | 1.695 | 1.323 | Packed |
| P40, PCIe ×16 | 1.117 | 1.100 | 1.118 | Automatic |
| RTX 2080 Ti, PCIe ×16 | 0.621 | 0.629 | 0.643 | Automatic |

Both profiles ran with two workers per coordinator. The first uncapped trial exhausted device memory on the 2080 Ti during the recursive root. An earlier startup attempt also saw an EOF before both remote listeners were ready. No partial trial enters the matrix. Pool caps per worker were 3,072 MiB on the P40s and 1,536 MiB on the RTX, with pinned host pools of 512 and 768 MiB respectively. The RTX also had unrelated allocations. Device memory peaks include all processes. These caps bound cached buffers. Active allocations require additional space.

The client assigns one leaf at a time to each session and estimates tail completion from observed durations, preserving input order for the local RTX root. The narrow P40 alone forced packing. Both direct links used pinned uploads. All cards reported committed word reuse, constraint forms and evaluations, Keccak and OOD device work. Counter maxima come from cumulative reports across workers on each device. They are evidence of execution, never additive totals. The recorded Rayon settings do not establish a CPU quota. LPW1 initializes its own pool with automatic sizing.

## Reproduction

Use the original P0 bundle, public batch and isolated TLS setup. In the GPU repository follow the experimental v6 instructions in `gpu/protocols/README.md`. Keep the exact P0 v7 build for the control. Qualify it with the candidate v6 in an isolated registry. The measured staging directory was named `target/protocols-p1`. The launcher's explicit `LEANVM_V6_CUDA_POLICY=1` root is `target/protocols-v6-policy`. Both registries must have the captured digest when reusing these binaries.

Run the original coordinator and sidecar binaries using the commands and worker settings in the capture. Use new private test identities. Wait for the four ready workers and the listener on each device. Pass the sockets in narrow P40, wide P40, RTX order. Place the GPU checkout's services/profiles on PYTHONPATH. The comparison script loads the original client from the P0 bundle.

```sh
export PYTHONPATH="$GPU/services/profiles"
region=$(python3 -c 'print("01"*32)')
python3 -B "$DEV/gpu_compare.py" "$BUNDLE" batch "$region" s0 s1 s2 \
    --p1 "$GPU/target/protocols-v6-policy/cuda-qualified.json" --rounds 3 >matrix.jsonl
```

The client checks local registry pins. Independent process inventory binds the workers on each host. This is a service benchmark. Builder inclusion, Silver duties, finality and the five-second mixed-load gate require separate devnet runs.
