# Dora upgrade for the running ETH2030 public-01 devnet

Pull the published Dora RC3.1 image, stage it beside the running explorer, verify it privately, then switch the explorer reverse proxy. This procedure does not restart the ELs, Lighthouse, validators, sender, GPU workers or gateway. Do not run a genesis ceremony, a workload launcher or a signing command.

| Component | Approved source or expected identity |
| --- | --- |
| Dora | [pq8288-devnet-20261223-rc3.1](https://github.com/alt-research/dora/tree/pq8288-devnet-20261223-rc3.1) |
| Source revision | `1a2aaec97e41c96982326a8e1ad427c7e0f6c0ac` |
| GAR digest | `sha256:ca879cc3843b976492685861e0ec4a519522d75c94e830a32c55012197ffb62e` |
| Publication | [Linux amd64 build, smoke test, push and pull by digest](https://github.com/alt-research/dora/actions/runs/51302381231) |
| Lighthouse | RC3 `61e72a585`, Gloas from epoch 0, fork version `0x82880006` |
| EL | Keep the running public-01 `c4b7c49e` pair and existing RPC policy |
| Network | Chain ID `8288002` (`0x7e7702`), profile `eth2030-8288-p0-v6`, four-second slots |
| Candidate | Docker container `dora-public01-1a2aaec9`, private listener `127.0.0.1:18082` |

The [staging script](run-public01-dora.sh) uses the immutable digest. Keep the current RC3 explorer on port 18081 online with its own database. RC3.1 includes [Dora #15](https://github.com/alt-research/dora/pull/15) and [#16](https://github.com/alt-research/dora/pull/16). It checks public v6 Frame IDs with the P0 rules and retains ordinary transaction mismatch warnings. The EL, consensus and signing profiles are unchanged. No Go or Node.js build is required on the deployment host. The [Dora technical notes](https://github.com/alt-research/dora/blob/1a2aaec97e41c96982326a8e1ad427c7e0f6c0ac/docs/PUBLIC8288_RC3.md) describe the supported profile and proof format.

## 1. Choose the deployment path

- **First Dora deployment on an existing chain.** Create the independent explorer below. Keep the public route closed until acceptance.
- **Replacing an existing explorer.** Record its service name, binary or image digest, proxy target, configuration, database paths and indexed head. Take a consistent explorer-only backup using the current deployment's backup procedure. Preserve SQLite sidecars, Pebble and any external database or cache configuration. Keep the old instance and route intact during staging. The new instance reindexes into separate storage. Check that required historical envelopes are still available before switching.
- **Same candidate already installed.** Skip installation. Use the existing instance and run Sections 5–7. Do not initialize another writer on its data.

Use a dedicated explorer host with persistent storage and private read access to both client pairs. The commands assume the reverse proxy is on the explorer host. For a separate host, arrange supervised private forwards to the client's loopback listeners first. Use the following local ports on the explorer host.

| Pair | Lighthouse REST | ETH2030 HTTP |
| --- | --- | --- |
| Alpha | `127.0.0.1:5052` | `127.0.0.1:8545` |
| Beta | `127.0.0.1:5053` | `127.0.0.1:8546` |

The public EL RPC alone cannot deliver signed Lighthouse envelopes. Restrict upstream access to the required read APIs. Never expose Beacon REST, node HTTP, Engine, admin, database or GPU ports publicly. Dora needs no validator files, slashing databases, wallet seeds, sender vault, Engine JWT or GPU credentials.

## 2. Prepare the deployment shell

Use one fresh Bash session as a non-root operator with local Docker access on Linux x86_64. Use a persistent home directory, a local, rootful Docker daemon with host networking, Google Cloud CLI, curl, jq, iproute2, sha256sum, Python 3.9+ with sqlite3 and PyYAML. Check disk space for both indexes. Stop on errors. Use an existing Google Cloud identity with Artifact Registry Reader on the Dora repository.

```bash
set -euo pipefail
umask 077
export REV=1a2aaec97e41c96982326a8e1ad427c7e0f6c0ac
export UNIT=dora-public01-1a2aaec9
export APP="$HOME/$UNIT" BASE=http://127.0.0.1:18082
export EVIDENCE="$APP/evidence"
export PROFILE=eth2030-8288-p0-v6
```

The staging script checks both private client pairs before creating any explorer data. It requires the public-01 genesis identities, v6 Gloas configuration, synced beacon nodes and matching nonzero finalized roots at the same epoch. If the probes straddle an epoch boundary, compare the two nodes and retry once they agree.

## 3. Pull and verify the published image

Obtain the **Dora** `GAR_IMAGE` path from the approved deployment inventory. Its form is `REGION-docker.pkg.dev/PROJECT/REPOSITORY/IMAGE`, without a tag or digest. The repository stores the path privately. Keep the same Docker user for authentication and deployment. If Docker already has a working GAR credential helper, skip the gcloud command.

```bash
export GAR_IMAGE="${GAR_IMAGE:?set the approved Dora GAR image path}"
export DIGEST=sha256:ca879cc3843b976492685861e0ec4a519522d75c94e830a32c55012197ffb62e
export IMAGE="$GAR_IMAGE@$DIGEST"
gcloud auth configure-docker "${GAR_IMAGE%%/*}" --quiet
export SCRIPT="$HOME/run-public01-dora-$REV.sh"
curl -fsSL --max-time 60 \
  https://raw.githubusercontent.com/alt-research/eth2030/6a2ab25e2d571c95004a3bb34bdc84d52885cc5d/docs/operations/run-public01-dora.sh \
  -o "$SCRIPT"
printf '%s  %s\n' 42924800701302e4f2a00e67207d9fb4b02c5394769c64234bb170dea91c5a6f "$SCRIPT" | sha256sum -c -
bash "$SCRIPT" verify
```

The script pulls only the pinned digest, verifies Linux amd64, the source revision and the public v6 profile, then runs the CLI help command without networking. If a pull fails, check the reader identity and repository path. Do not substitute a mutable tag, `latest` or the old RC2 image.

## 4. Stage the private container

```bash
bash "$SCRIPT" stage
test "$(docker inspect --format '{{.Config.Image}}' "$UNIT")" = "$IMAGE"
docker inspect --format '{{.State.Status}} {{.RestartCount}}' "$UNIT"
docker logs --tail 100 "$UNIT"
curl -fsS --retry 12 --retry-connrefused --retry-delay 5 "$BASE/pqc" >/dev/null
```

Staging checks the pinned default YAML checksum, generates the complete configuration, and starts a new candidate using host networking for the two private client pairs. HTTP binds to loopback. The configuration is mounted read-only. The container writes SQLite and Pebble under `$APP/data`. The script refuses an occupied listener, existing container or existing candidate directory. Preserve those files on retries. Use `docker start "$UNIT"` for an existing stopped candidate after diagnosing the stop. Keep the original deployment and its storage intact.

Wait for both indexers to advance and check the logs for endpoint errors or missing envelopes. The candidate uses SIGINT for shutdown. Automatic restarts stay disabled until acceptance. If using private forwards, arrange their recovery after a host reboot.

## 5. Compare the same finalized slot on both client pairs

Run this independent comparison on a validation host with Git, Go 1.26.11, a C compiler and the same private client listeners. This tests the two upstream pairs without installing build tools in the container. Clone once and reuse the verified checkout for subsequent slots.

Choose a recent finalized, nonempty slot from the existing 16-transaction sender. Use its **beacon slot**, which can differ from the EL block number. Set `SLOT` to its decimal number in the deployment shell before running this block. Choose a slot strictly before the finalized checkpoint on both BNs. The historical example `15711` is useful only if both sides still retain its envelope. Use a fresh slot after the EL upgrade for release acceptance.

```bash
set -euo pipefail
export REV=1a2aaec97e41c96982326a8e1ad427c7e0f6c0ac
export SRC="$HOME/dora-check-$REV"
if [[ ! -d "$SRC" ]]; then
  git clone --branch pq8288-devnet-20261223-rc3.1 --depth 1 --recurse-submodules \
    https://github.com/alt-research/dora.git "$SRC"
fi
cd "$SRC"
test "$(git rev-parse HEAD)" = "$REV"
test "$(git -C go-eth2-client rev-parse HEAD)" = 79989d2591dc7a964990097a1e048db49d4d3890
test "$(git -C pq-go-eth2-client rev-parse HEAD)" = 10a1cbd13eef796e77fccca1f9ab8cda7f0adaec
export SLOT="${SLOT:?set a finalized nonempty beacon slot}"
[[ "$SLOT" =~ ^[0-9]+$ ]]
for i in 0 1; do
  DORA_RC3_BEACON_URL="http://127.0.0.1:$((5052+i))" \
  DORA_RC3_EL_URL="http://127.0.0.1:$((8545+i))" \
  DORA_RC3_SLOT="$SLOT" \
  go test -mod=readonly -count=1 -v ./services -run '^TestPublic01LiveEnvelope$' |
    tee "live-$SLOT-$i.log"
  grep -q -- '--- PASS: TestPublic01LiveEnvelope' "live-$SLOT-$i.log"
done
grep 'slot=.*proofHash=' "live-$SLOT-"*.log
```

Require identical beacon root, EL hash, RLP size, transaction count, claim count, proof length and proof hash. The test compares Lighthouse JSON with SSZ. Stop if either test skips. Both upgraded EL summaries must match. Treat an unavailable summary as an incomplete check.

## 6. Verify what the explorer serves

Return to the deployment shell with the same decimal `SLOT` exported. Wait until Dora has indexed the selected slot. Use its canonical beacon root for every lookup. The following checks assume the regular 16-transaction batch. Do not apply those counts to a mixed-mode test block.

```bash
cd "$EVIDENCE"
export SLOT="${SLOT:?set the same validated beacon slot}"
ROOT=$(curl -fsS "http://127.0.0.1:5052/eth/v1/beacon/headers/$SLOT" |
  jq -er 'select(.data.canonical == true) | .data.root')
[[ "$ROOT" =~ ^0x[0-9a-fA-F]{64}$ ]]
curl -fsS "$BASE/pqc" >/dev/null
curl -fsS "$BASE/slot/$ROOT/pqc?format=json" -o "view-$SLOT.json"
jq -e --arg r "$ROOT" --arg p "$PROFILE" --argjson s "$SLOT" '
  .profile == $p and .root == $r and .slot == $s and .finalized == true and
  .orphaned == false and .payload_available == true and .payload_canonical == "canonical" and
  .aggregation.status == "aggregate" and .aggregation.transaction_count == 16 and
  .aggregation.claim_count == 16 and .aggregation.proof_bytes > 0 and
  .commitments.status == "match" and
  .aggregation.proof_hash == .commitments.committed_proof_hash and
  .aggregation.dependencies_hash == .commitments.committed_dependencies_hash
' "view-$SLOT.json"
curl -fsS "$BASE/slot/$ROOT/pqc/proof" -o "proof-$SLOT.bin"
curl -fsS -H 'Accept: application/json' \
  "http://127.0.0.1:5052/eth/v1/beacon/execution_payload_envelopes/$ROOT" \
  -o "envelope-$SLOT.json"
python3 - <<'PY'
import json, os, pathlib
slot = os.environ["SLOT"]
view = json.loads(pathlib.Path(f"view-{slot}.json").read_text())
msg = json.loads(pathlib.Path(f"envelope-{slot}.json").read_text())["data"]["message"]
proof = pathlib.Path(f"proof-{slot}.bin").read_bytes()
raw = msg["payload"]["dependency_proof"]
if not (msg["beacon_block_root"] == view["root"] and
        msg["payload"]["block_hash"] == view["execution_hash"] and
        raw.startswith("0x") and proof == bytes.fromhex(raw[2:]) and
        len(proof) == view["aggregation"]["proof_bytes"] > 0):
    raise SystemExit("Dora and Lighthouse disagree")
print("Matched", view["execution_hash"], len(proof), "proof bytes")
PY
jq -e '.commitments.public_summary == "match"' "view-$SLOT.json"
bash "$SCRIPT" check "$SLOT"
```

The final command opens the candidate SQLite database in read-only mode. It compares all 16 indexed transaction hashes in receipt order against the finalized envelope at the selected root and requires zero reverts. It scans the retained candidate logs for re-encoding mismatches, unverifiable P0 IDs and EL block processing failures. Let indexing catch up if the rows are missing. Investigate any mismatch before cutover.

Open `/pqc`, `/slot/<beacon-root>/pqc` and a linked `/tx/<transaction-hash>` through the candidate. Confirm the BLS consensus context, v6 proof details, transaction frames and proof download. A negative byte delta means the proof adds overhead for this batch. Dora compares commitments. It does not independently verify the aggregate signature or measure GPU execution time.

## 7. Switch traffic and retain rollback

1. Verify matching finalized roots again after two further epoch advances. Repeat Sections 5–6 on a second fresh nonempty finalized slot, including the transaction index check. Check representative older pages and required history on the candidate.
2. Save the existing proxy configuration. Route only the explorer hostname to `http://127.0.0.1:18082` through the existing TLS reverse proxy. Validate its configuration, reload it and repeat the page and proof checks through the public URL. Keep the EL RPC hostname and method allowlist separate.
3. Enable restarts with `docker update --restart unless-stopped "$UNIT"` and verify Docker starts at boot. Confirm `docker inspect --format '{{.HostConfig.RestartPolicy.Name}}' "$UNIT"` returns `unless-stopped`. Retain the previous explorer, its database backup and the new build digest, logs, slot roots and comparison results until acceptance is signed off.

### Rollback

Restore the previous reverse-proxy target first (normally `127.0.0.1:18081` for RC3). For a first deployment, close the new route. Then run `docker update --restart=no "$UNIT"` followed by `docker stop --time 120 "$UNIT"`. Preserve the candidate logs and data for investigation. Restart the old explorer only with its own compatible database if it was stopped. Do not downgrade a binary against migrated data or restore a chain or signer snapshot.

| Symptom | Operator action |
| --- | --- |
| Empty page or HTTP 404 | Check indexing progress, selected beacon root and Lighthouse envelope retention. Retry a recent finalized slot. |
| HTTP 409, inconsistent proof or root | Keep the route closed. Compare both client pairs and the same canonical beacon root. |
| Summary unavailable or -32601 | Check the two private EL endpoints and their deployed revision. The public allowlist alone cannot upgrade an EL. |
| No transactions under safe or finalized | Check the upgraded EL by immutable hash and height. Complete the EL acceptance procedure before publishing. |
| Existing SQLite or Pebble lock | Stop the candidate and inspect its paths. Never delete a lock or database to force startup. |

## 8. Verify GPU Lane 1 independently

A quiet Lane 1 is possible when the Sender uses alpha/0 and the Builder can reuse an exact proof. Check Lane 1 with one recursive selection and correlate it with the GPU host. Keep both ELs, both Lighthouse nodes, all validators, Sender, tunnel, Sidecars and GPU workers running. Do not run a workload launcher or create a new identity.

**GPU host, before the probe.** Run as the service owner. Save the invocation and the pre-probe counters. The expected worker is a child of the coordinator. Match its PID to the physical GPU UUID reported by NVIDIA. An idle utilization reading is inconclusive.

```bash
set -euo pipefail
systemctl --user is-active --quiet p0-lane1
inv=$(systemctl --user show p0-lane1 -p InvocationID --value)
test -n "$inv"
systemctl --user status p0-lane1 --no-pager --lines=0
journalctl --user "_SYSTEMD_INVOCATION_ID=$inv" -o cat --no-pager |
  awk '/ready profile=6 backend=cuda|listening 127[.]0[.]0[.]1:9446/ {print}'
nvidia-smi --query-gpu=index,uuid,name,temperature.gpu,ecc.errors.uncorrected.volatile.total --format=csv
nvidia-smi --query-compute-apps=gpu_uuid,pid,process_name,used_gpu_memory --format=csv
journalctl --user "_SYSTEMD_INVOCATION_ID=$inv" -n 20 --no-pager
since=$(date -u '+%Y-%m-%d %H:%M:%S UTC')
```

**Client host, once.** Use the active plan directory, which can differ from the latest rehearsal directory. The default uses the original Section 4 paths. Set `EL` to a clean RC3 source checkout. This command only builds the diagnostic. It never replaces an installed binary. Run during a quiet period with spare Sidecar capacity.

```bash
set -euo pipefail
export EL="${EL:-/srv/src/eth2030}" RUN="${RUN:-/srv/p0/run-01}"
for unit in p0-tunnel p0-beta-1; do systemctl --user is-active --quiet "$unit"; done
test -S "$RUN/rt/beta/1.sock"
test -r "$RUN/plan/plan.json"
test -r "$RUN/build/n.nupkg"
(
  cd "$EL/pkg"
  case "$(git rev-parse HEAD)" in
    cfdf6b87b02db566d089439c00c1a5733a4f7101|c4b7c49ee9a40c4291736555cf913266d01d35df) ;;
    *) echo "Use the pinned RC3 or public-01 EL source checkout" >&2; exit 1 ;;
  esac
  test -z "$(git status --porcelain -- go.mod go.sum core/public8288)"
  work=$(mktemp -d)
  trap 'rm -f "$work/lanecheck.go"; rmdir "$work"' EXIT
  curl -fsSL --max-time 60 \
    https://raw.githubusercontent.com/alt-research/eth2030/6de97bb6e4166d489514ec7a01a2b07f927e220c/pkg/devnet/public8288/lanecheck/main.go \
    -o "$work/lanecheck.go"
  printf '%s  %s\n' 2a3842938f40cc75579b9f178184b472896e6cb1ce4caacbedd7f3d1fa046fa5 "$work/lanecheck.go" | sha256sum -c -
  GOMAXPROCS=2 go run -mod=readonly "$work/lanecheck.go" -run "$RUN"
)
```

The probe sends a strict 15-of-16 selection from the pinned v6 readiness vector to beta/1 over AGG3. It creates no signatures, sends no transactions and uses no proof cache. Require `lane=1 verified=true claims=15`, a positive tree count, a nonempty proof and its SHA-256. The local v6 verifier checks both the original and returned proofs. An error or timeout requires investigation before another attempt.

**GPU host, in the same shell as the first step.**

```bash
systemctl --user is-active --quiet p0-lane1
test "$inv" = "$(systemctl --user show p0-lane1 -p InvocationID --value)"
journalctl --user "_SYSTEMD_INVOCATION_ID=$inv" --since "$since" --no-pager -o short-iso
nvidia-smi --query-compute-apps=gpu_uuid,pid,process_name,used_gpu_memory --format=csv
```

Require fresh CUDA counter growth from the same Lane 1 worker during the probe. Check for a worker PID change, fallback, new device errors or failed jobs. Record the UTC window, GPU UUID, worker PID, before/after counters and client proof summary. If the counters are missing or the route cannot be attributed, report the physical GPU check as unconfirmed. Do not restart a service to collect evidence.
