# Signed P0 user groups and recursive GPU aggregation

20 December 2026. [Measurement records](public8288-user-sweep.json) · [Pinned profile](../../pkg/research/public8288/profile.json) · [Earlier demonstration scope](public8288-demo.md)

This experiment uses the existing opt-in P0 revision, with 90-byte dependencies and the v6 verifier. It leaves the original single-transaction workload available. It covers the pinned prototype only. No new fork activation, change to SDK022 or production key migration is involved.

## What was signed

Each of 1,024 independent ephemeral LeanSPHINCS keys authorizes one type-6 transaction for its own funded test wallet. The Mode 5 dependency resolves the signing digest of that transaction. The wallet checks its key and digest with HASCLAIM before approving. Transactions use nonce zero on test chain ID 8288002. The isolated signer releases the secret handles and retains only public keys and signatures.

The workload orders signatures by resolved dependency and orders the transactions in each wrapper by hash. It admits 16 users at a time in Mode 0, builds a verified proof and re-admits the same 16 transactions as a proof-only Mode 1 wrapper. The recursive Builder receives only the latter objects. A change in the candidate drops redundant groups and preserves the full input proof for partially retained groups. Intermediate outputs contain only the intersection with the final statement. Any missing coverage fails before the first GPU request. The largest recursive measurement combines 64 groups using four requests of 16 children and a final request over four results.

## Measurements on the two Tesla P40s

Both routes ran concurrently against the same corpus. The third GPU, an RTX 2080 Ti, served a separate two-second Silver chain. Each P40 is timed individually. No proof is striped across GPUs. Each value below is a single measured selection on each route, in A / B order. All times include the caller's projection, service work and inline local checks. They exclude creation of the leaf proofs and the extra independent verifier. The direct path can reuse LIV3 inventory. The recursive path starts with complete proof-only inputs. At 16 users it just checks and reuses one child.

| Users | Raw signature bytes | Direct bytes A / B | Direct seconds A / B | Recursive bytes | Recursive seconds A / B | After 25% removal, seconds A / B |
|---:|---:|---:|---:|---:|---:|---:|
| 16 | 90,336 | 168,272 / 168,272 | 1.074 / 0.053 | 168,272 | 0.005 / 0.005 | 0.888 / 0.673 |
| 32 | 180,672 | 182,408 / 182,408 | 2.181 / 0.884 | 182,408 | 1.192 / 0.941 | 1.193 / 0.870 |
| 64 | 361,344 | 181,576 / 181,576 | 2.622 / 0.983 | 209,048 | 1.726 / 1.221 | 1.838 / 1.310 |
| 128 | 722,688 | 184,768 / 191,432 | 3.877 / 1.621 | 216,128 | 3.730 / 2.592 | 3.191 / 2.197 |
| 256 | 1,445,376 | 184,960 / 199,984 | 5.957 / 2.677 | 223,952 | 6.133 / 4.329 | 5.894 / 4.027 |
| 512 | 2,890,752 | 205,848 / 185,536 | 8.230 / 4.892 | 186,016 | 13.747 / 9.409 | 13.784 / 9.392 |
| 1,024 | 5,781,504 | 197,720 / 197,432 | 14.728 / 9.222 | 191,968 | 26.912 / 18.287 | 27.751 / 19.382 |

The 64 leaf calls took 68.274 / 53.633 seconds in total. They were generated sequentially before selection. Direct proof bytes depend on inventory and the aggregation tree. At 1,024 the two direct traces restored 1,008 / 1,024 records and reported 14 / 13 trees. Both proofs verified against the same union. Every pruning case discarded every fourth transaction, accepted the resulting proof for the smaller union and required rejection against the original union. At 1,024 this leaves 768 users and a 191,840-byte proof.

### Break-even

The denominator is 5,646 signature bytes per selected user. The numerator is the final proof alone. Both exclude transaction bytes, dependency entries, RLP, transport and preprocessing. Four additional independent 64-user corpora covered every width from 16 through 40 plus 48 and 64. Together with the main corpus these give five samples around the crossover. The two P40 runs on identical inputs count once.

* Direct aggregation first saved bytes at 33 users in all five samples.
* Recursion first saved bytes at 34 in two samples and 35 in three. At 34 the savings ranged from −588 to +212 bytes. At 35 every sample saved 4,258 to 5,378 bytes.
* A practical starting point for this workload is about 40 users per selection. Recheck actual proof cost and remaining block time for other trees. The 96.68% saving on one 1,024-user proof requires much more than a four-second slot.

## Canonical replay

