# Public8288 interoperability, operations and demonstration

21 December 2026 · [Block explorer for the archived replay](public8288-mode1.html) · [Interoperability kit](../../pkg/research/public8288/INTEROP.md) · [Joint acceptance procedure](public8288-joint.md)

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
)
# After receiving an independently generated receipt
python3 -B research/public8288/interop.py --compare "$RECEIPT"
```

The ZIP allowlist includes public test inputs, expected results and the
[wire instructions](../../pkg/research/public8288/INTEROP.md). Compare the
manifest SHA-256 `d315d64489421ac29cc50e41b92bcbbafb5c2539d1c27d05c3f11bac8d3354a2`.
A receipt has 84 observations. Seven positive cases, a dependency-free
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
  loopback coordinator and Unix relays, then removes them. It never uses live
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
- Three independent Rust tests and the extracted Lighthouse test passed.
  The coordinator passed 38 upstream tests and two added route and CLI tests.
  Python passed 107 devnet tests and two exchange tests.
- Two local tenants submitted the same 16 real P0 records concurrently through
  PIP3 and LIV3 before and after a certificate and generation change. All four
  results passed independent EL block verification. Wrong grants, unknown
  identity, retired certificate and stale generation were rejected. The native
  P2 cold upload and cache reuse tests ran in a separate coordinator lifetime.
- Replaying the retained logs counted 1,270 and 984 final attempts. Their
  maxima were 1.877 s and 1.397 s. Both used LIV3 for these final calls,
  including the tenant configured for PIP3. These logs cannot measure PIP3
  throughput in isolation.
- The regenerated P6 report matched SHA-256
  `cc020d22dd77791d45665ee3aef7b842866e718f620b7552a48494dc5b5eddfb`.
  Desktop and 390-pixel Chrome checks covered both filters, next-block navigation,
  page width and absence of subresource requests or console errors.
- No remote host was contacted. The three-GPU trials, live failover, independent
  client trial and current-build finality are pending.
