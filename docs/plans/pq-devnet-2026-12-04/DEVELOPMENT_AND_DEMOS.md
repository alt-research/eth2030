# 开发顺序、交付门槛与公开演示

本文使用 [240 项测试目录](TEST_CATALOG.md)的 ID。所有阶段都是计划，初始没有一个被记为完成。G01–G12 见 [研究与差距](RESEARCH_AND_GAPS.md)。阶段中的性能/soak 数值是项目测试预算，不是新 EIP 规则。

## D0：版本锁、安全图与测试入口

先建立一个能明确失败的验收系统。取得**实际目标 release**，锁定 EIPs、EELS、CL specs、Engine、fixture、算法、proof protocol、镜像、genesis/config、启动命令与 hardware profile。当前 sources.json 只是调研快照，不能直接作为可启动的网络 manifest。

交付内容：

- 每个网络一个独立 manifest/datadir/artifact 目录；profile 与 chain ID、genesis hash、fork digest 有绑定。`combined` 额外声明 consensus variant；`combined-gasper` 与 `combined-dc` 若都运行，必须是两个明确标识的网络。
- capability manifest 逐条声明账户、scheme/参数/编码、verifier、aggregation、CL duties、DA、contract authorization、RPC 和历史能力。默认全部未认证；缺项不能由“全 PQ”按钮覆盖。
- 测试 harness 输出稳定 case ID、正负对照、证据哈希与 run/head。建立 independent admission，测试缺失目标、空执行、假 prover、崩溃/超时和 scope inflation。
- 对现有 `crypto/pqc`、`consensus/pq`、`das/pqblob`、native Node 与 PR #179 做调用图盘点。先标出真正的 signature/proof 校验点，避免重写已存在且可差分验证的密码库。

退出条件：BASE 全部、SEC 的格式/信任依赖/缺后端控制通过；G01–G12 每项有上游来源、受影响用例、owner 和退出条件。尚未解决的 gate 不阻止独立组件开发，但阻止对应 profile 的“可用/安全完成”声明。

## D1：用户真正能用的 PQ 账户闭环

**首个纵向成果只做一条足够深的路径：Alice 创建或迁移账户，真实 PQ 签名调用公开 token/存储合约，native Node 接纳、执行、持久化，由另一节点验证并达到实际 CL 最终性。** 记录这时 CL 和 DA 是否仍有经典依赖，只展示对应层已经迁移。

| 工作 | 主要位置/责任 | 验收 |
| --- | --- | --- |
| 最新 selected 8141 codec、两个 hash、claims、pure verifier、APPROVE、双 gas 与 receipts | eth2030 原生 types/VM/execution/txpool/RPC/builder/importer；复用已有十二月 EL 计划 | TX 全部，尤其 wrong key/message、有效 proof 无账户批准、gas 差 1、body revert 与 pool/block policy 区别 |
| PQ wallet/reference contracts、签名预览与发交易工具 | 钱包/合约；真实 signer 必须与 verifier 同参数而非同名字 | KEY 的账户部分；APP 的 token、NFT、1271、批处理与长签名路径 |
| 迁移与旧 key 退役 | 先选择 8298 或另一个完整迁移方案；#12803 不与 PROOF 候选自动叠加 | MIG 的所有适用项；明确验证 legacy tx、7702、guardian、proxy admin 与 recovery 旁路 |
| 赞助、nonce、root 与历史 | 原生 pool/native Node，加 sponsor 与 explorer | TX-010..020，OPS-001..007 和恢复/重启；不得用 adapter-only 成功替代原生路径 |

PR #179 的真实 signing、old-profile Node/HTTP、回滚与精确重发测试可复用为回归，但它的 9c7074e0 fixture 不能当最新 040 实现。合并 #179 后先重验当前 master 的组合源树，再移植需要的接口。private verifier 地址须在实验 manifest 中显式说明；官方目标最终使用发布常量。

退出条件：一个独立可复现的账户 demo；展示当前授权图、正常业务、旧 key 攻击失败、换钥与失败收费。迁移规范未定则先展示新建 PQ 账户，不能把旧 key 仍有效的迁移说成完成。

## D2：EIP-8288 从证明文件走到网络

