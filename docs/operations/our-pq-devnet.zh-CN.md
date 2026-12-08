# 启动和运维我们自己的完整 PQ/8288 devnet

最新版 mode5 / SDK022 / 完整 IL 的新网络使用
[新的独立运维手册](our-native-pq8288-devnet.zh-CN.md)。本文保留87000095网络
的原始启动与恢复步骤，不改写旧 genesis、密钥历史或协议身份。


本文启动的是 **ETH2030 自己的独立 PQC/8288 网络**：ETH2030 原生 EL、我们维护的
Lighthouse CL/VC、我们的 PQ genesis、真实 8288 聚合 worker、Dora 和遥测收集器。

主配置为 `pq8288-87000095-sighash-v1`，从 genesis 激活本项目已集成的 PQ/8288
规则。它保留真实 SDK 聚合、完整/剥离交易共同的 signature-hash ID、XMSS 签名历史
和 genesis 绑定。这是经过明确授权并有独立身份的组合；EL、CL、genesis、聚合器和
恢复工具必须始终选择同一 profile。

以下命令按顺序在 **Bash** 中执行。所有 `/absolute/...` 均须替换为本机绝对路径。
生成新链和恢复已有链是两条不同流程；已有链直接从第 15 节开始，不能重复生成密钥。

## 1. 拓扑、目录和端口

默认先启动两个 EL/CL/VC 配对，每个 VC 持有 64 个独立验证者；再加入一个不签名的
EL/CL observer。共 128 个验证者。Dora 同时连接两组生产节点，并保存自己的数据库。

| 组件 | 实现 / 用途 | 默认本机端口 |
| --- | --- | --- |
| EL1 / EL2 / EL3 | `pkg/cmd/eth2030`，不是嵌入 Geth 的另一入口 | RPC 49001 / 49011 / 49021 |
| Engine | JWT 认证的 CL→EL 接口 | 49002 / 49012 / 49022 |
| EL metrics | 节点指标 | 49004 / 49014 / 49024 |
| CL1 / CL2 / CL3 | 我们的 Lighthouse fork | Beacon HTTP 49152 / 49252 / 49352 |
| VC1 / VC2 | 独立的验证者进程和签名历史 | 无公开端口 |
| 8288 聚合服务 | `pq-aggregator` / `pq8288-aggregator`，独立进程 | 49488；认证 HTTP |
| 本地验证 worker | 每个 EL 独立监督的 `pq8288-worker` | stdin/stdout；无 HTTP 端口 |
| Dora | 我们的 Dora fork，含当前 PQ schema | 49080 |
| Collector | OTLP HTTP；容器内另有 gRPC | 49418 |

对外映射仅绑定 `127.0.0.1`。EL 和 CL 的 P2P 在本网络的 Docker bridge 内通信。
`--port-offset 1000` 会给上表全部端口加 1000，并选择独立网络；不能仅手工改部分端口。

建议目录：

```text
/absolute/our-devnet/
  src/eth2030/                 EL 源码
  src/lighthouse/              我们的 CL/VC 源码
  src/dora/                    我们的 explorer 源码及两个子模块
  python/                     Python 工具环境
  build/                      源码归档、构建日志、镜像收据
  campaigns/pq-001/            本次私有网络；不加入 Git
    keys/                     加密密钥、密码、VRF、两套完整签名历史
    bootstrap/                EL genesis、CL 公共输入、预签名钱包交易
    network/                  CL config.yaml 和 genesis.ssz
    el-{1,2,3}/ cl-{1,2,3}/    六个独立数据库
    dora/                     SQLite 和完整 Pebble 明细库
    captures/ backups/        验收材料和完整签名历史备份
    campaign.json             不可混用的网络身份、镜像和生命周期信息
```

## 2. 环境和资源预检

需要 Git、Docker Engine、Compose v2、Python 3.10+（建议 3.12/3.14）、curl、jq。
Go/Rust/Node 构建链可以放在下面的 Docker 构建阶段中。先选好 Docker daemon，
后续构建、生成 genesis、启动和检查必须使用同一个 daemon。

```bash
set -euo pipefail
umask 077
export DEVNET_WORK=/absolute/our-devnet
export EL_REPO="$DEVNET_WORK/src/eth2030"
export CL_REPO="$DEVNET_WORK/src/lighthouse"
export DORA_REPO="$DEVNET_WORK/src/dora"
export BUILD_COLIMA_PROFILE=
mkdir -p "$DEVNET_WORK/src" "$DEVNET_WORK/build" "$DEVNET_WORK/campaigns"

git --version
python3 --version
docker version
docker compose version
docker info --format 'arch={{.Architecture}} cpus={{.NCPU}} memory={{.MemTotal}}'
df -h "$DEVNET_WORK"
docker system df
```

macOS 可使用一个**新建、专用**的 Colima profile；已有网络不要用下列命令重新配置：

```bash
export BUILD_COLIMA_PROFILE=our-pq-devnet
colima start --profile "$BUILD_COLIMA_PROFILE" --activate=false --cpus 4 --memory 10 --disk 80
unset DOCKER_CONTEXT
export DOCKER_HOST="unix://$HOME/.colima/$BUILD_COLIMA_PROFILE/docker.sock"
docker info --format 'name={{.Name}} arch={{.Architecture}} cpus={{.NCPU}} memory={{.MemTotal}}'
```

Linux 直接使用自己的 Docker daemon。macOS 的 campaign 必须放在 VM 可挂载的目录，
例如用户目录下；不要假定主机 `/tmp` 已共享。4 CPU / 10 GiB 曾完成本机验收，
但**不能在同一小 VM 同时做 CL release 链接和运行整套网络**：此前已复现 OOM。
构建应在启动前完成，或使用独立构建 VM。不要以清理现有链数据来腾空间。

构建使用下文的 `build_component.py`。Linux 默认保留当前构建环境；指定 Colima profile
时，只读取该 VM 的代理环境，使用 Docker 预定义代理参数传递给构建，不把代理值写入
命令行或镜像标签。这样可避免“VM 内下载正常，但容器退回不可达的公共 DNS”导致编译
失败；同时不改变用户的全局 Docker context。不能把依赖下载失败算成 SDK 测试成功。

## 3. 获取并固定我们自己的源码

以下目录必须是新建的源码目录，不覆盖已有工作区。CL 明确取我们的 fork，不取 stock
Lighthouse 来代替 PQ 实现。CL PR34 已普通合并到 `eth2030`，下面固定其完整实现提交
以便复现；也可选择已包含该提交的分支版本。Dora 的 genesis epoch0 修复 PR4 已合并；下面固定包含详细 PQC/8288 展示的实现。每次运维都应保存实际的三个完整 commit。

