# Private latest-PQ / 8288 acceptance

For the published cloud source tags, repository URLs and complete scoped test
script index, see [the cloud source handoff](../../../docs/operations/cloud-native-pq8288/README.md).

For the complete build, fresh keys/genesis, EL/CL/VC, mandatory aggregation
service, external builder, Dora, and retained recovery procedure, see the
[English native PQC/8288 operator guide](../../../docs/operations/our-native-pq8288-devnet.en.md).
It starts this project's independent network using `native_network.py` and
keeps the transaction-proof aggregator separate from the CL consensus prover.
The older `full_network.py` campaigns below retain their historical profiles;
their commands, images, ports, and state must not be mixed with the native guide.

## Full Docker service campaign

The full-service runner uses real native EL peers, separate CL/VC pairs, an
optional fresh observer, an OTLP collector and Dora. Python 3.10+ and the pinned
requirements below are required. Keep Docker settings local to these commands;
the macOS campaign used a dedicated existing Colima endpoint, not a change to the
user's default Docker context. Build glibc images with Dockerfile.el (pkg context)
and Dockerfile.cl (a fresh `git archive` of the pinned Lighthouse checkout as context). Both
SOURCE_REVISION arguments must identify the actual source used. lcli uses its
portable feature; the beacon client additionally uses spec-minimal.
New campaigns also require the source-built `pq8288-aggregator` command in the EL
image. Preparation freezes its SDK/protocol/worker receipt and creates a separate
authentication token. Compose starts the independent proving service before ELs;
only public proving inputs reach it, and every EL keeps its own mandatory local
SDK verification. Legacy retained local-worker campaigns are still readable.

The service has loopback HTTP port 49488 plus the campaign's offset. Inspect it
with `docker compose -p PROJECT -f CAMPAIGN/compose.json exec -T pq-aggregator
pq8288-aggregator health --worker-sha256 SHA256 --token-file /aggregator.token`.
The result includes actual per-process proof-request/completion/failure counters.
An empty counter after a service restart is not evidence of proving; use a fresh
workload inclusion for generation acceptance. Historical receipt/proof recovery
does not require the old aggregation process to have persisted its RAM or counters.
The CL build argument must be its full 40-character source commit. The build
fetches that exact commit to supply real in-band version metadata and checks
the archived tracked source bytes, excluding the separately supplied deployment
Dockerfile. Use an archive so a worktree's host-only .git pointer is not copied.

```sh
PQ_CAMPAIGN=/absolute/new-private-campaign
mkdir -m 700 "$PQ_CAMPAIGN"
docker run --rm --network none --entrypoint pq-genesis-keys \
  -v "$PQ_CAMPAIGN:/campaign" eth2030:pq-candidate \
  -out /campaign/keys -count 128 -chain-id 1337
python3 pkg/devnet/pq8288-genesis/full_network.py prepare \
  --root "$PQ_CAMPAIGN" --el-image eth2030:pq-candidate \
  --cl-image lighthouse:pq-candidate --dora-image dora:pq-current \
  --transactions 144 --wallets 3 --execution-timeout-multiplier 3 \
  --without-exit-validator --genesis-delay 600
python3 pkg/devnet/pq8288-genesis/full_network.py start --root "$PQ_CAMPAIGN"
python3 pkg/devnet/pq8288-genesis/full_network.py observer --root "$PQ_CAMPAIGN"
python3 pkg/devnet/pq8288-genesis/full_monitor.py --root "$PQ_CAMPAIGN" \
  --duration 7200 --interval 6
```

Wait for key generation to finish before preparation. Preparation requires a
directory containing only newly generated, never-signed keys. The default
eligible-exit workload adds a separately owned exit-only validator, for **129**
genesis validators; omit --without-exit-validator when measuring that path.
The three-wallet fixed-size experiment instead keeps exactly 128 validators.
The monitor withholds the eligible exit until the actual state passes the
unchanged duration and status checks. Unknown-key exits do not qualify.

Default RPC/Engine ports are 49001/49002 and 49011/49012; CL HTTP ports are
49152/49252; observer ports are 49021/49022 and 49352. Dora is 49080 and OTLP
HTTP is 49418. Published ports bind only to 127.0.0.1. A separate campaign may use
--port-offset 1000 with completely fresh keys and a different bridge subnet.
Its own immutable identity controls its RPC and lifecycle operations.

Full receipts, native proofs and independently reconstructed headers/dependencies
are checked with full_capture.py --root CAMPAIGN --transaction ID. It checks real
container transports and fresh finality after the latest restart. Use a newly
included transaction for each transport's live proving acceptance, and also
retain historical-proof captures for recovery coverage. The worker runs in an
isolated container from the exact frozen EL image. No SDK mock is accepted.

