# RC3 public-01 two-slot sender trial

22 December 2026 UTC · [Operating guide](../../operations/public8288-rc3-sender.en.md) · [Per-group record](public-01-cadence.json)

## What changed

The original sender recorded 95 continuous acknowledgements with a mean gap of 11.992 seconds. It waited for receipt reconciliation and the interval timer before starting the next signing and proving pass. With four-second slots and approximately three seconds of Builder lookahead, a submission around slot +2 s was too young at the next selection. It was eligible one proposal later. Slow receipt polling and the next serial proof typically took the cycle to three slots. The Builder logs showed no extra small-loss deferrals in the paced trial.

The new sender overlaps one private proof with the receipt wait. The first paced version delivered 36 groups at two-slot block intervals, but its delay from actual launch accumulated across fsyncs. The final version targets slot +660 ms on the genesis clock and skips missed windows. It preserves the single-submission barrier and checks both ELs before promotion. A loaded system or delayed receipts can still miss the window.

Only the sender process changed. At the second handover it had persisted nonce 131 as pending and nonce 132 as staged. Read-only resume confirmed all 16 pending transactions on both ELs. The new process verified and reused the staged proof. The maintenance gap from block 603 to 607 is excluded from the steady-state measurements. No validator database, signing history, genesis allocation, GPU service, node binary or release tag was replaced.

## Evidence scope

The client built only the sender directory from `646550e73d521a138b0d599f594954fe69317998` against the clean EL tree at `cfdf6b87b02db566d089439c00c1a5733a4f7101` with Go 1.26.11, Linux amd64, CGO disabled, trimpath and no VCS stamping. The native sender suite passed on the client. The unmodified paired RC3 Builder was live throughout.

Each included wrapper used Mode 1 and PIP3 with 16 claims. Sender logs recorded remote hits, 16 uploads and no small CPU fallback. The proof SHA-256 matched the Builder verification and timing logs for each block. The T4 host's lane 0 CUDA counter advanced once for every stage in this window. The GPU timestamps are a time correlation, not a proof digest emitted by the worker. The first stage predates the process handover. This is a single-lane light-load test.

## Results

| Measurement | Observed |
| --- | --- |
| Final sender, first 22 groups | Nonces 132–153, 352 transactions |
| Submission gap from durable intent | 7.9968–8.0034 s, mean 8.0000 s |
| RPC acknowledgement gap | 7.9959–8.0057 s, mean 7.9999 s |
| Canonical inclusion | Blocks 607–649, all 21 gaps exactly two slots |
| Mean remote proving round trip | 310 ms |
| Mean Builder proof handling including local verification | 24.2 ms |
| Mean proof size | 168,042 bytes vs 90,336 bytes of raw signatures |
| T4 lane 0 CUDA work counter | 156–177 inclusive, one per proof |
| Finality | Both BNs advanced from epoch 73 to 82 with matching checkpoints |

For each group the sender checked matching successful receipts on both ELs and canonical block membership. The audit independently compared the full transaction ID set and block objects across both ELs. Both non-optimistic BNs returned the same finalized beacon root and execution bid at slot 656. Walking both canonical EL histories back from the bid hash to block 607 checked parent links and all 22 recorded block hashes.

For slots 607–669 both BNs imported all 63 envelopes. VC publication logs matched 252 of 252 expected attester duties by slot and validator and 247 of 247 expected distinct PTC participants counted by slot and VC. These are publication observations. They do not establish individual PTC inclusion or indefinite availability. At 14:07:35 UTC the sender remained active with 34 acknowledgements, 33 dual-EL inclusions and one outstanding group.

## Builder follow-up

The offline change skips only an optional extra slot of waiting when two distinct verified loss-making leaves from the same 16 keys suggest a serial stream. There must be a single exact, complete, already-due leaf. A burst, unrelated keys, expired samples, incomplete coverage, a positive saving or a profitable wave cannot use this hint. Gas, verification, minimum age and deadline checks remain in force. The new Builder was not deployed. The measured cadence came from the sender change alone. Small proofs still cost more bytes than 16 raw signatures.
