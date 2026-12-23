#!/usr/bin/env bash
# Exercise the real Bash entry points, launch.py, SSZ partitioning and SQLite.
# No real keystores, processes, network connections or signing operations.
set -euo pipefail
root=$(cd "$(dirname "$0")/../../.." && pwd -P)
source "$root/docs/operations/rc3-operator.sh"
work=$(mktemp -d)
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
cd "$work"
export RUN=$(pwd -P) P0_HOME=$(pwd -P)/network DEV=$root/pkg/devnet/public8288
export BUILD=$RUN/build EL=$RUN/el SERVICE=$RUN/service S3_TENANT_PLAN=$RUN S3_TENANT_TLS=$RUN
export PEER_IP=192.0.2.1 FEE_RECIPIENT=0x1111111111111111111111111111111111111111
export GENESIS_TIME=$(($(date +%s)+7200)) FUNDING=$RUN/funding.json
export S3_CUDA_WORKER=fixture PYTHONPATH="$RUN:$DEV" PATH="$RUN/bin:$PATH"
mkdir -p bin units build/target/debug
echo '{"builders":{"alpha":{"el_flags":["--experimental.public8288","--public8288.session","pip3"]},"beta":{"el_flags":["--experimental.public8288","--public8288.session","liv3"]}}}' > plan.json
python3 -B - <<'PY'
import json, test_launch as t
for name, obj in (("funding", t.FUNDING), ("local", t.LOCAL), ("rpc", t.rpc(t.LOCAL))):
    with open(name+".json", "w") as f:
        json.dump(obj, f)
PY
cat > tenant_binding.py <<'PY'
def check_archive(*args, **kwargs): raise AssertionError
read_plan = check_archive
def bind(*args, **kwargs):
    return [], "fixture lanes"
PY
cat > build/target/debug/lcli <<'PY'
#!/usr/bin/env python3
import json, os, sys, test_launch as t
from pathlib import Path
from qualification import genesis_validators
t.STAMP = int(os.environ["GENESIS_TIME"])
state = t.synthetic_state(t.LOCAL)
root = Path(sys.argv[-1])
(root/"validators").mkdir(parents=True)
(root/"secrets").mkdir()
(root/"genesis.ssz").write_bytes(state)
for key in genesis_validators(state):
    name = "0x"+key.hex()
    (root/"validators"/name).mkdir()
    (root/"validators"/name/"voting-keystore.json").write_text(json.dumps({"pubkey":key.hex()}))
    (root/"secrets"/name).write_text("synthetic")
PY
echo '#!/bin/bash
cat "$RUN/local.json"' > build/blockzero
cat > bin/git <<'SH'
#!/bin/bash
if [[ $2 == "$EL" ]]; then echo cfdf6b87b02db566d089439c00c1a5733a4f7101
else echo 020d0412c51e32bd374d0659f29e8b89d0728979; fi
SH
cat > bin/curl <<'SH'
#!/bin/bash
case "$*" in
 *admin_nodeInfo*) echo '{"result":{"enode":"enode://abc@192.0.2.1:30303"}}';;
 *eth_getBlockByNumber*) cat "$RUN/rpc.json";;
 *net_peerCount*) echo '{"result":"0x1"}';;
 */beacon/genesis*) jq '{data:.beacon}' "$P0_HOME/release/manifest.json";;
 *) echo '{"data":{"connected":"1","peer_id":"example"}}';;
esac
SH
cat > bin/systemctl <<'SH'
#!/bin/bash
set -eu
cd "$RUN/units"
case "$2" in
 list-units)
    [[ ! -f "$RUN/no-bus" ]] || exit 1
    shopt -s nullglob
    shift 6
    for service in $*; do echo "$service loaded active running"; done ;;
 show) echo "$P0_HOME" ;;
 is-active) test -f "$4" ;;
 stop) echo "$3" >> "$RUN/stops"; rm "$3" ;;
 *) exit 2 ;;
esac
SH
cat > bin/systemd-run <<'SH'
#!/bin/bash
set -eu
unit=${3#--unit=}
name=${unit##*-}
echo "$*" >> "$RUN/calls"
( set -C; : > "$RUN/units/$unit.service" )
cd "$P0_HOME/$name"
case "$unit" in
 p0net-el-*) mkdir -p el/chaindata/{data,data-v2/6e}; printf %032d 1 > el/chaindata/data-v2/6e/6862; echo "$name" > el/nodekey ;;
 p0net-bn-*) mkdir -p bn/beacon/{network,chain_db,freezer_db,blobs_db}; touch bn/beacon/{chain_db,freezer_db,blobs_db}/CURRENT; echo "$name" > bn/beacon/network/key ;;
 p0net-vc-*)
   [[ "$*" == *Restart=no* ]]
   if [[ "$*" == *--init-slashing-protection* ]]; then
     cd vc/validators
     python3 -B - <<'PY'