```bash
git clone --no-checkout https://github.com/alt-research/eth2030.git "$EL_REPO"
git -C "$EL_REPO" fetch https://github.com/fyInALT/eth2030.git codex/pq-local-acceptance
git -C "$EL_REPO" checkout --detach e11e6548d8dbb8d8c851123da4bc6a5ea35f946b
git clone --no-checkout https://github.com/jiayaoqijia/lighthouse.git "$CL_REPO"
git -C "$CL_REPO" checkout --detach d60a798a5754e45a44d680dc5b81576f36bf6a2b
git clone --no-checkout https://github.com/jiayaoqijia/dora.git "$DORA_REPO"
git -C "$DORA_REPO" checkout --detach 65855a49273e892129ad3aec04f6f11a4a8e40be
git -C "$DORA_REPO" submodule update --init --recursive

export EL_REVISION=$(git -C "$EL_REPO" rev-parse HEAD)
export CL_REVISION=$(git -C "$CL_REPO" rev-parse HEAD)
export DORA_REVISION=$(git -C "$DORA_REPO" rev-parse HEAD)
printf 'EL %s\nCL %s\nDora %s\n' "$EL_REVISION" "$CL_REVISION" "$DORA_REVISION"

git -C "$EL_REPO" merge-base --is-ancestor eabc924c92683e98614c4e277a648e92cc4af581 HEAD
git -C "$CL_REPO" merge-base --is-ancestor d89649ccaae3d43da5ce78c555a2e9bdeaea7aef HEAD
git -C "$DORA_REPO" merge-base --is-ancestor ccd4e522b22591619f0ecde617cecef29fcce778 HEAD
git -C "$EL_REPO" status --short
git -C "$CL_REPO" status --short
git -C "$DORA_REPO" status --short
git -C "$DORA_REPO" submodule status --recursive
```

三个祖先检查应退出 0，工作区应干净；Dora 子模块状态不能有 `-`、`+` 或 `U`。
两个 client 子模块分别保留历史 Heze/FOCIL 和当前 PQ 类型，不能互相覆盖。
本文件后续的 Dockerfile 和脚本均来自固定的 EL 源码。

本轮已合并 EL 主线为 `1bb1315c`（PR197）；上述 `e11e6548` 在它之上保留
nonce 竞态修复工具。实际新网运行镜像构建自 `1bb1315c`，发送脚本使用 `e11e6548`；
没有更改共识根值。CL 的 `d60a798a` 与维护 fork 的 `eth2030` 合并提交
`8b0baeb2` 源码树完全一致。不要用其他默认分支 HEAD 替换维护分支的完整 PQ 接入。
固定 Dora `65855a49` 保留全部已合并数据、导出与展示修复，并限制尚未最终确认/未绑定实际beacon root的交易页面缓存，避免首次提前查询后长时间看不到PQC证据。
本配置是私有 genesis 实现，公开 EIP-8288 mode5/wrapper/调度等完整支持仍待开发；
完整检查与本机新网地址见 [合并后验收](../reviews/pq-post197-local/REPORT.zh-CN.md)。

## 4. 编译 EL 和真实 PQ SDK 工具

先归档固定源码，避免把主机上其他未提交文件打进镜像。原生 SDK 需要 glibc，
使用提供的 Ubuntu/Bookworm Dockerfile，不换成 Alpine。

```bash
export EL_IMAGE=eth2030:our-pq
EL_CONTEXT=$(mktemp -d "$DEVNET_WORK/build/el-source.XXXXXX")
EL_ARCHIVE=$(mktemp "$DEVNET_WORK/build/el-source.XXXXXX.tar")
git -C "$EL_REPO" archive --format=tar --output "$EL_ARCHIVE" "$EL_REVISION:pkg"
tar -xf "$EL_ARCHIVE" -C "$EL_CONTEXT"
python3 "$EL_REPO/pkg/devnet/pq8288-genesis/build_component.py" \
  --dockerfile "$EL_REPO/pkg/devnet/pq8288-genesis/Dockerfile.el" \
  --source-revision "$EL_REVISION" --image "$EL_IMAGE" --context "$EL_CONTEXT" \
  --colima-profile "${BUILD_COLIMA_PROFILE:-}" \
  2>&1 | tee "$DEVNET_WORK/build/el-build.log"

docker run --rm "$EL_IMAGE" --version
docker run --rm --entrypoint pq8288-aggregator "$EL_IMAGE" --version
docker run --rm --entrypoint sha256sum "$EL_IMAGE" /usr/local/bin/pq8288-worker
printf '%s\n' '{"Version":2,"Action":"ready"}' | \
  docker run --rm -i --network none --entrypoint pq8288-worker "$EL_IMAGE" --serve-one | \
  jq -e '.Version==2 and .Status=="ready" and .LeanVMRevision=="17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b"'
docker image inspect "$EL_IMAGE" \
  --format 'id={{.Id}} source={{index .Config.Labels "org.opencontainers.image.revision"}} profile={{index .Config.Labels "org.eth2030.pq.profile"}}'
test "$(docker image inspect "$EL_IMAGE" --format '{{index .Config.Labels "org.opencontainers.image.revision"}}')" = "$EL_REVISION"
```

镜像同时包含 `eth2030`、`pq8288-aggregator`、`pq8288-worker`、`pq-genesis-keys`、`pq-devnet-genesis`。
不要仅更换 EL 二进制后声称 SDK 也升级；本组合保持已验收的 SDK 0.19.2 /
`17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b`。实际 worker 的 SHA256 会在准备阶段冻结。

## 5. 编译 CL、VC 和 lcli

用 Git tar 归档保留精确的符号链接内容。不要使用会规范化符号链接目标的解包方式；
例如 Python tarfile 的 `filter=data` 曾改变源码链接，随后被构建完整性检查拒绝。
Dockerfile 会 fetch 指定完整 commit，校验归档中的 tracked source，生成真实版本信息。

