#!/usr/bin/env bash
# Simulate both starts without running a node, accessing a live plan or signing.
set -euo pipefail
source "$(dirname "$0")/../../operations/rc3-operator.sh"
work=$(mktemp -d)
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
export P0_HOME=$work BUILD=$work/build S3_TENANT_PLAN=$work PEER_IP=192.0.2.1 FEE_RECIPIENT=0x1111111111111111111111111111111111111111
mkdir "$work"/{alpha,beta,private,stage,release} "$work"/{alpha,beta}/vc "$work"/{alpha,beta}/vc/validators
echo '{"builders":{"alpha":{"el_flags":["--experimental.public8288","--public8288.session","pip3"]},"beta":{"el_flags":["--experimental.public8288","--public8288.session","liv3"]}}}' > "$work/plan.json"
echo '{"el_genesis":"0xabc"}' > "$work/release/manifest.json"
export GENESIS_TIME=$(($(date +%s)+7200))
touch "$work"/{stage,release}/genesis.json
systemd-run(){ echo "$*" >> "$work/calls"; }
systemctl(){ [[ "$*" == *p0net-el-* ]]; }
p0_check(){ true; }
p0_verify(){ true; }
p0_keys(){ true; }
p0_rpc(){
 case "$2" in
 admin_nodeInfo) echo '{"result":{"enode":"enode://abc@192.0.2.1:30303"}}';;
 eth_getBlockByNumber) echo '{"result":{"hash":"0xabc"}}';;
 net_peerCount) echo '{"result":"0x1"}';;
 *) exit 2;;
 esac
}
curl(){ echo '{"data":{"connected":"1","peer_id":"example"}}'; }
p0_els "$P0_HOME/stage"
p0_start first
test "$(wc -l < "$work/calls")" -eq 6
test "$(grep -c -- --init-slashing-protection "$work/calls")" -eq 2
for t in alpha beta;do
 mkdir "$work/$t"/{el,bn}
 echo fixture >"$work/$t/engine.jwt"
done
set +e
( p0_start resume )
e=$?
set -e
test "$e" -ne 0
test "$(wc -l < "$work/calls")" -eq 6
for t in alpha beta;do echo fixture >"$work/$t/vc/validators/slashing_protection.sqlite"; done
p0_start resume
test "$(wc -l < "$work/calls")" -eq 12
test "$(grep -c -- --init-slashing-protection "$work/calls")" -eq 2
grep -q -- '--bootnodes enode://abc@127.0.0.1:30303' "$work/calls"
grep -q -- '--boot-nodes /ip4/127.0.0.1/tcp/9000/p2p/example' "$work/calls"
echo 'simulated first start and resume passed, missing database blocked'