import sqlite3, glob, json
from pathlib import Path
base = Path.cwd()
Path("validator_definitions.yml").write_text(json.dumps([
    dict(enabled=True, voting_public_key=k, type="local_keystore",
         voting_keystore_path=str(base/k/"voting-keystore.json"),
         voting_keystore_password_path=str(base.parent/"secrets"/k))
    for k in glob.glob("0x*")]))
with sqlite3.connect("slashing_protection.sqlite") as db:
    db.execute("CREATE TABLE validators(id INTEGER PRIMARY KEY, public_key BLOB UNIQUE, enabled BOOL)")
    db.executemany("INSERT INTO validators(public_key,enabled) VALUES (?,1)", [(k,) for k in glob.glob("0x*")])
    db.execute("CREATE TABLE signed_blocks(validator_id INTEGER, slot INTEGER, signing_root BLOB)")
    db.execute("CREATE TABLE signed_attestations(validator_id INTEGER, target_epoch INTEGER, signing_root BLOB)")
PY
   fi ;;
 *) exit 2 ;;
esac
SH
echo '#!/bin/bash
test ! -e "$RUN/locked"' > bin/flock
echo '#!/bin/bash
exit 0' > bin/sleep
chmod +x bin/* build/{blockzero,target/debug/lcli}
sha256sum "$BUILD"/{blockzero,target/debug/lcli} > clients.sha256
reject() {
  local before
  before=$(wc -l < calls)
  if "$@" >unexpected.log 2>&1; then echo "Unexpected success: $*"; exit 1; fi
  test "$before" -eq "$(wc -l < calls)"
}

unset P0_EL_SHA256
: > calls
P0_EL_SHA256=bad reject p0_prepare
p0_prepare
export MANIFEST_SHA256=$(sha256sum "$P0_HOME/release/manifest.json" | cut -d' ' -f1)
test "$(wc -l < calls)" -eq 2
reject p0_prepare
MANIFEST_SHA256=bad reject p0_start first
P0_EL_SHA256=bad reject p0_start first
# Simulate a host reboot before first start and an interrupted key move.
reject p0_stop
created=$P0_HOME/private/created
mkdir -p "$P0_HOME/alpha/vc/validators"
keys=("$created"/validators/0x*)
mv "${keys[0]}" "$P0_HOME/alpha/vc/validators/"
mkdir "$created/validators/backup"
echo '{}' > "$created/validators/backup/voting-keystore.json"
if p0_start first >unexpected.log 2>&1; then exit 1; fi
test ! -d "$P0_HOME/alpha/vc-started"
reject p0_stop
rm "$created/validators/backup/voting-keystore.json"
rmdir "$created/validators/backup"
p0_start first
test "$(wc -l < calls)" -eq 12
test "$(grep -c -- --init-slashing-protection calls)" -eq 2
reject p0_start resume
reject p0_inspect
p0_stop > stop.txt
export HISTORY_SHA256=$(sed -n 's/^HISTORY_SHA256=//p' stop.txt)
test "${#HISTORY_SHA256}" -eq 64
test "$(tail -6 stops | cut -d- -f2 | paste -sd, -)" = vc,vc,bn,bn,el,el
reject p0_start first
for fail in no-bus locked; do touch "$fail"; reject p0_start resume; rm "$fail"; done
HISTORY_SHA256=bad reject p0_start resume
a=$P0_HOME/alpha/vc/validators/slashing_protection.sqlite
b=$P0_HOME/beta/vc/validators/slashing_protection.sqlite
for f in "$a" "$P0_HOME/beta/vc-started" "$P0_HOME/alpha/el/nodekey" "$P0_HOME/alpha/el/chaindata/data-v2/6e/6862" "$P0_HOME/beta/bn/beacon/chain_db"; do
  mv "$f" "$f.saved"; reject p0_start resume; mv "$f.saved" "$f"
done
defs=$P0_HOME/alpha/vc/validators/validator_definitions.yml
mv "$defs" "$defs.saved"; echo "[]" > "$defs"; reject p0_inspect; mv "$defs.saved" "$defs"
touch "$a-wal"; reject p0_start resume; rm "$a-wal"
cp "$a" old
cp "$b" "$a"; reject p0_inspect
echo broken > "$a"; reject p0_inspect
cp old "$a"
p0_start resume
test "$(wc -l < calls)" -eq 18
test "$(grep -c -- --disable-auto-discover calls)" -eq 2
test "$(grep -c -- --init-slashing-protection calls)" -eq 2
grep -q -- '--bootnodes enode://abc@127.0.0.1:30303' calls
grep -q -- '--boot-nodes /ip4/127.0.0.1/tcp/9000/p2p/example' calls
python3 - "$a" <<'PY'
import sqlite3, sys
with sqlite3.connect(sys.argv[1]) as db:
    db.execute("INSERT INTO signed_blocks VALUES (1, 123, zeroblob(32))")
PY
p0_stop > stop.txt
reject p0_start resume
export HISTORY_SHA256=$(sed -n 's/^HISTORY_SHA256=//p' stop.txt)
mv "$a" current
cp old "$a"; reject p0_start resume
mv current "$a"
# Upgrade uses the same checked history. A partial install must fail closed.
revision=c4b7c49ee9a40c4291736555cf913266d01d35df
mkdir "$P0_HOME/el-upgrade"
replacement="$P0_HOME/el-upgrade/el-$revision"
reject p0_start resume
cat > bin/go <<'SH'
#!/bin/bash
[[ $1 == version && $2 == -m && -x "$3" ]] || exit 1
printf '\tpath\tgithub.com/eth2030/eth2030/cmd/eth2030\n'
printf '\tbuild\t%s\n' GOOS=linux GOARCH=amd64 "vcs.modified=${DIRTY:-false}" "vcs.revision=${REVISION_OVERRIDE:-c4b7c49ee9a40c4291736555cf913266d01d35df}"
SH
chmod +x bin/go
printf 'new EL' > "$replacement"
chmod +x "$replacement"
reject p0_start resume
export P0_EL_SHA256=$(sha256sum "$replacement" | cut -d' ' -f1)
p0_check_upgrade "$replacement"
mv "$replacement" tmp-el
reject p0_start resume
ln -s "$RUN/tmp-el" "$replacement"
reject p0_start resume
rm "$replacement"
mv tmp-el "$replacement"
P0_EL_SHA256=$(printf %064d 0) reject p0_start resume
REVISION_OVERRIDE=wrong reject p0_start resume
DIRTY=true reject p0_start resume
HISTORY_SHA256=bad reject p0_start resume
p0_start resume
test "$(grep -Fc -- "$replacement --datadir " calls)" -eq 2
p0_stop > stop.txt
export HISTORY_SHA256=$(sed -n 's/^HISTORY_SHA256=//p' stop.txt)
p0_start resume
test "$(grep -Fc -- "$replacement --datadir " calls)" -eq 4
test "$(grep -c -- --init-slashing-protection calls)" -eq 2
echo 'RC3 operator ceremony, stop, resume and history rejection checks passed'

# Execute the documented transport recovery snippet against temporary sockets.
python3 -B - "$root/docs/operations/public8288-rc3-operator.en.md" <<'PY'
import os, re, socket, subprocess, sys
from pathlib import Path
guide = Path(sys.argv[1]).read_text()
blocks = re.findall(r'```bash\n(.*?)\n```', guide, re.S)
assert blocks
for block in blocks:
    subprocess.run(["bash", "-n"], input=block, text=True, check=True)
snippet, = [block for block in blocks if "socket.AF_UNIX" in block]
def run(ok):
    result = subprocess.run(["bash"], input=snippet, text=True, capture_output=True)
    assert (result.returncode == 0) == ok, result.stderr
path = Path("rt/alpha/0.sock")
path.parent.mkdir(parents=True)
with socket.socket(socket.AF_UNIX) as listener:
    listener.bind(str(path))
    listener.listen()
    run(False)  # Node units are still active.
    for mock in Path("units").glob("p0net-*.service"):
        mock.unlink()
    run(False)  # The relay still accepts connections.
    assert path.is_socket()
run(True)
assert not path.exists()
assert len(list(Path(".").glob("stopped-relays-*/alpha-0.sock"))) == 1
print("operator guide syntax and stale relay recovery passed")
PY
