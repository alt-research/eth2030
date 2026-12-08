# SDK0.22 producer 与 PQ IL/builder 剩余接入门槛

日期：2026-12-08。本文延续独立 PQC/8288 genesis 计划，全部最终验收门槛仍未关闭。

## 规范身份与已完成的组件

- EIP-8288：`7188434ff8a816c192663fb8b150ae344ad52fa3`。
- PQ consensus-specs：`780d3d1f6f2d70e54adf277ae124a53b95011bc2`。
- SDK0.22：`9d84a9bf3f07f812c6ad7b7126787defa8db61f4`，1556-byte XMSS、protocol5 STARK。
- EIP-7805：`fa75b0dd6ddc156bc9dddccd1ff21d2cbb703fac`。本地只读 refs 中的旧版不能替代这个版本。
- 私有 CL profile：`eip8288-7188434f-pq780d3d1f-v1`，fresh-genesis fork version `0x82880003`。

CL 已接通 native block/envelope HTTP response、slashing/PTC/preferences gossip、批量 attestation/aggregate 验证、SDK0.22 witness pool、证明入池及 native block/envelope 构造。真实 SDK 组件测试能够携带非空聚合证明出块，在完整签名检查下重放并核对状态根；损坏证明拒绝。旧 BLS/PQ2404、私有聚合及 Waggle 路径保留。新版按 PQ780d3d1f 对完整 AggregateAndProof 签名并使用 gossipsub，不能套用旧的 header-signing transport。

这一步还修复了三个 native 共识处理缺口：单条 attestation 不再错误要求第二份证明，但保留 indexed 结构/边界检查并执行整块 STARK 验证；纳入延迟使用 2 slots；runtime attestation 上限使用 16。全部既有根值和 52 份冻结 native 编码保持不变。

前一 wire/consensus checkpoint 通过的组件回归包括 beacon-chain 450 项普通测试、两项分别单独执行的既有隔离测试、network 151 项、state-processing 101 项、slashing-protection 62+2 项、按仓库 CI 的 Mainnet 预设运行的 operation-pool 44 项。完整 Lighthouse cargo check 通过；实际 release 二进制已完成 clean build，后续 native VC checkpoint 见下节。这些结果不代表完整 devnet、跨节点协议或最终 CI 已完成。

## 2026-12-08：CL producer 组件 checkpoint

CL 本地提交 `1e1389574` 已完成认证 key/range cache、独立 fence 的共享签名会话、全部 configured native keys 的 startup gate、显式离线 keygen/unused init，以及 block、single/aggregate attestation、PTC、preferences 和 self-build envelope 的 native typed duty 与发布路径。旧类型、历史缓存和既有私有聚合实现保留。

最新组件验收：slashing69+2、validator-store23、lcli10、genesis7、validator-services108 项全部通过，无忽略；Lighthouse/lcli 均完成实际 release 链接并启动；两套独立 oracle 的52份 native 编码/根值不变。组件证据为 CL 的 `docs/reviews/pq-consolidation/SDK022-NATIVE-PRODUCER-20261208.json`；独立签名器运维步骤为 `docs/designs/SDK022-PRIVATE-SIGNER-OPERATIONS.zh-CN.md`。私有 pruned XMSS 与2²⁰ slot VRF 前缀均显式选择，不放宽 full-tree 导入。

这不是整网验收结论。PQ IL、external builder、真实 native EL 登记/PoP/exit、VRF 刷新历史与最终 lifecycle/CI 仍未完成；未启动新持久 devnet。现有 EL bridge 安装测试不能代表1556-byte输入已贯通系统合约与真实验证 runner，必须新增端到端正反例。

## 1. 先完成真实 producer 的启动与恢复

1. 增加独立的 SDK0.22 cache 格式，绑定 SDK revision、public key、pruned/full key range，并用本地种子验证缓存完整性。旧 cache、缺失 cache、错误种子或范围一律不能自动变成新 signer。
2. cache 只是公开树节点的加速材料；实际签名权限必须同时满足链 genesis 身份、完整 SQLite counter/slashing history 和独立 high-water fence。不得从 keystore 或缓存存在推断叶历史可初始化。
3. 引入持有真实 file-fence 生命周期锁的共享签名会话。首次打开检查完整历史，后续每次 duty 仍在 SQL 事务中检查/预留；SQL commit 后、SDK 调用前持久化 fence。不得在 SDK 签名后或发布成功后才推进 fence。
4. VC startup 必须明确区分旧历史分配器与 SDK0.22 counter。生产路径不调用旧 CacheLoader、不推导 slot leaf，也不自动重建缺失历史。
5. fresh-key 初始化只由明确的初始化工具执行。已使用、恢复不完整、key/range/genesis 不符或 fence 缺失/回退必须拒绝签名。空库恢复需要完整停止导出的数据库及独立 fence。
6. 所有 configured native keys 必须准备成功后才启动 duty 服务；不能仅记录加载失败后继续运行没有 signer 的 VC。

