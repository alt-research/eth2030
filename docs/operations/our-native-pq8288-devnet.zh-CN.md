# 我们自己的 native PQC / EIP-8288 devnet：编译、genesis、启动与运维

本手册只运行本项目的独立网络。完整验收结果以本次 campaign 的真实链上证据为准；
组件通过记录不能替代整网最终化、外部 builder 出块和 Dora 数据核对。
当前开发计划仍跟踪整网及最终 CI 门槛；native Dora 组件已通过本机检查，整网实际
出块、最终化、builder 和逐页数据仍需验收，尚未宣布新网络验收通过。

## 1. 网络身份和服务

| 项目 | 本网络设置 |
| --- | --- |
| CL profile | `eip8288-7188434f-pq780d3d1f-il-v1` |
| EL dependency profile | `eip8288-7188434f-leanvm022-v1` |
| CL fork version / chain ID | `0x82880004` / `8288` |
| 共识 / EL 签名 | SDK022 XMSS，1556 bytes / leanSPHINCS，7740 bytes |
| SDK / proof / worker IPC | `9d84a9bf3f07f812c6ad7b7126787defa8db61f4` / `5` / `3` |
| 请求 / IL profile | `pq780d3d1f-xmss022-v1` / `eth2030-pq-il-v1` |
| Genesis | 最新 PROOF、reserved nonce_keys、keyed nonce、ASSERT 与 mode5 一起启用 |
| 网络规模 | 两套 EL/CL、两个 VC，共16个 genesis validators；独立 external builder |
| 私有运行参数 | minimal preset、60s slot、每 slot 一个 committee、PTC8 |
| 必需服务 | `8288-aggregator`；所有 EL 保留本地独立验证 worker |
| 展示 | 本项目 Dora；启动验收要求完整 native schema 与 PQC/8288 页面 |

EIP-8288 的 `AGGREGATED_VK` 和 `DEPS_HASH` 尚有上游 TBD，本网络绑定上述 SDK 的
实际 guest VK 和依赖摘要。不能换 SDK、guest、genesis 或 profile 后继续使用同一数据目录。
此前87000095私有聚合、旧 SDK2404-byte 和 BLS 实现继续保留在各自 profile 下。
旧网络恢复步骤仍见 [原运维手册](our-pq-devnet.zh-CN.md)。

本次优先验收功能可用性。60s slot 是明确的私有 devnet 参数；不把当前 prover 当作已
达到1000ms目标。调度保持每个 wrapper16个不同依赖的限制，独立保留队列最多256个
交易 ID/64MiB 原材料；当前可纳入轮次不会因后续交易到达而反复失效。

## 2. 准备环境与编译源

需要 Docker/Compose、Git、Python3.12、Go1.26.11。Rust1.99.1 与 Node 工具链由构建镜像提供。
以下默认使用本机已准备的工作树和 `eth2030-pq` 构建 VM；确认提交包含本次修改。

```bash
export PQ_EL=/Users/fy/Projects/eth2030-eip8288-runtime
export PQ_CL=/Users/fy/Projects/lighthouse-eip8288-mode5
export PQ_DORA=/Users/fy/Projects/dora-pq-pending-cache
export DOCKER_HOST=unix:///Users/fy/.colima/eth2030-pq/docker.sock
export DOCKER_CONFIG=/tmp/eth2030-pq-full-docker-config
unset DOCKER_CONTEXT
docker info --format '{{.ID}} {{.NCPU}} {{.MemTotal}}'
docker compose version
python3.12 --version
git -C "$PQ_EL" status --short
git -C "$PQ_CL" status --short
git -C "$PQ_DORA" status --short
git -C "$PQ_DORA" submodule status
```

验证：工作树改动已提交；三个 repo 和 Dora 两个 client 子模块均有准确提交。
保留旧网络的停止导出、签名历史、独立 fences 和备份。新路径必须尚不存在。

```bash
export PQ_BUILD=$(mktemp -d /Users/fy/Projects/.native8288-build.XXXXXX)
export PQ_EL_REV=$(git -C "$PQ_EL" rev-parse HEAD)
export PQ_CL_REV=$(git -C "$PQ_CL" rev-parse HEAD)
export PQ_DORA_REV=$(git -C "$PQ_DORA" rev-parse HEAD)
mkdir "$PQ_BUILD/el" "$PQ_BUILD/cl" "$PQ_BUILD/dora"
git -C "$PQ_EL" archive HEAD | tar -x -C "$PQ_BUILD/el"
git -C "$PQ_CL" archive HEAD | tar -x -C "$PQ_BUILD/cl"
git -C "$PQ_DORA" archive HEAD | tar -x -C "$PQ_BUILD/dora"
for client in go-eth2-client pq-go-eth2-client; do
  mkdir -p "$PQ_BUILD/dora/$client"
  git -C "$PQ_DORA/$client" archive HEAD | tar -x -C "$PQ_BUILD/dora/$client"
done
python3.12 -m venv "$PQ_BUILD/venv"
"$PQ_BUILD/venv/bin/pip" install -r "$PQ_EL/pkg/devnet/pq8288-genesis/requirements.txt"
```

