# Cloud source handoff: independent native PQC / EIP-8288 devnet

Use **`pq8288-devnet-20261209-rc2`** in each service repository. This is a source
release candidate for our independent genesis network. It is not a declaration
that every remaining runtime gate or hosted CI has passed. The tags include the
current implementations and operator scripts; the default branches can lag them.
No prebuilt cloud registry images are published by this source handoff.
RC2 fixes the first Dora upgrade when its backup parent is absent and the
native slot overview's misleading default payment-quorum display; RC1 remains
immutable and is superseded for cloud use.

| Component | Repository | Source tag | Build / executable |
|---|---|---|---|
| Execution and mandatory transaction aggregation | [alt-research/eth2030](https://github.com/alt-research/eth2030) | `pq8288-devnet-20261209-rc2` | `pkg/devnet/pq8288-genesis/Dockerfile.native-el`, context `pkg`; `eth2030`, `dependency8288-aggregator` |
| Beacon, validator, external block builder and CL genesis | [jiayaoqijia/lighthouse](https://github.com/jiayaoqijia/lighthouse) | `pq8288-devnet-20261209-rc2` | Root `Dockerfile`; `lighthouse`, `lcli pq022-builder`, `lcli pq-genesis` |
| Explorer | [jiayaoqijia/dora](https://github.com/jiayaoqijia/dora) | `pq8288-devnet-20261209-rc2` | Root `Dockerfile`; initialize both client submodules at exact gitlinks |
| Dora native codec dependency | [fyInALT/go-eth2-client](https://github.com/fyInALT/go-eth2-client) | `pq8288-devnet-20261209-rc2` | Native gitlink `10a1cbd13eef796e77fccca1f9ab8cda7f0adaec`; historical gitlink remains `79989d2591dc7a964990097a1e048db49d4d3890` |

[manifest.json](manifest.json) records profiles, source pins, roles and remaining
gates. [scripts.json](scripts.json) lists every file in the scoped operator/test
inventory, with repository, path, SHA256 and current/historical classification.
The tests also read unchanged fixtures in `pkg/core/types/testdata/` and
`specs/hegota/experiments/pq8288-genesis/`. Keep the full checkout; copying only
the scripts directory is insufficient.
The inventory includes supporting and retained historical tools; classification
does not mean a historical runner can launch the native profile.

## Fetch and verify the cloud sources

Run on one Linux Docker host with Bash, Git, Python3.12/pip, curl, sqlite3 and
Docker Compose/BuildKit. The initial topology uses local bind mounts and one
Docker bridge; it is not a distributed multi-host orchestrator. Both ELs, CLs,
VCs, external builder, aggregator and Dora are included. All host API ports bind
to loopback. Docker builds supply Rust/Go/Node; no host Rust compiler is needed.

```bash
set -eo pipefail
umask 077
export PQ_WORKSPACE="$HOME/pq8288-cloud"
mkdir -p "$PQ_WORKSPACE"
export PQ_WORKSPACE="$(cd "$PQ_WORKSPACE" && pwd -P)"
export PQ_TAG=pq8288-devnet-20261209-rc2
git clone --branch "$PQ_TAG" --single-branch https://github.com/alt-research/eth2030.git "$PQ_WORKSPACE/eth2030"
git clone --branch "$PQ_TAG" --single-branch https://github.com/jiayaoqijia/lighthouse.git "$PQ_WORKSPACE/lighthouse"
git clone --branch "$PQ_TAG" --single-branch --recurse-submodules https://github.com/jiayaoqijia/dora.git "$PQ_WORKSPACE/dora"
export PQ_EL="$PQ_WORKSPACE/eth2030"
export PQ_CL="$PQ_WORKSPACE/lighthouse"
export PQ_DORA="$PQ_WORKSPACE/dora"
export PQ_PYTHON=python3.12
PQ_VM_ARGS=()
for repo in "$PQ_EL" "$PQ_CL" "$PQ_DORA"; do
  test "$(git -C "$repo" rev-parse HEAD)" = "$(git -C "$repo" rev-parse "$PQ_TAG^{commit}")"
  git -C "$repo" show --no-patch --format='%H %s' HEAD
  test -z "$(git -C "$repo" status --porcelain)"
done
test "$(git -C "$PQ_DORA/go-eth2-client" rev-parse HEAD)" = 79989d2591dc7a964990097a1e048db49d4d3890
test "$(git -C "$PQ_DORA/pq-go-eth2-client" rev-parse HEAD)" = 10a1cbd13eef796e77fccca1f9ab8cda7f0adaec
test -f "$PQ_EL/pkg/devnet/pq8288-genesis/native_network.py"
docker info --format '{{.OSType}}/{{.Architecture}} CPUs={{.NCPU}} memory={{.MemTotal}}'
docker compose version
df -h "$PQ_WORKSPACE"
```

**Expected:** three clean detached tag checkouts, two exact Dora gitlinks, the
native runner present and the intended Linux Docker daemon. Keep full commit
IDs with your deployment receipt; never replace an unavailable pin with a branch
tip. Do not use `--depth 1` for Dora submodule recovery or copy local campaign
secrets into these source trees.

The local reference run used ARM64,4 vCPUs and10GiB guest RAM; large cold builds
consumed over70GiB guest disk. These are observations, not guaranteed minimums
or an AMD64 cloud acceptance result. Retain sufficient build and data space,
compile Rust components sequentially and record the actual cloud architecture.

## Build, create genesis and operate

Continue with [the complete English operator guide](../our-native-pq8288-devnet.en.md),
starting at **section3**, using the cloud variables above. Skip its local macOS
worktree defaults and Colima setup. The guide covers every command and expected
validation result:

1. Section3: archive exact source commits and both Dora gitlinks; create the
   Python environment and qualify operator tools.
2. Section4: cold-build EL/SDK/aggregator, Lighthouse and Dora; verify actual
   executable source versions, SDK pins, checksums and profile labels.
3. Section5: use a new canonical campaign path; create fresh genesis, keys,
   disjoint validator histories, independent fences, JWT and aggregator token.
4. Sections6–7: start both EL/CL/VC pairs, authenticated aggregation and Dora;
   register/activate the actual external builder before its selection checks.
5. Sections8–10: submit mode5/wrappers and inline PROOF, check real recursive
   proofs, receipts/state, PTC, PQ IL, original explorer downloads and finality.
6. Sections11–13: stopped complete snapshots, recovery, controlled binary
   replacement, verification and known acceptance limits.

Use `Dockerfile.native-el` for the first cloud build. The optional
`Dockerfile.native-el-rpc` requires an already qualified *local immutable image*
and is only a compatible Go/RPC replacement path; a laptop image ID is not a
downloadable cloud artifact. No prover tuning is required for this release.

Never copy or reinitialize the laptop's used XMSS signer material for a cloud
genesis. On resume, keep the original cloud genesis, full databases, journals,
immutable reservations and current fences. Do not restore older signing state
after producing fresh signatures.

## Launch and test script map

Paths below are relative to the repository named in the first column. The
complete scoped file/hash list is in [scripts.json](scripts.json).

| Repository | Script / source | Purpose |
|---|---|---|
| EL | `pkg/devnet/pq8288-genesis/native_network.py` | `create`, `start`, `builder`, `status`, `stop`, guarded CL/EL/Dora upgrades |
| EL | `pkg/devnet/pq8288-genesis/build_component.py` | Build archived source with exact revision/features/profile; optional selected-VM proxy forwarding |
| EL | `pkg/devnet/pq8288-genesis/native_workload.py` | Original native mode5/wrapper, PROOF, keyed nonce, ASSERT/recent-root and rejection workload |
| EL | `pkg/devnet/pq8288-genesis/native_multi_workload.py` | Multi-transaction/dependency unions, admission and original SDK proof controls |
| EL | `pkg/devnet/pq8288-genesis/native_audit.py` | Actual canonical mode5 block, header/MPT, dependency commitments, recursive SDK proof and proposer controls |
| EL | `pkg/devnet/pq8288-genesis/native_ptc_audit.py` | Retained original PTC messages, exact committee positions, signing roots and genuine SDK controls |
| EL | `pkg/devnet/pq8288-genesis/native_recovery.py` | Complete clean stopped snapshot/verification and original-empty-path restoration |
| EL | `pkg/devnet/pq8288-genesis/verify.py` | Shared independent header/MPT, RPC, cryptographic byte helpers; older profiles also retained |
| EL | `pkg/devnet/pq8288-genesis/test_*.py` | Operator regression tests, including snapshot, upgrade, workload and audit rejection controls |
| EL | `tools/audit_eip8288_design.py`, `tools/native_import_replay.py`, `tools/hegota/*pq_8288*` | Design/source or integration controls; follow each tool's explicit profile/input contract |
| EL | `tools/pqdevnet/` | Offline ecosystem/specification catalog checks; not live-network qualification |
| CL | `scripts/local_testnet/pq-genesis/lighthouse-pq-bn` | Native beacon launcher packaged into the CL image |
| CL | `scripts/vendor-complete.py`, `scripts/leanvm-tier-rustc` | Reproducible source packaging / SDK CPU-tier build support |
| CL | `scripts/pq-measurement/` | Telemetry analysis and plotting, not proof validity authority |
| Dora | `tools/pqc_explorer_surface_audit.py --native` | Registered public GET routes, HTTP/JSON inventory and bounded response capture |
| Dora | `tools/pqc_native022_display_audit.py` | Native workload-bound PQC fields and exact original transaction/header/envelope/proof downloads |
| Dora | `tools/test_pqc_native022_display_audit.py`, `tools/test_pqc_explorer_surface_audit.py` | Display-auditor rejection and route/JSON regression tests |

The original `full_network.py`, `full_acceptance.py`, `full_monitor.py`,
`aggregation_service.py`, historical Dockerfiles and older Dora auditors remain
available. They support older private profiles or shared helpers; use the
**native** runner and guide for this cloud network. Workload scripts consume
specific nonce sequences and preserve source/genesis bindings; run the guide's
baseline once on fresh state and use its fresh-case procedure for later probes.

## Test and release boundaries

```bash
"$PQ_PYTHON" -m venv "$PQ_WORKSPACE/qa-venv"
export PQ_QA_PY="$PQ_WORKSPACE/qa-venv/bin/python"
"$PQ_QA_PY" -m pip install -r "$PQ_EL/pkg/devnet/pq8288-genesis/requirements.txt"
"$PQ_QA_PY" -m unittest discover -s "$PQ_EL/pkg/devnet/pq8288-genesis" -p 'test_*.py' -v
"$PQ_QA_PY" -O -m unittest discover -s "$PQ_EL/pkg/devnet/pq8288-genesis" -p 'test_*.py' -v
"$PQ_QA_PY" -m unittest discover -s "$PQ_DORA/tools" -p 'test_pqc_*.py' -v
```

**Expected at RC creation:**102 operator tests pass normally and under `-O`;
no cases skipped. The existing Go/Rust component tests remain in their original
trees and CI. For the latest RPC/backend/display repair, local affected race
runs have1125 RPC,1091 Engine/backend and391 Dora passing test events (including
subtests), zero failures/skips. These are local results, not hosted CI results.
The tests do not replace the live guide's real cryptographic checks.

Forced live IL omission/EMPTY, actual missed-package Req/Resp cold fetch,
remaining builder/fault lifecycle cases, cloud-host fresh-genesis acceptance
and final applicable hosted CI remain explicit release gates. The previous
retained-network results are linked from the main guide and STATUS.md. Do not
reinterpret this RC tag as their completion, and do not skip tests or change
expected roots to make a cloud run pass.
