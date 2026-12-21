# Public8288 interoperability, operations and demonstration

21 December 2026 · [Deploy a new devnet](../operations/public8288-devnet.en.md) · [Block explorer for the archived replay](public8288-mode1.html) · [Interoperability kit](../../pkg/research/public8288/INTEROP.md) · [Joint acceptance procedure](public8288-joint.md)

**Decision — share the historical engineering demonstration. Keep public enrollment closed.**
The public experiment still requires a separate genesis and explicit opt-in.
[The P0 profile](../../pkg/research/public8288/profile.json) pins 8141 at
`17e50434`, 8288 at `7188434f` and proof protocol 6. The experiment binds
90-byte dependencies, 72-byte prover claims and Mode 3/5 ordering. Both sides
resolve the message sentinel before union and deduplication. Gas still counts
occurrences. A different draft or guest needs a separate compatibility decision.
The runtime, existing locks, SDK022, previous 8288 networks and signing stores
are unchanged.

## What still blocks a public network

| Area | Evidence in hand | Release requirement |
|---|---|---|
| Protocol | P0 corpus, EL, independent Rust reader and Lighthouse parser agree on their respective checks | Obtain a separately maintained client's reproducible receipt, replay the same blocks on that implementation and resolve differences before connecting it |
| Engine and P2P | Presence, commitments, historical body, genesis isolation and negative tests | Run full binaries over the wire, compare negotiated capabilities, peer catch-up, restart, reorg, malformed inputs and verifier downtime. An unavailable verifier must never turn a dependent payload into a valid block |
| Builder service | Pinned coordinator, ephemeral mTLS, concurrent local PIP3/LIV3 proofs and restart with a changed grant | Check the deployed registry, device identities, process budgets, per-tenant saturation, cancellation, lane loss and recovery on both CUDA workers. Keep Silver isolated |
| Network operations | Reproducible test genesis and local launch fragments | Agree on a distinct public genesis, participants and fork schedule. Publish bootnodes, discovery, RPC limits, faucet, explorer, support contact and incident procedure. Rehearse restore without rolling back validator state |
| Performance and presentation | One completed historical staggered replay and one failed control | Complete three fresh trials, attach a replayable finalized proof sample and independently check raw evidence. Document negative blocks and interruptions even when finality advances |

## P9 — exchange and validation

From the Go module directory, with the Lighthouse checkout at
`61e72a585211ebd75ed4d1596380ffa41f8412e9`, use the following commands.

```sh
export GOPROXY=off
go test -mod=readonly -count=1 ./research/public8288
P1_PACKAGE="$NUPKG" go test -mod=readonly -count=1 -race -tags public8288_native \
  -run '^TestInteropNativeOffline$' ./research/public8288
(
  cd research/public8288
  cargo test --locked --offline
  python3 -B -m unittest test_interop
  python3 -B interop.py --lighthouse "$LIGHTHOUSE"
  python3 -B interop.py --export "$OUT/public8288-interop-1.zip"
  python3 -B interop.py --check-archive "$OUT/public8288-interop-1.zip"
  P1_PACKAGE="$NUPKG" python3 -B interop.py --receipt "$OUT/eth2030.json"
  python3 -B interop.py --compare "$OUT/eth2030.json"
)
# After receiving an independently generated receipt
python3 -B research/public8288/interop.py --compare "$RECEIPT"
```

The ZIP allowlist includes public test inputs, expected results and the
[wire instructions](../../pkg/research/public8288/INTEROP.md). Compare the
manifest SHA-256 `d315d64489421ac29cc50e41b92bcbbafb5c2539d1c27d05c3f11bac8d3354a2`.
The [measured eth2030 receipt](public8288-eth2030-receipt.json) records the
client revision and the 84 observations from a clean Go module. The receipt
writer replays the corpus against the native verifier, SSZ library and Engine
code, then checks every field before it writes a new file. Use an output
directory outside the checkout. The ZIP checker compares the exact bytes of a
fresh deterministic export without unpacking the supplied archive. Seven positive cases, a dependency-free
control, 39 rejected wires, 21 proof shapes, 12 EL classifications and four
commitments cover distinct layers. Presence is tested for empty and nonempty
transaction lists with no dependencies, and for the full union. JSON null
and omission decode to absence. An empty byte string is present. A 1 MiB
proof can satisfy shape rules and fail verification, as can a v7 proof.

The Lighthouse test checks source hashes and duplicate fixtures before compiling
the actual RLP, transaction and commitments functions with alloy-rlp 0.3.16.
It substitutes a byte-slice payload accessor and Keccak adapter. The Go test
exercises Engine V3 payload and body JSON and the independent native v6 verifier
checks block verdicts. This scope excludes full Lighthouse SSZ and network I/O.
The archive omits the signing record file. The comparator checks content only.
A copied expected file proves nothing about an external implementation.

