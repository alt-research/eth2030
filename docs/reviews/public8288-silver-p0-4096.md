# P0 Builder and Silver mixed trials, 19 December 2026

**Both complete trials failed the combined release gate.** The [first capture](public8288-silver-p0-4096-first.json) and [repeat capture](public8288-silver-p0-4096-repeat.json) include failed intervals, build and input digests, worker settings, signer counts and finality roots. The original captures, signing material and failed strict audit remain private. No SDK022, historical 8288, default protocol or P0 profile change was made.

## Method

Each trial used fresh test keys and independent genesis states. Three Silver nodes, three execution clients and a real VC with 192 validators ran 4,096 two-second slots from genesis. The inclusion window extended through slot 4,097. The three nodes agreed on that entire window again after epoch 129 finalized. Automatic time synchronization was active.

A separate two-EL, two-Lighthouse signed P0 network started 96 seconds earlier. It covered both edges of the Silver window with 2,084 transactions of 16 signatures each. Each node verified each block. The normal mixed policy used pip3,liv3 with no forced session or injected delay. A P40 served Builder work. The second P40 served four concurrent v6/v7 streams. The RTX 2080 Ti served Silver. The deployed service revision was 9bcb4e2cc and the Silver audit tree was 3fd2bc6e7.

The failure threshold is an interval **at or above 5,000 ms**. Count every adjacent pair for submission, admission, verified selection, canonical inclusion and first acceptance on each EL. Retain both the whole P0 trace and the overlapping intervals at Silver boundaries. Check mixed stream cadence including the edges independently. Require every VC publication, first complete read and earliest possible inclusion. A later inclusion cannot repair a missed deadline.

| Measure | First, 746ab143 | Repeat, 1aa1a8f9 |
| --- | ---: | ---: |
| Timely committee positions | 24,576 / 24,576 | 24,575 / 24,576 |
| First reads with all six votes | 4,096 | 4,095 |
| Slot-matched PTC publication counts | 24,510 / 24,510 | 24,499 / 24,499 |
| Consecutive Silver finalized epochs | 2–129 | 2–129 |
| P0 transactions finalized | 2,084 | 2,084 |
| Consecutive P0 finalized epochs | 2–261 | 2–261 |
| Maximum submission / admission interval, ms | 4,009.967 / 4,309.464 | 4,012.416 / 4,211.690 |
| Maximum selection / inclusion interval, ms | 4,528 / 4,000 | **5,790** / 4,000 |
| Maximum EL1 / EL2 first acceptance interval, ms | **5,148 / 5,118** | 4,634 / 4,808 |
| Four-stream batches / proofs | 2,727 / 10,908 | 2,727 / 10,908 |
| Maximum mixed stream interval, ms | 3,019.272 | 3,379.562 |
| Sampled affinity checks per GPU host | 541 | 540 |

PTC comparisons use the scheduled distinct validator count per slot. Weighted sampling can choose a validator multiple times. The VC logs give counts, without per-publication identity attribution.

## Selection and import findings

The first run had one PIP3 to LIV3 transition at 3,988 ms. The remaining 2,082 pairs were LIV3 to LIV3. The one expired preparation at block 770 recovered all 16 records with GET3. EL1 first accepted block 682 after a 5,148 ms gap and EL2 first accepted block 673 after 5,118 ms. Both envelopes came from gossip. Arrival to acceptance took 621 and 1,133 ms respectively. Stage timing was absent in this build. The logs cannot identify which internal stage was slow.

The repeat added public P0 import timing and explicitly set S3_LOCAL_THREADS=2. The guest chain directory also moved to a larger volume. All 2,084 verified selections actually used LIV3, including the node configured for PIP3. All five over-limit selections came from that node. The JSON interval indices identify the preceding sample, so the heights below are one higher.

| Height | Gap, ms | Join wait, µs | PRE3 round trip, µs | Cache lookup, µs | Final selection work, µs |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 258 | 5,738 | 401,457 | 1,236,392 | 12,625 | 1,756,584 |
| 721 | 5,759 | 400,669 | 1,228,542 | 6,949 | 1,782,149 |
| 837 | 5,342 | 400,215 | 936,902 | 10,739 | 1,483,050 |
| 939 | 5,043 | 389,246 | 0 | 710,413 | 1,135,135 |
| 1,818 | 5,790 | 402,096 | 1,245,059 | 6,846 | 1,809,472 |

Of 18 expired waits, 11 restored 16 records with GET3. Seven required PRE3 and SEL3 after GET3. Four of those seven exceeded the interval limit. All final proof selections reported a remote hit, including selections after a fresh upload. The upload timer includes remote processing. No transport-only or GPU-only latency is inferred. At height 939 an exact preparation joined successfully. The cache lookup consumed 710 ms. The trace does not separate file open, body reads and scheduling stalls.

These runs do not reproduce a slow protocol switch. For forced route and expiry coverage see the [earlier controls](public8288-builder-controls.md). A canceled exact preparation now leaves only the signed snapshot digest as a routing hint. A reconnected client still authenticates the input and verifies the proof locally. No ticket or verification result is restored by the hint.

## Silver failure and resources

At duty 1,856 the repeat VC published six attestations. The first merge contained two. The canonical proof in block 1,858 was assembled during duty 1,857 with one child and three new votes. It carried five positions (mask 31). Block 1,859 carried the sixth position for the same head, giving eventual mask 63. The strict CUDA audit stopped with `wrong CUDA proof for slot 1856`. Its expected proof was absent from the duty-slot receipts. The digest matched the later merge. Both peers verified the imported blocks. The diagnostic counts and finality checks were computed separately and the strict failure is retained.

VC signing warnings reached 314 ms. The last attestation publication was acknowledged 1,021,437 µs into the duty. Host samples bracketing the duty showed swap use rising from 11,443 to 12,225 MiB and 60,890 additional swap-outs in ten seconds. This supports host pressure as a possible contributor. The samples cannot attribute a specific pause to swapping.

Builder and mixed service masks were disjoint across physical cores and SMT siblings. Silver ran on the other host. All sampled masks matched and all three services reported zero restarts. The masks do not reserve cores against unrelated work. The local cap bounds worker pools per process. It does not reserve RAM, block device bandwidth or local cores. The trials differed in host load, volume, keys, worker settings and instrumentation. They cannot isolate the effect of the cap.

## Preservation and follow-up

The signer archive grew from 5,760 to 5,952 and then 6,144 entries. Both prior-history comparisons matched. Each stopped VC retained 1,344 signing records for 192 keys. The prior evidence digests covered 2,537 and 2,581 files. The test chains and VC state were archived, the temporary VM was stopped and the three existing GPU services were left running.

The cache header optimization in 1104a41d followed the measured runs. It rejects a mismatched scoped digest after 32 bytes. Local validation covered reopen, fragmented reads, collisions, size bounds, the public adapter race suite, native session isolation, eight Go packages and 42 Python tests. The post-run EL binary SHA-256 is `f6968541704f273c91d83fa26ab9c7763fd3bb4a54b83f483c33c3d01a52005f`. Neither capture validates its effect on live latency.

Keep the gate open. Next compare late unpublished PRE3 work against immediate cancellation using the same two isolated tenants. Measure server queue, compute and inventory publication times. Recheck Silver on a host with reserved memory for the VM and VC. Repeat all gates together before claiming a pass.