验证：归档不是宿主 `.git` 指针；Dora 子模块有实际源码。

```bash
test ! -e "$PQ_BUILD/el/.git"
test ! -e "$PQ_BUILD/cl/.git"
test -r "$PQ_BUILD/dora/pq-go-eth2-client/go.mod"
"$PQ_BUILD/venv/bin/python" -m unittest discover \
  -s "$PQ_EL/pkg/devnet/pq8288-genesis" -p 'test_*.py'
```

## 3. 构建完整镜像并验证实际可执行文件

```bash
export PQ_EL_IMAGE=eth2030:native-${PQ_EL_REV:0:12}
export PQ_CL_IMAGE=eth2030cl:native-${PQ_CL_REV:0:12}
export PQ_DORA_IMAGE=eth2030dora:native-${PQ_DORA_REV:0:12}
export PQ_BUILD_TOOL=$PQ_EL/pkg/devnet/pq8288-genesis/build_component.py
"$PQ_BUILD/venv/bin/python" "$PQ_BUILD_TOOL" \
  --context "$PQ_BUILD/el/pkg" \
  --dockerfile "$PQ_BUILD/el/pkg/devnet/pq8288-genesis/Dockerfile.native-el" \
  --source-revision "$PQ_EL_REV" --image "$PQ_EL_IMAGE" --colima-profile eth2030-pq
"$PQ_BUILD/venv/bin/python" "$PQ_BUILD_TOOL" \
  --context "$PQ_BUILD/cl" --dockerfile "$PQ_BUILD/cl/Dockerfile" \
  --source-revision "$PQ_CL_REV" --image "$PQ_CL_IMAGE" --colima-profile eth2030-pq \
  --rust-features spec-minimal,portable --lcli-features portable --cargo-jobs 2
"$PQ_BUILD/venv/bin/python" "$PQ_BUILD_TOOL" \
  --context "$PQ_BUILD/dora" --dockerfile "$PQ_BUILD/dora/Dockerfile" \
  --source-revision "$PQ_DORA_REV" --image "$PQ_DORA_IMAGE" --colima-profile eth2030-pq \
  --pq-profile eip8288-7188434f-pq780d3d1f-il-v1 --release-source
```

构建 helper 仅转发选定 VM 的预定义 proxy 环境，不把 proxy 凭证写入命令参数。
CL 的 target cache 由构建锁保护，并在同一 RUN 内刷新本地 Rust 源文件，避免旧产物混入。

```bash
docker image inspect "$PQ_EL_IMAGE" --format '{{json .Config.Labels}}'
docker image inspect "$PQ_CL_IMAGE" --format '{{json .Config.Labels}}'
docker image inspect "$PQ_DORA_IMAGE" --format '{{json .Config.Labels}}'
docker run --rm --network none "$PQ_EL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-aggregator "$PQ_EL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-devnet "$PQ_EL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-offline-signer "$PQ_EL_IMAGE" --help
docker run --rm --network none --entrypoint /usr/local/bin/lighthouse "$PQ_CL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/lcli "$PQ_CL_IMAGE" --version
docker run --rm --network none --entrypoint /usr/local/bin/lcli "$PQ_CL_IMAGE" pq022-builder --help
docker run --rm --network none --entrypoint cat "$PQ_CL_IMAGE" /usr/local/share/lighthouse/leanvm-revision-v022
```

验证：版本和 label 对应上面的完整 source revision；SDK pin 必须一致。
CLI helper 与服务 worker 是两个不同程序。seed 只通过离线 helper 的私有 stdin 管道传入，
服务 IPC 不接受 seed、私钥、签名计数器或签名动作。

## 4. 创建全新密钥、genesis 和未用签名历史

```bash
export PQ_ROOT=/Users/fy/Projects/.eth2030-native-8288-genesis-a
export PQ_OPS=$PQ_EL/pkg/devnet/pq8288-genesis/native_network.py
test ! -e "$PQ_ROOT"
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" create --root "$PQ_ROOT" \
  --el-image "$PQ_EL_IMAGE" --cl-image "$PQ_CL_IMAGE" --dora-image "$PQ_DORA_IMAGE" \
  --genesis-delay 900 --port-offset 0
```

