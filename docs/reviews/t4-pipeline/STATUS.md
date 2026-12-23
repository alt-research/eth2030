# Four T4 pipeline trial

## Scope and decision

Keep the registered RC3 deployment. The 300 ms second-lane offset was the best observed private configuration, with a 5.518 s median across seven warm fresh batches. First use took 9.286 s. No fresh batch met the two-second target. This small sample does not establish a sustained latency guarantee. The [trial receipt](receipt.json) includes build fingerprints, all service input and proof hashes, phase medians and device measurements.

These are private EL service trials. The persistent network, RC3 version lock, SDK022, legacy 8288, signing state and production defaults were untouched. The lab reused the original signed RC3 corpus. No signing keys were needed. The control retained the two-limb CUDA donor and the v6 Guest from the [previous qualification](../t4-kernels/STATUS.md). Both arms used log inverse rate 2, 16 leaves of 256 records and one root. The previous SM75 unroll experiment was excluded.

## End-to-end results

| Sequence | Trial | First use (s) | Warm reply median (s) | Leaf median (s) | Root median (s) | ≤2 s |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1 | Control | 9.495 | 5.981 | 4.304 | 1.659 | 0/8 |
| 2 | Parallel checks and live root placement | 9.518 | 5.884 | 4.214 | 1.705 | 0/8 |
| 3 | Same with 300 ms second-lane offset | 9.286 | 5.518 | 3.783 | 1.694 | 0/8 |
| 4 | Control replay | 9.674 | 6.149 | 4.480 | 1.714 | 0/8 |

The offset median was 7.75% below the initial control and 10.26% below the final control. Each median is independent. The offset includes the delay inside the timed request. All seven warm offset trials were faster than their matching non-offset candidate trials. The fastest fresh reply took 5.258 s. The main savings were in the leaf phase. The root improvement from extra verification threads did not reliably carry over to the full root latency. In the two candidate arms every device completed four leaves per batch. The client chose the root by the mean leaf service time across both lanes of a device. In the offset arm GPUs 1, 2 and 3 took two, two and four roots respectively across the eight fresh requests. Dispatch and assembly overhead between the leaf barrier and the root call was approximately 3 ms.

The controls bracket both candidates. Card clocks and execution order are confounders. The median busy clock range on the four cards was 1,140 to 1,230 MHz in the first control and 1,065 to 1,208 MHz in the offset arm. The timeline experiments ran between arms 2 and 3. This experiment combines parallel checks with adaptive root selection, so it cannot isolate the contribution of root placement alone.

Each arm has a new fleet of four loopback Revision 3 coordinators with two live sessions per device and four Sidecars. The first request includes proof initialization. Seven further requests each use 4,096 different users. A final ninth P1 reference validates the fixed input and proof digest. The service timer starts at dispatch of signed records and ends when the root reply returns. All 16 fresh leaf proofs and the root must increase CUDA work counters. CPU verification is required after each response and recorded separately. The timer excludes service startup, signing, network travel to a remote builder, transaction admission and block production.

The same 32,768 signers are used across arms for paired comparisons. Every run checks the reconstructed messages from the pinned RC3 workload tool against the original signatures. The checker requires equal input and proof hashes and byte counts, matching devices, verifier, v7 worker, client and service, and the expected per-arm v6 registry. No phased preparation, subtree cache or proof reuse enters these measurements.

## Attribution

Wall-clock medians below are milliseconds per request from two warm direct rounds per configuration. A leaf column summarizes 32 requests. A root column summarizes two. The instrumented control uses the original serial raw signature loop and eight child checks. The candidate uses two raw check groups and 16 child checks. The last configuration also forces witness packing.

