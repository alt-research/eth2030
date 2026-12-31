# Four T4s, fresh v6 aggregation

## Decision

Keep the registered RC3 worker. The private SM75 loop experiment missed the two second target. Its output matched the control. The current version lock, v6 Guest, proof parameters, CPU verifier, SDK022 and legacy 8288 configuration remain unchanged. No work was sent to the persistent devnet. The test used public signed data, ephemeral loopback mTLS identities, four temporary Revision 3 coordinators and local Sidecars. It did not sign for validators or modify signing history.

## Measurement

| Order | Worker | Cold (s) | Warm median (s) | Leaf median (s) | Root median (s) | Under 2 s |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1 | Control | 9.093 | 5.753 | 4.214 | 1.540 | 0/8 |
| 2 | SM75 | 9.588 | 5.883 | 4.271 | 1.625 | 0/8 |
| 3 | SM75 | 9.676 | 5.977 | 4.302 | 1.647 | 0/8 |
| 4 | Control | 10.634 | 6.166 | 4.437 | 1.703 | 0/8 |

Across the 14 warm requests per build, the control median was 5.858 s and the SM75 median was 5.930 s. The fastest fresh response was 5.620 s. No reliable gain was observed. The order of the faster build reversed in the second pair. CPU verification added a median 37.5 ms and 36.8 ms respectively. Each phase median is measured separately.

The median SM clock per card at 90% utilization or higher ranged from 1,238 to 1,305 MHz in the first arm and from 1,110 to 1,215 MHz in the last. During a separate 110-second observation window over the reverse pair, 154 of 157 busy card samples reported software power capping. None reported software or hardware thermal slowdown. Peak busy temperature was 77.28 C. The board limit was 70 W. These samples establish a confounder for small speed differences. They cannot explain the entire gap to two seconds. Clocks and power limits were left alone.

Each run used a new fleet. The first request includes first proof initialization. Service startup and generating signatures are excluded. The next seven requests each have 4,096 new signers. No leaf, subtree or root was precomputed. The ninth request replays the P1 vector for a fixed proof byte comparison. That request is excluded from the fresh medians. Each proof was independently verified with the resident v6 CPU verifier after timing. The measured interval runs from dispatch of signed records to receipt of the recursive AGG3 reply. These are service measurements without network transit to a remote Builder, transaction admission, consensus or block production.

The RC3 corpus contains 32,768 sorted distinct public keys and their original signatures. The pinned transaction generator reconstructs each 32-byte signing hash. The v6 message appends four zero bytes. The harness reads no previous wrapper or proof. The A/B runs reuse the same eight disjoint batches across runs so every comparison has identical inputs. They represent 32,768 signers total. Each proof contains 16 leaves of 256 records and one recursive root. All eight LIV3 sessions must do new CUDA work. Every output is verified before recording it. The [receipt](receipt.json) records the sample hashes, timings, telemetry and build inventory.

The separate registered control replayed the fixed P1 records seven times. Its first reply took 9.086 s and subsequent replies had a median of 5.504 s. A nine-request scratch control overlapped the worker build partway through and is retained separately as `control`. Neither series enters the paired result.

## Verification

All four devices passed the v6 and v7 CPU comparison and produced the same private registry digest. All 36 A/B replies passed independent verification, including four P1 replays. Each corresponding proof had the same length and SHA-256 on both builds and both orders. The fixed reference proof remained 207,416 bytes. The extra registered and scratch controls added 16 verified replies. The candidate rejected truncated recursion, extra children, child and claim mismatches and invalid thread counts. The session then returned the same valid proof in serial and parallel modes, independently verified by the CPU.

Local tests covered 190 public8288 cases, 19 launcher, rebuild and SM75 cases and 25 service profile cases. Run the lab commands against the recorded worker revision. The subsequent GPU commit `c58ca7193` adds tests only.

## Kernel review

The reviewed `gpu-agg` head was `2bf7bfce48777e9b04fd0efe449550f38dd93799`. The v6 policy imports two-limb CUDA from `2c5a2af0d69f66d025ee824c581af7a2c27485dd` and retains v6 transcript order and log inverse rate 2. The newer F192 tree uses a different layout. The [previous matrix](../t4-matrix/4096.md) explains the different v7 fleet, proof rate, tree shape and timer. The [staging trial](../t4b/STATUS.md) counts preparation separately. No staging was used here.

The synthetic tests compared every output word with the donor before timing. Each sweep discards its own first timing. Compare within a sweep because clocks vary across runs.

