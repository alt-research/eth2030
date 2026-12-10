# ETH2030 independent EIP-8288 / PQC devnet operator guide

For fixed cloud source tags and clone commands, see the [cloud source handoff](cloud-native-pq8288/README.md).

This guide builds and operates **our own independent network**, starting directly
from a native PQ genesis. It covers ETH2030 EL, our Lighthouse CL fork, validator
clients, the mandatory EIP-8288 aggregation service, an external builder, and Dora.
All genesis data, keys, accounts, and service identities are generated locally.

Use `native_network.py` for this profile. The older `full_network.py` runner and
its historical profiles remain separate. Commands below use Bash and must be run
from a checkout containing the native integration work, including the corrected
multi-key workload helper. The default branches may not contain unmerged work.

**Choose the correct operation before proceeding:**

| Situation | Procedure |
|---|---|
| A genuinely new network with fresh keys | Sections 2–9; `create` requires a nonexistent path |
| An existing running campaign | Load its environment in section 10 and inspect it; do not run `create` or `start` again |
| An existing cleanly stopped campaign | Section 10; reuse its original root, images, histories, and fences |
| An EL, CL or Dora binary upgrade | Section 12 |
| A complete stopped snapshot and recovery rehearsal | Section 11 |

Contents: [Protocol and ports](#1-protocol-identity-and-topology) ·
[Prerequisites](#2-select-source-trees-and-the-docker-daemon) ·
[Source archives](#3-freeze-reproducible-build-inputs) ·
[Builds](#4-build-and-verify-all-shipping-images) ·
[Genesis](#5-create-fresh-keys-genesis-and-unused-signing-histories) ·
[Startup](#6-start-the-backbone-and-verify-both-peers) ·
[Builder](#7-register-and-activate-the-external-builder) ·
[Transactions](#8-execute-the-eip-8288-and-frame-workloads) ·
[Consensus and Dora](#9-verify-ptc-pq-il-finality-and-dora) ·
[Resume](#10-resume-an-existing-campaign) ·
[Backup and recovery](#11-clean-stop-complete-backup-and-recovery) ·
[Upgrades](#12-upgrade-binaries-while-preserving-the-network) ·
[Troubleshooting](#13-troubleshooting-and-acceptance-boundaries).

## 1. Protocol identity and topology

| Setting | Value |
|---|---|
| CL deployment profile | `eip8288-7188434f-pq780d3d1f-il-v1` |
| EL dependency-proof profile | `eip8288-7188434f-leanvm022-v1` |
| Active PQ fork version | `0x82880004` |
| Chain ID | `8288` (`0x2060`) |
| LeanVM SDK revision | `9d84a9bf3f07f812c6ad7b7126787defa8db61f4` |
| Proof protocol / worker IPC | `5` / `3` |
| CL authentication | Native SDK0.22 XMSS, 1556-byte signatures |
| EL user authentication | Stateless leanSPHINCS, 7740-byte signatures |
| Request / private IL profile | `pq780d3d1f-xmss022-v1` / `eth2030-pq-il-v1` |
| Genesis validators | 16, split across two VCs |
| Preset / slot / epoch | Minimal / 60 seconds / 8 slots |
| Native PTC size | 8 committee positions; repeated validator indices are possible |
| Genesis features | Mode5, PROOF/HASCLAIM, reserved nonce-key layout, the selected keyed-nonce composition, ASSERT, recent roots, native requests, and complete PQ IL materials |

EIP-8288 still leaves the protocol VK and dependency hash function unassigned.
This private genesis binds the real SDK guest VK and its dependency digest.
Our authenticated IL/coverage composition is also explicitly private. Preserve
these identities when resuming a campaign. Older private aggregation, SDK019,
and BLS implementations retain their own profiles and roots.

Prover optimization and the 1000ms performance target are deferred. The 60-second
slot is a functional devnet parameter. Keep the current SDK and proving settings.
Scheme `0x11` remains reserved and invalid under the selected EIP-8288 draft.

### Services and ports

Host ports bind to `127.0.0.1`. Add the campaign's `port_offset` to every host
port in this table; service-to-service ports stay unchanged. Supported offsets
are `0`, `1000`, `2000`, `3000`, `4000`, and `5000`. Choose an unused range before
creation. Stop another memory-intensive campaign before building or launching.

| Service | Role | Host port | Container port |
|---|---|---:|---:|
| `el-1` | ETH2030 EL1 JSON-RPC / authenticated Engine | 50001 / 50002 | 8545 / 8551 |
| `el-2` | ETH2030 EL2 JSON-RPC / authenticated Engine | 50011 / 50012 | 8545 / 8551 |
| `cl-1` | Lighthouse BN1 REST | 50152 | 5052 |
| `cl-2` | Lighthouse BN2 REST | 50252 | 5052 |
| `vc-1`, `vc-2` | Eight native validators each | — | — |
| `8288-aggregator` | Mandatory independent transaction-proof service | 50488 | 8390 |
| `builder` | Registered external builder, implemented by `lcli pq022-builder` | — | — |
| `dora` | Explorer and API | 50080 | 8080 |

The aggregator generates real recursive dependency proofs. Both ELs retain their
own mandatory local SDK verification worker. The CL consensus prover is a
separate path. A mode0 wrapper carries individual user signatures; the aggregate
committed by a dependency-bearing execution block is a recursive STARK.

## 2. Select source trees and the Docker daemon

Required host tools: Bash, Git, Docker with Compose/BuildKit, Python3.12 with pip,
curl, and sqlite3. Docker builds provide Rust1.99.1, Go1.26.11, and Dora's Node
toolchain. Host Go is needed only for optional host-side Go development.

The reference campaign used a 24GiB host and a dedicated VM with 4 vCPUs and
10GiB RAM. This is an observed configuration, not a guaranteed minimum. Builds
temporarily consumed more than 70GiB of guest disk. Check both host and guest
space, build one Rust component at a time, and stop an existing campaign before
large Rust builds. BuildKit may discard large caches between builds.

Set the workspace to your actual canonical directory. These defaults match the
integration worktrees used for the local campaign:

Use a dedicated Bash session for these commands. Stop on a failed command and
retain its output before continuing. The session enables pipeline error checks;
the optional Colima argument array is intentionally empty for other daemons.

```bash
set -eo pipefail
export PQ_WORKSPACE=/Users/fy/Projects
export PQ_WORKSPACE="$(cd "$PQ_WORKSPACE" && pwd -P)"
export PQ_EL="$PQ_WORKSPACE/eth2030-eip8288-runtime"
export PQ_CL="$PQ_WORKSPACE/lighthouse-eip8288-mode5"
export PQ_DORA="$PQ_WORKSPACE/dora-pq-pending-cache"
export PQ_PYTHON=python3.12
PQ_VM_ARGS=()
umask 077

"$PQ_PYTHON" --version
git -C "$PQ_EL" status --short
git -C "$PQ_CL" status --short
git -C "$PQ_DORA" status --short
```

For the existing dedicated Colima VM, select it explicitly without changing the
user's default Docker context:

```bash
export PQ_COLIMA_PROFILE=eth2030-pq
export DOCKER_HOST="unix://$HOME/.colima/$PQ_COLIMA_PROFILE/docker.sock"
unset DOCKER_CONTEXT
# Use an existing Docker CLI configuration with a working Compose plugin.
export DOCKER_CONFIG=/tmp/eth2030-pq-full-docker-config
test -d "$DOCKER_CONFIG"
PQ_VM_ARGS=(--colima-profile "$PQ_COLIMA_PROFILE")

docker info --format '{{.ID}} {{.NCPU}} {{.MemTotal}}'
docker compose version
df -h "$PQ_WORKSPACE"
colima ssh --profile "$PQ_COLIMA_PROFILE" -- df -h /var/lib/docker
```

With another Docker installation, select its intended daemon using your normal
configuration and leave `PQ_VM_ARGS=()`. Omit the Colima commands above. The
campaign records the daemon ID and refuses operations against a different one.
The daemon must support bind mounts of the absolute campaign path.

Verify the required files and commands before building:

```bash
test -f "$PQ_EL/pkg/devnet/pq8288-genesis/native_network.py"
test -f "$PQ_EL/pkg/devnet/pq8288-genesis/native_multi_workload.py"
test -f "$PQ_EL/pkg/devnet/pq8288-genesis/Dockerfile.native-el"
test -f "$PQ_CL/leanvm-revision-v022"
test -f "$PQ_DORA/tools/pqc_native022_display_audit.py"
git -C "$PQ_DORA" submodule update --init --recursive
git -C "$PQ_DORA" submodule status
```

**Expected:** the native tooling exists and both Dora client submodules are
present at their recorded gitlinks. If a gitlink cannot be fetched, publish or
obtain that exact dependency commit; do not substitute a branch tip.

## 3. Freeze reproducible build inputs

Commit required tracked source changes first. `git archive` excludes untracked
files and does not recursively include submodule contents. The following checks
bind both Dora submodules to the parent revision before archiving them.

```bash
for repo in "$PQ_EL" "$PQ_CL" "$PQ_DORA"; do
  git -C "$repo" diff --quiet
  git -C "$repo" diff --cached --quiet
done

export PQ_EL_REV="$(git -C "$PQ_EL" rev-parse HEAD)"
export PQ_CL_REV="$(git -C "$PQ_CL" rev-parse HEAD)"
export PQ_DORA_REV="$(git -C "$PQ_DORA" rev-parse HEAD)"
export PQ_BUILD="$(mktemp -d "$PQ_WORKSPACE/.native8288-build.XXXXXX")"
mkdir "$PQ_BUILD/el" "$PQ_BUILD/cl" "$PQ_BUILD/dora"

git -C "$PQ_EL" archive "$PQ_EL_REV" | tar -x -C "$PQ_BUILD/el"
git -C "$PQ_CL" archive "$PQ_CL_REV" | tar -x -C "$PQ_BUILD/cl"
git -C "$PQ_DORA" archive "$PQ_DORA_REV" | tar -x -C "$PQ_BUILD/dora"
for client in go-eth2-client pq-go-eth2-client; do
  expected="$(git -C "$PQ_DORA" rev-parse "$PQ_DORA_REV:$client")"
  test "$(git -C "$PQ_DORA/$client" rev-parse HEAD)" = "$expected"
  git -C "$PQ_DORA/$client" diff --quiet
  git -C "$PQ_DORA/$client" diff --cached --quiet
  mkdir -p "$PQ_BUILD/dora/$client"
  git -C "$PQ_DORA/$client" archive "$expected" | tar -x -C "$PQ_BUILD/dora/$client"
done

"$PQ_PYTHON" -m venv "$PQ_BUILD/venv"
export PQ_PY="$PQ_BUILD/venv/bin/python"
"$PQ_PY" -m pip install -r "$PQ_EL/pkg/devnet/pq8288-genesis/requirements.txt"
export PQ_OPS="$PQ_EL/pkg/devnet/pq8288-genesis/native_network.py"
export PQ_BUILD_TOOL="$PQ_EL/pkg/devnet/pq8288-genesis/build_component.py"
```

Record the source revisions and verify the archive layout:

```bash
"$PQ_PY" - "$PQ_BUILD" "$PQ_EL_REV" "$PQ_CL_REV" "$PQ_DORA_REV" "$PQ_DORA" <<'PY'
import json, pathlib, subprocess, sys
build = pathlib.Path(sys.argv[1])
record = dict(zip(['el', 'cl', 'dora'], sys.argv[2:5]))
record['dora_clients'] = {
    name: subprocess.check_output(
        ['git', '-C', sys.argv[5], 'rev-parse', record['dora']+':'+name], text=True
    ).strip() for name in ['go-eth2-client', 'pq-go-eth2-client']
}
(build/'sources.json').write_text(json.dumps(record, indent=2)+'\n')
for name in ['el', 'cl', 'dora']:
    if (build/name/'.git').exists():
        raise SystemExit('Host Git metadata entered the build context')
print(json.dumps(record, indent=2))
PY
test -r "$PQ_BUILD/dora/go-eth2-client/go.mod"
test -r "$PQ_BUILD/dora/pq-go-eth2-client/go.mod"
"$PQ_PY" -m unittest discover \
  -s "$PQ_EL/pkg/devnet/pq8288-genesis" -p 'test_*.py'
```

**Expected:** exact 40-character source revisions, matching submodule commits,
no host-only `.git` pointer in a context, and passing operator-tool tests. This
preflight does not replace EL/CL/Dora component qualification or hosted CI.

## 4. Build and verify all shipping images

Run the three builds sequentially. The helper forwards predefined proxy settings
from the selected Colima VM without putting proxy credentials in literal build
arguments. It also works without `--colima-profile` for other Docker daemons.

```bash
export PQ_EL_IMAGE="eth2030:native-${PQ_EL_REV:0:12}"
export PQ_CL_IMAGE="eth2030cl:native-${PQ_CL_REV:0:12}"
export PQ_DORA_IMAGE="eth2030dora:native-${PQ_DORA_REV:0:12}"

"$PQ_PY" "$PQ_BUILD_TOOL" "${PQ_VM_ARGS[@]}" \
  --context "$PQ_BUILD/el/pkg" \
  --dockerfile "$PQ_BUILD/el/pkg/devnet/pq8288-genesis/Dockerfile.native-el" \
  --source-revision "$PQ_EL_REV" --image "$PQ_EL_IMAGE" \
  > "$PQ_BUILD/el-build.log" 2>&1

"$PQ_PY" "$PQ_BUILD_TOOL" "${PQ_VM_ARGS[@]}" \
  --context "$PQ_BUILD/cl" --dockerfile "$PQ_BUILD/cl/Dockerfile" \
  --source-revision "$PQ_CL_REV" --image "$PQ_CL_IMAGE" \
  --rust-features spec-minimal,portable --lcli-features portable --cargo-jobs 2 \
  > "$PQ_BUILD/cl-build.log" 2>&1

"$PQ_PY" "$PQ_BUILD_TOOL" "${PQ_VM_ARGS[@]}" \
  --context "$PQ_BUILD/dora" --dockerfile "$PQ_BUILD/dora/Dockerfile" \
  --source-revision "$PQ_DORA_REV" --image "$PQ_DORA_IMAGE" \
  --pq-profile eip8288-7188434f-pq780d3d1f-il-v1 --release-source \
  > "$PQ_BUILD/dora-build.log" 2>&1
```

Check each command's exit status before proceeding. For a transient package-source
503, retain the failed log and retry the same build with a new log filename.
Do not deploy a component-test image: its inherited executables may be stale.
The root Lighthouse Dockerfile must link and install **both** `lighthouse` and
`lcli`. Keep successful image IDs as well as tags.

```bash
"$PQ_PY" - "$PQ_BUILD" "$PQ_EL_IMAGE" "$PQ_CL_IMAGE" "$PQ_DORA_IMAGE" <<'PY'
import json, pathlib, subprocess, sys
build = pathlib.Path(sys.argv[1]); sources = json.loads((build/'sources.json').read_text())
images = {}
for role, tag in zip(['el', 'cl', 'dora'], sys.argv[2:]):
    info = json.loads(subprocess.check_output(['docker', 'image', 'inspect', tag], text=True))[0]
    labels = info['Config'].get('Labels') or {}
    if labels.get('org.opencontainers.image.revision') != sources[role]:
        raise SystemExit('Source label differs: '+role)
    if role in ['el', 'dora'] and labels.get('org.eth2030.pq.profile') != 'eip8288-7188434f-pq780d3d1f-il-v1':
        raise SystemExit('Deployment profile differs: '+role)
    if role == 'el' and labels.get('org.eth2030.pq.sdk') != '9d84a9bf3f07f812c6ad7b7126787defa8db61f4':
        raise SystemExit('EL SDK differs')
    images[role] = {'tag': tag, 'id': info['Id'], 'source': sources[role]}
(build/'images.json').write_text(json.dumps(images, indent=2)+'\n')
print(json.dumps(images, indent=2))
PY

docker run --rm --network none "$PQ_EL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-aggregator "$PQ_EL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-devnet "$PQ_EL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-offline-signer "$PQ_EL_IMAGE" --help
docker run --rm --network none --entrypoint /usr/local/bin/lighthouse "$PQ_CL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/lcli "$PQ_CL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/lcli "$PQ_CL_IMAGE" pq022-builder --help
docker run --rm --network none --entrypoint ldd "$PQ_CL_IMAGE" /usr/local/bin/lighthouse /usr/local/bin/lcli
docker run --rm --network none --entrypoint sha256sum "$PQ_CL_IMAGE" /usr/local/bin/lighthouse /usr/local/bin/lcli
```

**Expected:** real executable versions contain the selected source identifier;
Lighthouse reports minimal support; both binaries load with no missing library.
Verify the in-image source and SDK pins as well:

```bash
test "$(docker run --rm --network none --entrypoint cat "$PQ_EL_IMAGE" /usr/local/bin/source-revision)" = "$PQ_EL_REV"
test "$(docker run --rm --network none --entrypoint cat "$PQ_CL_IMAGE" /usr/local/share/lighthouse/source-revision)" = "$PQ_CL_REV"
test "$(docker run --rm --network none --entrypoint cat "$PQ_CL_IMAGE" /usr/local/share/lighthouse/leanvm-revision-v022)" = '9d84a9bf3f07f812c6ad7b7126787defa8db61f4'
test "$(docker run --rm --network none --entrypoint cat "$PQ_CL_IMAGE" /usr/local/share/lighthouse/leanvm-revision)" = "$(cat "$PQ_CL/leanvm-revision")"
```

## 5. Create fresh keys, genesis, and unused signing histories

For a new network only, choose a new canonical path with no existing directory
or symlink. Complete all builds before this step. Do not use the existing
acceptance campaign's directory as the example destination.

```bash
export PQ_ROOT="$PQ_WORKSPACE/.eth2030-native8288-example-a"
export PQ_NEW_PORT_OFFSET=0  # Choose another supported offset if this range is occupied.
test ! -e "$PQ_ROOT"
test ! -L "$PQ_ROOT"
"$PQ_PY" "$PQ_OPS" create --root "$PQ_ROOT" \
  --el-image "$PQ_EL_IMAGE" --cl-image "$PQ_CL_IMAGE" --dora-image "$PQ_DORA_IMAGE" \
  --genesis-delay 900 --port-offset "$PQ_NEW_PORT_OFFSET"
export PQ_COMPOSE="$PQ_ROOT/native-compose.json"
export PQ_PROJECT="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["project"])' "$PQ_ROOT/native-campaign.json")"
export PQ_RUN="$(mktemp -d "$PQ_ROOT/captures/operator.XXXXXX")"
```

`create` runs temporary offline tools, without starting persistent nodes. It:

1. Generates fresh operator entropy, an encrypted-keystore password, JWT secret,
   and aggregation-service token.
2. Creates two stateless EL wallets: `wallet-0` for mode5 dependencies and
   `wallet-1` for PROOF/HASCLAIM.
3. Creates 16 validator-role XMSS keys with registered VRF roots, plus a separate
   builder-role key. VCs receive disjoint validator sets and fence directories.
4. Generates EL allocations, the real EL genesis header, and public CL inputs.
5. Runs the actual `lcli --spec minimal ... pq-genesis` to create `genesis.ssz`.
6. Initializes each **unused** native signer history and independent fence against
   the resulting genesis validators root.
7. Freezes image IDs, daemon identity, public-artifact hashes, Compose, and Dora
   configuration in `native-campaign.json` and related files.

Verify preparation without printing private material:

```bash
"$PQ_PY" - "$PQ_ROOT" <<'PY'
import hashlib, json, pathlib, sqlite3, sys
root = pathlib.Path(sys.argv[1]); m = json.loads((root/'native-campaign.json').read_text())
if m['phase'] != 'prepared' or m['chain_id'] != 8288 or m['profile'] != 'eip8288-7188434f-pq780d3d1f-il-v1':
    raise SystemExit('Native preparation incomplete')
for name, expected in m['public_file_hashes'].items():
    if hashlib.sha256((root/name).read_bytes()).hexdigest() != expected:
        raise SystemExit('Public artifact changed: '+name)
for name in ['vc-1/slashing_protection.sqlite', 'vc-2/slashing_protection.sqlite', 'builder-history/history.sqlite']:
    with sqlite3.connect((root/name).as_uri()+'?mode=ro', uri=True) as db:
        if db.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
            raise SystemExit('Database integrity failure: '+name)
        rows = db.execute('SELECT first_leaf,last_leaf,next_leaf FROM xmss_leaf_counters_v022').fetchall()
        if not rows or any(first != next_leaf or last != 65535 for first,last,next_leaf in rows):
            raise SystemExit('Expected complete unused signer histories: '+name)
fences = list((root/'fences').rglob('counter.json'))
if len(fences) != 17 or (root/'validators.vrf').stat().st_size != 16448:
    raise SystemExit('Incomplete fences or VRF records')
print({key:m[key] for key in ['profile','sdk','chain_id','genesis_validators_root']})
print('Verified three databases, 17 fences, and public artifact hashes')
PY
```

The selected key range is `0..65535`. Exhausted keys must not wrap to zero.
This explicitly selected private VRF prefix covers the first `2^20` absolute
slots; old post-PQ registration requests do not extend it by changing its root.
Protect the entire campaign, including seeds, keystores, passwords, complete
SQLite/WAL histories, fences, and journals. Keep private archives out of Git/PRs.

If provisioning is interrupted, preserve the incomplete directory and diagnose
its recorded phase. Never treat partially used keys as fresh or rerun unused
initialization to make a startup error disappear.

## 6. Start the backbone and verify both peers

```bash
"$PQ_PY" "$PQ_OPS" start --root "$PQ_ROOT" > "$PQ_RUN/start.json"
docker compose --project-name "$PQ_PROJECT" -f "$PQ_COMPOSE" ps
"$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_RUN/initial-status.json"
```

Startup orders the aggregator first, then the ELs, CL1/CL2 and peer connections,
the VCs using existing histories, and Dora. A fresh campaign has eight running
services at this stage; `builder` starts after section 7. A previously registered
builder is started automatically on resume.

Load endpoints from the campaign's actual port offset:

```bash
export PQ_PORT_OFFSET="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["port_offset"])' "$PQ_ROOT/native-campaign.json")"
export PQ_EL1="http://127.0.0.1:$((50001 + PQ_PORT_OFFSET))"
export PQ_EL2="http://127.0.0.1:$((50011 + PQ_PORT_OFFSET))"
export PQ_CL1="http://127.0.0.1:$((50152 + PQ_PORT_OFFSET))"
export PQ_CL2="http://127.0.0.1:$((50252 + PQ_PORT_OFFSET))"
export PQ_DORA_URL="http://127.0.0.1:$((50080 + PQ_PORT_OFFSET))"

pq_rpc() {
  "$PQ_PY" - "$1" "$2" "${3:-[]}" <<'PY'
import json, sys, urllib.request
body = json.dumps({'jsonrpc':'2.0','id':1,'method':sys.argv[2],'params':json.loads(sys.argv[3])}).encode()
req = urllib.request.Request(sys.argv[1], data=body, headers={'Content-Type':'application/json'})
with urllib.request.urlopen(req, timeout=30) as response:
    reply = json.load(response)
if 'result' not in reply or reply.get('error') is not None:
    raise SystemExit(reply)
print(json.dumps(reply['result'], indent=2))
PY
}

pq_rpc "$PQ_EL1" eth_chainId
pq_rpc "$PQ_EL2" eth_chainId
curl -fsS "$PQ_CL1/eth/v1/beacon/genesis"
curl -fsS "$PQ_CL2/eth/v1/beacon/genesis"
curl -fsS "$PQ_CL1/eth/v1/config/spec" -o "$PQ_RUN/cl-spec.json"
curl -fsS "$PQ_CL1/eth/v1/node/syncing"
curl -fsS "$PQ_CL2/eth/v1/node/syncing"
curl -fsS "$PQ_DORA_URL/pqc" -o "$PQ_RUN/dora-pqc.html"
docker compose --project-name "$PQ_PROJECT" -f "$PQ_COMPOSE" logs --tail 40 8288-aggregator el-1 cl-1 vc-1
```

**Expected:** both chain IDs are `0x2060`, both CL genesis validators roots match
the campaign, and the spec identifies its native profile. Before genesis time,
head zero is expected. After genesis, require progressing nonoptimistic CL heads,
connected ELs, and actual validator publication. Resample around slot boundaries
before interpreting short propagation differences as a divergence.

Check the mandatory aggregator through its file-based authentication:

```bash
docker compose --project-name "$PQ_PROJECT" -f "$PQ_COMPOSE" exec -T 8288-aggregator \
  /usr/local/bin/dependency8288-aggregator health \
  --url http://127.0.0.1:8390 \
  --worker-sha256 "$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["worker_sha256"])' "$PQ_ROOT/native-campaign.json")" \
  --token-file /aggregator.token
```

**Expected:** `ready`, IPC3/proof5, the pinned SDK, and the recorded worker SHA/VK.
Counters describe the current service process. Readiness or an increased counter
does not prove that a valid aggregate was included on chain.

During bounded proof work, a readiness probe can return HTTP503. The `status`
command preserves EL/CL progress and reports the aggregator as unavailable with
`ready=false` and `identity_verified=false`. Recheck after the active proof
completes. Startup and workload gates still require the strict authenticated
readiness/identity check; an unavailable probe never counts as valid crypto.

## 7. Register and activate the external builder

**Run this before ordinary wallet transfers or the workloads in section 8.**
The current bootstrap reserves wallet-0 scalar nonces 1 and 2 for preregistration
and deposit. Spending them first causes its explicit nonce check to fail.

```bash
"$PQ_PY" "$PQ_OPS" builder --root "$PQ_ROOT" > "$PQ_RUN/builder-bootstrap.json"
docker compose --project-name "$PQ_PROJECT" -f "$PQ_COMPOSE" ps builder
docker compose --project-name "$PQ_PROJECT" -f "$PQ_COMPOSE" logs --tail 80 builder
sqlite3 -readonly "$PQ_ROOT/builder-history/history.sqlite" \
  'SELECT count(*),min(leaf_index),max(leaf_index) FROM xmss_counter_reservations_v022;'
```

This signs native builder preregistration using the existing builder history and
fence, submits it through the real mode5 wallet, requires matching canonical
receipts on both ELs, and waits for the actual CL key/credential binding. It then
submits the 184-byte native EIP-8282 deposit: 16 zero bytes plus the 32-byte XMSS
key, B0 withdrawal credentials, an 8-byte big-endian amount, and the ignored old
96-byte signature field. It credits 4ETH and pays the initial 1wei request fee.
The actual 1556-byte ownership proof is verified during preregistration.

The registry supplies the real builder index. The daemon waits for the deposit
epoch to become finalized, adequate collateral, proposer preferences, and the
current complete IL view. It does not inject an active registry entry or override
finality. Preregistration, bids, coverage, and envelopes share one key-global
counter/fence. Retrying `builder` reuses retained signed registration inputs.

**Expected:** eventually observe `Published durable native builder bid and
coverage` and `Published builder-owned selected native envelope`. Activation and
selection may take multiple epochs; with this preset each epoch lasts 8 minutes.
After a long pause, finalized state and the bounded builder journal also need to
be checked before expecting sustained new bids.

For a selected slot, inspect the actual canonical bid and envelope on both CLs:

```bash
export PQ_BUILDER_SLOT=513  # Replace with a selected slot from your own campaign.
curl -fsS "$PQ_CL1/eth/v2/beacon/blocks/$PQ_BUILDER_SLOT" -o "$PQ_RUN/builder-block.json"
export PQ_BUILDER_ROOT="$("$PQ_PY" -c 'import json,sys,urllib.request;print(json.load(urllib.request.urlopen(sys.argv[1]))["data"]["root"])' "$PQ_CL1/eth/v1/beacon/headers/$PQ_BUILDER_SLOT")"
curl -fsS "$PQ_CL1/eth/v1/beacon/execution_payload_envelopes/$PQ_BUILDER_ROOT" -o "$PQ_RUN/builder-envelope-cl1.json"
curl -fsS "$PQ_CL2/eth/v1/beacon/execution_payload_envelopes/$PQ_BUILDER_ROOT" -o "$PQ_RUN/builder-envelope-cl2.json"
curl -fsS "$PQ_DORA_URL/slot/$PQ_BUILDER_SLOT/bidseen?authentication=1" -o "$PQ_RUN/builder-observations.json"
```

Verify builder index, bid root, parent, execution hash, request root, original
1556-byte authentication, and both observer identities. Retrieval and displayed
signature facts alone are not independent SDK verification. A self-build bid has
the self-build index and an empty signature; do not report that as an external
builder signature or infer leaf zero from an empty signature.

## 8. Execute the EIP-8288 and Frame workloads

### 8.1 Baseline transaction combinations and rejection controls

Once builder bootstrap is complete and both peers are producing blocks:

```bash
"$PQ_PY" "$PQ_EL/pkg/devnet/pq8288-genesis/native_workload.py" \
  --root "$PQ_ROOT" --timeout 600 > "$PQ_RUN/workload.log" 2>&1
"$PQ_PY" - "$PQ_ROOT" <<'PY'
import json, pathlib, sys
directory = pathlib.Path(sys.argv[1])/'captures/native-workload-v1'
report = json.loads((directory/'workload-report.json').read_text())
if report.get('native_transaction_workload_passed') is not True or len(report['cases']) != 11:
    raise SystemExit('Baseline functional workload incomplete')
if not all(row['both_el_canonical_and_state_checked'] for row in report['cases']):
    raise SystemExit('Paired canonical receipt/state checks incomplete')
print([(row['case'], row['id'], row['block_number']) for row in report['cases']])
PY
```

The 11 positive cases exercise mode0/mode1 wrappers, known-ID references,
PROOF/HASCLAIM, keyed and single-use nonces, actual recent-root writes/checks,
combined PROOF/keyed/root/ASSERT execution, and ASSERT rollback. The failing-body
case must roll back body effects and skip later assertions while retaining its
successful validation-prefix nonce/payment effects.

The paired rejection controls cover corrupted witnesses, duplicate dependencies,
reserved schemes, unknown references, wrong recent roots, expired PROOFs, and
consumed single-use keys. A timeout, busy verifier, or unavailable service must
not count as a correct cryptographic rejection. Real service union/pruning and
independent SDK/header/MPT/signature checks are included.

### 8.2 Two-key aggregation and a multi-transaction wrapper

```bash
"$PQ_PY" "$PQ_EL/pkg/devnet/pq8288-genesis/native_multi_workload.py" \
  --root "$PQ_ROOT" --timeout 600 > "$PQ_RUN/multi-workload.log" 2>&1
"$PQ_PY" - "$PQ_ROOT" <<'PY'
import json, pathlib, sys
p = pathlib.Path(sys.argv[1])/'captures/native-workload-v1/multi-dependency-report.json'
report = json.loads(p.read_text())
if report.get('multi_dependency_functional_gate_passed') is not True or len(report['cases']) != 3:
    raise SystemExit('Multi-dependency functional workload incomplete')
print([(row['case'], row['ids']) for row in report['cases']])
PY
```

**Expected:** mode0 with two keys, mode1 with two keys, and mode1 carrying both a
two-dependency transaction and an inline PROOF transaction succeed. Real block
proofs cover both claims; proofs missing a claim are cryptographically rejected
by both ELs. The two-dependency frame consumes exactly 6000 execution gas, zero
state gas, and emits no logs. Wrapper admission is atomic; the draft does not
require every wrapped transaction to execute in the same block.

The normative Frame layout is `[mode, flags, target, limits, value, data]`.
`limits` is position 3 and `value` is position 4. Use the corrected workload helper;
the first local multi-key attempt exposed this field-order error in the helper,
and the EL correctly rejected it before admission. No expected root was changed.

Inputs, signatures, proofs, and results remain in `captures/native-workload-v1`.
Reruns reuse the original inputs and verify their binding. Preserve failed runs;
do not delete evidence or reset nonces to make a rerun pass. These scripts use
stateless EL signing helpers and do not initialize XMSS histories.

After later workloads advance the wallets, the baseline negative cases' original
pre-admission snapshots are historical. Recheck positive receipts/state at their
original block tags and use new named inputs with current nonces/state for fresh
negative execution. A cached rejection is not a newly executed control, and a
whole-workload rerun can correctly stop on an outdated before-state assertion.
Keep that assertion and its evidence intact rather than changing its expectation.

#### Fresh acceptance on a retained genesis

After an EL upgrade, use a new explicit run ID for a fresh complete workload.
This preserves the original image-bound evidence and avoids reusing its consumed
single-use nonce keys. Use the same ID for both scripts and keep the existing
genesis, database, signing history and fences:

```bash
export PQ_WORKLOAD_RUN=upgrade-20261210-a  # Choose a new ID for each fresh acceptance.
"$PQ_PY" "$PQ_EL/pkg/devnet/pq8288-genesis/native_workload.py" \
  --root "$PQ_ROOT" --run-id "$PQ_WORKLOAD_RUN" --timeout 600 \
  > "$PQ_RUN/workload-$PQ_WORKLOAD_RUN.log" 2>&1
"$PQ_PY" "$PQ_EL/pkg/devnet/pq8288-genesis/native_multi_workload.py" \
  --root "$PQ_ROOT" --run-id "$PQ_WORKLOAD_RUN" --timeout 600 \
  > "$PQ_RUN/multi-workload-$PQ_WORKLOAD_RUN.log" 2>&1
"$PQ_PY" - "$PQ_ROOT" "$PQ_WORKLOAD_RUN" <<'PY'
import json, pathlib, sys
p = pathlib.Path(sys.argv[1])/('captures/native-workload-v1-'+sys.argv[2])
baseline = json.loads((p/'workload-report.json').read_text())
multi = json.loads((p/'multi-dependency-report.json').read_text())
if (baseline.get('native_transaction_workload_passed') is not True
        or len(baseline['cases']) != 11
        or multi.get('multi_dependency_functional_gate_passed') is not True
        or len(multi['cases']) != 3):
    raise SystemExit('Fresh retained-genesis workloads incomplete')
if not all(row['both_el_canonical_and_state_checked'] for row in baseline['cases']):
    raise SystemExit('Paired canonical receipt/state checks incomplete')
print('Fresh native functional gates passed:', p)
PY
```

IDs contain 1–64 ASCII letters, digits, underscores or hyphens, beginning with a
letter or digit. Each ID binds a separate evidence directory to the actual EL
image and genesis, and deterministically selects new 96-bit keyed-nonce domains.
Without `--run-id`, existing directory names, nonce keys and binding checks are
unchanged. An ID resumes its retained inputs; choose another ID to execute a new
campaign after wallet state has advanced. Point downstream explorer audits at
that same namespace rather than treating an older report as current acceptance.

### 8.3 Submit one additional mode5 transfer

Run this after the preceding workloads if you want a separate demonstration.
The input reads the actual nonce and uses exclusive filenames.

```bash
"$PQ_PY" - "$PQ_ROOT" "$PQ_EL1" "$PQ_RUN" <<'PY'
import json, pathlib, sys, urllib.request
root = pathlib.Path(sys.argv[1]); out = pathlib.Path(sys.argv[3])
m = json.loads((root/'native-campaign.json').read_text()); sender = m['wallets'][0]['address']
body = json.dumps({'jsonrpc':'2.0','id':1,'method':'eth_getTransactionCount','params':[sender,'latest']}).encode()
req = urllib.request.Request(sys.argv[2], data=body, headers={'Content-Type':'application/json'})
reply = json.load(urllib.request.urlopen(req, timeout=30))
if 'result' not in reply or reply.get('error') is not None:
    raise SystemExit(reply)
spec = {'kind':'dependency','sender':sender,'nonce_seq':int(reply['result'],16),'nonce_keys':[],
        'calls':[{'mode':2,'target':m['wallets'][1]['address'],'value':'7','data':'0x',
                  'execution_gas':30000,'state_gas':200000}]}
with (out/'transfer-input.json').open('x') as target:
    json.dump(spec, target)
PY
export PQ_OFFLINE_SHA="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["offline_signer_sha256"])' "$PQ_ROOT/native-campaign.json")"
export PQ_RUN_REL="${PQ_RUN#"$PQ_ROOT/"}"
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-devnet \
  -v "$PQ_ROOT:/campaign" "$PQ_EL_IMAGE" sign \
  --signer /usr/local/bin/dependency8288-offline-signer --signer-sha256 "$PQ_OFFLINE_SHA" \
  --wallet /campaign/keys/wallet-0 --genesis /campaign/bootstrap/el-genesis.json \
  --input "/campaign/$PQ_RUN_REL/transfer-input.json" \
  --out "/campaign/$PQ_RUN_REL/transfer-signed.json"

export PQ_TX_ID="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["id"])' "$PQ_RUN/transfer-signed.json")"
export PQ_WRAPPER_PARAMS="$("$PQ_PY" -c 'import json,sys;print(json.dumps([json.load(open(sys.argv[1]))["wrapper"]]))' "$PQ_RUN/transfer-signed.json")"
pq_rpc "$PQ_EL1" eth_sendDependencyWrapper8288 "$PQ_WRAPPER_PARAMS" > "$PQ_RUN/transfer-admission.json"
pq_rpc "$PQ_EL1" eth_getTransactionReceipt "[\"$PQ_TX_ID\"]"
pq_rpc "$PQ_EL2" eth_getTransactionReceipt "[\"$PQ_TX_ID\"]"
```

**Expected:** admission returns `[PQ_TX_ID]`. Receipts are initially null until
inclusion; subsequently both ELs must return the same canonical block hash and
successful status. A mode5 declaration is not itself a HASCLAIM-verified claim.
For the PROOF wallet use `kind=proof`, its sender and `wallet-1`, then submit the
signed output's `transaction` using `eth_sendRawTransaction`.

After a mode5 receipt exists, copy its actual execution `blockHash` and audit it:

```bash
export PQ_BLOCK_HASH=0x_REPLACE_WITH_THE_FULL_EXECUTION_BLOCK_HASH
"$PQ_PY" "$PQ_EL/pkg/devnet/pq8288-genesis/native_audit.py" \
  --root "$PQ_ROOT" --block-hash "$PQ_BLOCK_HASH" --output "$PQ_RUN/mode5-block-audit.json"
```

**Expected:** both ELs confirm canonical inclusion; transaction IDs, header,
transaction trie and dependency commitments agree; the pinned SDK verifies the
real nonempty recursive proof and rejects damaged proof/statement controls.
Both CLs retain the native beacon block and its genuine proposer signature.
This auditor requires a dependency-bearing block; it is not an inline-only
PROOF-block auditor. Use a new output filename for another audit.

## 9. Verify PTC, PQ IL, finality, and Dora

### 9.1 Native PTC observations

Native PTC messages vote for the **same slot** and travel over the network; they
are not aggregates embedded in the next block body. Dora retains original
messages and observer identities. Missing observations mean unavailable data,
not zero participation or proven non-voters. Page counts are not quorum verdicts.

```bash
export PQ_PTC_SLOT=516  # Replace with a completed slot from this campaign.
curl -fsS "$PQ_DORA_URL/api/v1/slot/$PQ_PTC_SLOT/ptc_votes" -o "$PQ_RUN/ptc-public.json"
"$PQ_PY" "$PQ_EL/pkg/devnet/pq8288-genesis/native_ptc_audit.py" \
  --root "$PQ_ROOT" --dora "$PQ_DORA_URL" --slot "$PQ_PTC_SLOT" \
  --output "$PQ_RUN/ptc-sdk" --require-present-majority
```

**Expected:** both canonical, nonoptimistic CL headers/states/committees agree;
both configured clients supplied observations; actual SDK verification succeeds
and changed message, expected leaf, and signature controls fail. Signature size,
digest, carried leaf, and repeated committee positions match the display. The
majority flag requires strictly more than half of the actual positions to have
verified payload-present votes. Omit that flag when measuring an actual EMPTY or
late case; retain its real result. The auditor does not sign or prove.

### 9.2 PQ inclusion lists and coverage

```bash
curl -fsS "$PQ_CL1/eth/v1/beacon/blocks/head/inclusion_lists" -o "$PQ_RUN/cl1-inclusion-lists.json"
curl -fsS "$PQ_CL2/eth/v1/beacon/blocks/head/inclusion_lists" -o "$PQ_RUN/cl2-inclusion-lists.json"
export PQ_IL_SLOT=514  # Replace with a slot that published nonempty lists.
curl -fsS "$PQ_DORA_URL/api/v1/slot/$PQ_IL_SLOT/inclusion_lists" -o "$PQ_RUN/dora-inclusion-lists.json"
```

The CL block endpoint describes lists from that block's preceding slot. Check
its returned `slot`, dependent root, committee, original signed messages, timing
and equivocation flags. Old/pruned IL windows may be unavailable. Unlike PTC,
the IL view must not be interpreted as same-slot payload votes.

Nonempty traffic is needed to exercise complete materials. A quiet empty pool
does not establish proof-aware IL enforcement. Require actual signed lists,
their `[transactions, deps_hash, dependency_proof]` materials, exact claim union,
real proof verification, and the corresponding next-payload inclusion/valid
omission decision. Missing material is unavailable, not a verified omission.
Builder coverage is bound to its actual bid, parent and IL view; it does not
replace native block/envelope signatures or EL execution validation. Cold fetch,
omission controls, and recovery remain distinct acceptance gates.

### 9.3 Progress and finality

```bash
"$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_RUN/status-before.json"
curl -fsS "$PQ_CL1/eth/v1/beacon/states/head/finality_checkpoints" -o "$PQ_RUN/finality-cl1-before.json"
curl -fsS "$PQ_CL2/eth/v1/beacon/states/head/finality_checkpoints" -o "$PQ_RUN/finality-cl2-before.json"
```

Allow multiple epochs to elapse before taking the second observation below.
Each epoch is eight minutes with this configuration. If finality has not
advanced, retain the samples and investigate; do not report a passing gate.

```bash
"$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_RUN/status-after.json"
curl -fsS "$PQ_CL1/eth/v1/beacon/states/head/finality_checkpoints" -o "$PQ_RUN/finality-cl1-after.json"
curl -fsS "$PQ_CL2/eth/v1/beacon/states/head/finality_checkpoints" -o "$PQ_RUN/finality-cl2-after.json"
"$PQ_PY" - "$PQ_RUN" <<'PY'
import json, pathlib, sys
root = pathlib.Path(sys.argv[1]); checkpoints = []
for peer in [1, 2]:
    before = json.loads((root/f'finality-cl{peer}-before.json').read_text())
    after = json.loads((root/f'finality-cl{peer}-after.json').read_text())
    if after.get('execution_optimistic'):
        raise SystemExit('Finality observation is optimistic')
    old, new = before['data']['finalized'], after['data']['finalized']
    if int(new['epoch']) <= int(old['epoch']):
        raise SystemExit(f'CL{peer} finality has not advanced')
    checkpoints.append(new)
if checkpoints[0] != checkpoints[1]:
    raise SystemExit('Finalized checkpoints differ; resample after propagation')
print('Both finalized checkpoints advanced:', checkpoints[0])
PY
```

**Expected:** canonical EL/CL heads continue advancing and agree after propagation;
both CLs remain nonoptimistic with their EL online. Require newly advancing
finalized checkpoints on both peers, including after a restart. `justified`
advancement alone does not close the finality gate. Preserve a stall's logs and
signing history rather than changing genesis or expected roots.

### 9.4 Explorer pages and original material downloads

```bash
"$PQ_PY" "$PQ_DORA/tools/pqc_explorer_surface_audit.py" --native \
  --dora "$PQ_DORA_URL" --cl "$PQ_CL1" --source "$PQ_DORA" \
  --campaign "$PQ_ROOT" --output "$PQ_RUN/dora-surfaces" > "$PQ_RUN/dora-surfaces.log" 2>&1
"$PQ_PY" "$PQ_DORA/tools/pqc_native022_display_audit.py" \
  --campaign "$PQ_ROOT" --el-source "$PQ_EL" --dora "$PQ_DORA_URL" \
  --output "$PQ_RUN/dora-materials" > "$PQ_RUN/dora-materials.log" 2>&1
```

The material audit requires both successful workload reports. It binds displayed
transaction identities, nonce precision, Frame facts, dependency unions, proof
bytes, header commitments, proposer/envelope/bid authentication facts, current
versus parent requests, and original downloads to both EL/CL canonical data and
the genuinely verified workload artifacts. Address checksum case may differ
between JSON codecs; compare the exact decoded bytes, retaining leading bytes,
list order and every field.

Inspect `/`, `/pqc`, `/slots`, `/epochs`, `/slot/{slot}`, `/slot/{root}/pqc`,
`/tx/{id}`, `/validators`, `/validator/{index}`, `/builders`, `/builder/{index}`,
and their API/download links. Review the surface report's non-200 responses:
disabled forms, missing fixtures, pruned observations and real defects require
individual classification. An audit process exiting zero or all tested JSON
being valid does not make every route a successful data surface.

## 10. Resume an existing campaign

Keep its original canonical root and Docker daemon. Do not run section 5.
Restore the same source tooling/environment from sections 2–3, then load the
recorded image IDs rather than replacing them with newly built tags:

```bash
export PQ_ROOT="$PQ_WORKSPACE/.eth2030-native8288-complete-20261209-a"
test -f "$PQ_ROOT/native-campaign.json"
export PQ_OPS="$PQ_EL/pkg/devnet/pq8288-genesis/native_network.py"
export PQ_COMPOSE="$PQ_ROOT/native-compose.json"
export PQ_PROJECT="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["project"])' "$PQ_ROOT/native-campaign.json")"
export PQ_RUN="$(mktemp -d "$PQ_ROOT/captures/operator.XXXXXX")"
export PQ_EL_IMAGE="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["el"]["id"])' "$PQ_ROOT/native-campaign.json")"
export PQ_CL_IMAGE="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["cl"]["id"])' "$PQ_ROOT/native-campaign.json")"
export PQ_DORA_IMAGE="$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["dora"]["id"])' "$PQ_ROOT/native-campaign.json")"
"$PQ_PY" -c 'import json,sys;v=json.load(open(sys.argv[1]));print({k:v[k] for k in ["phase","project","profile","sdk","genesis_validators_root"]})' "$PQ_ROOT/native-campaign.json"
docker compose --project-name "$PQ_PROJECT" -f "$PQ_COMPOSE" ps -a
```

For `phase=running`, inspect with `status`; no startup is needed. For a cleanly
stopped campaign, resume its original histories:

```bash
"$PQ_PY" "$PQ_OPS" start --root "$PQ_ROOT" > "$PQ_RUN/resume.json"
"$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_RUN/resume-status.json"
```

An interrupted owned startup may resume from `starting`. A `provisioning` directory
requires investigation. Online VC/builder launches must not use
`--initialize-unused-pq-keys`, `--init-slashing-protection`, or unused signer
initialization. Missing or older histories/fences are not reconstructed from a
keystore. Repeat the endpoint setup in section 6 for the existing port offset.

## 11. Clean stop, complete backup, and recovery

### 11.1 Stop in signing-safe order

```bash
"$PQ_PY" "$PQ_OPS" stop --root "$PQ_ROOT" > "$PQ_RUN/stop.json"
docker compose --project-name "$PQ_PROJECT" -f "$PQ_COMPOSE" ps -a
for database in vc-1/slashing_protection.sqlite vc-2/slashing_protection.sqlite builder-history/history.sqlite dora/explorer.sqlite; do
  sqlite3 -readonly "$PQ_ROOT/$database" 'PRAGMA quick_check;'
done
```

**Expected:** signers stop first, then Dora/CL/EL/aggregator; all nine services
have exited normally, with no OOM, and all four databases report `ok`. The
runner preserves complete node/explorer data, signing histories, independent
fences, and the builder journal. Do not use `down -v`, erase data directories,
or use an old counter file as a recovery shortcut.

### 11.2 Create and verify a complete stopped snapshot

This tool requires an already used, complete nine-service campaign, including
its builder. It is not an unused-genesis export tool. Containers must remain
present and match the recorded images and clean exit identities.

```bash
export PQ_RECOVERY="$PQ_EL/pkg/devnet/pq8288-genesis/native_recovery.py"
export PQ_SNAPSHOT="$PQ_WORKSPACE/.eth2030-native8288-stopped-snapshot-a"
export PQ_RECOVERY_LOGS="$(mktemp -d "$PQ_WORKSPACE/.native8288-recovery-logs.XXXXXX")"
test ! -e "$PQ_SNAPSHOT"
"$PQ_PY" "$PQ_RECOVERY" snapshot --root "$PQ_ROOT" --snapshot "$PQ_SNAPSHOT" > "$PQ_RECOVERY_LOGS/snapshot.json"
"$PQ_PY" "$PQ_RECOVERY" verify --snapshot "$PQ_SNAPSHOT" > "$PQ_RECOVERY_LOGS/verify.json"
```

**Expected:** `complete=true`. The tool checks all service identities, four
databases, used fences and journal, and the complete file/content/permission/link
inventory before and after copying. Only the campaign root's historical
`backups` directory is excluded. The external snapshot and its adjacent
`.receipt.json` contain private material and must stay private.

For a normal stop/start, resume with section 10 after retaining the snapshot.
For the following recovery rehearsal, remain stopped until restoration finishes.
Write recovery logs outside the campaign. Between snapshot and restore, do not
create or modify campaign files, including capture logs or directories: the
restore deliberately rejects any difference from the stopped inventory.

### 11.3 Restore into the original empty path, preserving the original tree

```bash
export PQ_PRESERVED="$PQ_WORKSPACE/.eth2030-native8288-preserved-before-restore-a"
test ! -e "$PQ_PRESERVED"
"$PQ_PY" "$PQ_RECOVERY" restore --root "$PQ_ROOT" \
  --snapshot "$PQ_SNAPSHOT" --preserve "$PQ_PRESERVED" > "$PQ_RECOVERY_LOGS/restore.json"
"$PQ_PY" "$PQ_OPS" start --root "$PQ_ROOT" > "$PQ_RUN/restored-start.json"
"$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_RUN/restored-status.json"
```

**Expected:** `restored_into_empty_path=true` and
`histories_fences_journal_preserved=true`. Before restoring, the tool requires
the current stopped tree and service identities to still match the snapshot
exactly. It prepares and verifies a complete copy, preserves the original tree,
and restores at the original root. It does not start services or initialize keys.

If a signer, fence, database or process identity advanced after the snapshot,
the tool refuses stale restoration. Retain the current independent high-water
fences and complete current histories; never overwrite newer used material with
an older backup. Moving a campaign to another path/daemon is not supported by
this rehearsal; its identity is bound to the original root and daemon.

After restart, recheck old canonical receipts, headers/MPT/proofs, genesis,
builder registry/journal, and Dora downloads. All original immutable reservations
must remain present; key/genesis/range bindings must agree and SQL counters/fences
must be monotonic. Also require new blocks, authenticated duties and advancing
finality. File-copy equality alone does not establish runtime recovery.

The existing CL prunes rolling block/attestation slashing indexes using retained
lower bounds. After live duties resume, compare immutable native reservations
and `signed_leaves`, key bindings and high-water fences; do not require every
rolling-index row or the live database file hash to stay unchanged. Preserve the
complete native databases and independent fences. A rolling-index export alone
does not contain the complete native used-leaf history.

## 12. Upgrade binaries while preserving the network

### CL upgrade

Cleanly stop the entire campaign first. Build and verify the new real shipping
image using section 4, then select its tag in `PQ_CL_IMAGE`:

```bash
"$PQ_PY" "$PQ_OPS" upgrade-cl --root "$PQ_ROOT" --cl-image "$PQ_CL_IMAGE" > "$PQ_RUN/cl-upgrade.json"
"$PQ_PY" "$PQ_OPS" start --root "$PQ_ROOT" > "$PQ_RUN/cl-upgrade-start.json"
"$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_RUN/cl-upgrade-status.json"
```

**Expected:** the stopped-only upgrade checks clean exits, complete signer
databases, source labels/files and SDK pin. It records previous/replacement images
and history hashes. Genesis, keys, used leaves, fences, journal and databases
remain intact. Recheck both peers' FULL-parent bid eligibility, actual builder
selection, aggregate/PTC publication and new finality. Do not replace metadata
by hand or deploy an image with inherited test-stage executables.

### Dora-only upgrade

Build and verify `PQ_DORA_IMAGE` first. This operation may run with the rest of
the network online; it stops only Dora and retains its complete index first.

```bash
"$PQ_PY" "$PQ_OPS" upgrade-dora --root "$PQ_ROOT" --dora-image "$PQ_DORA_IMAGE" > "$PQ_RUN/dora-upgrade.json"
"$PQ_PY" - "$PQ_ROOT" "$PQ_RUN/dora-upgrade.json" <<'PY'
import hashlib, json, pathlib, sys
root = pathlib.Path(sys.argv[1]); m = json.loads((root/'native-campaign.json').read_text())
result = json.loads(pathlib.Path(sys.argv[2]).read_text())
if result['changed']:
    record = m['dora_upgrades'][-1]
    if record != result['report'] or record['replacement'] != m['dora']:
        raise SystemExit('Dora upgrade receipt differs')
    if hashlib.sha256((root/record['backup']).read_bytes()).hexdigest() != record['backup_sha256']:
        raise SystemExit('Complete Dora backup digest differs')
    print(record['replacement'], record['sqlite_quick_check'])
else:
    print('Image unchanged; no new backup or upgrade entry is expected')
print('Campaign phase:', m['phase'])
PY
if test "$("$PQ_PY" -c 'import json,sys;print(json.load(open(sys.argv[1]))["phase"])' "$PQ_ROOT/native-campaign.json")" = running; then
  curl -fsS "$PQ_DORA_URL/pqc" -o "$PQ_RUN/dora-after-upgrade.html"
  "$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_RUN/dora-upgrade-network-status.json"
fi
```

**Expected:** a changed image returns `changed=true` with backup/source/image
receipts; the backup is the whole Dora data directory, not just SQLite. The same
image returns `changed=false`. For an unchanged image with no prior upgrades,
there is no new `dora_upgrades` entry to verify. A stopped upgrade does not start
Dora; run normal campaign startup before checking HTTP. Re-run the explorer
audits after a changed running deployment.

### EL RPC repair with the already qualified SDK

This path is for a reviewed compatible Go/RPC repair. It preserves the exact
qualified SDK worker and offline signer; it does not authorize changing consensus
rules, database formats, SDK pins or genesis. Use the full build in section 4 for
a cold deployment or an SDK change. Archive the reviewed replacement EL commit
as in section 3, then use the old campaign image as an immutable local base:

```bash
export PQ_EL_UPGRADE_LOGS="$(mktemp -d "$PQ_WORKSPACE/.native8288-el-upgrade.XXXXXX")"
export PQ_QUALIFIED_EL_IMAGE="$(docker image inspect --format '{{.Id}}' "$PQ_EL_IMAGE")"
export PQ_EL_IMAGE="eth2030:rpc-${PQ_EL_REV:0:12}"
"$PQ_PY" "$PQ_BUILD_TOOL" "${PQ_VM_ARGS[@]}" \
  --context "$PQ_BUILD/el/pkg" \
  --dockerfile "$PQ_BUILD/el/pkg/devnet/pq8288-genesis/Dockerfile.native-el-rpc" \
  --source-revision "$PQ_EL_REV" --image "$PQ_EL_IMAGE" \
  --qualified-native-image "$PQ_QUALIFIED_EL_IMAGE" \
  > "$PQ_BUILD/el-rpc-build.log" 2>&1
"$PQ_PY" "$PQ_OPS" stop --root "$PQ_ROOT" > "$PQ_EL_UPGRADE_LOGS/el-upgrade-stop.json"
"$PQ_PY" "$PQ_EL/pkg/devnet/pq8288-genesis/native_recovery.py" snapshot \
  --root "$PQ_ROOT" --snapshot "$PQ_EL_UPGRADE_LOGS/el-upgrade-snapshot" \
  > "$PQ_EL_UPGRADE_LOGS/el-upgrade-snapshot.json"
"$PQ_PY" "$PQ_OPS" upgrade-el --root "$PQ_ROOT" --el-image "$PQ_EL_IMAGE" \
  --snapshot "$PQ_EL_UPGRADE_LOGS/el-upgrade-snapshot" > "$PQ_EL_UPGRADE_LOGS/el-upgrade.json"
"$PQ_PY" "$PQ_OPS" start --root "$PQ_ROOT" > "$PQ_EL_UPGRADE_LOGS/el-upgrade-start.json"
"$PQ_PY" "$PQ_OPS" status --root "$PQ_ROOT" > "$PQ_EL_UPGRADE_LOGS/el-upgrade-status.json"
```

**Expected:** a fresh complete stopped snapshot, exact current source tree and
clean service identities, matching source labels/files and all three actual Go
executables, and unchanged worker/offline-signer checksums. The operation updates
only the EL image references and upgrade receipt. It neither initializes history
nor starts services. Keep all output outside `PQ_ROOT` between snapshot and
upgrade: any intervening inventory change requires a new snapshot. After restart,
verify old receipts and roots, all immutable reservations and monotonic fences,
new authenticated duties and advancing finality. Do not restore an older signing
snapshot after any fresh signatures have been created.

## 13. Troubleshooting and acceptance boundaries

| Observation | Check and required action |
|---|---|
| `create` refuses an existing root | Use a genuinely new path for fresh keys, or resume the existing campaign; retain the old directory |
| Daemon/root/profile/SDK mismatch | Select the recorded daemon and original root; verify exact image/source/pins |
| Genesis head is still zero | Compare genesis time with the current time, then inspect VC/CL/EL logs; do not rewrite genesis |
| Aggregator unavailable or busy | Verify its token-file mount, worker checksum and ready status; unavailable verification is not proof invalidity |
| Builder bootstrap nonce differs | Check whether wallet-0 nonces 1/2 were spent before bootstrap; preserve signed inputs and chain state |
| Builder not yet active/selected | Check actual deposit finalization, collateral, preferences, current/next-slot scope, journal capacity and both peers' FULL parent |
| Current-slot coverage is not a descendant | Correlate the requested slot and parent; the current block may already be imported. Check the daemon's next-slot attempt separately |
| PTC table is empty | Check native SSE collection and retention; absence of observations is unavailable, not zero votes |
| Signer refuses startup | Check complete SQL/WAL history, key role/range/genesis, current independent fence and journal; never initialize an already used key |
| Package-source 503 or build failure | Preserve the log, retry the same source build, and verify the actual shipping binaries before deployment |
| Docker disk nearly full | Retain current images/data and complete signing backups; remove only verified, reproducible unused artifacts or first export exact old images |
| Explorer returns 404 or partial data | Check feature gates, retention, canonical/orphan scope and source profile; classify each route rather than treating HTTP availability as data acceptance |

### Recorded functional checkpoint

At the December 9, 2026 acceptance checkpoint, the independent network had run
all nine services with matching nonoptimistic EL/CL heads. The 11 baseline positive
cases and 11 paired rejection groups, three multi-dependency cases, native PTC
SDK controls, selected external builder slots 512/513, and a 15-block Dora material audit
had passed. The surface inventory made 222 requests without transport, JSON or
template errors; its non-200 responses still needed individual classification.
CL qualification passed types (23), state processing (102), eth2 codec (31),
complete minimal/mainnet network suites (248/244), HTTP (45), historical/current
PQ cases (9/2), and targeted real-crypto cases (3+3). These counts describe suite
executions, including targeted repetitions, rather than unique test cases.
All 52 frozen native vectors and existing expected roots were preserved.
These are historical results, not a current health probe.

The last paused integration report still left these release gates open:

- Fresh finalized-checkpoint advancement after the long retained restart.
- Complete live PQ IL enforcement/omission, material-verification and cold-fetch controls.
- Full stopped snapshot/empty-path recovery with immutable reservations and monotonic fences.
- Classification of explorer route gaps, publication of the new evidence, and all applicable exact-head hosted CI/PR checks.

The subsequent [live reverification report](../reviews/draft8288-runtime/native-reverification-20261209/README.md)
closes complete stopped restoration, new post-recovery execution and finality
(72 to 75), revalidates original/fresh IL crypto and builder/PTC duties, and
classifies all 19 inventory non-200 responses. It extends detailed Dora material
checks to 17 blocks. Forced live omission/EMPTY, actual missed-package Req/Resp
cold fetch and final delivery gates remain open; consult that newer report when
assessing the current checkpoint.

A working demonstration or a report with a narrower `*_gate_passed=true` is not
a blanket release result. Reports intentionally retain
`whole_network_and_ci_accepted=false` until the remaining gates close. This
documentation task does not resume those paused tests or change the network.

## 14. Pinned references

- [Selected EIP-8288 source](../designs/eip8288-7188434f/eip-8288.snapshot.md), revision `7188434f`.
- [EIP-8141 transaction-layout integration](../designs/eip8141-d44d2fd4/README.md).
- [December 9 EIP-8141 comparison](../reviews/draft8288-runtime/upstream-eip8141-1f9cc159.json): revision `1f9cc159` changes the signature-source citation; all 52 leanSPHINCS crate files and 6 direct Keccak dependency files match the deployed SDK. No proving settings or genesis layout change.
- [Latest checked PQ boundary comparison](../reviews/draft8288-runtime/upstream-pq-901d0903.json): the `901d0903` type limits preserve valid wire bytes/roots; the deployment profile keeps its `780d3d1f` identity.
- [Independent native integration plan](../next-stage-work-plan.md).
- [Native producer / IL / builder design and remaining gates](../designs/eip8288-7188434f/SDK022-PRODUCER-PQ-IL-GATES.zh-CN.md).

The native profile is based on the pinned PQ schema and our explicit private
genesis composition. Preserve its SDK/VK/digest, signing history, profile and
genesis identity across all operations described here.