此步骤只运行短期离线工具，不启动持久节点。具体依次执行：

1. 生成独立随机主种子、加密 CL keystore 的随机密码、JWT 和聚合服务 token。
2. 生成两个独立 stateless EL 钱包，分别使用 mode5 dependency wallet 和 PROOF/HASCLAIM wallet。
3. 生成16个 validator-role XMSS key 和固定 VRF root；builder 使用独立角色路径，不派生 VRF。
4. 用公开材料生成 native EL allocation、实际 EL genesis header/hash 与 CL 输入。
5. 用实际 `lcli pq-genesis` 创建 `genesis.ssz`，然后按其真实 validators root 初始化未使用历史。
6. 将每个 VC 和 builder 的 SQLite 与各自独立 fence 分开保存。

EL stateless `wallet.seed` 是0600保护的32-byte seed 文件。CL keystore 是加密文件。
不能把原始主种子、钱包 seed、密码、token、keystore 或完整 campaign 目录提交到 PR。

```bash
python3 - "$PQ_ROOT" <<'PY'
import hashlib,json,pathlib,sys
r=pathlib.Path(sys.argv[1]);m=json.loads((r/'native-campaign.json').read_text())
if m['phase']!='prepared' or m['profile']!='eip8288-7188434f-pq780d3d1f-il-v1':
    raise SystemExit('native preparation incomplete')
for name,digest in m['public_file_hashes'].items():
    if hashlib.sha256((r/name).read_bytes()).hexdigest()!=digest:
        raise SystemExit('public artifact changed: '+name)
print({k:m[k] for k in ['profile','sdk','chain_id','genesis_validators_root']})
PY
wc -c "$PQ_ROOT/validators.vrf"
sqlite3 -readonly "$PQ_ROOT/vc-1/slashing_protection.sqlite" 'PRAGMA quick_check;'
sqlite3 -readonly "$PQ_ROOT/vc-2/slashing_protection.sqlite" 'PRAGMA quick_check;'
sqlite3 -readonly "$PQ_ROOT/builder-history/history.sqlite" \
  'SELECT profile,first_leaf,last_leaf,next_leaf FROM xmss_leaf_counters_v022;'
find "$PQ_ROOT/fences" -name counter.json -print
```

验证：VRF 文件为16×1028=16448 bytes；三个数据库完整，所有未用 key 的 next_leaf
均等于 first_leaf。生成范围为0..65535，不能耗尽后归零。私有 VRF 前缀覆盖前2²⁰个
绝对 slot；其到期不能通过 post-PQ 旧登记请求改根延长。

`create` 拒绝已有目录。中断目录保留现场；没有完整初始化记录时不会启动签名器。
从已有密钥恢复必须使用其完整当前历史和 fence，不能再次作 unused 初始化。

## 5. 启动 EL、CL、VC、聚合器和 Dora

```bash
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" start --root "$PQ_ROOT"
export PQ_COMPOSE=$PQ_ROOT/native-compose.json
docker compose -f "$PQ_COMPOSE" ps
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" status --root "$PQ_ROOT" \
  > "$PQ_ROOT/captures/initial-status.json"
```

启动顺序为聚合服务 ready → 两个 EL → CL1/CL2 与 peer → 已有历史的 VC → Dora。
VC 在线启动和重启都不传 `--initialize-unused-pq-keys` 或 `--init-slashing-protection`。
当前 profile 使用 `framed-v1`；旧 serve-one 路径仍独立保留。

```bash
curl -fsS http://127.0.0.1:50001 -H 'Content-Type: application/json' \
  --data '{"jsonrpc":"2.0","id":1,"method":"eth_chainId","params":[]}'
curl -fsS http://127.0.0.1:50152/eth/v1/beacon/genesis
curl -fsS http://127.0.0.1:50152/eth/v1/config/spec
curl -fsS http://127.0.0.1:50252/eth/v1/beacon/headers/head
curl -fsS http://127.0.0.1:50080/pqc -o "$PQ_ROOT/captures/dora-pqc.html"
docker compose -f "$PQ_COMPOSE" logs --tail 40 8288-aggregator el-1 cl-1 vc-1
```

验证：chain ID 为 `0x2060`；两套 CL 使用相同 validators root 与 profile。
聚合服务状态为 IPC3/proof5、指定 SDK、相同 worker SHA/VK，计数器是服务观测值，
不能据此声称已有链上聚合。创世时间到达后，CL/EL head 应持续推进，最终化需多个 epoch。