先解决 G01/G02 的选定组合，建立同一 codec/claim/hash 模型的 fixtures。G03 的官方/实验地址及调用行为必须明确。

实施顺序：

1. 从 PR #179 组件复用真实 leanSPHINCS/leanVM signer、精确集合、递归、union/pruning 与独立 re-admission。保留其 native 可用性边界与原始坏 proof 控制。
2. 先做 **builder aggregation**：选择实际交易 → derive selected claims → prove exact set → 写正确 commitments/payload proof → 另一 EL import 前验证。给出 invalid proof 时重算外围 roots，确保测试到达 crypto 层。
3. 贯通 Engine、CL payload/body、历史查询、存储和 retention。再做两实现 build/import/full sync；不以两个 eth2030 副本替代独立 EL 对照。
4. 再启用 **mempool aggregation/8437**：成员编码、完整长度重建、policy、availability、replacement/eviction、对恶意 aggregate 的 bounded work；按选定 8512 单独测试按块 proof 请求、缺失/空 proof 与截短回复。
5. 测 partial stripping、inline 义务、共享 claims 裁剪、重组重新构建 exact proof、prover 故障下仅使用规范允许的完整 witness 路径。FOCIL/stripped IL 只有明确采用相应扩展才加，不扩大 base FOCIL 的 Frame scope。

退出条件：AGG/NET 的全部适用 P0，通过真实两实现网络与当前 head 的完整 artifacts；单独公布带宽、proving/verify 成本与交易费用。若 ID/flag/availability 组合仍有冲突，继续提供组件实验与问题复现，不给新 network profile 发完成证书。

## D3：真实 PQ CL、注册和生产运维闭环

这部分在支持目标网络的 CL、validator、keygen 和 sidecar 工具中完成；eth2030 EL 负责 Engine、payload、registration requests 和执行证据。Lighthouse、Dora、Spamoor 等 sibling 仓库各自提交与固定 revision，不能用一个仓库的 commit 代表全部。

先选择目标 PQ-CL release 和其兼容 SDK 集合，完成 genesis-only PQ interop；然后用**独立 transition profile**验证注册与迁移。不得用创世提供 XMSS keys 代替 BLS→PQ 升级。

- 注册：真实 PoP、owner、queue、fee、requests 与 CL registry；覆盖错误地址/缺 code、替换、重组和未注册者的 fork 行为。
- 签名：完整 duty 列表，网络/角色/slot/epoch/leaf domains；签名历史 commit-before-sign、多机接管、backup/restore 和 key exhaustion。
- 证明：真实 leanVM attestation/recursive merge；必须处理 G06 的 scheduled leaf 证明义务，不能在 proof 外填一个 leaf 字段便通过。
- 网络：两种独立 CL 的 proposer/attester/aggregator 均真实工作，EL 含真实 PQ 用户交易；验证 lag、sync、restart、sidecar 故障、PTC/builder 和最终性。
- 测量：仅在目标 release 选择时采用 committee 轮转；完整跑所有阶段。65,536-validator 规模用真实 keys、duty、proof 和资源证据，日常账户 conformance 与此分开。
- 工具：锁定 measurement spec 与实际 collector schema；验证采集到的记录、时间戳和 labels，而不是只检查端口存活或浮动主分支兼容。

退出条件：REG/CL 的适用 P0，KEY 的 stateful signer 项和 OPS 对应故障项；G05/G06/G09 关闭。旧 sync-committee light client/桥的适用性单独报告。

## D4：PQ DC 的独立研究与验收线

PQ DC 不是 D3 加一个配置位，也不能从 EL 单独完成。选定完整组合之前，可以做 DC 状态机/消息边界、参数分析、proof ABI 和性能实验；这些工作不宣称已运行完整 PQ DC。

确定 available-chain 和 finality 两条路径的真实 PQ scheme、domain/leaf、proof、committee、时间与 quorum/slashing/transition 后，才开始对应组合网络。按 DC-001..018 做：

- 消息分离、receipt cutoff/tick、view-merge、fast/slow locks、veto/expiry 与 equivocation。
- accepted-block inclusion、logical height、target/timeout quorum、frontier contest 与 viable frame/tree。
- 重启后持久化 locks/confirmation/signing state，等待 awake 条件；available-chain lock 到期不等于允许冲突 finality 签名。
- 在明确网络与 honest/awake stake 假设内检验 safety/liveness，分别测 head confirmation 与 finality。无法在所声明条件下验证的结论不出现在 UI。
- 与另一个实现的状态转移、签名/proof、最终性和错误判定互验；完成用户 PQ 交易、8288 与 DA 的链上闭环。

