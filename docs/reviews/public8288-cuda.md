# Dedicated Revision 3 CUDA services

The 18 December 2026 deployment uses upstream leanVM-gpu `9bcb4e2ccca202f56a4d10dac9a9a9447d6fd865`. This merge includes the tenant route registry from PR 22 and the deployment documentation from PR 23. The demo checkout and the merge have the same source tree. The [measurements and artifact hashes](public8288-cuda.json) describe this installation. The [previous shared Metal failure](public8288-s5.md) remains an open endurance gate.

| Private endpoint | Device | Client grants | Local Unix sockets |
| --- | --- | --- | --- |
| 10.1.1.16 loopback port 29445 | Tesla P40 index 0 | Independent Builder tenants for v6 | node1.sock and node2.sock |
| 10.1.1.16 loopback port 29446 | Tesla P40 index 1 | Mixed EL workload with v6 and v7 | mixed.sock |
| 10.1.1.80 loopback port 29447 | RTX 2080 Ti index 0 | Silver v9 only | silver.sock |

Each endpoint runs a separate process with a single visible GPU and a separate mTLS authority. Private SSH forwards terminate on the Mac loopback interface. The Silver process loads the service's v6 base worker, but its only client grant is v9. Both Builder clients rejected v7. The Silver client rejected v6 and the mixed client rejected generation 2. The first two cards still share CPU and memory. Physical separation keeps the synthetic streams out of the Builder queue without proving any general scheduler guarantee.

The service and protocol 9 worker were built on host 16. Existing pinned v6 and v7 CUDA artifacts passed fresh qualification on both P40 devices. The Silver worker targets compute 7.5 and runs on host 80. The retained proofs were independently checked on the Mac. The test verified matching artifacts on both hosts and captured local bundle hashes. The bundle check alone cannot attest a running remote process.

## Live validation

The [2,048-slot run](public8288-cuda-2048.md) adds the live VC, finalized tail and overlapping signed transactions to the original installation checks below.

## Deployment checks

* The independent four second P0 network used two eth2030 nodes, two Lighthouse nodes and their validators. The sender delivered 32 signed wrappers only to EL2. All 32 reached EL1 through the pool protocol. The two Builders selected 26 and 6 blocks. The observers matched 512 signatures over 32 consecutive finalized blocks with no redelivery or nonce retries. Both peers agreed on epochs 2 through 5.
* All six cadence checks passed over the entire transaction series. Maximum consecutive intervals in milliseconds were 4002.815 for submission, 4004.390 for admission, 4728 for selection, 4000 for inclusion, 4134 for EL1 and 4137 for EL2. The separate overlap report uses seconds 8 to 120 from P0 genesis.
* Four overlapping EL streams completed 41 rounds with 164 independently checked CUDA calls. The largest individual stream interval was 3010.205 ms and the slowest complete round took 946.395 ms. Remote proving used CUDA and the warm local workers used the Metal builds for verification.
* The Silver workload replayed a public two-signature fixture 62 times at two second intervals. Maximum remote time was 133.436 ms. The slowest sample including local fixture generation and standalone verification took 1202.77 ms from the planned start. These repeated test vectors cannot establish live Silver vote coverage or finality.
* A separate probe used the actual Silver Rust transport with a one second budget. A cold verifier subprocess timed out at 1029 ms. The cold in-process check also timed out at 1063 ms, including 183 ms of remote work. Calling `lean_vm::setup(2)` before timed requests moved approximately 848 ms of initialization out of the first duty. Six independent warm runs verified both one-vote leaves and a recursive merge using the two stream references. Maximum times including local verification were 180.344 ms for a leaf and 376.608 ms for the merge. This was a probe, with initialization in the probe process. The production VC startup path was unchanged.
* The Go devnet and public8288 packages and 14 Python tests passed. At installation time the live Silver endurance test was still pending. Keep monitoring clock offset because Silver enforces both absolute and relative deadlines. The two remote clocks sampled about 185 ms ahead of the Mac.

## Operating the lab

The remote user services are named `pq-cuda-9bcb4e2cc-builder`, `pq-cuda-9bcb4e2cc-mixed` and `pq-cuda-9bcb4e2cc-silver`. They start with each remote user manager. The local launchd jobs are scoped to this login. The temporary P0 validator processes exited after finality. The GPU services and relays remain available. The existing Explorer deployment was left in place.

The local installation is private to the operator. Use its helper to inspect the services or restore the local relays after login. The client credentials expire on 17 January 2027 around 09:30 UTC. Replace the paired server and client identities and route fingerprints together before expiry. This installation has no automatic certificate renewal. Host 80 had about 2.6 GiB free at the last check. Keep builds on host 16.

```sh
LAB="$HOME/Projects/silver-pq5-lab/pq-cuda-9bcb4e2cc-r1"
"$LAB/manage" status
"$LAB/manage" start-local
```

For another signed run, start in the eth2030 Go module with matching EL, workload, Lighthouse, lcli and pinned NuGet package in the P3 binary directory. The default runner and historical Metal checks keep their original revision. The CUDA option applies only to the signed workload. A different binary release needs a reviewed deployment pin. Keep raw signing files and private deployment credentials outside the repository.

```sh
SILVER_8288_CUDA_BUNDLE="$LAB/bundle" SILVER_8288_BATCHES=32 \
SILVER_8288_RELAYS="$LAB/sockets" S3_SESSIONS=liv3,pip3 \
P3_PORT_OFFSET=1850 GOMAXPROCS=3 \
python3 -Bu devnet/public8288/run.py "$BINARIES" "$GPU_REPO"
```

The preserved observation directory can be checked without replaying transactions.

```sh
python3 -B devnet/public8288/check_soak.py "$LAB/capture" 32 1797586439 1797586551
```