Two independently generated Lighthouse networks used the same signed EL corpus and the same 64 proof-only wrappers. Each has two ELs, two beacon nodes and two validator clients, with a four-second slot and eight slots per epoch. Both networks started at the same time. The sender submitted only to EL2. The independent verifier reconstructed each claim from the public key and transaction hash. The audit checked ordered receipts, both Engine bodies, both historical CL envelopes and both commitments after finalization. A second pass joined the proof digest and height to the producing Builder, required GPU AGG3 with zero raw uploads, checked the EL1 peer admissions and matched both Engine acceptance logs.

| Wave | Finalized epochs | Proof blocks | Groups split | Blocks saving bytes | Total proof bytes | Savings vs 5,781,504 bytes | Aggregation p95 / max (s) |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 2 | 2–9 | 64 | 63 | 0 | 11,680,816 | -102.04% | 1.469 / 1.584 |
| 5 | 2–4 | 26 | 64 | 25 | 5,031,120 | 12.98% | 1.905 / 1.912 |

All 90 proof-bearing slots were consecutive within their respective runs, starting from slot 1. The low-density run sent two wrappers every eight seconds with a 1.4M genesis gas limit. The high-density run sent up to five at the same cadence with a 2.06M genesis gas limit. The low-density chain alternated between 27–29 users and 3–5 users per block. None of these blocks saved bytes. The high-density chain produced 25 blocks with 39–41 users and a final block with 23 users. That last proof cost 79,222 bytes more than its signatures. Differences in the two routes, CPU placement and block populations preclude attributing timing differences to the batch size alone.

### Timing limitations

Lighthouse reported five late or delayed local broadcasts. The two-group chain logged 1,173 ms at slot 1. The five-group chain logged 1,152, 711, 539 and 600 ms at slots 1, 6, 20 and 22. All of those slots finalized. Both small networks also reported low peer counts and topics without subscribed peers for attestations or sync messages. The measured Builder interval excludes subsequent beacon publication. These results demonstrate finality in the two-node setup. Production gossip latency, higher fan-out and sustained 1,024-user blocks remain unqualified.

### Recovery and history

An initial beacon dial returned HTTP 200 without a connection. A later trial stopped after 34 admissions when the first finalized receipt burst hit HTTP 429. The new isolated harness checks the peer count, retries an unconnected dial twice, paces each EL's canonical reads 15 ms apart and bounds retries on 429. Ambiguous writes are never retried. These preliminary captures and signing databases were retained separately. Each completed run started from fresh CL keys. The replay used source 7d5c3009 with CUDA service tree 9bcb4e2cc. The local sweep initially used the same P0 selection implementation before the dense width scan was added. The Linux workload and EL rebuilt byte-for-byte at 5373b151. All 64 leaf wire objects matched between the two sweeps and the replay. The JSON records the setup and digests, final block and proof identifiers, all main sweep widths and the four additional crossover windows. Raw proof bytes stay in the private captures.

The simultaneous Silver check covered slots 0–255, all 1,536 committee positions and 272 GPU replies. Three nodes agreed on consecutive finalized epochs 2–9. After epoch 9 the complete observed inclusion window matched a fresh ledger read through slot 288. All 6,720 earlier leaf files kept their digest. The new 192 signing histories were retained separately. Previous P0 slashing database checksums and the digest of 2,792 earlier evidence files were unchanged.

## Reproduction

From the Go module root use the [isolated CUDA setup](../../pkg/core/public8288/README.md#measuring-public-builder-latency), its pinned package and a fresh local work directory.

```sh
umask 077
go build -o "$BUILD/workload" ./devnet/public8288
python3 -B devnet/public8288/users.py "$BUILD" 1024 "$WORK/users.bin"
"$BUILD/workload" sweep "$BUILD/n.nupkg" "$SOCKET" 1024 \
    <"$WORK/users.bin" >"$WORK/sweep.jsonl" 2>"$WORK/timing"
python3 -B devnet/public8288/sweep_report.py "$WORK/sweep.jsonl" "$WORK/timing"
head -n 64 "$WORK/sweep.jsonl" >"$WORK/groups"
```

Repeat on the other v6 CUDA route using separate output files. For a dense width scan, generate fresh 64-user files and pass 64 to the sweep. For each chain, use a fresh P3 run directory, the existing CUDA bundle and two socket endpoints. Set S3_FRESH_TEST_KEYS=1, S3_SESSIONS=pip3,liv3, SILVER_8288_BATCHES=64, S3_MODE1_GROUPS to the groups file and S3_MODE1_WAVE to 2 or 5. Run the usual devnet/public8288/run.py with the build and service directories. After it exits successfully, run the following on the closed capture.

```sh
python3 -B devnet/public8288/finalized_report.py "$CAPTURE"
go test ./core/types ./core/pq8288 ./core/block ./core/dependency8288 ./txpool ./core/public8288 ./devnet/public8288
python3 -B -m unittest discover -s devnet/public8288
```

The report checks recorded work after the live cryptographic checks. Keep the signed corpus, validator files and private deployment captures outside the repository.
