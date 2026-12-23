# Four T4 v6 service comparison

## Decision

**Keep the current RC3 runtime and automatic worker settings.** On the isolated GCP lab, computing 4096 signatures from scratch exceeded two seconds in every service trial. Preparing all 16 leaves ahead of final selection can move enough work off the final path. Any unprepared leaf still needs a fresh proof. Do not use final selection time as a sustained throughput measurement or a block deadline guarantee.

The [trial record](trials.json) separates the first reply, warm median, maximum and two-second misses for each timer. Each row starts with a new candidate. The full timer starts before preparing records and ends with the recursive AGG3 reply. The final timer starts after preparation, so it includes any remaining leaves and the root. The CPU check is reported separately and also added to the final timer. The service runs locally on the GPU VM. Coordinator startup, SSH, operator network latency, transaction signing and block processing are outside these timers.

## Workload and controls

- The device fingerprints, coordinator, worker and binary inventory match the [previous T4 candidate](../t4-matrix/latency.json). The [original matrix](../t4-matrix/4096.md) documents the protocol and timer differences from the old rate-one benchmark.
- Reviewed leanVM-gpu `gpu-agg` at `2bf7bfce48777e9b04fd0efe449550f38dd93799`. The combined branch retains the host controls and the same fleet adapter as the P1 comparison. The RC3 source-cache changes do not replace the proving kernels. The new adapter is in `12906bcb2b80aa4fca536792b6030965904e5e65`. Only the explicit experiment loads it. Its SHA-256 is `87f76c4264134572bc065774790a1100b4c55a2105769ff91146bfd17fd5c1ef`.
- The service used `020d0412`, worker `dc7d0f0c`, the reviewed P7 CUDA donor, v6 Guest `8d75bdc7762686b7002339e5d941c786cbd65e541e48b97baf396225b915d87d`, log inverse rate 2 and the unmodified RC3 CPU verifier. Four devices served two LIV3 sessions each. Every reply required CUDA work on 16 leaves of 256 records plus one root.
- P1 input SHA-256 was `9ab49093923d4b22760a873a8161f527748831277f53161de00cc6bfdbed3bdc`. All 207416-byte replies had SHA-256 `402be9614f3454309ec284dc7c72b6d62da321a8ec02152405fbcdefcc1b1299`. Each was independently verified. No root or leaf was carried across rounds.
- This run used dedicated temporary mTLS identities and ephemeral loopback endpoints. No persistent operator services, release files, validator keys or signing databases were changed. The candidate API is independent of the EL runtime.

## Timing and placement

| Trial | Rounds | Full warm median (s) | Final warm median (s) | Max final with CPU check (s) |
| --- | ---: | ---: | ---: | ---: |
| Fresh registered control | 6 | 5.572 | 5.572 | 9.059 |
| Prepare 8 then 16 | 10 | 6.148 | 1.701 | 1.794 |
| Prepare 15 | 4 | 6.727 | 2.714 | 2.817 |
| Prepare 12 | 4 | 7.087 | 2.965 | 3.048 |
| Prepare 16 together | 10 | 6.293 | 1.784 | 1.865 |
| Prepare 16 together, second launch | 6 | 6.053 | 1.763 | 1.879 |
| Prepare 16, alternate root owners | 9 | 6.274 | 1.705 | 1.829 |

The full timer exceeded two seconds in all 70 rounds, with a minimum of 5.487 s. All 35 rounds with complete preparation met two seconds from selection through the independent CPU check. Their median was 1.786 s and maximum was 1.879 s, leaving 121 ms at the slowest point. No fresh-input round qualifies for that claim. A one-leaf miss pushed the final median before CPU verification to 2.714 s. Precompute every stable 256-record chunk before selection, preserve chunk boundaries when possible, and budget separately for edits. Splitting an already available input into waves did not demonstrate a throughput benefit.

The paired run reused the same processes across the nine rounds. After the first request, device 2 served four roots with a 1.671 s median final call and device 3 served four with a 1.791 s median. At sampled utilization of at least 80%, the mean SM clocks were about 1245 and 1149 MHz respectively. Group order also changes leaf placement. This small comparison supports testing device 2 on this lab and measuring placement again after a host change. It does not establish a universal device preference.

