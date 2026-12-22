#!/usr/bin/env bash
# Source from Bash. See public8288-rc3-operator.en.md for prerequisites.
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  echo 'Source this file from Bash, then use p0_prepare or p0_start as documented.' >&2
  exit 2
fi

# RC3 operator functions
p0_check() {
  : "${P0_HOME:?}" "${BUILD:?}" "${DEV:?}" "${SERVICE:?}" "${PEER_IP:?}" "${FEE_RECIPIENT:?}"
  [[ "$P0_HOME" == /* && "$BUILD" == /* && "$DEV" == /* && "$S3_TENANT_PLAN" == /* ]]
  [[ "$FEE_RECIPIENT" =~ ^0x[0-9a-fA-F]{40}$ ]]
  test "$(git -C "$EL" rev-parse HEAD)" = cfdf6b87b02db566d089439c00c1a5733a4f7101
  test "$(git -C "$SERVICE" rev-parse HEAD)" = 020d0412c51e32bd374d0659f29e8b89d0728979
  sha256sum -c "$RUN/clients.sha256"
  python3 -B - <<'PY'
import ipaddress, os
from pathlib import Path
from tenant_binding import bind
ipaddress.IPv4Address(os.environ["PEER_IP"])
_, receipt = bind(Path(os.environ["S3_TENANT_PLAN"]), Path(os.environ["S3_TENANT_TLS"]),
                  ["pip3", "liv3"], worker=os.environ["S3_CUDA_WORKER"])
print(receipt)
PY
}

p0_unit() {
  local unit=$1 cpus=$2 restart=$3
  shift 3
  systemd-run --user --collect --unit="p0net-$unit" --working-directory="$P0_HOME" \
    -p Type=exec -p UMask=0077 -p KillSignal=SIGINT -p TimeoutStopSec=120 \
    -p Restart="$restart" -p RestartSec=5 -p "CPUAffinity=${cpus//,/ }" \
    /usr/bin/env -u ETH2030_PUBLIC8288_BUNDLE_SOCKET -u ETH2030_PUBLIC8288_STREAM_DIR \
    GOMAXPROCS=2 RAYON_NUM_THREADS=2 TOKIO_WORKER_THREADS=2 RUST_MIN_STACK=33554432 "$@"
}

p0_rpc() {
  curl -fsS --max-time 10 -H 'Content-Type: application/json' \
    --data "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"$2\",\"params\":$3}" \
    "http://127.0.0.1:$1"
}

p0_els() {
  local net=$1 i name cores enode arg attempt
  local -a peers=() flags=()
  for i in 0 1; do
    name=alpha; cores=2,3,10,11
    if (( i == 1 )); then
      name=beta; cores=4,5,12,13
      enode=$(p0_rpc 8545 admin_nodeInfo '[]' | jq -er '.result.enode | select(startswith("enode://"))')
      peers=(--bootnodes "${enode%@*}@127.0.0.1:30303")
    fi
    flags=()
    while IFS= read -r arg; do flags+=("$arg"); done < <(
      jq -er --arg t "$name" '.builders[$t].el_flags[]' "$S3_TENANT_PLAN/plan.json"
    )
    [[ "${flags[0]:-}" == --experimental.public8288 ]]
    p0_unit "el-$name" "$cores" on-failure "$BUILD/el" \
      --datadir "$P0_HOME/$name/el" --override.genesis "$net/genesis.json" \
      --networkid 8288002 --syncmode full --nat "extip:$PEER_IP" \
      --port "$((30303+i))" --discovery.port "$((30303+i))" ${peers[@]+"${peers[@]}"} \
      --http --http.addr 127.0.0.1 --http.port "$((8545+i))" \
      --http.api eth,net,web3,admin --ws.port 0 \
      --authrpc.addr 127.0.0.1 --authrpc.port "$((8551+i))" \
      --authrpc.jwtsecret "$P0_HOME/$name/engine.jwt" \
      --public8288.package "$BUILD/n.nupkg" "${flags[@]}"
    for attempt in {1..90}; do
      if p0_rpc "$((8545+i))" eth_getBlockByNumber '["0x0",false]' 2>/dev/null |
         jq -e '.result.hash' >/dev/null; then break; fi
      sleep 1
    done
    p0_rpc "$((8545+i))" eth_getBlockByNumber '["0x0",false]' | jq -e '.result.hash'
  done
}

p0_verify() {
  python3 -B "$DEV/launch.py" verify --funding "$P0_HOME/private/funding.json" \
    --blockzero "$BUILD/blockzero" --bundle "$P0_HOME/release" \
    --time "${GENESIS_TIME:?use the approved genesis timestamp}" \
    --manifest-sha256 "${MANIFEST_SHA256:?use the authenticated digest}" "$@"
}

p0_beacons() {
  local i name port peer observations
  local -a peers=()
  observations=$(mktemp -d "$P0_HOME/private/observations.XXXXXX")
  for i in 0 1; do
    name=alpha; port=9000
    if (( i == 1 )); then
      name=beta; port=9010
      peer=$(curl -fsS http://127.0.0.1:5052/eth/v1/node/identity | jq -er '.data.peer_id')
      peers=(--boot-nodes "/ip4/127.0.0.1/tcp/9000/p2p/$peer")
    fi
    p0_unit "bn-$name" 0,1,8,9 on-failure "$BUILD/target/debug/lighthouse" \
      --experimental-public8288 --testnet-dir "$P0_HOME/release/consensus" bn \
      --datadir "$P0_HOME/$name/bn" --listen-address 0.0.0.0 --enr-address "$PEER_IP" \
      --port "$port" --discovery-port "$port" --quic-port "$((port+1))" \
      --disable-upnp --enable-private-discovery --archive --supernode \
      --subscribe-all-subnets --http --http-address 127.0.0.1 --http-port "$((5052+i))" \
      --execution-endpoint "http://127.0.0.1:$((8551+i))" \
      --execution-jwt "$P0_HOME/$name/engine.jwt" \
      --prepare-payload-lookahead 3000 --execution-timeout-multiplier 4 ${peers[@]+"${peers[@]}"}
    curl -fsS --retry 60 --retry-delay 1 --retry-connrefused \
      "http://127.0.0.1:$((5052+i))/eth/v1/beacon/genesis" > "$observations/$name.json"
  done
  p0_verify --beacons "$observations/alpha.json" "$observations/beta.json"
}

p0_vcs() {
  local name i db restart
  local -a init=()
  for name in alpha beta; do
    db="$P0_HOME/$name/vc/validators/slashing_protection.sqlite"
    if [[ "$1" == first ]]; then
      [[ ! -e "$db" && ! -e "$P0_HOME/$name/vc-started" ]]
    else
      [[ "$1" == resume && -s "$db" ]]
    fi
  done
  for i in 0 1; do
    name=alpha
    if (( i == 1 )); then name=beta; fi
    restart=on-failure
    if [[ "$1" == first ]]; then
      mkdir "$P0_HOME/$name/vc-started"
      init=(--init-slashing-protection)
      restart=no
    fi
    p0_unit "vc-$name" 0,1,8,9 "$restart" "$BUILD/target/debug/lighthouse" \
      --experimental-public8288 --testnet-dir "$P0_HOME/release/consensus" vc \
      --datadir "$P0_HOME/$name/vc" ${init[@]+"${init[@]}"} \
      --beacon-nodes "http://127.0.0.1:$((5052+i))" \
      --suggested-fee-recipient "$FEE_RECIPIENT"
  done
}

# RC3 lifecycle functions
p0_prepare() (
  set -euo pipefail
  umask 077
  p0_check
  test -s "${FUNDING:?set the approved operator funding JSON path}"
  test "${GENESIS_TIME:?set the agreed future UTC Unix time}" -gt "$(date +%s)"
  [[ "$FUNDING" == /* ]]
  mkdir -m 700 "$P0_HOME"
  cd "$P0_HOME"
  mkdir private alpha beta
  cp "$FUNDING" private/funding.json
  openssl rand -hex 32 > alpha/engine.jwt
  openssl rand -hex 32 > beta/engine.jwt
  python3 -B "$DEV/launch.py" prepare --funding private/funding.json --out stage
  p0_els "$P0_HOME/stage"
  for i in 0 1; do
    p0_rpc "$((8545+i))" eth_getBlockByNumber '["0x0",false]' > "private/el$i.json"
  done
  inputs=(--funding private/funding.json --blockzero "$BUILD/blockzero"
          --el private/el0.json private/el1.json)
  python3 -B "$DEV/launch.py" header "${inputs[@]}" --out private/header.json
  "$BUILD/target/debug/lcli" --spec minimal --testnet-dir "$P0_HOME/stage/consensus" \
    public8288-devnet --header "$P0_HOME/private/header.json" --time "$GENESIS_TIME" \
    --datadir "$P0_HOME/private/created"
  python3 -B "$DEV/launch.py" pack "${inputs[@]}" --time "$GENESIS_TIME" \
    --state private/created/genesis.ssz --out release
  cmp stage/genesis.json release/genesis.json
  cmp stage/consensus/config.yaml release/consensus/config.yaml
  sha256sum release/manifest.json
)

p0_keys() {
  python3 -B - "$1" <<'PY'
import sys
from pathlib import Path
from qualification import genesis_validators
keys = ["0x"+k.hex() for k in genesis_validators(Path("release/consensus/genesis.ssz").read_bytes())]
source = Path("private/created")
if sys.argv[1] == "first":
    for sub in ("validators", "secrets"):
        if sorted(p.name for p in (source/sub).glob("0x*")) != keys:
            raise SystemExit("fresh key inventory differs from registry")
    if any(Path(name, "vc").exists() for name in ("alpha", "beta")):
        raise SystemExit("refusing to replace an existing validator directory")
for name, owned in (("alpha", keys[:16]), ("beta", keys[16:])):
    for sub in ("validators", "secrets"):
        dest = Path(name, "vc", sub)
        if sys.argv[1] == "first":
            dest.mkdir(parents=True)
            for key in owned:
                (source/sub/key).rename(dest/key)
        if sorted(p.name for p in dest.glob("0x*")) != owned:
            raise SystemExit("wrong validator assignment for "+name)
PY
}

p0_start() (
  set -euo pipefail
  umask 077
  p0_check
  cd "$P0_HOME"
  p0_verify
  for name in alpha beta; do
    if systemctl --user is-active --quiet "p0net-vc-$name.service"; then
      echo "A signer is already active for $name" >&2
      exit 1
    fi
  done
  case "${1:?expected first or resume}" in
    first)
      test "$GENESIS_TIME" -gt "$(date +%s)"
      cmp stage/genesis.json release/genesis.json
      systemctl --user is-active --quiet p0net-el-alpha.service
      systemctl --user is-active --quiet p0net-el-beta.service
      ;;
    resume)
      for name in alpha beta; do
        test -s "$name/engine.jwt"
        test -d "$name/el"
        test -d "$name/bn"
        test -s "$name/vc/validators/slashing_protection.sqlite"
      done
      p0_els "$P0_HOME/release"
      ;;
    *) exit 2 ;;
  esac
  for port in 8545 8546; do
    actual=$(p0_rpc "$port" eth_getBlockByNumber '["0x0",false]' | jq -er '.result.hash')
    test "$actual" = "$(jq -er .el_genesis release/manifest.json)"
  done
  p0_beacons
  for i in 0 1; do
    for attempt in {1..90}; do
      if curl -fsS "http://127.0.0.1:$((5052+i))/eth/v1/node/peer_count" |
         jq -e '(.data.connected|tonumber)>0' >/dev/null; then break; fi
      sleep 1
    done
    curl -fsS "http://127.0.0.1:$((5052+i))/eth/v1/node/peer_count" |
      jq -e '(.data.connected|tonumber)>0'
    p0_rpc "$((8545+i))" net_peerCount '[]' | jq -e '.result | test("^0x[1-9a-fA-F][0-9a-fA-F]*$")'
  done
  if [[ "$1" == first ]]; then test "$GENESIS_TIME" -gt "$(date +%s)"; fi
  p0_keys "$1"
  p0_vcs "$1"
)
