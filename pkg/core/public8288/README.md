# Public 8288 P1 · opt-in v6 aggregation

This package implements the [P0 protocol decision](../../../docs/designs/eip8288-public-p0.md)
against the [pinned guest and native verifier](../../research/public8288/profile.json).
The [P2 node integration](../../../docs/reviews/public8288-p2.md) selects this
adapter only on an independent experimental genesis. The adapter has no
signer or validator storage access.

## Calling contract

Use `OpenVerifier(packagePath, python)` for a local verifier with no network
configuration. The native library comes from the exact SHA-256-pinned
Ethereum.LeanPq 0.23.0-beta.3 NuGet archive. An empty Python setting resolves
python3. The embedded Python 3.8+ bridge uses only the standard library and
calls the native ABI. Always close the verifier to retire its process and
remove the private extracted library.

1. Reconstruct the P0 resolved, sorted, distinct 90-byte entries locally.
   Resolve the zero sentinel before calling `Project`. The function validates
   the verifier, both length bytes, nonzero key and canonical order, returning
   concatenated 72-byte guest rows. Raw records append 5646 signature bytes
   per row. A claim has a nonzero 36-byte key and a 32-byte message followed
   by four zero bytes.
2. `Verifier.Verify` checks the exact nonempty guest statement and proof.
   `Verifier.VerifyCommitments` additionally checks the two P0 Keccak hashes,
   the 1 MiB bound and the empty rule. The caller still owns transaction
   validation, field presence, historical dispatch and reconstruction of
   the block hash.
3. For proving, use `New(Config{...})` with the package path, Unix socket,
   backend, 32-byte region, generation and a nonzero 32-byte scope derived
   from chain identity and fork. Pass an optional private node cache
   directory. Configure the pinned Sidecar separately for mTLS. A stable
   certificate and route allow inventory reuse. Isolate deployments by
   chain and fork. Close the client when done.
4. Call `Prepare(ctx, records)` on incoming snapshots, then
   `Prove(ctx, output, records, children)` with the exact independently
   selected canonical target. Retain the full immutable input at the caller
   through completion. Previous snapshot IDs include all witness bytes.
   Changed records require fresh signature checks. A valid new signature
   for an existing claim can use the same proof only after that check.
5. A direct snapshot of 1–15 records closes on a separate local v6 CPU
   process using aggregate_create_only. This is a conservative scheduling
   threshold for the tested Metal build. It preserves strict accelerated
   worker accounting. A raw four-record request sent straight to the pinned
   Metal service can still return Unavailable. Use this adapter for routing.
   A client receiving proof-only children uses recursive aggregation even
   for one output. It never fabricates missing signatures.

## Transport and recovery

By default the adapter negotiates OPN3/RSM3, binding the complete v6 guest, format,
region, generation, backend and advertised limits. Use one client per
serialized proving lane. INV3 queries full signed record IDs. PRE3 stages
up to 256 records per leaf. SEL3 sends an occurrence bitmap in restored,
prepared and tail order. A short tail joins the recursive root. AGG3 accepts
up to 16 independent child proofs and up to 256 raw inputs within the 8192
claim service budget. The preparation interface accepts up to 8192 raw rows.
These limits do not restrict local payload verification. The default uses
serial PRE3 and full replies. It does not require PIP3 or proof references.

On the independent P0 network only, set `--public8288.session liv3` or
`--public8288.session pip3` alongside `--experimental.public8288`. The library
equivalent is Config.Session. The [S3 service revision](s3-service.txt)
is a separate transport test pin. The original P0 profile, guest, proof
encoding and local verifier apply to every session.

* LIV3 supports combined inventory and selection through GET3. An incomplete
  inventory supplies hints for PRE3 and SEL3. The client can offer a SHA-256
  reference to its last verified proof with RPT3. It checks the returned
  digest and verifies the restored bytes against the caller's exact target.
* PIP3 sends balanced leaves of up to 256 rows, using at most eight frames
  per receipt. Prepare returns after precheck and queue admission. FIN3
  sends the bitmap in original ticket order, including rows removed from
  the final candidate. Later choices can use the same tickets. Changed
  preparation snapshots and recovery use live inventory to minimize uploads.
* Final selections can cancel a competing preparation. CAN3 uses a separate
  connection and the original token and sequence. Cancellation is best effort
  and requires a free control connection. An already dispatched native call
  may finish. The local deadline still bounds the caller's wait. A successful
  receipt alone never authorizes a claim. Status 7 is an operational failure.
  Child-proof jobs retain the AGG3 path. Small jobs retain the CPU path.