```bash
export CL_IMAGE=lighthouse:our-pq
CL_CONTEXT=$(mktemp -d "$DEVNET_WORK/build/cl-source.XXXXXX")
CL_ARCHIVE=$(mktemp "$DEVNET_WORK/build/cl-source.XXXXXX.tar")
git -C "$CL_REPO" archive --format=tar --output "$CL_ARCHIVE" "$CL_REVISION"
tar -xf "$CL_ARCHIVE" -C "$CL_CONTEXT"
cp "$EL_REPO/pkg/devnet/pq8288-genesis/Dockerfile.cl" "$CL_CONTEXT/Dockerfile"
python3 "$EL_REPO/pkg/devnet/pq8288-genesis/build_component.py" \
  --dockerfile "$CL_CONTEXT/Dockerfile" --source-revision "$CL_REVISION" \
  --source-repository https://github.com/jiayaoqijia/lighthouse.git \
  --image "$CL_IMAGE" --context "$CL_CONTEXT" --colima-profile "${BUILD_COLIMA_PROFILE:-}" \
  2>&1 | tee "$DEVNET_WORK/build/cl-build.log"

docker run --rm "$CL_IMAGE" --version
docker run --rm --entrypoint lcli "$CL_IMAGE" --help | grep pq-genesis
docker run --rm --entrypoint cat "$CL_IMAGE" /usr/local/share/lighthouse/leanvm-revision
test "$(docker image inspect "$CL_IMAGE" --format '{{index .Config.Labels "org.opencontainers.image.revision"}}')" = "$CL_REVISION"
docker image inspect "$CL_IMAGE" --format 'id={{.Id}} arch={{.Architecture}}'
```

这个镜像中的 `lighthouse bn`、`lighthouse vc` 和 `lcli` 来自同一提交。
实际版本输出应带该提交的缩写。生产镜像使用真实加密，不能带 `fake_crypto`，
不能启用 `--allow-unbound-pq-devnet-leaf-indices`。

## 6. 编译 Dora 并准备遥测镜像

```bash
export DORA_IMAGE=dora:our-pq
git -C "$DORA_REPO" submodule update --init --recursive
git -C "$DORA_REPO" submodule status --recursive
python3 "$EL_REPO/pkg/devnet/pq8288-genesis/build_component.py" \
  --dockerfile "$DORA_REPO/Dockerfile" --source-revision "$DORA_REVISION" \
  --image "$DORA_IMAGE" --context "$DORA_REPO" --colima-profile "${BUILD_COLIMA_PROFILE:-}" \
  2>&1 | tee "$DEVNET_WORK/build/dora-build.log"
test "$(docker image inspect "$DORA_IMAGE" --format '{{index .Config.Labels "org.opencontainers.image.revision"}}')" = "$DORA_REVISION"
docker image inspect "$DORA_IMAGE" \
  --format 'id={{.Id}} source={{index .Config.Labels "org.opencontainers.image.revision"}} profile={{index .Config.Labels "org.eth2030.pq.profile"}}'

docker pull otel/opentelemetry-collector-contrib:0.117.0
docker image inspect otel/opentelemetry-collector-contrib:0.117.0 --format '{{.Id}}'
```

不能用 stock Dora 的首页可访问代替 PQ 索引验收。我们的版本还修复了 ePBS 延迟载荷
未就绪时的崩溃。runner 给 Dora 设置 `SIGINT`，与它的正常退出处理匹配；原默认
`SIGTERM` 曾导致异常退出。镜像本身和后续正常退出状态都要验证。

## 7. 安装工具、生成全新的验证者密钥

```bash
python3 -m venv "$DEVNET_WORK/python"
export PY="$DEVNET_WORK/python/bin/python"
"$PY" -m pip install -r "$EL_REPO/pkg/devnet/pq8288-genesis/requirements.txt"
"$PY" -c 'import Crypto,rlp; from trie import HexaryTrie; print("tool dependencies OK")'

export PQ_CAMPAIGN="$DEVNET_WORK/campaigns/pq-001"
test ! -e "$PQ_CAMPAIGN"
mkdir -m 700 "$PQ_CAMPAIGN"
export PORT_OFFSET=0
docker run --rm --network none --entrypoint pq-genesis-keys \
  -v "$PQ_CAMPAIGN:/campaign" "$EL_IMAGE" \
  -out /campaign/keys -count 128 -chain-id 1337

"$PY" - "$PQ_CAMPAIGN" <<'PY'
import json,sys
from pathlib import Path
r=Path(sys.argv[1]); v=json.loads((r/'keys/public.json').read_text())
assert v['chain_id']==1337 and v['never_signed'] and len(v['validators'])==128
assert not list(r.rglob('slashing_protection.sqlite*'))
for i in (1,2):
    assert (r/f'keys/vc-{i}/pq_validator_definitions.yml').is_file()
assert (r/'keys/validators.vrf').is_file()
assert (r/'keys/password.txt').is_file()
print('128 fresh, never-signed validators; two independent VC directories')
PY
```

等待生成完成后再计算 genesis 时间。这里生成加密 ERC-8519 keystore、随机密码、
VRF artifact 和公共记录；不把明文 seed 写入磁盘。完整 `keys/` 必须私有保存。
后续签名会创建不可丢失的持久化历史。不要输出密码，也不要上传整个 campaign。

## 8. 创建我们自己的 EL 和 CL genesis

`prepare` 先根据真实 EL genesis header 生成 CL 公共输入，再调用同版本 `lcli
pq-genesis` 创建 SSZ。它同时生成 JWT、三个 EL/CL 数据目录、Dora 配置、遥测配置和
固定的预签名钱包负载；不是把两个不相关的 genesis 文件拼在一起。

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" prepare \
  --root "$PQ_CAMPAIGN" --el-image "$EL_IMAGE" --cl-image "$CL_IMAGE" \
  --dora-image "$DORA_IMAGE" --transactions 144 --wallets 3 \
  --without-exit-validator --execution-timeout-multiplier 3 --execution-storage docker-volume \
  --genesis-delay 600 --port-offset "$PORT_OFFSET"

jq -e '.profile=="pq8288-87000095-sighash-v1" and .phase=="prepared" and .transactions==144 and .aggregation_service_required==true and .prover.protocol==2' "$PQ_CAMPAIGN/campaign.json"
test -s "$PQ_CAMPAIGN/aggregator.token"
test -s "$PQ_CAMPAIGN/network/genesis.ssz"
"$PY" - "$PQ_CAMPAIGN" <<'PY'
import hashlib,json,sys
from pathlib import Path
r=Path(sys.argv[1]); receipt=json.loads((r/'bootstrap/receipt.json').read_text())
cl=json.loads((r/'bootstrap/cl-input.json').read_text())
assert receipt['validator_count']==128 and len(cl['validators'])==128
assert receipt['genesis_time']==cl['genesis_time']
assert receipt['genesis_hash']==cl['eth1_block_hash']==cl['execution_payload_header']['block_hash']
txs=json.loads((r/'bootstrap/transactions.json').read_text())
assert len(txs)==144 and len({x['sender'] for x in txs})==3
for name in ('bootstrap/el-genesis.json','network/genesis.ssz','network/config.yaml'):
    print(name,hashlib.sha256((r/name).read_bytes()).hexdigest())
print('EL/CL genesis binding and fixed 144-transaction inventory OK')
PY

