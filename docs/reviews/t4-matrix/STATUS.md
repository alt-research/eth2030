# Single-host T4 aggregation trial

The [4,096-signature follow-up](4096.md) covers the independent candidate worker, the historical timing comparison and the six registered replays.

On 2026-12-22 UTC, the four-T4 lab ran the Revision 3 coordinator, Sidecar, CUDA workers, CPU references and load generators locally. The [receipt](receipt.json) records 73 EL proofs, including four v7 controls, and 123 synthetic Silver requests. Every EL replay matched the signed input, proof length and proof digest in the [P1 comparison](../pr-209/p1-gpu-compare.json). Every returned proof passed independent CPU verification. The lab used disposable identities and public fixtures. It never opened a validator signing database.

**Use 1,024 signatures for the next mixed Builder trial.** The registered route returned all three proofs within five seconds, including the first request. All 19 measurements at 4,096 exceeded five seconds. Starting another independent CPU verifier for every proof also consumed about 2.5 seconds outside the GPU timer. A resident LPW1 CPU worker reduced that verification cost to about 33 ms for 1,024 signatures.

## Measurements

Median seconds from dispatch of a complete v6 batch to the recursive reply, three samples per cell. Each trial requested 512, 1,024, 2,048 and 4,096 in order, three times. Worker startup, offline CPU verification and SSH are outside this timer. All calls required fresh CUDA work in every leaf and root.

| EL cards | Silver cards | Workers per EL card | 512 | 1,024 | 2,048 | 4,096 | Peak MiB per card |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 4 | 0 | 1 | 1.781 | 2.131 | 3.890 | 7.891 | 7,561 |
| 4 | 0 | 2 | 1.766 | 2.164 | 3.310 | 7.038 | 9,457 |
| 3 | 1 | 1 | 1.901 | 3.435 | 5.163 | 10.344 | 7,711 |
| 3 | 1 | 2 | 1.895 | 2.991 | 4.556 | 8.824 | 9,457 |

With two EL workers per card, one mixed 2,048 batch took 5.423 s. For 4,096, the four-card median leaf stage took 4.742 s and the root took another 2.299 s. The v7 control on four cards returned 4,096 in 6.951 s. The large-batch delay remained in proving even with no SSH traffic in the request path.

A second experiment started new services for each size. It kept the CPU verifier alive, checked the LPW1 guest, response status, sequence, output length and zero CUDA counters, and rejected any mismatch. These are sequential replays of identical public inputs. The first response includes request-time initialization after coordinator readiness.

| Layout | Signatures | Workers per EL card | First reply | Later replies | Maximum reply plus CPU check |
| --- | ---: | ---: | ---: | ---: | ---: |
| Four EL cards | 1,024 | 1 | 3.944 s | 2.077–2.100 s | 3.976 s |
| Three EL and one Silver | 1,024 | 2 | 4.537 s | 2.822–2.964 s | 4.570 s |
| Registered mixed routes | 1,024 | 2 | 4.558 s | 2.894–2.992 s | 4.592 s |
| Four EL cards | 4,096 | 2 | 9.903 s | 6.851–7.030 s | 9.940 s |
| Three EL and one Silver | 4,096 | 2 | 11.185 s | 8.732–8.779 s | 11.224 s |

The registered trial started four independent coordinators and Sidecars on loopback with ephemeral mTLS grants. Silver consumed six fresh public records per request every two seconds at rate 2. The slowest XAG3 reply across all mixed tests arrived 263 ms after its scheduled offer. Each request produced GPU trees. CPU audits ran asynchronously and had to finish before a result could be written. Their elapsed time can exceed two seconds.

These measurements cover the aggregation service. They do not establish real VC votes, finality, transaction inclusion, peer propagation, 12-second user waits, 32,768-user acceptance or RC2 three-card deployment readiness. Keep public admission on hold.

## Device and worker policy

- The host has 16 physical cores with SMT siblings offset by 16. Device i owns four cores beginning at 4i and their siblings. The worker pool gets four Rayon threads per device divided between one or two processes. The load generator and CPU references share host resources.
- The coordinator and Sidecar use leanVM-gpu revision `020d0412c51e32bd374d0659f29e8b89d0728979`. The worker tree uses `2554692b7a5804e6b3c32a7a69dcd0b0398972b9`. The P1 client and cuda_fleet hashes match. The experimental v6 CUDA adapter uses the pinned P7 donor with the unchanged v6 guest and fixture. The registry hash is specific to this build.
- All four devices passed the v6/v7 CPU comparison with the same registry. The SM 75 image loaded on each. PCIe link metadata was unavailable, so automatic policy selected direct upload. Four comparisons on each card per mode, including one cold read, showed no consistent advantage for forced packing. The receipt lists warm medians in automatic, direct, packed order. Leave peer and architecture overrides unset.
- The v6 and v7 pool caps are 3,072 MiB device and 512 MiB pinned host per process. The 13,312 MiB ceiling covers total usage on each card. Halving it for two workers caused a rejected batch. Silver 9 uses its own adapter and a separate GPU. The pinned coordinator starts a base v6 worker there as well. Only Silver routes are granted on that endpoint.
- A rate-1 Silver probe failed the positive-work gate. Rate 2 exercised the GPU with six records. Synchronous CPU verification also missed a scheduled offer. Two asynchronous audit threads now drain all results, fail on backlog and propagate verifier errors. The 384-record fixture covers 64 offers per invocation and fails on exhaustion.
- The selector compares both lane counts on the same ordered device hashes, inventory, layout and pinned inputs. It first minimizes observed replies over five seconds, then summed medians for the requested sizes, then worst reply and worker count. The decision applies at startup. A changed binary or device order requires recalibration. The inputs are local operator evidence, not signed release manifests.

