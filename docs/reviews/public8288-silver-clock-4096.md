# Silver clock crossings and recovery on three GPUs

Trial `cuda4096-sync2` passed on 19 December 2026. The [measurements](public8288-silver-clock-4096.json) bind the failed reproduction, fresh run, restart, builds, audit tools and capture hashes. Private logs and signing material stay outside Git.

## How the failure happened

The [previous correction](public8288-silver-clock.md) aligned the BeaconNode ticker with the VC's Unix clock. A guest clock step could otherwise leave the node's monotonic anchor permanently out of phase with proposal time. Those injections were inside slots.

A crossing exposed two more paths. After a backwards step the duty clock emitted no new phase. The caller treated that as ordinary idle time and sampled a lower slot for its scheduling pass. Also, the HTTP loop drained requests before the next duty tick. A signature completed after the correction could leave the VC while its slot was still in the future.

In `cuda4096-sync1` the clock moved from 384 back to 383. A local attestation failed the future-slot check before the lock and returned HTTP 400. Only five votes were published and available on first read. Blocks 386 and 387 both carried bitmap `0x6f` for duty 384. The run was stopped, archived and excluded from acceptance. GPU latency did not explain this missing vote.

The opt-in VC now distinguishes a paused scheduler from an active slot between phases. It parks signing dispatch and outgoing requests while polling the network. An in-flight vote may use its identical signed bytes once more in the original slot only after an explicit indexed future rejection of every entry. Other errors retain normal handling. This fallback was tested separately. No retry was needed in the successful run. The [future-block rule](https://ethereum.github.io/consensus-specs/specs/phase0/fork-choice/#on_block), startup floor, durable leaf reservations and conflicting-root rejection remain enforced.

On restart, every shard supplies a floor from its existing locked and checksummed records. Attestation epochs contribute their first slot. Block, envelope, aggregate and PTC records contribute actual slots. Preferences and RANDAO may refer to future slots and do not advance this floor. A previously recorded block or envelope also fences new proposals through its slot. No guard file was rewritten to reset progress.

## Continuous qualification

From 00:32:56 to 02:49:28 China time, three Silver nodes and one VC with 192 fresh validators ran two-second slots alongside a separate signed 8288 EL/Lighthouse chain and four concurrent v6/v7 streams. The 2080 Ti served Silver v9. One P40 served the two Builder sessions using LIV3 and PIP3. The other P40 served the mixed streams. The three services had zero restarts across 93 health samples per host. The trial used dedicated GPUs and a shared host workload.

Automatic guest synchronization remained active. The guest crossed forwards at slots 128, 1043, 2175 and 3199 and backwards at slots 384, 1536, 2688 and 3712. Every applied step was within one millisecond of 240 ms in magnitude. Each correction matched the guest agent journal and an independent real-time versus monotonic observation. The agent also corrects accumulated drift. At 1536 a prior guest offset of −46.427 ms and a −240 ms step produced a +286.513 ms correction. The audit accounts for measured pre-step offset and retains the 20 ms residual bound.

| Measurement | Result |
| --- | ---: |
| Duties 0 through 4095 with six publications and six votes on first read | 4096 / 4096 |
| Committee positions included at duty plus two | 24576 / 24576 |
| PTC publications against deduplicated per-slot roster counts | 24504 / 24504 |
| Aggregate headers | 16384 / 16384 |
| Slowest complete merge from slot start, including genesis | 859.016 ms |
| CUDA replies and minimum remaining margin | 4188 and 108.885 ms |
| Consecutive shared finalized checkpoints | 128, epochs 2 through 129 |
| Matching three-node ledger rows reread after checkpoint 4128 | 4098 / 4098 |
| Concurrent v6/v7 proofs and maximum stream interval | 10908 and 3024.882 ms |

The replacement run included all six positions for duty 384 in block 386 with bitmap `0x7f`. The P0 chain finalized 2084 wrappers covering 33344 signatures, with 2048 selections in the Silver interval. Both EL nodes accepted the canonical payloads. P0 epochs 2 through 261 had no gaps. No interval reached five seconds.

| Maximum interval in ms | Full P0 trial | Within Silver |
| --- | ---: | ---: |
| Submission | 4010.231 | 4010.231 |
| Admission | 4055.548 | 4055.548 |
| Builder selection | 4759 | 4401 |
| Inclusion | 4000 | 4000 |
| First EL import | 4211 | 4211 |
| Second EL import | 4506 | 4506 |

## Separate restart on the same chain

After the continuous audit, the VC received SIGKILL at slot 4264 about 1663 ms into the slot. It restarted against the same directory without leaf initialization. All four shards loaded their 192 keys in 65.411 ms from termination. Duties 4256 through 4350 covered 570 of 570 positions, 567 PTC publications and 380 aggregate headers. The three nodes agreed through finalized epoch 136. The audit compared 1344 records across the restart and found progress for every key. No older or conflicting duty was authorized.

The fresh key range 0 through 8191 covers the finalized tail. The 4608 signing files preceding both trials retained their hashes, as did the additional 192 from the failed trial. The stopped guest now holds 4992 files and both chain archives. The three GPU services remained active. SDK022, legacy 8288, P0 profile, signing formats and default behavior are unchanged.

The live restart occurred after publication and before the next duty. It does not establish uninterrupted service for arbitrary downtime. Multi-epoch jumps and a crash after reservation were exercised in tests. Skipped slots cannot be recovered retroactively.

## Reproduction

The Silver base is `1fcd5ca37`. Apply the preference scheduler first, then the leanVM-gpu clock patch. Set `SILVER_FOLLOW_WALL_CLOCK=1` on all three BeaconNodes and the VC. Beacon binaries came from `98c314102` and the corrected VC from `dde3c018a`. The later context-only patch change `bad916f69` applies to plain and paced checkouts and produced byte-identical patched sources on the paced checkout. The two verifier peers kept the original proof verifier. Remote services ran `9bcb4e2cc`.

The Linux guest passed 15 ticker, 46 control and all 114 VC tests. Local suites passed 34 audit, 12 mixed and 14 EL Python tests plus the public8288 Go devnet and research packages. The previous 2048-slot capture also passed replay. Replay commands use private evidence directories and leanVM-gpu revision `a47aecd5d`.

```sh
python3 -B "$GPU_REPO/gpu/silver/clock_audit.py" "$RUN" "$SILVER_LAB" "$EVIDENCE" --slots 4096
python3 -B "$GPU_REPO/gpu/silver/restart_audit.py" "$RUN" "$EVIDENCE"
python3 -B pkg/devnet/public8288/check_soak.py "$EVIDENCE/p0" 2084 1797611576 1797619768
```
