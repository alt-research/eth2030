# Public8288 offline changes and joint test procedure

The deployment is still experimental. [P0](../designs/eip8288-public-p0.md) defines
the fork, extended Mode 5 claim and guest used by both clients. The Builder policy
only applies to the paired experimental path. No fork choice, verification rule,
signature format, signer storage, SDK022 route or default network has changed.

## Changes since P6

- For a four-second paired proposal the fee order can separate two leaves that
  already share a verified proof. The planner compares whole 16-user leaves among
  the first five origins, retaining the oldest origin and previously selected due
  transactions. It checks live claims, reservations, remaining time and the cost
  of an isolated 16-user tail. It cannot make a sparse stream profitable on every
  block. Inclusion can still require a loss when the oldest transaction is due.
- For a final two-input, proof-only request, a failed initial dial or a validated
  AGG3 status 3 can use the partner once with at least 1.95 s left on the original
  deadline. The host lease is nonblocking. A lost reply followed by a failed
  reconnect, local rejection, probe, occupied lease, raw record or late reply
  cannot authorize the handoff. Both clients verify the returned proof. The
  partner's local verifier warms during paired startup. No new GPU service is used.
- Paired mixed reports reject any wait above 12 s measured from first send to peer
  envelope import, including retries. They count waits above 8 s separately.
  Arrival schedules are checked to within 750 ms. Preloaded cold trials are separate.
- The harness retains the first profitable finalized sample of at least 48 users
  after matching both EL and CL copies and checking the exact commitment locally.
  Its public keys, transactions and proof are sufficient for offline replay.

## P7 and P8 review on 21 December

P7 now checks exact verified unions before considering supersets for small
paired selections. Previously a newer, larger root could hide an exact
two-leaf proof when the worker was unavailable. The planner compares residual
costs even when the first eligible triple already fits. It evaluates each
alternative against the due IDs in the original plan, rechecks time and
capacity after planning and falls back to a feasible prefix if necessary.
Partial or overlapping inventories cannot grant additional coverage.

P8 distinguishes a failed length prefix from a lost AGG3 reply. The former can
reconnect because the body was never sent. On a missing reply the paired client
discards the connection and suppresses same-call resubmission, standby handoff
and automatic subtree repair for the ambiguous result. The next new selection
can open a fresh connection. An uncertain result may therefore cost a proposal.
Existing nonpaired transport policy and explicit worker timeout probes remain
separate. AGG3 status 3 means unavailable and does not establish worker retirement.

Only the local proof worker starts for a proof-only partner. Collector checks
use the Builder worker, keeping the import worker independent. Paired shutdown
cancels active foreground and background work before closing either client.
The handoff check requires a single matching CUDA result on the configured
tenant, positive tree count, no cache hit or raw upload, sufficient budget,
a matching Builder invocation in order and the same finalized payload.
The joint report additionally checks the fixed irregular seed, both tenant
totals, byte savings, time window, PTC count and finalized Silver tail.
GPU telemetry shows device activity. It cannot independently attribute a
particular proof to a physical GPU.

## Local checks

On 21 December 2026 the EL and workload built locally. Eleven Go package tests,
seven targeted race packages, eight vet targets, the Go profile tests, both locked
offline Rust vector tests and 97 Python tests passed. The second review ran targeted paired regressions
five times with the race detector. Two further race-enabled runs of the pinned
native v6 verifier exercised proof-only startup, a busy import lane and a
partner worker restart. Reproduce the latter from `pkg` with the P0 NuGet file.

```sh
P1_PACKAGE="$NUPKG" go test -race -count=2 -tags public8288_native ./core/public8288 -run '^TestPublicPairedOfflineReadiness$'
```

The live CUDA tests are environment gated. The two lab hosts were powered off and no new hardware trial ran.

The [P6 archive](public8288-p6-clock.md) was used to check both 32,768-user
corpora, clock coverage, device telemetry on the staggered window and independent
signer sets across three completed captures. The staggered report reproduced
byte for byte. The sparse report still failed on missing peer admission. The
Silver raw logs and final ledger reproduced 43,008 positions, 42,873 distinct
PTC publications and epoch 225. The two archived corpus checks completed in
3.76 s with about 42.4 MiB maximum resident memory on the review host.
This measurement covers the offline input check only.
Old captures lack the new sample and cannot qualify the new binaries.

## Run order after power-on

