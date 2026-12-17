# Public 8288 P3 qualification, 17 December 2026

The [P0 lock](../../pkg/research/public8288/profile.json) and original corpus
are unchanged. EL implementation tree `d5f7a503b34d40b03dcf9a36a9ed744620ae0f9a`
pairs with Lighthouse `775ba7fee4b6b1d1d6db466fbb66d7291741e0f7`.
The [native run record](public8288-p3.json) binds the actual binaries and
fresh genesis by SHA-256. Binaries were built before committing the working
trees. Their embedded git descriptions can refer to the parent commits.

The final run ended successfully at slot 56, execution height 50. Both
nodes reported the same four successive finalized checkpoints at epochs
2, 3, 4 and 5. All three successful receipts at slots 1, 11 and 23 were
behind the final checkpoint. The second pair had caught up by slot 22.
The harness stopped its processes and kept these isolated data directories.

## Protocol and isolation

* Both genesis and the explicit runtime flag are required on each client.
  The CL profile is `eth2030-8288-p0-v6`, BLS Gloas at epoch zero, version
  `0x82880006`, deposit chain and network 8288002. Heze, EIP-8483 and PQ
  remain unscheduled. The [devnet config](../../pkg/devnet/public8288/config.yaml)
  uses the minimal preset. The Gloas dependency extension is experimental.
  The [P0 design](../designs/eip8288-public-p0.md) identifies upstream
  references and project choices. SDK022 and the legacy profiles keep their
  original configuration, signature stores and protocol dispatch.
* The CL independently projects the typed seven-field transaction, elides
  Mode 3 witnesses, resolves Mode 5 zero messages and hashes the sorted
  deduplicated 90-byte rows. The EL performs execution and verifies the
  exact aggregate with the pinned v6 verifier. The CL uses four-argument
  newPayloadV7, getPayloadV8, forkchoiceUpdatedV4 and bodies by hash V3.
  The P0 CL prunable record stores the body and bounded proof together.
  Pruned reconstruction uses the Engine body and checks the execution hash.
  An explicit empty proof is distinct from missing data.
* Only the independent experimental RLPx capability `p0dep/1` transports
  P0 wrappers and proof history. Ordinary ETH supplies headers and bodies.
  No eth/75, private eth/73–74, or dep5/1 is advertised for P0.
  RLP codes 0–3 encode status (network, genesis hash, profile, SDK revision,
  proof protocol and VK), a byte string containing the complete P0 wrapper,
  a request (ID, block hash), and a response (request, available, proof).
  Responses must match the same connected peer, outstanding ID, block hash
  and header commitment. The receiver enforces 2 MiB wrappers and 1 MiB
  proofs. No short references are accepted. Each of up to eight peers can
  have eight outstanding lookups and four queued announcements. Relay
  revisits the live pool every 250 ms, sends at most one group per tick
  and retries after 30 seconds. Partial groups require a new exact proof.

## Reproduction

Use the pinned [P1 service setup](public8288-p1.md) on Apple Silicon with
the qualified Metal workers already built. Set SERVICE to that checkout,
CL to the Lighthouse checkout and LEANPQ_PACKAGE to the locked NuGet archive.
From the ETH2030 pkg directory run

```sh
export P3=$(mktemp -d)
export CARGO_TARGET_DIR="$P3/target" CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
cp "$LEANPQ_PACKAGE" "$P3/n.nupkg"
go build -o "$P3/el" ./cmd/eth2030
go build -o "$P3/workload" ./devnet/public8288
(cd "$CL" && cargo build --locked -p lighthouse -p lcli --features lighthouse/spec-minimal \
  --config 'profile.dev.package.scrypt.opt-level=3' \
  --config 'profile.dev.package.salsa20.opt-level=3')
P3_PORT_OFFSET=700 python3 -u devnet/public8288/run.py "$P3" "$SERVICE"
```

The [harness](../../pkg/devnet/public8288/run.py) creates a new private
directory under /tmp, prints its name and retains the data when it stops
the processes. Keep the directory private. It contains ephemeral credentials
and slashing protection. Copy only acceptance.json for publication.
The wallet approves fixture claims unconditionally and the validator keys
are local-only. Do not fund the wallet or deploy this allocation publicly.
The run uses two ELs, two Lighthouse BNs and two VCs with disjoint sets
of 23 and 9 freshly generated BLS validators, four-second slots, eight-slot
epochs and a single local Revision 3 service. The runner sets a 32 MiB
Rust thread stack because a default debug worker overflowed during initial
gossip testing. No release-mode stack-size claim is made.

## Checks and limits

* Go packages eth, txpool, node, engine, core/dependency8288,
  core/public8288, core/types, core/chain, core/block and research/public8288
  passed uncached. The public8288 wire tests passed with the race detector.
  The native Metal replay in research/public8288/replay_p2.py also passed
  under the race detector, including a mixed wrapper, rollback to an empty
  sibling, restart, switch back and cold RLPx retrieval and re-execution
  of both branches. The negative payload corpus includes foreign guest,
  altered proof, missing data, wrong union and unavailable verifier.
* Lighthouse built and passed cargo check with spec-minimal. Filtered
  library tests passed for execution_layer and types (14 + 8), store (1),
  beacon_chain payload_envelope_streamer (21) and validator_services
  proposer_preferences_service (16). The CL corpus copies match the P0
  fixture bytes. The P0 network without the CL experiment flag was rejected.
* Only EL2 received RPC submissions. EL1 logged peer admission for each
  wrapper. Direct signature material was submitted before and after restart,
  and the pre-aggregated wrapper during partition. The harness checks
  canonical receipts, both commitments, state roots and exact proof bytes
  from both Engines and both historical Beacon REST envelopes. All three
  transactions use the same 16 public claims, so repeated proofs may hit
  the cache. This run does not measure sustained proving throughput.
* Partition began at slot 10. The competing payloads at execution height
  10 were built at slots 11 and 12. BN2 logged a distance-four reorg from
  slot 14 to 15. EL2 replaced 0x85c4a464… with 0x59c180a6…. The displaced
  proof was available through Engine V3 before restart and a separate
  read after restart returned the same 167632 bytes and SHA-256
  `464a3442876c062cc38c704772969d11bebaea56b49199ed5e8d12f9da32133a`.
  EL2 and BN2 were stopped and restarted with the same storage. VCs
  remained running. BN2 imported missing envelopes by lookup.
* Two early local broadcasts were late (1054 and 1484 ms) while builds
  and tests shared the machine. A separate early reorg preceded the planned
  partition. Temporary VC endpoint errors and missed duties are expected
  during BN downtime. This evidence covers recovery and finality on a
  local test network. WAN interoperability, production performance, long
  soak and zero missed duties remain unqualified.
