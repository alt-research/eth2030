#!/usr/bin/env bash
# Run as the unprivileged explorer operator on Linux amd64.
set -euo pipefail
umask 077

readonly tag=pq8288-devnet-20261223-rc3.1
readonly revision=1a2aaec97e41c96982326a8e1ad427c7e0f6c0ac
readonly profile=eth2030-8288-p0-v6
readonly digest=sha256:ca879cc3843b976492685861e0ec4a519522d75c94e830a32c55012197ffb62e
readonly config_sha=b3959417f2eca183af1aa2fef9999708c716e43b075ad9429384dcf3034c150e
readonly name="dora-public01-${revision:0:8}"
readonly port=18082
readonly home="${HOME:?}/$name"

die() { printf '%s\n' "$*" >&2; exit 1; }
[[ ( $# == 1 && ( $1 == verify || $1 == stage ) ) ||
   ( $# == 2 && $1 == check && $2 =~ ^[1-9][0-9]*$ ) ]] || die "Usage: bash $0 verify|stage|check SLOT"
: "${GAR_IMAGE:?Set the approved GAR image path without a tag or digest}"
[[ "$GAR_IMAGE" =~ ^[a-z0-9-]+-docker\.pkg\.dev/[a-z0-9._-]+/[a-z0-9._-]+/[a-z0-9._/-]+$ ]] ||
  die "Expected REGION-docker.pkg.dev/PROJECT/REPOSITORY/IMAGE"
[[ "$(uname -sm)" == 'Linux x86_64' && "$(id -u)" != 0 ]] ||
  die "Use a non-root operator on Linux amd64 with local Docker access."
readonly image="$GAR_IMAGE@$digest"
if [[ $1 == check ]]; then
  current=$(docker inspect --format '{{.Config.Image}} {{.State.Running}}' "$name")
  [[ "$current" == "$image true" ]] || die "Candidate image or running state mismatch"
  # Require positive index evidence. A clean log alone could mean no work.
  python3 - "$home" "$2" "$profile" <<'PY'
import json
import pathlib
import sqlite3
import sys

home, slot, profile = pathlib.Path(sys.argv[1]), sys.argv[2], sys.argv[3]
view = json.loads((home / "evidence" / f"view-{slot}.json").read_text())
if (view["slot"] != int(slot) or view["profile"] != profile or view["finalized"] is not True
        or view["payload_canonical"] != "canonical" or view["commitments"]["public_summary"] != "match"
        or view["commitments"]["status"] != "match"):
    raise SystemExit("Expected a finalized public-01 view with matching commitments")
ids = [bytes.fromhex(row["hash"].removeprefix("0x")) for row in view["aggregation"]["transactions"]]
if len(ids) != 16 or len(set(ids)) != 16 or any(len(h) != 32 for h in ids):
    raise SystemExit("Expected a regular 16-transaction Sender batch")
db = (home / "data/explorer.sqlite").as_uri() + "?mode=ro"
with sqlite3.connect(db, uri=True) as conn:
    rows = conn.execute("""
        SELECT t.tx_hash, t.revert_id FROM el_transactions t JOIN slots s ON s.block_uid = t.block_uid
        WHERE s.root = ? AND s.slot = ? AND t.block_number = ? ORDER BY t.tx_uid
    """, (bytes.fromhex(view["root"].removeprefix("0x")), int(slot), view["execution_number"])).fetchall()
if rows != [(h, 0) for h in ids]:
    raise SystemExit("Indexed transactions missing, reverted or different from the envelope")
print("Matched all 16 indexed transaction IDs for slot", slot)
PY
  # Read the full retained log even on a match so pipefail also catches Docker failures.
  docker logs "$name" 2>&1 | awk '
    /transaction does not re-encode|cannot verify P0 Frame transaction ID|failed to process EL block/ { print; bad=1 }
    END { exit bad ? 1 : 0 }
  ' || die "Review candidate logs before switching traffic"
  exit 0
fi

docker pull --platform linux/amd64 "$image"
actual=$(docker image inspect --format '{{.Os}}/{{.Architecture}} {{index .Config.Labels "org.opencontainers.image.revision"}} {{index .Config.Labels "org.eth2030.pq.profile"}}' "$image")
[[ "$actual" == "linux/amd64 $revision $profile" ]] || die "Image identity mismatch: $actual"
docker run --rm --pull=never --network none "$image" --help >/dev/null
echo "Verified $tag $digest"
if [[ $1 == verify ]]; then exit 0; fi

[[ ! -e "$home" && ! -L "$home" ]] || die "Existing candidate at $home. Preserve it and inspect its state."
names=$(docker ps -a --format '{{.Names}}')
if grep -Fxq "$name" <<<"$names"; then die "Existing container $name"; fi
listeners=$(ss -H -ltn "sport = :$port")
[[ -z "$listeners" ]] || die "Port $port is occupied."

readonly GENESIS=0x877c98ab8270e784505e0b135bba22b1d0db6b12bdd31f3054c18a7e26fecffd
readonly VALIDATORS=0x333df897d846f16a4ea7862754dfb0b89934def29c41d607b99dfe8a799936f0

rpc() {
  curl -fsS --noproxy 127.0.0.1 --max-time 15 -H 'Content-Type: application/json' \
    --data "$(jq -cn --arg m "$2" --argjson p "$3" \
      '{jsonrpc:"2.0",id:1,method:$m,params:$p}')" "http://127.0.0.1:$1" |
    jq -e 'if .error then error(.error.message) else .result end'
}

for i in 0 1; do
  echo "Checking client pair $i"
  bn="http://127.0.0.1:$((5052+i))"
  el=$((8545+i))
  curl -fsS --noproxy 127.0.0.1 --max-time 15 "$bn/eth/v1/beacon/genesis" |
    jq -e --arg root "$VALIDATORS" '.data | .genesis_validators_root == $root and (.genesis_time|tonumber) == 1797945763'
  curl -fsS --noproxy 127.0.0.1 --max-time 15 "$bn/eth/v1/config/spec" |
    jq -e --arg p "$profile" '.data | .CONSENSUS_PROFILE == $p and .GLOAS_FORK_VERSION == "0x82880006" and
      (.GLOAS_FORK_EPOCH|tonumber) == 0 and (.DEPOSIT_CHAIN_ID|tonumber) == 8288002 and
      (.DEPOSIT_NETWORK_ID|tonumber) == 8288002'
  curl -fsS --noproxy 127.0.0.1 --max-time 15 "$bn/eth/v1/node/syncing" | jq -e '.data.is_syncing == false'
  checkpoint=$(curl -fsS --noproxy 127.0.0.1 --max-time 15 "$bn/eth/v1/beacon/states/head/finality_checkpoints" |
    jq -er '.data.finalized | select((.epoch|tonumber)>0 and (.root|test("^0x[0-9a-fA-F]{64}$")) and
      (.root|test("^0x0{64}$")|not)) | [(.epoch|tostring),.root] | join(" ")')
  echo "BN $((5052+i)) finalized $checkpoint"
  if (( i == 0 )); then
    first=$checkpoint
  elif [[ "$first" != "$checkpoint" ]]; then
    die "Finality differs. Recheck both BNs at the same epoch before retrying."
  fi
  rpc "$el" eth_chainId '[]' | jq -e '. == "0x7e7702"'
  rpc "$el" eth_getBlockByNumber '["0x0",false]' | jq -e --arg g "$GENESIS" '.hash == $g'
done

tmp=$(mktemp -d)
trap 'rm -f "$tmp/default.yaml" "$tmp/public01.yaml"; rmdir "$tmp"' EXIT
curl -fsSL --max-time 45 "https://raw.githubusercontent.com/alt-research/dora/$revision/config/default.config.yml" -o "$tmp/default.yaml"
printf '%s  %s\n' "$config_sha" "$tmp/default.yaml" | sha256sum -c -
python3 - "$tmp/default.yaml" "$tmp/public01.yaml" "$port" "${revision:0:8}" <<'PY'
import sys
import yaml

with open(sys.argv[1]) as f:
    cfg = yaml.safe_load(f)
cfg["chain"] = dict(cfg.get("chain") or {}, displayName="ETH2030 public-01")
cfg["server"].update(host="127.0.0.1", port=sys.argv[3])
cfg["frontend"].update(enabled=True, siteName="ETH2030 public-01",
                       publicRpcUrl="https://eth2030-rpc.alt.technology",
                       debug=False, pprof=False, showSensitivePeerInfos=False)
cfg["api"]["enabled"] = True
cfg["rpcProxy"]["enabled"] = False
for key, port in (("beaconapi", 5052), ("executionapi", 8545)):
    cfg[key]["endpoints"] = [
        dict(name=name, url=f"http://127.0.0.1:{port+i}")
        for i, name in enumerate(("alpha", "beta"))]
cfg["beaconapi"].update(redisCacheAddr="", redisCachePrefix="public01-" + sys.argv[4])
cfg["executionIndexer"]["enabled"] = True
cfg["database"]["engine"] = "sqlite"
cfg["database"]["sqlite"]["file"] = "/data/explorer.sqlite"
cfg["blockDb"]["engine"] = "pebble"
cfg["blockDb"]["pebble"]["path"] = "/data/blocks.peb"
with open(sys.argv[2], "x") as f:
    yaml.safe_dump(cfg, f, sort_keys=False)
PY

mkdir -m 700 "$home" "$home/data" "$home/evidence"
install -m 600 "$tmp/public01.yaml" "$home/public01.yaml"
docker run -d --name "$name" --platform linux/amd64 --pull=never \
  --network host --user "$(id -u):$(id -g)" --cap-drop ALL \
  --security-opt no-new-privileges --stop-signal SIGINT --stop-timeout 120 \
  --restart=no --log-opt max-size=20m --log-opt max-file=5 \
  --mount "type=bind,src=$home/public01.yaml,dst=/app/public01.yaml,readonly" \
  --mount "type=bind,src=$home/data,dst=/data" \
  "$image" --config /app/public01.yaml
echo "Staged $name on 127.0.0.1:$port. Check docker logs and verify the private listener before enabling restarts."