## P10 — operate a tenant pair

Use the [example policy](../../pkg/devnet/public8288/tenants.example.json) for a dry run.
The certificate digests are placeholders. Use separate identities for each
Builder, one v6 region per tenant, and a dedicated private socket directory.
The example assigns two GPU indices on the Builder host and reserves a separate
host for Silver. For a single host, set silver_gpu to a distinct integer index.
Confirm physical UUIDs and host access independently. Index validation alone
cannot establish hardware isolation.

```sh
cd devnet/public8288
python3 -B tenant_ops.py tenants.example.json --out "$OUT/dry-run"
python3 -B check_tenant_routes.py "$SERVICE" tenants.example.json
python3 -B tenant_smoke.py "$SERVICE" "$METAL_PROTOCOLS" "$NUPKG"
python3 -B tenant_ops.py "$NEXT" --prior "$ACTIVE/policy.json" \
  --cert-dir "$TLS" --out "$OUT/next"
python3 -B tenant_ops.py "$ACTIVE/policy.json" --log alpha="$EL1_LOG" --log beta="$EL2_LOG"
```

- SERVICE points to leanVM-gpu `020d0412c51e32bd374d0659f29e8b89d0728979`.
  METAL_PROTOCOLS contains the qualified local v6 Metal build and its snapshot.
  NUPKG is the pinned P0 verifier. The smoke test creates a disposable CA,
  two loopback coordinators and private Unix relays, then removes them. It never uses live
  validator identities. Do not reuse test certificates for deployment.
- The plan writes a new directory with policy.json, routes.json and plan.json.
  Keep it private. The two coordinator argument lists use the same registry.
  Each listener binds loopback. Provide the working directory, actual TLS names
  and files, private socket permissions, shared admission directory, worker
  root, genesis, network ID, persistent data directory and package through the
  deployment environment. No service starts when generating a plan. The script
  checks the first fingerprint against TLS/tenant/cert.pem when given a cert
  directory. mTLS still checks the certificate chain during connection.
- Each process enforces its own jobs, rate and burst limits. Two lanes can
  provide twice a process budget. Plan for both and for all simultaneous
  credentials. Session capacity is shared at the listener. Rate and burst
  values are example input-unit budgets, pending load calibration.
- For rotation, pin the last deployed policy outside the working directory.
  Advance its revision by one. Stage a second grant under the same tenant,
  then switch the active fingerprint and relay identity. Record every removed
  certificate in revoked and every retired region in retired_regions. For an
  invalidated route advance generation on both coordinators and affected ELs.
  Drain sessions, restart both listeners with the registry and reconnect.
  Check rejection of retired identities and stale generations, then check both
  tenants with fresh proofs. An earlier binary must use the current grants.
  The planner compares supplied snapshots and cannot detect a rollback of the
  entire external policy history. Keep the trusted deployment record separately.
- Log attribution comes from the operator's file mapping. Use separate, closed
  EL logs for the same window. Missing or aliased files and malformed timing
  records fail the command. Exit 2 flags failed events or final calls over
  five seconds. Check actual session modes, p95, peak, gate wait, verification,
  handoffs and recoveries. This is a call-level report. Batch gaps and end-to-end
  transaction wait require the chain replay.

### Bind the isolated CUDA trials to the current registry

Set up a single private runtime directory for the pair. Create separate
subdirectories for the two Builder names and a shared admission directory.
Use absolute paths and the same policy revision and session order for the
three comparisons. Generate the plan once and keep it with the private trial
records. For revisions after the first, also pass --prior with the active
policy. The dry-run example has no valid certificate.

```sh
# From pkg/devnet/public8288 on the isolated Builder host
export S3_TENANT_PLAN="$OUT/active" S3_TENANT_TLS="$TLS"
python3 -B tenant_ops.py "$POLICY" --cert-dir "$TLS" --runtime-dir "$RUNTIME" --out "$S3_TENANT_PLAN"
# Start the two coordinators and four relays using the private plan.
# Keep the same profile, service bundle and independent verifier on both lanes.
unset SILVER_8288_RELAYS S3_PAIR_DIR S3_SESSION_CONTROL
export S3_CUDA_REVISION=020d0412c51e32bd374d0659f29e8b89d0728979
export S3_SESSIONS=pip3,liv3 S3_PAIR_LOW_CAPACITY=1,2
export S3_FRESH_TEST_KEYS=1 S3_SCHEDULED=1 S3_ECONOMIC=1 S3_MODE1_WAVE=mixed
python3 -B tenant_recovery.py "$S3_TENANT_PLAN" "$TLS" "$RECOVERY_GROUPS" "$NUPKG" > "$S3_TENANT_PLAN/recovery.json"
```

