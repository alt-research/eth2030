# Public8288 recovery review and second isolated pass

**20 December 2026. The combined acceptance checks passed again.** This [repeat](public8288-silver-repeat-4096.json) used a fresh genesis and key set after the [first isolated pass](public8288-silver-isolation.md). Both trials used the same three GPU services and independent P0 and Silver chains. The default profile, P0 protocol lock, legacy 8288 and SDK022 stayed unchanged.

## Findings and fixes

1. The EL cleared its interrupted PRE3 hint on the first incomplete inventory. Cancellation during the 60 ms wait, loss of the second response or an invalid first response could leave the next caller with no indication that a leaf was still being published. All six INV3 and GET3 cases failed on the earlier code. Commit cab3eae1 consumes the hint only after restoring the matching snapshot. A new caller can probe again. The hint grants neither a ticket nor a verification result. A genuine cache loss still requires a new upload.
2. The Lighthouse recheck and block-import notifications could release an envelope into a full ready channel. The entry and timer were removed before the unsuccessful send. Commit 9464277fd reserves channel capacity before consuming a Public8288 deferral. On a full channel the original entry waits 25 ms for one retry within the existing queue bound. A second notification cannot consume or extend that retry. Continuous saturation can still cause a logged drop. The ordinary profile keeps its existing full-channel behavior. The gossip verifier remains responsible for checking the envelope, as described in the Gloas p2p interface.
3. A restart under the same CPU mask could previously pass a process-count check. Commit f4688eae records PID and Linux start ticks for the seven Silver processes and six P0 clients. The repeat requires these fields on every sample and rejects changes, missing identities and duplicate PIDs within a host. Existing captures without identities remain readable. Samples do not prove exclusive physical host use.

## Reproduction and build identity

EL f4688eae and Lighthouse 9464277fd ran with the pinned service 9bcb4e2cc and Silver audit tree 3fd2bc6e7. The [capture summary](public8288-silver-repeat-4096.json) includes source IDs and hashes for executables, configuration, raw logs, histories and checks. The Linux EL SHA-256 is cfead8c1a7ec6d560f40807260d0d5f4d33042d40740908a646250ea5ef678f9. The minimal Lighthouse SHA-256 is 85e5b4c558a1d5112dcb2880ba7c5649c25412c50b37b2abe80e0087e1bde7c0.

Run the targeted regression checks from the respective repository module roots.

```sh
# eth2030/pkg
go test -race -count=3 ./core/public8288
python3 -B -m unittest discover -s devnet/public8288

# Lighthouse
cargo check --offline --locked -p network -p beacon_processor
cargo test --offline --locked -p beacon_processor --lib envelope
cargo build --offline --locked -p lighthouse -p lcli --features lighthouse/spec-minimal
```

Go integration and compatibility checks, core/block, native verification isolation and both Go builds passed. The harness passed 51 tests locally and on the Linux host. All 36 Silver audit tests and 10 Lighthouse envelope tests passed. The latter exercise both import orders, duplicate wakeups, a drained channel, sustained pressure and ordinary profile behavior.

Use the [isolated setup and timing commands](../../pkg/core/public8288/README.md#measuring-public-builder-latency). First run a separate 16-transaction signed CUDA control with --publication-race. Both clients delayed successful PRE3 replies on batches 3, 7, 11 and 15. Of eight holds, the selected producers recorded two late joins and two hard timeouts. At heights 8 and 16, GET3 restored all 16 records each with zero uploads. All transactions finalized. The maximum selection interval was 4,733 ms. A held successful reply tests recovery after publication. The interrupted and malformed inventory cases use deterministic unit tests.

## Full run without injected delays

Silver started at Unix time 1797698427 with 192 real VC keys, automatic time synchronization and two-second slots. The signed network started 96 seconds earlier with four-second slots and fresh keys. The two P40s served Builder and four concurrent v6/v7 streams respectively. The RTX 2080 Ti served Silver. An interval of 5,000 ms or longer fails. The six signed series passed both over the entire trace and across the overlap, including intervals straddling the boundaries.

| Check | Result |
| --- | ---: |
| First reads containing all six votes | 4,096 / 4,096 |
| Earliest eligible on-chain committee positions | 24,576 / 24,576 |
| Scheduled PTC publication counts | 24,512 / 24,512 |
| Consecutive Silver finalized epochs | 2–129 |
| Identical slots after checkpoint 129, including the inclusion tail | 4,098 / 4,098 |
| P0 finalized transactions / signatures | 2,084 / 33,344 |
| P0 submissions, selections and canonical slots within Silver | 2,048 each |
| Consecutive P0 finalized epochs | 2–261 |
| Maximum submission / admission interval, ms | 4,006.754 / 4,009.651 |
| Maximum selection / inclusion interval, ms | 4,569 / 4,000 |
| Maximum EL1 / EL2 first acceptance interval, ms | 4,065 / 4,070 |
| Mixed batches / verified proofs | 2,726 / 10,904 |
| Maximum mixed interval / duration, ms | 3,018.331 / 2,203.603 |

The latest complete Silver merge was 820,693 µs into its slot, at genesis. Duty 1,856 had six new votes by 330,568 µs and all six appeared at slot 1,858. The per-slot PTC check compares publication counts against distinct scheduled validator counts. The logs do not identify every author.

All 2,084 final selections used an exact prepared snapshot with zero uploads at selection. There were 609 ordinary joins, seven late joins and no hard timeouts in the long run. The peak interval ended at selection 403. Its 587,664 µs final stage included a 565,960 µs wait, 6,927 µs remote work and 14,185 µs local verification. Under the normal pip3,liv3 configuration, only one PIP3 to LIV3 transition occurred. Repeated forced switching remains outside this run.

The two Lighthouse peers logged 5 and 27 deferred receipts respectively. Joining the first receipt and import on the same peer and block root gave 32 matching imports within 80 ms of deferral and 33–104 ms after block receipt. There were no logged recheck queue refusals or failed dispatches. These logs cannot identify which wakeup won or establish that the retry ran under real channel saturation. One live log copy raced an EL2 append. It was repeated, then the closed files and both VC slashing databases were checked against remote SHA-256 digests.

## Placement and preservation

All 544 samples per side showed stable identities and valid thread masks. The 12 GiB Silver VM assigned vCPUs 0–2 to the nodes and 3–7 to the VC, with no guest swap and minimum sampled available memory of 1,933,368 KiB. The Builder cgroup on 10.1.1.80 used CPUs 0,1,8,9, disjoint from the Silver GPU service. Its 14 GiB high limit, 16 GiB hard limit and zero swap remained in force. Peak usage was 5,339,049,984 bytes with no high, max or OOM events. Both GPU hosts had 539 health samples and no service restarts.

The hash of 6,528 pre-existing leaf histories and the hash of 2,730 prior evidence files were unchanged. The new 192 signing histories brought the archived count to 6,720. Stop-time guard checks covered all 192 keys. Private signing records, the control and full chain captures remain outside Git. The dedicated run processes, tunnels and VM were stopped. The three GPU services stayed active.