## 6. 真正登记并启动 external builder

```bash
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" builder --root "$PQ_ROOT" \
  > "$PQ_ROOT/captures/builder-bootstrap.json"
docker compose -f "$PQ_COMPOSE" ps builder
docker compose -f "$PQ_COMPOSE" logs --tail 80 builder
sqlite3 -readonly "$PQ_ROOT/builder-history/history.sqlite" \
  'SELECT hex(substr(purpose,32,1)),count(*),min(leaf_index),max(leaf_index) FROM xmss_counter_reservations_v022 GROUP BY purpose;'
```

该流程先用现有完整 builder history/fence 签名 native preregistration（请求8），
再由真实 mode5 钱包提交并等待两个 EL 的相同 canonical receipt，以及 CL 实际 key/credential
binding。随后发送 EIP8282 的184-byte deposit，native pubkey 为16个零字节加32-byte XMSS key。
本次 PQ780d3d1f 组合使用 B0 credential；不要按普通 validator credential 编码。
deposit 计入4 ETH，另付初始请求费1 wei。PQ 的96-byte旧 deposit signature 字段不承担 PoP；
实际1556-byte ownership proof 在前一步 preregistration 中验证。

builder index 从真实 CL registry 取得。进程随后等待 deposit epoch 真正最终化、足够抵押、
当前 proposer preferences 和完整 IL，不会修改 finalized checkpoint 或使用预置活动 builder。
bid、coverage、envelope 与 preregistration 共用该 key 的一个全局 counter/fence。

验证：日志出现 `Published durable native builder bid and coverage` 和
`Published builder-owned selected native envelope`；还必须在 CL 实际选中的 signed bid、
对应 non-optimistic block/envelope 与 EL payload 中核对 builder index、完整 bid root、
execution hash、parent、request root、IL 材料和 proof，不能只凭日志判为成功。

## 7. 提交自己的 mode5 / PROOF 交易

下面从当前 nonce 构建一个7 wei转账；`wallet-0` 对应 mode5，`wallet-1` 对应 PROOF/HASCLAIM。
签名工具也支持 `nonce_keys`、受公共规则限制的 expiry/recent-root conditions 和尾部 mode4 ASSERT。

```bash
python3 - "$PQ_ROOT" <<'PY'
import json,pathlib,sys,urllib.request
r=pathlib.Path(sys.argv[1]);m=json.loads((r/'native-campaign.json').read_text());sender=m['wallets'][0]['address']
query=json.dumps({'jsonrpc':'2.0','id':1,'method':'eth_getTransactionCount','params':[sender,'latest']}).encode()
reply=json.load(urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:50001',data=query,headers={'Content-Type':'application/json'})))
spec={'kind':'dependency','sender':sender,'nonce_seq':int(reply['result'],16),'nonce_keys':[],
      'calls':[{'mode':2,'target':m['wallets'][1]['address'],'value':'7','data':'0x','execution_gas':30000,'state_gas':200000}]}
with (r/'captures/transfer-input.json').open('x') as f:json.dump(spec,f)
PY
export PQ_OFFLINE_SHA=$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["offline_signer_sha256"])' "$PQ_ROOT/native-campaign.json")
docker run --rm --network none --entrypoint /usr/local/bin/dependency8288-devnet \
  -v "$PQ_ROOT:/campaign" "$PQ_EL_IMAGE" sign \
  --signer /usr/local/bin/dependency8288-offline-signer --signer-sha256 "$PQ_OFFLINE_SHA" \
  --wallet /campaign/keys/wallet-0 --genesis /campaign/bootstrap/el-genesis.json \
  --input /campaign/captures/transfer-input.json --out /campaign/captures/transfer-signed.json
python3 - "$PQ_ROOT" <<'PY'
import json,pathlib,sys,urllib.request
r=pathlib.Path(sys.argv[1]);s=json.loads((r/'captures/transfer-signed.json').read_text())
query=json.dumps({'jsonrpc':'2.0','id':1,'method':'eth_sendDependencyWrapper8288','params':[s['wrapper']]}).encode()
reply=json.load(urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:50001',data=query,headers={'Content-Type':'application/json'})))
if reply.get('result')!=[s['id']]:raise SystemExit(reply)
print({'transaction':s['id'],'signature_hash':s['signature_hash']})
PY
```