| Test | Donor ms | Candidate ms | Observation |
| --- | ---: | ---: | --- |
| Leaf, 834 tasks, 64-entry table | 10.087 | 13.093 | Even the fastest expanded table lost |
| Leaf, four lanes per group | 10.208 | 11.780 | Extra shuffles cost more than distributing the expansion saved |
| Leaf, unroll two slices, 320 threads | 10.208 | 9.857 | Selected for the isolated worker |
| Leaf, 320 threads and three blocks per SM, unrolled | 10.921 | 15.464 | The 64-register limit spilled 236 bytes of stores and 272 bytes of loads per thread according to ptxas |
| NTT, 5,120 blocks, layer 3 | 1.144 | 1.116 | Unroll both three-layer sweeps |
| NTT, 5,120 blocks, layer 9 | 1.150 | 1.085 | Same change |

The NTT sweep also tested 32-bit funnel shifts, delayed reduction of the lane multiple and occupancy bounds. The selected changes affect the loop schedule only. Candidate and donor retain the shared transpose barrier and all launch and table layouts. The candidate build hashes both adapted headers into the Cargo target and its metadata.

Nsight Systems captured three identical single-worker requests per stage and build. The leaf input had 256 records. The root replay used 16 completed children solely for attribution. All three LPW1 proof bodies for each stage matched across builds. Times are cumulative GPU kernel time per request in milliseconds.

| Stage | Control | SM75 trial |
| --- | ---: | ---: |
| Leaf skip_sums | 117.741 | 118.777 |
| Leaf ntt6 | 52.428 | 49.867 |
| Leaf all kernels | 497.622 | 502.055 |
| Root ntt6 | 154.555 | 158.825 |
| Root NTT including spread | 325.060 | 335.445 |
| Root all kernels | 842.709 | 868.927 |

The unrolled NTT dropped from 72 to 64 registers per thread. Its main 5,120-block root launch still took 1.941 ms versus 1.874 ms. Leaf skip_sums retained 96 registers and 20,880 shared bytes per block. A synthetic gain did not transfer to the full workload.

Four leaf proofs per card at the isolated timings account for about 1.990 s of kernel work, followed by 0.843 s on the root device. Even subtracting the entire measured leaf skip_sums contribution and all root NTT and spread work leaves roughly 2.04 s at those rates. This is a sizing estimate. GPU concurrency, clocks and host overlap can change it. The next useful measurement is a synchronized host and CUDA timeline covering all eight sessions, including witness construction, uploads, per-child verification, queue stalls and the gap between the last leaf and root dispatch. The isolated kernel totals cannot attribute the rest of the wall time to any single cause.

## Repeat in a private lab

Use the same clean control tree, service, client, CPU builds and signed corpus as the receipt. Reserve all four cards. Never replace live workers or operator registries. In a separate leanVM-gpu checkout at `a781ebba681c48c18c23edf5f19efe1ec01e4145`, supply the pinned v6 and v7 CPU releases and v7 CUDA release in their normal target directories. Leave the v6 CUDA folder absent. Build with the same CUDA toolchain as the control.

```sh
python3 -B gpu/protocols/t4_experiment.py
for card in 0 1 2 3; do
  CUDA_VISIBLE_DEVICES="$card" LEANVM_V6_CUDA_POLICY=1 LEANVM_V6_CHILD_CHECKS=8 RAYON_NUM_THREADS=4 \
    python3 -B gpu/protocols/check.py --backend cuda --profiles 6 7 --compare-cpu || exit 1
  sha256sum target/protocols-v6-policy/cuda-qualified.json
done
```

All four registry digests must match the private experiment pin. Build paths and toolchains can change binary hashes. A mismatch requires a separate qualification. From the eth2030 checkout run each arm with fresh output paths. Set CONTROL to the private comparison home, CORPUS to the RC3 signed corpus directory and LAB to the separate leanVM-gpu checkout.

```bash
set -e
cd pkg/devnet/public8288
export RAYON_NUM_THREADS=3
opts=(--layout el --resident --sizes 4096 --candidate shared --checks 8 --threads 0 --lanes 2 --rounds 9 --rc3-corpus "$CORPUS")
python3 -B t4_matrix.py "$CONTROL" old.json "${opts[@]}"
python3 -B t4_matrix.py "$CONTROL" new.json "${opts[@]}" --sm75-worker "$LAB"
python3 -B t4_fresh.py old.json new.json
```

Run the opposite order with two new filenames. The paired checker rejects incomplete CUDA work, changed inputs or proof bytes, a different verifier, mismatched host settings and unrelated runtime changes.