All operations share the caller's deadline with a four-minute maximum.
A transport loss or unknown ticket permits one scoped reconnect and repair.
Tickets never cross sessions. If the coordinator lost its inventory the
adapter restages the caller's inputs. Route, framing, capacity and explicit
remote rejections fail the job. A remote response cannot declare a local
transaction invalid. ErrRejected identifies a completed local rejection or
malformed input. ErrUnavailable, ErrBounds and context errors are operational
failures. The original deadline also bounds waits for local workers.
Cancellation interrupts the affected native process. Subsequent requests
can relaunch it.

Every child, locally generated result, downloaded proof and disk hit is
verified locally against its expected claims. The optional cache uses 32
direct-mapped slots per scope, each containing a 32-byte identity and at
most 1 MiB of proof bytes. Atomic replacement is best effort. A collision,
missing entry or damaged file can require reproving. An unavailable verifier
cannot authorize a cache hit. A verified exact result can survive prover
outage. A strict subset still needs a new proof.

## Replay

Run from this directory. For the native tests use the [P0 archive and Metal
build instructions](../../research/public8288/README.md). Set SERVICE to an
unchanged checkout at the pinned commit and PACKAGE to the local nupkg.

```sh
go test -mod=readonly -race -count=1 .
go vet -mod=readonly -tags public8288_native .
python3 -B replay.py "$PACKAGE" "$SERVICE"
```

The last command builds the tagged Go tests with race detection, launches
disposable loopback mTLS infrastructure, and replaces both relay and
coordinator during the restart test. The multi-leaf case extends the
public P0 corpus with deterministic supplemental test signatures in a
temporary directory. No commissioned keys or existing network are used.

See [measured results](../../../docs/reviews/public8288-p1.md).


For live, pipelined and restart coverage against the S3 service, run
`python3 -B replay.py --s3 "$PACKAGE" "$S3_SERVICE"`. The original replay
still requires the service revision in the P0 lock.

## Measuring public Builder latency

Only the explicitly selected LIV3 and PIP3 sessions run a local v6 known-answer
verification during readiness on both the Builder and import lanes. This does
not populate transaction or proof caches. A final direct selection can wait
for the identical signed record snapshot, including every witness byte, for
400 ms. At this soft limit only a single leaf (up to 256 records) still
inside PRE3 can extend the total wait to 650 ms. A caller deadline caps
the total at one quarter of the remaining time measured at entry.
A competing snapshot or recursive request still preempts preparation. A
completion notification never authorizes an output. The existing selection
mask, local proof verification and block verification still apply.
On timeout a disconnected selection tries LIV3 GET3 with the complete record
fingerprints. After a PRE3 transport interruption the same snapshot can
recheck one valid, incomplete INV3 or GET3 inventory after 60 ms if at least
240 ms remain. A cold inventory still requires uploading missing records.
A timely PIP3 connection
can still finish through FIN3. See the [three-GPU controls](../../../docs/reviews/public8288-builder-controls.md).

Use the following commands from the Go module root with a completed native
signed devnet capture. Run the timing join in addition to the cadence audit.

```sh
python3 -B devnet/public8288/check_soak.py "$RUN" "$COUNT" "$START" "$STOP"
python3 -B devnet/public8288/builder_timing.py "$RUN"
```

The first command checks six series, including both client imports. It exits
nonzero at an interval of five seconds or longer. The second joins timing
events to the canonical block number, proof digest and producing node. The
outer Builder total includes fetching inputs, aggregating, attaching the proof
and verifying the block. Final selection records the wait, gate, validation,
cache, remote and local verification costs. Connect, inventory, upload and
selection frame times are components of remote time, not extra durations.
All timing fields use microseconds. Logs contain snapshot and proof hashes.
Keep the raw capture private.

- `configured` is the client preference. `session` is the negotiated route.
  Changed snapshots normally use LIV3 inventory even on a PIP3 client.
- `decision=joined` means that an in-flight preparation finished while the
  selection waited. `joined_late` records completion during the extension.
  Check `success` and `prepared` separately. `prepared`
  describes selection coverage by the prepared table, including subset masks.
- `remote_hit` is the selection receipt. FIN3 accounts for uploaded leaf
  trees too. A positive tree count does not by itself establish a cache miss.
  `local_hit` refers only to a verified local proof-cache entry.

