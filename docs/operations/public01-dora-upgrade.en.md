# Dora upgrade for the running ETH2030 public-01 devnet

Deploy the RC3 explorer beside the running network, verify it privately, then switch the explorer reverse proxy. This procedure does not restart the ELs, Lighthouse, validators, sender, GPU workers or gateway. Do not run a genesis ceremony, a workload launcher or a signing command.

| Component | Approved source or expected identity |
| --- | --- |
| Dora | [alt-research/dora, eth2030 branch, PR #14](https://github.com/alt-research/dora/pull/14), commit `e537af0ef3d9992ac693fdacc05d01ccffd81858` |
| Lighthouse | RC3 `61e72a585`, Gloas from epoch 0, fork version `0x82880006` |
| EL | Existing RC3 `cfdf6b87` for staging. Use [the separate EL upgrade procedure](https://github.com/alt-research/eth2030/blob/202934a400e39688b99170a2f0bfdfd1e928c72a/docs/operations/public01-el-upgrade.en.md) for the full Explorer RPC at `c4b7c49e` |
| Network | Chain ID `8288002` (`0x7e7702`), profile `eth2030-8288-p0-v6`, four-second slots |
| Candidate | Linux amd64, systemd unit `dora-public01-e537af0e.service`, private listener `127.0.0.1:18080` |

This guide uses a source build because a published RC3 Dora image digest has not been confirmed. Do not deploy the December 9 RC2 image for this network. The [Dora technical notes](https://github.com/alt-research/dora/blob/e537af0ef3d9992ac693fdacc05d01ccffd81858/docs/PUBLIC8288_RC3.md) describe the supported profile and proof format.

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

## 2. Verify the running chain

Run in a fresh Bash shell as the deployment operator with sudo. Keep this shell for the remaining steps. Use Git, Go 1.26.11, Node.js 22 with npm, a C compiler and build tools, Python 3 with PyYAML, curl, jq, iproute2 and systemd. Check disk space for a second index and the rollback copy. Stop on errors and confirm the current network identity before installing anything.

```bash
set -euo pipefail
umask 077
export REV=e537af0ef3d9992ac693fdacc05d01ccffd81858
export SRC="$HOME/dora-src-$REV"
export UNIT=dora-public01-e537af0e
export APP="/opt/$UNIT" DATA="/var/lib/$UNIT"
export BASE=http://127.0.0.1:18080
export PROFILE=eth2030-8288-p0-v6
export GENESIS=0x877c98ab8270e784505e0b135bba22b1d0db6b12bdd31f3054c18a7e26fecffd
export VALIDATORS=0x333df897d846f16a4ea7862754dfb0b89934def29c41d607b99dfe8a799936f0

rpc() {
  curl -fsS --max-time 15 -H 'Content-Type: application/json' \
    --data "$(jq -cn --arg m "$2" --argjson p "$3" \
      '{jsonrpc:"2.0",id:1,method:$m,params:$p}')" "http://127.0.0.1:$1" |
    jq -e 'if .error then error(.error.message) else .result end'
}

for i in 0 1; do
  bn="http://127.0.0.1:$((5052+i))"
  el=$((8545+i))
  curl -fsS "$bn/eth/v1/beacon/genesis" |
    jq -e --arg root "$VALIDATORS" '.data | .genesis_validators_root == $root and (.genesis_time|tonumber) == 1797945763'
  curl -fsS "$bn/eth/v1/config/spec" |
    jq -e --arg p "$PROFILE" '.data | .CONSENSUS_PROFILE == $p and .GLOAS_FORK_VERSION == "0x82880006" and
      (.GLOAS_FORK_EPOCH|tonumber) == 0 and (.DEPOSIT_CHAIN_ID|tonumber) == 8288002 and
      (.DEPOSIT_NETWORK_ID|tonumber) == 8288002'
  curl -fsS "$bn/eth/v1/node/syncing" | jq -e '.data.is_syncing == false'
  curl -fsS "$bn/eth/v1/beacon/states/head/finality_checkpoints" | jq -e '.data.finalized'
  rpc "$el" eth_chainId '[]' | jq -e '. == "0x7e7702"'
  rpc "$el" eth_getBlockByNumber '["0x0",false]' | jq -e --arg g "$GENESIS" '.hash == $g'
done
```

Compare the two finalized roots at the same epoch. If the probes cross an epoch boundary, repeat them. Require matching nonzero roots and advancing finality. Resolve any identity or synchronization mismatch before continuing.

## 3. Build the exact Dora revision

Build as the operator outside the live data directories. Keep the source and test dependencies until acceptance is complete.

```bash
test ! -e "$SRC"
git clone --no-checkout --branch eth2030 https://github.com/alt-research/dora.git "$SRC"
cd "$SRC"
git checkout --detach "$REV"
test "$(git rev-parse HEAD)" = "$REV"
git submodule update --init --recursive
test "$(git -C go-eth2-client rev-parse HEAD)" = 79989d2591dc7a964990097a1e048db49d4d3890
test "$(git -C pq-go-eth2-client rev-parse HEAD)" = 10a1cbd13eef796e77fccca1f9ab8cda7f0adaec
go version
node --version
(cd ui-package && npm ci && npm run build)
go test -mod=readonly -count=1 ./...
mkdir -p bin
CGO_ENABLED=1 go build -mod=readonly -buildvcs=true \
  -ldflags "-X github.com/ethpandaops/dora/utils.BuildVersion=$REV" \
  -o bin/dora-explorer ./cmd/dora-explorer
go version -m bin/dora-explorer | grep -F "vcs.revision=$REV"
sha256sum bin/dora-explorer
```

Record the binary digest and build logs. The default Go suite skips the live envelope test without explicit endpoints. Section 5 runs it separately.

## 4. Install a persistent candidate

Use a fresh directory and service account. The commands deliberately stop if a candidate already exists. Use the same deployment shell and keep the source checkout on the build host. The candidate has its own SQLite, Pebble and in-memory cache. A custom Dora configuration replaces the defaults, so generate it from the full pinned YAML file.

```bash
cd "$SRC"
test ! -e "$APP"
test ! -e "$DATA"
test ! -e "/etc/systemd/system/$UNIT.service"
test -z "$(ss -H -ltn 'sport = :18080')"
if ! id dora-public01 >/dev/null 2>&1; then
  sudo useradd --system --user-group --no-create-home --shell /usr/sbin/nologin dora-public01
fi
sudo install -d -m 0755 "$APP"
sudo install -d -o dora-public01 -g dora-public01 -m 0750 "$DATA"
sudo install -m 0755 bin/dora-explorer "$APP/dora-explorer"
cmp bin/dora-explorer "$APP/dora-explorer"
python3 - <<'PY'
import os, pathlib, yaml
cfg = yaml.safe_load(pathlib.Path("config/default.config.yml").read_text())
data = pathlib.Path(os.environ["DATA"])
cfg["chain"] = dict(cfg.get("chain") or {}, displayName="ETH2030 public-01")
cfg["server"].update(host="127.0.0.1", port="18080")
cfg["frontend"].update(enabled=True, siteName="ETH2030 public-01",
                       publicRpcUrl="https://eth2030-rpc.alt.technology",
                       debug=False, pprof=False, showSensitivePeerInfos=False)
cfg["api"]["enabled"] = True
cfg["rpcProxy"]["enabled"] = False
for key, port in (("beaconapi", 5052), ("executionapi", 8545)):
    cfg[key]["endpoints"] = [
        dict(name=name, url=f"http://127.0.0.1:{port+i}")
        for i, name in enumerate(("alpha", "beta"))]
cfg["beaconapi"].update(redisCacheAddr="", redisCachePrefix="public01-e537af0e")
cfg["executionIndexer"]["enabled"] = True
cfg["database"]["engine"] = "sqlite"
cfg["database"]["sqlite"]["file"] = str(data / "explorer.sqlite")
cfg["blockDb"]["engine"] = "pebble"
cfg["blockDb"]["pebble"]["path"] = str(data / "blocks.peb")
with open("bin/public01.yaml", "x") as f:
    yaml.safe_dump(cfg, f, sort_keys=False)
PY
sudo install -o root -g dora-public01 -m 0640 bin/public01.yaml "$APP/public01.yaml"
sudo tee "/etc/systemd/system/$UNIT.service" >/dev/null <<EOF
[Unit]
Description=ETH2030 public-01 Dora $REV
Wants=network-online.target
After=network-online.target

[Service]
User=dora-public01
Group=dora-public01
WorkingDirectory=$DATA
ExecStart=$APP/dora-explorer --config $APP/public01.yaml
Restart=on-failure
RestartSec=10
KillSignal=SIGINT
TimeoutStopSec=120
UMask=0027
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
EOF
sudo systemd-analyze verify "/etc/systemd/system/$UNIT.service"
sudo systemctl daemon-reload
sudo systemctl start "$UNIT"
sudo systemctl is-active "$UNIT"
sudo journalctl -u "$UNIT" -n 100 --no-pager
```

Wait for Beacon and execution indexing to advance. Inspect logs for endpoint errors, chain mismatches, database locks and missing payloads. If the endpoints use local forwarders, ensure they are supervised and available after reboot before enabling the explorer at boot.

## 5. Compare the same finalized slot on both client pairs

Choose a recent finalized, nonempty slot from the existing 16-transaction sender. Use its **beacon slot**, which can differ from the EL block number. Set `SLOT` to its decimal number in the deployment shell before running this block. Choose a slot strictly before the finalized checkpoint on both BNs. The historical example `15711` is useful only if both sides still retain its envelope. Use a fresh slot after the EL upgrade for release acceptance.

```bash
cd "$SRC"
export SLOT="${SLOT:?set a finalized nonempty beacon slot}"
[[ "$SLOT" =~ ^[0-9]+$ ]]
for i in 0 1; do
  DORA_RC3_BEACON_URL="http://127.0.0.1:$((5052+i))" \
  DORA_RC3_EL_URL="http://127.0.0.1:$((8545+i))" \
  DORA_RC3_SLOT="$SLOT" \
  go test -mod=readonly -count=1 -v ./services -run '^TestPublic01LiveEnvelope$' |
    tee "bin/live-$SLOT-$i.log"
  grep -q -- '--- PASS: TestPublic01LiveEnvelope' "bin/live-$SLOT-$i.log"
done
grep 'slot=.*proofHash=' "bin/live-$SLOT-"*.log
```

Require identical beacon root, EL hash, RLP size, transaction count, claim count, proof length and proof hash. The test compares Lighthouse JSON with SSZ. Stop if either test skips. The old EL can report `pre-upgrade EL summary unavailable`. That is acceptable for private staging only. After the EL upgrade both summaries must match.

## 6. Verify what the explorer serves

Wait until Dora has indexed the selected slot. Use its canonical beacon root for every lookup. The following checks assume the regular 16-transaction batch. Do not apply those counts to a mixed-mode test block.

```bash
cd "$SRC"
ROOT=$(curl -fsS "http://127.0.0.1:5052/eth/v1/beacon/headers/$SLOT" |
  jq -er 'select(.data.canonical == true) | .data.root')
[[ "$ROOT" =~ ^0x[0-9a-fA-F]{64}$ ]]
curl -fsS "$BASE/pqc" >/dev/null
curl -fsS "$BASE/slot/$ROOT/pqc?format=json" -o "bin/view-$SLOT.json"
jq -e --arg r "$ROOT" --arg p "$PROFILE" --argjson s "$SLOT" '
  .profile == $p and .root == $r and .slot == $s and .finalized == true and
  .orphaned == false and .payload_available == true and .payload_canonical == "canonical" and
  .aggregation.status == "aggregate" and .aggregation.transaction_count == 16 and
  .aggregation.claim_count == 16 and .aggregation.proof_bytes > 0 and
  .commitments.status == "match" and
  .aggregation.proof_hash == .commitments.committed_proof_hash and
  .aggregation.dependencies_hash == .commitments.committed_dependencies_hash
' "bin/view-$SLOT.json"
curl -fsS "$BASE/slot/$ROOT/pqc/proof" -o "bin/proof-$SLOT.bin"
curl -fsS -H 'Accept: application/json' \
  "http://127.0.0.1:5052/eth/v1/beacon/execution_payload_envelopes/$ROOT" \
  -o "bin/envelope-$SLOT.json"
python3 - <<'PY'
import json, os, pathlib
slot = os.environ["SLOT"]
view = json.loads(pathlib.Path(f"bin/view-{slot}.json").read_text())
msg = json.loads(pathlib.Path(f"bin/envelope-{slot}.json").read_text())["data"]["message"]
proof = pathlib.Path(f"bin/proof-{slot}.bin").read_bytes()
raw = msg["payload"]["dependency_proof"]
if not (msg["beacon_block_root"] == view["root"] and
        msg["payload"]["block_hash"] == view["execution_hash"] and
        raw.startswith("0x") and proof == bytes.fromhex(raw[2:]) and
        len(proof) == view["aggregation"]["proof_bytes"] > 0):
    raise SystemExit("Dora and Lighthouse disagree")
print("Matched", view["execution_hash"], len(proof), "proof bytes")
PY
jq -e '.commitments.public_summary == "match"' "bin/view-$SLOT.json"
```

Open `/pqc`, `/slot/<beacon-root>/pqc` and a linked `/tx/<transaction-hash>` through the candidate. Confirm the BLS consensus context, v6 proof details, transaction frames and proof download. A negative byte delta means the proof adds overhead for this batch. Dora compares commitments. It does not independently verify the aggregate signature or measure GPU execution time.

## 7. Switch traffic and retain rollback

1. Verify matching finalized roots again after two further epoch advances. Repeat Sections 5–6 on a second fresh nonempty finalized slot. Check representative older pages and required history on the candidate.
2. Save the existing proxy configuration. Route only the explorer hostname to `http://127.0.0.1:18080` through the existing TLS reverse proxy. Validate its configuration, reload it and repeat the page and proof checks through the public URL. Keep the EL RPC hostname and method allowlist separate.
3. Enable startup with `sudo systemctl enable "$UNIT"`. Retain the previous explorer, its database backup and the new build digest, logs, slot roots and comparison results until acceptance is signed off.

### Rollback

Restore the previous reverse-proxy target first. For a first deployment, close the new route. Then run `sudo systemctl disable --now "$UNIT"` and preserve the candidate logs and data for investigation. Restart the old explorer only with its own compatible database if it was stopped. Do not downgrade a binary against migrated data or restore a chain or signer snapshot.

| Symptom | Operator action |
| --- | --- |
| Empty page or HTTP 404 | Check indexing progress, selected beacon root and Lighthouse envelope retention. Retry a recent finalized slot. |
| HTTP 409, inconsistent proof or root | Keep the route closed. Compare both client pairs and the same canonical beacon root. |
| Summary unavailable or -32601 | Check the two private EL endpoints and their deployed revision. The public allowlist alone cannot upgrade an EL. |
| No transactions under safe or finalized | Check the upgraded EL by immutable hash and height. Complete the EL acceptance procedure before publishing. |
| Existing SQLite or Pebble lock | Stop the candidate and inspect its paths. Never delete a lock or database to force startup. |
