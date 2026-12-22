# Public8288 RC3 private rehearsal

RC3 pins the Revision 3 coordinator and Linux Sidecar at `020d0412`, the v6 CUDA worker at `dc7d0f0c0`, and the independent CPU controls and unchanged v7 comparison build at `2554692b7`. The P0 guest, SDK022, legacy network selection, existing keys and signing histories stay unchanged. RC2 retains its original four digests.

All four Tesla T4 devices regenerated the same registry in a separate staging directory using the v6 and v7 CPU comparisons. SHA-256 was `87de1414fc741c6c483f7805fb3e8884e71669a723dd6285fd3c0507753ab62f`. The runtime archive contains the coordinator, Sidecar, registry and both CUDA directories. The v6 route is the only active profile. Keep the archive private.

Local Go 1.26.8 builds of eth2030, the workload and blockzero passed. The dependency8288, public8288 core, TxPool, devnet, node/backend, node and research/public8288 packages passed. All 183 Python tests passed, including rejection of mixed RC2 and RC3 artifacts and swapped GPU roles.

Use three EL GPUs for the short trial. Enable Silver on GPU 3 only in a later mixed rehearsal with EL on GPUs 0 and 1. End-to-end block inclusion, waits, finality, the three 32,768-user streams, Silver duties and independent client acceptance remain open. The [four-card calibration](../t4-matrix/4096.md) exceeded four seconds. Public admission remains on hold.

## Archive smoke test

The extracted Linux amd64 archive passed all eleven file hashes on the four-T4 VM. Three fresh coordinators bound loopback ports 9445–9447. Five Sidecars served the paired alpha and beta tenants and the extra alpha route. The binding check verified both tenant grants and rejected the wrong region and generation. Each lane independently aggregated the first 256 signed records from the 4,096-record calibration input. All three 214,816-byte proofs had SHA-256 `0a614f6f423ed9911a9c448c26c5d691fc46575ba05f39953de6ec5ef4d5c2e0` and passed the pinned v6 CPU verifier. The test ran locally on the GPU VM without a cross-host tunnel or a live EL, CL or VC. The test processes stopped after verification.
