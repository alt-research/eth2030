# Silver clock recovery with automatic guest synchronization

**Passed on 18 December 2026.** Trial `cuda2048-sync1` covered Silver duties 0 through 2047 from 22:26:32 to 23:34:48 China time. Each slot lasted two seconds. [Measurements and hashes](public8288-silver-clock.json) identify the binaries, captures, source files, public profile and tests.

## Cause and change

In the [previous trial](public8288-cuda-2048.md) Lima changed guest time by about 240 ms before slot 1044. Silver's VC sampled Unix time while each BeaconNode advanced its initial Unix timestamp using elapsed monotonic time. Their slot boundaries remained offset after the step. When the VC proposed near a boundary, admission still saw the preceding slot and rejected the proposal as future.

The optional patch in leanVM-gpu commit `09db39bfb` targets pq-silver `1fcd5ca37`. Apply `gpu/silver/wall-clock.patch` from the checkout root and set `SILVER_FOLLOW_WALL_CLOCK=1` on all BeaconNodes. The live ticker samples the same Unix timeline as the VC for slot checks, scheduled phases, slot start and wake calculations. The last emitted slot and phase survive corrections during a process lifetime. A rollback waits for the next unconsumed phase. Instant-based work limits remain monotonic. The original anchored ticker remains the default. Frozen vectors and replay retain their own clocks.

The changes to slashing admission and signing guard files add tests only. A future proposal is still rejected. The synced startup floor, conflict locks and durable signing records remain enforced. The [consensus fork-choice rule](https://ethereum.github.io/consensus-specs/specs/phase0/fork-choice/#on_block) and [validator slashing guidance](https://ethereum.github.io/consensus-specs/specs/phase0/validator/#how-to-avoid-slashing) inform those checks.

## Guest clock observations

Lima guest synchronization and systemd-timesyncd were active at all 48 samples and at shutdown. The three BeaconNodes reported the opt-in flag. Clock changes were limited to the dedicated guest. The monitor compared real time with monotonic time, then matched corrections to the guest agent journal.

| Slot | Applied step in ms | Automatic correction slot | Correction in ms |
| ---: | ---: | ---: | ---: |
| 128 | +240.012 | 130 | −232.696 |
| 384 | −239.981 | 385 | +245.674 |
| 1043 | +240.040 | 1045 | −219.940 |
| 1536 | −239.983 | 1540 | +222.983 |

All three nodes accepted the same canonical block at slot 1044. The capture contains zero rejected local proposals, missed proposals or conflicting signing refusals. The network ran continuously. Separate tests covered restarting and reopening persisted leaf state. Multi-slot forward jumps can skip elapsed duties. This run qualifies the measured corrections and loads.

## Results

The [three GPU assignments](public8288-cuda.md) were unchanged. Both verification peers used the new ticker with the original leanVM verifier. A real VC controlled 192 fresh validators. Silver and the four-second P0 execution network had separate genesis states.

* All 12,288 votes were present at first read and included at duty plus two. All 8,192 aggregate headers and 12,255 distinct PTC publications matched the roster. The genesis merge took 793.480 ms. The longest of 2,097 CUDA calls took 245.241 ms. No reconnect occurred.
* Silver finalized 64 consecutive checkpoints from epoch 2 through 65. After checkpoint slot 2080 finalized, a second three-node capture matched every original row through inclusion block 2049.
* The P0 chain finalized 1,060 signed wrappers and 16,960 signatures across 1,060 blocks. The two Builders selected 756 and 304 blocks. Epochs 2 through 133 finalized without gaps. The Silver window included 1,024 submissions, selections and inclusion slots.
* The four concurrent v6/v7 streams completed 1,364 mixed batches and 5,456 verified proofs. Maximum send interval was 3,023.639 ms. Maximum full batch time was 1,092.024 ms. No measured interval reached five seconds.

| Maximum interval | Full P0 run in ms | Silver window in ms |
| --- | ---: | ---: |
| Submission | 4009.983 | 4009.983 |
| Admission | 4036.686 | 4036.686 |
| Builder selection | 4760 | 4122 |
| Inclusion | 4000 | 4000 |
| EL1 acceptance | 4163 | 4163 |
| EL2 acceptance | 4216 | 4216 |

All 4,416 prior signing files retained their checksums. The audit compared 1,344 guard records at slots 35 and 2159. The stopped guest holds 4,608 signing files including the fresh validators. The test chains were archived and the guest returned to its stopped state. All three GPU services remained active. SDK022, the legacy 8288 path, the P0 profile and defaults were preserved.

## Reproduction and limits

The Linux guest passed 15 ticker tests, 46 control tests and six VC tests. An initial parallel run exhausted file descriptors. The successful run used one thread and an 8,192 descriptor soft limit. Tests cover the 1044 boundary, rollback within and across slots, skipped phases, genesis, replay, restart floors, conflict rejection and signing state recovery. The local Python suites passed 57 tests. The two public8288 Go packages passed.

Replay the retained private records using leanVM-gpu audit commit `e6f01c80c` and the EL harness revision recorded in the measurements. The audit reads existing evidence without changing a clock.

```sh
python3 -B "$GPU_REPO/gpu/silver/clock_audit.py" "$RUN" "$SILVER_LAB" "$EVIDENCE"
python3 -B pkg/devnet/public8288/check_soak.py "$EVIDENCE/p0" 1060 1797603992 1797608088
```
