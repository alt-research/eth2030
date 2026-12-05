# Private latest-PQ / 8288 process acceptance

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
