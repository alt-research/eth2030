# Deploy a new Public8288 devnet

**For a persistent network, follow the [RC3 operator guide](public8288-rc3-operator.en.md).** For a new network, provision the hosts with [RC3 Sections 1–4](public8288-rc3.en.md#1-verify-source-on-both-hosts). For an existing chain, keep the original release and signing history and follow the [restart procedure](public8288-rc3-operator.en.md#routine-starts-and-restarts) only when a restart is required.

**For a finite rehearsal**, follow the [RC3 deployment guide](public8288-rc3.en.md). Its Section 5 launcher stops its nodes on exit. The [RC3 prerelease](https://github.com/alt-research/eth2030/releases/tag/public8288-v6-20261222-rc3) supplies the [inventory](public8288-v6-20261222-rc3.json). [Copy the verified archive and the 32,768-user corpus](public8288-rc3.en.md#copy-the-private-rc3-files) from the authorized T4 host. The merged [GPU source](https://github.com/alt-research/leanVM-gpu/pull/29) also supports [rebuilding the archive](public8288-rc3.en.md#rebuild-the-archive-from-the-combined-source). Preserve the RC3 runtime tags.

Start two ELs with Lighthouse and validator clients on the CPU host. Use GPUs 0 and 1 for the paired Builders and add GPU 2 for full blocks. The separate Silver campaign uses GPU 3 with the paired Builders. See [which GPUs to sample](public8288-rc3.en.md#gpu-assignment-and-evidence) before collecting any evidence.

## Historical RC2 deployment

The remaining sections describe the older split-host layout. Keep RC2 binaries, hashes and captures together when replaying historical runs.

**GCP deployment target** — use **three dedicated NVIDIA T4 GPUs of the same specification**, with two for EL and one for Silver during mixed operation. The [RC2 field report](../reviews/rc2-trial/STATUS.md) covers the separate P40 and RTX lab run. The [post-RC2 follow-up](../reviews/rc2-p0/STATUS.md) records the head refresh and economic scheduling fixes on a separate revision. A GCP result requires a new capture on T4 hardware.

**Archived RC2 operator guide** — [public8288-v6-20261222-rc2-t4-ops](https://github.com/alt-research/eth2030/tree/public8288-v6-20261222-rc2-t4-ops/docs/operations). The [optional four-card EL calibration](#optional-four-card-el-calibration) uses a separate worker and registry. Its [4,096-signature results](../reviews/t4-matrix/4096.md) leave the four-second target open. The [earlier mixed service trial](../reviews/t4-matrix/STATUS.md) used synthetic Silver requests. Keep the three-card RC2 rehearsal separate.

**Audience** — network coordinator, Builder service operators, execution and consensus client operators, and validator operators.

**RC2 under review** — the [PR 212 launch review](../reviews/pr-212/STATUS.md) separates the recorded [four-block test](#four-consecutive-full-blocks) from the new candidate that still requires a live rerun. Keep the [closed-run evidence](../reviews/pr-209/full-inventories.json) with this guide. The original RC1 inventory describes an earlier build. Public admission is on hold. The [release checklist](#public-release-checklist) lists the outstanding work. No public endpoint or faucet is advertised by this guide.

There are two deployments. First run a disposable, isolated replica to check the binaries and GPU routes. Then create a **different genesis** for the operator network. The rehearsal runner owns its subprocesses and stops them on exit. A persistent network needs separate service units, a reviewed allocation and an agreed validator registry.

[Release pins](#1-freeze-the-release) · [Client builds](#3-prepare-the-client-host) · [GPU service](#4-provision-the-gpu-lanes-and-tenants) · [Rehearsal](#5-run-an-isolated-qualification-chain) · [Operator network](#6-commission-a-persistent-operator-network) · [Verification](#7-verify-the-deployment) · [Recovery](#8-shutdown-restart-and-recovery)

## 1. Freeze the release

Use **public8288-v6-20261222-rc2** for a private rehearsal. Use the new [T4 supplement](public8288-v6-20261222-rc2-t4.json) with the original RC2 inventory. The supplement pins the reporting checkout, candidate worker and regression test. The EL, Lighthouse and mixed service runtime pins remain unchanged. The [RC2 inventory](public8288-v6-20261222-rc2.json) identifies the annotated tag object, commit and selected input digests for each role. Authenticate the inventory digest separately with the release coordinator. These annotated tags carry no signature.

Use the unsuffixed RC2 tag in [eth2030](https://github.com/alt-research/eth2030) for the EL, in [Lighthouse](https://github.com/alt-research/lighthouse) for the CL and in **alt-research/leanVM-gpu** for the coordinator and Sidecar. The GPU repository requires read access. Keep its code and artifacts private. The additional GPU tags pin the CUDA worker, both Silver trees and Git objects read by the build scripts. The `-p0-service` tag preserves the offline reference. The [RC1 inventory](public8288-v6-20261221-rc1.json) and older `pq8288-devnet-*` images are historical.

Keep the operations checkout separate from the runtime. Live recovery and the trial report bind the EL commit. Build every process in a campaign from the same inventory and save its platform, toolchain and actual executable digest.

| Component | Rehearsal pin or constraint |
| --- | --- |
| PR 212 EL, workload, operator CLI and reports | `b56a78bee2a80f01aa18efe30cae6e4c6142bbc2` (RC2 runtime) |
| EL and workload used for the recorded four-block runs | `07ca60cd2ca4909726d67d0289df3531e5800081` (exact object, untagged) |
| Original closed-run report script | `c5874f9354aabf1cf699803c6634ad8bc33d4b81`, offline only |
| Historical RC1 EL | `6a7a12403e67b84787236f9daabd80002f6cd149` ([#209](https://github.com/alt-research/eth2030/pull/209)) |
| Lighthouse and lcli | `61e72a585211ebd75ed4d1596380ffa41f8412e9`, minimal preset |
| leanVM-gpu Revision 3 coordinator, Sidecar and historical RC1 worker | `020d0412c51e32bd374d0659f29e8b89d0728979`, CUDA profile **6** |
| Full-block CUDA worker | `2554692b7a5804e6b3c32a7a69dcd0b0398972b9`, `-cuda-worker`, Linux policy bundle, same profile 6 guest |
| Verifier | `Ethereum.LeanPq/0.23.0-beta.3`, SHA-256 checked below |
| EL and CL profile | `eth2030-8288-p0-v6`, explicit opt-in on both clients |
| EL chain ID, EL network ID, CL deposit chain and network IDs | `8288002` |
| Consensus | BLS, Gloas at epoch 0, fork version `0x82880006`, 4 s slots, 8 slots per epoch |
| Reference topology | Two ELs, two beacon nodes, 32 BLS validators split 16/16 for full blocks and 23/9 for the long trial |
| Concurrent Silver trial | Independent 2 s chain with 192 validators, three beacon nodes and a third GPU |
| Silver CUDA coordinator and protocol 9 worker | leanVM-gpu `f24687517f9a1b7ddf9a1a93e279560c3e49dde1` (`-silver-fleet`) |
| Silver clock bridge and receipt audit | leanVM-gpu `bab9747eaff758a302a853f22bee21f5e8b1902e` (`-silver-tools`) |

Run this once per host in Bash with Git, Python 3 and sha256sum. Use a fresh source directory. A shallow fetch still needs every listed tag because the worker builds use `git archive` on other commits. Keep the shared leanVM-gpu Git directory while its detached worktrees exist. The build separately downloads the upstream leanVM revision recorded in the inventory.

```bash
set -euo pipefail
umask 077
export RC=public8288-v6-20261222-rc2
export T4="$RC-t4"
export SRC=/srv/src
mkdir -p "$SRC"
fetch_release() {
  local name=$1 suffix repo="$SRC/$1"
  shift
  local refs=()
  for suffix in "" "$@"; do
    refs+=("refs/tags/$RC$suffix:refs/tags/$RC$suffix")
  done
  mkdir "$repo"
  git init -q "$repo"
  git -C "$repo" remote add origin "https://github.com/alt-research/$name.git"
  git -C "$repo" fetch --no-tags --depth=1 origin "${refs[@]}"
}
fetch_release eth2030 -ops -t4 -t4-ops
fetch_release lighthouse
fetch_release leanVM-gpu -t4 -t4-tests -cuda-worker -silver-fleet -silver-tools \
  -v6-pcs -v7-source -cuda-donor -xmss9 -p0-service
git -C "$SRC/eth2030" rev-parse --verify "refs/tags/$RC-ops^{tag}"
git -C "$SRC/eth2030" show "refs/tags/$RC-ops:docs/operations/$RC.json" > "$SRC/$RC.json"
printf '%s  %s\n' 4c72cf0a046d676601bfcc7271febcb0214a74eed4143037a4dc95d31ce33815 "$SRC/$RC.json" | sha256sum -c -
git -C "$SRC/eth2030" rev-parse --verify "refs/tags/$T4-ops^{tag}"
git -C "$SRC/eth2030" show "refs/tags/$T4-ops:docs/operations/$T4.json" > "$SRC/$T4.json"
printf '%s  %s\n' 89902e0fa2bce2e3074a1286b027eb489e2b1b81c7ce1ec12ff410de07aceb64 "$SRC/$T4.json" | sha256sum -c -
python3 -B - "$SRC" "$RC" <<'PY'
from pathlib import Path
import hashlib, json, subprocess, sys
root, rc = Path(sys.argv[1]), sys.argv[2]
pins = json.loads((root / (rc + ".json")).read_text())
extra = json.loads((root / (rc + "-t4.json")).read_bytes())
if (extra["base_release"] != rc or set(extra["sources"]) & set(pins["sources"])
        or extra["base_inventory_sha256"] != hashlib.sha256((root / (rc + ".json")).read_bytes()).hexdigest()):
    raise SystemExit("incompatible T4 supplement")
for role, pin in {**pins["sources"], **extra["sources"]}.items():
    repo = root / pin["repository"].split("/")[-1]
    git = ["git", "-C", str(repo)]
    ref = "refs/tags/" + pin["tag"]
    for kind, key in [("tag", "tag_object"), ("commit", "commit")]:
        rev = ref + "^{" + kind + "}"
        if subprocess.check_output(git + ["rev-parse", "--verify", rev], text=True).strip() != pin[key]:
            raise SystemExit("unexpected " + kind + " for " + role)
    for path, digest in pin.get("sha256", {}).items():
        data = subprocess.check_output(git + ["show", ref + ":" + path])
        if hashlib.sha256(data).hexdigest() != digest:
            raise SystemExit("content mismatch for " + role + "/" + path)
    if role == repo.name:
        subprocess.run(git + ["checkout", "--detach", pin["commit"]], check=True)
    elif role in ("cuda-worker", "silver-fleet", "silver-tools", "t4-reporting", "t4-worker", "t4-tests"):
        subprocess.run(git + ["worktree", "add", "--detach", str(root / role), pin["commit"]], check=True)
    print(role, pin["commit"])
PY
export REPORT_DEV="$SRC/t4-reporting/pkg/devnet/public8288"
cd "$SRC/eth2030"
```

The [P0 decision](../designs/eip8288-public-p0.md) pins [EIP-8141](https://github.com/ethereum/EIPs/blob/17e50434e1fa956e166e6904da52d7d704b8ed87/EIPS/eip-8141.md) and [EIP-8288](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md). The experimental 90-byte dependency, extended `HASCLAIM` and `p0dep/1` capability require matching clients. Use the [P0 profile](../../pkg/research/public8288/profile.json) for the guest, statement and verifier pins. Its original service reference and offline metadata remain frozen. The qualified CUDA deployment override is checked separately by [cuda_service.py](../../pkg/devnet/public8288/cuda_service.py). Do not substitute v7, 6-port, SDK022 or the earlier 8288 protocol. Leave existing networks and fork defaults untouched.

Lighthouse enforces both deposit IDs and the Gloas version. Leave Heze, EIP-8483 and the PQ fork unscheduled. A different chain ID or fork version needs a coordinated client release, new vectors and newly signed transactions. Different genesis hashes alone do not separate transaction signatures under the same chain ID. Never reuse funded identities across launches.

## 2. Place the services

| Machine | Responsibilities | Interfaces |
| --- | --- | --- |
| GPU host | Two independent v6 coordinators, one visible GPU and one prover slot each. Attach two T4s. | Bind to loopback on TCP 9445 and 9446. Forward both ports over an authenticated private link. |
| Builder and client host | Four Sidecars plus one extra relay and the third T4 worker for full blocks, two eth2030 processes with local verifiers, two Lighthouse BNs, two VCs. Both Builders share a local admission directory. | Private Unix sockets per tenant and lane. Pair each BN with its own Engine endpoint. |
| Silver host and VM | Optional for a standalone P0 deployment. Required for the joint performance claim. The client host owns the third T4. Use an independent ARM64 Silver VM for the captured geth build. | Independent network, clocks, signer storage and GPU route. |

### GCP hardware and capture policy

Use two [Compute Engine N1 VMs with attached GPUs](https://docs.cloud.google.com/compute/docs/gpus/create-gpu-vm-general-purpose) in the same zone and private network. Choose an available zone with quota for all three cards. A starting point for the CPU masks below is `n1-standard-16` on each x86 host. Verify CPU topology, disk bandwidth and free memory before assigning cores. Use a separate clock-synchronized ARM64 VM for the Silver clients. The Silver prover stays on the third GPU.

| Host | GPU attachment at instance creation | Mixed role |
| --- | --- | --- |
| GPU host | `--accelerator=type=nvidia-tesla-t4,count=2` | Two v6 workers on physical indices 0 and 1 |
| Builder and client host | `--accelerator=type=nvidia-tesla-t4,count=1` | Silver v9 on physical index 0 |

Set `--maintenance-policy=TERMINATE` for the attached GPU VMs. Use dedicated [16 GB T4 cards](https://www.nvidia.com/en-us/data-center/tesla-t4/) throughout a campaign. Do not mix card models, time-share a card, substitute virtual workstation devices, or treat a different GPU's advertised FLOPS as evidence of equal performance. If a different SKU is proposed, run a new, separately labeled campaign on three identical cards. Qualify its CUDA binaries, cold and warm latency, sustained throughput, memory use and duty margins on the same input first. The T4 checker accepts only T4.

Before each run, verify driver, device memory, UUID, PCIe width under load and exclusive access. Run the following on **each** GPU host. Set `ROLE=el` for the two-card host and `ROLE=silver` for the single-card host, including when the single card temporarily serves EL. Keep raw UUIDs private. Write to a new evidence directory for each run. Confirm the printed clock matches UTC.

```bash
test "$ROLE" = el || test "$ROLE" = silver
nvidia-smi --query-gpu=index,name,uuid,memory.total,driver_version,pcie.link.width.current --format=csv
date -u
test ! -e "$EVIDENCE/gpu-$ROLE"
TZ=UTC nvidia-smi --query-gpu=timestamp,index,name,utilization.gpu,memory.used,uuid \
  --format=csv,noheader,nounits -lms 200 > "$EVIDENCE/gpu-$ROLE" &
trace_pid=$!
```

Sample every 200 ms for short full-block windows on both the lab and T4 layouts. Two-second polling can miss every burst on a lane. If a lane has no activity in the measured window, preserve the failed trace and repeat that mode in a new directory with fresh validators. Keep each device trace tied to the actual run.

Collect `gpu-el` and `gpu-silver` through the last finalized observation, then stop the corresponding sampler with `kill "$trace_pid"`. Use the **T4 reporting checkout** created by Section 1 and its exported `REPORT_DEV` for T4 reports. Keep the matching P0 files from that checkout. The original RC2 tags contain the legacy lab checker. Use the reporting checkout that includes the [T4 qualification tests](../../pkg/devnet/public8288/test_qualification.py). Keep `EL`, `DEV`, builds, tenant recovery, genesis and signing data on the tagged runtime. The report checks three distinct UUIDs, stable assignments, activity and sampling gaps below 10 seconds. Archive machine inventory separately. Telemetry alone cannot attribute a proof to a device.

For standard ingress an application submits a signed wrapper to an EL. The peer EL receives it over `p0dep/1`. The Builder selects transactions, requests a proof for the exact selection and verifies the result locally. The other client verifies the payload and proof on import. Match the peer's **gossip envelope import** and finalized block before reporting inclusion. A GPU receipt alone establishes neither.

Keep RPC, Engine, beacon administration, validator APIs, mTLS identities, worker sockets and the admission directory private. Permit only the assigned peer transports between operators. Put any public RPC behind a separate rate-limited gateway with an explicit method list. A rehearsal uses loopback-only administration, disabled discovery and test-only RPC settings. Never forward its admin ports.

Use persistent volumes for EL stores, journals, beacon data, VC databases and signing guards. Check space on the backing host and inside any VM. Synchronize clocks before launch. Record GPU UUIDs, driver versions, CPU sets, available RAM, disk and UTC offsets. The example CPU layout assumes Linux CPUs 0–15. Recalculate both the parent affinity and its subsets on a different machine.

## 3. Prepare the client host

Use the RC2 EL revision throughout this procedure. Start a fresh run directory for each campaign and retain the staging inventory with its evidence. Keep all earlier data directories and signing histories intact.

Run the shell examples with Bash on Linux. Start in the pinned eth2030 checkout. Set `CL`, `SERVICE` and `NUPKG` to absolute paths to the pinned Lighthouse checkout, the clean leanVM-gpu checkout and the verifier archive. Use a fresh, short, private path on the data volume. Keep it after shutdown.

```bash
set -euo pipefail
umask 077
export EL="$PWD" RUN=/srv/p0/run-01
export EL_REVISION=b56a78bee2a80f01aa18efe30cae6e4c6142bbc2
export SILVER_SOURCE="$SRC/silver-tools"
export CL="$SRC/lighthouse" SERVICE="$SRC/leanVM-gpu"
export NUPKG=/srv/artifacts/ethereum.leanpq.0.23.0-beta.3.nupkg
export BUILD="$RUN/build" DEV="$EL/pkg/devnet/public8288"
export S3_CUDA_REVISION=020d0412c51e32bd374d0659f29e8b89d0728979
test "$(git -C "$EL" rev-parse HEAD)" = "${EL_REVISION:?set the reviewed EL commit}"
test -f "$DEV/launch.py"
test "$(git -C "$CL" rev-parse HEAD)" = 61e72a585211ebd75ed4d1596380ffa41f8412e9
test "$(git -C "$SERVICE" rev-parse HEAD)" = "$S3_CUDA_REVISION"
for repo in "$EL" "$CL" "$SERVICE"; do
  test -z "$(git -C "$repo" status --porcelain --untracked-files=normal)"
done
test ! -e "$RUN"
mkdir -p "$BUILD" "$RUN/rt/"{alpha,beta,admission}
cp "$SRC/$RC.json" "$RUN/"
cd "$EL/pkg"
python3 - "$NUPKG" <<'PY'
from pathlib import Path
import hashlib, json, sys
pin = json.loads(Path("research/public8288/profile.json").read_text())
if hashlib.sha256(Path(sys.argv[1]).read_bytes()).hexdigest() != pin["nuget_sha256"]:
    raise SystemExit("wrong verifier archive")
PY
cp "$NUPKG" "$BUILD/n.nupkg"
go version
go build -mod=readonly -o "$BUILD/el" ./cmd/eth2030
go build -mod=readonly -o "$BUILD/blockzero" ./devnet/public8288/blockzero
go build -mod=readonly -o "$BUILD/workload" ./devnet/public8288
(
  cd "$CL"
  export CARGO_TARGET_DIR="$BUILD/target" CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
  cargo build --locked -p lighthouse -p lcli --features lighthouse/spec-minimal \
    --config 'profile.dev.package.scrypt.opt-level=3' \
    --config 'profile.dev.package.salsa20.opt-level=3'
)
sha256sum "$BUILD"/{el,blockzero,workload,n.nupkg,target/debug/{lighthouse,lcli}} > "$RUN/clients.sha256"
go test -mod=readonly -count=1 ./research/public8288 ./devnet/public8288/...
go test -mod=readonly -count=1 ./node -run Public8288
(cd "$DEV" && python3 -B -m unittest discover)
```

The historical RC1 EL and workload were cross-built with Go 1.26.8 for Linux amd64 with `CGO_ENABLED=0` and `-buildvcs=false`. The commands above build locally. Record each build environment and digest separately.

The RC2 Linux receipt used Go 1.26.11. The macOS staging check used Go 1.26.8. Record the exact compiler for each build. Use the checked-out Rust toolchains, Python 3, OpenSSL, Git, systemd, `taskset` and the native dependencies of each pinned build. Run the [cross-client kit](../../pkg/research/public8288/INTEROP.md) on the actual release candidates. Archive the independent client's revision and receipt. A second copy of eth2030 cannot supply this independent result.

## 4. Provision the GPU lanes and tenants

Use these settings on **both hosts** before generating a tenant plan. The [adaptive trial](../reviews/pr-209/adaptive-pairs.md) uses one coordinator revision and a separate CUDA worker revision. Keep the same pairing for the long RC2 campaign. Leave the historical fixed capacity override unset.

```bash
export SERVICE="$SRC/leanVM-gpu" WORKER="$SRC/cuda-worker"
export S3_CUDA_REVISION=020d0412c51e32bd374d0659f29e8b89d0728979
export S3_CUDA_WORKER=2554692b7a5804e6b3c32a7a69dcd0b0398972b9
export CUDA_ROOT="$WORKER/target/protocols-v6-policy"
unset S3_PAIR_LOW_CAPACITY
test "$(git -C "$SERVICE" rev-parse HEAD)" = "$S3_CUDA_REVISION"
test "$(git -C "$WORKER" rev-parse HEAD)" = "$S3_CUDA_WORKER"
```

Build the coordinator and policy worker on the GPU host. The two T4 lanes use identical settings. Do not inherit the asymmetric transfer overrides from a P40 installation. For the three-lane short trial, also provision the same qualified Linux bundle on the client host. Confirm the CUDA toolchain covers every device. Qualify on each GPU model. Profile 7 supplies a foreign guest for the CPU comparison and rejection tests. Serve **only profile 6** to the EL.

```bash
nvidia-smi --query-gpu=index,uuid,name,driver_version,pcie.link.width.current --format=csv
(
  cd "$SERVICE"
  cargo build --release --locked --manifest-path services/Cargo.toml -p leanvm-profiles
)
(
  cd "$WORKER"
  unset LEANVM_CUDA_NATIVE LEANVM_CUDA_ARCH
  export LEANVM_V6_CUDA_POLICY=1
  for profile in 6 7; do
    scripts/gpu-prover --backend cpu build "$profile"
    scripts/gpu-prover --backend cuda build "$profile"
  done
  export CUDA_VISIBLE_DEVICES=0 LEANVM_GPU_REPORT=1
  python3 -B gpu/protocols/check.py --backend cuda --profiles 6 7 --compare-cpu
)
sha256sum "$SERVICE/services/target/release/leanvm-profiles" \
  "$CUDA_ROOT/6/cuda/profile-prover" "$CUDA_ROOT/cuda-qualified.json"
```

```bash
# Client host
cd "$SERVICE"
cargo build --release --locked --manifest-path services/Cargo.toml -p leanvm-sidecar
export PATH="$SERVICE/services/target/release:$PATH"
file "$(command -v leanvm-sidecar)"
sha256sum "$(command -v leanvm-sidecar)" > "$RUN/relay.sha256"
```

Stage the entire qualified `$CUDA_ROOT` on every worker host, including both profile directories. The coordinator reads `7/cuda/fixture.proof` when starting profile 6. The four-file digest bundle alone cannot boot a worker. Keep the v7 route disabled.

```bash
for p in 6 7; do
  test -s "$CUDA_ROOT/$p/cuda/fixture.proof"
  test -s "$CUDA_ROOT/$p/cuda/build.json"
done
test -x "$CUDA_ROOT/6/cuda/profile-prover"
test -s "$CUDA_ROOT/cuda-qualified.json"
```

Collect the Linux coordinator, worker, relay and qualification registry as `leanvm-profiles`, `profile-prover`, `leanvm-sidecar` and `cuda-qualified.json` in `/srv/artifacts/cuda-v6-policy` on the client. Compare every file with `required_cuda_policy_sha256` and the live executables with the plan. A rebuild can produce different bytes. Stop on any mismatch and obtain the qualified bundle or review a new release. Keep the original digests and registry intact. The historical macOS relay and ordinary CUDA registry cannot satisfy this check. The T4 reporting option cannot authorize new binary hashes. If the RC2 policy bundle fails qualification on a T4, stop and pin an independently reviewed successor bundle.

```bash
# Client host
export SILVER_8288_CUDA_BUNDLE=/srv/artifacts/cuda-v6-policy
python3 -B - "$SRC/$RC.json" "$SILVER_8288_CUDA_BUNDLE" <<'PY'
import hashlib, json, sys
from pathlib import Path
for name, digest in json.loads(Path(sys.argv[1]).read_text())["required_cuda_policy_sha256"].items():
    if hashlib.sha256((Path(sys.argv[2]) / name).read_bytes()).hexdigest() != digest:
        raise SystemExit("wrong policy artifact " + name)
PY
```

Use one worker and one slot per T4. The historical launcher packed witness transfers on the narrow P40 lane. On T4 use automatic selection on both lanes until the transfer comparison has been qualified on that hardware. In the long campaign the third card stays available to Silver. For the short trial it runs a third profile 6 worker on the client host. Stop that worker before starting Silver. Bind the same worker revision to the policy and the launcher. Rebuild the plan after changing either. Keep the RC1 binaries and archive intact.

For an isolated rehearsal only, create temporary test identities. For a persistent deployment use operator-issued identities, a matching server name, unique tenant regions and an explicit certificate rotation policy. The first client fingerprint in each grant identifies the active certificate.

```bash
cd "$RUN"
bash "$SERVICE/services/test-identity.sh" tls multi
mv tls/client tls/alpha
mv tls/client2 tls/beta
export S3_TENANT_PLAN="$RUN/plan" S3_TENANT_TLS="$RUN/tls"
python3 - "$DEV/tenants.example.json" <<'PY'
import hashlib, json, os, secrets, ssl, sys
from pathlib import Path
policy = json.loads(Path(sys.argv[1]).read_text())
policy["cuda_worker"] = os.environ["S3_CUDA_WORKER"]
for t in policy["tenants"]:
    t["region"] = secrets.token_hex(32)
    cert = (Path("tls") / t["name"] / "cert.pem").read_text()
    t["certificates"] = [hashlib.sha256(ssl.PEM_cert_to_DER_cert(cert)).hexdigest()]
with open("policy.json", "x") as out:
    json.dump(policy, out, indent=2)
PY
python3 -B "$DEV/tenant_ops.py" policy.json --cert-dir "$S3_TENANT_TLS" \
  --runtime-dir "$RUN/rt" --out "$S3_TENANT_PLAN"
```

Transfer only `plan/routes.json` as `routes.json` and the server identity directory as `tls/server` to a new private working directory on the GPU host. Preserve the trust chain. Retain client private keys on the client host. For the following launcher, place a read-only copy of `plan/plan.json` there as `plan.json`. The plan contains host paths and tenant metadata and stays private.

Run one coordinator per GPU from the GPU working directory. Set `SERVICE` there to the GPU host checkout. Use a unique unit prefix for each deployment and reserve the two loopback ports first. The example assumes a user systemd manager. Check that it will remain active after logout.

```bash
# GPU host, in the private directory containing plan.json and routes.json
python3 - "$SERVICE" <<'PY'
import hashlib, json, os, subprocess, sys
from pathlib import Path
repo = Path(sys.argv[1]).resolve()
plan = json.load(open("plan.json"))
root = Path(os.environ["CUDA_ROOT"])
for path in (repo/"services/target/release/leanvm-profiles",
             root/"6/cuda/profile-prover", root/"cuda-qualified.json"):
    if hashlib.sha256(path.read_bytes()).hexdigest() != plan["binaries"][path.name]:
        raise SystemExit(f"deployed artifact differs from plan: {path.name}")
for i, lane in enumerate(plan["services"]):
    tuning = ["LEANVM_GPU_POOL_MB=3072", "LEANVM_GPU_PIN_POOL_MB=512",
              "LEANVM_GPU_PIN=auto", "LEANVM_GPU_REPORT=1"]
    subprocess.run(["systemd-run", "--user", "--unit=p0-lane"+str(i),
        "--working-directory="+os.getcwd(), "-p", "UMask=0077",
        "-p", "CPUAffinity="+["2 3 4 10 11 12", "5 6 7 13 14 15"][i],
        "env", "RAYON_NUM_THREADS=5", "CUDA_VISIBLE_DEVICES="+lane["CUDA_VISIBLE_DEVICES"], *tuning,
        str(repo/"services/target/release/leanvm-profiles"), *lane["argv"][1:],
        "--root", str(root)], check=True)
PY
journalctl --user -u p0-lane0 -u p0-lane1 -n 30 --no-pager
```

Wait for both workers to report CUDA profile 6 readiness and both listeners to open. Check the current systemd invocation for each worker before starting the Sidecars. A worker can take several seconds to initialize CUDA after systemd starts the unit.

```bash
for i in 0 1; do
  id=$(systemctl --user show -p InvocationID --value "p0-lane$i.service")
  test -n "$id"
  log=$(journalctl --user "_SYSTEMD_INVOCATION_ID=$id" --no-pager -o cat)
  grep -Fq 'ready profile=6 backend=cuda' <<<"$log" || exit 1
  grep -Fq "listening 127.0.0.1:$((9445+i))" <<<"$log" || exit 1
done
```

On the client host, use a supervised private tunnel or the following foreground command in a dedicated terminal. Replace `GPU_HOST` with the configured SSH alias.

```bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 \
  -L 127.0.0.1:9445:127.0.0.1:9445 -L 127.0.0.1:9446:127.0.0.1:9446 GPU_HOST
```

Launch the generated relay arguments from the directory containing `tls/`. Each tenant gets a primary and a partner route. Keep the generated concurrency limits, shared admission path and tenant order.

```bash
cd "$RUN"
python3 - "$(command -v leanvm-sidecar)" <<'PY'
import hashlib, json, os, subprocess, sys
from pathlib import Path
plan = json.load(open("plan/plan.json"))
if hashlib.sha256(Path(sys.argv[1]).read_bytes()).hexdigest() != plan["binaries"]["leanvm-sidecar"]:
    raise SystemExit("wrong Linux sidecar")
for name, tenant in plan["builders"].items():
    for i, args in enumerate(tenant["relays"]):
        subprocess.run(["systemd-run", "--user", f"--unit=p0-{name}-{i}",
            "--working-directory="+os.getcwd(), "-p", "UMask=0077",
            "-p", "CPUAffinity=6 7 14 15", sys.argv[1], *args[1:]], check=True)
PY
export PYTHONPATH="$SERVICE/services/profiles:$DEV"
python3 -B - "$S3_TENANT_PLAN" "$S3_TENANT_TLS" <<'PY'
from pathlib import Path
import os, sys
from tenant_binding import bind
_, binding = bind(Path(sys.argv[1]), Path(sys.argv[2]), ["pip3","liv3"],
                  worker=os.environ["S3_CUDA_WORKER"])
print(binding)
PY
```

Stop here on any failure. Binding checks the certificate fingerprints, four different sockets, two service instances, allowed grants, cross-tenant rejection and generation mismatch. Correlate each worker PID with an actual GPU UUID. Restore the private tunnel before investigating verifier errors if all four sockets fail together.

### Optional four-card EL calibration

This is a separate private service experiment. Use a **fresh** Section 1 checkout on the GPU host and proceed directly here. Keep the same Bash session or restore `SRC` and `REPORT_DEV`. The candidate worker deliberately has a different binary and registry from the RC2 three-card deployment. Keep its output out of the RC2 bundle, Silver services and public admission reports. For a mixed rehearsal, skip this section and continue at [Section 5](#5-run-an-isolated-qualification-chain).

| Role | Tag | Commit |
| --- | --- | --- |
| eth2030 reporting and calibration tools | `public8288-v6-20261222-rc2-t4` | `86b7e5171ae8ee8075f66f307496159f8f21483a` |
| leanVM-gpu CUDA v6 worker | `public8288-v6-20261222-rc2-t4` | `dc7d0f0c0d5c1984dafefcc6d301f204c855c349` |
| leanVM-gpu live regression test only | `public8288-v6-20261222-rc2-t4-tests` | `455a2ded0e59d652e9313918c91fbccc92333ce8` |
| Revision 3 coordinator and Sidecar | RC2 | `020d0412c51e32bd374d0659f29e8b89d0728979` |
| Independent CPU v6 and v7 workers and CUDA v7 control | RC2 `-cuda-worker` | `2554692b7a5804e6b3c32a7a69dcd0b0398972b9` |

Use four dedicated Tesla T4 cards with compute capability 7.5, 16 physical cores and 32 visible CPUs with SMT siblings 0–15 and 16–31. The measured VM ran Ubuntu 24.04, driver 620.70.06, CUDA 12.8 and 117 GiB RAM. Keep the Ubuntu driver on this image. Do not install the CUDA repository's `nvidia-open` package. Use rustup's `llvm-objcopy` for profile 6. The build requires the Rust `llvm-tools` component. Stop other GPU jobs and use separate directories for calibration, runtime and signing data.

Run the following on the GPU host after Section 1. Build the independent CPU references and v7 control from the original source. Only the v6 CUDA worker uses the candidate source. Keep the worktrees and their shared Git objects in place.

```bash
set -euo pipefail
umask 077
export PATH="$HOME/.cargo/bin:/usr/local/cuda/bin:$PATH"
export LLVM_OBJCOPY="$(rustc --print sysroot)/lib/rustlib/$(rustc -vV | sed -n 's/^host: //p')/bin/llvm-objcopy"
test -x "$LLVM_OBJCOPY"
export LEANVM_V6_CUDA_POLICY=1 CARGO_BUILD_JOBS=8
unset CUDA_VISIBLE_DEVICES LEANVM_CUDA_NATIVE LEANVM_CUDA_ARCH LEANVM_GPU_PACK_WITNESS
unset LEANVM_V6_CHILD_CHECKS LEANVM_V6_PROVER_THREADS
export LAB="$SRC/t4-lab" BASE="$SRC/cuda-worker" CANDIDATE="$SRC/t4-worker"
mkdir "$LAB"
ln -s "$SRC/leanVM-gpu" "$LAB/service"
ln -s "$CANDIDATE" "$LAB/worker"
(cd "$LAB/service" && cargo build --release --locked --manifest-path services/Cargo.toml -p leanvm-profiles -p leanvm-sidecar)
(
  cd "$BASE"
  for p in 6 7; do scripts/gpu-prover --backend cpu build "$p"; done
  scripts/gpu-prover --backend cuda build 7
)
(
  cd "$CANDIDATE"
  mkdir -p target/protocols target/protocols-v6-policy/7/cuda
  for p in 6 7; do ln -s "$BASE/target/protocols/$p" "target/protocols/$p"; done
  cp -a "$BASE/target/protocols-v6-policy/7/cuda/"{releases,build.json,current,profile-prover,liblean_pq_native.so} target/protocols-v6-policy/7/cuda/
  scripts/gpu-prover --backend cuda build 6
  for gpu in 0 1 2 3; do
    CUDA_VISIBLE_DEVICES="$gpu" LEANVM_V6_CHILD_CHECKS=4 RAYON_NUM_THREADS=4 \
      python3 -B gpu/protocols/check.py --backend cuda --profiles 6 7 --compare-cpu
    sha256sum target/protocols-v6-policy/cuda-qualified.json >> "$LAB/registries.sha256"
  done
  test "$(sort -u "$LAB/registries.sha256" | wc -l)" -eq 1
  RAYON_NUM_THREADS=2 python3 -B services/profiles/records.py "$LAB/records" --backend cpu --profiles 6 --jobs 4
)
batch="$LAB/records/5718/batch-4096"
printf '%s  %s\n' 9ab49093923d4b22760a873a8161f527748831277f53161de00cc6bfdbed3bdc "$batch" | sha256sum -c -
ln -s "$CANDIDATE/target" "$SRC/t4-tests/target"
CUDA_VISIBLE_DEVICES=0 python3 -B "$SRC/t4-tests/gpu/protocols/test_v6_children.py" "$batch"
(cd "$REPORT_DEV" && python3 -B -m unittest test_t4_matrix test_gpu_compare)
```

Start the comparison in a user service so a slow SSH connection stays outside the timing path. Each run needs a new output directory. The launcher tests five host configurations, then starts fresh loopback coordinators with separate mTLS grants for six registered replays.

```bash
run="t4-4096-$(date -u +%Y%m%dT%H%M%SZ)"
export RESULTS="$LAB/$run"
systemd-run --user --unit="$run" --working-directory="$LAB" -p UMask=0077 \
  bash "$REPORT_DEV/t4_latency.sh" "$LAB" "$RESULTS"
journalctl --user -u "$run" -n 20 --no-pager
```

After the unit succeeds, retain `selected.json`, the five raw trials, `verified.json`, logs and the four registry hashes. Recheck the selected plan with `python3 -B "$REPORT_DEV/t4_latency.py" "$RESULTS"`. A change in device order or inventory requires a fresh calibration. The [T4 inventory](public8288-v6-20261222-rc2-t4.json) records the observed build digests separately from the RC2 allowlist.

For a private operator test, start one coordinator per card on devices 0 through 3 with distinct loopback ports, profile 6 routes and matching Sidecars. Supply your own identity and routes. This example starts the first process in the foreground.

```bash
python3 -B "$REPORT_DEV/t4_launch.py" "$LAB" "$RESULTS" --calibrated-4096 \
  --layout el --device 0 --sizes 4096 --port 9445 --identity "$SERVER_IDENTITY" --routes "$EL_ROUTES"
```

The [December 22 comparison](../reviews/t4-matrix/4096.md) selected two workers per card, all host CPUs, automatic proving threads and eight parallel child checks. Registered replies took 8.878 seconds on first use and 5.893 seconds at the warm median. All 66 measured batches exceeded four seconds. This trial provides no evidence of transaction inclusion, Silver voting or finality. For the separate three-card campaign, return to the original Section 4 bundle and preserve the five-second EL gate.

## 5. Run an isolated qualification chain

### Four consecutive full blocks

On 21 December 2026 UTC both short trials at `07ca60cd` produced four consecutive blocks of 1,024 transactions. The producers alternated 1, 2, 1, 2. Both ELs checked every receipt and retained the same proof. See [per-block results, binary hashes, validator archive fingerprints and GPU samples](../reviews/pr-209/full-inventories.json).

| Input | Slots | Max offer to proof | Max Builder final call | Max dual EL wait | Max peer envelope wait | Proof savings | Finalized epochs |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- |
| Mode 0 | 6–9 | 3.093 s | 35.214 ms | 11.048 s | 10.833 s | 96.69% | 2 → 3 |
| Mode 1 | 12–15 | 5.340 s | 29.107 ms | 11.044 s | 10.801 s | 96.68% | 2 → 3 |

Mode 0 starts with signed users. Mode 1 starts with signed groups of 16 and existing group proofs. Both trials used resident workers, fresh client state and one readiness job on each worker before the first offer. In the recorded trials, startup of the next chain overlapped finality observation of the previous one. The full-block offers ran in separate windows. Each block required fresh subtree and root work. Savings compare proof bytes with 5,646 raw signature bytes per user. They exclude wrapper transport, transaction data and other block fields.

The longest Mode 1 preparation took more than 5 s including queueing. The proposal reused the exact verified root. The tightest local admission took 7.365 s against a 7.5 s deadline. Keep that margin visible. Four consecutive slots establish a short burst only. The long Silver campaign and the [public release checklist](#public-release-checklist) remain open.

Use the short trial to test Builder scheduling and peer inclusion with three real CUDA devices. Reserve all three T4s for EL. Keep Silver off this third device. Both producers receive the same private order flow through local Unix sockets. The first tenant pays for all three routes. This topology measures two independent EL verifications and two block producers. Both use the same client implementation. It does not qualify public RPC ingress, independent tenant fairness or Silver duties.

Use the Linux policy bundle from section 4. On the client host set `CUDA_ROOT` to the qualified registry of the separate worker checkout. Set `SILVER_8288_CUDA_BUNDLE` to a directory with the four exact policy artifacts. Keep the server identity in `$RUN/tls/server` for this loopback worker. Use the same route grants on all three workers. Verify that 9447 is free and the selected GPU is idle.

```bash
cd "$RUN"
export SILVER_8288_CUDA_BUNDLE=/srv/artifacts/cuda-v6-policy
export CUDA_ROOT="$WORKER/target/protocols-v6-policy"
python3 -B - "$SILVER_8288_CUDA_BUNDLE" "$SERVICE" "$CUDA_ROOT" <<'PY'
import hashlib, os, sys
from pathlib import Path
from cuda_service import bundle_hashes
bundle, service, root = map(Path, sys.argv[1:])
hashes = bundle_hashes(os.environ["S3_CUDA_REVISION"], os.environ["S3_CUDA_WORKER"])
for path in [*(bundle/name for name in hashes), service/"services/target/release/leanvm-profiles",
             root/"6/cuda/profile-prover", root/"cuda-qualified.json"]:
    if hashlib.sha256(path.read_bytes()).hexdigest() != hashes[path.name]:
        raise SystemExit(f"wrong CUDA artifact {path}")
PY
systemd-run --user --unit=p0-rtx --working-directory="$RUN" -p UMask=0077 \
  -p CPUAffinity="6 7 14 15" env RAYON_NUM_THREADS=3 CUDA_VISIBLE_DEVICES=0 \
  LEANVM_GPU_POOL_MB=3072 LEANVM_GPU_PIN_POOL_MB=512 LEANVM_GPU_PIN=auto \
  LEANVM_GPU_REPORT=1 \
  "$SERVICE/services/target/release/leanvm-profiles" --backend cuda --profiles 6 \
  --routes plan/routes.json --identity tls/server --listen 127.0.0.1:9447 \
  --gpu-slots 1 --workers-per-profile 1 --max-sessions 8 --peer-jobs 8 \
  --peer-rate 4096 --peer-burst 16384 --upload-credits 16 --root "$CUDA_ROOT"
journalctl --user -u p0-rtx -n 20 --no-pager
```

Wait for profile 6 readiness, then start the fifth relay. Compare the live coordinator, child prover and relay hashes to the plan on both hosts. Start a per-device trace on each host before invoking the trial. For example, record `nvidia-smi --query-gpu=timestamp,index,name,utilization.gpu,memory.used --format=csv,noheader,nounits -lms 250` in separate private files. Record each host's UTC offset.

```bash
systemd-run --user --unit=p0-alpha-2 --working-directory="$RUN" -p UMask=0077 \
  -p CPUAffinity="6 7 14 15" "$SILVER_8288_CUDA_BUNDLE/leanvm-sidecar" \
  --socket "$RUN/rt/alpha/2.sock" --max-sessions 4 --upstream 127.0.0.1:9447 \
  --server-name aggregator.test --identity tls/alpha
```

Prepare the public signed bytes once. For Mode 1 use the first 256 complete groups of the approved 2,048-group corpus described in the following section. Keep the original order. Mode 0 takes a binary file with 4,096 sorted keys and their signatures. Generation time is outside the offer clock. Never reuse a validator data directory or sign the same user input again to replay a benchmark.

```bash
cd "$EL/pkg"
test -S "$RUN/rt/alpha/2.sock"
# Omit generation if an approved signed file is already available.
python3 -B "$DEV/users.py" "$BUILD" 4096 "$RUN/signed4096"
head -n 256 "$RUN/groups.jsonl" > "$RUN/recursive256"
test "$(wc -l < "$RUN/recursive256")" -eq 256
sha256sum "$RUN/signed4096" "$RUN/recursive256" > "$RUN/short-inputs.sha256"
```

Run each command in its own fresh directory. Keep paths short for the local sockets. The harness stops both EL/CL pairs and both VCs on exit. Preserve the complete directory, console log and device samples. Use a new name on retry.

```bash
run_full_blocks() (
  set -euo pipefail
  cd "$EL/pkg"
  local mode=$1 input=$2 port=$3 dest="$RUN/$4"
  mkdir -m 700 "$dest"
  unset S3_STAGGERED S3_ARRIVAL_SEED S3_MIXED_GAS S3_PAIR_LOW_CAPACITY S3_PAIR_DIR
  unset SILVER_8288_RELAYS SILVER_8288_REORG S3_SESSION_CONTROL
  unset ETH2030_PUBLIC8288_STREAM_DIR ETH2030_PUBLIC8288_BUNDLE_SOCKET
  export TZ=UTC S3_BUNDLE_MODE="$mode" S3_MODE1_GROUPS="$input"
  export S3_DIRECT_SOCKET="$RUN/rt/alpha/2.sock" S3_STREAM=1 S3_BLOCK_STRESS=1
  export S3_MODE1_WAVE=mixed S3_MODE1_PRELOAD=0 SILVER_8288_BATCHES=256
  export S3_SESSIONS=pip3,liv3 S3_SCHEDULED=1 S3_ECONOMIC=1 S3_FRESH_TEST_KEYS=1
  export P3_GENESIS_LEAD=98 P3_PORT_OFFSET="$port" P3_RUN_DIRECTORY="$dest" TMPDIR="$dest"
  export S3_CL_CPUS=0,1,8,9 S3_LOCAL_THREADS=2 GOMAXPROCS=2
  systemd-run --user --scope -p MemoryHigh=14G -p MemoryMax=16G -p MemorySwapMax=0 \
    -p TasksMax=2048 taskset -c 0-5,8-13 python3 -Bu "$DEV/run.py" "$BUILD" "$SERVICE" \
    2>&1 | tee "$dest.log"
  local runs=("$dest"/public8288-*/setup.json)
  test "${#runs[@]}" -eq 1
  PYTHONPATH="$DEV:$PYTHONPATH" python3 -B "$DEV/bundle_report.py" "${runs[0]%/*}" "$dest.log" > "$dest/summary.tmp"
  mv "$dest/summary.tmp" "$dest/summary.json"
)
run_full_blocks 1 "$RUN/recursive256" 2210 recursive
run_full_blocks 0 "$RUN/signed4096" 2010 raw
```

For GCP copy both UTC traces into each corresponding run directory. From the reporting checkout run the following **instead of** the legacy pair command. Both summaries must pass independently.

```bash
python3 -B "$REPORT_DEV/bundle_report.py" --pair-t4 "$RUN/recursive" "$RUN/raw" > "$RUN/pair.tmp"
mv "$RUN/pair.tmp" "$RUN/full-inventories.json"
```

After both runs stop, keep the closed VC databases alongside the logs. A live WAL or journal fails the check. For the lab topology, copy each run's two complete UTC+8 device traces into that run's directory as `gpu-10.1.1.16` (P40 pair) and `gpu-10.1.1.80` (RTX). The hardware-specific checker requires activity on all three cards from the first offer through observation of the last payload, matching binaries and disjoint 32-validator registries. Preserve each unmodified trace, including its start and end.

```bash
PYTHONPATH="$DEV:$PYTHONPATH" python3 -B "$DEV/bundle_report.py" \
  --pair "$RUN/recursive" "$RUN/raw" > "$RUN/pair.tmp"
mv "$RUN/pair.tmp" "$RUN/full-inventories.json"
```

Require three distinct instances, three fresh readiness proofs and twenty fresh AGG3 jobs. Each batch fans out to four 256-claim subtrees. One subtree goes to each GPU on the two-card host. The client-host T4 takes two and merges the four results. Reject cache hits and CPU fallback. Match the root digest to the Builder log and canonical payload.

The clock starts 9.5 s before the selected slot, then advances every 4 s even when work queues. The Builder starts 2.1 s before the slot. Each EL verifies 64 wrappers and the exact aggregate before ordered admission. A second inventory can verify while the first awaits a head change. A successful report requires 4,096 unique transactions, consecutive full slots and heights, both producers, successful receipts, matching peer envelopes, waits at most 12 s, each Builder final call at most 5 s and two advancing shared finalized checkpoints. Inspect the separate offer-to-proof times for GPU backlog. The 5 s gate measures the final Builder call only.

#### Optional post-RC2 Mode 1 diagnostic

Keep the RC2 checkout and its evidence separate. For the [extended diagnostic](../reviews/rc2-margin/STATUS.md), rebuild the EL and workload at `6ed14b86` in a fresh workspace, bind the run to that full commit, and point `DEV` at that checkout. Use the same pinned CUDA bundle, verifier and approved groups. Keep a separate reporting checkout at `126bcf3b` for the additional timing fields.

1. Prepare a new file with `head -n 512 "$RUN/groups.jsonl" > "$RUN/recursive512"`. Verify the count and record the file digest.
2. In a separate copy of the shell function above, set `SILVER_8288_BATCHES=512` and invoke only `run_full_blocks 1 "$RUN/recursive512" 2210 recursive8` with unused ports. Collect GPU activity at 200 ms intervals on all three devices. This profile assigns all three GPUs to EL.
3. Require eight consecutive blocks with 1,024 distinct transactions each, three readiness calls and 40 fresh recursive calls. Keep both EL feeds and the original four-second offer cadence. On this build, the five-second preparation bound starts at each scheduled offer and includes backlog. Continue checking the final Builder call independently.
4. Replay the closed capture using the reporting checkout's `bundle_report.py` with the run directory containing `setup.json` and the corresponding `recursive8.log`. Inspect `minimum_margin_us` for the two-node admission, preparation, final call, dual observation and peer envelope budgets. Do not pair the eight-block run with the four-block Mode 0 control.

The mixed test uses two EL GPUs and a dedicated Silver GPU. Review `proof_economics` from `finalized_report.py` for each signature count, including break-even and losing blocks. Require every staggered proof to save bytes. A short replay cannot qualify a public release.

### Obtain the signed input and check failover

Use a reviewed, immutable JSONL corpus of 2,048 ordered Mode 1 groups, each with 16 distinct signed users. Record the SHA-256 once and use exactly those bytes for all three trials. An operator who needs a new corpus can generate one in a **separate preparation environment** using the following commands. `groups-p4` expects two distinct CUDA sockets with region bytes `00 01 … 1f`, generation 1 and LIV3. The default alpha and beta grants do not authorize that region. Do not widen their grants to prepare fixtures.

```bash
# Optional, on the isolated preparation host with PREP0 and PREP1 set
cd "$EL/pkg"
python3 -B "$DEV/users.py" "$BUILD" 32768 "$RUN/users.bin"
"$BUILD/workload" groups-p4 "$BUILD/n.nupkg" "$PREP0" "$PREP1" 32768 \
  < "$RUN/users.bin" > "$RUN/groups.jsonl"
```

On the client host place the approved corpus at `$RUN/groups.jsonl`. Verify the operator's digest before extracting the recovery subset. Run live recovery against idle lanes. This command needs the Go toolchain and its module dependencies on the client host.

```bash
cd "$EL/pkg"
export S3_MODE1_GROUPS="$RUN/groups.jsonl"
test "$(wc -l < "$S3_MODE1_GROUPS")" -eq 2048
sha256sum "$S3_MODE1_GROUPS" > "$RUN/corpus.sha256"
head -n 64 "$S3_MODE1_GROUPS" > "$RUN/recovery.jsonl"
python3 -B "$DEV/tenant_recovery.py" "$S3_TENANT_PLAN" "$S3_TENANT_TLS" \
  "$RUN/recovery.jsonl" "$BUILD/n.nupkg" > "$RUN/recovery.tmp"
mv "$RUN/recovery.tmp" "$S3_TENANT_PLAN/recovery.json"
```

Require explicit passes for `TestPublicPairLiveRecovery` and `TestPublicPairLiveHandoff`. The receipt binds the plan digest and EL source. A skip, a changed policy or different binaries requires a new check. Preserve the original receipt with its plan.

### Prepare the concurrent Silver test

Use the paired T4s for EL and reserve the client-host T4 for the independent Silver chain. Keep protocol 9 and its mTLS identities separate from the v6 grants. Use the dedicated fleet checkout on the Silver GPU host.

```bash
(
  cd "$SRC/silver-fleet"
  python3 -B gpu/silver/build.py --backend cuda 9
  cargo build --locked --release --manifest-path services/Cargo.toml -p leanvm-profiles
  sha256sum services/target/release/leanvm-profiles target/protocols/xmss/9/cuda/xmss-worker
)
```

Prepare two fresh [pq-silver](https://github.com/gattaca-com/pq-silver/tree/1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8) trees on the Silver build host. The installer checks the original files and the shimvm and leanVM pins before applying the VC scheduler. Apply the wall-clock patch afterwards on both trees. The LFS skip below applies only to upstream end-to-end fixtures. Fetch those separately if running upstream replay tests.

```bash
export SILVER_SOURCE="$SRC/silver-tools"
export SILVER="$SRC/pq-silver" PEER="$SRC/pq-silver-peer"
rev=1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8
mkdir "$SILVER"
git init -q "$SILVER"
git -C "$SILVER" remote add origin https://github.com/gattaca-com/pq-silver.git
git -C "$SILVER" fetch --depth=1 --no-tags origin "$rev"
GIT_LFS_SKIP_SMUDGE=1 git -C "$SILVER" checkout --detach "$rev"
GIT_LFS_SKIP_SMUDGE=1 git -C "$SILVER" worktree add --detach "$PEER" "$rev"
python3 -B "$SILVER_SOURCE/gpu/silver/install.py" "$SILVER" --pace-vc
for tree in "$SILVER" "$PEER"; do
  git -C "$tree" apply "$SILVER_SOURCE/gpu/silver/wall-clock.patch"
done
python3 -B - "$SRC/$RC.json" "$SILVER" "$PEER" <<'PY'
import hashlib, json, subprocess, sys
from pathlib import Path
pin = json.loads(Path(sys.argv[1]).read_text())["external"]["pq_silver"]
for role, tree in zip(("prover", "verifier"), sys.argv[2:]):
    def git(*args):
        return subprocess.check_output(["git", "-C", tree, *args], text=True).splitlines()
    if git("rev-parse", "HEAD") != [pin["commit"]]:
        raise SystemExit("wrong Silver base")
    paths = git("diff", "--name-only", "HEAD") + git("ls-files", "--others", "--exclude-standard")
    actual = {p: hashlib.sha256((Path(tree) / p).read_bytes()).hexdigest() for p in paths}
    lock = hashlib.sha256((Path(tree) / "Cargo.lock").read_bytes()).hexdigest()
    if actual != pin["overlay_sha256"][role] or lock != pin["cargo_lock_sha256"]:
        raise SystemExit("unexpected Silver inputs for " + role)
PY
(cd "$SILVER" && cargo build --locked --release -p silver -p silver_vc --bin silver --bin silver-vc)
(cd "$PEER" && cargo build --locked --release -p silver --bin silver)
```

Install the verifier build as `silver-peer`. Set `SILVER_FOLLOW_WALL_CLOCK=1` in every Silver beacon node and VC service. Follow `$SILVER_SOURCE/gpu/silver/README.md` for the bridge, preflight and guest clock options. Record `sha256sum /proc/PID/exe` for every process including child workers.

### Reproduce the Silver ARM64 execution client

Run the [reproduction script](../reviews/rc2-trial/reproduce-geth.sh) from the reporting checkout on an ARM64 Docker host with a fresh output directory. Keep compiler jobs off the duty hosts during acceptance.

```bash
bash "$REPORT_DEV/../../../docs/reviews/rc2-trial/reproduce-geth.sh" "$BUILD/silver-geth"
(cd "$BUILD/silver-geth" && sha256sum -c SHA256SUMS)
```

Install `geth-rc2` as `bin/geth` in the new Silver deployment. This binary matches the RC2 SHA-256. The [upstream Docker context](https://github.com/ethereum/go-ethereum/blob/cdc57cb556ea12251971d2a222376ba993d84c96/.dockerignore) omits 495 test files and the testdata gitlink while retaining Git metadata. This reproduces the modified flag and the exact binary. Keep `geth-clean` separately as the control. The script checks both digests, the source commit, the preceding release tag and the pinned ARM64 toolchain. It does not replace an existing installation or access validator keys.

1. Check space separately on the VM host, data disk, root volume and EL data mount. Keep keys, signing guards, WAL files, chain databases and evidence outside build caches. Snapshot the SHA-256 manifest of every prior signing directory before generating independent test identities. Verify the same manifest after stopping the VC.
2. Use 192 new validator keys per Silver window, with the lab's 0–8191 signing range. Check clock synchronization and record GPU telemetry every two seconds before genesis. Start `clock_trace.py` on the Builder host before the first genesis and keep it alive through the last finalized epoch. Use UTC for T4 captures. Only the historical lab layout uses UTC+8.
3. Start the private CUDA bridge with both clock sources when using a VM. Save stdout as `receipts` and stderr separately. Verify the four public preflight proofs and record `startline` before admitting duties. Calibration can wait up to one third of the original budget, capped at 200 ms. Each clock sample still needs a round trip of at most 10 ms. A rejected or timed-out request needs its phase and request digest for investigation. Never replay an ambiguous request to repair a gap.
4. Run sparse and staggered sequentially inside a 7,168-slot Silver window. Stop and verify the finalized tail, then use a fresh 4,096-slot window for irregular traffic. Each EL trial uses a fresh genesis and disjoint validator keys. Require the full EL finality interval to fall inside its Silver window. If the second trial cannot finish in time, start another fresh window.
5. Preserve snapshots, peer logs, the duty schedule, ledger, finality watch and raw receipts as listed in the [joint procedure](../reviews/public8288-joint.md#run-order-after-power-on). A missing receipt, unaccounted sequence change, duplicate request digest or changed signing history fails qualification.

#### Silver lab key preflight

Before copying the generated state into the VM or starting any signer, verify the registry against the local public inventory and VRF cache. For this fixed 192-validator Silver profile, the validator key generator and the genesis generator must derive keys for chain ID `7401196`. A generator built for `7401195` produces files of the expected length but different identities. Use the diagnostic checkout containing [silver_inventory.py](../../pkg/devnet/public8288/silver_inventory.py).

```bash
python3 -B "$DIAGNOSTIC_DEV/silver_inventory.py" "$LAB/meta/genesis.ssz" "$LAB/keys"
```

On a mismatch, stop before starting the VC. Preserve any existing signing directories and logs. Use a fresh lab directory, new keys and a new genesis for a repeat. The check covers the pinned Silver state layout and VRF root records. It does not attest secret material or replace the signing guards.

#### Optional post-RC2 VM clock diagnostic

Use the pinned Silver tools and a separate checkout of the opt-in [clock launcher](../../pkg/devnet/public8288/silver_clocks.py) at `f0b75dae`. Run this command on the private bridge host for a fresh lab network before preflight. Supply the same arguments as for `cuda_bridge.py`. Each SSH target must accept two independent connections. Use fresh socket and capture paths.

```bash
PYTHONPATH="$SILVER_SOURCE/gpu/silver" python3 -Bu "$DIAGNOSTIC_DEV/silver_clocks.py" \
  "$BRIDGE_SOCKET" "$RELAY_SOCKET" "$CUDA_HOST" "$PUBLIC_FIXTURE" \
  --client-clock "$VM_SSH_CONFIG" "$VM_SSH_HOST" > "$LAB/receipts" 2> "$LAB/bridge.err"
```

Both connections to each target must calibrate before the socket opens. Each request takes the first fresh response per host. The pinned bridge still enforces sample quality, clock projection and the original time budget. Only the SSH clock queries run twice. A stall affecting both paths can still fail a duty. Keep the original `cuda_audit.py` checks on first reads, published headers, receipt sequences and block inclusion. Record a failed window separately even if every vote eventually appears on chain.

### Start the long mixed workload

Set `SILVER_8288_CUDA_BUNDLE` to the verified reference directory. Ensure the client host has both worker CPU sets available. The rehearsal reserved CPUs 6, 7, 14 and 15 for relays and other services outside the chain unit. Start the [joint instrumentation](../reviews/public8288-joint.md#run-order-after-power-on) before genesis if making a mixed-load claim. Silver needs fresh signing guards, a complete ledger, raw receipts and finality coverage over the whole EL interval.

```bash
cd "$EL/pkg"
export SILVER_8288_CUDA_BUNDLE=/srv/artifacts/cuda-v6-policy
python3 -B - "$SILVER_8288_CUDA_BUNDLE" <<'PY'
import hashlib, os, sys
from pathlib import Path
import cuda_service
hashes = cuda_service.bundle_hashes(os.environ["S3_CUDA_REVISION"], os.environ["S3_CUDA_WORKER"])
for name, want in hashes.items():
    if hashlib.sha256((Path(sys.argv[1])/name).read_bytes()).hexdigest() != want:
        raise SystemExit("unqualified reference artifact " + name)
PY
export TRIAL="${TRIAL:-sparse}"
unset S3_STAGGERED S3_ARRIVAL_SEED S3_PAIR_DIR SILVER_8288_RELAYS S3_SESSION_CONTROL
unset SILVER_8288_REORG S3_DIRECT_SOCKET S3_BUNDLE_MODE S3_BLOCK_STRESS S3_STREAM
unset ETH2030_PUBLIC8288_BUNDLE_SOCKET ETH2030_PUBLIC8288_STREAM_DIR
case "$TRIAL" in
  sparse)    export S3_MIXED_GAS=3000000 ;;
  staggered) export S3_MIXED_GAS=3300000 S3_STAGGERED=1 ;;
  irregular) export S3_MIXED_GAS=3300000 S3_ARRIVAL_SEED=8288 ;;
  *) exit 2 ;;
esac
export P3_RUN_DIRECTORY="$RUN/$TRIAL"
mkdir "$P3_RUN_DIRECTORY"
export TMPDIR="$P3_RUN_DIRECTORY" P3_PORT_OFFSET=1850 P3_GENESIS_LEAD=185 TZ=UTC
export S3_SESSIONS=pip3,liv3 S3_SCHEDULED=1 S3_ECONOMIC=1
test "$(git -C "$EL" rev-parse HEAD)" = "$EL_REVISION"
unset S3_PAIR_LOW_CAPACITY

export S3_MODE1_WAVE=mixed S3_MODE1_PRELOAD=0 SILVER_8288_BATCHES=2048
export S3_CL_CPUS=0,1,8,9 S3_LOCAL_THREADS=2 S3_FRESH_TEST_KEYS=1 GOMAXPROCS=2
systemd-run --user --scope -p MemoryHigh=14G -p MemoryMax=16G -p MemorySwapMax=0 \
  -p TasksMax=2048 taskset -c 0-5,8-13 python3 -Bu "$DEV/run.py" "$BUILD" "$SERVICE" \
  2>&1 | tee "$RUN/$TRIAL.log"
```

Run one pattern at a time. Change `TRIAL` before rerunning the block. The runner prints `work <directory>` on its first line. Keep this directory. Each replay needs about 110 minutes of arrivals plus startup and finality. A stopped replay cannot resume from the middle and count as a genesis-to-finality run.

| Rehearsal listener with offset 1850 | Node 1 | Node 2 |
| --- | ---: | ---: |
| EL HTTP | 30391 | 30392 |
| Engine with JWT | 30401 | 30402 |
| EL peer TCP | 32191 | 32192 |
| Beacon HTTP | 26901 | 26902 |
| Beacon peer base | 30960 | 30970 |

From a second shell inspect both nodes. Check matching block zero, non-optimistic heads, increasing finalized epochs and matching roots at the same epoch.

```bash
for port in 30391 30392; do
  curl -fsS -H 'Content-Type: application/json' "http://127.0.0.1:$port" \
    --data '{"jsonrpc":"2.0","id":1,"method":"eth_getBlockByNumber","params":["0x0",false]}'
done
for port in 26901 26902; do
  for path in beacon/genesis node/syncing beacon/states/head/finality_checkpoints; do
    curl -fsS "http://127.0.0.1:$port/eth/v1/$path"
  done
done
```

## 6. Commission a persistent operator network

Use this procedure only after agreeing on the public allocation, peer policy and custody model. It is a deployment design for a new network. Only the isolated launcher above has been exercised in this campaign.

### Stage the allocation offline

Use a new private directory `$PRIVATE` outside the release path. Obtain the approved public account map as `$PRIVATE/funding.json`. Never include secrets, arbitrary code, fixture accounts or rehearsal data. Each member name is a lowercase, 0x-prefixed 20-byte address. Its value contains a positive decimal wei string in `balance`. Add a lowercase, 0x-prefixed 36-byte `public_key` only for a P0 wallet. This installs the fixed [HASCLAIM wallet](../../pkg/devnet/public8288/signed.py). An account with only a balance receives no code. Independently review ownership, key provenance, total funding and account roles. Structural checks cannot establish ownership or prevent reuse of a key from another launch.

Choose the gas limit **before** creating block zero. The [EL template](../../pkg/research/public8288/genesis.json) defaults to 30,000,000. A single dependency per transaction costs 30,000 proof gas. At 1,024 transactions this alone consumes 30,720,000 gas, before frame execution and calldata. The measured trials used 60,000,000. To exercise that target in a new operator genesis, set `GAS_PROFILE=(--full-blocks)` in every coordinator and receiver shell. Use `GAS_PROFILE=()` for the historical template. No existing chain should be restaged to change the gas limit. The new block hash requires new CL genesis data, signatures and operator approval. A larger block limit alone cannot reproduce the local three-GPU order flow.

The tool preserves the system contracts, base fee of 1 wei and the [CL configuration](../../pkg/devnet/public8288/config.yaml). It refuses duplicate JSON members, reserved fixture ranges, replacement of a predeploy and duplicate wallet keys. Both output directories must be new. Use a different working directory for each attempt.

```bash
GAS_PROFILE=()  # Set to (--full-blocks) only for the agreed 60M genesis.
export PRIVATE="$RUN/ceremony" NET="$RUN/stage" RELEASE="$RUN/release"
test -s "$PRIVATE/funding.json"
python3 -B "$DEV/launch.py" prepare "${GAS_PROFILE[@]}" --funding "$PRIVATE/funding.json" --out "$NET"
"$BUILD/blockzero" "$NET/genesis.json"
sha256sum "$NET/genesis.json" "$NET/consensus/config.yaml"
```

Have each operator reproduce the staged files from the approved inputs and compare the hashes. Assign one tenant and a persistent node identity per Builder. Provision both local relays and the shared admission directory from section 4. Use a separate private data directory and JWT for each EL/BN pair. Start the ELs first and verify their network ID, genesis, guest and capability.

### Example per-node EL command

These examples assume separate network namespaces or hosts with one local EL/BN pair each. Set `NET` to the staged directory for initial EL commissioning and the verified release directory for subsequent starts, `DATA` to a fresh private operator directory, `TENANT` to the assigned plan name, `PEER_IP` to the advertised operator IPv4 address and `EL_BOOTNODES` to the agreed enode list. Keep the actual paired Builders on a common host with the same admission directory and use separate ports if they share a namespace. Bind private services to loopback. Use separate supervised processes for each command.

```bash
# First provisioning only. Keep the JWT on restart.
mkdir -p "$DATA"
test ! -e "$DATA/engine.jwt"
openssl rand -hex 32 > "$DATA/engine.jwt"
```

```bash
# Standard operator ingress. Keep the local rehearsal transport disabled.
unset ETH2030_PUBLIC8288_BUNDLE_SOCKET ETH2030_PUBLIC8288_STREAM_DIR
# The generated flags include --experimental.public8288
python3 - "$BUILD" "$DATA" "$NET" "$S3_TENANT_PLAN" "$TENANT" "$PEER_IP" "$EL_BOOTNODES" <<'PY'
import json, os, sys
from pathlib import Path
build, data, net, plan = map(Path, sys.argv[1:5])
name, ip, peers = sys.argv[5:]
flags = json.loads((plan/"plan.json").read_text())["builders"][name]["el_flags"]
binary = str(build/"el")
os.execv(binary, [binary, "--datadir", str(data/"el"),
    "--override.genesis", str(net/"genesis.json"), "--networkid", "8288002",
    "--syncmode", "full", "--port", "30303", "--nat", "extip:"+ip,
    "--bootnodes", peers, "--http", "--http.addr", "127.0.0.1",
    "--http.port", "8545", "--http.api", "eth,net,web3", "--ws.port", "0",
    "--authrpc.addr", "127.0.0.1", "--authrpc.port", "8551",
    "--authrpc.jwtsecret", str(data/"engine.jwt"),
    "--public8288.package", str(build/"n.nupkg"), *flags])
PY
```

The paired service assumes local coordination. Two independent filesystems cannot coordinate access through an identically spelled path. For separate hosts use dedicated worker pairs or qualify a distributed admission policy first. Rehearse the advertised addresses and actual `p0dep/1` negotiation from another host before admitting peers.

### Genesis ceremony and Lighthouse

The pinned `lcli public8288-devnet` generates **fresh random BLS keys locally**. It is suitable only for a centrally provisioned experimental set. A public participant-supplied registry requires a separate reviewed genesis ceremony and matching tooling. Never invoke lcli independently on each node. Choose one future Unix timestamp in UTC with enough time to distribute the release and unlock the VCs. Set `PRIVATE` to a restricted staging directory outside `NET`, and `GENESIS_TIME` to the agreed integer. The output `$PRIVATE/created` must not exist yet.

Save the complete `eth_getBlockByNumber("0x0", false)` response from each independent EL in `$PRIVATE/el1.json` and `$PRIVATE/el2.json`. Use the query from section 5 with the assigned private ports. Record endpoint provenance separately. Separate files alone cannot prove that two different nodes answered. The offline tool runs the [same genesis loader](../../pkg/node/public8288_genesis.go) as eth2030 and checks both responses against the approved allocation before deriving the Fulu header.

```bash
inputs=("${GAS_PROFILE[@]}" --funding "$PRIVATE/funding.json" --blockzero "$BUILD/blockzero")
els=(--el "$PRIVATE/el1.json" "$PRIVATE/el2.json")
python3 -B "$DEV/launch.py" header "${inputs[@]}" "${els[@]}" --out "$PRIVATE/header.json"
test ! -e "$PRIVATE/created"
test "$GENESIS_TIME" -gt "$(date +%s)"
"$BUILD/target/debug/lcli" --spec minimal --testnet-dir "$NET/consensus" \
  public8288-devnet --header "$PRIVATE/header.json" --time "$GENESIS_TIME" \
  --datadir "$PRIVATE/created"
python3 -B "$DEV/launch.py" pack "${inputs[@]}" "${els[@]}" --time "$GENESIS_TIME" \
  --state "$PRIVATE/created/genesis.ssz" --out "$RELEASE"
cmp "$NET/genesis.json" "$RELEASE/genesis.json"
cmp "$NET/consensus/config.yaml" "$RELEASE/consensus/config.yaml"
```

The package contains five public files and `manifest.json`. The command prints the SHA-256 of the manifest. It checks the pinned minimal Gloas layout, slot, time, both EL hash references, initial balances and statuses, and recomputes the progressive registry root from 32 distinct BLS public keys in SSZ order. The tool only checks these identity fields. Full SSZ decoding and consensus validation remain client responsibilities. Review the validator assignment and fork digest independently.

Sign the release notes including the manifest digest, source revisions, platform-specific binary hashes, funding approval, EL enodes, CL ENRs, transport ports, network ID, fork schedule, genesis time, EL hash, validators root and incident contact. Keep the signature outside the bundle. Leave the empty bootstrap file unchanged and supply ENRs through `--boot-nodes`. Distribute only the reviewed release directory. Keep the lcli output, observations, JWTs and signer material private.

Each receiver must authenticate the release notes, obtain the approved funding map separately and set `MANIFEST_SHA256` and `GENESIS_TIME` from those notes. Never derive the trusted digest from the downloaded bundle. The initial check deliberately reports pending beacon observations. Stop if any check fails or there is insufficient time left to distribute and verify the release before genesis.

```bash
export NET="$RELEASE"
verify=(python3 -B "$DEV/launch.py" verify "${GAS_PROFILE[@]}" --funding "$PRIVATE/funding.json"
  --blockzero "$BUILD/blockzero" --bundle "$NET" --time "$GENESIS_TIME"
  --manifest-sha256 "$MANIFEST_SHA256")
"${verify[@]}"
```

Run this BN with `CL_BOOTNODES` set to the assigned ENRs. This example uses the standard 3,000 ms lookahead and archive mode. The short local trial used 2,100 ms and subscribed to all subnets on both beacon nodes. Check the peer and discovery ports against the selected Lighthouse build.

```bash
export RUST_MIN_STACK=33554432
"$BUILD/target/debug/lighthouse" --experimental-public8288 --testnet-dir "$NET/consensus" bn \
  --datadir "$DATA/bn" --listen-address "$PEER_IP" --enr-address "$PEER_IP" \
  --port 9000 --boot-nodes "$CL_BOOTNODES" --disable-upnp --archive --supernode \
  --http --http-address 127.0.0.1 --http-port 5052 \
  --execution-endpoint http://127.0.0.1:8551 --execution-jwt "$DATA/engine.jwt" \
  --prepare-payload-lookahead 3000 --execution-timeout-multiplier 4
```

Check `/eth/v1/node/peer_count`, `/eth/v1/node/syncing` and `/eth/v1/beacon/genesis` on both BNs. Verify the expected genesis time and validators root. Monitor `newPayloadV7`, `getPayloadV8`, `forkchoiceUpdatedV4` and payload bodies by hash V3. A missing dependency proof is distinct from an explicitly empty proof. Reject dependent payloads that cannot be verified.

Before enabling any VC, capture both full `/eth/v1/beacon/genesis` replies in the private directory through the respective operator interfaces. Run the following in the same Bash session as the initial check. The API reports the configured genesis version `0x00000001`. The slot-zero state carries Gloas version `0x82880006`.

```bash
"${verify[@]}" --beacons "$PRIVATE/bn1.json" "$PRIVATE/bn2.json"
```

For a fresh, centrally generated rehearsal, partition the sorted keystore names once and move each matching `validators/<pubkey>` and `secrets/<pubkey>` pair into one VC directory. Reconcile the assignment against the registry before either VC starts. The 23/9 split exercises a minority restart but concentrates finality control. Review distribution independently for a public launch. Set `FEE_RECIPIENT` to the assigned address.

```bash
# Only for first initialization of fresh, never-used keys
"$BUILD/target/debug/lighthouse" --experimental-public8288 --testnet-dir "$NET/consensus" vc \
  --datadir "$DATA/vc" --init-slashing-protection \
  --beacon-nodes http://127.0.0.1:5052 --suggested-fee-recipient "$FEE_RECIPIENT"
```

On restart omit `--init-slashing-protection`. Require the existing database, the same genesis and the original assignment. Fence the old process before any move. Never allow two signers for one identity.

## 7. Verify the deployment

1. Send a signed, chain-specific wrapper using `eth_sendDependencyWrapper8288` with a single hex-encoded wrapper parameter. Check the entire returned transaction hash list and the other node's wrapper admission. Reconcile a lost response against observed state before retrying.
2. Match the Builder selection to the locally verified proof, both EL imports, the originating beacon block and the other BN's gossip envelope. Verify exact claim coverage after pruning and check canonical receipts on both ELs.
3. Require consecutive finalized checkpoints with identical roots. Distinguish an empty payload from a missed slot. Check for delayed broadcasts, optional proof fallback and abandoned work. Verify the mechanism used by each final call from `session` and `ops`. The configured preference alone cannot establish PIP3 throughput.
4. Rehearse a minority restart, a fork and recovery, a verifier outage and a GPU lane failure on the isolated network. Record tenant deadlines, queueing, recovery, cancellation, proof verification and publication separately. Keep the 5 s final aggregation alarm and the 12 s first-send to peer-envelope limit separate.
5. For the controlled mixed test require every scheduled Silver committee position, every distinct PTC publication, matching finalized roots and a complete session history. A sequence reset without a matching rejection fails the strict receipt check even if every vote lands.

Run the following checks on a **completed, stopped** isolated trial. An interrupted trial remains partial. Keep `WORK` and all raw evidence private.

```bash
cd "$EL/pkg"
WORK=$(awk '/^work /{print $2; exit}' "$RUN/$TRIAL.log")
test -s "$WORK/sample.json"
python3 -B "$DEV/tenant_ops.py" "$RUN/policy.json" \
  --log "alpha=$WORK/el1.log" --log "beta=$WORK/el2.log" > "$RUN/$TRIAL.health.json"
python3 -B "$DEV/finalized_report.py" "$WORK" > "$RUN/$TRIAL.el.json"
"$BUILD/workload" verify "$BUILD/n.nupkg" < "$WORK/sample.json" > "$RUN/$TRIAL.commitment"
python3 - "$WORK/sample.json" "$RUN/$TRIAL.commitment" <<'PY'
import json, sys
if open(sys.argv[2]).read().splitlines() != [json.load(open(sys.argv[1]))["commitment"]]:
    raise SystemExit("commitment mismatch")
PY
```

For T4, run the per-trial procedure from the reporting checkout with `--gpu-layout gcp-t4`. Use that same checkout for `joint_report.py` and `public_results.py`. Keep the three hardware assignments unchanged. The following examples without this option cover the legacy lab only. Verify the Silver VM time source independently before starting a campaign. An active time service alone does not establish synchronization.

To produce a joint report, first run the [per-trial qualification command](../reviews/public8288-joint.md#run-order-after-power-on) with `EL_COMMIT=$EL_REVISION` and the matching Silver capture. Save each successful output as `$RUN/$TRIAL.qualified.json`. Then run the following on the analysis host.

```bash
cd "$EL/pkg"
reports=("$RUN/sparse.qualified.json" "$RUN/staggered.qualified.json" "$RUN/irregular.qualified.json")
python3 -B "$DEV/joint_report.py" "${reports[@]}" > "$RUN/joint.tmp"
mv "$RUN/joint.tmp" "$RUN/joint.json"
python3 -B "$DEV/public_results.py" "${reports[@]}" > "$RUN/results.tmp"
mv "$RUN/results.tmp" "$RUN/results.md"
```

Use [joint qualification](../reviews/public8288-joint.md) for `qualification.py`, `joint_report.py` and `public_results.py`. Pass the three qualified reports in sparse, staggered, irregular order. The EL-only files above do not contain the required Silver, clock, signing and device evidence. Keep individual negative-savings blocks visible. The baseline is 5,646 bytes per raw signature, excluding transaction transport overhead.

For a persistent network use an operator-approved sender. The request below assumes a complete, locally verified wrapper stored as a single `0x`-prefixed hex string in `$WRAPPER_FILE`. Use only a funded, devnet-specific account. Check for a JSON-RPC error even on HTTP 200.

```bash
python3 - "$WRAPPER_FILE" <<'PY' | curl -fsS -H 'Content-Type: application/json' --data-binary @- http://127.0.0.1:8545
import json, re, sys
wire = open(sys.argv[1]).read().strip()
if not re.fullmatch(r"0x(?:[0-9a-fA-F]{2})+", wire):
    raise SystemExit("expected an encoded wrapper")
print(json.dumps(dict(jsonrpc="2.0", id=1, method="eth_sendDependencyWrapper8288", params=[wire])))
PY
```

## 8. Shutdown, restart and recovery

- Stop new submissions and queued trials first. For a supervised rehearsal send SIGINT to the runner's main process and let it unwind. For separate services stop the VCs, verify signer exit, then stop BNs, ELs, relays and GPU workers in that order. Stop only this deployment's units and tunnels.
- Keep the original chain stores, EL journals, signer state, SQLite databases and any WAL or journal files together. Capture the final slot, finalized roots, active tenant generation, executable hashes and per-device traces. Compare pre-existing signing manifests before and after the test. Run read-only archive checks only on closed, checkpointed databases.
- If a network restarts, verify the exact manifest, signer ownership, monotonic history and both GPU routes before enabling validators. If a signer history is missing or stale, leave that signer offline. A new genesis requires new signer identities and data directories.
- Rotate tenant certificates with a reviewed successor policy and `tenant_ops.py --prior`. Check old-grant rejection, current grants, distinct instances and both recovery tests before admitting work. Keep prior grant manifests for incident review.
- If finality stalls, pause admission. Compare clocks, last common finalized root, peer status, Engine verdicts, verifier health, signer ownership and the last successfully imported envelope. Preserve evidence before changing anything. Do not bypass local verification or reset a signing database to regain liveness.

After all clients have exited, stop the rehearsal units explicitly. Retire the temporary rehearsal TLS keys on both hosts after the units stop. Preserve signer histories and public certificate fingerprints. Use the exact names for this run. Leave unrelated services running.

```bash
# Client host, only if the third lane was launched
systemctl --user stop p0-alpha-2 p0-rtx
# Client host, both layouts
systemctl --user stop p0-alpha-0 p0-alpha-1 p0-beta-0 p0-beta-1
# Close the dedicated SSH forward. Then on the GPU host
systemctl --user stop p0-lane0 p0-lane1
```

## Public release checklist

Record an owner and closed evidence for every item in the [PR 212 launch review](../reviews/pr-212/STATUS.md). Keep public access disabled while the candidate is being qualified.

- [ ] Agree on an isolated network identity, reviewed allocation, fee policy, fork schedule, signer custody and participant distribution. Resolve ID reuse before accepting external transactions.
- [ ] Publish an authenticated genesis manifest, pinned binaries for each supported platform, peer endpoints, RPC limits, faucet rules, explorer, support channel and incident owner.
- [ ] Verify a separately maintained client's receipt and full block replay. Exercise external discovery, catch-up, reorg, restart, malformed wrappers and unavailable verifiers.
- [ ] Confirm both GPU lanes under contention, cancellation and recovery. Verify the live Linux relay hashes independently of the reference bundle.
- [ ] Complete all three arrival patterns, reproduce the finalized proof sample and reconcile every Silver session, duty, signing archive and device trace. Publish only the reviewed aggregate report.

### RC2 acceptance

See the [test ledger](../reviews/pr-209/STATUS.md) for separate short and long campaigns. RC2 freezes source and records earlier measurements separately. Repeat the full-block and joint campaigns on the tagged EL before external admission. Require each 32,768-user run to finish, all 2,048 groups to reach the peer, no wait above 12 seconds, zero final aggregations above 5 seconds, positive total savings and continuous finality. Staggered also requires positive savings on every proof. Report the final-call latency separately from intervals between batches. Require both tenants, every Silver duty, matching checkpoints, verified signing histories and a successful joint report.

### Historical rehearsal on 21 December 2026

The following results belong to EL `02a6983c1bea1e488480784e609e3d2c26d232fd`. Keep them separate from RC1.

| Check | Observed result |
| --- | --- |
| Tenant isolation and recovery | Four relay sockets and two service instances. Recovery and handoff passed. The deployed Linux relay SHA-256 was `5181e9ada34d53e9addc88e5cde39f9826b1fe48a4bc84ae0567d41b823e6a75`. |
| Sparse EL and Lighthouse | 2,048 groups, 32,768 transactions, 1,640 consecutive payload slots and finalized epochs 2–206. The maximum peer wait was 8.042 s. No final aggregation exceeded 5 s. |
| Proof sizes | 148,294,936 proof bytes against 185,008,128 signature bytes. Net savings were 19.84%. All 427 blocks with 16 or 32 signatures expanded. All 401 blocks with 48 or 64 signatures saved bytes. |
| Session use | Both tenants used LIV3 for remote final calls. No sustained PIP3 performance claim follows. |
| Staggered and irregular | Staggered was stopped by the operator after 1,747 groups. Its last observed finalized epoch was 172. Irregular was cancelled before launch. |
| Silver | Separate checks through 6,144 slots matched 36,864 committee positions and 36,753 distinct PTC publications. The strict audit failed on unexplained sequence resets at slots 798 and 841. Two bridge timeouts were logged without request identifiers. Their precise cause remains unconfirmed. |

The completed sparse result applies to the two-client rehearsal. The joint release remains open. See [the interoperability and operations review](../reviews/public8288-p9-p11.md) for the remaining external checks.