验证：两个 EL 返回同一个成功 receipt；sender nonce 或所选 nonce manager 槽按规则推进。
随后检查真实 block 的 `dependencyProofHash`、`blockDepsHash`、非空 proof 字节，以及 CL
envelope 对应的执行块。mode1 wrapper 要携带真实递归 STARK；mode0 的7740-byte用户签名
不是聚合证明。服务 completedProofs 增加也不能替代这些链上核验。

PROOF 钱包改用 `kind=proof`、对应 sender 和 `wallet-1`，提交输出中的 `transaction`
到 `eth_sendRawTransaction`。不要把 mode5 declaration 当作 HASCLAIM 已验证 claim。

实际收据出现后，使用独立只读验收器核验该执行块。先从你刚提交交易的
`eth_getTransactionReceipt` 取 `blockHash`，填入 `PQ_BLOCK_HASH`：

```bash
export PQ_BLOCK_HASH=0x实际收据中的完整执行块哈希
"$PQ_BUILD/venv/bin/python" "$PQ_EL/pkg/devnet/pq8288-genesis/native_audit.py" \
  --root "$PQ_ROOT" --block-hash "$PQ_BLOCK_HASH" \
  --output "$PQ_ROOT/captures/native-mode5-audit.json"
```

验证：两个 EL 确认同一 canonical 执行块；独立 header/MPT/交易 ID/依赖摘要一致；
实际 SDK 接受真实聚合证明，拒绝破坏后的 proof 和 statement；两套 CL 保留同一原生
beacon block，真实 XMSS 签名通过，改变消息后失败。报告中的叶索引必须来自1556-byte
签名，不能从 slot 推算。该脚本不提交交易、不修改签名历史；性能目标已按要求暂缓。
输出文件采用独占创建，重复验收请使用新的文件名保留旧证据。

### 7.1 保留输入的原生链上工作负载

在同一条网络正常出块后运行：

```bash
"$PQ_BUILD/venv/bin/python" "$PQ_EL/pkg/devnet/pq8288-genesis/native_workload.py" \
  --root "$PQ_ROOT" --timeout 600
python3 - "$PQ_ROOT" <<'PYVERIFY'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1])/'captures/native-workload-v1/workload-report.json'
r=json.loads(p.read_text())
if not r['native_transaction_workload_passed'] or len(r['cases'])!=11:
    raise SystemExit('native transaction workload incomplete')
if not all(x['both_el_canonical_and_state_checked'] for x in r['cases']):
    raise SystemExit('paired EL canonical/state checks incomplete')
print([(x['case'],x['id'],x['block_number']) for x in r['cases']])
PYVERIFY
```

验证：mode0/mode1 wrapper、已知交易 ID 的真实引用升级、PROOF/HASCLAIM、独立 keyed nonce 与 single-use key、
recent-root 的真实写入/校验、PROOF + keyed nonce + recent-root + ASSERT 组合均有
实际 canonical receipt。ASSERT 失败案例必须回滚 body 转账并跳过后续 assertion，
保留已成功 validation prefix 的 nonce/payment。两个 EL 的历史余额和 nonce-manager
槽都必须符合规则；root 用包含它的共识 slot，不能用 timestamp 推算。

mode0/mode1 的坏 witness、重复 dependency、保留 scheme、未知引用，以及错误 recent root、
已过期 PROOF 和已消费 single-use key 都必须返回明确拒绝；
超时、繁忙或后端不可用不能计为正确拒绝。脚本还通过真实聚合服务生成两个子证明并
实际合并/裁剪，独立调用固定 SDK 验证结果。每个 mode5 执行块继续接受独立
header/MPT/交易 ID/真实 proof 和两套 CL 的 XMSS 签名核验。

所有输入、签名输出、证明和结果保留在 `captures/native-workload-v1/`；再次运行会复用
已有签名与 nonce 输入并重新核查链上状态，不初始化 XMSS、不重建 genesis。
中断或失败时保留目录修复问题后继续，不能删除它来隐藏失败。此工作负载通过只是
交易功能验收；finality、真实外部 builder/PTC/PQ IL、Dora 页面、恢复和 CI 仍需完成。

### 7.2 真实双密钥聚合与多交易 wrapper

第7.1节完整通过后，继续运行：

```bash
"$PQ_BUILD/venv/bin/python" "$PQ_EL/pkg/devnet/pq8288-genesis/native_multi_workload.py" \
  --root "$PQ_ROOT" --timeout 600
python3 - "$PQ_ROOT" <<'PYVERIFY'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1])/'captures/native-workload-v1/multi-dependency-report.json'
v=json.loads(p.read_text())
if not v['multi_dependency_functional_gate_passed'] or len(v['cases']) != 3:
    raise SystemExit('multi-dependency functional gate incomplete')
print([(r['case'],len(r['ids'])) for r in v['cases']])
PYVERIFY
```

