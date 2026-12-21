# Deploy a new Public8288 devnet

**Audience** — network coordinator, Builder service operators, execution and consensus client operators, and validator operators.

**Candidate `public8288-v6-20261221-rc1`** covers the private three-GPU rehearsal. Public admission is on hold. The [release checklist](#public-release-checklist) lists the outstanding work. No public endpoint or faucet is advertised by this guide.

There are two deployments. First run a disposable, isolated replica to check the binaries and GPU routes. Then create a **different genesis** for the operator network. The rehearsal runner owns its subprocesses and stops them on exit. A persistent network needs separate service units, a reviewed allocation and an agreed validator registry.

[Release pins](#1-freeze-the-release) · [Client builds](#3-prepare-the-client-host) · [GPU service](#4-provision-the-gpu-lanes-and-tenants) · [Rehearsal](#5-run-an-isolated-qualification-chain) · [Operator network](#6-commission-a-persistent-operator-network) · [Verification](#7-verify-the-deployment) · [Recovery](#8-shutdown-restart-and-recovery)

## 1. Freeze the release

The [RC1 source and artifact inventory](public8288-v6-20261221-rc1.json) is an operator reference. Its SHA-256 values describe the captured platform builds. Keep the inventory outside the runtime checkout. The `-ops` tag contains this guide and inventory. The unsuffixed tag selects the exact runtime commit in each of the three source repositories. The two additional Silver tags select separate trees in leanVM-gpu.

Obtain the annotated tags or the exact objects from the release coordinator. Authenticate the inventory separately before using it. A local annotated tag alone cannot establish publisher identity. The historical `pq8288-devnet-*` cloud images use a different release process and do not select this v6 network.

Record these values in the operator manifest. Use repositories or signed source bundles containing the exact Git objects. A branch tip can move. The CUDA launcher also needs the Git objects for its pinned dependencies.

| Component | Rehearsal pin or constraint |
| --- | --- |
| eth2030 EL, workload and launch tools | `6a7a12403e67b84787236f9daabd80002f6cd149` ([#209](https://github.com/alt-research/eth2030/pull/209)) |
| Lighthouse and lcli | `61e72a585211ebd75ed4d1596380ffa41f8412e9`, minimal preset |
| leanVM-gpu Revision 3 coordinator, Sidecar and worker source | `020d0412c51e32bd374d0659f29e8b89d0728979`, CUDA profile **6** |
| Verifier | `Ethereum.LeanPq/0.23.0-beta.3`, SHA-256 checked below |
| EL and CL profile | `eth2030-8288-p0-v6`, explicit opt-in on both clients |
| EL chain ID, EL network ID, CL deposit chain and network IDs | `8288002` |
| Consensus | BLS, Gloas at epoch 0, fork version `0x82880006`, 4 s slots, 8 slots per epoch |
| Reference topology | Two ELs, two beacon nodes, 32 BLS validators in disjoint sets of 23 and 9 |
| Concurrent Silver trial | Independent 2 s chain with 192 validators, three beacon nodes and a third GPU |
| Silver CUDA coordinator and protocol 9 worker | leanVM-gpu `f24687517f9a1b7ddf9a1a93e279560c3e49dde1` (`-silver-fleet`) |
| Silver clock bridge and receipt audit | leanVM-gpu `bab9747eaff758a302a853f22bee21f5e8b1902e` (`-silver-tools`) |

To stage RC1 from local repositories containing the tags, start with a new directory and use detached worktrees. Set the three repository variables to absolute paths. The Silver worktrees are required only for concurrent qualification.

```bash
set -euo pipefail
umask 077
export RC=public8288-v6-20261221-rc1
export SRC=/srv/src
mkdir -p "$SRC"
stage_source() {
  local repo=$1 tag=$2 commit=$3 dir=$4
  test "$(git -C "$repo" cat-file -t "refs/tags/$tag")" = tag
  test "$(git -C "$repo" rev-parse "refs/tags/$tag^{commit}")" = "$commit"
  git -C "$repo" worktree add --detach "$dir" "$commit"
}
stage_source "$EL_REPO" "$RC" 6a7a12403e67b84787236f9daabd80002f6cd149 "$SRC/eth2030"
stage_source "$CL_REPO" "$RC" 61e72a585211ebd75ed4d1596380ffa41f8412e9 "$SRC/lighthouse"
stage_source "$GPU_REPO" "$RC" 020d0412c51e32bd374d0659f29e8b89d0728979 "$SRC/leanVM-gpu"
stage_source "$GPU_REPO" "$RC-silver-fleet" f24687517f9a1b7ddf9a1a93e279560c3e49dde1 "$SRC/silver-fleet"
stage_source "$GPU_REPO" "$RC-silver-tools" bab9747eaff758a302a853f22bee21f5e8b1902e "$SRC/silver-tools"
git -C "$EL_REPO" show "refs/tags/$RC-ops:docs/operations/$RC.json" > "$SRC/$RC.json"
printf '%s  %s\n' 8fd156f8defa07354155cd718d8ff860bd4dda48f675b883061dc202f82a8bc9 "$SRC/$RC.json" | sha256sum -c -
cd "$SRC/eth2030"
```

The [P0 decision](../designs/eip8288-public-p0.md) pins [EIP-8141](https://github.com/ethereum/EIPs/blob/17e50434e1fa956e166e6904da52d7d704b8ed87/EIPS/eip-8141.md) and [EIP-8288](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md). The experimental 90-byte dependency, extended `HASCLAIM` and `p0dep/1` capability require matching clients. Use the [P0 profile](../../pkg/research/public8288/profile.json) for the guest, statement and verifier pins. Its original service reference and offline metadata remain frozen. The qualified CUDA deployment override is checked separately by [cuda_service.py](../../pkg/devnet/public8288/cuda_service.py). Do not substitute v7, 6-port, SDK022 or the earlier 8288 protocol. Leave existing networks and fork defaults untouched.

Lighthouse enforces both deposit IDs and the Gloas version. Leave Heze, EIP-8483 and the PQ fork unscheduled. A different chain ID or fork version needs a coordinated client release, new vectors and newly signed transactions. Different genesis hashes alone do not separate transaction signatures under the same chain ID. Never reuse funded identities across launches.

## 2. Place the services

| Machine | Responsibilities | Interfaces |
| --- | --- | --- |
| GPU host | Two independent v6 coordinators, one visible GPU and one prover slot each. The rehearsal used two Tesla P40s. | Bind to loopback on TCP 9445 and 9446. Forward both ports over an authenticated private link. |
| Builder and client host | Four Sidecars, two eth2030 processes with local verifiers, two Lighthouse BNs, two VCs. Both Builders share a local admission directory. | Private Unix sockets per tenant and lane. Pair each BN with its own Engine endpoint. |
| Silver host and VM | Optional for a standalone P0 deployment. Required for the joint performance claim. The rehearsal used a dedicated RTX 2080 Ti on the client host and a separate Silver VM. | Independent network, clocks, signer storage and GPU route. |

An application submits a signed wrapper to an EL. The peer EL receives it over `p0dep/1`. The Builder selects transactions, requests a proof for the exact selection and verifies the result locally. The other client verifies the payload and proof on import. Match the peer's **gossip envelope import** and finalized block before reporting inclusion. A GPU receipt alone establishes neither.

Keep RPC, Engine, beacon administration, validator APIs, mTLS identities, worker sockets and the admission directory private. Permit only the assigned peer transports between operators. Put any public RPC behind a separate rate-limited gateway with an explicit method list. A rehearsal uses loopback-only administration, disabled discovery and test-only RPC settings. Never forward its admin ports.

Use persistent volumes for EL stores, journals, beacon data, VC databases and signing guards. Check space on the backing host and inside any VM. Synchronize clocks before launch. Record GPU UUIDs, driver versions, CPU sets, available RAM, disk and UTC offsets. The example CPU layout assumes Linux CPUs 0–15. Recalculate both the parent affinity and its subsets on a different machine.

## 3. Prepare the client host

Use the merge commit in section 1 for builds, live recovery and every trial. Both the recovery receipt and `setup.json` record the Git commit. Keep the operator documentation checkout separate. A documentation-only commit would still change that identity.

Run the shell examples with Bash on Linux. Start in the pinned eth2030 checkout. Set `CL`, `SERVICE` and `NUPKG` to absolute paths to the pinned Lighthouse checkout, the clean leanVM-gpu checkout and the verifier archive. Use a fresh, short, private path on the data volume. Keep it after shutdown.

```bash
set -euo pipefail
umask 077
export EL="$PWD" RUN=/srv/p0/run-01
export EL_REVISION=6a7a12403e67b84787236f9daabd80002f6cd149
export SILVER_SOURCE=/srv/src/silver-tools
export CL=/srv/src/lighthouse SERVICE=/srv/src/leanVM-gpu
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

The captured EL and workload were cross-built with Go 1.26.8 for Linux amd64 with `CGO_ENABLED=0` and `-buildvcs=false`. The commands above build locally. Record each build environment and digest separately.

Use Go 1.26.8, the checked-out Rust toolchains, Python 3, OpenSSL, Git, systemd, `taskset` and the native dependencies of each pinned build. Run the [cross-client kit](../../pkg/research/public8288/INTEROP.md) on the actual release candidates. Archive the independent client's revision and receipt. A second copy of eth2030 cannot supply this independent result.

## 4. Provision the GPU lanes and tenants

On the GPU host, use the same pinned service checkout and build for the installed GPUs. Check that the CUDA toolchain supports the devices. On the client host build the Sidecar for its own OS and architecture.

```bash
# GPU host, from the pinned leanVM-gpu checkout
nvidia-smi --query-gpu=index,uuid,name,driver_version --format=csv
for profile in 6 7; do scripts/gpu-prover --backend cuda build "$profile"; done
python3 -B gpu/protocols/check.py --backend cuda --profiles 6 7
test -s target/protocols/cuda-qualified.json
cargo build --release --locked --manifest-path services/Cargo.toml -p leanvm-profiles
sha256sum services/target/release/leanvm-profiles target/protocols/6/cuda/profile-prover
```

```bash
# Client host
cd "$SERVICE"
cargo build --release --locked --manifest-path services/Cargo.toml -p leanvm-sidecar
export PATH="$SERVICE/services/target/release:$PATH"
file "$(command -v leanvm-sidecar)"
sha256sum "$(command -v leanvm-sidecar)" > "$RUN/relay.sha256"
```

The qualifier writes `cuda-qualified.json` only after checking at least two profiles. Profile 7 provides a foreign guest for this check. Serve **only profile 6** on this devnet.

The reference capture bundle contains `leanvm-profiles`, `profile-prover`, `leanvm-sidecar` and `cuda-qualified.json`. Obtain it from the operator responsible for qualification. Verify its hashes against `SPEED_HASHES`. The historical Sidecar is a macOS ARM64 binary. A Linux relay built from the same pinned source was used in the rehearsal. Record the actual executable hash on each host separately, including `/proc/<pid>/exe` on Linux. Require a reviewed platform-specific release manifest before public deployment. A matching reference bundle cannot attest a different running executable.

### Optional adaptive v6 worker rehearsal

The [adaptive trial](../reviews/pr-209/adaptive-pairs.md) requires the post-RC1 EL. Leave `S3_CUDA_WORKER` unset for the existing bundle. For the separate Linux experiment, keep `SERVICE` and `S3_CUDA_REVISION` at the coordinator pin above. Set the following variables before generating the plan. Use the worker checkout only for the isolated CUDA build and registry. The client capture must contain the four files in `POLICY_HASHES`, including the actual Linux relay.

```bash
# Both hosts for the experimental run
export S3_CUDA_WORKER=2554692b7a5804e6b3c32a7a69dcd0b0398972b9
unset S3_PAIR_LOW_CAPACITY

# GPU host only. Use a separately built and qualified profile directory.
export CUDA_ROOT=/srv/leanvm/target/protocols-v6-policy
# Physical lane order for this trial is PCIe x2 then x16.
nvidia-smi --query-gpu=index,name,pcie.link.width.current --format=csv
```

Use one worker and one slot per P40. The example packs witness transfers on the narrow lane only. Confirm the actual PCIe order before using these settings. The third card stays available to Silver. Bind the same worker revision to the policy and the launcher. Rebuild the plan after changing either. Keep the RC1 binaries and archive intact.

For an isolated rehearsal only, create temporary test identities. For a persistent deployment use operator-issued identities, a matching server name, unique tenant regions and an explicit certificate rotation policy. The first client fingerprint in each grant identifies the active certificate.

```bash
cd "$RUN"
bash "$SERVICE/services/test-identity.sh" tls multi
mv tls/client tls/alpha
mv tls/client2 tls/beta
export S3_TENANT_PLAN="$RUN/plan" S3_TENANT_TLS="$RUN/tls"
python3 - "$DEV/tenants.example.json" <<'PY'
import hashlib, json, os, ssl, sys
from pathlib import Path
policy = json.loads(Path(sys.argv[1]).read_text())
if "S3_CUDA_WORKER" in os.environ:
    policy["cuda_worker"] = os.environ["S3_CUDA_WORKER"]
for t in policy["tenants"]:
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
candidate = "S3_CUDA_WORKER" in os.environ
root = Path(os.environ["CUDA_ROOT"]) if candidate else repo/"target/protocols"
for path in (repo/"services/target/release/leanvm-profiles",
             root/"6/cuda/profile-prover", root/"cuda-qualified.json"):
    if hashlib.sha256(path.read_bytes()).hexdigest() != plan["binaries"][path.name]:
        raise SystemExit(f"deployed artifact differs from plan: {path.name}")
for i, lane in enumerate(plan["services"]):
    tuning = (["LEANVM_GPU_POOL_MB=3072", "LEANVM_GPU_PIN_POOL_MB=512",
               "LEANVM_GPU_PIN=auto", "LEANVM_GPU_REPORT=1",
               f"LEANVM_GPU_PACK_WITNESS={int(i == 0)}"] if candidate else [])
    subprocess.run(["systemd-run", "--user", "--unit=p0-lane"+str(i),
        "--working-directory="+os.getcwd(), "-p", "UMask=0077",
        "-p", "CPUAffinity="+["2 3 4 10 11 12", "5 6 7 13 14 15"][i],
        "env", "RAYON_NUM_THREADS=5", "CUDA_VISIBLE_DEVICES="+lane["CUDA_VISIBLE_DEVICES"], *tuning,
        str(repo/"services/target/release/leanvm-profiles"), *lane["argv"][1:],
        "--root", str(root)], check=True)
PY
journalctl --user -u p0-lane0 -u p0-lane1 -n 30 --no-pager
```

Wait for both workers to report CUDA profile 6 readiness and both listeners to open. On the client host, use a supervised private tunnel or the following foreground command in a dedicated terminal. Replace `GPU_HOST` with the configured SSH alias.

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
if "S3_CUDA_WORKER" in os.environ:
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
                  worker=os.environ.get("S3_CUDA_WORKER"))
print(binding)
PY
```

Stop here on any failure. Binding checks the certificate fingerprints, four different sockets, two service instances, allowed grants, cross-tenant rejection and generation mismatch. Correlate each worker PID with an actual GPU UUID. Restore the private tunnel before investigating verifier errors if all four sockets fail together.

## 5. Run an isolated qualification chain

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

The three-GPU run uses the two P40 workers for EL and a separate RTX 2080 Ti for the independent Silver chain. Run the Silver tools from `$SILVER_SOURCE/gpu/silver`. Follow its `README.md` for the pinned pq-silver source, scheduler and wall-clock patch, preflight and guest clock options. Keep the protocol 9 fleet and its mTLS identity separate from the v6 grant registry. Confirm each live Linux binary through `sha256sum /proc/PID/exe` and compare with the matching platform entry in the inventory. Check child workers as well as coordinators. The inventory key `leanvm-sidecar` is the macOS reference artifact. The deployed Linux relay uses `leanvm-sidecar-linux-amd64`.

1. Check space separately on the VM host, data disk, root volume and EL data mount. Keep keys, signing guards, WAL files, chain databases and evidence outside build caches. Snapshot the SHA-256 manifest of every prior signing directory before generating independent test identities. Verify the same manifest after stopping the VC.
2. Use 192 new validator keys per Silver window, with the lab's 0–8191 signing range. Check clock synchronization and record GPU telemetry every two seconds before genesis. Start `clock_trace.py` on the Builder host before the first genesis and keep it alive through the last finalized epoch. Retain UTC+8 GPU timestamps for this hardware-specific audit.
3. Start the private CUDA bridge with both clock sources when using a VM. Save stdout as `receipts` and stderr separately. Verify the four public preflight proofs and record `startline` before admitting duties. Calibration can wait up to one third of the original budget, capped at 200 ms. Each clock sample still needs a round trip of at most 10 ms. A rejected or timed-out request needs its phase and request digest for investigation. Never replay an ambiguous request to repair a gap.
4. Run sparse and staggered sequentially inside a 7,168-slot Silver window. Stop and verify the finalized tail, then use a fresh 4,096-slot window for irregular traffic. Each EL trial uses a fresh genesis and disjoint validator keys. Require the full EL finality interval to fall inside its Silver window. If the second trial cannot finish in time, start another fresh window.
5. Preserve snapshots, peer logs, the duty schedule, ledger, finality watch and raw receipts as listed in the [joint procedure](../reviews/public8288-joint.md#run-order-after-power-on). A missing receipt, unaccounted sequence change, duplicate request digest or changed signing history fails qualification.

### Start the workload

Set `SILVER_8288_CUDA_BUNDLE` to the verified reference directory. Ensure the client host has both worker CPU sets available. The rehearsal reserved CPUs 6, 7, 14 and 15 for relays and other services outside the chain unit. Start the [joint instrumentation](../reviews/public8288-joint.md#run-order-after-power-on) before genesis if making a mixed-load claim. Silver needs fresh signing guards, a complete ledger, raw receipts and finality coverage over the whole EL interval.

```bash
cd "$EL/pkg"
export SILVER_8288_CUDA_BUNDLE=/srv/artifacts/cuda-v6
python3 -B - "$SILVER_8288_CUDA_BUNDLE" <<'PY'
import hashlib, os, sys
from pathlib import Path
import cuda_service
worker = os.environ.get("S3_CUDA_WORKER")
revision = os.environ["S3_CUDA_REVISION"]
hashes = (cuda_service.bundle_hashes(revision, worker) if worker is not None
          else cuda_service.BUNDLES[revision])
for name, want in hashes.items():
    if hashlib.sha256((Path(sys.argv[1])/name).read_bytes()).hexdigest() != want:
        raise SystemExit("unqualified reference artifact " + name)
PY
export TRIAL="${TRIAL:-sparse}"
unset S3_STAGGERED S3_ARRIVAL_SEED S3_PAIR_DIR SILVER_8288_RELAYS S3_SESSION_CONTROL
unset SILVER_8288_REORG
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
# Select the policy matching the actual EL checkout and its generated tenant plan.
if git -C "$EL" rev-parse HEAD | grep -qx 6a7a12403e67b84787236f9daabd80002f6cd149; then
  export S3_PAIR_LOW_CAPACITY=1,2  # historical RC1 only
else
  unset S3_PAIR_LOW_CAPACITY
fi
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

The tool preserves the [EL template](../../pkg/research/public8288/genesis.json), system contracts, 30,000,000 gas limit, base fee of 1 wei and the [CL configuration](../../pkg/devnet/public8288/config.yaml). It refuses duplicate JSON members, reserved fixture ranges, replacement of a predeploy and duplicate wallet keys. Both output directories must be new. Use a different working directory for each attempt.

```bash
export PRIVATE="$RUN/ceremony" NET="$RUN/stage" RELEASE="$RUN/release"
test -s "$PRIVATE/funding.json"
python3 -B "$DEV/launch.py" prepare --funding "$PRIVATE/funding.json" --out "$NET"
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
# Each EL start. The generated flags include --experimental.public8288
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
inputs=(--funding "$PRIVATE/funding.json" --blockzero "$BUILD/blockzero")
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
verify=(python3 -B "$DEV/launch.py" verify --funding "$PRIVATE/funding.json"
  --blockzero "$BUILD/blockzero" --bundle "$NET" --time "$GENESIS_TIME"
  --manifest-sha256 "$MANIFEST_SHA256")
"${verify[@]}"
```

Run this BN with `CL_BOOTNODES` set to the assigned ENRs. The example uses the rehearsal's payload lookahead and archive mode. Check the peer and discovery ports against the selected Lighthouse build.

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

After all clients have exited, stop the rehearsal units explicitly. Use the exact names for this run. Leave unrelated services running.

```bash
# Client host
systemctl --user stop p0-alpha-0 p0-alpha-1 p0-beta-0 p0-beta-1
# Close the dedicated SSH forward. Then on the GPU host
systemctl --user stop p0-lane0 p0-lane1
```

## Public release checklist

- [ ] Agree on an isolated network identity, reviewed allocation, fee policy, fork schedule, signer custody and participant distribution. Resolve ID reuse before accepting external transactions.
- [ ] Publish an authenticated genesis manifest, pinned binaries for each supported platform, peer endpoints, RPC limits, faucet rules, explorer, support channel and incident owner.
- [ ] Verify a separately maintained client's receipt and full block replay. Exercise external discovery, catch-up, reorg, restart, malformed wrappers and unavailable verifiers.
- [ ] Confirm both GPU lanes under contention, cancellation and recovery. Verify the live Linux relay hashes independently of the reference bundle.
- [ ] Complete all three arrival patterns, reproduce the finalized proof sample and reconcile every Silver session, duty, signing archive and device trace. Publish only the reviewed aggregate report.

### RC1 acceptance

Follow the [post-merge status](../reviews/pr-209/STATUS.md#post-merge-p0-rerun) for the current trial. RC1 freezes source and reference artifact identities. It grants no public network access. Require each 32,768-user run to finish, all 2,048 groups to reach the peer, no wait above 12 seconds, zero final aggregations above 5 seconds, positive total savings and continuous finality. Staggered also requires positive savings on every proof. Report the final-call latency separately from intervals between batches. Require both tenants, every Silver duty, matching checkpoints, verified signing histories and a successful joint report.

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
