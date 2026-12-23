# Deploy Public8288 RC3 on a four-T4 host

For the explorer, use the [Dora upgrade guide for a running public-01 network](public01-dora-upgrade.en.md). Dora can be staged independently while the chain stays online.

**Existing public-01 operators** should follow the [EL and gateway upgrade](public01-el-upgrade.en.md) for the Explorer fixes. Keep the original RC3 checkout and release files.

**Use the [RC3 operator guide](public8288-rc3-operator.en.md) for a persistent network.** Provision new hosts with Sections 1–4. For a running network, keep the existing deployment in place. Section 5 is a finite qualification workload. It shuts down the ELs, BNs and VCs on exit. The persistent deployment uses the same pinned binaries and two paired GPU lanes. It has its own genesis, funding, signing history and service lifecycle.

Use the [RC3 prerelease](https://github.com/alt-research/eth2030/releases/tag/public8288-v6-20261222-rc3) and its [inventory](public8288-v6-20261222-rc3.json). Use the [private copy instructions](#copy-the-private-rc3-files) after verifying the source tags. The [short test](../reviews/rc3/STATUS.md) verified the archive on one GPU host. The operators reported successful live recovery and Mode 1 admission timeouts on two client machines. Full-block qualification remains open. Commission the network with public access closed until the external checks and release approval are complete.

## Release tags after the merges

Use `public8288-v6-20261222-rc3` as `$RC`. The table lists the source commits for deployment. The checkout below verifies all 13 inventory entries, including the additional build and test inputs.

| Role | Repository | Tag | Commit prefix |
| --- | --- | --- | --- |
| EL, workload, reports | eth2030 | `$RC` | `cfdf6b87b` |
| Original inventory and release-time guide | eth2030 | `$RC-ops` | `dadc1c535` |
| Beacon nodes, validator clients and lcli | lighthouse | `$RC` | `61e72a585` |
| Revision 3 coordinator and Sidecar | leanVM-gpu | `$RC` | `020d0412c` |
| v6 CUDA worker | leanVM-gpu | `$RC-cuda-worker` | `dc7d0f0c0` |
| CPU controls and comparison v7 build | leanVM-gpu | `$RC-base-worker` | `2554692b7` |
| Separate Silver fleet and tools | leanVM-gpu | `$RC-silver-fleet`, `$RC-silver-tools` | `f24687517`, `bab9747ea` |

[eth2030 #217](https://github.com/alt-research/eth2030/pull/217) merged into `master` at `c56bf9c6c`. The documentation merge [#218](https://github.com/alt-research/eth2030/pull/218) at `f739798f3` also preserves the RC3 `pkg` tree. The harness records the exact EL commit, so use the detached runtime checkout for both the recovery receipt and the trial.

[leanVM-gpu #28](https://github.com/alt-research/leanVM-gpu/pull/28) merged the v6 worker into `gpu-agg` at `52bda0495`. That commit lacks the earlier coordinator, Silver device checks and scheduler changes. [GPU PR #29](https://github.com/alt-research/leanVM-gpu/pull/29) merged at `2bf7bfce4` and combines both histories. Its tree matches the tested build source. The [rebuild procedure](#rebuild-the-archive-from-the-combined-source) below accepts the tested source or its identical merge tree. See [reproduction evidence](../reviews/rc3-source/STATUS.md).

**Keep the release identities in the table.** The build checkout produces the archive. The client checkout supplies the Revision 3 Python client and its Git tree to `run.py`. Leave `$SERVICE` at the tagged coordinator even when rebuilding. The original RC3 binaries, registry and signed workload checks still apply.

## GPU assignment and evidence

For persistent GCP T4 traffic, follow the [standalone Sender 1 installation and wallet guide](public8288-rc3-sender.en.md). It uses the paired service on lanes 0 and 1. If the network is already running, skip the finite rehearsal and leave the chain and services in place.

| Machine | Placement |
| --- | --- |
| One Linux amd64 GPU host | Four Tesla T4 GPUs, 32 vCPUs, 117 GB RAM. GPU 0 and 1 serve the paired Builders. GPU 2 handles the extra direct route during the full-block trial. Reserve GPU 3 for later Silver. |
| One Linux amd64 client host | No GPU required. Run two ELs, two Lighthouse beacon nodes, two VCs, five local Sidecars and the workload. The example assumes at least 16 vCPUs and enough RAM for a 16 GiB trial plus the OS and builds. |
| Later mixed rehearsal only | Separate ARM64 Silver client VM. Run its independent protocol 9 service on GPU 3. Stop the direct route on GPU 2 first. |

| Run | GPU indices on the same host | Evidence |
| --- | --- | --- |
| Paired Public8288 service | 0, 1 | Two v6 coordinators and four Sidecars |
| Full-block trial in sections 4 and 5 | 0, 1, 2 | Five Sidecars and one UTC `gpu-t4` trace for `--pair-t4-single` |
| Later mixed campaign | 0, 1 for EL and 3 for Silver | Four EL Sidecars and one UTC `gpu-t4` trace for `--gpu-layout gcp-t4-single` |
| Separate 4,096-signature calibration | 0, 1, 2, 3 for EL | [Service measurements](../reviews/t4-matrix/4096.md) exceeded the four-second target |

Keep Silver off for the full-block trial. The `SILVER_8288_*` environment variables below select the EL workload and artifact bundle. They do not start Silver. Stop the direct lane on GPU 2 before mixed acceptance. The checker requires a trace covering GPUs 0, 1 and 3 only. A simultaneous three-EL-GPU plus one-Silver-GPU run has no RC3 acceptance profile.

Use the [P0 profile](../../pkg/research/public8288/profile.json) with v6, 4-second Gloas slots, chain ID 8288002 and fork version `0x82880006`. Keep the experimental flags explicit. Never reuse funded identities, old validator directories or signing databases for a new genesis.

## 1. Verify source on both hosts

Use a fresh, writable source directory and Bash on each host. Keep each host's shell open through the later steps. The private GPU repository requires read access. Keep all tag objects, including the build inputs. Authenticate the inventory digest separately. The annotated tags are unsigned.

```bash
set -euo pipefail
umask 077
export RC=public8288-v6-20261222-rc3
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
fetch_release eth2030 -ops
fetch_release lighthouse
fetch_release leanVM-gpu -cuda-worker -base-worker -worker-tests -silver-fleet -silver-tools \
  -v6-pcs -v7-source -cuda-donor -xmss9 -p0-service
test "$(git -C "$SRC/eth2030" rev-parse --verify "refs/tags/$RC-ops^{tag}")" = 87c638be9828bd5da4dd2e5d5cd4f8990c8f62a7
test "$(git -C "$SRC/eth2030" rev-parse --verify "refs/tags/$RC-ops^{commit}")" = dadc1c5353d49553ab763a08cb68bfe6a357dc70
git -C "$SRC/eth2030" show "refs/tags/$RC-ops:docs/operations/$RC.json" > "$SRC/$RC.json"
printf '%s  %s\n' 7a857d5f29d8b7a53b6f7c31e187d59bcc79fb8409e91c28cbf3cb6c0f8b162b "$SRC/$RC.json" | sha256sum -c -
python3 -B - "$SRC" "$RC" <<'PY'
from pathlib import Path
import hashlib, json, subprocess, sys
root, rc = Path(sys.argv[1]), sys.argv[2]
pins = json.loads((root / (rc + ".json")).read_text())
if pins["release"] != rc or pins["operations_tag"] != rc + "-ops":
    raise SystemExit("wrong release")
for role, pin in pins["sources"].items():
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
    elif role in ("cuda-worker", "silver-fleet", "silver-tools", "base-worker", "worker-tests"):
        subprocess.run(git + ["worktree", "add", "--detach", str(root / role), pin["commit"]], check=True)
    print(role, pin["commit"])
PY
cd "$SRC/eth2030"
```

## 2. Stage the exact private runtime

### Copy the private RC3 files

**Copy the runtime archive for both deployment types.** Only the finite rehearsal needs the client corpus and its checksum file. The release operator has staged the tested archive, `groups.jsonl` and `SHA256SUMS` together in `$HOME/p0-t4/public8288-v6-20261222-rc3/handoff/` on the source T4 host. These three files are private. Copy only the files listed below. Keep the preparation grants, keys, signer state and intermediate files on the source machine.

The [verification record](../reviews/rc3-corpus/STATUS.md) covers all 2,048 Mode 1 groups and 32,768 distinct test users. The uncompressed JSONL file has **473,684,678 bytes**. Keep its exact order, encoding and final newline. The inventory's `historical_only.rc1_sha256` entry describes an older corpus.

| File | SHA-256 |
| --- | --- |
| `groups.jsonl` | `30a0d9f7e81747913317a8b6bcbf22efece3c883d3896fb660598b30d21c30f6` |
| `SHA256SUMS` | `d9e041e98c8eb9c9383b0c974093e02fb944d5eb8f2c09e80ace06738c06495d` |
| `public8288-v6-20261222-rc3-linux-amd64-t4.tar.gz` | `ad563e18f642f38fcb048e601c4737dde47df35d0cd02e53ef049821e51f2c41` |

Run the following block in the section 1 Bash shell on **each destination**. It assumes rsync, a writable `/srv/artifacts` and an SSH alias called `t4` for the authorized source account. If the new VMs lack direct access, have the operator stage the required files over a trusted channel and set `RC3_SOURCE` to that local directory instead. Use a fresh destination. Resume interrupted rsync commands in the same private staging directory. Keep the digest checks enabled.

```bash
export RC3_SOURCE="${RC3_SOURCE:-t4:p0-t4/$RC/handoff}"
export HANDOFF="/srv/artifacts/$RC-handoff"
export ARCHIVE_NAME="$RC-linux-amd64-t4.tar.gz"
mkdir -p /srv/artifacts
mkdir -m 700 "$HANDOFF"
rsync -t --partial --progress "$RC3_SOURCE/$ARCHIVE_NAME" "$HANDOFF/"
printf '%s  %s\n' ad563e18f642f38fcb048e601c4737dde47df35d0cd02e53ef049821e51f2c41 "$HANDOFF/$ARCHIVE_NAME" | sha256sum -c -
ln -T "$HANDOFF/$ARCHIVE_NAME" "/srv/artifacts/$ARCHIVE_NAME"
```

For the finite rehearsal, run this additional block **on the client host only**. For a persistent network, skip to [archive installation](#install-the-archive-on-both-hosts). Verify the checksum file against the published digest before using it. The GPU host only needs the archive.

```bash
export GROUPS_SHA256=30a0d9f7e81747913317a8b6bcbf22efece3c883d3896fb660598b30d21c30f6
rsync -t --partial --progress "$RC3_SOURCE/SHA256SUMS" "$HANDOFF/"
printf '%s  %s\n' d9e041e98c8eb9c9383b0c974093e02fb944d5eb8f2c09e80ace06738c06495d "$HANDOFF/SHA256SUMS" | sha256sum -c -
rsync -t --partial --progress "$RC3_SOURCE/groups.jsonl" "$HANDOFF/"
(cd "$HANDOFF" && sha256sum --strict -c SHA256SUMS)
test "$(wc -l < "$HANDOFF/groups.jsonl")" -eq 2048
```

Continue with [Install the archive on both hosts](#install-the-archive-on-both-hosts). The supplied corpus requires no preparation lanes on either destination. The rehearsal client still needs its own disposable tenant identities, verifier package and fresh Mode 0 input.

### Rebuild the archive from the combined source

Skip this subsection if you copied the archive. For a finite rehearsal, a rebuild still requires the client corpus from the private handoff. GitHub source archives omit the required Git objects. Use an isolated Linux amd64 build account on matching hardware. The reference system used Ubuntu 24.04, a 32-vCPU Intel Xeon, Tesla T4, Ubuntu 620-server drivers, CUDA 12.8.93, Rust 1.100.1 with rustup LLVM tools, Python 3.12, GNU tar 1.35 and gzip 1.12. Keep the existing NVIDIA driver. The pinned CUDA source, CPU controls and v7 comparison build require the staged Git objects from section 1. Provide Cargo dependencies and network access to the pinned upstream v6 source or prepopulate the bare `target/protocols/sources.git` cache in the new worktree.

Rust records absolute source paths in these binaries. Use the build home required by the private recipe. It creates four exclusive staging directories, refuses existing paths and removes only its own temporary sources. Run one rebuild at a time on an idle machine. Do not build in a running deployment. A different compilation path or CPU can change the digest even when all proofs verify.

```bash
export GPU_SOURCE=a28d2add8baff7d910074c8464870bda77474070
export GPU_BUILD="$SRC/rc3-build" OUT="$SRC/rc3-output"
gpu_git() { git -C "$SRC/leanVM-gpu" "$@"; }
gpu_git fetch --no-tags --depth=1 origin "$GPU_SOURCE"
export GPU_BUILD_REF=2bf7bfce48777e9b04fd0efe449550f38dd93799
build_rev="$GPU_SOURCE"
if test -n "${GPU_BUILD_REF:-}"; then
  gpu_git fetch --no-tags --depth=1 origin "$GPU_BUILD_REF"
  build_rev=$(gpu_git rev-parse 'FETCH_HEAD^{commit}')
  test "$(gpu_git rev-parse "$build_rev^{tree}")" = "$(gpu_git rev-parse "$GPU_SOURCE^{tree}")"
fi
gpu_git worktree add --detach "$GPU_BUILD" "$build_rev"
export PATH="$HOME/.cargo/bin:/usr/local/cuda/bin:$PATH"
export LLVM_OBJCOPY="$(rustc --print sysroot)/lib/rustlib/$(rustc -vV | sed -n 's/^host: //p')/bin/llvm-objcopy"
test -x "$LLVM_OBJCOPY"
export CARGO_BUILD_JOBS=7 CUDA_VISIBLE_DEVICES=0
(
  cd "$GPU_BUILD"
  python3 -B gpu/protocols/test_rebuild_rc3.py
  python3 -B gpu/protocols/rebuild_rc3.py "$SRC/$RC.json" "$OUT"
)
unset CUDA_VISIBLE_DEVICES
printf '%s  %s\n' ad563e18f642f38fcb048e601c4737dde47df35d0cd02e53ef049821e51f2c41 "$OUT/$RC-linux-amd64-t4.tar.gz" | sha256sum -c -
```

The recipe builds the coordinator, Sidecar and v6 CUDA prover from the combined checkout. It reads the original CPU and v7 worker source from the base-worker Git object. It verifies the CPU executables, runs paired CPU and CUDA checks for profiles 6 and 7, then compares all eleven installed files and the compressed archive against the original manifest. Only a matching archive is published locally. A failed run needs new worktree and output paths. Retain the logs and investigate mismatches before retrying. Never edit the allowlist to accept a rebuild.

### Install the archive on both hosts

If you rebuilt the archive, transfer it through a private channel to `/srv/artifacts/` on each host. For a finite rehearsal only, set the three variables on the client from the first copy block, create the handoff directory, place a copy of the verified archive there and run the client-only copy block for the two remaining files. Use `/srv/artifacts/public8288-v6-20261222-rc3-linux-amd64-t4.tar.gz` as the destination. Keep RC2 files and existing deployments intact.

The inventory digest is `7a857d5f29d8b7a53b6f7c31e187d59bcc79fb8409e91c28cbf3cb6c0f8b162b`. The private archive digest is `ad563e18f642f38fcb048e601c4737dde47df35d0cd02e53ef049821e51f2c41`. Both use SHA-256. The next step checks the archive digest and all eleven extracted files before preparing the four-file policy bundle.

Run on both hosts. The registry needs both fixture directories even though the coordinator serves only profile 6.

```bash
export ART=/srv/artifacts/$RC
export ARCHIVE="$ART-linux-amd64-t4.tar.gz"
printf '%s  %s\n' ad563e18f642f38fcb048e601c4737dde47df35d0cd02e53ef049821e51f2c41 "$ARCHIVE" | sha256sum -c -
mkdir -m 700 "$ART"
tar -xzf "$ARCHIVE" -C "$ART"
export S3_CUDA_WORKER=dc7d0f0c0d5c1984dafefcc6d301f204c855c349
export S3_CUDA_REVISION=020d0412c51e32bd374d0659f29e8b89d0728979
export SERVICE="$SRC/leanVM-gpu" CUDA_ROOT="$ART/cuda"
export SILVER_8288_CUDA_BUNDLE="$ART/bundle"
unset S3_PAIR_LOW_CAPACITY
PYTHONPATH="$SRC/eth2030/pkg/devnet/public8288" python3 -B - "$SRC/$RC.json" <<'PY'
import json, hashlib, os, sys
from pathlib import Path
from cuda_service import bundle_hashes
pin = json.loads(Path(sys.argv[1]).read_text())
art = Path(os.environ["ART"])
expected = bundle_hashes(os.environ["S3_CUDA_REVISION"], os.environ["S3_CUDA_WORKER"])
if expected != pin["required_cuda_policy_sha256"]:
    raise SystemExit("unrecognized worker policy")
for name, digest in pin["private_runtime"]["files"].items():
    if hashlib.sha256((art/name).read_bytes()).hexdigest() != digest:
        raise SystemExit("wrong artifact " + name)
bundle = art/"bundle"
bundle.mkdir(mode=0o700)
for name in ["leanvm-sidecar", "leanvm-profiles", "cuda/6/cuda/profile-prover", "cuda/cuda-qualified.json"]:
    path = art/name
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected[path.name]:
        raise SystemExit("wrong policy file " + name)
    (bundle/path.name).symlink_to(path)
PY
cd "$SRC/eth2030"
```

## 3. Build the client host and grant the two tenants

Use Go 1.26, the pinned Rust toolchains, Python 3, OpenSSL and a persistent user systemd manager. Obtain the exact verifier NuGet package first. Use a new short path for each campaign. Keep the same shell between steps.

```bash
set -euo pipefail
umask 077
export EL="$PWD" RUN=/srv/p0/run-01
export EL_REVISION=cfdf6b87b02db566d089439c00c1a5733a4f7101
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

**Existing deployments** keep their original identities, plan and admission state. Skip the rest of this section when restoring services.

**New persistent networks** need operator-controlled credentials in `$RUN/tls/{alpha,beta,server}` with the same layout and server name (`aggregator.test`) as the plan expects. Keep client private keys and the admission directory on the client.

**Private rehearsals only** can create disposable identities in a fresh run directory with this block.

```bash
cd "$RUN"
bash "$SERVICE/services/test-identity.sh" tls multi
mv tls/client tls/alpha
mv tls/client2 tls/beta
```

For either new deployment, generate the tenant plan once with the selected identities.

```bash
cd "$RUN"
export S3_TENANT_PLAN="$RUN/plan" S3_TENANT_TLS="$RUN/tls"
python3 - "$DEV/tenants.example.json" <<'PY'
import hashlib, json, os, secrets, ssl, sys
from pathlib import Path
policy = json.loads(Path(sys.argv[1]).read_text())
policy["cuda_worker"] = os.environ["S3_CUDA_WORKER"]
policy["silver_gpu"] = 3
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


## 4. Start the three remote lanes

Use a fresh private directory on the GPU host. Transfer `$RUN/plan/plan.json`, `$RUN/plan/routes.json` and the server identity directory `$RUN/tls/server` to `plan.json`, `routes.json` and `tls/server` there. Start from that directory. The CPU masks assume sibling threads 16 apart. Verify them with `lscpu -e`. Reserve ports 9445 through 9447. The third coordinator copies lane 0's limits and routes for the direct test.

```bash
# GPU host, in the private directory containing plan.json and routes.json
python3 - <<'PY'
import hashlib, json, os, subprocess, sys
from pathlib import Path
plan = json.load(open("plan.json"))
root = Path(os.environ["CUDA_ROOT"])
for path in (Path(os.environ["ART"])/"leanvm-profiles",
             root/"6/cuda/profile-prover", root/"cuda-qualified.json"):
    if hashlib.sha256(path.read_bytes()).hexdigest() != plan["binaries"][path.name]:
        raise SystemExit(f"deployed artifact differs from plan: {path.name}")
if [s["CUDA_VISIBLE_DEVICES"] for s in plan["services"]] != ["0", "1"]:
    raise SystemExit("wrong lanes")
for i in range(3):
    lane = plan["services"][i % 2]
    argv = lane["argv"][1:]
    argv[argv.index("--listen")+1] = "127.0.0.1:"+str(9445+i)
    tuning = ["LEANVM_GPU_POOL_MB=3072", "LEANVM_GPU_PIN_POOL_MB=512",
              "LEANVM_GPU_PIN=auto", "LEANVM_GPU_REPORT=1"]
    subprocess.run(["systemd-run", "--user", "--unit=p0-lane"+str(i),
        "--working-directory="+os.getcwd(), "-p", "UMask=0077",
        "-p", "CPUAffinity="+["0 1 2 3 16 17 18 19", "4 5 6 7 20 21 22 23", "8 9 10 11 24 25 26 27"][i],
        "env", "RAYON_NUM_THREADS=4", "LEANVM_V6_CHILD_CHECKS=4", "CUDA_VISIBLE_DEVICES="+str(i), *tuning,
        str(Path(os.environ["ART"])/"leanvm-profiles"), *argv,
        "--root", str(root)], check=True)
PY
journalctl --user -u p0-lane0 -u p0-lane1 -u p0-lane2 -n 30 --no-pager
```

Wait for all three workers to report CUDA profile 6 readiness and all listeners to open. Check the current systemd invocation for each worker before starting the Sidecars. A worker can take several seconds to initialize CUDA after systemd starts the unit.

```bash
for i in 0 1 2; do
  id=$(systemctl --user show -p InvocationID --value "p0-lane$i.service")
  test -n "$id"
  log=$(journalctl --user "_SYSTEMD_INVOCATION_ID=$id" --no-pager -o cat)
  grep -Fq 'ready profile=6 backend=cuda' <<<"$log" || exit 1
  grep -Fq "listening 127.0.0.1:$((9445+i))" <<<"$log" || exit 1
done
```

On the client open a dedicated, supervised tunnel. Use a private low-latency link to the GPU host. Replace `GPU_HOST` with its SSH alias.

```bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 \
  -L 127.0.0.1:9445:127.0.0.1:9445 -L 127.0.0.1:9446:127.0.0.1:9446 \
  -L 127.0.0.1:9447:127.0.0.1:9447 GPU_HOST
```

Back in the client shell, start the four paired relays and the additional direct relay. Wait for socket readiness before binding.

```bash
cd "$RUN"
python3 - "$ART/leanvm-sidecar" <<'PY'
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
systemd-run --user --unit=p0-alpha-2 --working-directory="$RUN" -p UMask=0077 \
  -p CPUAffinity="6 7 14 15" "$SILVER_8288_CUDA_BUNDLE/leanvm-sidecar" \
  --socket "$RUN/rt/alpha/2.sock" --max-sessions 4 --upstream 127.0.0.1:9447 \
  --server-name aggregator.test --identity tls/alpha
for i in {1..100}; do
  test "$(find "$RUN/rt" -name '*.sock' -type s | wc -l)" -eq 5 && break
  sleep 0.1
done
test -S "$RUN/rt/alpha/2.sock"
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

## 5. Check the short rehearsal

**Skip this section for a persistent network.** Continue with [operator startup](public8288-rc3-operator.en.md#1-keep-the-infrastructure-running). No batch-count parameter keeps the test launcher alive. The signed qualification corpus is separate from live operator funding.

On the client host, copy the pinned Mode 1 corpus into the fresh run directory. The exclusive copy fails if a previous run already has a corpus. Verify the copied bytes before extracting the first 64 groups for recovery and the first 256 for full blocks. Preserve the full 2,048 groups for all three later trials. Keep the trial grants unchanged.

Run live recovery against idle lanes with the Go toolchain and its dependencies available. The [offline verification instructions](../reviews/rc3-corpus/STATUS.md) describe how to repeat the complete CPU audit without contacting the service.

```bash
cd "$EL/pkg"
export GROUPS_SHA256=30a0d9f7e81747913317a8b6bcbf22efece3c883d3896fb660598b30d21c30f6
export S3_MODE1_GROUPS="$RUN/groups.jsonl"
( set -C; cat "/srv/artifacts/$RC-handoff/groups.jsonl" > "$S3_MODE1_GROUPS" )
test "$(wc -l < "$S3_MODE1_GROUPS")" -eq 2048
printf '%s  %s\n' "$GROUPS_SHA256" "$S3_MODE1_GROUPS" > "$RUN/corpus.sha256"
sha256sum -c "$RUN/corpus.sha256"
head -n 64 "$S3_MODE1_GROUPS" > "$RUN/recovery.jsonl"
python3 -B "$DEV/tenant_recovery.py" "$S3_TENANT_PLAN" "$S3_TENANT_TLS" \
  "$RUN/recovery.jsonl" "$BUILD/n.nupkg" > "$RUN/recovery.tmp"
mv "$RUN/recovery.tmp" "$S3_TENANT_PLAN/recovery.json"
```

Require explicit passes for `TestPublicPairLiveRecovery` and `TestPublicPairLiveHandoff`. The receipt binds the plan digest and EL source. A skip, a changed policy or different binaries requires a new check. Preserve the original receipt with its plan.

On the GPU host, capture UTC telemetry across both runs. Stop sampling after the last run. Save the full trace as `gpu-t4` in each client run directory. Preserve the original privately.

```bash
TZ=UTC nvidia-smi -i 0,1,2 --query-gpu=timestamp,index,name,utilization.gpu,memory.used,uuid \
  --format=csv,noheader,nounits -lms 200 > gpu-t4
```

On the client use the first 256 approved groups and a separate signed Mode 0 input. Preserve previously signed bytes on retry.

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

After copying the capture to `$RUN/recursive/gpu-t4` and `$RUN/raw/gpu-t4`, run the paired check.

```bash
python3 -B "$DEV/bundle_report.py" --pair-t4-single "$RUN/recursive" "$RUN/raw" > "$RUN/pair.tmp"
mv "$RUN/pair.tmp" "$RUN/full-inventories.json"
```

Require four consecutive 1,024-transaction blocks per mode, positive proof savings, successful peer receipts, waits at most 12 seconds, final Builder calls at most 5 seconds and two advancing finalized checkpoints. Record preparation separately. Keep the complete logs, VC databases and all signing histories. A short pass cannot establish sustained finality.

## 6. Shutdown and next gate

**Skip the shutdown commands below on any host serving a persistent network.** Only stop infrastructure dedicated to a finished rehearsal. Keep lanes 0 and 1, the tunnel and the four paired Sidecars running if the operator network depends on them. For a chain shutdown, follow [the controlled stop procedure](public8288-rc3-operator.en.md#6-controlled-stop).

After the harness closes, preserve the evidence and credentials under restricted access. Stop the relays on the client host.

```bash
# Client host
systemctl --user stop p0-alpha-{0,1,2} p0-beta-{0,1}
```

Close the dedicated tunnel. On the GPU host stop the three coordinators.

```bash
systemctl --user stop p0-lane{0,1,2}
```

### Separate Silver campaign

The [Silver preparation steps](public8288-devnet.en.md#prepare-the-concurrent-silver-test) describe the independent 2-second network. Use the RC3 Silver source pins above. Keep its identities, signing guards and receipts separate. The v6 runtime archive does not include the protocol 9 service. The previous [T4 service trial](../reviews/t4-matrix/STATUS.md) sent synthetic Silver requests. A live VC and finalized Silver ledger are required for mixed acceptance.

A later mixed trial requires a fresh campaign, only lanes 0 and 1, four paired Sidecars, and the separate Silver VM with protocol 9 on GPU 3. Use one UTC `gpu-t4` trace with `-i 0,1,3` and `qualification.py --gpu-layout gcp-t4-single`. Never relabel RC2 captures. Require all three 32,768-user streams, Silver duties from genesis, continuous finality and independent client validation before considering public admission. Keep the [historical instructions](public8288-devnet.en.md#public-release-checklist) separate.