现有独立 file fence 和底层 fenced adapter 已通过：并发单调推进、跨会话独占、key/genesis/range 错配、完整数据库回滚、缺失/损坏 fence、写入失败不进入 SDK、签名失败不回收预留叶及 u32 末尾 sentinel。VC 接入已完成上述组件 checkpoint；external builder 和 IL 仍需接入同一会话。

## 2. 全部 duty 必须产生对应的 native 类型

| Duty | 需要完成的生产接入与拒绝条件 |
| --- | --- |
| Block | native block header/domain，SQL proposer slashability 与 counter 同事务；同 slot 冲突拒绝 |
| Single attestation | native 1556-byte signature，source/target slashability 与 counter 同事务 |
| Aggregate | 对完整 native AggregateAndProof 签名；保留 proof、committee 和 duty cutoff，不改成旧 chunk-header 签名 |
| PTC | native typed message，真实 PTC8/32 membership，按实际 carried leaf 验证 |
| Preferences | native typed message，绑定 slot、dependent root 与 proposer；reorg 需要正确区分依赖根 |
| Bid/envelope | native SDK0.22 builder identity、slot、domain、request root、block root；保留 self-build 的空签名规则 |
| IL/preregistration/exit | 共用同一个 key-global counter/fence，不能建立第二套可重复使用的叶空间 |

同步补齐 HTTP client/server、JSON/SSZ、canonical `pq` 名称到明确 profile 的解析、gossip/RPC family/bounds、完整重启和重试路径。只通过编译不算这些路径完成。

## 3. PQ IL 与 builder 组合必须明确保持 native 根值

PQ780d3d1f 的 native bid 没有旧 Heze `inclusion_list_bits`。不得把旧字段插回 native SSZ 或修改冻结根值来拼接两份规范。应先完成明确标识的私有辅助协议设计：认证 IL、与具体 bid/payload 绑定的覆盖承诺，以及 proposer/attester 对实际 IL 集合和 EL 结果的校验。辅助数据不能绕过 native bid、block、envelope 或 proof 的验证。

必须逐项实现并测试：

- native IL signature、committee/dependent root/domain/fork digest 绑定；错误 key、签名、成员、分叉和空 transaction 拒绝。
- current-slot gossip、每个 slot/dependent-root/member 至多两份有效 IL、真实 equivocation 检测、9s freeze 后的 untimely 标记及按规范期限保留供 Req/Resp 回填。
- 8 KiB 限制按 EIP-2718 transaction bytes 计算。proof/material 的额外传输必须独立、有界、明确绑定原交易依赖，不能用未认证的材料替换已验证 claims。
- self-builder 和 external builder 都接入同一已验证 IL 视图、mandatory 集合、证明可用性、payload cancellation/generation 检查及最终覆盖验证。
- private authenticated coverage 绑定完整 native bid root、slot、builder/proposer 身份、IL dependent root 和明确的 IL 集合；其用途是 gossip/proposer 的 builder 选择策略。它不能替代真实 IL 验证或 EL enforcement，也不成为额外的 native block-validity 条件。FULL 的判断仍以实际 IL、EL 结果和本地 payload availability 为准，不改变 native bid/block SSZ、graffiti 或冻结根值。
- Engine 的 IL 参数和 `inclusionListSatisfied` 返回值贯通；VALID payload 也可能 IL-unsatisfied，CL 应按规范选择 EMPTY 分支，不能将其误报为无效 execution payload 或直接延伸 FULL。
- 重启、reorg、late IL、重复/冲突 IL、缺失证明、错误 proof family、错误 bid coverage、恶意 builder、fetch 超时和历史回填均需负向测试。

EIP-7805 当前明确排除 frame/blob IL，而 EIP-8288 要求 frame dependency 聚合与 FOCIL 配合。允许 mode5 frame 参与强制纳入属于已有独立 genesis 计划的私有组合规则；必须只作用于该 profile，并保持旧 BLS IL 和既有私有聚合行为。

## 4. EL registration/PoP 与调度

将 SDK0.22 signature/proof family 接入 registration/preregistration/exit 的真实 EL 验证桥、系统合约输入、请求编码和 CL 应用路径；继续保留旧2404-byte处理。按最新 Heze/PQ 规范处理 key/VRF 绑定和恢复历史。不能用测试参考证明或关闭 crypto 验证来代替接入。