| Phase | Control leaf | Candidate leaf | Packed leaf | Control root | Candidate root | Packed root |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Raw signature checks | 168.5 | 98.3 | 96.0 | 0 | 0 | 0 |
| Child proof checks | 0 | 0 | 0 | 48.2 | 25.8 | 25.2 |
| Guest execution | 247.4 | 220.6 | 257.1 | 229.3 | 229.0 | 229.1 |
| Witness build | 90.5 | 88.5 | 102.0 | 28.9 | 27.7 | 27.2 |
| First host upload starts | 592.9 | 516.6 | 568.4 | 410.6 | 388.1 | 357.1 |
| Host uploads, MiB | 440.2 | 440.2 | 169.0 | 667.0 | 667.0 | 210.4 |
| Host upload time | 66.1 | 69.9 | 24.9 | 70.0 | 70.3 | 25.6 |
| Commit | 244.2 | 234.6 | 263.0 | 446.9 | 457.3 | 415.5 |
| Keccak reduction | 649.1 | 655.0 | 655.4 | 133.7 | 135.7 | 134.7 |
| PCS opening | 237.6 | 229.7 | 233.4 | 385.2 | 397.2 | 386.7 |
| Final proof check | 22.5 | 23.7 | 23.4 | 34.3 | 34.4 | 34.9 |

The T4 VM has 16 physical CPU cores and 32 logical CPUs. Each automatic worker has a pool sized to the physical cores allowed by its affinity mask. The eight pools share the machine. The median cumulative runnable wait across threads per leaf was 2.164 s for the control, 2.058 s for the candidate and 2.861 s when forcing packing. Packing reduced transfer volume but increased the median full direct response from 6.141 to 6.367 s in the traced runs. Automatic packing remains in place.

Per card across the entire leaf stage, median kernel interval union was 2.501 s for the control. Of 262 ms spent on uploads, 132 ms overlapped kernels. For the candidate those numbers were 2.526 s, 261 ms and 107 ms. The root then performed about 1.012 s of kernel activity on a single device. GPU kernel intervals can include time slicing between contexts. These numbers describe this run and do not form a hardware lower bound. Perfect upload overlap alone could only hide a small fraction of the observed gap to two seconds.

Untraced direct trials on the fixed P1 input showed a tradeoff between leaf throughput and root latency. The direct harness starts an empty tree for each request. The default automatic pool with parallel checks returned a 5.666 s warm median (three samples). Eight proving threads per worker returned 5.665 s (two samples). Their leaf medians were 4.098 and 3.996 s, while root medians were 1.549 and 1.669 s. Offsetting the second lane on every device by 300 ms with the automatic pool took 5.257 s (two samples), including the delay. The production dispatcher is unchanged. The offset adapter starts the second wave earlier if any first-wave job finishes and rejects an offset beyond the remaining deadline.

The main remaining costs are the leaf Keccak reduction and the root commit and PCS opening. The next experiment should measure how those phases share GPU time across the two contexts per device and whether root-only packing helps. The root cannot consume its final child until the last leaf has completed. The tested changes keep all signature checks, child checks and the final proof verification.

To capture subprocesses reliably, the timeline harness starts eight LPW1 workers directly under Nsight Systems. It uses the P1 input, two full waves of work and the same independent CPU verifier. It excludes Sidecars and coordinator scheduling. It fixes the root on the fourth device to isolate the cost of the host, upload and verification changes. It therefore serves only for attribution. The initial outer service trace captured no CUDA kernels. The first direct probe overlapped a build. Early phase logging also interleaved partial lines from concurrent workers. Those traces are excluded from the phase comparison. The rerun logs each process separately and checks phase counts before computing medians.

Rust spans include host waits and may nest. CPU time and runnable queue time are deltas of per-thread Linux schedstat totals for threads visible at the request boundaries. They overlap across threads, and short-lived threads may be missed. These values cannot be added to elapsed time. CUDA events are mapped by process to physical device because each worker sees its local device as ordinal zero. The overlap value is the intersection of the union of kernel intervals and the union of host-to-device intervals on each physical card. Remaining wall time includes host work, transfers in the other direction, synchronization, unmeasured driver activity and gaps. It is not directly recoverable latency.

## Reproduction

Use the isolated [four-card setup](../t4-kernels/STATUS.md) and its exact control, service, CPU verifier and corpus pins. Keep the candidate in a clean disposable leanVM-gpu checkout at `5f3a7bc82f7edeab5d0bded1fa226c65a233d686` with no existing v6 CUDA target or registry. The candidate builder adds bounded CPU prechecks and optional host spans to temporary sources. The adapted inputs are hashed into the build identity. Leave `T4_PHASES` unset during service runs. Build and qualify with the same compiler and source cache as the control.