退出条件：G07 解决，DC 全部适用 P0 和公开性能声明对应 P1 完成。规范尚未定义的 rewards/slashing/fork mapping 不由 ETH2030 自行补为默认共识规则。PQ Gasper 的验收不会被重命名为 PQ DC 通过。

## D5：PQ DA 与 rollup 的真实数据路径

先选择 8479/8521 与 8141/8288 的完整组合、编码与 LeanDA statement；G08 未解前，现有 Merkle/crypto 模块只能作组件实验。

依次做到：实际 blob 发布 → 编码与 commitment → 独立样本/列请求 → Merkle 与编码证明验证 → 阈值重建 → CL/EL availability 结果 → 实际 rollup consumer 使用最终数据。配套测试 withheld data、错误编码但正确 membership、缺 proof、跨块重放、重组、retention 与晚加入节点。

退出条件：DA 全部适用 P0，与 NET/AGG 的跨层 obligations 一致。若某阶段仍使用 KZG、旧 BLS light client 或曲线 ZK proof，应明确展示其依赖，不能把“用户签名为 PQ”作为全应用的 PQ 结论。

## D6：组合网络、公开体验与安全演练

D1–D5 的产物不相加形成完成度。最终 profile 从干净环境启动，重新运行其所有适用 P0，并运行下面八个用户故事。P1 在公开相应性能/规模时也成为必要项；缺少结果就不发布该数字。先设置项目的 hardware/workload/latency/error budgets，再运行测试，不在失败后移动门槛。

推荐测试拓扑：至少两个独立 CL 实现、eth2030 与目标 fork 的独立参考 EL、独立 verifier/admission、可控 prover/aggregator、晚加入观察节点、实际 DA producer/consumer。若无第二个兼容 EL/CL，记录为 interoperability release gate，不虚构多客户端结果。

至少运行项目设定的 24h mixed-workload soak，并插入确定性短重组、网络延迟、prover/sidecar 故障、重启/追赶、磁盘失败和密钥换代。真实 PQ 用户操作必须持续存在。证明当前 head 下 node 状态、用户资产/授权、数据与最终性保持一致。

### 演示合约与用户资产清单

这些是待开发的测试 fixtures，不是已部署地址。每次发布把源码/bytecode/ABI/hash/address 写进 manifest；没有地址和 code-match 不能跑演示。使用公共测试 key 或每轮新生成的测试 key，不让用户把真实资产/seed 导入实验网。

| fixture | 用途与检查 |
| --- | --- |
| `PQWallet`、`PolicyWallet` | trusted PQ key/policy、1271、批处理、换钥、恢复和明确的 migration 选择；完整审查所有 owner/guardian/module/upgrade 权限 |
| `DemoERC20`、`DemoERC721`、`DemoERC1155` | 正常转账、授权/撤销与 receiver callbacks；旧 permit 路径与 PQ-aware adapter 分别部署，不偷偷改原标准 |
| `DemoDEX`、`DemoVault`、`DemoLending` | 同一状态下的 swap/LP、存取款、借还/清算；价格来源与 admin 的算法也在安全图中 |
| `PQMultisig`、`SessionPolicy`、`GovernanceTimelock` | 独立 key 计票、scoped session、治理/升级与撤销；聚合签名数量不等于授权人数 |
| `DemoSponsor`、选定 canonical-paymaster fixture | gas payer/余额预留、额度、失败收费、withdrawal 与重组；canonical runtime 必须 code-match selected spec |
| `OracleAdapter`、`BridgeHarness`、`RollupConsumer` | 外部授权、最终性/DA 消费；明确哪些现有部署仍依赖经典密码，不能无条件贴 PQ 标签 |
| `Reverter`、`ReentrantReceiver`、坏 verifier/prover | 必须走到深层验证的负向控制；用于证明没有空执行、浅层格式错误或恒真验证器假阳性 |

### 八个公开故事的逐步脚本

