# leanPCS 对独立 PQC/8288 网络的可行性与实施门槛

检查日期：2026-12-08。本文是源码比对和后续计划，**不是 leanPCS 已实现或已验收的声明**。

## 结论与目标边界

我们有能力在自己的独立 genesis 网络上实现“8141 PROOF/HASCLAIM → PIOP → PCS statement → wrapper 聚合服务 → 区块证明 → 冷节点验证”的实验路径。现有 8288 实现提供了大量传输、执行和恢复基础，但当前证明后端只聚合 leanSPHINCS 签名，不能据此声称已经支持 leanPCS 或隐私应用。

原有 native CL producer、PQ IL/external builder、EL 原生登记/PoP/exit、固定 VRF root 的窗口和恢复历史、调度和 Dora 验收继续保留。按用户要求，先关闭实现缺口，再启动自己的完整新 devnet；本地整网验收和最终提交 CI 都通过后才提交正式 PR。本文不把上游尚未定稿的部分记为已完成，也不通过删测试、修改冻结根值或替换旧 profile 推进工作。

用户转述中“June mainnet”属于提议中的目标。本文没有找到证明该日期已经获得客户端团队共同确认的主网排期，不能把它作为我们的交付承诺。我们能负责客户端和独立 devnet 的实现；以太坊主网排期及密码学安全结论需要上游共同完成。

## 固定的上游依据

