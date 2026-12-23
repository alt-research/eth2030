# Keep the RC3 Public8288 devnet running

For the explorer, use the [Dora upgrade guide for a running public-01 network](public01-dora-upgrade.en.md). Dora can be staged independently while the chain stays online.

**Existing public-01 operators** should follow the [EL and gateway upgrade](public01-el-upgrade.en.md) for the Explorer fixes. Keep the original RC3 checkout and release files.

**Use the EL, Lighthouse BN and Lighthouse VC binaries as services.** Transaction submission is independent. A quiet network continues producing and finalizing blocks. The [finite rehearsal](public8288-rc3.en.md#5-check-the-short-rehearsal) launcher owns its children and stops them when the workload ends. Changing `SILVER_8288_BATCHES`, using `nohup` or restarting `run.py` would still end the trial or create a different chain. The release's `launch.py` stages and verifies a network. It does not supervise processes.

This is an operator runbook for the [RC3 pins and services](public8288-rc3.en.md). It uses two Builders on one Linux client, a GPU host and a centrally provisioned registry of 32 fresh devnet validators. It assumes no public genesis has previously been issued. For an existing network, use the original release, data directories and validator assignments. **Never run the commissioning steps against an existing chain.** The literal paths below refer to the new network created by this guide.

The 1,024-transaction rehearsal remains unqualified. Running a lightly loaded network does not change that result. Keep the public gateway closed during commissioning. Open access only after operator approval, external peer checks and finality verification. These commands were checked against the pinned sources. The offline restart tests do not establish live recovery after a host reboot.

## 1. Keep the infrastructure running

- Use the verified RC3 client build and plan from [Sections 1–4](public8288-rc3.en.md#1-verify-source-on-both-hosts). Keep coordinators 0 and 1, the tunnel to 9445 and 9446, and the four paired Sidecars running. Leave the current GPU tuning in place. Lane 2 and alpha/2 are optional for other trials. The operator nodes do not use them. Do not stop shared services or run a stress trial on these lanes during commissioning.
- Supervise the tunnel independently of the interactive shell. Check each required unit individually on its host. A single `systemctl is-active` call with multiple names can report success when only one is active. Use operator-controlled credentials for persistent service. Keep the approved tenant regions and generation. The two Builders share the same local admission directory.
- On each host check `loginctl show-user "$USER" -p Linger`. If needed, an administrator can enable the persistent user manager with `sudo loginctl enable-linger "$USER"`. The transient systemd services below survive logout with lingering enabled. **After a host reboot, restore the infrastructure and run the resume procedure.** These commands do not install automatic boot units.
- Keep one stable advertised IPv4 address, synchronized clocks and persistent storage. The client must own the advertised P2P ports or have one-to-one forwarding. Keep the Engine, HTTP, beacon, admin, signer and GPU endpoints private. The CPU sets assume 16 vCPUs with siblings eight IDs apart. Check `lscpu -e=CPU,SOCKET,CORE` and adjust whole cores if needed.

| Role | EL P2P TCP/UDP | EL HTTP / Engine | BN TCP / UDP discovery / QUIC UDP | BN HTTP | EL CPUs |
|---|---|---|---|---|---|
| alpha | 30303 | 8545 / 8551 | 9000 / 9000 / 9001 | 5052 | 2,3,10,11 |
| beta | 30304 | 8546 / 8552 | 9010 / 9010 / 9011 | 5053 | 4,5,12,13 |

Reserve 0,1,8,9 for Lighthouse and 6,7,14,15 for the Sidecars and optional traffic. Use the original four-second slots and the paired Builder's 3,000 ms preparation lookahead. The standard new operator allocation has 30M gas. The 30M allocation sets the genesis gas limit. Public-01 follows the pinned Lighthouse default target of 60M. The EL adjusts gradually under the [EIP-1559 bound](https://eips.ethereum.org/EIPS/eip-1559). Leave the genesis and proposer settings unchanged. Control traffic through the sender.

## 2. Set the client environment

Run as the service owner in a fresh Bash session. Use the original paths from RC3 Section 4. Use physical absolute paths without symlinks or trailing slashes. Set `RUN` to the directory actually containing the verified build, plan, TLS and live sockets. They may still be under `run-01` even if later test logs are under `run-02`. Keep `P0_HOME` outside all rehearsal directories. Set the advertised address and fee recipient to the approved values.

```bash
umask 077
export SRC=/srv/src RUN=/srv/p0/run-01
export RC=public8288-v6-20261222-rc3
export ART=/srv/artifacts/$RC
export SILVER_8288_CUDA_BUNDLE="$ART/bundle"
export P0_HOME=/srv/p0/public-01
export EL="$SRC/eth2030" SERVICE="$SRC/leanVM-gpu"
export BUILD="$RUN/build" DEV="$EL/pkg/devnet/public8288"
export S3_TENANT_PLAN="$RUN/plan" S3_TENANT_TLS="$RUN/tls"
export PYTHONPATH="$SERVICE/services/profiles:$DEV"
export S3_CUDA_WORKER=dc7d0f0c0d5c1984dafefcc6d301f204c855c349
export PEER_IP="${PEER_IP:?set the advertised client IPv4 address}"
export FEE_RECIPIENT="${FEE_RECIPIENT:?set the approved 20-byte 0x address}"
```

If the Section 4 SSH tunnel is already supervised, keep it. For a new tunnel use the following command **in place of** the foreground SSH command. Supply the approved SSH alias with known host keys and noninteractive authentication available to the user manager after logout. Keep 9447 only if the direct relay is also deployed.

```bash
systemd-run --user --collect --unit=p0-tunnel -p Restart=on-failure -p RestartSec=5 \
  /usr/bin/ssh -NT -o BatchMode=yes -o ExitOnForwardFailure=yes \
  -o ServerAliveInterval=15 -o ServerAliveCountMax=3 \
  -L 127.0.0.1:9445:127.0.0.1:9445 -L 127.0.0.1:9446:127.0.0.1:9446 \
  -L 127.0.0.1:9447:127.0.0.1:9447 "${GPU_HOST:?set the GPU SSH alias}"
```

## 3. Load the service commands

Save [rc3-operator.sh](rc3-operator.sh) from this same revision using **Download raw file**. Keep it in a private operator directory outside the pinned RC3 checkout. Use Bash 4.4 or later with jq, curl, OpenSSL, systemd, util-linux (including `flock`), Python 3 with SQLite and PyYAML (Ubuntu package `python3-yaml`), and the tools from the build guide. Review the script before sourcing it. It only defines functions. It does not build new clients, modify the tags or run a benchmark.

```bash
python3 -B -c 'import sqlite3, yaml, qualification, tenant_binding'
command -v flock
bash -n ./rc3-operator.sh
source ./rc3-operator.sh
```

## 4. Commission once or resume an existing chain

Run each command separately in the same shell and stop on error. The functions run in fresh Bash processes. Export every input. Reserve the `p0net-*` unit names for this deployment. Only one operator may control the network at a time. The local directory lock does not fence other machines or copied volumes.

### New network only

Approve the [operator allocation and custody model](public8288-devnet.en.md#stage-the-allocation-offline) first. Use an absolute path to the funding file. The funding map uses lowercase 20-byte addresses, decimal wei balances and optional 36-byte public keys for P0 wallets. Do not use Section 5 wallets, signed groups, genesis files or validator keys. Agree a future timestamp with enough time for distribution, review, connection and key unlock. Use a short, new private directory on persistent storage. Run the ceremony on one client only.

```bash
export FUNDING=/srv/p0/approved/funding.json
export GENESIS_TIME="${GENESIS_TIME:?set the agreed future Unix timestamp}"
p0_prepare
```

This starts the two ELs and generates one CL genesis. Keep the printed digest with the ceremony evidence. The release is at `$P0_HOME/release`. Review the validator assignment and compare the allocation, genesis time, block-zero hash and manifest with the operator release. Distribute only the authenticated `release/` directory and approved peer information. Keep `private/`, the two data directories, JWTs and all signing records private. Never accept the local hash printout as independent authorization. For the key assignment, sort the registry by public key bytes. Alpha owns the first 16 and beta owns the remaining 16.

```bash
export MANIFEST_SHA256="${MANIFEST_SHA256:?use the approved release digest}"
p0_start first
```

The script checks the pinned build, the tenant grants, both EL and beacon genesis responses and local peer counts. It validates both key sets before moving keys, then creates one `vc-started` marker per signer before requesting `--init-slashing-protection`. Keep those markers permanently. Check that each VC reports 16 enabled validators and no unlock or slashing errors in Section 5. An active systemd process alone cannot establish this.

### Routine starts and restarts

1. Before a planned reboot, follow [Section 6](#6-controlled-stop). Retain the most recent reviewed `HISTORY_SHA256` outside the VM along with the chain identity, time, last observed heads and per-signer duty records. Retire prior approvals after each startup. Keep the actual private backups separately.
2. Fence all old signer instances, including any VM clones. Mount the original volumes at the original paths. Restore the GPU lanes, tunnel and Sidecars as described below. In a fresh client shell repeat Sections 2 and 3 with the same values. Use the original release authorization and the latest approved stopped-state digest. Skip `p0_prepare` and `p0_start first`.
3. Confirm that all six old `p0net-*` units are gone. Run the commands below, then repeat Section 5 before reopening the gateway.

```bash
export GENESIS_TIME="${GENESIS_TIME:?set the original approved Unix timestamp}"
export MANIFEST_SHA256="${MANIFEST_SHA256:?set the authenticated release digest}"
export HISTORY_SHA256="${HISTORY_SHA256:?set the latest approved stopped-state digest}"
p0_start resume
```

Resume checks both SQLite databases read-only, the exact enabled registry split, the definitions and local keystore paths, the EL and beacon stores and the approved digest before launching either EL. It checks the signing state again before starting either VC. Resume disables key discovery and omits `--init-slashing-protection`. EL and BN services restart on failure. VCs stay running until stopped or failed. A failed signer requires supervised recovery. Alert on any inactive unit or stalled finality.

### Restoring the transport after a reboot

Reuse the installed archive, TLS identities, plan, runtime directory and admission state. Do not repeat the Section 3 identity ceremony. On the GPU host restore `ART` and `CUDA_ROOT="$ART/cuda"`, then run the [Section 4 lane commands](public8288-rc3.en.md#4-start-the-three-remote-lanes) in the original GPU run directory for missing units only. Restore the tunnel before the client relays. For the full three-lane installation, retain all three forwards and repeat the original five-relay commands after a full client reboot. For a paired-only installation, use the first two lanes and the four relays from the Python loop. Skip alpha/2 and the direct socket checks.

RC3 Sidecars bind new socket paths and can leave old socket files behind. **Only after a client reboot with all relays and nodes stopped**, run this check before relaunching the client relays. It moves only abandoned sockets to a private directory. It leaves the shared admission directory intact. A live listener, an unexpected file or an ambiguous result requires investigation.

```bash
python3 -B - <<'PY'
import os, socket, stat, subprocess, tempfile
from pathlib import Path
run = Path(os.environ["RUN"])
units = subprocess.check_output(["systemctl", "--user", "list-units", "--all", "--plain",
    "--no-legend", "--no-pager", "p0net-*", "p0-alpha-*", "p0-beta-*"])
if units.strip():
    raise SystemExit("inspect existing units first")
stale = []
for name, count in (("alpha", 3), ("beta", 2)):
    for i in range(count):
        p = run/"rt"/name/f"{i}.sock"
        if not os.path.lexists(p):
            continue
        if p.resolve() != p or not stat.S_ISSOCK(p.lstat().st_mode):
            raise SystemExit(f"unexpected socket path {p}")
        with socket.socket(socket.AF_UNIX) as probe:
            probe.settimeout(2)
            try:
                probe.connect(str(p))
            except ConnectionRefusedError:
                stale.append(p)
            else:
                raise SystemExit(f"live relay at {p}")
if stale:
    archive = Path(tempfile.mkdtemp(prefix="stopped-relays-", dir=run))
    for p in stale:
        p.rename(archive/(p.parent.name+"-"+p.name))
    print(archive)
PY
```

### Interrupted starts and unplanned failures

- If preparation was interrupted before a complete release was issued, preserve the directory and stop for a ceremony review. Never rerun preparation in place.
- If the release is approved, genesis is still in the future and **neither** VC was attempted, stop any remaining units with `p0_stop`. A partial shutdown returns nonzero without issuing a checkpoint. Verify the units are gone before retrying `p0_start first`. It can complete an interrupted move of the original keys. Once either marker or database exists, do not retry initialization.
- If a signer fails, close the gateway, stop traffic, fence other instances and coordinate a full stop. Run `p0_stop` if units remain. Preserve all logs, volumes and SQLite sidecars. For a failed resume before either VC started, the previous approval is usable only if the state still matches and no process could have signed.
- After a crash or partial shutdown, inspect both stopped sets with `p0_inspect` from the Section 3 shell. This is a **candidate digest only**. Reconcile it with independent signing records, latest backups, release identity and incident logs. Include signatures that might never have reached the chain. A matching old snapshot and old digest cannot prove freshness. Only the operator responsible for custody can approve the reconciled state for `p0_start resume`.
- If either database or marker is missing, a journal or WAL remains, history might have rolled back, or a signer may still exist elsewhere, keep both VCs offline. Preserve the entire original set for operator recovery. Never delete SQLite sidecars, recreate a database, reset a marker or substitute another signer's files. Do not use the chain head alone to reconstruct signing history.

## 5. Check finality and enable light traffic independently

```bash
systemctl --user list-units 'p0net-*'
for name in alpha beta; do
  for role in el bn vc; do
    systemctl --user is-active "p0net-$role-$name.service"
    journalctl --user -u "p0net-$role-$name.service" -n 30 --no-pager
  done
done
for port in 5052 5053; do
  curl -fsS "http://127.0.0.1:$port/eth/v1/node/syncing" | jq .data
  curl -fsS "http://127.0.0.1:$port/eth/v1/beacon/states/head/finality_checkpoints" |
    jq .data.finalized
done
```

Confirm six active services, advancing heads and matching nonzero finalized roots at the same epochs on both BNs. Repeat across at least two finalized advances. Check EL block hashes at a common height, actual `p0dep/1` negotiation, validator duties and peer reachability from another host. A local connection between two nodes on the same VM does not prove external reachability.

Start with zero synthetic traffic. For a first smoke transaction, submit a freshly signed Mode 1 wrapper from the approved funded wallets. The optional sender can offer **one 16-transaction wrapper every eight seconds** (2 transactions per second on average). This is an off-chain sender policy. The four-second slot, admission deadlines, fee rules and consensus checks stay unchanged. Stop on an ambiguous RPC result and reconcile the transaction hashes before retrying. Keep the signed rehearsal corpus separate. Preserve the live sender vault and all signing history across restarts. When the sender exits, all nodes remain up.

```bash
# One submission from the client host. WRAPPER_HEX is one fresh 0x-prefixed wrapper.
p0_rpc 8545 eth_sendDependencyWrapper8288 \
  "$(jq -cn --arg w "${WRAPPER_HEX:?supply a freshly signed wrapper}" '[$w]')" |
  jq -e 'if .error then error(.error.message) else .result end'
```

One existing proof can be reused. To demonstrate fresh GPU aggregation, inspect the coordinator and EL logs for fresh work, the Builder selection and the proof imported by both nodes. A single accepted wrapper does not establish a GPU job. Keep the original performance criteria and failed Section 5 evidence separate.

Publish reviewed EL enodes and CL ENRs only after checking both from outside the VM. Use an independent rate-limited RPC gateway with an explicit method allowlist. Never forward the local HTTP ports directly. Keep `admin`, Engine, BN administration, VC, tunnel and CUDA sockets private. This guide covers chain operation and does not provision DNS, public RPC or firewall rules.

## 6. Controlled stop

Stop the optional sender first. Preserve its vault and reconcile any pending submission on both ELs after recovery, before resuming traffic. Shut down signers before their beacon nodes, then stop the ELs. Keep the release, plan, observer files, validator keys, all databases and journals. Do not use the Section 5 cleanup procedure on live dependencies.

```bash
p0_stop
```

From the Section 3 shell, `p0_stop` stops both VCs, both BNs and both ELs in that order. It leaves the GPU infrastructure running. A complete stop prints per-tenant record counts, latest block slots and attestation target epochs, and a single `HISTORY_SHA256`. The digest covers the release manifest, both JWTs, EL and BN network keys, VC definitions, voting keystores, password files and both slashing databases. It does not hash the full chain stores.

Check for clean exits and compare the records with the last known duties. A pre-genesis database can legitimately have no signatures. Unexpectedly empty or regressed records after live duties require incident review. Retain the reviewed digest off-host and make a consistent encrypted backup of the stopped deployment, including the entire `P0_HOME`. Never copy an active database alone. A failed stop or missing digest requires the interrupted-start procedure.
