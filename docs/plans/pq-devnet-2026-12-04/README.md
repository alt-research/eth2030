# ETH2030：面向用户的 PQ Ethereum devnet 验收计划

调研日期：2026-12-04，Asia/Shanghai。本文是开发与测试设计，**不是已运行结果，也不是密码学安全认证**。测试目录的每一项初始均为 `not_run`；已有单测、历史网络或 PR 证据只用来定位可复用的工作，不能替代新组合网络的验收。

目标是让用户实际完成“创建或迁移 PQ 账户 → 转账、交易和调用合约 → 经过真实 PQ 验证、8288 聚合、数据可用性检查和 PQ 共识 → 最终确认 → 换钥、恢复、重组和节点重启后继续使用”。协议未定处保留阻塞，不能为了演示自定共识规则。开发上先打通窄的真实路径，再扩展功能面。

阅读顺序：[当前研究与实现差距](RESEARCH_AND_GAPS.md) → [开发顺序与演示门槛](DEVELOPMENT_AND_DEMOS.md) → [逐项测试列表](TEST_CATALOG.md)。[test-catalog.json](test-catalog.json) 是用例数据源；[sources.json](sources.json) 保存阅读版本、来源和哈希。以上文档补充已有十二月 devnet 开发计划的**用户行为、应用与全栈验收**，不覆盖或重写其 EL 实现任务。

## 我们究竟要向用户证明什么

PQ 钱包签出一笔交易，只证明了全栈目标的一部分。完整演示必须追踪下面的安全依赖。

| 层面 | 用户可观察的事实 | 不足以证明它的现象 |
| --- | --- | --- |
| 账户控制 | 只有当前授权的真实 PQ key/policy 能花钱、改码、恢复或升级账户 | 地址名叫 PQ、前端显示 PQ、只换交易签名但仍保留旧 ECDSA 管理员 |
| 应用授权 | token、DEX、治理、oracle、桥和合约管理员的每条授权路径都有清楚的算法与权限模型 | 用户从 PQ 钱包发起调用，但合约内部仍只信任旧 `ecrecover` 签名 |
| 交易验证 | 原始交易、签名消息、resolved claims、执行状态和 receipt 一致 | 独立验签函数通过，或聚合关系通过而账户从未 APPROVE |
| EIP-8288 | 真正验证精确 claim set 的 proof 经 builder、Engine、CL、P2P、import、历史查询完整传递 | 一个本地 proof 文件、非零 digest、假 prover、只在 builder 端验证 |
| PQ 共识 | CL 的实际 duties、签名、聚合证明、fork choice 和最终性符合锁定网络 | EL 中有 `consensus/pq` 包、空块增长、仍用 BLS 的 CL 配一个 PQ 钱包 |
| PQ DC | 可用链与 finality gadget 的两条 duty 都采用被选定的 PQ 组合；确认与最终性明确区分 | 普通 DC 加一个 PQ 名称，或把 confirmed tip 显示成 finalized |
| 数据 | blob、编码、承诺、采样、重建和证明都走指定 PQ DA 路径 | 本地 Merkle root、旧 KZG blob，或只有 commitment 相等而数据不可获得 |
| 运营 | 备份、签名历史、跨机接管、升级、故障和被攻破算法演练不产生授权降级 | 重启后恢复初始 XMSS leaf、prover 离线便接受无 proof 的块 |

展示应使用“**在固定实验 profile 和公开威胁模型下，完成这些经验证的 PQ 路径**”。尚未达到相应门槛时，不能称为“整条链已完全抗量子”“经过安全审计”“与主网同等安全”。即使全部用例通过，也不等于证明算法无漏洞；外部密码学审查、实现审计、参数分析和形式化验证仍是独立工作。

## 六个 profile，最终才是一个组合演示网

这些是 ETH2030 的测试分组名称，不是上游 fork 名或激活决定。一个 profile 只能有一套确定的编码、地址、参数、证明语句和 fork rules。分开测试不是终点；最终 `combined` 必须重新执行跨层用例。

| profile | 范围 | 开始网络验收之前的条件 |
| --- | --- | --- |
| `pq-el` | 8141 PQ 账户、原生执行、合约交互、迁移、nonce、收费与 RPC | 锁定完整 EL/EELS/fixture 组合，解决对应 schema、verifier 与 migration 选择；历史 9c7074e0 与最新 040e94a4 分开 |
| `pq-agg` | 8288 leanSPHINCS 聚合、stripping、8437 网络传输、Engine/CL availability | G01/G02/G03：标识哈希、flag/claim 模型和跨层组合明确；不得同时启用竞争草案 |
| `pq-cl` | 锁定版本的 PQ Gasper/8530 方向，leanXMSS、VRF、attestation proofs | 官方 devnet manifest、库兼容集合、genesis、CL 镜像与 fixtures 全部固定；G06/G09 关闭或由上游明确修订义务 |
| `pq-dc` | 8453/DC 与 PQ duty/proof 组合 | G07：完整组合规格和 fixtures；仅有 DC 分支及 PQ 分支不满足条件 |
| `pq-da` | 8479 PQ PeerDAS、相应 blob 格式及 8521 候选扩展 | G08：DA、8141、8288、Engine 与编码证明的同一组合版本固定 |
| `combined` | PQ 账户与应用 → 8288 → PQ DA → PQ CL/DC → 最终性 → 恢复 | 必须明确选择 PQ Gasper 或 PQ DC；二者不是同一 fork 同时打开的开关。通过所有适用 P0 及组合场景 |

另设 `algorithm-lab`：7932、8051、8052、8355、7885、7619、ML-DSA/FN-DSA/SLH-DSA、混合策略和替代算法的隔离对照。运行库支持不表示该算法已进入 8288、PQ CL 或某个官方 precompile registry。`all PQ` 在这里指对相关安全面完整建账，而非把所有互斥提案同时激活。