RECOVERY_GROUPS must contain exactly 64 isolated public groups. The recovery
runner selects the configured PIP3 tenant, passes its actual region, generation
and two sockets, and requires explicit passes from both live Go tests. A skip
or a stale plan/source fails qualification. Retain recovery.json with policy.json,
plan.json and routes.json. Archive certificates and validator material separately.
See [the joint procedure](public8288-joint.md) for the remaining trial controls.

The optional plan path in run.py checks the policy, active certificate digests,
four socket identities, distinct coordinator instances, each permitted handshake,
cross-tenant rejection and generation mismatch before creating a validator.
A coordinator identity covers one process. GPU telemetry and a deployment
check must still establish physical placement. Legacy launch arguments remain
available for unrelated local trials. They cannot qualify a registered service.

## P11 — what can be shown

The [single-file page](public8288-mode1.html) displays the historical P6
staggered trial on EL `c756d2f4`, Lighthouse `9f57dcd95` and two P40s.
The independent Silver chain used an RTX 2080 Ti. All 614 proof blocks
are selectable. Each row shows the execution hash and proof digest.
Proof bytes fell from a 185,008,128-byte individual signature baseline
to 112,226,496 bytes. The 39.34% comparison excludes block overhead.
The [failed control](public8288-p6-clock.md) lost one peer admission and
exceeded 12 seconds for 176 transactions. The [older Mode 0 page](public8288-demo.md)
describes a different workload.

```sh
# From pkg/devnet/public8288
python3 -B finalized_report.py "$P6_STAGGERED" > "$OUT/replay.json"
python3 -B showcase.py "$OUT/replay.json" "$OUT/replay.html"
cmp "$OUT/replay.html" ../../../docs/reviews/public8288-mode1.html
# Only after qualification.py has regenerated the three private trial reports
python3 -B public_results.py sparse.json staggered.json irregular.json > "$OUT/results.md"
```

The historical generator accepts only the pinned summary and matching report.
The results exporter applies the joint comparison, checks the v6 service and
profile, restricts the output to numeric measurements and public build IDs,
and rejects any tenant aggregation maximum over five seconds. Inspect the
underlying captures before publishing. Do not distribute private trial reports.

## Offline verification record

- Go build and vet passed. Normal and race tests passed for research/public8288,
  engine/payload, core/public8288, core/dependency8288 and devnet/public8288.
  Filtered 8141/8288, Mode 5 and peer tests passed in engine, node, core/types,
  txpool and cmd/eth2030. Both native offline tests passed under the race detector.
- Four independent Rust tests and the extracted Lighthouse test passed.
  The coordinator passed 38 upstream tests and two added route and CLI tests.
  Python passed 119 devnet tests and two exchange tests.
- Two local tenants submitted the same 16 real P0 records concurrently through
  PIP3 and LIV3 before and after a certificate and generation change. All four
  results passed independent EL block verification. Wrong grants, unknown
  identity, retired certificate and stale generation were rejected. The native
  P2 cold upload and cache reuse tests ran in a separate coordinator lifetime.
- Replaying the retained logs counted 1,270 and 984 final attempts. Their
  maxima were 1.877 s and 1.397 s. Both used LIV3 for these final calls,
  including the tenant configured for PIP3. These logs cannot measure PIP3
  throughput in isolation. Matching the same logs to the finalized payloads
  produced 450 and 164 foreground calls, all LIV3. Both public output formats
  distinguish configured and effective sessions. The joint exporter now
  reconstructs nested measurements from allowed fields, checks comparable
  tenant plans, and rejects out-of-order proof and Builder events.
- The regenerated P6 report matched SHA-256
  `cc020d22dd77791d45665ee3aef7b842866e718f620b7552a48494dc5b5eddfb`.
  Desktop and 390-pixel Chrome checks covered both filters, next-block navigation,
  page width and absence of subresource requests or console errors.
- The Silver ledger, guard and committee replay reconfirmed 43,008 positions,
  42,873 distinct PTC publications and epoch 225. The sparse control still
  failed peer admission. The archived P6 genesis prefix is only 40 bytes.
  The new minimal Gloas registry and database checks used synthetic closed
  fixtures and require full genesis.ssz in the next captures.
- No remote GPU host was contacted. The three-GPU trials, live failover, independent
  client trial and current-build finality are pending.