### Dedicated CUDA experiments

Use the signed P0 CUDA harness with its pinned bundle and relay sockets.
Set `S3_FRESH_TEST_KEYS=1` for distinct workloads on successive runs. This
changes the test wallet and its isolated genesis. The deterministic replay
fixture remains available without that variable. Preserve each run directory.

| Experiment | S3_SESSIONS | S3_SESSION_CONTROL |
| --- | --- | --- |
| Normal mixed policy | pip3,liv3 or liv3,pip3 | unset |
| One actual route per producer | pip3,liv3 or liv3,pip3 | paired |
| LIV3 | liv3,liv3 | liv3 |
| Fresh PIP3 pipeline on changed snapshots | pip3,pip3 | pip3 |

The controls require the signed CUDA soak. The paired and PIP3 controls
pass `--public8288.fresh-pipeline` only to PIP3 clients. A recovery can
still use live inventory. For explicit controls the timing join checks the
actual session against the producing node's configured route. Count changes
from consecutive verified selections, since the same node can win again.

For the late-reply comparison, give `delay_prepare.py` a new private socket
directory, the real relay directory and the unbuffered run log, in that order.
Use its two sockets for the signed EL clients only. The fixture holds the first
successful PRE3 reply on each node for batches 3, 7, 11 and so on until 2.85 s
into the four-second batch. Compare the recorded holds with the expected
count. Use `--expire` to hold these replies until 3.20 s and exercise
soft expiry. Use `--publication-race` for alternating 3.20 s and 3.60 s
holds. Confirm the actual decisions in the timing join. A fully restored
inventory can bypass PRE3 entirely.

On the two dedicated eight-core SMT2 hosts, run
`python3 - p40 --apply --persist < devnet/public8288/cpu_affinity.py` over SSH
on the P40 host and use `silver` instead of `p40` on the other host. The
script checks every thread in the named user units. Without flags it only
checks affinity. `--apply` narrows existing masks. `--persist` installs the
per-unit drop-in `60-public8288-cpu.conf` and checks the systemd readback.
To undo, remove only these drop-ins, reload the user manager and restart
the dedicated units outside a run. Affinity separates these services but
cannot exclude arbitrary unrelated processes. On the tested topology use
`taskset -c 0,1,8,9` for co-located builds.

### Auditing a mixed signed run

For a signed CUDA soak only, set `S3_LOCAL_THREADS` to 1 through 4 to bound
GOMAXPROCS, RAYON_NUM_THREADS and TOKIO_WORKER_THREADS per local child.
Leave it unset for the existing worker settings. This option does not
pin the host or allocate exclusive cores.

For an isolated Linux signed CUDA soak, `P3_GENESIS_LEAD=120` gives the
minimal Lighthouse build time to create keys and unlock validators.
The accepted range is 40 to 300 seconds and the default remains 40.
Use `P3_RUN_DIRECTORY` to choose an existing private parent directory for
each fresh capture. The Linux signer uses the pinned native package.

For the isolated layout, start the two EL, two BN and two VC processes in
one user service with CPUs 0,1,8,9, MemoryHigh=14G, MemoryMax=16G and
MemorySwapMax=0. In the separate 12 GiB Silver VM, disable swap, assign
vCPUs 0–2 to the six nodes and 3–7 to the VC. Sample the following on
the respective hosts before genesis through the end of the window.

```sh
python3 -B devnet/public8288/placement.py builder p0fixed.service
python3 -B devnet/public8288/placement.py silver "$SILVER_PID_DIRECTORY"
```

These commands inspect live threads and memory. Preserve the JSON lines
and fail on any sampling error. Pass the combined rows and the window's
Unix timestamps to `placement.coverage` to reject gaps over 60 seconds.

From pkg, run `python3 -B devnet/public8288/import_timing.py RUN_DIRECTORY`
on the closed signed capture. It joins the first canonical Engine receipt
on each EL to the matching Lighthouse envelope, source and slot. Both
Lighthouse nodes must agree on the root. Use `--legacy` only for older logs
without stage receipts. Durations can overlap. Staged work may precede
the final Engine call for a locally produced block.

Read `timeout_recoveries` in the builder timing report alongside the actual
session transitions. A remote selection hit can follow a new upload.
GET3 with restored records and zero uploads measures inventory reuse.
See the [two full trials](../../../docs/reviews/public8288-silver-p0-4096.md).
