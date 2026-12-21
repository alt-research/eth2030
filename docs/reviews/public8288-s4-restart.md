# Silver two second slots under shared load

This review covers leanVM-gpu changes through `4f5b6f285` and the fixes at `f97405548523c0e69a66c3ca84d72bec78582f80` on `codex/silver-remote-s4`. It uses [pq-silver 1fcd5ca37](https://github.com/gattaca-com/pq-silver/tree/1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8), the original locked dependencies and the original [P0 profile](../../pkg/research/public8288/profile.json). The [evidence index](public8288-s4-restart.json) binds the results to executable hashes and private log digests. The preceding [genesis qualification](public8288-s4-genesis.md) remains reproducible with the revised auditor.

## Review findings

* **High, incomplete first read under contention.** During a fresh mixed run, VC publication responses for slot 98 arrived at approximately 613, 655, 683, 689, 738 and 760 ms. At about 703 ms the planner dispatched four positions. Its shared margin multiplier had climbed to 3.82. The first read at 1209 ms still saw four, although the canonical block at slot 100 included all six. `gpu/silver/planning.rs:34` bounds the queue allowance for a small first leaf to one extra nominal leaf duration. This only affects collection when no earlier target has reserved the prover. A deterministic test reproduces the split and exercises both the last vote and a missing vote.
* **High, loss of preference delivery state.** A new VC process used to start with an empty slot budget and an empty delivery cursor. Repeating an accepted preference could spend another leaf or trigger the existing refusal of older duties. `gpu/silver/pacing.rs:123` reserves the allowance on disk and binds each target to the public key and signing root. Lines 153 and 168 persist signed bytes and acknowledgement state. `gpu/silver/install.py:233` schedules a failed publication for a later slot. A retry with saved bytes goes through the normal publication path. The signer continues to own the leaf records and conflict rules.
* **High, borrowed time.** A remote merge could use the full duty deadline while an earlier reservation had already shortened its scheduling horizon. `gpu/silver/install.py:41` and `gpu/silver/planning.rs:80` use the earlier bound at dispatch. Handshake, queueing, reconnect and verification share it. The adapter reserves 40 ms for verification. In flight GPU work remains nonpreemptible.
* **Medium, false positive publication counts.** A substring match could count a negative response as a success. `gpu/silver/audit.py:126` and `gpu/silver/audit.py:147` now exclude those responses. The auditor can measure a separate recovery interval and compare payload publication counts to the actual PTC assignments. Negative tests cover duplicate publications, missing positions, invalid proofs and a corrected merge arriving after a partial first read.

## Scope of the measurements

The active network used an independent genesis, 192 fresh keys, four signer tiles, three geth instances, a proving Silver node and two stock Silver peers on an arm64 Linux VM. The VM connected to the Mac through a forwarded Unix socket. The two tenants used separate mTLS certificates and the same single Metal scheduling slot. The live VC required both `--pace-vc` during installation and `SILVER_VC_PACE_PREFERENCES=1` at launch. The node used `SILVER_XMSS_R3` and the default predictive strategy. These switches remain optional.

For each measured duty the check requires six accepted attestations, all six claims available on the first read, four aggregate header responses and six distinct positions voting for the canonical root at the first eligible inclusion two slots later. Each block proof must match coordinator output and both peers' successful gossip imports. Each observed finalized root must match the corresponding canonical header in the window. The timing check requires a complete merge before 1000 ms at cold genesis and before 1200 ms on every slot.

PTC assignment uses weighted sampling with replacement. The first two epochs were decoded from the genesis SSZ PTC window. Later epochs used matching assignment lists from the three duty APIs for all 192 validators. Slot 37 had five distinct validators. Each distinct validator owes one publication per slot. The log check counts accepted responses and cannot identify each signer inside an HTTP batch.

The staged installer rejected modified duty source before writing the adapter. Without its VC flag it preserved the VC source. A new installation reproduced the patched source. The integrated release rebuild produced byte identical node, VC and replay binaries. The VC suite passed 102 tests with pacing enabled and 102 with it disabled, including publication failure followed by byte identical replay and acknowledgement. Ten adapter tests, eight audit tests, thirty profile tests and two sidecar tests passed. Release Clippy passed with warnings denied. P0, the targeted execution, txpool, Engine, payload, eth and RPC tests and the historical pq8288 module passed.

The pinned Silver tests passed 225 cases including two real prover cases run separately. The full EL configuration package passed including the SDK022 profile checks. The Metal service exercised isolation between two certificates, eight concurrent streams, verified child reuse, queue expiration behind a paused EL worker, replacement of a dead worker and reconnect with full child proofs.

## Live observations

| Voting slots | Ordinary first reads | Earliest canonical positions | PTC responses | Latest complete merge | Verified EL calls |
| --- | ---: | ---: | ---: | ---: | ---: |
| 0 through 419 | 2520/2520 | 2520/2520 | 2517/2517 | 909 ms | 592 |
| 473 through 984 | 3072/3072 | 3072/3072 | 3068/3068 | 441 ms | 740 |

All 985 voting slots belong to one network. The table separates the uninterrupted initial window from the 512 slots immediately following a VC crash. The [index](public8288-s4-restart.json) also reports the exceptions across the full run. Genesis completed in 698.314 ms. Terminating the active Silver worker after sequence 289 at slot 285 left the next request with the standby. The coordinator replaced the standby.

**The full run failed the zero loss gate.** Slot 421 was imported locally at about 880 ms. Its last VC attestation response came at 1481 ms. Slot 422 was assembled at 498 ms and imported locally at 1554 ms, then left the canonical chain. All three nodes returned no canonical header at 422. The VC recorded no payload data to sign for 422. The first read was absent at 421 and 423 and had zero claims at 422 and 425. These four slots lacked 16 aggregate header responses in total. Across all 985 voting slots the VC recorded 5910 of 5910 ordinary publications and 5896 of 5902 payload publications. All six positions for slot 420 were first included at 423. The six positions for each of 422 and 423 appeared at 427. Slot 421 had no inclusion through block 986.

This interval combined a slow block signature (219 ms at 421), late block imports, prover timeouts and worker replacement. Verified EL call duration peaked at 3328 ms against a 927 ms median. The VM had 8 GiB RAM and used up to about 1.8 GiB of temporary swap in the recorded samples. The timing evidence cannot attribute the slowdown to a single process. Votes arriving after a read cannot be included retroactively. Do not extend consensus deadlines or treat deferred inclusion as on time. A further qualification should isolate CPU and memory for the VM and record worker queue, proving, verification and host scheduling times separately during repeatable load spikes.

The operator killed the VC at slot 472 after its fourth aggregate header response and relaunched it with the same keys, data directory and genesis, without the initialization flag. The issued allowance and 56 stored receipts survived. All 1344 checksummed duty records across 192 keys were monotonic. The first slot after restart was 473. No proposal preferences were duplicated in the measured logs. The recovery ledger covers blocks 473 through 986 and 381 health samples. All three nodes agreed on canonical finalized roots for every epoch from 2 through 28 across the run. The temporary VM swap was removed after the test. The signed histories remain in place.

The two windows used 16 record v6 calls from a rotating set of signed records with independent local verification. There were 1398 fully timed calls across the 985 voting slots. Live committee proofs often reported zero GPU trees. The 514 canonical proof entries in the recovery ledger reported 22 trees. The separate large committee replays below establish actual Metal execution.

## Metal replay

Both strategies used the pinned five slot replay and two prover cores with its 7200 ms read. The late curve uses `600:0,2600:96,5500:99.75,5900:100`. Every first read reported 1500 claims. All merges settled successfully and the Silver adapter verified every result.

| Arrivals | Strategy | Votes | Merges | Reused children | Metal trees |
| --- | --- | ---: | ---: | ---: | ---: |
| Early tight | predict-merge-time | 7500/7500 | 55 | 50 | 125 |
| Early tight | predict-distribution | 7500/7500 | 54 | 49 | 140 |
| Late | predict-merge-time | 7500/7500 | 41 | 36 | 99 |
| Late | predict-distribution | 7500/7500 | 67 | 62 | 167 |

The replay does not establish support for 1500 votes in two seconds. Retain the current defaults, SDK022, the historical 8288 rules, P0 pins and existing signer records. Keep the delivery cache together with the signing directory. It cannot detect a rollback of the entire directory or reconstruct preexisting HTTP acknowledgements. A crash after leaf reservation but before persisting the signature can consume another leaf on retry.

## Rechecking the private evidence

Run these commands at the indicated GPU revision with `LOGS` pointing to the local evidence directory named in the index. Each window uses the same genesis timestamp. The recovery window must include the earlier preference responses in the VC log. The index includes the full interval exceptions, including slots outside the two passing windows.

```sh
python3 -B gpu/silver/audit.py 419 --logs "$LOGS" --ptc "$LOGS/ptc.json" --two-second-genesis 1797523527
python3 -B gpu/silver/audit.py 984 --first 473 --logs "$LOGS/recovery" --ptc "$LOGS/recovery/ptc.json" --two-second-genesis 1797523527
for run in replay predicted defaultlate late
do
    python3 -B gpu/silver/audit.py 1500 --replay "$LOGS/$run-events" "$LOGS/$run.log" "$LOGS/$run-server"
done
```