1. Preserve the interrupted P6 repeat on the EL host, including both VC databases,
   any WAL files, the EL journal and all logs. Do not restart those signers.
   Confirm the CUDA endpoint identities, clocks, free disk, CPU sets and local
   verifier hashes. Keep the [P5 isolation](public8288-p5-gas.md) and
   [P6 controls](public8288-p6-clock.md). Use the existing qualified v6 service
   at `020d0412c51e32bd374d0659f29e8b89d0728979` and Lighthouse
   `61e72a585211ebd75ed4d1596380ffa41f8412e9`.
2. [Bind the deployed tenant plan and run both live checks](public8288-p9-p11.md#bind-the-isolated-cuda-trials-to-the-current-registry).
   Keep the resulting recovery.json in the private plan directory. The
   recovery and handoff tests must both pass on the same source revision.
   Check the four sockets and active certificates before each replay.

3. Use a fresh working directory and fresh validator keys for each chain. Use the
   same signed public corpus, EL and CL builds for all trials. Keep paired mixed
   settings, the RC2 adaptive policy with no fixed reductions, 2,048 groups, 185 s lead and the same CPU split.
   Unset unused arrival variables. Start the host clock trace and two-second GPU
   telemetry before genesis. Keep Silver active for the whole EL finality window.
   Two full EL trials fit in the original 7,168-slot Silver schedule. Use a fresh
   Silver network and independent guards for the third trial.

| Pattern | S3_MIXED_GAS | S3_STAGGERED | S3_ARRIVAL_SEED | Savings gate |
|---|---:|---|---|---|
| Sparse | 3000000 | unset | unset | Net positive |
| Staggered | 3300000 | 1 | unset | Every proof positive |
| Irregular | 3300000 | unset | 8288 | Net positive |

The irregular schedule fixes 2,048 independent release timestamps in a 6,553.6 s
window before the run. This is synthetic traffic. Retain the seed even on failure.
All patterns require complete receipts, 2,048 peer admissions, continuous finalized
payload slots, no optional proof fallback, no publication warning, all Silver
positions and distinct PTC publications, and a finalized Silver tail. A clock
step is reported separately. Absence of a step cannot establish real step recovery.

4. Preserve the complete `network/genesis.ssz`, `network/config.yaml`, `sample.json`, setup, canonical records, logs,
   checkpoints and stopped VC databases. Only use closed, checkpointed SQLite
   archives for the read-only history check. The registry must match the 23/9
   partition assigned at genesis and each validator must have attested. Retain the original Silver guards,
   numbered guard and ledger snapshots, final ledger, watch, receipts, PTC and VC
   logs, stopped guards and before/after signing manifests. For the [GCP T4 layout](../operations/public8288-devnet.en.md#gcp-hardware-and-capture-policy), supply UTC traces with UUIDs in `gpu-el` and `gpu-silver` and append `--gpu-layout gcp-t4` to the qualification command. Historical P6 traces use UTC+8 and the default lab checker. Use trusted local builds and the
   matching service audit module. Use a host that can execute the exact workload
binary from the capture. Keep both the workload and NuGet package hashes bound
to the trial. Run once per completed trial from `pkg`.

```sh
PYTHONPATH="$SILVER_SOURCE/gpu/silver" python3 -B devnet/public8288/qualification.py \
  "$SILVER_RUN" "$SILVER_LAB" "$EVIDENCE" "$WORKLOAD" "$NUPKG" "$GROUPS_FILE" \
  "$CLOCK_TRACE" "$CHAIN" --slots "$SILVER_SLOTS" --source "$EL_COMMIT" \
  --tenant-plan "$S3_TENANT_PLAN" > "$TRIAL_REPORT"
python3 -B devnet/public8288/joint_report.py sparse.json staggered.json irregular.json > joint.json
python3 -B devnet/public8288/public_results.py sparse.json staggered.json irregular.json > results.md
"$WORKLOAD" verify "$NUPKG" < "$CHAIN/sample.json"
```

The offline replay prints the commitment for comparison with the summary.
The joint summary compares locally recomputed reports, including verifier hashes,
corpus, non-overlapping signing identities and distinct beacon genesis roots.
The two 3.3M gas runs may share the same EL genesis hash. Keep private reports,
validator databases, raw logs and keystores out of public artifacts. Report savings
relative to 5,646 signature bytes per user. Silver finalizes its own concurrent
chain. Neither the independent Rust reader nor the second eth2030 node establishes
interoperability with a third-party production client.
