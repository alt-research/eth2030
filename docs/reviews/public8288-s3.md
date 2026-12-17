# Public 8288 S1 to S3 qualification

## Scope

The [P0 profile](../../pkg/research/public8288/profile.json) still selects the original service for its reference replay. The [S3 test pin](../../pkg/core/public8288/s3-service.txt) identifies a coordinator with the same v6 guest, verifier and native worker. The test network requires its own genesis and experimental switch. No changes were made to Lighthouse, the SDK022 worker, the 8288 fork rules or the signing databases. Both runs created private, disposable BLS validator sets. Data directories stay local.

## Review findings and changes

| Priority | Location | Failure and resolution |
| --- | --- | --- |
| High | leanVM-gpu at ea1597b7d, services/profiles/src/session/pipeline.rs, upload | FIN3 joined all leaves even when a candidate omitted a whole ticket. Validate the selection in ticket order, mark unneeded jobs, interrupt queued work and retain prechecked records locally for later choices. |
| High | leanVM-gpu, services/profiles/src/scheduler.rs, Scheduler::run | Cancelling only by sequence could miss work between the channel and scheduler admission. Check an invalidation flag under the scheduler lock before admission and dispatch. Never interrupt a different waiter sharing the same operation. |
| High | core/public8288/client.go, Prepare and Prove | A queued preparation could delay a final choice. Publish final intent before acquiring the client gate, cancel an active preparation and let a queued one yield. |
| Medium | core/public8288/sidecar.go, session.frame | Status 7 was classified as malformed. Treat a cancellation as unavailable and keep malformed frames, expired requests and unknown tickets distinct. |

The integration uses the existing profile scheduler, which charges per certificate, shares identical concurrent native jobs only within a tenant and profile, and reserves the process lane and GPU capacity together. Rate limiting remains an operator setting. The controller does not preempt a running GPU kernel. It can stop waiting for it. One checked upload can retain up to 8192 signed records for delayed selection, bounded by the existing ticket and row limits. A partial final selection stops speculative prefix folds for that session. Constraint checks and native proof formats are unchanged.

## Replay

Use the [P3 instructions](public8288-p3.md) to provision the two Go binaries and the minimal Lighthouse build. Use the checked Metal worker profiles for both service checkouts. Build the S3 coordinator and relay in the checkout named by S3_SERVICE.

```sh
cd "$S3_SERVICE/services"
cargo test --release --locked -p leanvm-profiles -p leanvm-sidecar
cargo clippy --release --locked -p leanvm-profiles --all-targets -- -D warnings
cargo build --release --locked -p leanvm-profiles -p leanvm-sidecar
cd "$EL/pkg"
go test -count=3 -race ./core/public8288
python3 -B core/public8288/replay.py --s3 "$LEANPQ_PACKAGE" "$S3_SERVICE"
python3 -B core/public8288/replay.py "$LEANPQ_PACKAGE" "$SERVICE"
python3 -B research/public8288/replay_p2.py "$LEANPQ_PACKAGE" "$SERVICE"
S3_SESSIONS=liv3,pip3 P3_PORT_OFFSET=1700 python3 -Bu devnet/public8288/run.py "$P3" "$S3_SERVICE"
```

For standalone service tests, generate signed test records as described in services/profiles/README.md. Run test_selection.py with the batch file and `--backend metal`, and test.py with `--checks-only --backend metal --batches` and the batch directory. This run used the 257 deterministic extra records from replay.py. Checks-only reads the first 257 records. No 4096-record benchmark is implied.

## Results

* All 24 profile tests and two relay tests passed. Clippy passed with warnings denied. Two fresh client certificates on the same route demonstrated isolated inventory, denial of a foreign cancellation, cancellation by the owner, expiry behind a stalled worker and subsequent recovery. Separate tests covered v6/v7 isolation and an unqualified v6 build.
* Eight distinct 16-row uploads used a reversed ticket list. Selecting the first uploaded leaf at the end of the bitmap counted one Metal tree. A later choice of a single claim from a skipped ticket also verified. The count is an observation, not a scheduling guarantee.
* Race-enabled Go native tests prepared 273 records, selected 16 with no further upload, repeated the selection with zero new trees, selected a previously omitted row and restored 16 records on reconnect. A changed live candidate uploaded one row and restored 16. Replacing the relay and coordinator between upload and selection reproduced the original 167632-byte v6 proof. The separate nine-leaf window test used a simulated transport.
* [First run](public8288-s3-first.json) used a shared relay, EL 2f615626 and service 9334f3489. EL1 completed a PIP3 selection with one tree. The nodes finalized epochs 2 through 5 at slot 56.
* [Two-tenant run](public8288-s3.json) used EL 668a3b3e, Lighthouse 775ba7fee4b6b1d1d6db466fbb66d7291741e0f7 and service ee8093f4a. Only test infrastructure changed between the two service revisions. Both nodes uploaded 16 records with zero restored under separate certificates and Sidecars. EL1 reused its prepared LIV3 result with zero new final trees. EL2 prepared PIP3 inventories. The two runs together exercise both final selection modes. The native S3 replay exercises both modes against the final adapter.
* Three receipts at slots 1, 8 and 17 matched both Engines and the Lighthouse payload envelopes. BN2 logged a distance-three reorg. Both nodes agreed at slot 12, then EL2 and BN2 restarted on the same storage and caught up by slot 16. A separate post-restart Engine V3 read for displaced block 0x19c192d750b68f81c55e64e4ff58b8e51a0753ffb9f2f0bfaa35262a7c9bb062 returned the same 167632 bytes as the P0 fixture, with SHA-256 464a3442876c062cc38c704772969d11bebaea56b49199ed5e8d12f9da32133a. The nodes agreed on four distinct finalized checkpoints at epochs 2 through 5 and finished at slot 56, execution height 54.
* The P2 package regression set passed across 32 Go packages with tests. The public adapter passed three race-enabled repetitions, Go vet and native race replays. Both Rust P0 payload vector tests passed. The original RSM3 Metal replay and P2 native node and payload cases ran with the unchanged P0 service.

## Limits

Both networks intentionally disconnected peers and stopped the second EL and BN while keeping both VCs alive. The second VC reported endpoint and duty failures while BN2 was offline. This is recovery evidence, not a zero-miss run. No EL or BN error-level lines were observed in the two runs. The same 16 public claims recur in the devnet workload. These loopback runs do not establish sustained throughput, WAN deadlines, production multi-GPU behavior or CUDA performance. The existing SDK022 native service suite was not rerun. Legacy Go tests ran with the default dispatch unchanged.