export PQ_PROJECT=$(jq -r .project "$PQ_CAMPAIGN/campaign.json")
DC=(docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" --profile observer)
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" --profile observer config --quiet
```

`--without-exit-validator` 保持恰好 128 人。需要验证真实 eligible exit 时，用另一套
**新密钥、新目录**省略该参数，形成 129 人网络；最后一笔 exit 必须等到实际 CL 状态
满足资格后才能提交，不能把 unknown-key 或过早被忽略的请求算作成功退出。

macOS/Colima 的 EL 数据使用 `docker-volume`，留在 VM 原生文件系统中；旧网络没有此字段
时保留原 bind 模式。同一份约 15.5 万文件的完整保留库，原代码在共享目录打开需
175.5 秒、原生卷为 1.53 秒。导入成本单独计时，不能计作启动通过。
卷不是可丢弃缓存：完整快照必须包含所有已使用 EL 的 tar，恢复只允许空的自有卷。
首次启动前，限制首批交易为 36 笔，为后续服务恢复和模式切换保留新负载。
该函数仅修改负载准入上限，不改变 genesis、交易字节或签名历史：

```bash
admit_workload() {
  "$PY" - "$EL_REPO" "$PQ_CAMPAIGN" "$1" <<'PY'
import sys
from pathlib import Path
sys.path.insert(0,str(Path(sys.argv[1])/'pkg/devnet/pq8288-genesis'))
import full_network as n
root=Path(sys.argv[2]); value=n.metadata(root); limit=int(sys.argv[3])
assert 0<=limit<=value['transactions']
value['workload_limit']=limit; n.write_json(root/'campaign.json',value)
print('workload admission limit',limit)
PY
}
admit_workload 36
```

完整 native IL 材料需要显式的 Engine 请求容量。生成的三台 EL（包括 observer）
均带 `--engine.max_request_size 67108864`；节点的一般默认值仍为5 MiB。
64 MiB 是私有 HTTP 传输容量，不是区块/证明大小或共识截止时间的放宽。
实际 HTTP 容量回归传输了52,948,120字节，包含16份满尺寸原始证明材料、
接近8 MiB的交易数据和1 MiB最终证明；它验证传输和字节保留，不以占位证明
代替真实 SDK 验收。最大请求下的实际出块/聚合时限仍须在最终 native 网络验证。

启动前验证所有 EL 的参数（这条检查不启动服务）：

```bash
jq -e '[.services | to_entries[] | select(.key | test("^el-[123]$"))
  | .value.command | index("--engine.max_request_size") as $i
  | ($i != null and .[$i+1] == "67108864")] | length == 3 and all' \
  "$PQ_CAMPAIGN/compose.json"
```

## 9. 第一次启动并逐层检查

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" start --root "$PQ_CAMPAIGN"
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" --profile observer ps -a
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" status --root "$PQ_CAMPAIGN" | jq .
```

`start` 先启动独立聚合服务并验证真实 SDK/worker 身份，再启动 collector、EL1/2、CL1，取 CL1 的真实 ENR，连接两个 EL，再启动 CL2、
两个 VC 和 Dora。第一次、且仅第一次启动未签名的验证者时使用初始化参数。
`compose-initial.json` 只用于这一过程；后续恢复使用 `compose.json`。

聚合服务必须单独检查，不能以 EL 或 CL 进程正常代替它：

```bash
export WORKER_SHA256=$(jq -r .worker_sha256 "$PQ_CAMPAIGN/campaign.json")
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" exec -T pq-aggregator \
  pq8288-aggregator health --worker-sha256 "$WORKER_SHA256" --token-file /aggregator.token | jq .
test "$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$((49488+PORT_OFFSET))/readyz")" = 401
```

健康响应应是固定 SDK/worker、`status=ready`、`capacity=2`。尚无交易时完成计数为零是
正常状态；真正的聚合验收还要验证后续 `completedProofs` 增长和对应区块证明的生成日志。
认证 token 自动生成并私有挂载，不能把 token 内容粘到终端日志或 PR。

定义检查命令，端口跟随本次 campaign：

```bash
export EL_RPC="http://127.0.0.1:$((49001+PORT_OFFSET))"
export CL_HTTP="http://127.0.0.1:$((49152+PORT_OFFSET))"
export DORA_HTTP="http://127.0.0.1:$((49080+PORT_OFFSET))"
rpc() { curl -fsS "$EL_RPC" -H 'Content-Type: application/json' \
  --data "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"$1\",\"params\":${2:-[]}}"; }

rpc eth_chainId | jq -e '.result=="0x539"'
rpc admin_nodeInfo | jq -e '.result.enode|startswith("enode://")'
rpc net_peerCount | jq .
rpc eth_getBlockByNumber '["0x0",false]' | jq -r .result.hash
jq -r .genesis_hash "$PQ_CAMPAIGN/bootstrap/receipt.json"
curl -fsS "$CL_HTTP/eth/v1/beacon/genesis" | jq .data
curl -fsS "$CL_HTTP/eth/v1/config/spec" | jq -e '.data.CONSENSUS_PROFILE=="pq8288-87000095-sighash-v1"'
curl -fsS "$CL_HTTP/eth/v1/node/peer_count" | jq .data
curl -fsS "$CL_HTTP/eth/v1/node/syncing" | jq .data
curl -fsS "$DORA_HTTP/" -o /dev/null -w 'Dora HTTP %{http_code}\n'
```

EL 区块 0 hash 必须等于 bootstrap 收据；CL genesis 时间必须等于公共输入。
在 genesis 前不要求出块。genesis 后要观察区块增长；最终应非 optimistic、EL online、
sync distance 为零。先两对节点时每个应有一个 peer，加入 observer 后应有两个。

```bash
rpc eth_blockNumber
curl -fsS "$CL_HTTP/eth/v1/beacon/states/head/finality_checkpoints" | jq .data
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" logs --tail 80 el-1 cl-1 vc-1 dora
```

等待多个 epoch 后检查真正的最终确定，不能只根据进程 running 或首页 HTTP 200 判断成功。
这里每 slot 6 秒、每 epoch 8 slot；若持续不最终确定，按第 14 节诊断。

## 10. 发送真实负载、加入 observer、验证 PQ/8288

负载在 genesis 准备阶段已由三个独立 stateless PQ 钱包签好，共 144 笔。钱包私钥没有
导出；monitor 只发送固定字节，不重新签名，也不重复使用 XMSS 请求签名。

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_monitor.py" \
  --root "$PQ_CAMPAIGN" --duration 7200 --interval 6 \
  > "$PQ_CAMPAIGN/captures/monitor-command.log" 2>&1 &
export MONITOR_PID=$!
kill -0 "$MONITOR_PID"

