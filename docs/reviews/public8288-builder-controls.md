# Public 8288 P0 Builder selection under mixed GPU load

December 19, 2026. [Measurements and capture digests](public8288-builder-controls.json) · [Experiment setup](../../pkg/core/public8288/README.md#measuring-public-builder-latency) · [Earlier interrupted run](public8288-silver-mixed-replay.md)

## What crossed five seconds

The historical gate measures **time between verified selections**. The signed sender submits one batch every four seconds. This leaves about a second of additional delay relative to the preceding selection. A five-second interval does not imply five seconds on a GPU.

The two archived prefixes contained 335 and 655 canonical proofs. Eight adjacent pairs changed from LIV3 to PIP3. Three of these intervals reached the limit, at 5.093, 5.408 and 5.109 seconds. The first two involved the same producer. In the third, the producer changed. These archives lack stage timings. They identify a correlation but cannot tell us why each earlier preparation was unavailable.

We reproduced a 5.065 s interval on isolated CPUs. The relay withheld successful PRE3 replies until 3.20 s into every fourth batch. At block 12 of `expire`, the Builder spent 401.157 ms waiting for the exact signed snapshot. When the wait expired it canceled preparation, opened PIP3 and sent the same 16 records again. Remote work took 663.087 ms, including 48.071 ms connecting, 62.048 ms uploading and 552.717 ms on FIN3. Local proof verification took 12.467 ms. The final call took 1,078.422 ms. Both EL clients accepted the block and it finalized. The selection gate still failed.

A positive FIN3 hit can accompany a new upload. Counting hits or trees alone hides this failure. The measurements distinguish preparation coverage, inventory restoration, operation sequence, upload volume, final hit and independent local verification.

## Changes

- Final direct selections wait only for a byte-identical signed snapshot, at most 400 ms or one quarter of remaining time. A changed witness or recursive request still preempts. Selection checks the exact mask and verifies the result locally and again as part of block validation.
- After an expired wait and loss of the preparation connection, the client uses LIV3 GET3 with complete record fingerprints. It repairs misses from caller-owned records and retains a connection that completed at the timer boundary. Normal cold PIP3 uploads remain available.
- Explicit session clients exercise both aggregate verification workers with the pinned v6 answer before readiness. The self-test leaves admission, transport and the proof cache empty. Cold verification reached 760.522 ms in `cold`. The maximum across the four warmed, unperturbed controls was 23.413 ms.
- The stage join identifies the producer by block number and proof digest. It checks the actual session in verified receipts and reports directional gaps and same-producer counts. Preparation percentiles cover both clients. Final and block timings cover the canonical producer. The Builder total covers the public proof portion of block assembly.

## Controls

Each row used its own signed P0 EL/Lighthouse chain with two producers, two independent import checks and 16 signatures per transaction. The six interval series are submission, admission, verified selection, inclusion and first acceptance by each EL. Any interval at or above 5,000 ms fails. Measurements exclude time between separate chains. The Silver chain and four additional v6/v7 streams ran alongside these trials.

| Trial | Blocks | Actual LIV3 / PIP3 | Max selection gap (ms) | Max import gap across both ELs (ms) |
| --- | ---: | ---: | ---: | ---: |
| before · original binary, 2.85 s holds | 32 | 27 / 5 | 4,756 | 4,129 |
| after · timing build, warm inventory | 32 | 31 / 1 | 4,734 | 4,135 |
| cold · timing build, fresh wallet, 2.85 s holds | 32 | 31 / 1 | 4,228 | 4,127 |
| live · LIV3 only | 48 | 48 / 0 | 4,039 | 4,137 |
| pipeline · fresh PIP3 only | 48 | 0 / 48 | 4,044 | 4,269 |
| mixed · normal PIP3/LIV3 preference | 96 | 95 / 1 | 4,042 | 4,137 |
| paired · LIV3 and fresh PIP3 by producer | 64 | 51 / 13 | 4,044 | 4,140 |
| expire · 3.20 s holds before recovery fix | 32 | 24 / 8 | **5,065 (failed)** | 4,307 |
| repair · same hold schedule after recovery fix | 48 | 47 / 1 | **4,562** | 4,427 |

The 432 signed transactions across nine chains reached their peers, appeared in canonical blocks and finalized. The `expire` failure remains recorded. The commands and digests distinguish harness checkout from EL binary. The original EL was reused by SHA-256. The timing binary came from `d3351c5c`. The verifier warm-up build `dcee166b` served the next five controls. Only `repair` used `8dc7b53d`, which reproduced byte for byte in a second build.

- The original and warm replay shared deterministic test keys. Restored inventory bypassed every planned PRE3 hold in `after`, so it cannot establish the effect of waiting. The other trials used separate fresh test wallets. In `cold` the relay held eight successful responses on each client. All eight affected producers joined the pending preparation. Across 32 selections, 31 used the exact prepared snapshot and one used a subset.
- All 256 selections in the four unperturbed controls used exact preparation. The normal policy preferred LIV3 on changed snapshots, so it only exercised one transition. The paired control had 11 LIV3 to PIP3 changes (maximum 4,032 ms) and 11 in reverse (4,037 ms). Those changes also changed producers. In `expire`, four of the seven LIV3 to PIP3 changes occurred on a single producer.
- In `expire`, seven timed-out selections uploaded 16 records each on PIP3 and one used GET3. In `repair`, 36 selections used exact preparations and 12 intentionally canceled preparations. All 12 recovered 16 records each through GET3 with zero uploads. Nine belonged to the PIP3-configured producer. The slowest remote recovery took 192.493 ms. Final proof verification peaked at 16.900 ms. The longest public Builder proof path was 646.584 ms. No final proof failed. All six interval series passed.

## Resource placement

Two Tesla P40 services on 10.1.1.16 used disjoint physical cores and their SMT siblings. The Builder used CPUs 2–4 and 10–12. The other four EL streams used 5–7 and 13–15. The RTX 2080 Ti Silver service on 10.1.1.80 used 2–7 and 10–15. All three dedicated user services received CPU affinity drop-ins. Readback and thread samples matched, with zero observed service restarts. Restart persistence was configured but no host restart was injected.

A real Rust release build ran on CPUs 0–1 and 8–9 on the P40 host for 63 seconds. The 15 complete selection intervals inside that build peaked at 4,041 ms. The test did not reproduce the earlier CUDA compiler workload or compare identical runs with pinning disabled. These masks separate the managed workloads. Other unpinned host processes can still compete for resources. The reproduced failure under isolation shows that increasing hardware capacity alone would leave a software recovery issue.

## Silver and preservation

Three Silver nodes and a real VC ran with automatic clock synchronization and two-second slots. The audit covers 1,504 consecutive duties from genesis. All 9,024 committee positions arrived on time. The VC published 8,996 payload attestations matching the distinct scheduled validators and 6,016 aggregate headers. All three nodes agreed on consecutive finalized checkpoints 2 through 48. A later canonical read matched all 1,506 blocks used for duty inclusion. The CUDA receipt audit found no reconnect slots. The smallest measured proof margin was 129.105 ms.

The separate four-stream workload verified 4,008 v6/v7 proofs in 1,002 rounds across four sessions. The maximum interval including all three session boundaries was 3,600.160 ms. Each host reported 207 successful CPU mask samples. The deployed service revision was `9bcb4e2cc`. The Silver audit used `3fd2bc6e7`. The JSON binds the captures, service, profile, binaries and audit scripts by SHA-256.

The dedicated guest was stopped after the final read. Its chain and launch snapshots and 192 new signing files were archived. The signer check compared 1,344 records between slots 37 and 1,615. All 5,568 older signing files and 2,422 previous evidence files retained their digests. Private copies of all 18 new Lighthouse slashing protection databases passed SQLite checks. No keys, databases or raw transaction logs are in this report.

## Verification limits

The local checks passed for 37 Python tests, the three public P0 Go packages, the dependency package, the public client race suite, native verifier isolation and targeted compatibility cases across the EL. SDK022, historical 8288 dispatch, the P0 version lock and defaults are unchanged.

The expiry comparison reproduces a specific recovery cost under controlled reply delays. It does not establish the sole cause of historical incidents. The final build ran 48 signed batches, including 12 forced expirations. A true remote inventory miss still requires proof work. Long host stalls, an unavailable service or a genuinely cold prover can exceed the budget. The experiment did not repeat the previous 4,096-slot clock, outage and vote-retry campaign. That separate gate remains open.