```bash
set -e
python3 -B gpu/protocols/t4_pipeline.py
for gpu in 0 1 2 3; do
  CUDA_VISIBLE_DEVICES=$gpu T4_PRECHECK=2 LEANVM_V6_CUDA_POLICY=1 LEANVM_V6_CHILD_CHECKS=8 RAYON_NUM_THREADS=4 \
    python3 -B gpu/protocols/check.py --backend cuda --profiles 6 7 --compare-cpu
  sha256sum target/protocols-v6-policy/cuda-qualified.json
done
```

The measured binary was built from the temporary version of the builder before adding the checkout directory guard. Its source transformations are identical. The SHA-256 digests of the adapted Rust phase and raw check sources were reproduced locally against the measured build metadata. No fresh rebuild from the final branch tip was substituted for that binary.

All four digests must match `PIPELINE_REGISTRY` in `t4_fresh.py`. A different build needs independent qualification. Reserve all four devices and keep other work off the host. Set LAB to that checkout, CONTROL to the original private comparison home and CORPUS to the RC3 signed data directory. Extract the offset adapter from leanVM-gpu commit `654ce8056` into OFFSET outside the pinned checkout. Run from eth2030.

```bash
set -e
cd pkg/devnet/public8288
export RAYON_NUM_THREADS=3
opts=(--layout el --resident --sizes 4096 --candidate shared --threads 0 --lanes 2 --rounds 9 --rc3-corpus "$CORPUS")
python3 -B t4_matrix.py "$CONTROL" old.json "${opts[@]}" --checks 8
python3 -B t4_matrix.py "$CONTROL" new.json "${opts[@]}" --checks 16 --pipeline-worker "$LAB"
python3 -B t4_matrix.py "$CONTROL" shift.json "${opts[@]}" --checks 16 --pipeline-worker "$LAB" --offset-client "$OFFSET"
python3 -B t4_matrix.py "$CONTROL" repeat.json "${opts[@]}" --checks 8
python3 -B t4_fresh.py old.json new.json
python3 -B t4_fresh.py repeat.json shift.json
```

For the separate timeline use a fresh basename for each run. Pass the qualified registry digest in REGISTRY. The control settings here use the instrumented build with serial raw checks and eight child checks. Repeat with `T4_PRECHECK=2` and `--checks 16`, then add `--pack 1` for compression.

```bash
T4_PRECHECK=1 timeout 155 nsys profile --trace=cuda --sample=none --cpuctxsw=none --export sqlite -o base \
  python3 -Bu t4_timeline.py "$CONTROL" "$LAB/target" base.json --registry "$REGISTRY" --checks 8
python3 -B t4_intervals.py base.json
```

## Verification

All 36 service replies passed the independent CPU verifier. All four combinations of control and candidate matched on every proof and input digest. There were 32 fresh batch trials and four fixed P1 replays. The RPC endpoints and signing databases of the persistent chain were never used.

The four qualification runs produced the same private registry digest. Local tests passed for public8288 (194), the launcher, rebuild and SM75 tools (19), and service profiles (28). The GPU child regression rejected malformed or mismatched child sets, recovered within the same session and returned the same proof for serial and parallel verification. The precheck test exercised eight bad signature positions with each of one, two and four raw verification groups. All 24 invalid requests were rejected before GPU proving. All six valid responses were identical and the reference passed CPU verification. The final GPU snapshot reported zero memory use and zero utilization on each card.

Run the child regression from the isolated checkout with the original public P1 batch. The separate precheck test script is available in leanVM-gpu commit `1fddd193e`. Run it alongside its `test_v6_children.py` dependency with the isolated target and the same public input.

```bash
python3 -B gpu/protocols/test_v6_children.py "$CONTROL/records/5718/batch-4096"
python3 -B gpu/protocols/test_t4_pipeline.py "$LAB/target" "$CONTROL/records/5718/batch-4096"
```
