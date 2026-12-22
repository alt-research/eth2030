# Keep the RC3 Public8288 devnet running

**Use the EL, Lighthouse BN and Lighthouse VC binaries as services.** Transaction submission is independent. A quiet network continues producing and finalizing blocks. The Section 5 launcher owns its children and stops them when the workload ends. Changing `SILVER_8288_BATCHES`, using `nohup` or restarting `run.py` would still end the trial or create a different chain. The release's `launch.py` stages and verifies a network. It does not supervise processes.

This is an operator runbook for the [RC3 pins and services](public8288-rc3.en.md). It uses two Builders on one Linux client, a GPU host and a centrally provisioned registry of 32 fresh devnet validators. It assumes no public genesis has previously been issued. For an existing network, use the original release, data directories and validator assignments. **Never run the commissioning steps against an existing chain.** The literal paths below refer to the new network created by this guide.

The 1,024-transaction rehearsal remains unqualified. Running a lightly loaded network does not change that result. Keep the public gateway closed during commissioning. Open access only after operator approval, external peer checks and finality verification. These commands were checked against the pinned sources. A live operator deployment has not been verified.

## 1. Keep the infrastructure running

- Use the verified RC3 client build and plan from [Sections 1–4](public8288-rc3.en.md#1-verify-source-on-both-hosts). Keep coordinators 0 and 1, the tunnel to 9445 and 9446, and the four paired Sidecars running. Leave the current GPU tuning in place. Lane 2 and alpha/2 are optional for other trials. The operator nodes do not use them. Do not stop shared services or run a stress trial on these lanes during commissioning.
- Supervise the tunnel independently of the interactive shell. Check `systemctl --user is-active p0-tunnel p0-alpha-{0,1} p0-beta-{0,1}` on the client if those unit names are in use. Check `systemctl --user is-active p0-lane{0,1}` on the GPU host. Use operator-controlled credentials for persistent service. Keep the approved tenant regions and generation. The two Builders share the same local admission directory.
- On each host check `loginctl show-user "$USER" -p Linger`. If needed, an administrator can enable the persistent user manager with `sudo loginctl enable-linger "$USER"`. The transient systemd services below survive logout with lingering enabled. **After a host reboot, restore the infrastructure and run the resume procedure.** These commands do not install automatic boot units.
- Keep one stable advertised IPv4 address, synchronized clocks and persistent storage. The client must own the advertised P2P ports or have one-to-one forwarding. Keep the Engine, HTTP, beacon, admin, signer and GPU endpoints private. The CPU sets assume 16 vCPUs with siblings eight IDs apart. Check `lscpu -e=CPU,SOCKET,CORE` and adjust whole cores if needed.

| Role | EL P2P TCP/UDP | EL HTTP / Engine | BN TCP / UDP discovery / QUIC UDP | BN HTTP | EL CPUs |
|---|---|---|---|---|---|
| alpha | 30303 | 8545 / 8551 | 9000 / 9000 / 9001 | 5052 | 2,3,10,11 |
| beta | 30304 | 8546 / 8552 | 9010 / 9010 / 9011 | 5053 | 4,5,12,13 |

Reserve 0,1,8,9 for Lighthouse and 6,7,14,15 for the Sidecars and optional traffic. Use the original four-second slots and the paired Builder's 3,000 ms preparation lookahead. The standard new operator allocation has 30M gas. Gas limit is a genesis choice. It is not a live rate limiter.

## 2. Set the client environment

Run as the service owner. Start with the RC3 Section 4 shell. Set `RUN` to the directory actually containing the verified build, plan, TLS and live sockets. They may still be under `run-01` even if later test logs are under `run-02`. Keep `P0_HOME` outside all rehearsal directories. Set the advertised address and fee recipient to the approved values.

```bash
export RUN=/srv/p0/run-02
export P0_HOME=/srv/p0/public-01
export EL="$SRC/eth2030" SERVICE="$SRC/leanVM-gpu"
export BUILD="$RUN/build" DEV="$EL/pkg/devnet/public8288"
export S3_TENANT_PLAN="$RUN/plan" S3_TENANT_TLS="$RUN/tls"
export PYTHONPATH="$SERVICE/services/profiles:$DEV"
export S3_CUDA_WORKER=dc7d0f0c0d5c1984dafefcc6d301f204c855c349
export PEER_IP="${PEER_IP:?set the advertised client IPv4 address}"
export FEE_RECIPIENT="${FEE_RECIPIENT:?set the approved 20-byte 0x address}"
```

## 3. Load the service commands

Save [rc3-operator.sh](rc3-operator.sh) from this same revision using **Download raw file**. Keep it in a private operator directory outside the pinned RC3 checkout. Use Bash 4.4 or later with jq, curl, OpenSSL, systemd and the tools from the build guide. Review the script before sourcing it. It only defines functions. It does not build new clients, modify the tags or run a benchmark.

```bash
bash -n ./rc3-operator.sh
source ./rc3-operator.sh
```

## 4. Commission once or resume an existing chain

Run each command separately in the same shell and stop on error. Do not invoke the functions inside conditional commands or pipelines that suppress Bash error handling. Inspect partial starts before retrying.

### New network only

Approve the [operator allocation and custody model](public8288-devnet.en.md#stage-the-allocation-offline) first. Use an absolute path to the funding file. The funding map uses lowercase 20-byte addresses, decimal wei balances and optional 36-byte public keys for P0 wallets. Do not use Section 5 wallets, signed groups, genesis files or validator keys. Agree a future timestamp with enough time for distribution, review, connection and key unlock. Use a short, new private directory on persistent storage. Run the ceremony on one client only.

```bash
export FUNDING=/srv/p0/approved/funding.json
export GENESIS_TIME="${GENESIS_TIME:?set the agreed future Unix timestamp}"
p0_prepare
```

This starts the two ELs and generates one CL genesis. Review the validator assignment and compare the allocation, genesis time, block-zero hash and manifest with the operator release. Distribute only the authenticated `release/` directory and approved peer information. Keep `private/`, the two data directories, JWTs and all signing records private. Never accept the local hash printout as independent authorization.

```bash
export MANIFEST_SHA256="${MANIFEST_SHA256:?use the approved release digest}"
p0_start first
```

This starts both BNs, checks both genesis responses and peer counts, then moves the 32 new keystores and secrets into disjoint sets of 16. Initial VC services use `--init-slashing-protection` once and disable automatic restart. They keep running after initialization. If a first start fails, inspect both databases and the assignment before recovery. Never delete a start marker or repeat initialization to work around an error.

### Routine starts and restarts

After a controlled shutdown or reboot, restore both GPU lanes, the tunnel and four Sidecars. Restore Section 2 shell variables, the original `GENESIS_TIME` and the authenticated `MANIFEST_SHA256`. Confirm all old signing processes are fenced and the two complete data volumes are mounted. Use the same absolute paths. Run the following commands from the operator directory.

```bash
source ./rc3-operator.sh
p0_start resume
```

Routine starts reuse both JWTs, the approved release, EL data, beacon stores, validator assignments and slashing databases. They omit `--init-slashing-protection` and use systemd restart on failure. Do not call `p0_prepare`, regenerate keys or point an existing signer at a fresh data directory. For a partial outage, leave healthy signers alone and reconcile the failed unit with its original state before starting it. Avoid running both lifecycle commands for the same chain.

## 5. Check finality and enable light traffic independently

```bash
systemctl --user list-units 'p0net-*'
journalctl --user -u p0net-el-alpha -u p0net-bn-alpha -u p0net-vc-alpha -n 50 --no-pager
for port in 5052 5053; do
  curl -fsS "http://127.0.0.1:$port/eth/v1/node/syncing" | jq .data
  curl -fsS "http://127.0.0.1:$port/eth/v1/beacon/states/head/finality_checkpoints" |
    jq .data.finalized
done
```

Confirm six active services, advancing heads and matching nonzero finalized roots at the same epochs on both BNs. Repeat across at least two finalized advances. Check EL block hashes at a common height, actual `p0dep/1` negotiation, validator duties and peer reachability from another host. A local connection between two nodes on the same VM does not prove external reachability.

Start with zero synthetic traffic. For a first smoke transaction, submit a freshly signed Mode 1 wrapper from the approved funded wallets. The optional sender can offer **one 16-transaction wrapper every eight seconds** (2 transactions per second on average). This is an off-chain sender policy. The four-second slot, admission deadlines, fee rules and consensus checks stay unchanged. Stop on an ambiguous RPC result and reconcile the transaction hashes before retrying. Never cycle the Section 5 corpus or reuse signature state. When the sender exits, all nodes remain up.

```bash
# One submission from the client host. WRAPPER_HEX is one fresh 0x-prefixed wrapper.
p0_rpc 8545 eth_sendDependencyWrapper8288 \
  "$(jq -cn --arg w "${WRAPPER_HEX:?supply a freshly signed wrapper}" '[$w]')" |
  jq -e 'if .error then error(.error.message) else .result end'
```

One existing proof can be reused. To demonstrate fresh GPU aggregation, inspect the coordinator and EL logs for fresh work, the Builder selection and the proof imported by both nodes. A single accepted wrapper does not establish a GPU job. Keep the original performance criteria and failed Section 5 evidence separate.

Publish reviewed EL enodes and CL ENRs only after checking both from outside the VM. Use an independent rate-limited RPC gateway with an explicit method allowlist. Never forward the local HTTP ports directly. Keep `admin`, Engine, BN administration, VC, tunnel and CUDA sockets private. This guide covers chain operation and does not provision DNS, public RPC or firewall rules.

## 6. Controlled stop

Stop the optional sender first. Shut down signers before their beacon nodes, then stop the ELs. Keep the release, plan, observer files, validator keys, all databases and journals. Do not use the Section 5 cleanup procedure on live dependencies.

```bash
systemctl --user stop p0net-vc-{alpha,beta}.service
systemctl --user stop p0net-bn-{alpha,beta}.service
systemctl --user stop p0net-el-{alpha,beta}.service
```
