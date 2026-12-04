# 当前 PQ 研究、EIP 与 ETH2030 差距

阅读快照：2026-12-04。精确 revision 与内容 SHA-256 见 [sources.json](sources.json)。Draft、已合并到研究分支、已有 devnet、已在 eth2030 实现、已通过组合验收，是五个不同状态。

## 当前研究给开发带来的变化

EF 的 [PQ 计划](https://pq.ethereum.org/)把账户、共识和数据分开推进；[11 月 23 日 PQAI 更新](https://blog.ethereum.org/2026/11/23/pqai-0)也明确了 hash-based validator keys、用户迁移与 hash-based blob commitments 三条工作线。对本项目的直接意义是：先把每层的真实签名与验证证据做出来，再证明组合有效，不能让 EL 组件测试替 CL 或 DA 作证。

[四篇格密码论文及形式化材料](https://github.com/anthropics/formal-math/tree/6bb031d7ecd6f25331359cd20e5d4333f389da9b/lattices)已经公开。仓库自己说明其结果是渐近的，不是对 ML-KEM/ML-DSA 实际参数的实用攻击。[NCSC 12 月 1 日说明](https://www.ncsc.gov.uk/sites/default/files/2026-12/NCSC-statement-on-recent-post-quantum-cryptography-research_0.pdf)亦未改变部署迁移建议；[12 月 2 日新警告](https://www.ncsc.gov.uk/news/ncsc-advises-urgent-action-on-migration-to-post-quantum-cryptography)要求加快盘点与迁移。两份声明的范围和时间应分开，不能据此声称全部格密码已破或系统安全已获证明。我们的工程结论是加强算法盘点、参数与实现差分、可升级账户、跨算法应急演练；不基于传闻自动启用另一个共识算法。

hash-based leanSPHINCS/leanXMSS 与 ML-DSA、FN-DSA 属于不同方案；共享哈希、证明系统、编译器、实现或运维错误仍会形成共同风险。签名算法、STARK proof system、Fiat–Shamir/hash、key custody、TLS 和应用证明需要分别建账。Keccak-256 也不能被宣传为“256 位量子安全保证”。

## 规范地图

下表“主文本”以 EIPs master `edba685d` 为阅读快照；未合入 EIPs master 的提案单独标注。**这是一张研究范围图，不是激活清单。**

| 工作面 | 规范和讨论 | 本项目应做的事 |
| --- | --- | --- |
| 原生账户与 claims | [8141 PROOF #12714 @040e94a4](https://github.com/ethereum/EIPs/pull/12714)、[EELS #4123 @e670cb14](https://github.com/ethereum/execution-specs/pull/4123)；均为未合并候选 | 验证真实 PQ 授权、HASCLAIM、纯执行、完整 hash/codec、费用、pool/RPC/import；历史 9c profile 不能改名为 040 |
| 退出旧 ECDSA 控制 | [8141 #12803 @0a6d997a](https://github.com/ethereum/EIPs/pull/12803)、[8298 #12716](https://github.com/ethereum/EIPs/pull/12716)、[8151](https://eips.ethereum.org/EIPS/eip-8151)、[8425](https://eips.ethereum.org/EIPS/eip-8425) | 比较原址永久 delegation、代码 adoption、state-aware ecRecover 与应急 freeze 的不同边界；8425 recovery algorithms 仍 TBD。不可把这些候选叠加为同一迁移实现 |
| EL 签名聚合 | [8288 主文本](https://eips.ethereum.org/EIPS/eip-8288)、[改写 #12787 @87000095](https://github.com/ethereum/EIPs/pull/12787)、竞争 #12710/#12667 | 从 component aggregate 走到实际 block/Engine/CL/P2P/history；固定精确 claims、stripping、标识与 proof availability |
| 聚合网络与跨层接口 | [8437 #12784 @acf1d0bd](https://github.com/ethereum/EIPs/pull/12784)、[8512 eth/74 proof exchange](https://eips.ethereum.org/EIPS/eip-8512)、[execution-apis #1028 @d2a7534c](https://github.com/ethereum/execution-apis/pull/1028)、[CL #5858 @beb078d1](https://github.com/ethereum/consensus-specs/pull/5858) | 8437 aggregate 传播与 8512 按块请求 proof 是不同路径；空 proof/不可用/prefix response 需区分。所有接口使用同一 selected composition，不能只凭版本号推断兼容 |
| Nonce、root、EVM 基础 | [8250](https://eips.ethereum.org/EIPS/eip-8250)、[8272](https://eips.ethereum.org/EIPS/eip-8272)、8141/8037/8038/7928/7843 等组合基础 | 相交/不交 nonce domains、single-use、状态气体、rollback/BAL、slot 与 root histories；直接继承已有 EL 计划的基础验收 |
| PQ 注册与迁移 | [8483](https://eips.ethereum.org/EIPS/eip-8483)、[8450](https://eips.ethereum.org/EIPS/eip-8450)、[8205](https://eips.ethereum.org/EIPS/eip-8205) | 区分预注册、请求处理、CL authority 与激活；8483 与 8450 不是别名，不能都默认启用 |
| PQ Gasper | [8530](https://eips.ethereum.org/EIPS/eip-8530)、[8292](https://eips.ethereum.org/EIPS/eip-8292)、[PQ specs @ce96e033](https://github.com/ethereum/consensus-specs/tree/ce96e033f01d138c72cf74f4faa1dfb80e84a08c/specs/_features/pq) | leanXMSS、VRF、实际各类 duty、STARK aggregation、升级与退出。8530 保留 Gasper 机制，不等同于 PQ DC |
| PQ DC | [8453 候选 #12566 @645e812e](https://github.com/ethereum/EIPs/pull/12566)、[DC specs @d36376e1](https://github.com/ethereum/consensus-specs/tree/d36376e1dcde98093326c68c5c5f0446532f8d81/specs/_features/eip8453)、[研究讨论](https://ethereum-magicians.org/t/a-better-pipeline-toward-pq-and-censorship-resistant-ethereum/30522) | head votes 和 finality attestations 是分离 duty；available/confirmed 与 finalized 是不同保证。8453 本身不选 PQ 签名，完整 PQ 组合及若干 integration/slashing/timing 仍需固定 |
| PQ DA | [8479 #12604 @6884a13b](https://github.com/ethereum/EIPs/pull/12604)、[8521 候选 #12720](https://github.com/ethereum/EIPs/pull/12720) | 验证 Merkle authentication、编码/LeanDA STARK、采样和重建，以及其 8141/8288 依赖；单纯本地 Merkle commitment 不足 |
| 密钥格式与状态 | [ERC-8517](https://github.com/ethereum/ERCs/blob/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS/erc-8517.md)、[ERC-8519](https://github.com/ethereum/ERCs/blob/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS/erc-8519.md)、[8310](https://eips.ethereum.org/EIPS/eip-8310) | 精确选定格式、派生向量、角色/网络隔离、导入导出与 signing-history 恢复；名称相近不代表三个格式可互换 |
| 算法/预编译实验 | [7932](https://eips.ethereum.org/EIPS/eip-7932)、[8051](https://eips.ethereum.org/EIPS/eip-8051)、[8052](https://eips.ethereum.org/EIPS/eip-8052)、[8355](https://eips.ethereum.org/EIPS/eip-8355)、[7885](https://eips.ethereum.org/EIPS/eip-7885)、[7619](https://eips.ethereum.org/EIPS/eip-7619) | 独立算法与 ABI/registry/地址 profile；标准 ML-DSA、EVM 改写、历史 Falcon、FN-DSA 及 leanSPHINCS 不按同一个名字互认 |
| 其他相关方向 | [8197 CATX](https://eips.ethereum.org/EIPS/eip-8197)、[8209 commit/reveal](https://eips.ethereum.org/EIPS/eip-8209)、应用自定义 PQ verifier、加密 mempool、ZK 与 bridge 证明 | 建入扩展/兼容账。commit/reveal 不自动提供 PQ 授权；旧曲线阈值加密、Groth16 或 KZG 也不会因交易改用 PQ 而升级 |

### 现阶段不能静默化解的十二项 gate

| gate | 具体问题 | 退出条件 |
| --- | --- | --- |
| G01 | 8141 complete transaction ID/Hash 与 8288 stripping/aggregate identity 的组合约束 | 上游或明确 selected devnet release 给出一套 codec、hash、lookup、replacement、trie 与重建向量 |
| G02 | 040 使用 HASCLAIM，8288 候选仍提 PROOFPARAM/PROOF_READ_FLAG；主文本 dependency mode 与 PROOF mode 4 也存在不同设计 | 不择片段拼接；固定 claim/flag/stripping 与 VM 可观察行为的完整组合 |
| G03 | protocol verifier 地址、普通 CALL*、BAL、warmth 与 dispatch；EELS 地址是占位 | official profile 用发布常量；private profile 可明确固定实验分配，但不得改公共 map 或宣称官方地址 |
| G04 | 8250 主文本 signature-list/费用外层与 PROOF 外层差异；迁移候选 #12803 也基于另一 8141 形态 | 组合 EIP/EELS/fixtures 固定；不能用多个 decoder 试错或自动叠加 migration |
| G05 | 8483 deployment 地址 TBD，8450 为不同注册路径，登记不等于 duty 激活 | 锁定部署、PoP、requests、CL authority、替换与 transition；缺少选择则只做离线/组件测试 |
| G06 | [leanVM #787](https://github.com/leanEthereum/leanVM/issues/787) 与 [consensus-specs #5829](https://github.com/ethereum/consensus-specs/issues/5829) 报告 leaf index 未被同样的聚合语句绑定；观察时仍 open | 对所选库/电路实际证明范围做互验。上游修复或明确改变规范义务后重锁版本；wrapper 自填 leaf 字段不能关闭 gate |
| G07 | DC 研究分支不是完整 PQ DC；部分 timing、committee、rewards、slashings、fork transition 仍未定 | 固定组合规格、safety/liveness 假设、参数及 executable fixtures；不足部分保留 blocked_by_spec |
| G08 | 8479、8521、8141 和 8288 的引用/编码/证明组合仍需选择 | 固定 DA 参数、事务与 sidecar schema、LeanDA relation、gas 和 Engine/CL 集成，重新做可用性验收 |
| G09 | “最新分支”“devnet-0/1/2”“Lean devnet-2”容易混称；EL SDK pin 不自动适用于 CL | 取得目标网络正式 manifest/genesis/images/fixtures 与兼容库集合；不能拿旧 notes 或单个实现 PR 充当发布规范 |
| G10 | ERC-2612、订单、oracle、桥、治理/升级和 ZK 合约的旧签名/证明依赖 | 按具体部署版本审计授权图；适配或明确不支持，不给应用无条件 PQ 标签 |
| G11 | SDK 版本、参数、FIPS wire、历史 wire、CPU/ABI 与规范向量的区别 | 标注算法家族/参数/编码/实现/证明 protocol；真实参考向量、跨实现和构建平台通过后才加入 capability manifest |
| G12 | 7932/8051/8052/8355 等候选地址、registry 与 gas 设计不可任意合并 | 每个实验 profile 固定独立地址表、algorithm IDs 和 ABI；冲突时阻止启动，不采用 last-write-wins |

G06 不只是转述 issue：本次读取的 [leanVM main `93a082ff` claims 定义](https://github.com/leanEthereum/leanVM/blob/93a082ffde4a6e506b0ee802e5463ec0fd2803fd/crates/claims/src/lib.rs)仍将 leanXMSS claim 表示为 `(public_key, message)`；上述 PQ spec `ce96e033` 的 `XMSSAggregateStatement` 含 `leaf_index: Uint64`。因此必须在目标 release 上证明两者的实际约束对齐，不能仅凭“升级到了新 SDK”关闭此项。这里没有声称本次已经完成电路审计或复现了可利用攻击。

## 官方 devnet、PQ DC 与我们的网络必须分清

已核实的 [pq-devnet-0 说明](https://notes.ethereum.org/@ethpandaops/pq-devnet-0)是一个历史固定组合：PQ 在 genesis 激活、Heze off，采用 leanXMSS/VRF/STARK，**不测试 8483 登记和从 BLS 升级**。它锁定旧的 leanVM/spec 版本；不能替换成 PR #179 的 EL SDK 后继续叫同一网络。

更新的 PQ 研究分支已包含实验委员会轮转；[#5879](https://github.com/ethereum/consensus-specs/pull/5879)观察为已合入，`X_COMMITTEE_COUNTS=[16,8,4,2,1]` 等值是测试配置机制，不是主网常量。已有十二月计划跟踪 PQ-CL devnet-2、65,536-validator 实验与 [measurement spec](https://github.com/ethDreamer/pq-measurement-spec)；本次未取得可独立确认的完整 devnet-2 release manifest，因此不把研究分支当成它的最终发布。G09 必须在启动前关闭。

PQ Gasper 与 PQ DC 的当前讨论仍在权衡交付速度、聚合 critical path、硬件要求和完整设计。8453 明确把 available-chain voting 与 finality voting 分开，也明确不选择 PQ 签名。把普通 DC 的 BLS verifier 保留，再加一个 XMSS 工具，不构成 PQ DC。需要真实的 duty、消息、proof、fork-choice 和最终性组合测试。

8530 方向需要特别验证与 genesis-only devnet 不同的升级行为：已注册/未注册 validator 和 builder、legacy requests、pending deposits、退出/提款与旧 slashing 证据。它的旧证据处理不能自动照搬到 8453 候选：两条设计的叙述不同，必须按 profile 分开测试。旧 sync-committee light client 也不能默认继续使用，更不能让桥依赖未经验证的替代最终性。

## ETH2030 当前实现：哪些可以复用，哪些必须补

核对起点是 merged master [`2ecbe5a3`](https://github.com/alt-research/eth2030/commit/2ecbe5a3040f231fa70f11c4e9930499305a945d)。PR #179 观察 head 为 `8acd44a2`、仍 open/unmerged；它不是这个 master 的组成部分。未来合并后要记录新的组合树并重验。

| 当前代码/证据 | 可以复用 | 还不能声称 |
| --- | --- | --- |
| `pkg/crypto/pqc/README.md`、`provider_interop_test.go`、public-provider wrappers | 真实 ML-DSA/SLH-DSA/FN-DSA 与明确的历史算法适配、公开向量及接口控制 | 同名历史 enum 等于最新标准 wire，或这些算法已自动成为 8288/CL schemes |
| `pkg/core/vm/eip7932_draft.go`、`eip8051_expanded.go`、`precompile_ntt.go` | 隔离 registry/expanded verifier/算术测试 | 普通 native node 已按官方最终地址启用全部 PQ precompiles |
| `pkg/consensus/pq/pq_attestation.go` | ML-DSA attestation 的实验权限/消息测试 | 与官方 leanXMSS duties、VRF 和 PQ Gasper/DC 协议相同；classic fallback 在 PQ-only profile 中必须明确禁用 |
| `pkg/consensus/pq/stark_sig_aggregation.go` | 逐条验签、committee/消息一致性控制 | 当前结构真正生成 leanVM succinct aggregate。代码保留原始签名且拒绝非空 legacy `AggregateProof`，不能据文件名把它当 STARK prover |
| `pkg/das/pqblob/pq_blobs.go`、`pkg/crypto/pqc/blob_commit.go` | 现有 ordered-Merkle blob 与字节完整性测试 | 8479 的编码、LeanDA、PeerDAS 采样和网络集成；旧 wrapper 自称 placeholder，也不能作为经过分析的 lattice commitment |
| [PR #179 standalone module](https://github.com/alt-research/eth2030/tree/8acd44a22cf1a4cdc5aaaab87d8f77bfe5a5876a/pkg/research/pq8288) | 真正 leanSPHINCS、精确集合聚合/递归/裁剪、独立 re-admission、实际 Node/HTTP/PQ 重组测试 | 已经完成最新 8141+8288 节点/网络 activation，或已经运行 PQ DC/PQ DA |
| [PR #179 重组测试](https://github.com/alt-research/eth2030/blob/8acd44a22cf1a4cdc5aaaab87d8f77bfe5a5876a/pkg/research/pq8288/integration/reorg_e2e_test.go) | 强制 A→空 B→C，原始 PQ 字节重发、nonce/费用/storage 回滚、重新入块、invalid proof/replay/finalized rewind 控制 | 它的 Engine-driven EL-only finality 等于独立 PQ CL finality。其历史执行 profile 明确为 9c7074e0 |
| 旧 `docs/PQ_IMPLEMENTATION_REPORT.md`、`docs/PQ_ROADMAP_REPORT.md` | 研究索引与历史意图 | 当前全栈准备度或安全认证。里面的旧 fallback、聚合和 blob 描述必须由当前代码与新网络证据重新验证 |

重点差距是**贯通与权限闭环**：选定最新版 codec/claims 后，把真实签名连到原生 Node，完成原址/资产迁移，再把真实 aggregate 连到 block/Engine/CL/P2P；然后接入真正 PQ CL/DC 和 PQ DA。各层的“有包、有函数、有 benchmark”不能累计成全栈安全完成度。

## 应用交互中特别容易漏掉的授权

- ERC-20 `approve/transferFrom`、NFT 操作、DEX/vault 的普通调用通常不需要改资产合约，但钱包的发送方身份、receiver 回调、重入、批处理和失败收费仍须测试。
- [ERC-1271](https://eips.ethereum.org/EIPS/eip-1271)允许合约定义自己的验签；它不自动让所有依赖方支持 PQ。返回 magic value、wrong digest、revert、gas、调用者/context 与旋转旧签名失效都要覆盖。
- [ERC-2612](https://eips.ethereum.org/EIPS/eip-2612)等基于 `ecrecover` 的 permit、旧 Permit2 路径、订单簿或治理签名，不因为 owner 是 PQ smart account 就自动兼容。需要具体 PQ/1271-aware adapter，或明确使用链上 approve；不能绕过旧合约的验证器。
- [EIP-712](https://eips.ethereum.org/EIPS/eip-712)是 typed-data/domain 结构，不是 PQ 签名算法。UI 必须显示 domain/chain/target/amount/期限，验证实际 bytes 与签名 policy 一致。
- ERC-4337、7702、硬件钱包和 P256 passkey 都是兼容/迁移工具，而非“天然 PQ”。保留的 ECDSA guardian、proxy admin、upgrade key、relayer 特权或旧恢复路径，都可能推翻整个账户的 PQ 控制承诺。
- ERC-4337 UserOperation 与原生 FrameTx 必须分别走真实 EntryPoint/bundler 或原生路径验收；未部署账户若支持 ERC-6492，还要校验 factory/initcode/1271 的完整授权闭环。两项是声明兼容时的应用能力，不是把它们自动写入 PQ 共识。
- 桥、oracle、rollup 和隐私应用必须把外部验证器列入安全图。若底层仍是 BLS light client、KZG 或曲线 SNARK，演示只能说明具体子路径已迁移；不能称整套应用已 PQ。

算法敏捷性也有权限前提：若唯一授权 key 或所有恢复路径已经同时失陷，不能保证事后无损恢复。应预先设计并测试独立的恢复信任与明确的升级规则，而不是在风险出现后由维护者任意改共识或替用户解锁资产。

由这些差距直接生成 [测试目录](TEST_CATALOG.md)。它们是开发任务，不是把上游尚未决定的规则变成 ETH2030 的默认规则。