| 来源 | 检查的 revision / 链接 | 状态 |
| --- | --- | --- |
| 发布版 EIP-8288 | [7188434f](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md) | Draft；现有 profile 的依据，0x11 仍保留且无效 |
| leanPCS main | [38432076](https://github.com/leanEthereum/leanPCS/tree/38432076ad4b8154f427f4e0eb851e8f799d8dc3) | 有 PCS/membership/recursion 原型和形式化项目 |
| leanPCS proof-frame 适配 | [PR15](https://github.com/leanEthereum/leanPCS/pull/15)，head `bd670a9116cd592416e7727ed004498fb8fa53e8` | 检查时仍 Open，不能当成已采纳规范 |
| leanPCS 最新提议文本 | [固定 head 的 leanPCS draft](https://github.com/leanEthereum/leanPCS/blob/bd670a9116cd592416e7727ed004498fb8fa53e8/eip-draft_leanPCS.md) | 新 GF(2^128)/双 OOD/PROOF 组合；PCS v1、地址、VK 和 gas 仍未完全确定 |
| 字段乘法 | [同一 head 的 MULFIELD draft](https://github.com/leanEthereum/leanPCS/blob/bd670a9116cd592416e7727ed004498fb8fa53e8/eip-draft-mulfield.md) | 提议 0x1f；必须单独启用并覆盖 pure context |
| 原型实际 PCS 格式 | [PCS_CLAIM.md](https://github.com/leanEthereum/leanPCS/blob/38432076ad4b8154f427f4e0eb851e8f799d8dc3/docs/PCS_CLAIM.md) | GF(2^192)、单 OOD、旧声明帧路径，与最新提议不等价 |
| 形式化边界 | [formal/README.md](https://github.com/leanEthereum/leanPCS/blob/38432076ad4b8154f427f4e0eb851e8f799d8dc3/formal/README.md) | 列出模型、已证明/已运行检查及未覆盖项；不是所有新组合的端到端保证 |

本次来源身份和内容摘要见 `leanpcs-source-pins-20261208.json`。本地 `refs/` 保持只读。下列计划采用 PR15 作为研究方向；若上游变化，必须新增显式版本或更新尚未激活的研究配置，不得改变已使用网络的共识身份。

## 与我们现有代码的逐项比对

| 功能 | 现状与可复用部分 | leanPCS 仍需完成 |
| --- | --- | --- |
| PROOF/HASCLAIM、签名 hash | `pkg/core/vm/proof12714.go`、claim store、TXPARAM 及现有负例 | 新协议 verifier 的 key/message/transcript/statement 绑定；不能把调用 PIOP 成功当成 PCS 已证明 |
| 纯执行 | 已有状态隔离、opcode 白名单、空/委托代码拒绝、BAL 记录 | 精确剩余 gas 执行 PIOP、固定输出比较、禁止协议 verifier/预编译作为 PIOP、MULFIELD 许可及边界 |
| mode5/wrapper | 显式 draft profile、完整/裁剪传播、proof gas、依赖覆盖和保留材料 | 从 PCS PROOF 提取 statement；按新 scheme-tagged 规则计算**所有列表**的 digest；新 verifier key |
| 原生聚合后端 | `pkg/research/dependency8288/src/lib.rs::sdk_claims` 当前只构造 leanSPHINCS claims；`verify_header` 也绑定该关系 | 真正的 PCS opening verifier、statement circuit、递归聚合及独立负例；不能仅把 claim hash 交给签名 circuit |
| 聚合服务/调度 | 独立服务、身份协商、限流取消、日志、持久保留及冷验证已具备组件覆盖 | 新 profile 身份、PCS witness 接口和材料保留、不同依赖种类的公平轮转及 PCS 负载实测 |
| mempool/区块 | 真实 wrapper 入池、区块承诺、Engine 传递与观察节点重放 | 按 PR15 在 acceptance 的正确阶段验证；限制先于 hash/crypto；漏证/错证必须使区块失败，错误 wrapper 不污染交易永久无效缓存 |
| CL 与钱包 | native XMSS/独立 fence、真实签名 duty 已有组件实现；IL/builder 仍在补齐 | CL 后量子签名与 EL PCS 聚合分层保留；证明授权钱包/隐私应用及恢复界面单独实现 |
| 展示 | 现有 Dora 可显示已有私有聚合 | 独立显示 PCS statements/claims、PIOP 地址、VK/profile、聚合覆盖/验证状态；不能把待验证与已验证混为一类 |

本次代码检查没有发现 MULFIELD、LEANPCS_VERIFIER 或 PCS statement 后端。旧 profile 中 `LeanSTARKScheme8288=0x11` 的拒绝测试继续有效；PR15 也不允许用户通过普通 dependency frame 直接注入任意 leanSTARK。新 PCS statement 应来自规定的 PCS PROOF 路径。

## 上游仍存在的实质缺口

1. **规范与原型不同。** main 的 GF(2^192)/单 OOD 原型不能包装后就标为最新 GF(2^128)/双 OOD 规范实现；最新 PCS v1 的 ZK-WHIR、支持的变量范围等仍待明确。两者的向量、参数、证明、VK 和 profile 必须区分。
2. **ZK 不能由聚合自动获得。** 当前原型的实际 PCS 不是零知识 PCS。形式化文件把部分 ZK 结论置于 `PcsZeroKnowledge` 假设下，并明确说明 deployed PCS 不是该实例。必须落实 witness masking、OOD/开点泄漏检查及多次使用策略。
3. **FV 已有成果，但未覆盖全部新组合。** 原型有 soundness/completeness/合约模型的证明和差分测试，也列出了模型差异、已运行而非内核证明的检查、Rust prover 可信边界及未覆盖项。迁移到新字段、双 OOD、PROOF adapter 和新递归 VK 后需重新建立对应关系。
4. **性能数字不可直接移植。** 草案 benchmark 来自旧设计；新 gas/limits 标为 provisional。我们需要测自己的 CPU、内存、proof bytes、队列延迟、全节点验证和低配软件乘法路径，再设私有网络参数。

## 实施顺序与验收条件

### P0：保持现有 8288/PQC 网络实现的完整性

完成当前 CL schema/PTC/producer、native IL、external builder、EL 原生登记/PoP/exit 和恢复历史。保持历史根值、BLS/PQ2404、SDK19 及现有私有签名聚合不变。leanPCS 使用独立的 genesis/profile/协议身份；新 VK 或 digest 不能被旧 worker/cache 接受。

### P1：先固定字节规则和 EVM 适配

- 实现并独立校验 MULFIELD：官方草案向量、零/单位元、约简、扩域乘法、输入高位忽略、输出高位为零、栈/gas/fork/pure-context 边界。
- 实现 PCS PROOF parser 与 LEANPCS_VERIFIER：最短长度、key 绑定、精确 PIOP 输入、固定长度输出、错误 statement、空/委托/可变代码、预编译/协议 verifier 限制及 BAL。
- 以独立参考执行结果进行差分；不得仅通过本地 encoder/decoder 相互 round-trip 作为正确性证据。
- 保留零 message 的交易签名绑定和显式 message 的应用域/action/nonce 防重放测试。仅有 echo PIOP claim 不代表授权。

### P2：真实 PCS 和递归证明后端

- 明确选择可用原型的**独立旧格式研究 profile**或完成新格式 backend；任何旧格式结果必须如实标识，不能算作最新方案通过。
- 固定字段、双 OOD、Fiat–Shamir、claim/statement 编码、支持范围、PCS_VK_HASH 及新的 AGGREGATED_VK。实现 claims/openings → statement proof → recursive aggregate。
- 真实正例与篡改 commitment/OOD/point/value/version/顺序/transcript/证明/VK 的负例；statement 相同与不同、空集、上限和跨 profile 污染都要验证。
- 证明端与验证端分进程；证明结果必须经过本地真实 verifier，服务返回成功不能代替密码学验证。

### P3：接入完整节点和聚合服务

- 更新全列表 scheme-tagged digest、PROOF statement 提取、重复项收费、distinct statement 验证预算以及 wrapper 容量检查。
- 按草案阶段验证 wrapper；缺失/错误 wrapper 拒绝本次 admission，不给对应交易写永久 invalid 标记。
- 调度 fitting subsets，支持 PCS-only、保留的 signature-only 和显式启用的 mixed 配置；对 proof 大小、排队、超时、取消、重组和陈旧响应设置边界。
- block construction/import/Engine/同步/冷节点全部验证确切依赖集合；材料修剪、冷拉取和重启不能让未证明 statement 获准执行。

### P4：真实用户端和隐私演示

先做用户本地生成证明的 Merkle membership/私密授权示例，再扩展隐私资产流程。钱包必须产生 proof transcript 与 wrapper，而非由中心服务声称已验证。演示至少覆盖公共输入和收款动作绑定、nullifier、防重复消费/跨链/跨合约重放、存取款守恒，以及 witness/开点/日志不泄漏秘密。没有真实 ZK backend 时，界面只能标“证明功能演示”，不能标“隐私已保证”。

### P5：独立整网、恢复、性能及 CI

在代码缺口关闭后，启动我们自己的新 genesis EL/CL/VC/真实 8288 聚合服务/external builder/Dora；按 source/binary/profile 身份锁定部署。跨节点验证 PCS-only 与保留的签名聚合、负例拒绝、完整与裁剪 wrapper、IL 强制包含、服务掉线、重组、保留材料与空库冷同步。Dora 各页面与 RPC/区块证明逐项核对。完整本地验收和最终提交全部适用 CI 通过，才提交正式 PR。

## 如何处理“先不聚合 leanSPHINCS”

可以新增 PCS-only 的实验配置，使其区块聚合关系不包含 leanSPHINCS，从而分开评估 PCS 使用者承担的证明后端风险。它不要求删除我们原来的签名聚合，也不要求把 CL 的 XMSS 共识签名退回非 PQ 模式。PCS-only、signature-only 和 mixed 的共识关系/VK/协商身份必须明确，不能让一个配置生成的证明在另一个配置中通过。是否让同一账户依赖 PCS 做授权，由钱包/应用选择及显式链配置决定。

## 完成定义

“我们可以完成”指可实施的客户端、聚合服务、用户证明流程和独立 devnet 验收目标。只有 P0–P5 对应测试及运行证据全部完成，才能声称该版本在我们的网络完整跑通。形式化验证进度、协议采纳、主网上线和大额隐私资产安全，必须按各自证据独立说明。