三项分别验证 mode0 双密钥声明、mode1 双密钥聚合，以及 mode1 同时携带双声明交易和另一个发送者的完整 inline PROOF 交易。原生 mode5 帧包含两个不同密钥的真实签名声明，执行 gas 精确为6000，state gas 为0，且没有日志。通过实际聚合服务证明两个 key/message，缺失其中一个声明的证明必须被双 EL 的密码学验证拒绝。

工具使用现有两个 stateless EL 钱包，在离线 helper 的 SHA256 与 immutable image 校验后通过私有 stdin 签名；不初始化任何 CL 密钥或历史，不改变已用 genesis。所有公有输入、签名、wrapper、规范收据和 SDK/根/交易身份核验结果保存在原 workload 目录的 `multi-*` 文件中。密钥 seed、token、JWT 不写入输出。多交易 wrapper 原子进入 mempool；草案没有要求它们在同一区块执行，结果会记录真实规范区块。至少一个实际区块必须包含双声明的真实聚合证明。功能门槛通过仍不代表整个网络和 CI 已验收。

## 8. 展示和最终验收

```bash
curl -fsS http://127.0.0.1:50080/ -o "$PQ_ROOT/captures/dora-index.html"
curl -fsS http://127.0.0.1:50080/pqc -o "$PQ_ROOT/captures/dora-pqc-after-transfer.html"
curl -fsS http://127.0.0.1:50152/eth/v1/beacon/states/head/finality_checkpoints
curl -fsS http://127.0.0.1:50252/eth/v1/beacon/states/head/finality_checkpoints
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" status --root "$PQ_ROOT" \
  > "$PQ_ROOT/captures/final-status.json"
```

逐页核对首页、slots/epochs、slot详情、PQC/8288总览和块详情、交易、validator、builder
与相关下载：block/transaction/proof hash、真实字节数、依赖数量、scheme、完整 pubkey、
当前 payload 与父 request 的归属、最终化、IL 满足状态和 native PTC8。
没有 individual signature 的聚合投票不能展示推测叶索引，self-build 空签名也不能显示为 leaf0。
完整链路还需接受损坏签名/证明、缺失材料、错误 profile/leaf/nonce、服务停机、reorg、
cold fetch、登记/退出、SQL/fence恢复和保留库重启的正反例。

### 8.1 原生 PTC 观测与真实验签

新版 PQ 的 PTC 票针对同 slot，通过网络发送，不再放入下一个 block body。
Dora 的 native PTC 页和 `/api/v1/slot/{slotOrHash}/ptc_votes` 展示保留的完整
1556-byte 消息、carried leaf、签名摘要、独立观察节点与实际委员会位置。
历史上未收集到的消息显示 unavailable；不能从空表推断无人投票。
分页仅统计本页已观察到的位置，不把缺失观测称为 non-voter 或共识 quorum。

```bash
export PQ_PTC_SLOT=实际已出块且PTC投票完成的slot
curl -fsS "http://127.0.0.1:50080/api/v1/slot/$PQ_PTC_SLOT/ptc_votes" \
  > "$PQ_ROOT/captures/ptc-public-$PQ_PTC_SLOT.json"
"$PQ_BUILD/venv/bin/python" "$PQ_EL/pkg/devnet/pq8288-genesis/native_ptc_audit.py" \
  --root "$PQ_ROOT" --dora http://127.0.0.1:50080 --slot "$PQ_PTC_SLOT" \
  --output "$PQ_ROOT/captures/ptc-sdk-$PQ_PTC_SLOT" --require-present-majority
```

验证：两个 CL 的原 canonical header、state、同 slot PTC 委员会一致；两 configured
节点都保留该 slot 的观测；工具独立重算 statement/domain 并调用真实 SDK 验签，
改 message、carried leaf 期望或 signature 均拒绝。Dora 显示的签名长度、摘要、叶与
委员位置逐项匹配。`--require-present-majority` 要求真实已验签的 payload-present
席位严格超过一半；检查实际 EMPTY/late 情况时去掉此 flag，并保留实际票值，不能
把缺失、超时或错误签名计作成功。工具不证明、不签名、不访问 signer 历史。

## 9. 停机、完整备份与恢复