| 故事 | 用户动作 | 演示结束时应能下载的证据 |
| --- | --- | --- |
| SHOW-001 新建账户 | Alice 创建 PQ wallet → Bob 收 ETH/token → 查询最终性与实际费用 | 参数/公钥承诺、签名消息/raw tx、真实 verifier 结果、canonical receipt/state、CL finalized binding |
| SHOW-002 迁移 | 旧 Alice 持测试资产 → 迁移 → 测试者用公开旧 key 攻击 → Alice 用新 PQ key 支付 | 迁移前后授权图、旧 key 被拒绝的真实原因、相同地址资产与新支付结果；不把此演练称为实际量子破解 |
| SHOW-003 DApp | approve/swap → NFT → vault → 多签/治理；同时演示一个不兼容旧 permit | 合约 source/bytecode/admin、每项业务状态、正确失败理由与显式兼容范围 |
| SHOW-004 赞助 | 无 ETH 用户仅签业务 → sponsor 限额内支付 gas → 超额或越权请求失败 | sender/payer 分离、余额预留/收费、业务 trace 与失败对照 |
| SHOW-005 8288 | 同一交易集合做 inline 与 aggregate → 另一节点 import → 公众独立验证 exact proof | 完整/stripped bytes、claims、真实 proof、承诺、Engine/CL/history、带宽/费用分别列出 |
| SHOW-006 故障 | 让两端确实观察到 A → 切到空 B → 原字节在 C 重入 → 杀/重启节点或 prover | 确定性故障时间线、orphan/nonce/payment/storage 回滚、一次性收费、C 的真实最终性 |
| SHOW-007 全栈 PQ DC/DA | 发布实际 blob 与合约交易 → 8288 → PQ DA 采样/重建 → PQ DC 两类 duty → 最终确认 | 每层独立验证证据；G06/G07/G08 等未关闭时明确“尚未交付”，不能用旧网络代演 |
| SHOW-008 敏捷性与披露 | 展示受控算法风险警报 → 查找受影响的账户/应用/节点 → 依批准策略换钥/发布新版本 → 重验 | 影响清单、授权连续性、旧算法拒绝、数据/资产不丢失、新旧 profile 的明确边界与完整失败历史 |

### 面向用户的完成度页面

页面从当前验证产物生成，而非手填“100% PQ”：

- 当前网络/manifest 与源码、算法/参数/编码、prover/verifier identities。
- `执行授权 / 管理与恢复 / 应用内部授权 / 共识 / DA / 外部证明与传输` 六类依赖，分别标为已验证、经典依赖、未运行、未支持、规范阻塞。
- 每个测试 ID 的结果、最后运行 head、可下载证据、首败记录和复现命令。
- 当前 quorum/stake/网络假设、审计与形式化范围；明确 devnet 结果不等于主网采用、经济安全或绝对密码安全。

只有相应组合的全部必要项通过，才可展示该层的实验 PQ 能力。不能拿 pass/(pass+fail) 隐藏 blocked/unsupported/not_run；同时展示总需求、适用范围与各状态数量。

## 上游迭代与应急响应流程

每次 EIP、CL spec、EthLib/leanVM、key format 或应用 verifier 更新，先按影响表定位所有 case IDs；区分 editorial、wire、statement、state transition、key lifecycle 与安全假设变化。wire/statement/参数变化需新兼容性矩阵和负向跨版本测试；改变已部署共识规则必须新 selected fork/restart，不热改运行中的算法 registry。

对新密码分析结果先记录公开结论、适用参数、攻击模型、已知实现与本项目实际暴露面，再做可复现实验和外部评审。可立即做的工作是锁定风险版本、测试 authorized key/policy rotation、隔离尚未授权的实验和更新用户披露；不能因新闻标题自动冻结用户资金、恢复旧 ECDSA 后门或擅自修改共识。

建议优先提交的开发包依次为：D0 manifests/admission、D1 PQ wallet/native 用户闭环、D2 builder aggregation、D2 Engine/CL/P2P availability、D3 signer/registry/CL interop、D4 PQ DC spec-locked adapter、D5 PQ DA、D6 应用与故障演示。每包附本目录对应 ID 的实际结果与剩余 gate，防止再次把广泛 scaffolding 当成一条已跑通的安全路径。
