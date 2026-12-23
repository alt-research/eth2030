#!/usr/bin/env bash
# Source from Bash. See public8288-rc3-operator.en.md for prerequisites.
p0_rpc() {
  curl -fsS --max-time 10 -H 'Content-Type: application/json' \
    --data "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"$2\",\"params\":$3}" \
    "http://127.0.0.1:$1"
}

# Run lifecycle commands in a new Bash. A caller's "if" or "||" must not
# suppress errexit inside an operation that can start a signer.
if [[ ${BASH_SOURCE[0]} != "$0" ]]; then
  _p0_operator=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)/$(basename "${BASH_SOURCE[0]}")
  p0_prepare() { bash "$_p0_operator" prepare "$@"; }
  p0_start()   { bash "$_p0_operator" start "$@"; }
  p0_stop()    { bash "$_p0_operator" stop "$@"; }
  p0_check_upgrade() { bash "$_p0_operator" check-upgrade "$@"; }
  p0_inspect() { bash "$_p0_operator" inspect "$@"; }
  return 0
fi

set -Eeuo pipefail
umask 077
trap 'echo "RC3 operator stopped at line $LINENO. Inspect services and preserve all state." >&2' ERR
# RC3 operator functions
p0_check() {
  : "${P0_HOME:?}" "${BUILD:?}" "${DEV:?}" "${SERVICE:?}" "${PEER_IP:?}" "${FEE_RECIPIENT:?}"
  [[ "$P0_HOME" == /* && "$BUILD" == /* && "$DEV" == /* && "$S3_TENANT_PLAN" == /* ]]
  [[ "$FEE_RECIPIENT" =~ ^0x[0-9a-fA-F]{40}$ ]]
  test "$(git -C "$EL" rev-parse HEAD)" = cfdf6b87b02db566d089439c00c1a5733a4f7101
  test "$(git -C "$SERVICE" rev-parse HEAD)" = 020d0412c51e32bd374d0659f29e8b89d0728979
  sha256sum -c "$RUN/clients.sha256"
  python3 -B - <<'PY'
import ipaddress, os, yaml
from pathlib import Path
from tenant_binding import bind
ipaddress.IPv4Address(os.environ["PEER_IP"])
_, receipt = bind(Path(os.environ["S3_TENANT_PLAN"]), Path(os.environ["S3_TENANT_TLS"]),
                  ["pip3", "liv3"], worker=os.environ["S3_CUDA_WORKER"])
print(receipt)
PY
}

# The RC3 checkout and all checksummed clients remain in place. Only the
# two EL processes may use the reviewed replacement, and only on resume.
upgrade_revision=c4b7c49ee9a40c4291736555cf913266d01d35df
p0_verify_binary() {
  local replacement=$1 metadata setting
  if [[ ! -f "$replacement" || ! -x "$replacement" || -L "$replacement" ]]; then
    echo "Expected a regular executable at $replacement" >&2
    return 1
  fi
  [[ "${P0_EL_SHA256:?supply the approved replacement EL digest}" =~ ^[0-9a-f]{64}$ ]] || return 1
  printf '%s  %s\n' "$P0_EL_SHA256" "$replacement" | sha256sum -c -
  metadata=$(go version -m "$replacement")
  grep -Fxq $'\tpath\tgithub.com/eth2030/eth2030/cmd/eth2030' <<< "$metadata"
  for setting in "vcs.revision=$upgrade_revision" vcs.modified=false GOOS=linux GOARCH=amd64; do
    grep -Fxq $'\tbuild\t'"$setting" <<< "$metadata"
  done
}

p0_select_el() {
  local dir="$P0_HOME/el-upgrade"
  el_binary="$BUILD/el"
  if [[ ! -e "$dir" && ! -L "$dir" && -z "${P0_EL_SHA256+x}" ]]; then
    return 0
  fi
  if [[ "$1" != resume || ! -d "$dir" || -L "$dir" ]]; then
    echo "An EL upgrade requires resume and a physical $dir directory" >&2
    return 1
  fi
  el_binary="$dir/el-$upgrade_revision"
  p0_verify_binary "$el_binary"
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
    p0_unit "el-$name" "$cores" on-failure "$el_binary" \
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
      peer=$(curl -fsS --max-time 10 http://127.0.0.1:5052/eth/v1/node/identity | jq -er '.data.peer_id')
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
    curl -fsS --max-time 10 --retry-max-time 90 --retry 60 --retry-delay 1 --retry-connrefused \
      "http://127.0.0.1:$((5052+i))/eth/v1/beacon/genesis" > "$observations/$name.json"
  done
  p0_verify --beacons "$observations/alpha.json" "$observations/beta.json"
}

p0_vcs() {
  local name i db attempt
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
    if [[ "$1" == first ]]; then
      test "$GENESIS_TIME" -gt "$(date +%s)"
      mkdir "$P0_HOME/$name/vc-started"
      init=(--init-slashing-protection)
    else
      init=(--disable-auto-discover)
    fi
    p0_unit "vc-$name" 0,1,8,9 no "$BUILD/target/debug/lighthouse" \
      --experimental-public8288 --testnet-dir "$P0_HOME/release/consensus" vc \
      --datadir "$P0_HOME/$name/vc" ${init[@]+"${init[@]}"} \
      --beacon-nodes "http://127.0.0.1:$((5052+i))" \
      --suggested-fee-recipient "$FEE_RECIPIENT"
  done
  # Type=exec alone does not guarantee a VC opened its database.
  for name in alpha beta; do
    db="$P0_HOME/$name/vc/validators/slashing_protection.sqlite"
    for attempt in {1..90}; do
      systemctl --user is-active --quiet "p0net-vc-$name.service"
      if [[ -s "$db" && -s "${db%/*}/validator_definitions.yml" ]]; then break; fi
      sleep 1
    done
    test -s "$db"
    test -s "${db%/*}/validator_definitions.yml"
  done
  sleep 3
  for name in alpha beta; do
    systemctl --user is-active --quiet "p0net-vc-$name.service"
  done
}

p0_lock() {
  [[ "${P0_HOME:?}" == /* && ! -L "$P0_HOME" ]]
  cd "$P0_HOME"
  test "$(pwd -P)" = "$P0_HOME"
  exec 9< .
  flock -n 9
}

# Include starting, stopping and failed units. A user-bus error is fatal.
p0_offline() {
  local units
  units=$(systemctl --user list-units --all --plain --no-legend --no-pager "$@")
  if [[ -n "$units" ]]; then
    echo "Expected stopped, collected units. Inspect before retrying: $units" >&2
    return 1
  fi
}

# RC3 lifecycle functions
p0_prepare() {
  p0_offline 'p0net-*.service'
  p0_check
  p0_select_el prepare
  test "$(cd "$(dirname "$P0_HOME")" && pwd -P)/$(basename "$P0_HOME")" = "$P0_HOME"
  test -s "${FUNDING:?set the approved operator funding JSON path}"
  test "${GENESIS_TIME:?set the agreed future UTC Unix time}" -gt "$(date +%s)"
  [[ "$FUNDING" == /* ]]
  mkdir -m 700 "$P0_HOME"
  p0_lock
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
}

p0_inventory() {
  python3 -B - "$1" <<'PY'
import hashlib, json, os, sqlite3, sys, yaml
from contextlib import closing
from pathlib import Path
from qualification import genesis_validators, sha

def require(ok, why):
    if not ok:
        raise SystemExit(why)

def regular(path):
    require(path.is_file() and path.resolve() == path.absolute() and path.stat().st_size,
            f"missing, empty or linked file: {path}")
    return path

mode = sys.argv[1]
first = mode == "first"
keys = ["0x"+k.hex() for k in genesis_validators(regular(Path("release/consensus/genesis.ssz")).read_bytes())]
source = Path("private/created")
moves, files = [], [Path("release/manifest.json")]
for name, owned in (("alpha", keys[:16]), ("beta", keys[16:])):
    root = Path(name)
    vc = root/"vc"
    db = vc/"validators/slashing_protection.sqlite"
    marker = root/"vc-started"
    require(not any(Path(str(db)+suffix).exists() for suffix in ("-wal", "-shm", "-journal")),
            f"{name}: preserve SQLite sidecars and reconcile offline")
    if first:
        require(not os.path.lexists(marker) and not os.path.lexists(db),
                f"{name}: initialization already attempted")
        require(not vc.exists() or {p.name for p in vc.iterdir()} <= {"validators", "secrets"},
                f"{name}: unexpected VC state")
    else:
        require(marker.is_dir() and not marker.is_symlink(), f"{name}: missing first-start marker")
        # RC3 FileDBValuePath(headBlockKey). The legacy data/ can be empty.
        head = root/"el/chaindata/data-v2"/hashlib.sha256(b"hb").hexdigest()[:2]/b"hb".hex()
        require(regular(head).stat().st_size == 32, f"{name}: invalid stored EL head")
        for store in (root/"bn/beacon"/d for d in ("chain_db", "freezer_db", "blobs_db")):
            require(store.is_dir() and store.resolve() == store.absolute() and any(store.iterdir()),
                    f"missing or empty chain store: {store}")
        definitions = regular(vc/"validators/validator_definitions.yml")
        rows = yaml.load(definitions.read_text(), Loader=yaml.BaseLoader)
        require(isinstance(rows, list) and sorted(row["voting_public_key"] for row in rows) == owned,
                f"{name}: wrong validator definitions")
        for row in rows:
            key = row["voting_public_key"]
            require(row["enabled"] == "true" and row["type"] == "local_keystore"
                    and row["voting_keystore_path"] == str((vc/"validators"/key/"voting-keystore.json").absolute())
                    and row["voting_keystore_password_path"] == str((vc/"secrets"/key).absolute())
                    and "voting_keystore_password" not in row, f"{name}: unexpected signer configuration")
        files.extend([root/"engine.jwt", root/"el/nodekey", root/"bn/beacon/network/key",
                      definitions, db])
        with closing(sqlite3.connect(regular(db).absolute().as_uri() + "?mode=ro", uri=True, timeout=1)) as conn:
            require(conn.execute("PRAGMA quick_check").fetchall() == [("ok",)] and
                    not conn.execute("PRAGMA foreign_key_check").fetchone(), f"{name}: damaged database")
            registered = conn.execute("SELECT public_key, enabled FROM validators ORDER BY public_key").fetchall()
            require(registered == [(key, 1) for key in owned], f"{name}: wrong signing database")
            for table, field in (("signed_blocks", "slot"), ("signed_attestations", "target_epoch")):
                count, latest = conn.execute(f"SELECT count(*), max({field}) FROM {table}").fetchone()
                print(name, table, count, field, latest, file=sys.stderr)
    for sub in ("validators", "secrets"):
        dest = vc/sub
        require(dest.resolve() == dest.absolute(), f"linked key directory: {dest}")
        present = set(dest.iterdir()) if dest.exists() else set()
        expected = {dest/key for key in owned}
        if first:
            require(present <= expected, f"{name}: unexpected {sub} entry")
        else:
            require({p for p in present if p.name.startswith("0x")} == expected,
                    f"{name}: wrong {sub} assignment")
        for key in owned:
            path = dest/key
            if first and path not in present:
                moves.append((source/sub/key, path))
                path = source/sub/key
            if sub == "validators":
                path = path/"voting-keystore.json"
                require(json.loads(regular(path).read_bytes())["pubkey"] == key[2:],
                        f"{name}: wrong keystore")
            files.append(regular(path))

if first:
    # Validate both partitions before moving anything. An interrupted rename
    # sequence can be completed only before either VC has been attempted.
    for sub in ("validators", "secrets"):
        require(set((source/sub).iterdir()) == {src for src, _ in moves if src.parent == source/sub},
                "unexpected or duplicate fresh key material")
    # Lighthouse recursively discovers voting keys during the first start.
    for tree in (source, Path("alpha/vc"), Path("beta/vc")):
        for path in (tree/"validators").rglob("*.json"):
            require(path in files, f"unexpected JSON in validator tree: {path}")
    for src, dst in moves:
        dst.parent.mkdir(parents=True, exist_ok=True)
        src.rename(dst)
else:
    evidence = {str(p): sha(regular(p)) for p in files}
    digest = hashlib.sha256(json.dumps(evidence, sort_keys=True).encode()).hexdigest()
    if mode == "resume":
        require(digest == os.environ.get("HISTORY_SHA256"), "stopped state differs from approved history")
    else:
        print("HISTORY_SHA256="+digest)
PY
}

p0_start() {
  p0_lock
  p0_offline 'p0net-vc-*.service' 'p0net-bn-*.service'
  p0_check
  p0_select_el "$1"
  p0_verify
  case "$1" in
    first)
      test "$GENESIS_TIME" -gt "$(date +%s)"
      cmp stage/genesis.json release/genesis.json
      for name in alpha beta; do
        test -s "$name/engine.jwt"
        test -s "$name/el/nodekey"
        test ! -e "$name/vc-started"
      done
      local units
      units=$(systemctl --user list-units --all --plain --no-legend --no-pager 'p0net-el-*.service')
      if [[ -z "$units" ]]; then p0_els "$P0_HOME/release"; fi
      systemctl --user is-active --quiet p0net-el-alpha.service
      systemctl --user is-active --quiet p0net-el-beta.service
      ;;
    resume)
      p0_offline 'p0net-el-*.service'
      : "${HISTORY_SHA256:?supply the latest independently retained stopped-state digest}"
      p0_inventory resume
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
      if curl -fsS --max-time 10 "http://127.0.0.1:$((5052+i))/eth/v1/node/peer_count" |
         jq -e '(.data.connected|tonumber)>0' >/dev/null; then break; fi
      sleep 1
    done
    curl -fsS --max-time 10 "http://127.0.0.1:$((5052+i))/eth/v1/node/peer_count" |
      jq -e '(.data.connected|tonumber)>0'
    p0_rpc "$((8545+i))" net_peerCount '[]' | jq -e '.result | test("^0x[1-9a-fA-F][0-9a-fA-F]*$")'
  done
  if [[ "$1" == first ]]; then test "$GENESIS_TIME" -gt "$(date +%s)"; fi
  p0_inventory "$1"
  p0_vcs "$1"
}

p0_stop() {
  p0_lock
  local role name units complete=yes
  for role in vc bn el; do
    units=$(systemctl --user list-units --all --plain --no-legend --no-pager "p0net-$role-*.service")
    for name in alpha beta; do
      if [[ "$units" == *"p0net-$role-$name.service"* ]]; then
        test "$(systemctl --user show -p WorkingDirectory --value "p0net-$role-$name.service")" = "$P0_HOME"
        if ! systemctl --user is-active --quiet "p0net-$role-$name.service"; then complete=no; fi
        systemctl --user stop "p0net-$role-$name.service"
      else
        complete=no
      fi
    done
    p0_offline "p0net-$role-*.service"
  done
  if [[ "$complete" == yes ]]; then
    p0_inventory inspect
  else
    echo "Partial shutdown. No clean checkpoint issued. Follow the recovery procedure." >&2
    return 1
  fi
}

if [[ $# == 2 && "$1" == check-upgrade ]]; then
  p0_verify_binary "$2"
  exit 0
fi
case "$*" in
  prepare) p0_prepare ;;
  "start first"|"start resume") p0_start "$2" ;;
  stop) p0_stop ;;
  inspect) p0_lock; p0_offline 'p0net-*.service'; p0_inventory inspect ;;
  *) echo "Use p0_prepare, p0_start first, p0_start resume, p0_stop or p0_inspect." >&2; exit 2 ;;
esac