```bash
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" stop --root "$PQ_ROOT"
docker compose -f "$PQ_COMPOSE" ps -a
sqlite3 -readonly "$PQ_ROOT/vc-1/slashing_protection.sqlite" 'PRAGMA quick_check;'
sqlite3 -readonly "$PQ_ROOT/vc-2/slashing_protection.sqlite" 'PRAGMA quick_check;'
sqlite3 -readonly "$PQ_ROOT/builder-history/history.sqlite" 'PRAGMA quick_check;'
```

先停止 VC/builder 并检查正常退出，再停止 Dora、CL、EL 和聚合服务。备份必须包含完整
EL/CL/Dora数据库、加密 keystore/SDK material、全部 SQLite/WAL历史、builder journal、
genesis/config 和使用中的独立 fence。独立当前 fence 需另外保留；不能用旧快照覆盖它。

```bash
umask 077
export PQ_BACKUP=/Users/fy/Projects/.eth2030-native-8288-stopped-backup-a
test ! -e "$PQ_BACKUP"
mkdir "$PQ_BACKUP"
tar -C "$PQ_ROOT" --exclude=./backups -cpf "$PQ_BACKUP/complete-stopped.tar" .
shasum -a 256 "$PQ_BACKUP/complete-stopped.tar" > "$PQ_BACKUP/SHA256SUMS"
shasum -a 256 -c "$PQ_BACKUP/SHA256SUMS"
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" start --root "$PQ_ROOT"
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" status --root "$PQ_ROOT" \
  > "$PQ_ROOT/captures/resumed-status.json"
```

上述 `start` 对 stopped campaign 只打开原历史，不初始化。空目录恢复时先完整校验备份，
在全部 signer 停止的前提下恢复完整数据库、其引用的 journal 与同一独立当前 fence；
不要单独恢复 counter JSON 或 BLS interchange。root、genesis、SDK、角色/key/range、
builder index/fork、manifest 或 fence 不符都必须先修复完整恢复输入再启动。

如果需要修复 CL 后继续同一条链，先执行上面的 `stop`，编译并验证新镜像，再运行：

```bash
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" upgrade-cl --root "$PQ_ROOT" --cl-image "$PQ_CL_IMAGE"
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" start --root "$PQ_ROOT"
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" builder --root "$PQ_ROOT"
```

验证：升级命令只允许 stopped campaign，所有现有服务正常退出、三个原签名库完整，
新镜像的实际 source/SDK 文件与 label/pin 一致。它记录旧/新镜像与历史摘要，仅替换 CL
镜像引用；genesis、密钥、历史、fence、builder 已签名输入和节点数据全部保留。
`builder` 重试复用已有签名文件，不重新签署 preregistration、不重置叶索引。

### 9.1 完整停止快照与空路径恢复验收

本工具仅适用于已启动并使用过 external builder 的完整九服务网络。先执行 `stop`，
然后创建本地私有快照；工具检查所有服务的镜像、正常退出、四个数据库、三个独立
fence 和 builder journal，逐文件核对内容、权限与内部 symlink。只排除根目录下的
历史 `backups`，完整当前运行材料全部保留。快照及其 receipt 含私有材料，不能提交或上传。

```bash
export PQ_RECOVERY=$PQ_EL/pkg/devnet/pq8288-genesis/native_recovery.py
export PQ_SNAPSHOT=/Users/fy/Projects/.eth2030-native-current-snapshot-a
"$PQ_BUILD/venv/bin/python" "$PQ_RECOVERY" snapshot --root "$PQ_ROOT" --snapshot "$PQ_SNAPSHOT"
"$PQ_BUILD/venv/bin/python" "$PQ_RECOVERY" verify --snapshot "$PQ_SNAPSHOT"
```

验证：`complete=true`；snapshot 和 receipt 是新路径，源数据和服务状态在复制前后不变。
以下是停机状态下的恢复演练，必须在下一次 `start` 之前执行。它要求当前完整目录仍与
该快照逐文件完全一致，任何新签名、fence、数据库或服务退出身份变化都会拒绝恢复。
工具先准备并校验完整副本，再将原目录原样保留到新路径，并恢复到原来的空路径。
不会启动服务，不会初始化历史，也不会用旧 fence 覆盖新 fence。

```bash
export PQ_PRESERVED=/Users/fy/Projects/.eth2030-native-complete-preserved-a
"$PQ_BUILD/venv/bin/python" "$PQ_RECOVERY" restore --root "$PQ_ROOT" \
  --snapshot "$PQ_SNAPSHOT" --preserve "$PQ_PRESERVED"
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" start --root "$PQ_ROOT"
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" status --root "$PQ_ROOT" \
  > "$PQ_ROOT/captures/empty-path-restored-status.json"
```

