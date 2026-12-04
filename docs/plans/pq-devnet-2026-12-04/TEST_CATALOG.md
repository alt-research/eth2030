# PQ devnet 用户行为与集成测试目录

2026-12-04。共 **240** 项设计用例，当前全部 **not_run**，不是通过记录。数据源为 [test-catalog.json](test-catalog.json)。

P0：所宣称功能的必要正确性/安全验收。P1：测量项；公开性能或规模声明时同样必须完成。profile 列表是适用范围，不是要在同一网络叠加的提案；按动作实际涉及的角色/方案选择子集。上游 gate 未关闭时记录 blocked_by_spec，不能用 skip 使组合网变绿。

每项都继承 [README 的共同验收合同](README.md#每个用例的共同验收合同)。具体 evidence 字段、owner、phase、source IDs、profile 与 gate 在 JSON 中完整列出；新 harness 应按这些 IDs 输出独立证据。列出的 source 是阅读依据，不表示其全部候选可同时组合。

通用参数化：有效/错误 key、message、domain、chain/fork、nonce；金额零/边界；长度与 gas 的 N-1/N/N+1；有效、无效、未知/缺失证明；cold/warm 与 native/cgo/无后端；相关 fork 边界前后。只有与该用例适用的维度才运行，禁止构造无效控制命中错误拒绝层。

通用网络证据：原始字节与哈希、明确 profile、实际 Engine/CL 处理、canonical block/receipt/state、独立 finality；凡宣称恢复/重组，必须由确定性 fault schedule 证明事件实际发生。

## BASE：版本、信任边界与验收入口（12 项）

负责：`integration/security`。适用：`pq-el`, `pq-agg`, `pq-cl`, `pq-dc`, `pq-da`, `combined`, `algorithm-lab`。阶段：`D0`。

依据：`PROJECT`, `EIP-8141`, `PR-12787`, `EIP-8530`, `PR-12566`, `PR-12604`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-BASE-001 · 可复现网络清单 | P0 正向 · 节点运维 | 从干净目录按 manifest 构建并启动 | 所有源码、镜像、genesis、chain ID、fork 与 verifier 参数哈希一致 |
| PQ-BASE-002 · 跨 profile 拒绝 | P0 负向 · 节点运维 | 将另一个网络的交易、proof 或数据库接入当前节点 | 在明确版本边界拒绝，不能尝试多个 decoder 后任选一个接受 |
| PQ-BASE-003 · 空链不能验收 | P0 负向 · 测试维护者 | 运行只有空块或零 PQ frames 的工作负载 | 相应功能验收失败，不能由区块增长代替 |
| PQ-BASE-004 · 假 prover 控制 | P0 负向 · 审查者 | 替换为恒真、非零哈希或仅返回成功的 provider | 深层错误证明控制失败，网络不得给出目标功能通过 |
| PQ-BASE-005 · 缺失后端 | P0 负向 · 节点运维 | 移除需要的 verifier、动态库或 sidecar | 报告 unavailable/unsupported 并阻止相应发布，不能伪装有效或用 classic fallback |
| PQ-BASE-006 · 证据唯一完整 | P0 不变量 · 审查者 | 删除、重放、截断或混入旧 head 的测试事件 | admission 拒绝缺项和重复生命周期，保留首次失败 |
| PQ-BASE-007 · 独立客户端身份 | P0 不变量 · 审查者 | 审查两个 EL/CL 的源码与实现来源 | 同实现的两个实例只计副本一致性，不计独立客户端互操作 |
| PQ-BASE-008 · 错误拒绝层 | P0 负向 · 测试维护者 | 给坏 proof 重算外围 hashes 并与有效样本对照 | 无效样本到达目标 verifier 后拒绝；连接错误与崩溃不算有效拒绝 |
| PQ-BASE-009 · 密码依赖清单 | P0 不变量 · 安全审查者 | 枚举账户、管理员、CL、DA、桥、prover 和 TLS 的实际算法 | 每条信任边都有算法、参数、实现、版本及仍存在的经典依赖 |
| PQ-BASE-010 · 用户状态标签 | P0 不变量 · 钱包用户 | 观察 pending/included/available/confirmed/finalized 状态 | 标签来自真实节点证据；confirmed 不冒充 finalized |
| PQ-BASE-011 · 公开证据独立重验 | P0 不变量 · 第三方 | 仅凭发布的无秘密材料重新校验 hash、claim、proof 和 receipts | 重验成功绑定同一源码与网络；不需要信任 success 布尔值 |
| PQ-BASE-012 · 阻塞不能跳过 | P0 负向 · 测试维护者 | 停用一个宣称支持的核心 profile 或移除 fixtures | 显示 blocked/unsupported/not_run，不计入已完成或通过分母 |

## KEY：密钥生成、签名器和备份（16 项）

负责：`wallet/CL-key-tools`。适用：`pq-el`, `pq-cl`, `pq-dc`, `combined`, `algorithm-lab`。阶段：`D1`。

依据：`ERC-8517`, `ERC-8519`, `EIP-8310`, `EIP-8530`, `PROJECT`。Gate：`G09`, `G11`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-KEY-001 · 新建 PQ 用户账户 | P0 正向 · 钱包用户 | 生成真实选定 PQ key，创建账户并核对地址/公钥承诺 | 地址与 verifier policy 一致，未复用演示 seed |
| PQ-KEY-002 · 确定性派生互验 | P0 正向 · 托管工具开发者 | 按 ERC-8517 固定向量由两个独立工具派生 | account/XMSS/VRF seeds 和公开 roots 逐字节一致 |
| PQ-KEY-003 · 网络与角色隔离 | P0 负向 · validator/builder keygen | 对相同主 seed 改 network、account index 或 role | 派生结果按规范分离，跨角色签名不能授权 |
| PQ-KEY-004 · keystore 互导 | P0 正向 · 验证者运维 | 在两个工具间按选定 8519 或 8310 格式导入导出 | 公钥、参数、版本与加密校验一致，不混用不同格式 |
| PQ-KEY-005 · 损坏与口令错误 | P0 负向 · 钱包用户 | 修改 ciphertext、校验和、版本或提供错误口令 | 明确拒绝，不生成另一个可用身份或静默重置状态 |
| PQ-KEY-006 · 签名历史恢复 | P0 故障/恢复 · 验证者运维 | 恢复 seed、keystore 与 signing history 后接续 duty | 可用 leaf 不回退；缺少权威状态时按选定规范安全拒绝签名 |
| PQ-KEY-007 · 多机重复签名 | P0 负向 · 质押池 | 两个实例请求同 key/leaf 对不同消息签名 | 签名器拒绝冲突并留下持久化记录，不能只依赖最终 slashing |
| PQ-KEY-008 · commit-before-sign 崩溃 | P0 故障/恢复 · 远程签名器运维 | 在状态持久化、签名返回前后分别杀进程 | 重启不复用已消费 leaf；幂等重试按选定方案处理 |
| PQ-KEY-009 · 远程签名器权限 | P0 不变量 · 托管方 | 请求未授权 network、role、key、domain 或 duty | 签名器拒绝越权请求，日志中不泄露 seed/secret key |
| PQ-KEY-010 · 离线签名往返 | P0 正向 · 钱包用户 | 离线设备展示并签名，联网设备仅广播 | 显示内容与签名 bytes 相同，广播不要求在线私钥 |
| PQ-KEY-011 · 不支持的硬件算法 | P0 负向 · 硬件钱包用户 | 请求硬件未实现的 PQ 签名 | 明确 unsupported，不能在用户不知情下换为 P256/ECDSA |
| PQ-KEY-012 · 丢失设备 | P0 故障/恢复 · 钱包用户 | 用明确的恢复 policy 换设备和 key | 资产与权限保留，旧设备不能继续满足新 policy |
| PQ-KEY-013 · 秘密材料不外泄 | P0 不变量 · 安全审查者 | 审查 CLI 参数、日志、metrics、bundle 和 explorer | 仅发布公钥/签名/proof；seed、keystore 口令不进入 artifacts |
| PQ-KEY-014 · 错误参数和编码 | P0 负向 · 签名库开发者 | 交叉输入历史 Dilithium/Falcon、FIPS 格式和 leanSPHINCS 数据 | 只接受 manifest 指定参数和 wire，不按名称猜测格式 |
| PQ-KEY-015 · 算法家族互不混称 | P0 不变量 · 钱包开发者 | 展示 SLH-DSA、leanSPHINCS、leanXMSS、ML-DSA/FN-DSA 能力 | 每个 capability 附准确参数与 verifier；KEM 不当作签名 |
| PQ-KEY-016 · keygen 与缓存预算 | P1 测量 · 节点运维 | 测量冷/热 keygen、XMSS tree/cache 构建及内存 | 记录真实成本、失败恢复与最低资源，不把预计算隐藏在延迟之外 |

## MIG：账户迁移、密钥退役与恢复（17 项）

负责：`wallet/native-EL/contracts`。适用：`pq-el`, `combined`。阶段：`D1`。

依据：`EIP-8141`, `PR-12714`, `PR-12803`, `EIP-8298`, `EIP-8151`, `EIP-8425`, `PROJECT`。Gate：`G03`, `G04`, `G10`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-MIG-001 · 空 EOA 原址迁移 | P0 正向 · 现有用户 | 按选定迁移 profile 将空代码 EOA 变为 PQ 控制账户 | 同地址资产可用，代码/nonce/storage 与参考一致 |
| PQ-MIG-002 · 已有资产原址迁移 | P0 正向 · 现有用户 | 迁移持有 ETH、token、NFT 和 allowances 的账户 | 余额、所有权和授权图完整；旧权限逐项重新评估 |
| PQ-MIG-003 · 7702 已委托账户迁移 | P0 正向 · 钱包用户 | 从已有 delegation 状态迁移到选定 PQ wallet | 仅按选定 proposal 改码，账户身份与域绑定正确 |
| PQ-MIG-004 · 永久 delegation 候选 | P0 负向 · 钱包开发者 | 在独立 #12803 profile 测 set-key 目标、长度与权限 | 正确部署 regular code 才可退役；不能默认与 PROOF/deferred-adoption 合并 |
| PQ-MIG-005 · 旧 key 直接花费 | P0 负向 · 模拟旧 key 泄露者 | 迁移完成后用有效旧 ECDSA 签名发送 legacy 交易 | 按选定退役规则拒绝，余额和控制权不改变 |
| PQ-MIG-006 · 旧 key 重新委托 | P0 负向 · 模拟旧 key 泄露者 | 用旧 7702 authorization 或重放旧 migration tuple | 不能恢复 ECDSA 控制或改指向攻击者代码 |
| PQ-MIG-007 · 旧 ecrecover 旁路 | P0 负向 · DApp 与攻击者 | 迁移后经 8151 涉及的 raw-code/code-class 路径请求授权 | 与锁定 fork 的状态/收费规则一致，不能绕过 PQ policy |
| PQ-MIG-008 · protocol verifier 区别 | P0 负向 · EL 开发者 | 在同一输入上比较纯 protocol secp verifier 与 stateful ecRecover | 不得将一个路径的状态规则误应用于另一个路径 |
| PQ-MIG-009 · PQ 换钥 | P0 正向 · 钱包用户 | 用现有授权 policy 把 PQ key A 轮换到 B | B 可用，A 的新授权和过期会话失效；nonce/history 一致 |
| PQ-MIG-010 · 恢复权限后门 | P0 负向 · 安全审查者 | 枚举 guardian、owner、module、proxy admin 与升级权限 | PQ-only 声明下没有单个旧 ECC key 可重置控制权 |
| PQ-MIG-011 · 恢复到新 PQ policy | P0 正向 · 丢失主 key 的用户 | 按明确 guardian/threshold/timelock 策略恢复 | 满足原规则才迁移；恢复不能重新打开已退役 ECDSA 路径 |
| PQ-MIG-012 · 失败迁移回滚 | P0 负向 · 钱包用户 | 在迁移中触发 revert/OOG 或 deferred adoption 冲突 | 代码、pending code、key、费用和 nonce 按选定边界结算，不能半迁移 |
| PQ-MIG-013 · 跨迁移重组 | P0 故障/恢复 · 节点与用户 | 强制让迁移块被重组移出，再合法重新入块 | 权限、代码、nonce、BAL 和索引器一起回滚并恢复 |
| PQ-MIG-014 · 迁移后重启同步 | P0 故障/恢复 · 节点运维 | 重启节点并从另一实现同步迁移后状态 | 缺失 adopted code 被正确取回，state root 与 PQ 控制一致 |
| PQ-MIG-015 · 算法泄露演练 | P0 不变量 · 安全团队 | 假定旧 signer 私钥已知，执行预先定义的紧急 PQ 轮换 | 攻击者无法走退役路径；记录恢复窗口，不能声称实际破解 ECDSA |
| PQ-MIG-016 · Q-day freeze 未定部分 | P0 负向 · 协议研究者 | 检查 8425 cutoff/ownership/recovery 算法是否完整 | 未定恢复规则保持 blocked_by_spec，不凭本地证明 stub 解锁账户 |
| PQ-MIG-017 · 恢复信任的独立性 | P0 不变量 · 安全审查者 | 模拟一种签名方案或主 key 失陷，并遍历所有恢复授权者 | 只有原规则下仍可信的独立路径可恢复；全部授权已失陷时不得声称可无条件无损恢复 |

## TX：交易、费用、nonce 与原生执行（20 项）

负责：`native-EL/wallet/txpool`。适用：`pq-el`, `pq-agg`, `combined`。阶段：`D1`。

依据：`PR-12714`, `EIP-8250`, `EIP-8272`, `EIP-8141`, `PROJECT`。Gate：`G01`, `G02`, `G03`, `G04`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-TX-001 · PQ ETH 转账 | P0 正向 · 钱包用户 | 真实 PQ 签名转账给 EOA 与合约账户 | 收款金额、sender/payer、nonce、gas 和 receipt 与参考一致 |
| PQ-TX-002 · 部署与首次操作 | P0 正向 · 新钱包用户 | 在允许的同一事务中部署账户并执行首个动作 | 部署例外、授权与收费符合前缀规则，不能抢先接管账户 |
| PQ-TX-003 · 完整签名绑定 | P0 负向 · 安全测试者 | 分别修改 chain、nonce、费用、gas、target、value、calldata | 每个控制均在规定层拒绝；无非法状态/余额变化 |
| PQ-TX-004 · 无授权与错误 claim | P0 负向 · 攻击者 | 给出有效 PQ 签名但错误 key/message/verifier，或 wallet 不 APPROVE | 不得执行授权 body，聚合成功也不能补上账户权限 |
| PQ-TX-005 · canonical message 与显式消息 | P0 正向 · 钱包开发者 | 按 selected profile 分别签 canonical/default 和允许的 explicit claim | HASCLAIM 完整匹配 verifier/key/message，不存在隐式授权 |
| PQ-TX-006 · pure context 越权 | P0 负向 · 恶意 contract verifier | 读取被禁上下文/状态或调用不允许目标 | pure verifier 正确 halt，普通 STATICCALL 成功不代表 pure 合法 |
| PQ-TX-007 · 双 gas 池与 full proof charge | P0 不变量 · 钱包与 EL | 分别穷尽 execution/state budget，比较 inline/aggregated proof | 没有交叉透支；proof 按规范收费，聚合不虚构费用折扣 |
| PQ-TX-008 · 失败 body 的结算 | P0 故障/恢复 · DApp 用户 | 有效验证后写状态/发日志，再使 body revert | 失败 body 的 storage/logs 回滚，允许的 nonce/费用结算保留 |
| PQ-TX-009 · atomic batch 回滚 | P0 故障/恢复 · DApp 用户 | 多 frame approve/swap/transfer 中令后项失败 | 原子边界内效果全部回滚，不能留下 allowance 或部分转账 |
| PQ-TX-010 · 赞助费用 | P0 正向 · 无 ETH 用户 | 按 selected paymaster 流程完成 PQ 操作 | 正确 payer 实际支付，sender 资金与预留符合记录 |
| PQ-TX-011 · 赞助超额和替换 | P0 负向 · paymaster 运维 | 并发提交、替换、驱逐或撤回导致总预留超余额 | 原子预留/释放，无超额支付；invalid/reorg 不能泄漏 reservation |
| PQ-TX-012 · keyed nonce 相交与不交 | P0 正向 · 钱包用户 | 使用相交/不交 key sets 提交合法序列 | 独立域及共同序号按选定 8250 规则消费；不自动放宽每 sender 单条公共 pending policy |
| PQ-TX-013 · single-use 与重放 | P0 负向 · 攻击者 | 重复已使用 key、旧 sequence 或完整已确认交易 | 准确拒绝；不能以不同聚合包装再次消费 |
| PQ-TX-014 · pool 与 block 规则分离 | P0 不变量 · builder | 构造符合共识而不满足公共池 policy 的私有交易 | 公共池可拒收；importer 不能把 policy 自动当共识无效 |
| PQ-TX-015 · expiry 与 recent root | P0 正向 · 钱包用户 | 使用有效期限和指定 slot 的已发布 root | 前缀顺序、slot 贯通、窗口和根读取符合组合 fixtures |
| PQ-TX-016 · 过期与孤根 | P0 负向 · 钱包用户 | 提交过期、未来或已被重组移出的 root 引用 | 拒绝原因命中预期前缀，不能借 timestamp 猜测 slot |
| PQ-TX-017 · 模拟与估算 | P0 正向 · 钱包和 DApp | 对成功、失败和赞助交易调用 eth_call/estimateGas/trace | 估算覆盖真实 PQ 验证与双 gas；模拟不消费真实 nonce/leaf 状态 |
| PQ-TX-018 · 收据与历史 RPC | P0 不变量 · explorer 用户 | 比较两节点及重启后的 tx/receipt/raw/trace 查询 | 完整字节、索引、payer、logs、费用、roots 和 canonical 状态相同 |
| PQ-TX-019 · 用户授权加速替换 | P0 正向 · 钱包用户 | 明确授权改费重签 pending PQ 交易并观察 replacement | 新 hash 和授权可见；按 selected policy 更新预留/nonce，不能将它冒充原字节重组恢复 |
| PQ-TX-020 · 取消未确认交易 | P0 正向 · 钱包用户 | 按选定规则用同 nonce 的显式授权替代动作取消 pending 意图 | 显示真实竞争/最终入块结果；不能取消已 finalized 操作或把本地移池当链上成功 |

## APP：合约与 DApp 用户行为（30 项）

负责：`contracts/wallet/application-QA`。适用：`pq-el`, `combined`。阶段：`D1`。

依据：`ERC-1271`, `EIP-712`, `ERC-2612`, `ERC-4337`, `ERC-6492`, `PR-12714`, `PROJECT`。Gate：`G04`, `G10`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-APP-001 · ERC-20 转账与授权 | P0 正向 · token 用户 | 用 PQ wallet transfer/approve/transferFrom 并撤销 allowance | sender 身份、事件、余额和 allowance 正确 |
| PQ-APP-002 · 旧 permit 不兼容 | P0 负向 · token 用户 | 让 PQ smart account 使用硬编码 ecrecover 的 ERC-2612 路径 | 明确不支持或走经验证 adapter；不能返回伪成功 |
| PQ-APP-003 · 1271-aware permit | P0 正向 · DApp 用户 | 在明确支持 contract signatures 的版本提交 PQ permit | magic value、domain、nonce、deadline、amount 和 spender 均绑定 |
| PQ-APP-004 · 链上 approve 替代路径 | P0 正向 · DEX 用户 | 在不支持 PQ permit 的 DApp 用正常 approve 后 swap | 资产可操作，UI 清楚解释两步费用与权限范围 |
| PQ-APP-005 · NFT 与 receiver 回调 | P0 正向 · NFT 用户 | mint/transfer/safeTransfer ERC-721 至 PQ wallet | receiver 授权和回调正确，无错误 EOA 假设 |
| PQ-APP-006 · 多资产批转 | P0 正向 · 游戏用户 | PQ wallet 执行 ERC-1155 batch 与回调 | 每个 token/amount 一致，失败时没有部分资产丢失 |
| PQ-APP-007 · 部署合约与工厂 | P0 正向 · 开发者 | 由 PQ wallet 经 CREATE/CREATE2/factory 部署 | deployer/owner、地址、initcode 与事件正确 |
| PQ-APP-008 · 多签账户 | P0 正向 · 团队钱包 | 配置 m-of-n 独立 PQ signers 并执行操作 | 按独立授权 key 计数，重复 signer 或 aggregate 重复 claim 不算多票 |
| PQ-APP-009 · 混合 AND 策略 | P0 负向 · 高价值账户 | 在宣称 AND 的混合 policy 中分别只提供经典或 PQ 签名 | 两种单签均不能授权；UI 不把 OR policy 展示为同等安全 |
| PQ-APP-010 · 会话 key 与额度 | P0 正向 · 自动化用户 | 创建 scoped PQ session，限 target/amount/期限，再撤销 | 越权、超额、过期与撤销后的操作均失败 |
| PQ-APP-011 · Typed-data 消息 | P0 正向 · 钱包用户 | 签署并核对 EIP-712 domain、chain、contract 与消息 | 展示内容和签名 digest 一致，不把 typed-data 当作算法 |
| PQ-APP-012 · 登录签名隔离 | P0 负向 · 网站用户 | 将登录挑战用于交易、订单或另一网站 | domain/purpose/nonce 绑定阻止跨用途重放 |
| PQ-APP-013 · ERC-1271 错误返回 | P0 负向 · 恶意签名者 | 使 verifier 返回非 magic、revert、短返回值或耗尽 gas | 依赖合约拒绝；不能把非零返回或调用成功当验签成功 |
| PQ-APP-014 · DEX 完整闭环 | P0 正向 · DEX 用户 | approve→swap→LP add/remove→赎回资产 | 余额守恒、slippage/价格限制、receiver 与事件一致 |
| PQ-APP-015 · 离线订单与 Permit2 | P0 负向 · 交易用户 | 分别测试当前部署的 ECDSA-only 与 PQ-aware order 路径 | 旧路径不能绕过签名，适配器绑定全部订单字段与 cancellation nonce |
| PQ-APP-016 · 借贷与清算 | P0 正向 · 借贷用户 | 存抵押、借款、还款、提款并触发受控清算 | 权限与偿付状态正确，oracle 签名依赖单独列出 |
| PQ-APP-017 · ERC-4626 vault | P0 正向 · 储蓄用户 | deposit/mint/withdraw/redeem 并校验 allowance | share/asset、receiver、rounding 和事件与参考相同 |
| PQ-APP-018 · 治理与 timelock | P0 正向 · DAO 成员 | PQ 投票、委托、排队并执行治理操作 | 票权、nonce、期限和 timelock 不可被旧签名伪造 |
| PQ-APP-019 · proxy 管理员遗漏 | P0 负向 · 安全审查者 | 用旧 admin/implementation owner/guardian 尝试升级 PQ wallet 或 DApp | PQ-only 声明下不存在单个旧 ECC 管理员可改控制逻辑 |
| PQ-APP-020 · 批量 approve+swap | P0 正向 · 钱包用户 | 正常完成与中途故障分别执行多动作 batch | 成功时完整事件一致，失败时按 selected atomic 边界回滚 |
| PQ-APP-021 · 重入与 code adoption | P0 负向 · 恶意合约 | 通过 receiver/DELEGATECALL/重入观察迁移和 pending code | 旧/新 code 的可见性按选择的迁移规范，不可中间接管账户 |
| PQ-APP-022 · 合约赞助 gas | P0 正向 · 商户用户 | 由 PQ sponsor/policy 支付费用并执行商业动作 | 收费、退款、业务失败与授权限制可追溯 |
| PQ-APP-023 · oracle 旧签名 | P0 负向 · oracle 消费者 | 用掌握旧 signer key 的测试者更新喂价 | PQ-only oracle 必须拒绝；未迁移 oracle 被标为经典依赖 |
| PQ-APP-024 · 桥的最终性依赖 | P0 负向 · 跨链用户 | 给桥提交旧 BLS light-client 或未验证替代 checkpoint | 不得因 L1 钱包为 PQ 而自动接受；明确当前桥是否 PQ |
| PQ-APP-025 · L2 存入与提出 | P0 正向 · rollup 用户 | 走 deposit、消息消费、withdrawal/finality 验证 | 桥管理员、DA、L1/L2 proof 与账户算法分别有证据，不合并安全标签 |
| PQ-APP-026 · 旧曲线 ZK verifier | P0 负向 · 隐私应用用户 | 通过 Groth16/曲线递归证明路径完成操作 | 功能可回归，但必须标注该证明依赖；不能声称整应用 PQ |
| PQ-APP-027 · UI 与 explorer 一致 | P0 不变量 · 演示用户 | 浏览发送、失败、重组、恢复和最终确认操作 | 金额、权限、gas、算法/profile 和 canonical receipt 一致 |
| PQ-APP-028 · 遗留 gas/签名尺寸假设 | P0 负向 · DApp 开发者 | 输入真实长 PQ 签名和 cold verifier 到硬编码 gas 路径 | 识别 out-of-gas/长度不支持，不能截断签名或降低验证换取兼容 |
| PQ-APP-029 · 未部署账户签名验证 | P0 正向 · DApp 与钱包 | 若支持 ERC-6492，验证真实 factory/initcode 包装的 counterfactual 签名 | 部署与 1271 权限绑定正确，错误 factory/owner/signature 不可授权；未提供该能力则明确 unsupported |
| PQ-APP-030 · ERC-4337 兼容适配 | P0 正向 · 钱包与 bundler | 若支持则将 PQ UserOperation 经真实 EntryPoint、bundler、paymaster 执行 | 按对应版本检查签名/nonce/gas；不能把普通 FrameTx 成功当 UserOperation 成功，未支持则明示 |

## AGG：EIP-8288 的真实聚合路径（20 项）

负责：`aggregation/native-EL/CL`。适用：`pq-agg`, `combined`。阶段：`D2`。

依据：`PR-12787`, `PR-12714`, `PR-12784`, `ENGINE-1028`, `CL-5858`, `PROJECT`。Gate：`G01`, `G02`, `G03`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-AGG-001 · 真实签名到精确集合 | P0 正向 · 聚合器 | 对多个新生成的真实 leanSPHINCS claim 构造 aggregate | 独立 verifier 验证指定 scheme/key/message 的精确去重集合 |
| PQ-AGG-002 · 伪造签名与错误 key | P0 负向 · 攻击者 | 修改有效签名或换成另一有效但未授权的公钥 | prover/verifier 或账户权限准确拒绝，无 accept-all 路径 |
| PQ-AGG-003 · 共享 claim 去重 | P0 正向 · builder | 多个 frame/transaction 共享一项真实 claim | dependency 集合正确去重，账户和 body 义务不丢失 |
| PQ-AGG-004 · 集合超集/子集 | P0 负向 · 攻击者 | 使用多一个、少一个或来自另一块的 claim proof | 不能满足当前块的精确 statement |
| PQ-AGG-005 · 递归合并 | P0 正向 · 聚合器 | 合并多个 child aggregates 与新 raw signatures | 结果验证精确 union；记录 recursion 形状和实际 proving |
| PQ-AGG-006 · 真实裁剪 | P0 正向 · builder | 从 aggregate 中去掉未选择交易的 claims 并重新证明 | 剩余精确集合有效，不是只改 metadata/digest |
| PQ-AGG-007 · 共享依赖误删 | P0 负向 · builder | 裁剪某交易但另一个 stripped frame 仍需该 claim | 删掉共享依赖后必须拒绝 |
| PQ-AGG-008 · 完整与 stripped 往返 | P0 正向 · 钱包和节点 | 编码、传播、重建完整/部分 stripped transaction | selected spec 的 signature hash、ID、gas、长度和执行等价；未决 ID gate 不可跳过 |
| PQ-AGG-009 · 不可 stripping 的 proof | P0 负向 · 攻击者 | strip committed、可读或非所选 protocol verifier 的 proof | 按所选组合拒绝，不能用相似 key/message 偷换 verifier 语义 |
| PQ-AGG-010 · inline 义务仍在 | P0 不变量 · 攻击者 | 给出有效 stripped aggregate，同时破坏另一个 inline proof | 整交易/块仍无效，聚合关系成功不等于授权成功 |
| PQ-AGG-011 · 无 stripped 的块 | P0 正向 · builder | 构造完整 inline proofs 的块 | 依 selected spec 处理空 dependency proof，不要求无用证明或接受垃圾 proof |
| PQ-AGG-012 · 保留 scheme 与未知版本 | P0 负向 · 节点 | 输入未启用 scheme、XMSS 或错误 proof protocol | 拒绝或明确 unsupported；不能把 CL XMSS 混入 SPHINCS-only EL 集合 |
| PQ-AGG-013 · proof 资源边界 | P0 负向 · 恶意 peer | 输入长度 N-1/N/N+1、截断、前缀垃圾和超额 claims | 在规定成本边界拒绝，不先分配无限内存或做昂贵验证 |
| PQ-AGG-014 · builder 到 importer | P0 正向 · 区块构建者 | 真实证明进入 block commitments 与 payload，并由另一 EL import | 同一 bytes/claims 产生相同 tx/receipt/state roots 和 header hash |
| PQ-AGG-015 · Engine 到 CL 历史 | P0 正向 · CL 运维 | 经 selected get/newPayload 与 body/history API 往返 proof | proof 与承诺不丢失，CL/EL 在返回 VALID 前完成所需验证 |
| PQ-AGG-016 · 承诺和 proof 不一致 | P0 负向 · 攻击者 | 分别修改依赖 hash、proof hash、proof bytes 或 body | 目标检查拒绝，且拒绝先后按选定 fixtures 验证 |
| PQ-AGG-017 · 证明缺失与后端故障 | P0 负向 · 节点运维 | 移除 required aggregate 或中断 verifier | 不得返回未经验证的 VALID；本地 unavailable 不伪装成已证明 consensus INVALID |
| PQ-AGG-018 · prover 无法及时完成 | P0 故障/恢复 · builder | 耗尽 prover 队列并试用完整 inline 交易 | 只在规则允许且原始 witnesses 可用时使用 inline 路径；不能生成缺 proof 的成功块 |
| PQ-AGG-019 · 聚合真实收益 | P1 测量 · 性能测试者 | 比较同一真实工作负载的 inline 与 aggregated 网络路径 | 分别报告带宽、proof size、proving/verify 时间与费用；不把字节减少当 gas 自动减少 |
| PQ-AGG-020 · 聚合后的重组 | P0 故障/恢复 · 节点和用户 | 重组剔除/重选交易，再重建 exact dependency proof | 共享 claims、pool、proof commitments、费用和 canonical receipts 一致更新 |

## NET：P2P、同步与 proof availability（17 项）

负责：`EL-P2P/CL/engine`。适用：`pq-agg`, `pq-cl`, `pq-dc`, `pq-da`, `combined`。阶段：`D2`。

依据：`PR-12784`, `EIP-8512`, `ENGINE-1028`, `CL-5858`, `EIP-8530`, `PROJECT`。Gate：`G01`, `G02`, `G08`, `G09`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-NET-001 · 两实现交易传播 | P0 正向 · 钱包和 peer | 完整 PQ 交易跨独立 EL 传播并最终入块 | hash/bytes/signature/claim 与目标 profile 一致，不能只看 announce |
| PQ-NET-002 · aggregate-only 传播 | P0 正向 · mempool 节点 | 按 selected 8437 传播 aggregate 及成员交易 | 接收方实际验证 statement 后才接纳；需求 proof 可获得 |
| PQ-NET-003 · 错误成员或丢失 witness | P0 负向 · 恶意 peer | 发送不匹配的成员列表、未知交易或缺失原始 proof | 不被错误计为已验证/可重建交易，保留明确 fetch/拒绝状态 |
| PQ-NET-004 · 跨网络重放与降级 | P0 负向 · 恶意 peer | 伪造 fork ID、protocol version 或用旧 wire 回退 | 在握手/解码边界拒绝，不隐式协商到不安全算法 |
| PQ-NET-005 · 重复与洪泛 | P0 负向 · 恶意 peer | 反复 announce 相同 tx/proof 并提交无效大消息 | 去重、限流和有界队列生效；合法用户保有可测服务能力 |
| PQ-NET-006 · 晚加入节点 | P0 正向 · 节点用户 | 在含 PQ 聚合交易的历史后加入并 full sync | 实际验证历史 proof/状态到相同 finalized chain，而非信任远端高度 |
| PQ-NET-007 · archive 数据往返 | P0 正向 · 归档服务 | 跨实现请求完整/stripped block、proof、receipt 和 raw tx | 返回对象与承诺和语义一致，不能把不可重建对象称为完整交易 |
| PQ-NET-008 · 过早 proof 剪枝 | P0 负向 · 归档与 CL | 在 selected retention/weak-subjectivity 窗口内删除 proof | 仍能服务所需验证；缺失必须阻止相关同步/发布声称 |
| PQ-NET-009 · EL/CL 重启和落后 | P0 故障/恢复 · 节点运维 | 分别重启 EL、CL 和同时落后再追赶 | 配置、validated markers、finality 和 proofs 恢复，无静默重新信任 |
| PQ-NET-010 · 短重组与 pool 预留 | P0 故障/恢复 · 节点运维 | 强制孤块交易出块后回滚并重新传播 | 原始字节重入池/块，nonce 和 payer reservation 原子回滚 |
| PQ-NET-011 · finalized rewind | P0 负向 · 恶意上游或故障 CL | 提交与已 finalized 历史冲突的 fork choice | EL/CL 按既定边界拒绝，状态不能后退 |
| PQ-NET-012 · header/body/requests/BAL 绑定 | P0 不变量 · 互操作测试者 | 比较跨实现建块、导入和同步结果 | 所有根、slot、requests、BAL 与 selected fork 编码一致 |
| PQ-NET-013 · proof 异步到达 | P0 负向 · 网络运维 | 先送 header/body，延迟 proof，再反转次序 | 只有验证与 availability 条件满足才进入正确状态，不能先当 finalized |
| PQ-NET-014 · 丢包/延迟下的预算 | P1 测量 · 网络运维 | 对真实签名和证明施加限制带宽/延迟/抖动 | 报告传播、重传、peer 成本和 finality lag，不以 localhost 数字代替网络结果 |
| PQ-NET-015 · 按区块请求 dependency proof | P0 正向 · 同步节点 | 按选定 8512 发 GetDependencyProofs，打乱本地任务完成顺序 | 按 request ID 与请求位置匹配；截短回复只覆盖前缀，剩余项为未服务 |
| PQ-NET-016 · 空 proof 与不可用 | P0 负向 · 同步节点 | 比较真正无依赖块的空 proof 和有依赖块的空回复 | 依据 header commitment 区分；不可用应请求另一 peer，不误判为已验证或恶意 proof |
| PQ-NET-017 · proof 回复边界 | P0 负向 · 恶意 peer | 给出过多元素、错 hash、超过单 proof 上限与不同批次大小 | 按选定上限与 wire 检查拒绝；soft response limit 不混同为单 proof 共识限制 |

## REG：验证者与 builder PQ 预注册（12 项）

负责：`EL-requests/CL/key-tools`。适用：`pq-cl`, `pq-dc`, `combined`。阶段：`D3`。

依据：`EIP-8483`, `EIP-8450`, `EIP-8205`, `EIP-7685`, `PQ-beacon-chain`, `PROJECT`。Gate：`G05`, `G06`, `G09`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-REG-001 · validator 材料登记 | P0 正向 · 质押用户 | 按选定 8483 路径提交真实 PoP 与 PQ/VRF 材料 | EL 队列、请求承诺、CL owner 授权和注册记录逐层一致 |
| PQ-REG-002 · builder 材料登记 | P0 正向 · builder 运维 | 提交 builder 专用格式并消费 requests | builder authority、PoP、记录与 validator 格式不混用 |
| PQ-REG-003 · 错误 PoP 与 chain | P0 负向 · 攻击者 | 修改公钥、PoP、BLS identity 或 chain binding | 在规定层拒绝；外围有效也不能注册攻击者材料 |
| PQ-REG-004 · withdrawal owner 不符 | P0 负向 · 攻击者 | 用非 withdrawal-authority 地址或未完成必要 credential 转换的 0x00 凭证路径提交登记 | 按 CL 授权规则忽略/拒绝，不把 EL 入队成功当注册成功 |
| PQ-REG-005 · 替换登记 | P0 正向 · 质押用户 | 在允许时由有权地址替换已登记材料 | 激活读取所选 transition 确定的最后有效记录 |
| PQ-REG-006 · 注册不等于激活 | P0 不变量 · 用户和 explorer | 在 preregistration fork 后查看仍在 BLS 的 duty | 准确显示已登记未激活，不能声称已切换 XMSS |
| PQ-REG-007 · 长度、请求类型与格式 | P0 负向 · EL 运维 | 输入短/长记录、未知 tag、空项和错序 requests | 按 fork-specific registry 严格处理，不扩大 MaxType 接受未知类型 |
| PQ-REG-008 · 队列费用与容量 | P1 测量 · 运维 | 覆盖预激活积压、费用查询、饱和和 dequeue 上限 | 按 selected bytecode/system-call 成本、容量与费用精确匹配 |
| PQ-REG-009 · 未部署/错误部署 | P0 负向 · 节点运维 | 在错误地址、空 code 或错误 bytecode 上执行注册流程 | 失败可观察；普通调用成功不能被计为 PoP 或注册完成 |
| PQ-REG-010 · 注册请求重组 | P0 故障/恢复 · 质押用户 | 让登记和替换请求所在块被重组移出再重新处理 | EL 队列、CL registry 与 authority 一起回滚并重放 |
| PQ-REG-011 · fork 时未登记者 | P0 正向 · 质押池 | 在 8530 selected transition 中混合注册/未注册 validator/builder | 退出、withdrawable delay、missed duties 与安全 stake 按该版本计算 |
| PQ-REG-012 · 竞争 registry 方案隔离 | P0 不变量 · 协议开发者 | 同时选择 8450 和 8483，或将 genesis-only 网络当迁移测试 | 启动/资格声明被阻止，不能混用注册证据 |

## CL：PQ Gasper 与实际 CL duties（20 项）

负责：`CL/validator/prover`。适用：`pq-cl`, `combined`。阶段：`D3`。

依据：`EIP-8530`, `EIP-8292`, `PQ-beacon-chain`, `PQ-validator`, `PQ-builder`, `PQ-p2p-interface`, `PQ-fork-choice`, `PQ-fork`, `PROJECT`。Gate：`G05`, `G06`, `G09`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-CL-001 · PQ 创世启动 | P0 正向 · 验证者运维 | 用选定 genesis PQ keys/VRF roots 启动独立 CL 实现 | 实际 proposer 和 attester 使用 leanXMSS，非旧 BLS duty |
| PQ-CL-002 · 从 BLS fork 升级 | P0 正向 · 验证者运维 | 执行非 genesis-only 的真实 PQ transition | state、keys、duties、历史与错误处理对齐 selected fork fixtures |
| PQ-CL-003 · 全部 duty 清单 | P0 不变量 · CL 审查者 | 枚举 proposal、attestation、RANDAO、exit、slashing、builder/PTC/其他启用 duty | 每个签名/无签名操作均有规范映射，不保留未声明的 BLS 验证路径 |
| PQ-CL-004 · 错误 key/domain/duty | P0 负向 · 恶意 validator | 跨 validator、slot、epoch、fork 或 message type 重放签名 | 真实 verifier 拒绝，不能仅比较签名非空 |
| PQ-CL-005 · 指定 leaf 绑定 | P0 负向 · 聚合器与审查者 | 用正确 key/message 但错误 scheduled leaf 构造 aggregate | 只有电路实际绑定该约束或规范明确更改义务才可验收；metadata 标签不足 |
| PQ-CL-006 · leaf 32/64 位边界 | P0 负向 · CL 开发者 | 覆盖 leaf 最大值、保留范围、转换和溢出 | 无截断、别名或跨 duty 复用；按选定库和 spec 范围拒绝 |
| PQ-CL-007 · VRF/RANDAO | P0 正向 · proposer | 使用注册 root 的有效 secret/branch 并改动 slot/root 做对照 | 正确 reveal 被接纳，错误 branch/slot/root 被拒绝 |
| PQ-CL-008 · aggregation committee | P0 正向 · aggregator | 验证 committee assignment、参与者与 quorum/stake | 只用真实授权成员；重复 pubkey/index 不重复计权 |
| PQ-CL-009 · 委员会阶段轮转 | P1 测量 · 测试运维 | 按 manifest 的 X_COMMITTEE_COUNTS 跑满所有启用阶段 | 实际 committee sizes 与 proving/merge 数据对应；临时变量不宣传成主网常量 |
| PQ-CL-010 · 真实 attestation STARK | P0 正向 · aggregator | 由不同 CL 出真实 attestations、aggregate 与递归 merge | 另一个实现验证相同 public inputs，原始签名 batch 不冒充 succinct proof |
| PQ-CL-011 · 少票/多票/重放证明 | P0 负向 · 恶意 aggregator | 修改 signer set、权重、root、epoch 或使用旧 proof | 不可达到不真实的 quorum，slashing proof 也要匹配其义务 |
| PQ-CL-012 · 证明超时与单 aggregate 路径 | P0 故障/恢复 · proposer | 延迟 merge 并执行规范允许的有限 fallback | 仅依 selected 8530 规则建有效块；不能凭空补票或绕过验证 |
| PQ-CL-013 · 已知 aggregator 被攻击 | P0 负向 · 网络运维 | 隔离、延迟或压垮部分 aggregator | 安全性不被伪造证明突破，记录丢失投票和 finality/liveness 退化 |
| PQ-CL-014 · 恶意 proposal 与 bid | P0 负向 · builder/proposer | 改变交易、payload root、bid、envelope 或相关签名 | 真实 selected PQ duty 验证拒绝，不能沿用未升级 BLS 检查 |
| PQ-CL-015 · CL/sidecar 故障 | P0 故障/恢复 · 节点运维 | 分别杀死 prover、sidecar、VC 与 CL 后恢复 | 按状态机恢复且不复用 leaf，不在无证明时继续声称完整验证 |
| PQ-CL-016 · deposit/topup/withdrawal/exit | P0 正向 · 质押用户 | 验证新/旧 request、pending deposit、topup 与退出提款 | key 编码和 migration 规则正确，不能误归入另一 validator |
| PQ-CL-017 · 分叉前后的 slashing | P0 负向 · 协议测试者 | 分别提交 pre-fork 与 post-fork offense evidence | 按该 profile 的明确规则接纳/拒绝，不能把 DC 与 8530 的旧证据处理混用 |
| PQ-CL-018 · 被移除的 light client | P0 不变量 · 桥和轻客户端用户 | 跨 PQ fork 继续使用旧 sync-committee 协议 | 不再适用时明确失效；替代证明必须独立验证其安全假设 |
| PQ-CL-019 · 重组、追赶和恢复 | P0 故障/恢复 · CL 用户 | 在 PQ duties 下强制短重组与分区后重新同步 | honest 节点重获一致状态/最终性，无 false finality 或 leaf rollback |
| PQ-CL-020 · 实际规模与硬件 | P1 测量 · 质押池 | 在声明规模、独立 keys 和给定硬件跑 sustained PQ duties | 记录真实 active validators、权重、证明时间、带宽和 finality；不能只改规模 flag |

## DC：PQ Decoupled Consensus（18 项）

负责：`CL/DC-research/validator`。适用：`pq-dc`, `combined`。阶段：`D4`。

依据：`PR-12566`, `DC-beacon-chain`, `DC-fork-choice`, `DC-validator`, `DC-p2p-interface`, `PROJECT`。Gate：`G06`, `G07`, `G09`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-DC-001 · 完整 PQ DC 组合入口 | P0 不变量 · 协议开发者 | 检查 available chain 与 finality 两路径的签名、proof 和参数映射 | 缺完整组合时 blocked_by_spec；普通 BLS DC 不计 PQ DC 通过 |
| PQ-DC-002 · 分离 head 与 finality votes | P0 正向 · validator | 按两个独立 duty/schedule 产生并传播真实 PQ 消息 | 消息与域不互认；只有对应路径的处理器消费 |
| PQ-DC-003 · 有票不等于已入块 | P0 正向 · finality 节点 | 接收 finality attestation，先不入块再实际包含 | 仅按 selected state transition 在 accepted block inclusion 时更新链状态 |
| PQ-DC-004 · confirmed 与 finalized | P0 不变量 · 钱包用户 | 观察 available confirmed tip 和最终性记录 | 展示不同状态与假设，不能把快确认当经济最终性 |
| PQ-DC-005 · 旧 head votes 过期 | P0 负向 · 恶意 peer | 扣留 votes 超过 selected recent-vote/cutoff 再发布 | 不能将过期权重用于新的有效 head/confirmation |
| PQ-DC-006 · cutoff 与 tick 顺序 | P0 负向 · 网络测试者 | 在 receipt cutoff 前后边界发送相同消息 | 参考实现与被测节点对 timely/late 判定一致 |
| PQ-DC-007 · view merge | P0 正向 · proposer | 在两个不同网络视图间携带指定 proposer votes | 选 parent/voting head 遵守合并规则和 frame |
| PQ-DC-008 · fast/slow locks | P0 正向 · validator | 构造满足/不满足门槛的 votes 并推进时间 | 创建、到期、解锁与 veto 按固定参数，不用自定数值 |
| PQ-DC-009 · equivocation 与重复权重 | P0 负向 · 恶意 validator | 同 slot 发冲突 head votes，重复身份或 proof | 按 selected rules 处理冲突，不重复计权或误 slash honest signer |
| PQ-DC-010 · finality quorum | P0 正向 · validator 集合 | 分别达到、不足或越过 selected target/timeout quorum | logical height、justification 和 finalization 只在对应条件更新 |
| PQ-DC-011 · frame contest 与 viable tree | P0 负向 · 协议测试者 | 构造竞争 justification/frontier 的两分支 | fork choice root、minimum height、viable heads 和 finality compatibility 与 fixtures 一致 |
| PQ-DC-012 · 不存在合法 voting source | P0 负向 · validator | 让 available chain 暂无符合 fast-lock/frame 条件的 source | 不擅自产生 finality attestation |
| PQ-DC-013 · 带锁重启 | P0 故障/恢复 · 节点运维 | 重启后恢复 finality、signing records、locks 与 confirmation | 不延长 lock deadline；遵守 awake waiting period 再恢复 duty |
| PQ-DC-014 · 锁到期不解最终性约束 | P0 负向 · validator | 使 available-chain lock 到期后尝试冲突 finality 签名 | 仍遵守持久化的 finality signing restriction |
| PQ-DC-015 · 分区与恢复 | P0 故障/恢复 · 网络运维 | 按声明的同步/异步、awake、honest stake 假设施加故障 | 在适用假设内检验 safety/liveness；超出假设报告退化而非编造保证 |
| PQ-DC-016 · DC 下的 slashing 与迁移 | P0 不变量 · 质押用户 | 执行旧 FFG/新 DC evidence 和 fork transition | 规范未定部分保持阻塞，不能照搬另一 PQ Gasper 版本 |
| PQ-DC-017 · 聚合离开 critical path | P1 测量 · 性能测试者 | 延迟 finality proof 与 head vote proof 并测量两路径 | 验证真正解耦效果、资源与最终性，不能把研究目标当固定四倍性能承诺 |
| PQ-DC-018 · PQ DC 用户闭环 | P0 正向 · DApp 用户 | PQ 签名、8288、PQ DA、合约执行后在 DC 网达最终性 | 每层实际被触发且 hashes/claims/receipts/状态一致；缺层则该组合不通过 |

## DA：PQ 数据可用性与 rollup 数据（16 项）

负责：`DA/CL/rollup/EL`。适用：`pq-da`, `combined`。阶段：`D5`。

依据：`PR-12604`, `PR-12720`, `PR-12787`, `PROJECT`。Gate：`G01`, `G02`, `G08`, `G09`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-DA-001 · 真实 PQ blob 发布 | P0 正向 · rollup sequencer | 经 selected frame/blob 事务发布实际数据 | 事务、blob ID、commitment、编码证明和费用路径都符合同一 profile |
| PQ-DA-002 · 篡改数据与 commitment | P0 负向 · 恶意 builder | 分别修改 blob、cell/column、Merkle branch 或编码证明 | 真实验证器拒绝，不能只比较本地 digest |
| PQ-DA-003 · 采样与 custody | P0 正向 · 采样节点 | 实际请求和验证 selected custody/sampling 所需列 | 记录真实 samples、来源与阈值，不用 commitment 存在代替 availability |
| PQ-DA-004 · 编码正确性 | P0 负向 · 恶意编码者 | 提交与承诺一致但违反编码 relation 的数据 | LeanDA/选定编码证明拒绝，Merkle membership 本身不能使其通过 |
| PQ-DA-005 · 数据重建 | P0 正向 · rollup 用户 | 从规定的可用列重建并比对原始完整 blob | 逐字节一致；少于要求时明确 unavailable |
| PQ-DA-006 · 数据扣留 | P0 负向 · 恶意 proposer | 仅广播 headers/proofs，扣留必要数据 | 按 selected availability 规则阻止错误确认/导入/可用性声明 |
| PQ-DA-007 · 变长 blob 分支 | P0 正向 · rollup 开发者 | 仅在选定 8521 组合中测允许大小及 byte-based 计费 | 最小/最大/边界长度与 gas 明确；未选时不自动扩展固定 blob |
| PQ-DA-008 · 旧 KZG 混入 | P0 负向 · 网络测试者 | 把旧 KZG blob/versioned hash/sidecar 送入 PQ DA profile | 不混解码；仍保留 KZG 的混合 profile 公开其经典依赖 |
| PQ-DA-009 · DA proof 与 8288 绑定 | P0 正向 · builder | 按 selected mapping 将 DA 义务放入正确 proof/claim/commitment | 不能用 EL leanSPHINCS aggregate 替代独立 DA relation |
| PQ-DA-010 · 跨 block/chain 重放 | P0 负向 · 恶意 peer | 将另一块或网络的完整 DA artifact 重放 | commitments、domain 和相应 block/body 绑定阻止接受 |
| PQ-DA-011 · blob 重组与重新发布 | P0 故障/恢复 · rollup 用户 | 孤块 blob 消失，再在合法分支发布同一工作负载 | blob 索引、费用、可用性与消费方最终性同步回滚/恢复 |
| PQ-DA-012 · archive/retention 同步 | P0 故障/恢复 · 晚加入节点 | 在保留期内同步旧数据与证明，再测过期策略 | 窗口内可验证；窗口外能力和信任要求明确，不能默许缺证明 |
| PQ-DA-013 · 本地 Merkle 模块误用 | P0 负向 · 审查者 | 只调用现有 pqblob/placeholder wrapper 就请求官方 DA 通过 | 验收器拒绝；缺编码、网络或采样路径必须显示缺失 |
| PQ-DA-014 · DA 带宽与验证成本 | P1 测量 · 性能测试者 | 测真实 blob、columns、proof、重传与验证工作 | 包含所有网络和证明开销，不用 hash-only benchmark 代替 |
| PQ-DA-015 · rollup 消费最终数据 | P0 正向 · L2 用户 | 由独立 consumer 从 PQ DA 重建并处理 batch | L2 输入与实际 L1 最终数据一致；L2 SNARK/bridge 依赖另列 |
| PQ-DA-016 · DA sidecar/prover 故障 | P0 故障/恢复 · 节点运维 | 重启服务、丢失缓存或中断编码 prover | 不伪造 availability/VALID，按固定策略恢复数据与证明 |

## OPS：故障、运维、重组与性能（18 项）

负责：`SRE/integration/security`。适用：`pq-el`, `pq-agg`, `pq-cl`, `pq-dc`, `pq-da`, `combined`。阶段：`D6`。

依据：`PROJECT`, `PR-12714`, `PR-12787`, `EIP-8530`, `PR-12566`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-OPS-001 · 强制短重组 | P0 故障/恢复 · 测试维护者 | 等两端实际看到 A 后选空 B，再在 C 重新入块 | 必须看到 orphan/rollback/reinclusion，不能重组未真正执行的空路径 |
| PQ-OPS-002 · 原始字节恢复 | P0 不变量 · 钱包和 relayer | 将当前未确认交易重组移出并重新广播 | raw/hash 不变；如规则已失效则失败，不自动换 nonce/续期/重签 |
| PQ-OPS-003 · 一次性结算 | P0 不变量 · 用户和审查者 | 比较 A、B、C 的余额、nonce、logs、keyed words 和 pool 预留 | A 效果回滚，C 只消费/收费一次，canonical receipt 指向 C |
| PQ-OPS-004 · 重组后无效 proof | P0 负向 · 攻击者 | 在重组后提交篡改 PQ proof 的块并重算外围 roots | 真实 proof 验证拒绝，canonical head/state 不改变 |
| PQ-OPS-005 · 无解释 nonce 冲突 | P0 负向 · 测试维护者 | 让另一个交易消费 nonce，然后重发原交易 | 明确失败；仅有相同交易被实际观测的 inclusion/pending race 才可解释 |
| PQ-OPS-006 · provisional receipt 误验收 | P0 负向 · 测试维护者 | 让两 peer 同时有 receipt 但 CL 未最终确定 | 不能推进依赖该稳定状态的验收或声称 finalized |
| PQ-OPS-007 · 伪 finality artifact | P0 负向 · 审查者 | 换错 bid、optimistic/stale checkpoint 或 EL-only harness scope | 独立 admission 拒绝，不能拿两端 receipt 代替 CL 最终性 |
| PQ-OPS-008 · 落后节点接入 | P0 故障/恢复 · 普通节点用户 | 停机多个 epoch 后重启、同步 proofs 与状态 | 恢复到同一 finalized chain，所有被宣称历史能力实测 |
| PQ-OPS-009 · 数据库与缓存清空 | P0 故障/恢复 · 节点运维 | 保留必要持久化数据，清 cache 后重启查询历史 | 正确恢复或明确拒绝缺失；不能依靠测试进程内缓存取得通过 |
| PQ-OPS-010 · 磁盘故障与原子写 | P0 故障/恢复 · 签名器和节点运维 | 注入磁盘满、fsync 失败、断电与部分写入 | signing history/nonce/state 无危险回退或半提交 |
| PQ-OPS-011 · 负载下退出重启 | P0 故障/恢复 · 节点运维 | 在满队列、构建中、proof import 中停止服务 | 无 goroutine/worker 泄漏，事务/预留与 proof 状态一致恢复 |
| PQ-OPS-012 · 端到端分位延迟 | P1 测量 · 性能测试者 | 记录签名、验证、pool、prove、传播、执行和 finality 时间 | p50/p95/p99 分阶段与样本量公开；不只报告均值 |
| PQ-OPS-013 · 资源与家庭节点档位 | P1 测量 · 独立运维者 | 在公开 CPU/RAM/磁盘/网络档位运行真实负载 | 记录峰值、steady state、失败率和必要 prover 专业硬件 |
| PQ-OPS-014 · 长期 soak | P1 测量 · SRE | 按项目预算运行至少 24h 真实混合负载与故障插入 | 无隐藏 skip、内存增长失控、leaf/history 或 finality 不一致 |
| PQ-OPS-015 · 规模真实性 | P1 测量 · SRE | 核对 active keys、实际 duty/aggregate 数和链上工作量 | 规模来自真实任务与证据，不能用 flag/复制同签名冒充 65536 validators |
| PQ-OPS-016 · 升级与回退演练 | P0 故障/恢复 · 发布运维 | 更换已批准 profile/release，演练数据库和网络切换 | 不跨版本复用不兼容 proofs，不回退已消费 leaf 或恢复被攻破的授权 |
| PQ-OPS-017 · 源码与二进制来源 | P0 不变量 · 发布运维 | 从固定源码重建 native/cgo/no-cgo、容器和受支持架构 | 功能差异明示，错误/缺后端不能继续报告 full PQ 能力 |
| PQ-OPS-018 · 独立重验和首败留存 | P0 不变量 · 审查者 | 下载当前 head 原始产物，重验后与首次失败对照 | case 数、源哈希和 artifacts 完整，未靠覆盖旧失败或 job 重跑替代修复 |

## SEC：算法敏捷性与安全依赖审查（16 项）

负责：`cryptography/security/contracts`。适用：`algorithm-lab`, `combined`。阶段：`D0-D6`。

依据：`PROJECT`, `EIP-7932`, `EIP-8051`, `EIP-8052`, `EIP-8355`, `EIP-7885`, `EIP-7619`, `FORMAL-MATH`。Gate：`G10`, `G11`, `G12`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-SEC-001 · 标准与历史向量 | P0 不变量 · 密码库维护者 | 用公开 KAT、独立 provider 和真实签名测所有宣称支持格式 | 每种参数/编码分别通过，不把自签自验当标准兼容 |
| PQ-SEC-002 · 跨方案误认 | P0 负向 · 攻击者 | 将 SLH-DSA、历史 SPHINCS、leanSPHINCS、XMSS 或 lattice 字节交叉输入 | scheme/参数/长度/语义严格区分，CL claim 不能混入 EL 聚合 |
| PQ-SEC-003 · ML-DSA 两种变体 | P0 负向 · 密码库维护者 | 分别验证标准与 EVM-optimized 8051/8355 选择 | SHAKE/Keccak、参数与 expanded-key 布局按各自 profile；非 FIPS 变体不得宣称 FIPS 兼容 |
| PQ-SEC-004 · Falcon/FN-DSA 编码 | P0 负向 · 密码库维护者 | 比较历史 Falcon、padded/detached 与选定 FN-DSA provider | 准确分型，不能按 enum 或签名尺寸猜测兼容 |
| PQ-SEC-005 · NTT/InvNTT 与算术 | P0 正向 · 合约开发者 | 按固定 7885/其他选定算法向量验证变换与边界 | 数学结果、参数和 gas 一致；算术正确不等于完整签名安全 |
| PQ-SEC-006 · 地址和 algorithm ID 冲突 | P0 负向 · 协议开发者 | 合并冲突 registry/precompile drafts | profile 启动前失败；不得以 map 覆盖方式静默选择方案 |
| PQ-SEC-007 · 合约级算法换代 | P0 正向 · 钱包用户 | 使用已授权升级/换钥规则从方案 A 切换到 B | 余额、权限与 replay domains 保持；新的 policy 先受验证再生效 |
| PQ-SEC-008 · 被禁算法无降级 | P0 负向 · 攻击者 | 将被标为不再信任的算法包装成旧版本或 classic fallback | 按声明的账户/实验 policy 拒绝；不私改全网共识开关 |
| PQ-SEC-009 · 共识算法升级边界 | P0 不变量 · 协议团队 | 请求在未批准的新电路/参数上继续同链出块 | 必须走明确 fork/restart 与互验流程，不能用热切换函数绕过规范选择 |
| PQ-SEC-010 · 混合策略 OR/AND | P0 负向 · 安全审查者 | 对明确选定的 hybrid verifier 丢弃一半签名，或让两部分签不同消息 | 按同一消息与 key policy 检验；双算法声明不能由易被绕过的 OR 获得 |
| PQ-SEC-011 · prover 验证器共因 | P0 不变量 · 密码学审查者 | 盘点电路、hash、Fiat-Shamir、编译器与 verifier 共用依赖 | 给出真实依赖图和审计范围，不能将不同算法名字当独立失效域 |
| PQ-SEC-012 · 应用与控制面 ECC | P0 不变量 · 安全审查者 | 审查管理员、guardian、oracle、bridge、ZK、TLS/cert 与软件更新签名 | 保留的非 PQ 信任边全部披露，不能被账户 PQ 标签掩盖 |
| PQ-SEC-013 · TLS KEM 与认证分开 | P0 不变量 · 基础设施运维 | 检查 PQ/hybrid key exchange、证书认证和 RPC/remote signer 控制 | KEM 改善保密不自动证明 PQ 身份认证；公链数据不因此加密 |
| PQ-SEC-014 · DoS 与有界工作 | P1 测量 · 安全测试者 | 用巨型 keys/proofs、坏编码和重复 claims 压测 | 先执行适当结构/预算检查，合法流量与 crypto work 量可量化 |
| PQ-SEC-015 · 实现安全与审计证据 | P0 不变量 · 外部审计者 | 检查 C/Rust/Go/FFI、RNG、secret handling、constant-time 范围和依赖 | 审计/形式化覆盖范围与未覆盖项公开，函数绿灯不能代替密码学审计 |
| PQ-SEC-016 · 研究更新应急演练 | P0 不变量 · 项目维护者 | 输入新的密码分析警报并执行盘点、复现、隔离和新 profile 评估 | 给出可测影响与迁移证据，不因渐近结果宣称现行算法全破或任意改协议 |

## SHOW：公开用户演示闭环（8 项）

负责：`wallet/product/integration/security`。适用：`combined`。阶段：`D6`。

依据：`PROJECT`, `PR-12714`, `PR-12787`, `EIP-8530`, `PR-12566`, `PR-12604`。Gate：`G01`, `G02`, `G03`, `G04`, `G05`, `G06`, `G07`, `G08`, `G09`, `G10`, `G11`。

| ID | 类别/角色 | 用户动作或故障 | 必须观测到的结果 |
| --- | --- | --- | --- |
| PQ-SHOW-001 · 从零开始使用 PQ ETH | P0 正向 · 普通用户 | 新建 PQ 账户、领取测试资产、转账并由 explorer 核对 | 用户动作触发真实 PQ 验证；最终确认和费用可独立核验 |
| PQ-SHOW-002 · 原址迁移后守住资产 | P0 正向 · 现有用户 | 迁移现有账户，再演示旧 key 攻击失败和 PQ key 正常支付 | 资产/权限保留，旧控制路径失效；明确是测试能力演练 |
| PQ-SHOW-003 · 日常 DApp 套件 | P0 正向 · DApp 用户 | 依次完成 token/NFT、DEX、vault、治理与 PQ 多签 | 所有业务结果和内部签名/管理员依赖可见，不能只演示空 calldata |
| PQ-SHOW-004 · 赞助与低门槛体验 | P0 正向 · 新用户 | 无 ETH 账户通过受限 sponsor 完成业务并查询实际费用 | gas payer、额度、失败状态和用户授权清晰，赞助不绕过 PQ 控制 |
| PQ-SHOW-005 · 同一批交易聚合展示 | P0 正向 · 公众观察者 | 比较相同交易集合 inline 与 8288 聚合的实际网络证据 | 真实 proof 与 exact claims 可下载重验；分别显示带宽收益和费用 |
| PQ-SHOW-006 · 可解释的故障演示 | P0 故障/恢复 · 公众观察者 | 强制短重组、prover 失联或节点重启，再恢复操作 | 回滚、重新入块、一次性收费和最终性状态可见，不靠换签名掩盖失败 |
| PQ-SHOW-007 · PQ DC 与 PQ DA 完整闭环 | P0 正向 · 公众观察者 | 在已选 PQ DC+DA 组合网络执行合约和 blob 操作 | 可追溯 EL proof、DA availability、两类 PQ duties 和真实 finalized 结果，缺规范则不展示为完成 |
| PQ-SHOW-008 · 公开发布与安全声明 | P0 不变量 · 运营和外部审查者 | 发布可复现 manifest、测试列表、证据、审计范围和阻塞项 | 公众可分清已通过、未运行、未定与经典依赖；不宣称数学证明了整链绝对安全 |