## 用户和维护者的行为范围

| 角色 | 必须纳入的行为 |
| --- | --- |
| 新用户 | 创建/备份/恢复 PQ 账户，收款、转账、部署钱包，确认交易、核对费用和浏览器结果 |
| 现有 ETH 用户 | 原址迁移或资产迁移、撤销旧权限、验证旧 key 失效、授权轮换、失败迁移恢复 |
| 钱包/托管方 | seed/keystore 互导、硬件/远程签名、并发签名、交易预览、丢失设备、账户恢复与密钥泄露演练 |
| DApp 用户 | ERC-20、NFT、多签、批量交易、DEX、借贷、vault、治理、消息签名、订单与 permit 类授权 |
| 合约管理员 | proxy/implementation 升级、pauser/guardian、治理和 timelock 的 PQ 控制与权限移交 |
| sponsor/relayer | paymaster 授权、预留、额度、替换、withdrawal、赞助失败及链重组 |
| builder/aggregator | 真实聚合、去重/裁剪、精确证明、proof 可用性、超时、恶意输入及资源上限 |
| 验证者/质押池 | keygen、注册、激活、各类 duty、leaf 安全、故障接管、slashing、退出、提款 |
| 节点/CL 维护者 | 加入、同步、校验、重组、重启、prover/sidecar 故障、数据库与跨版本迁移 |
| L2/桥/oracle 运维 | blob 发布与恢复、最终性证明、外部签名信任、桥权限及链外服务的 PQ 依赖 |
| 审查者/运营人员 | 独立重验 artifacts、核对 profile 与源码、查看阻塞项、运行公开复现脚本和限定展示结论 |

## 每个用例的共同验收合同

1. **固定输入。** 记录所有源码 SHA、库与 ABI/proof protocol、二进制/容器 digest、genesis/config/fixture 哈希、chain ID、fork 参数、硬件和工具版本。CL 与 EL 可以使用不同版本，但必须在各自选定的兼容集合内；不能用“版本号相同”代替互验，也不能把不兼容 proof 库混用。
2. **真正触发目标。** 保存交易原始字节和 hash、签名消息/claim set、执行 trace、block/tx/receipt/state roots、Engine 请求/响应和 proof transport/verification 证据；CL 保存实际 duty、validator set、签名/证明与最终性。零交易、零目标 frames、零 PQ 验证、零聚合或没有真实 signer 的规模数字均不能通过相应项。
3. **独立判据。** 参考 verifier/CL/EL 必须是独立实现或明确承认同实现对照的局限；比较同一输入和状态。聚合 verifier 不能替代账户权限验证；两个 eth2030 EL 不能宣称独立 EL 互操作。
4. **结果分类。** `pass / fail / blocked_by_spec / unsupported / not_run` 分开统计。缺少库、正式 fixture 或 profile 定义是阻塞或不支持；必需项不能通过 skip 获得绿色。崩溃、panic、signal、RPC 断连和超时不能算作正确拒绝。
5. **正负成对。** 每条有效路径配错误 key/message/domain/nonce/权限/数据的控制。负向用例需命中预定拒绝层，证明状态、费用、nonce、pool reservations 和输出未发生不允许的变化。
6. **最终性和重组。** 区分 pending、included、available/confirmed 和 finalized。必须强制触发指定重组，而非等待运气。失去 canonical inclusion 后，只在规则仍允许时重新广播原始签名字节；不能偷偷换 nonce、续期或重签使记录“通过”。记录孤块、回滚、重新入块、一次性收费和 finalized rewind 拒绝。
7. **完整保存失败。** 测试日志必须有唯一、完整的 case/package 生命周期。保留首次失败、修复提交和新运行，不能覆盖、拼接重放或挪用旧 head 的绿色结果。独立 admission 重新计算关键哈希并核对证据，而非只读取 `success: true`。
8. **用户体验的真实性。** 演示 UI、RPC、explorer 和索引器显示同一个 canonical 结果；负向操作的失败理由、费用及恢复动作可解释。所有 demo 只用明确标注的测试资产，不把测试网 TPS、成本或 finality 时间推广为主网承诺。

应用用例默认重复三个授权模式：旧 ECDSA 对照、原生 PQ 控制、经明确 policy 规定的迁移/混合模式。若混合承诺依赖两种签名，则必须验证 AND，而不是能被单个旧签名绕过的 OR；若展示兼容模式，应明示其较弱安全属性。

一个 case ID 是测试义务，不是执行次数。不同 profile、参数和正负样本使用独立 `variant_id`，实际结果建议存入 `runs/<manifest-hash>/<case-id>/<variant-id>/result.json`，包含 source/build identity、输入哈希、预期和实际判据、证据清单、退出码、开始/结束时间与失败原因。计划目录不因某次演示成功而批量改成 pass；完整 claim set 和原始 witnesses 的公开范围也必须符合实验隐私说明，secret keys 永不进入证据包。

## 范围与后续迭代

本目录不声称列尽所有未来 EIP、所有合约或所有攻击。它建立可增补的具体范围：每个 profile、用户角色、信任边界与相关提案都有测试或明确阻塞。新增 EIP、参数、钱包 verifier、合约管理员、CL duty 或证明后端，必须补充对应条目并重跑受影响路径。

任何核心安全假设变化都生成新版本 manifest、独立网络标识与证据目录；先做差分与迁移设计，再决定是否重启或执行明确的升级。旧 leaf signing history、账户权限、余额、proof availability 和 finalized history 的保留要求不得因“实验更新”被省略。