验证：`restored_into_empty_path=true`、`histories_fences_journal_preserved=true`。
启动后仍需对照恢复前的实际 canonical receipts、header/MPT/proof、genesis、builder
registry/journal 和 Dora 下载数据，并观察新 block/aggregate/PTC 和最终化继续推进；
复制一致或 HTTP 成功不能单独代表整网恢复通过。

### 9.2 只升级 Dora，保留网络和全部索引数据

先按第3节构建并核对实际二进制来源，再设置新的 `PQ_DORA_IMAGE`。网络正在运行时可以只升级 Dora；EL、CL、VC、builder 和聚合服务继续工作。

```bash
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" upgrade-dora --root "$PQ_ROOT" --dora-image "$PQ_DORA_IMAGE"
# 验证：返回 changed=true、旧/新 source/image、完整备份相对路径及 SHA256。
# 相同镜像返回 changed=false，不停止任何服务。
python3 - "$PQ_ROOT" <<'PYVERIFY'
import json, hashlib, pathlib, sys
root = pathlib.Path(sys.argv[1])
v = json.loads((root/'native-campaign.json').read_text())
u = v['dora_upgrades'][-1]
backup = root/u['backup']
if hashlib.sha256(backup.read_bytes()).hexdigest() != u['backup_sha256']:
    raise SystemExit('Dora backup digest differs')
print('complete Dora backup verified:', u['replacement'])
PYVERIFY
PQ_PORT_OFFSET=$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["port_offset"])' "$PQ_ROOT/native-campaign.json")
curl --fail --silent "http://127.0.0.1:$((50080 + PQ_PORT_OFFSET))/" >/dev/null
curl --fail --silent "http://127.0.0.1:$((50080 + PQ_PORT_OFFSET))/pqc" >/dev/null
"$PQ_BUILD/venv/bin/python" "$PQ_OPS" status --root "$PQ_ROOT"
# 验证：双 EL/CL 继续推进；Dora 索引旧区块和新块，/pqc 使用配置的原生 profile。
```

命令验证同一 owned campaign/daemon、source/profile label、Dora 正常退出以及 SQLite `quick_check`，然后在私有 `backups/dora-upgrade-*/complete-explorer.tar` 保存整个 Dora 数据目录。它不删除或重新初始化索引，不触碰任何签名材料。停机状态下执行此命令不会启动服务；随后按第5节执行 `start`。

新版本的 signed bid 原始材料可通过 `/slot/{slot}/bidseen?authentication=1` 取回，每页最多16项，`has_more=true` 时使用 `offset=next_offset` 继续读取。每项包含完整签名、公有 signed JSON、观察节点和首次偏移；页面展示 family、长度、摘要和 carried leaf。旧版本未保留的签名不能补造成历史事实；这些字段也不表示 Dora 独立完成了 SDK 验签。启动失败或数据核验失败时保留新旧数据和日志，继续排查，不能把 HTTP 可达等同于完整 devnet 验收。

## 10. 来源和开发验收边界

协议依据为仓库固定的 [EIP-8288](../designs/eip8288-7188434f/eip-8288.snapshot.md)、
[最新版8141组合](../designs/eip8141-d44d2fd4/README.md)、
[PQ780d3d1f](https://github.com/ethereum/consensus-specs/tree/780d3d1f6f2d70e54adf277ae124a53b95011bc2/specs/_features/pq)
和 [EIP8282的0cac848b版本](https://github.com/ethereum/EIPs/blob/0cac848b7c5e1df0bc9753d510f8eae6867dfea5/EIPS/eip-8282.md)。
2026-12-09 再核对：8141 更新至 `1f9cc159`，仅把 leanSPHINCS 的规范引用改为
leanVM `f26be5b1`；该 crate 的全部52个文件与本网络固定 SDK022 完全一致，
交易布局、genesis 门控和 proving 设置均不变。PQ `901d0903` 的类型边界更新
已单独纳入 native 解码检查，合法 SSZ 和冻结根值保持不变，profile 名称继续保留。
原始比较见 [8141记录](../reviews/draft8288-runtime/upstream-eip8141-1f9cc159.json)
和 [PQ记录](../reviews/draft8288-runtime/upstream-pq-901d0903.json)。
source pin 的规则差异、私有 IL/coverage、VK/digest 与完整剩余项见
[当前接入计划](../designs/eip8288-7188434f/SDK022-PRODUCER-PQ-IL-GATES.zh-CN.md)。
本机完整验收和最终提交全部适用 CI 均通过后才发布 review-ready PR。