完成 queued/includable/reorg/expiry 生命周期、每轮精确 active set、去重、边际新 claims、已纳入清理及资源/取消传播。已有 1000ms 调度配置不是已达到的性能结论，需在真实服务和本机网络测量后再报告。

## 5. 全部实现门槛关闭后才启动本机独立网络

使用新的 EL/CL genesis 和新密钥，保留旧网络停止导出、SQLite 历史和独立 fences。网络必须包含实际 EL、CL、VC、外部 builder、独立8288 aggregation service、Dora，以及验收所需的日志/指标。运行文档仅描述我们自己的网络，不能依赖官方 devnet 的 genesis、公开测试种子或运行中的节点。

验收至少覆盖 mode5/wrapper/真实聚合证明、PQC block/attestation/aggregate/PTC/preferences、IL/builder/Engine、registration/PoP、无证明/损坏证明/跨 family 拒绝、重启恢复、reorg、cold fetch、历史回填以及 Dora 的逐页数据一致性。旧测试及根值保持原样；最终精确提交的全部适用 CI 通过后才提交 review-ready PR。

Native IL 与外部 builder 的详细边界、覆盖容器、签名限额及验收项见 [独立设计](NATIVE-PQ-IL-BUILDER-DESIGN.zh-CN.md)。

## 登记与 VRF 边界的最新规范核验

`780d3d1f` 的 PQ `apply_parent_execution_payload` 在处理已激活 PQ 状态时移除了旧 validator/builder PQ-registration handlers；保留的列表5/6仍参与承诺和长度检查。CL 当前 native 分支已遵守这一点。新 validator/builder 应验证真正的 SDK0.22 preregistration→deposit 与 exit 请求，而不是通过旧登记接口更新已激活 PQ 的身份。

Heze 升级前的登记覆盖语义与已激活 PQ 不同，旧 pinned profile 的根值/规则应继续保留。私有 VRF prefix 的到期处理不能依赖不存在的 post-PQ 改根流程。后续验收应分别覆盖完整 VRF 树的窗口/恢复、固定注册 root 校验，以及旧请求在 native 状态不产生登记效果。


## 2026-12-08：完整 IL 包与最新版8141 更新

CL `99c190c9e` 已接通 profile4 (`eip8288-7188434f-pq780d3d1f-il-v1`,
`0x82880004`) 的完整候选生产、VC 截止时间/原始材料校验与签名发布、
私有完整包 gossip 和实际 HTTP JSON/SSZ。原有52份原生根值不变；
1,308项独立组件测试和 shipping check通过，证据见 CL
`SDK022-NATIVE-IL-NETWORK-20261208.json`。该组使用真实SDK签名和受控EL
结果，不能当作真实EL依赖证明互操作或完整peer链路验收。下一步优先完成
完整包冷获取和外部builder覆盖选择/进程，再关闭性能和配对生命周期门槛。

8141于12月7日更新到d44d2fd4，新增预留空nonce_keys字段。EL已单独实现
显式genesis门控，保留旧6字段配置和既有8250/私有组合；5个新版官方向量
原样独立固定。后续我们自己的新genesis应同时明确设置这个新门控和已选
的keyed规则，不能把预留字段误当作8250执行规则。见
`../eip8141-d44d2fd4/README.md`及`docs/reviews/draft8288-runtime/reserved8141.json`。
完整devnet与CI仍须在全部实现门槛关闭后执行。

## 当前关闭顺序：完整原生 builder 与新版展示

最新上游复核：PQ head `030fb90ac45e58b9158315d4189f0a0bdd247298` 相对
`780d3d1f` 只修改三项迁移测试的 pre-state 准备顺序；生产 schema、PTC、
producer、p2p 和 builder 规范未变。8288仍为7188434f，8141仍为d44d2fd4。
SDK最新正式 release仍为 `bindings-v0.22.0` /9d84a9bf，保留独立旧SDK与
历史命名空间；不把未发布 main 的构建混入既有协议身份。52份冻结向量不替换。

原生 VC producer、固定 root 的绝对 slot VRF 窗口、IL完整包/冷获取、
coverage ingress/选择和 Engine材料桥均已有分项组件证据。外部 builder 的
fsynced公开计划 journal、SQL checkpoint、独立 fence 及真实签名精确重试已
提交；真正的 parent gas 持久索引和 EMPTY 分支有界恢复已通过543项组件检查。
这些结果不代表真实 EL 注册最终化或完整网络生命周期已验收。