curl -fsS "$CL_HTTP/eth/v1/beacon/states/head/finality_checkpoints" | jq -e '.data.finalized.epoch|tonumber>0'
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" observer --root "$PQ_CAMPAIGN"
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" status --root "$PQ_CAMPAIGN" | jq .
curl -fsS "$CL_HTTP/eth/v1/node/peer_count" | jq -e '.data.connected=="2"'
```

加入 observer 前应已有真正最终确定；若 epoch 仍为 0，先等待链进展，再执行加入步骤。observer 从自己的空库同步，不复制生产节点数据库。monitor 把每次采样写入新的
`captures/monitor-*.jsonl`。monitor 捕获错误后会继续采样，因此**它退出 0 不代表验收通过**：

```bash
jq -c 'select(has("error"))|{time,error}' "$PQ_CAMPAIGN"/captures/monitor-*.jsonl
jq -c '{time,receipts:(.receipts|length),submitted:(.submitted|length)}' \
  "$PQ_CAMPAIGN"/captures/monitor-*.jsonl | tail -10

export TX_ID=$(jq -r '.[0].id' "$PQ_CAMPAIGN/bootstrap/transactions.json")
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_capture.py" --root "$PQ_CAMPAIGN" --transaction "$TX_ID" --require-service-proving
```

最后一条命令要求收据 canonical 且 finalized、三节点块 hash 一致、真实非空聚合证明
与依赖承诺一致，并通过真正 SDK 的正例、损坏证明和改变 claim 的负例。未到最终确定
时命令应失败，等待真实链进展后重试，不能改预期值。
`--require-service-proving` 还核对本次服务实例的实际 image、启动时间和**该区块证明 SHA256**
对应的生成收据；单独增加服务计数不能替代这个绑定检查。

## 11. 验证聚合服务故障恢复和三种传输

首批严格验收成功后，结束本次启动的 monitor，避免多进程重复发送同一固定负载。
原始采样文件全部保留；后续每个模式只运行一个 foreground monitor。

```bash
kill -TERM "$MONITOR_PID"
wait "$MONITOR_PID" || test "$?" = 143
```

保持 limit=36，正常停止聚合服务，验证已有聚合证明的历史导入和本地验证仍可工作：

```bash
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" stop pq-aggregator
AGG_CONTAINER=$(docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" ps -aq pq-aggregator)
docker inspect "$AGG_CONTAINER" | jq -e '.[0].State|.Status=="exited" and .ExitCode==0 and .OOMKilled==false'
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" status --root "$PQ_CAMPAIGN" | jq .
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_capture.py" --root "$PQ_CAMPAIGN" --transaction "$TX_ID"
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" start pq-aggregator
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" exec -T pq-aggregator \
  pq8288-aggregator health --worker-sha256 "$WORKER_SHA256" --token-file /aggregator.token
admit_workload 72
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_monitor.py" --root "$PQ_CAMPAIGN" --duration 600 --interval 6
NEXT_TX=$(jq -r '.[36].id' "$PQ_CAMPAIGN/bootstrap/transactions.json")
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_capture.py" --root "$PQ_CAMPAIGN" --transaction "$NEXT_TX" --require-service-proving
```

恢复后必须看到新的非空 aggregate、匹配该实例生成日志的 proof SHA256、正确依赖集和
真实最终确定；旧实例的证明不能充当本次生成证据。故障期间已有完整 witness 的交易
允许按现有私有规则保留 inline 证明出块，这是现有功能，不能删除；这种区块不能当作
非空 8288 aggregate 的成功样本。上述演练固定负载上限，避免把这种合法降级误算为聚合。

继续使用保留库流程切换另外两种传输。每次先保存完整签名历史，再恢复聚合服务和节点；EL 就绪上限仍为 300 秒。

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" restart --root "$PQ_CAMPAIGN" --transport waggle
admit_workload 108
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_monitor.py" --root "$PQ_CAMPAIGN" --duration 600 --interval 6
NEXT_TX=$(jq -r '.[72].id' "$PQ_CAMPAIGN/bootstrap/transactions.json")
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_capture.py" --root "$PQ_CAMPAIGN" --transaction "$NEXT_TX" --require-service-proving
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" restart --root "$PQ_CAMPAIGN" --transport announce-pull
admit_workload 144
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_monitor.py" --root "$PQ_CAMPAIGN" --duration 600 --interval 6
NEXT_TX=$(jq -r '.[108].id' "$PQ_CAMPAIGN/bootstrap/transactions.json")
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_capture.py" --root "$PQ_CAMPAIGN" --transaction "$NEXT_TX" --require-service-proving
```

严格检查要求新的最终确定已经到达；如尚未到达，先核对状态并等待实际链进展。不要增大就绪上限、绕过验证或换一笔旧实例交易凑数。

## 12. 全负载与 CL/EL 历史完整验收

全部交易的历史恢复验收使用下列命令。它逐笔比较三节点的全部收据，并对每个不同的证明区块执行真实 SDK 正例、损坏证明和改变 claim 负例，独立重建交易根、header 和依赖承诺，验证历史应用状态；同时比较三个 CL 保存的 canonical beacon root、完整 envelope proof、原始 preregistration/exit request 字节及 requests hash。每个钱包最终 nonce 应为 48，最终状态为 128 名 active、unslashed 验证者。

原有私有规则允许服务忙碌或候选块超时时保留完整 inline witness。全量验收单独核对这类区块：aggregate/dependency 承诺必须为空、三 EL 的完整交易必须逐字等于冻结原文、私有 ID 与交易根必须正确；并用隔离的真实 SDK 对原始 witness 生成和验证离线证明及负例。该离线证明不写回链，也不计作链上 aggregate。严格 `--require-service-proving` 验收仍只接受真实非空链上 aggregate，不能拿 inline 区块替代。

这一步验证历史，不要求历史证明由当前重启后的服务实例生成；新实例生成证据已在前一节单独核对。128 人网络中的 unknown-key exit 请求只证明字节保留，不构成 eligible validator 成功退出。

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_acceptance.py" --root "$PQ_CAMPAIGN"
```

## 13. 验证 Dora 的实际索引和遥测

```bash
curl -fsS "$DORA_HTTP/tx/$TX_ID" -o /dev/null -w 'transaction page HTTP %{http_code}\n'
"${DC[@]}" stop dora
docker inspect "$("${DC[@]}" ps -aq dora)" | jq -e '.[0].State|.Status=="exited" and .ExitCode==0 and .OOMKilled==false'
"$PY" - "$PQ_CAMPAIGN" <<'PY'
import json,sqlite3,sys
from pathlib import Path
r=Path(sys.argv[1]); expected={bytes.fromhex(x['id'][2:]) for x in json.loads((r/'bootstrap/transactions.json').read_text())}
with sqlite3.connect((r/'dora/explorer.sqlite').resolve().as_uri()+'?mode=ro',uri=True) as db:
    assert db.execute('PRAGMA quick_check').fetchall()==[('ok',)]
    indexed={x[0] for x in db.execute('SELECT DISTINCT tx_hash FROM el_transactions')}
    assert expected<=indexed
print('Dora SQLite healthy; every frozen workload transaction is indexed')
PY
"${DC[@]}" start dora
test -s "$PQ_CAMPAIGN/telemetry/events.jsonl"
head -c 1 "$PQ_CAMPAIGN/telemetry/events.jsonl" >/dev/null
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" logs --tail 40 collector dora
```

必须同时验证 transaction page、数据库中的真实 transaction hash 和持续索引进展。宿主机仅在 Dora 正常停写后读取 SQLite；检查失败时保留数据库并排查，不自动覆盖或恢复旧库。
CL 已启用 `--archive`；Dora 开启 execution indexer，并保留 SQLite 和 Pebble 两部分。
只备份 SQLite 或关闭 archive 会丢失完整历史重扫能力。遥测原始文件可能很大，按本机
保留策略归档，不把整份私有 campaign 上传到 CI。

### 13.1 验证 8288/PQC 展示和聚合服务状态

runner 自动生成 Dora 的服务 endpoint、凭据路径和固定 worker SHA-256，并挂载只读
聚合 token 文件。token 内容不会写入 YAML 或浏览器，compose 再生成时仍保留挂载。
Dora 只发送认证的 `GET /readyz`，不会提交证明任务。服务计数在重启后清零，与链上
历史聚合数量不同；零次进程请求不代表没有历史聚合。

```bash
curl -fsS "$DORA_HTTP/pqc" -o "$DEVNET_WORK/evidence/dora-pqc-overview.html"
"$PY" - "$DORA_HTTP" "$DEVNET_WORK/evidence" <<'PY'
import json,re,sys,urllib.request
from pathlib import Path
base=sys.argv[1]; evidence=Path(sys.argv[2]); html=(evidence/'dora-pqc-overview.html').read_text()
links=list(dict.fromkeys(re.findall(r'href="(/slot/0x[0-9a-f]{64}/pqc)"',html)))
assert links, 'Wait for real nonempty payloads to be indexed'
selected=None
for link in links:
    with urllib.request.urlopen(base+link+'?format=json',timeout=15) as response:
        block=json.load(response)
    if block.get('payload_canonical')=='canonical' and block.get('aggregation',{}).get('status')=='aggregate':
        selected=block;break
assert selected, 'No canonical aggregate payload on this page'
assert selected['envelope_root']==selected['root']
assert selected['commitments']['status']=='match'
assert selected['aggregation']['claim_count']>0
with urllib.request.urlopen(base+'/slot/'+selected['root']+'/pqc/proof',timeout=15) as response:
    proof=response.read()
assert len(proof)==selected['aggregation']['proof_bytes']
(evidence/'dora-pqc-block.json').write_text(json.dumps(selected,indent=2)+'\n')
(evidence/'dora-pqc-proof.bin').write_bytes(proof)
print('canonical aggregate:',selected['slot'],len(proof),'bytes')
PY
```

浏览器从首页 **PQC / EIP-8288** 进入，检查 aggregate/inline 区块、真实 PROOF
公钥与消息、header 哈希绑定、原始保留 wire/proof 下载和交易 inclusion 链接。
CL 的 XMSS 叶索引、VRF、attestation proof 单独展示；登记和退出请求区分当前/父
payload。哈希绑定成功不等于 Dora 执行了密码学证明验证。

总览保留 losing payload 历史，但仅把 EL 的 `block number → hash` 映射确认的
独立 canonical payload 计入指标。beacon finality 不能替代 EL inclusion；旧索引标志
与当前 EL 映射不一致时会明确显示。小批次 proof 可能大于原始签名材料，不虚报压缩。

## 14. 日常健康检查和故障定位

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" status --root "$PQ_CAMPAIGN" | jq .
rpc eth_getBlockByNumber '["finalized",false]' | jq '.result|{number,hash,stateRoot}'
curl -fsS "$CL_HTTP/eth/v1/beacon/states/head/finality_checkpoints" | jq .data
curl -fsS "$CL_HTTP/eth/v1/node/syncing" | jq .data
docker stats --no-stream --format '{{.Name}} {{.MemUsage}} {{.CPUPerc}}'
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" --profile observer ps -a
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" exec -T pq-aggregator \
  pq8288-aggregator health --worker-sha256 "$WORKER_SHA256" --token-file /aggregator.token
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" logs --tail 30 pq-aggregator
```

成功条件是三个节点具有共同最终确定检查点、CL/EL online 且非 optimistic、两个 peer、
完整历史和正确交易效果，而不是短暂的 head 一致。跨 epoch 采样可遇到瞬时差异，重复
查询共同 finalized checkpoint；不能把各节点不同时间的 head hash 硬改成预期值。

| 现象 | 优先检查 | 不要采取的措施 |
| --- | --- | --- |
| EL RPC 未就绪 | EL 日志、原启动时间、磁盘 I/O、是否正在恢复持久化数据 | 重建 genesis、删库 |
| Engine 401/认证失败 | CL 使用的 JWT 文件和 Engine endpoint 是否匹配 | 关闭认证 |
| CL optimistic / EL offline | Engine 返回值、fork/profile、载荷导入日志 | 跳过执行验证 |
| finality 长时间不增长 | 三节点 fork choice、peer 数和拒绝原因、VC duties | trusted-peer 豁免、禁用评分 |
| 钱包没有收据 | monitor error、当前 nonce、pool 拒绝原因、真实证明和 gas | 换 ID、改签名或重复签 XMSS 请求 |
| Dora 只有首页正常 | 索引日志、历史 state API、SQLite transaction inventory | 以 HTTP 200 代替索引成功 |
| 退出码 137 / OOM | 容器 State、VM 内存、是否同时执行 release 链接 | 丢弃失败报告或清空签名库 |

```bash
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" logs --tail 200 el-1 el-2 cl-1 cl-2 vc-1 vc-2 dora
docker inspect "${PQ_PROJECT}-el-1-1" --format '{{json .State}}'
docker inspect "${PQ_PROJECT}-cl-1-1" --format '{{json .State}}'
```

## 15. 保留库重启、切换传输和升级

**不得再次执行第 7～9 节的生成/首次启动。** 正常恢复必须保留整个 campaign，特别是
最新 `slashing_protection.sqlite`、所有 PQ key/history 文件、genesis 绑定和叶索引保留记录。
单独恢复 keystore 不构成安全恢复；更旧的签名库也不能覆盖更新的记录。

先记录 baseline，再使用支持的恢复命令：

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" status --root "$PQ_CAMPAIGN" \
  > "$PQ_CAMPAIGN/captures/before-manual-maintenance.json"
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" restart \
  --root "$PQ_CAMPAIGN" --transport announce-pull
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" status --root "$PQ_CAMPAIGN" | jq .
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_capture.py" --root "$PQ_CAMPAIGN" --transaction "$TX_ID"
```

helper 会先停两套 VC，要求正常退出和 SQLite integrity，通过后备份其完整目录及所有
文件 hash，再停止 CL/EL 和聚合服务，检查聚合服务正常退出，随后先恢复聚合服务，再从正常
`compose.json` 恢复节点。恢复后的参数不能出现
`--init-slashing-protection`、`--initialize-unused-pq-keys` 或 unbound-leaf 豁免。
传输可选 `gossipsub`、`waggle`、`announce-pull`；CL 和 VC 必须一致。

恢复历史收据/证明使用不带 `--require-service-proving` 的命令：聚合器是无签名密钥的
无状态生成服务，重启后的计数从零开始；历史证明保存在 EL/CL，并由每个 EL 本地验证。
如需验证重启后的新生成链路，须预留尚未发送的负载、包含新交易，再使用严格生成检查。
不能把旧区块计为新服务实例生成的区块。

```bash
"$PY" - "$EL_REPO" "$PQ_CAMPAIGN" <<'PY'
import json,sys
from pathlib import Path
sys.path.insert(0,str(Path(sys.argv[1])/'pkg/devnet/pq8288-genesis'))
import full_network as n
r=Path(sys.argv[2]); v=n.metadata(r)
for i in (1,2):
    container=n.compose(r,'ps','-q',f'vc-{i}').strip()
    info=json.loads(n.docker('inspect',container))[0]
    args=info['Config']['Cmd']
    assert info['State']['Running'] and not info['State']['OOMKilled']
    assert not any(x in args for x in ('--init-slashing-protection','--initialize-unused-pq-keys','--allow-unbound-pq-devnet-leaf-indices'))
    assert args[args.index('--pq-aggregate-transport')+1]==v['transport']
print('resumed signers use retained histories and matching transport')
PY
```

目前记录的性能缺口：host-mounted 保留库启动曾测得生产 EL 约 368 秒、observer 约
727 秒，超过 helper 原有 300 秒门槛。超时不等于数据库损坏；应保存失败报告和日志，
检查进程是否仍在恢复，不能重跑 first start、删库、加初始化参数，或把更长 timeout
写成已通过原验收。该问题的修复和重新测量见本网络的聚合服务与运维开发计划。

CL 升级使用已完成源码、构建和测试验证的镜像：

```bash
export CL_UPGRADE_IMAGE=lighthouse:our-pq-next
docker image inspect "$CL_UPGRADE_IMAGE" \
  --format 'id={{.Id}} source={{index .Config.Labels "org.opencontainers.image.revision"}}'
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/full_network.py" restart \
  --root "$PQ_CAMPAIGN" --transport announce-pull --upgrade-cl-image "$CL_UPGRADE_IMAGE"
```

镜像必须保留相同 profile。升级前后记录 actual image ID/source；不能改用 tag 推测已运行
版本。EL 升级也必须同时保留原 SDK worker/hash、配置和数据库，并经过 source-bound
的保留库验收。重新生成 genesis 不属于升级。

## 16. 完整停机快照和恢复边界

如本次启动的 monitor 仍在运行，先用本 shell 保存的 MONITOR_PID 发送 SIGTERM 并等待退出，禁止按进程名停止其他 campaign。

签名历史必须在 signer 正常停止后备份。需要全链快照时先结束本节末尾说明的 monitor，再停止整个自有项目，不能只复制
正在写入的 SQLite 主文件。下面只操作当前 campaign 的服务，不清理其他网络：

```bash
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" stop vc-1 vc-2
for name in vc-1 vc-2; do
  docker inspect "${PQ_PROJECT}-${name}-1" \
    --format 'running={{.State.Running}} exit={{.State.ExitCode}} oom={{.State.OOMKilled}}'
done
```

两者必须 `running=false exit=0 oom=false`，否则停止后续恢复操作并诊断。

```bash
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" --profile observer \
  stop cl-1 cl-2 cl-3 dora el-1 el-2 el-3 pq-aggregator collector
docker compose -p "$PQ_PROJECT" -f "$PQ_CAMPAIGN/compose.json" --profile observer ps -a
export PQ_SNAPSHOT="$DEVNET_WORK/campaigns/pq-001-stopped-snapshot-$(date -u +%Y%m%dT%H%M%SZ)"
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/cold_snapshot.py" snapshot \
  --root "$PQ_CAMPAIGN" --out "$PQ_SNAPSHOT"
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/cold_snapshot.py" verify --out "$PQ_SNAPSHOT"
```

这里保留完整 keys、EL/CL 数据、Dora SQLite/Pebble、genesis、JWT、manifest 和日志；
只排除根目录已经单独保存的历史 `backups`，不删除原件。工具同时检查复制前后的所有
服务身份和正常停止状态、每个文件的 hash/权限、目录与符号链接、完整签名历史和绑定。
FileDB 的 `wal -> data-v2` 防旧读者链接必须原样保留，不能跟随链接复制成普通目录。
验证收据保存在 `$PQ_SNAPSHOT.receipt.json`，只在全部检查后标记 complete；失败产物
会保留为 incomplete，不能用于恢复。快照含秘密，必须私有加密保存。

恢复必须使用**最新完整历史**，并回到 `campaign.json` 记录的原绝对路径及同一 profile。
一旦快照之后又发生签名，旧快照中的 signer history 就不能直接恢复；要保留并核对
最新历史中每个 `(validator_id, leaf_index, signing_root)` 和 genesis 绑定。
磁盘损坏而无法证明最后历史完整时，不得初始化成“未使用的密钥”。

正常停机后的同目录恢复可再次执行第 15 节的 `restart`，它会校验历史、保存新的完整
signer 备份、使用非初始化参数恢复服务。灾难恢复时先隔离原目录，保留所有可能更新
的历史；不要对现有目录直接 `rsync --delete`，也不要把一份旧 SQLite 覆盖上去。

恢复后至少重复：共同 fresh finality、全部钱包收据/nonce、真实 SDK proof 正负例、
Dora transaction inventory，以及旧 signed-leaf/root 集合是当前集合的子集检查。
只看到数据库 quick_check=ok 不能证明没有签名历史回滚。

```bash
"${DC[@]}" stop vc-1 vc-2
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/cold_snapshot.py" history-check \
  --root "$PQ_CAMPAIGN" --baseline-keys "$PQ_SNAPSHOT/keys"
# 检查成功后才恢复；失败时保留全部当前数据库和 journal/WAL，先排查，禁止回滚。
"${DC[@]}" start vc-1 vc-2
```

先确认 DC 指向本 campaign 的非首次初始化 Compose 配置。此检查要求两套 VC
均已正常退出（exit 0、无 OOM），并在检查前后核对相同容器身份。不要在宿主机
直接打开虚拟机内正在写入的 SQLite：两套内核的文件锁不能作为同一 SQLite 锁使用，
rollback journal 与 WAL 都涉及此边界。独立的冷备份核对不会要求停止其他网络。

这条命令只读核对两套 VC 的旧 leaf/index/root 保留集合和完全一致的 genesis 绑定，
允许新记录增加，拒绝回滚、替换某个已保留 signing root 或换绑到另一条链；不会恢复、
覆盖或初始化任何密钥。它验证签名历史，不代替完整快照文件核验。

原生 EL 卷的检查与恢复命令如下。卷的名字、labels、local driver 和完整归档都必须
匹配本 campaign；缺卷时不要直接 `compose up` 生成空库。完整快照包含
`execution-volumes-*/el-*.tar`，仅备份宿主目录中的空 `el-*` 目录是不完整的。
恢复工具仅写 EL 数据，拒绝覆盖非空卷，不写验证者密钥或签名历史：

```bash
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/execution_storage.py" check --root "$PQ_CAMPAIGN"
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/cold_snapshot.py" verify --out "$SNAPSHOT"
# 仅在灾后目标卷不存在或为空、原有服务已正常停止时执行；非空卷会拒绝。
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/execution_storage.py" restore \
  --root "$PQ_CAMPAIGN" --snapshot "$SNAPSHOT"
"$PY" "$EL_REPO/pkg/devnet/pq8288-genesis/execution_storage.py" check --root "$PQ_CAMPAIGN"
```

跨 VM/主机恢复前重新核对当前 `DOCKER_HOST`，并先载入快照所固定的 EL 镜像。
验证者始终使用最新完整历史，不能让两个 VC 实例同时使用相同密钥。
EL 验证恢复可先单独运行不带 VC 的观察实例，验证旧收据、proof 和状态，再恢复全网。

## 17. 开发与验收入口

源码修改后在构建环境运行，不用调整旧测试根值或排除失败项：

```bash
env -u GOROOT go -C "$EL_REPO/pkg" build ./cmd/eth2030 ./cmd/eth2030-geth
env -u GOROOT go -C "$EL_REPO/pkg" test -count=1 ./...
env -u GOROOT go -C "$EL_REPO/pkg" test -race -count=1 ./...
env -u GOROOT go -C "$EL_REPO/pkg/research/pq8288" test -tags leanvm -race -count=1 ./...
"$PY" -m unittest discover -s "$EL_REPO/pkg/devnet/pq8288-genesis" -p 'test_*.py'
"$PY" -O -m unittest discover -s "$EL_REPO/pkg/devnet/pq8288-genesis" -p 'test_*.py'
```

CL 修改必须按 CL 仓库的 Makefile/preset/feature 矩阵执行 `cargo check`、相关单元、
真实加密和网络测试，保留 hooks。固定 fixture 使用原有 feature 设置；不能把真实
运行镜像换成 fake crypto。所有源代码测试通过后，仍须做本文真实进程和保留历史验收。

提交/发布前核对：

- 三个源码 commit、实际运行 image ID、SDK revision 和 worker SHA256。
- EL/CL genesis 的 hash、时间、profile、验证者列表绑定。
- 三节点 common fresh finality、真实 proof/signature、非 optimistic 和 EL online。
- 固定交易的 canonical/finalized 收据、应用状态、nonce、独立 trie/header 检查。
- 完整签名历史和所有旧 leaf/root 保留记录；genesis 绑定不可改变。
- Dora 实际 transaction inventory、历史查询和正常停机/恢复。
- 全部适用 CI 对应最终提交通过；PR 内容使用英文。

## 18. 8288 聚合服务的职责与验收边界

EL 的 **EIP-8288 交易依赖证明聚合**和 CL 的 **PQ 共识签名聚合**是两个不同的实际
执行路径。前者由 EL 提取交易 claim/公开签名，调用 `pq8288-worker` 生成真实聚合证明，
再由 EL 用固定 SDK 验证精确 claim 集合，最后把证明和依赖承诺放进区块并传播。
后者由 Lighthouse 内嵌的原生 SDK 处理共识签名，不能代替前者的验收。

新建网络部署独立 `pq-aggregator`。各 EL 用 `--pq8288.prover-url` 和
`--pq8288.prover-token` 请求生成证明；服务只挂载自己的认证 token，不挂载验证者
密钥、密码、签名历史或链数据库。默认最多两个请求，无无限等待队列。

每个 EL 仍用 `--pq8288.worker` 指定本地验证程序，
`--pq8288.worker-sha256` 固定构建收据，`--pq8288.worker-jobs 2` 限制并发。
每个任务通过 stdin/stdout 交换有界公开材料，完成后退出以释放原生内存；取消会终止
并回收实际子进程。关闭聚合服务不能把验证伪装成成功，也不能让 EL 跳过本地验证。
已有旧网络的本地生成模式继续保留，不能靠删掉新网络的必需服务记录来静默切换模式。

第 4 节的 `ready` 请求验证真实 SDK 可以加载，但不能单独证明聚合链路正常。
必须同时完成第 10～12 节的真实交易、非空 proof、精确 claims、损坏 proof/改变 claim
负例以及 canonical/finalized 区块验证。只看 CL 的共识 proof 不算 8288 验收。

服务不可用时，新的远端生成任务返回 unavailable；不静默改用本地生成，也不把原始
交易判成共识无效。已有证明仍由本地 SDK 验证，EL 可以独立恢复验证能力。
服务启动不持有验证者密钥、不初始化签名历史，已有证明无需依赖旧服务的内存恢复。
本轮的真实容器、新 genesis、故障/重启和保留库性能验收以工作清单中的实际证据为准。

参考：[本轮工作清单](../reviews/pq8288-operations/CHECK.md)、
[现有私有网络完整验收](../reviews/pq-full-devnet/RESULTS.md)、
[本轮独立网络运行结果](../reviews/pq8288-operations/RESULTS.md)。

当前缺口与验收边界见 [独立 PQC/8288 审计](../reviews/pq8288-operations/GAPS.md)。区块聚合出块、CL 共识聚合和 mempool wrapper 递归广播分别验收；启动成功不能替代完整协议覆盖。