## Reproduce on the prepared T4 host

The private working directory is `~/p0-t4`. It retains the two clean source snapshots, builds, records, qualification logs and raw result files. The `tools` tree contains the reviewed scripts and pinned P1 input report. The original calibration used harness revision `1238af6a`, resident trials used `4dec2509`, and the registered smoke used the launcher and harness in `a334f333`. All processing runs on the host. Only summaries need to cross SSH.

The installed build script uses CUDA 12.8, the existing Ubuntu 620.70.06 driver, rustup llvm-tools, locked Cargo builds and `LEANVM_V6_CUDA_POLICY=1`. Keep the CUDA driver and kernel packages untouched. For a fresh build from the two pinned checkouts, use the following commands inside the lab directory with the pinned source objects available. Retain the existing artifacts when reproducing an archived receipt.

```bash
export PATH="$HOME/.cargo/bin:/usr/local/cuda/bin:$PATH"
export LLVM_OBJCOPY="$(rustc --print sysroot)/lib/rustlib/$(rustc -vV | sed -n 's/^host: //p')/bin/llvm-objcopy"
test -x "$LLVM_OBJCOPY"
export LEANVM_V6_CUDA_POLICY=1 CARGO_BUILD_JOBS=8
unset LEANVM_CUDA_ARCH LEANVM_CUDA_NATIVE
(cd service && cargo build --release --locked --manifest-path services/Cargo.toml -p leanvm-profiles -p leanvm-sidecar)
(
  cd worker
  for backend in cpu cuda; do
    for profile in 6 7; do scripts/gpu-prover --backend "$backend" build "$profile"; done
    python3 -B gpu/silver/build.py --backend "$backend" 9
  done
  ln -s ../protocols/xmss target/protocols-v6-policy/xmss
  for card in 0 1 2 3; do
    CUDA_VISIBLE_DEVICES=$card RAYON_NUM_THREADS=6 python3 -B gpu/protocols/check.py --backend cuda --profiles 6 7 --compare-cpu
  done
  CUDA_VISIBLE_DEVICES=3 RAYON_NUM_THREADS=6 python3 -B gpu/silver/check_worker.py --backend cuda --batch-size 256 --repeat 3 --require-batch-gpu --check-fallback 9
  RAYON_NUM_THREADS=2 python3 -B services/profiles/records.py "$PWD/../records" --backend cpu --profiles 6 --jobs 4
)
```

For a fresh lab directory, compare transfers on each card after qualification. Preserve the original logs in the prepared directory.

```bash
mkdir -p logs
dd if=records/5718/batch-4096 of=leaf bs=5718 count=256 status=none
export LEANVM_GPU_POOL_MB=3072 LEANVM_GPU_PIN_POOL_MB=512 LEANVM_GPU_PIN=auto RAYON_NUM_THREADS=4
pids=()
for card in 0 1 2 3; do
  a=$((4*card))
  b=$((a+16))
  CUDA_VISIBLE_DEVICES=$card taskset -c "$a-$((a+3)),$b-$((b+3))" python3 -B worker/gpu/protocols/compare_upload.py \
    worker/target/protocols-v6-policy leaf worker/target/protocols/6/cpu/profile-prover >"logs/card$card.json" &
  pids+=($!)
done
for job in "${pids[@]}"; do wait "$job"; done
```

Start the full sweep in a fresh results directory on the prepared host. The user service survives an SSH interruption. Run the following inside `ssh t4`.

```bash
cd ~/p0-t4
tools="$PWD/tools/pkg/devnet/public8288"
(cd "$tools" && python3 -B -m unittest test_t4_matrix test_gpu_compare)
run="t4-$(date -u +%Y%m%dT%H%M%SZ)"
systemd-run --user --unit="$run" --working-directory="$PWD" -p UMask=0077 \
  bash "$tools/t4_run.sh" "$PWD" "$PWD/$run" all
journalctl --user -u "$run" -n 12 --no-pager
```

After completion, run `python3 -B "$tools/t4_report.py" . "$run" > "$run/receipt.json"`. To check the archived evidence without starting workers, run `python3 -B "$tools/t4_report.py" . results | cmp - receipt.json` from the lab directory. The operator wrapper takes a host lock during calibration and a separate device lock per registered coordinator. A fresh trial must have exclusive use of the cards.

For a private service process, supply the operator's own server identity and route file. Use devices 0–2 with profile 6 routes and device 3 with only profile 9 routes for mixed operation. Give each process its own loopback port and use matching Revision 3 Sidecars. The example starts one process in the foreground.

```bash
python3 -B "$tools/t4_launch.py" . results --layout mixed --device 0 --sizes 1024 \
  --identity "$SERVER_IDENTITY" --routes "$EL_ROUTES" --port 9445
```

The 15 host tests cover placement, environment restoration, audit failures, stale verifier replies, calibration mismatch, registered route separation and the existing GPU comparison checks. The final receipt reproduced byte for byte on the host.