| 顺序 | 当前工作 | 关闭条件 |
| --- | --- | --- |
| 1 | 独立 `lcli pq022-builder` | 全部受影响回归、真实签名历史恢复、同 payload ID 重试、IL判定、KZG、reorg任务身份和PTC发布时间均通过；实际 preregistration→deposit→最终化激活→选中block→builder envelope 完成配对验收 |
| 2 | 发布构建与资源 | shipping镜像真正包含新的 lighthouse/lcli、两份SDK pin和准确源码标识；锁定target缓存且编译当前源文件；启动实际链接产物。完成组合payload/material/IL/BAL/request和响应读取边界 |
| 3 | EL轮次与可用性 | 有界保留队列和可纳入 active 集合分离，不能把 queued 当作全部active；nonce前驱、重组、过期和持久恢复仍正确；真实SDK生成/复用/合并/裁剪与拒绝控制通过；1000ms性能目标按用户要求暂缓 |
| 4 | Dora最新profile | 单独增加1556-byte/PTC32/8与完整native schema解码，按明确profile选择；保留2404/BLS和历史SSZ/root。所有索引及展示页均核对链上数据，不能只改导航开关 |
| 5 | 我们自己的启动运维 | 从编译、全新密钥/历史/fence、独立genesis开始，覆盖EL、CL、VC、外部builder、强制独立dependency8288聚合服务和Dora；每步验证实际版本/身份/健康/交易与证明 |
| 最后 | 完整devnet与CI | 前述实现门槛关闭后才启动全新网络，执行真实签名、聚合、IL/登记、跨节点、重组、冷恢复、保留库性能与逐页Dora验收；最终提交全部适用CI通过后提交英文PR |

Dora当前维护工作树及上游PQ客户端仍使用2404-byte XMSS和旧PTC窗口，
其页面还只识别87000095私有profile。这是已确认的新版接入缺口，不能用
旧版Dora通过记录或首页可访问来代替新版验收。现有 full_network.py 也仍为
旧genesis身份；必须保留旧恢复入口，新增明确profile4的完整启动入口。

原生 envelope gossip 的 parent gas 回退再次按 Gloas
`get_max_payload_gas_limit` 核对：store中无FULL祖先时使用bid gas，这是规范
行为，不引入仅凭无关hash cache改变该判断的优化。builder保留库gas查询和
实际EMPTY-head重启性能仍独立验收。

## 用户优先级调整：先完成可用功能并启动独立网络

用户明确暂缓 prover 优化；当前真实 SDK framed/远程服务、递归合并裁剪和节点 RPC/P2P/重启测试已通过。记录单证明约3.12s、合并裁剪约24s；不把1000ms性能目标作为本次启动门槛，也不声称已达标。继续完成有界多轮调度、新profile启动配置和native Dora，随后执行我们自己的完整devnet验收。仍保留全部密码学验证、原测试、根值、旧实现及签名历史保护。

## 可用功能与独立启动组件进展

EL已提交 f6a39762 的真实 framed SDK/远程服务/节点恢复与5f9a936e 的有界多轮调度；
605项普通/race及952项真实SDK组件检查通过，6项原有外部 opt-in 单列未验收。
新增离线 stateless 钱包 helper、真实随机 key 的 mode5/PROOF scalar/keyed 交易工具、
公有材料 genesis 生成与实际 native lcli 交接已通过组件测试。新的运维手册和启动编排
将强制使用独立 aggregation service、分离VC/builder签名材料及真正的登记最终化门槛。
旧脚本、旧SDK、旧proof profile与根值仍保留。实际新镜像、native Dora、完整新网络、
生命周期与精确提交的CI门槛继续执行，不能从这些组件结果推断整网已完成。

## 2026-12-09：真实启动发现的问题与当前优先级

按用户要求暂缓 prover 优化和1000ms性能目标，保持真实密码验证与原有限制。
新 genesis 的双 EL/CL、16个原生验证者、聚合服务和 Dora 已实际启动，但 CL head 仍为0：
IL duties 错误读取 BLS registry；出块请求报告 v4 版本错误，需要回归测试定位真实生产错误。
整网已正常停止，三个签名库完整，保留全部已用历史/fence与 builder preregistration 签名。
先修复并通过真实 VRF 的 genesis HTTP 测试及原有控制组，再用 stopped-only `upgrade-cl`
替换准确源码镜像，继续同一 genesis。不得重新创建密钥、修改 genesis 或重置历史。
之后按实际出块、最终化、native IL、builder、聚合 proof/XMSS独立验签、交易正反例及
Dora逐页数据验收，最后要求最终提交全部适用CI通过；目前不能宣称整网已经跑通。