```sh
python3 pkg/devnet/pq8288-genesis/full_network.py restart \
  --root "$PQ_CAMPAIGN" --transport waggle
# Require fresh finality and new canonical workload receipts before recording success.
python3 pkg/devnet/pq8288-genesis/full_network.py restart \
  --root "$PQ_CAMPAIGN" --transport announce-pull
```

Restart stops signers first, requires normal process exit and SQLite integrity,
copies their complete directories and records file hashes before restarting.
Later launches never receive first-use flags. An explicitly tested CL image
upgrade can be passed via --upgrade-cl-image; previous and next identities are
retained. No history, key, chain database or expected root is reset.

Stock Dora's historical PQ schema cannot index this current profile. Preparation
requires a tested current-profile image via --dora-image and freezes its exact
image receipt. The maintained yq integration uses a separately pinned
modern client submodule while keeping its original Heze/FOCIL client and history
codecs. A live homepage alone does not establish indexing success. Results and
the official devnet comparison are tracked in docs/reviews/pq-full-devnet.

The full-service profile enables Lighthouse's native --archive option and Dora's
execution indexer plus a persistent Pebble detail store. A non-archive CL returns
404 for pruned historical states and cannot support a complete explorer rescan.
Enabling --archive on the retained node database reconstructs those states; it
does not reset the chain. The runner also records actual Docker daemon hardware
metadata and supplies its stable reference to PQ telemetry. The native CL source
commit is emitted by the executable itself, not inferred from a container tag.

The local four-CPU native ARM64 run needs the supported Lighthouse
--execution-timeout-multiplier 3 (six seconds for getPayload) to build real
multiwallet aggregates while the other services are active. The two-second
default caused repeated builder cancellation. This is an Engine HTTP budget;
the six-second consensus slots and all signature/proof checks are unchanged.
The runner records and checks this setting. For staged transport measurements,
campaign.json's workload_limit pauses submission at a transaction count; raise
it only after the current mode has new finalized proof-bearing transactions.

## Earlier host process campaign

This campaign uses `pq8288-87000095-sighash-v1`, the explicitly private
fresh-genesis composition approved for this project. It is not an unmodified
public devnet. Consensus is pinned to `ethereum/consensus-specs` PQ revision
`fe2a31bd5314a673b4fcb21ae8b6a353ca824f35`; Engine is the provisional
`d2a7534cdd4a3e64487dc30a68f9dc4d6261c700` contract. Complete/stripped Frame
transactions share their canonical signature-hash identity. The private request
addresses, ownership domain, fees and bytecode are frozen in
`../../core/pqrequests/contracts/README.md`.

Build the EL and genuine worker, `pq-genesis-keys`, and `pq-devnet-genesis` from
`../../research/pq8288` with the pinned native SDK and `-tags leanvm` for the
three helper commands. Build Lighthouse and lcli with `spec-minimal,portable`.
Generate fresh material as described in
`../../research/pq8288/cmd/pq-genesis-keys/README.md`. Use 128 validators split
between two VCs, chain ID 1337, a new private campaign directory, and a genesis
timestamp at least 300 seconds after preparation finishes. SDK VRF construction
can take time; generate keys before choosing this timestamp.

Copy `minimal-config.yaml` into a new private network directory as `config.yaml`.
This is the measured campaign's public configuration, based on the pinned
official minimal config:
`CONSENSUS_PROFILE: pq8288-87000095-sighash-v1`, all ordinary forks through
Heze/PQ at epoch zero, `PQ_FORK_VERSION: '0x82880001'`, independent
`EIP8483_FORK_EPOCH: 18446744073709551615`, deposit chain/network IDs 1337,
`MIN_GENESIS_ACTIVE_VALIDATOR_COUNT: 128`, and committee counts `[4, 2, 1]`.
The rotation period is eight epochs. Run lcli with `--spec minimal`,
`--testnet-dir NETWORK pq-genesis --input BOOTSTRAP/cl-input.json
--output NETWORK/genesis.ssz`. Set `deposit_contract_block.txt` to zero and
`boot_enr.yaml` to `[]`. Use the bootstrap's actual EL genesis, never an unrelated
execution header. The private EL genesis validates all required predeploys.

Start two independent ELs, CLs and VCs using these loopback ports:

| Service | Pair 1 | Pair 2 |
| --- | --- | --- |
| EL public RPC | 39001 | 39011 |
| EL authenticated Engine | 39002 | 39012 |
| EL TCP | 39003 | 39013 |
| CL HTTP | 39152 | 39252 |
| CL TCP/UDP | 39100 | 39200 |