The registered control used the previous calibration with eight parallel child checks, automatic proving threads, shared CPU affinity and automatic witness transfer. Its first reply took 9.018 s. Warm medians were 4.008 s for the leaves and 1.559 s for the root. Independent CPU verification took another 38 ms at the median. Stage medians need not sum to the reply median.

The unregistered tuning controls used the same input and worker inventory. The warm reply median with automatic threads was 5.677 s. Six and eight proving threads took 5.991 s and 5.719 s. Sixteen child checks took 6.042 s and forced witness packing took 6.292 s. These are sequential samples with different device temperatures and clocks. They give no reason to replace the registered plan. The control is deliberately separate from incremental coverage.

## Device profile

Nsight Systems 2024.6.2 traced three direct LPW1 requests per shape on SM 75 outside the service timer. The [device report](device.json) gives kernel shares, copy totals and a small synthetic launch experiment. Summed kernel durations can overlap and are not wall-clock lower bounds.

For a single 256-record leaf, the kernel sum averaged 496.4 ms and host-to-device copies averaged 69.0 ms. The largest kernel was `skip_sums` at 24.0%, followed by `ntt6` at 10.0% and `pack_products` at 8.8%. At the observed work per leaf, 16 leaves represent roughly 7.94 GPU-seconds of summed kernels before the root. This explains why a host-only change or tuning just one kernel is unlikely to deliver a two-second fresh reply.

The synthetic `skip_sums` probe exercised the donor kernel with 834 tasks and compared every output word with the original shape. Each `skT_S` entry denotes T threads and S slices. Each event timing averages 12 launches. The 256-thread two-slice median was 10.410 ms versus 10.530 ms for the original. With a duplicate 320-thread two-slice control at 10.472 ms, this is too small to promote a kernel change. The production kernel remains unchanged.

The root showed a different profile. A direct 16-child merge reproduced the P1 digest in 1.775 s. Across three traced root requests, the kernel sum averaged 1027.4 ms and host-to-device transfers averaged 72.7 ms. The leading kernel was `ntt6` at 19.1%, then `hash_leaves` at 11.9%. The root spent 5.6% in `skip_sums`. Further fresh-input work should prioritize the aggregate leaf workload and reduce the serial root stage in parallel. This comparison did not change the NTT, Guest, proof parameters or host verification requirements.

## Validation

The GPU repository passed 25 service tests, 11 launcher tests and 5 RC3 rebuild tests. The EL repository passed 186 public devnet Python tests, including checks for stale adapters, partial work and omitted preparation time. All experimental systemd services exited and all four GPUs returned to zero occupied memory. The raw measurements remain in the private lab directory `~/t4b1843`.

## Reproduce on an idle, prepared lab

Use a separate checkout of this harness, the reviewed adapter file from the GPU commit above, and the existing candidate registry. Keep the original operator checkout clean. The calibrated launcher validates the historical trial digests and takes device locks. Use the commands below only on an exclusive four-card lab.

```bash
set -euo pipefail
umask 077
tools="${ETH2030:?set the harness checkout}/pkg/devnet/public8288"
adapter="${LEANVM_GPU_SOURCE:?set the adapter checkout}/services/profiles/cuda_fleet.py"
lab="$HOME/p0-t4/latency"
out=$(mktemp -d)
export RAYON_NUM_THREADS=3
common=("$lab/opt" --layout el --resident --sizes 4096 --registered --calibrated-4096 --tune-from "$lab")
run_cell() {
  local label=$1 rounds=$2
  shift 2
  python3 -Bu "$tools/t4_matrix.py" "${common[0]}" "$out/$label.json" "${common[@]:1}" --rounds "$rounds" "$@"
}
run_cell baseline 6
run_cell prepared 10 --staged-client "$adapter" --prefixes 8 16
run_cell tail1 4 --staged-client "$adapter" --prefixes 15
run_cell tail4 4 --staged-client "$adapter" --prefixes 12
run_cell full16 10 --staged-client "$adapter" --prefixes 16
run_cell paired 9 --staged-client "$adapter" --prefixes 16 --root-order 3 3 2 2 3 3 2 2 3
python3 -B "$tools/t4_staged.py" "$out"/*.json
```

In the unregistered controls replace the registered flags with `--candidate shared --lanes 2 --checks 8`, then vary `--threads`, `--checks` or `--pack` one at a time. Preserve the raw JSON on the lab host for the report checker. The full input, receipts, and profiling files remain private.