EL arguments include `--override.genesis BOOTSTRAP/el-genesis.json`,
`--networkid 1337 --syncmode full --maxpeers 0`, RPC/Engine loopback bindings,
the shared private JWT file, and `--pq8288.worker WORKER
--pq8288.worker-sha256 SHA256 --pq8288.worker-jobs 4`.
Cold native proving on small machines can use the explicit bounded local
`--engine.timeout 60s` setting (maximum two minutes, default eight seconds).
This changes local request/build availability only; it does not extend slots or
relax aggregate/request verification. The native Linux SDK campaign sets this
budget explicitly and still requires a real nonempty aggregate.
CLs use `--testnet-dir NETWORK bn`, their separate datadirs, local execution
endpoint/JWT, HTTP/listen ports, `--enr-match --disable-upnp --target-peers 1
--supernode --allow-insecure-genesis-sync --pq-prover-threads 2`, and
`--pq-aggregate-transport gossipsub`. Pass CL1's actual identity ENR as CL2's
`--boot-nodes`. Lighthouse itself selects the minimal preset from this build;
`--spec minimal` is an lcli argument.

Each VC uses its separate `--validators-dir KEYS/vc-I`, corresponding beacon
HTTP URL, `--vrf-state-url KEYS/validators.vrf`,
`--suggested-fee-recipient 0x00000000000000000000000000000000000000ee`, and the
same transport as its CL. The measured campaign uses the bounded private startup
availability setting `--beacon-nodes-sync-tolerances 128,16,32`. This does not
change consensus or cryptographic verification. Do not also pass `--datadir`.
Only the first launch of newly generated, never-signed accounts may initialize
their histories with `--init-slashing-protection --initialize-unused-pq-keys`.
Keep complete latest signing history on every later launch. Never enable
`--allow-unbound-pq-devnet-leaf-indices`; the current profile follows its pinned
specification directly.

Submit `bootstrap/transaction.json`'s `raw` once via `eth_sendRawTransaction`.
Resubmission must reuse those identical bytes. The disposable wallet and request
keys are separate from consensus keys. The transaction writes application slot
zero to 7, submits validator/builder preregistration and an unknown-key exit.
The latter must be ignored by consensus; this campaign does not claim a live
eligible-validator exit. Valid exits have separate normative/unit coverage.

Record actual PIDs, full argv and append-only log paths under `processes.json`:
keys `el-1`, `el-2`, `cl-1`, `cl-2`, `vc-1`, `vc-2`, each containing `pid`,
`argv`, `log`, and Unix `started_at`. Keep logs in the campaign root. Before
using the restart helper, the first initialization launch must have cleanly
resumed without either first-use flag. The helper rejects an initializing
receipt, checks every process identity before signaling, stops signers first,
uses clean interrupts and retains the old receipt. It neither deletes state
nor forcibly kills a process.

```sh
python3 -m pip install -r pkg/devnet/pq8288-genesis/requirements.txt
python3 pkg/devnet/pq8288-genesis/verify.py \
  --root CAMPAIGN --transport gossipsub --worker WORKER --worker-sha256 SHA256
python3 pkg/devnet/pq8288-genesis/restart.py --root CAMPAIGN --transport waggle
# Wait for newly produced, commonly finalized history, then repeat verification.
python3 pkg/devnet/pq8288-genesis/verify.py \
  --root CAMPAIGN --transport waggle --worker WORKER --worker-sha256 SHA256
python3 pkg/devnet/pq8288-genesis/restart.py --root CAMPAIGN --transport announce-pull
python3 pkg/devnet/pq8288-genesis/verify.py \
  --root CAMPAIGN --transport announce-pull --worker WORKER --worker-sha256 SHA256
```

Verification independently reconstructs the 25-field EL header hash, private
transaction identity, exact stripped bytes and sorted dependency commitment.
It retrieves a nonempty retained aggregate from both real Engine endpoints and
verifies it against transaction-derived claims with the hash-pinned native SDK.
Corrupted-proof and changed-claim controls must be cryptographically rejected.
It requires canonical successful receipts, nonce/storage effects, online
nonoptimistic CLs, common finality, matching live transport argv and fresh
post-restart finality. Its JSON captures contain public observations only.
The Python unit suite checks immutable codec vectors and restart argument
controls; it does not stand in for the genuine process/SDK campaign.

Retain encrypted keys, passwords, JWT and complete latest signing history in
the private directory. Publish only selected public build/genesis/checkpoint
receipts. Do not upload the entire campaign directory as a CI artifact.
