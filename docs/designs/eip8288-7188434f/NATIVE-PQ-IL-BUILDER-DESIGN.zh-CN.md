# 独立 PQ/8288 网络的 native IL 与 builder 接入设计

本设计延续已授权的私有 genesis 组合，使用 EIP-8288 `7188434f`、PQ specs `780d3d1f`、SDK `9d84a9bf` 和 EIP-7805 `fa75b0dd`。
它不是官方网络部署方案，也不把私有辅助消息描述为上游已经统一的协议。

## 保持的共识边界

Native bid 的12字段、native block/envelope 的 SSZ、graffiti 和全部冻结根值保持不变。
EIP-7805 的 BLS IL 和旧私有聚合继续保留；native profile 新增1556-byte XMSS IL，并保留原始认证材料。
共识验签使用签名携带的叶，生产签名使用已提交的全局 counter 和独立 fence；不重新引入 slot-derived leaf。

FOCIL 的执行有效性与纳入满足度是两个结果。一个执行有效的 payload 仍可能 IL-unsatisfied。
FULL 选择必须同时满足实际 IL/EL 检查和本地 payload availability。辅助 coverage 或 builder 的自述不能代替这些条件。

## Native IL 的存储、传播与回填

IL 内容继续为 slot、validator index、dependent root、交易集合；8 KiB 只计 EIP-2718 transaction bytes。
原始证明/签名聚合材料从有界、绑定原依赖的既有 proof/material 通道传输，不塞进 IL 交易集合，也不以未经验证的 claims 替换它。

检查顺序为：当前 slot/保留窗、非空及字节限制、dependent block 与分支、committee membership，最后才是真实 SDK 验签。
无效输入不得污染 seen/store。超过截止时间的合法 IL 保留为 untimely，RPC 按规定范围回填，保留至少 MIN_SLOTS+1。

XMSS 同一 IL 内容可以有不同叶的有效签名。必须分开记录两份有效 wire message 的限额和内容 equivocation：

- 完全相同的重试不重复计数、传播或修改存储。
- 第二份不同的有效签名仍计入两份限额；若内容相同，应传播但不标记 equivocation。
- 第二份内容冲突才标记 equivocator，并从强制纳入视图排除。
- 并发验证通过后的第三份消息也不能越过导入限额。

Gossip/RPC 按明确 fork context 选择 BLS 或 native SSZ，native 上限42572字节；旧上限保持41112。
回填不能在验签前把请求的 validator 标为已完成，否则恶意响应会吞掉后续合法 chunk。
JSON/SSZ API、VC、观察接口和 SSE 都保留真实 native 签名，不能用空 BLS 签名展示原生认证。
VC 的获取、签名等待和各次发布均受当前 slot 与 IL due 时间约束，过期不能通过时钟回拨恢复。

## 已完成的组件与尚未闭合的 Engine 边界

CL 本地提交 `f6ffc5592` 已通过源码哈希绑定的完整可执行目标检查和346项组件测试，其中真实 HTTP 测试实际执行1项；52个冻结原生向量不变。认证 IL/store/gossip/ReqResp/REST/SSE/VC 已接通，旧 Heze-only 入口限制由独立 native IL 策略处理。证据为 CL 的 `SDK022-NATIVE-IL-20261208.json`。

这还不等于整条纳入链路完成：当前 native `newPayloadV7` 为四参数，不携带本地 IL 视图，也不返回 IL 满足性；旧 Heze 的五参数 `newPayloadV6` 不能直接代替它，否则会丢失原生 proof/request/profile 绑定。后续须以显式私有配置组合原生 payload/proof、完整 request lists、本地认证 IL 交易与执行/满足度两个结果，并贯通 FCU 与可用性。保留无 IL 的旧私有四参数行为，不能默默改变既有 genesis 的解释。

## 原生 Engine 组件接口与恢复边界

EL 的新鲜 genesis 必须显式选择 `dependency8288.inclusionLists = "eth2030-pq-il-v1"`，并同时选择 `requests = "pq780d3d1f-xmss022-v1"`。已保存配置之间不能切换此选择；既有四参数网络继续使用原解释。

私有 `engine_newPayloadPqIlV1` 采用五参数：原生 payload（含实际 dependencyProof、BAL 和 slot）、blob hashes、parent beacon root、完整 execution requests、CL 已认证并去重的 IL transaction bytes。第五参数是非 null DATA 数组，可保留需要由 EL 判断的 malformed candidate；总交易字节上限为16×8192。它不是 execution-request tag 数组，也不把它写入 native bid/block 的 SSZ。

执行状态与满足度分别返回：仅 `VALID` 时 `inclusionListSatisfied` 为 Boolean，其他执行状态为 null。`VALID/false` 保持有效执行，交给 fork choice 选择 EMPTY。原生 IL profile 使用已有 IL-aware FCU V5；不能通过旧 FCU V4、四参数 V7 或无 proof 的 V6 绕过这条路径。仍以 V8 取回原生 payload；能力协商同时覆盖独立 mode5 profile，并只在明确选择、具备保留视图后端的网络广告新方法。

待执行记录单独保存 `DependencyProof`，因为 block RLP 不包含证明；缺失与 available-empty 必须区分。恢复时先恢复原生绑定和 proof，再核对 block identity 并完成真实执行。交易末状态重放复用同一原生 runner。当前组件测试同时运行真实非空 SDK proof 和 available-empty，拒绝缺失/损坏材料，保留执行有效且 IL-unsatisfied 的 FCU 结果。

这仍是桥接组件，尚未完成依赖 IL 的材料生产/回填和私有 mode5 omission predicate。当前遇到尚未接通材料的 omitted mode5 transaction，会返回本地 unavailable，而不是套用7805的 Frame exemption 误报满足。完整 builder 和独立整网验收之前，这个缺口必须关闭。CL 原生 IL 服务/职责调度独立于旧 Heze schema 判断；原生 producer 读取 IL 失败会终止本次构建，不能按空视图继续。

## Builder coverage 是独立认证的选择信息

新增私有 `PqInclusionListCoverage` 辅助容器，计划包含：

| 字段 | 绑定对象 |
| --- | --- |
| slot、proposer_index、builder_index | 对应真实 slot、预期 proposer 和 builder；SELF_BUILD 使用 proposer key |
| parent_block_root、bid_root | parent 分支及完整 native bid **message** root |
| inclusion_list_slot、dependent_root | 前一 slot 及其真实 shuffling dependency |
| committee_bits、inclusion_list_roots[16] | committee 顺序上的覆盖集合与 **unsigned IL message** roots |
| signature | 独立1556-byte XMSS签名，共用该 key 的全局 counter/fence |

Roots 采用 unsigned message root，避免同一合法 IL 内容因签名叶不同而产生虚假覆盖冲突。
未置位位置的 root 必须为零，同一 validator 在 committee 中的重复位置必须一致。
私有 domain 将显式隔离并绑定 active fork version 与 genesis validators root，不冒用上游域号。

Coverage 可先于 bid 到达：先对 parent 分支、slot、proposer/builder 身份、限额和签名做验证，再有界缓存。
Bid 到达后必须逐字段核对 coverage 绑定。不能用未经认证的 coverage 覆盖已验签 IL 内容。
未知 IL root 只是 builder 的声明，不能成为本地强制交易或 EL claims。

保持基础 native bid 的标准 gossip 验证和传播。Coverage 的可用性与覆盖充分性用于 proposer 的额外筛选，避免辅助消息与 bid 到达顺序造成循环等待。
缓存应保留有界的已验证候选，选择最高价值且覆盖当前真实 IL 视图的候选；未收到 coverage 的高价 bid 不能遮蔽已有的合格低价 bid。
Self builder 使用相同已验证 IL 视图和真实 EL enforcement；其辅助 coverage 仅用于认证展示/交换，不制造额外 block-validity 条件。

## Producer、外部 builder 与生命周期

Native producer 当前只支持 self-built combined response，外部 builder 接入必须补齐：

1. 按真实 parent state、必要的 parent execution effects 和 proposer lookahead 验证 builder 激活、退出、余额、preferences 与分支。
2. 从同一 IL snapshot 向 EL 传 mandatory 集合，要求真实8288 proof/material 可用、局部验证成功，并传播 build generation/cancellation。
3. 外部 builder 的 bid/envelope/coverage 共用原生持久签名会话，使用 ERC-8519 builder role，不借用 validator role 或旧 BLS 派生。
4. V4 请求外部 bid 时可以返回 bare native block，明确 `Eth-Execution-Payload-Included=false`。VC 此时只签/发布 block，不用 validator key 替 builder 签 envelope。
5. Builder 观察被选 bid 的真实 block root，再发布对应 native envelope；核对 block hash、request root、slot、parent、blob/proof 和 signer 身份。
6. Coverage/IL 的有界请求、缓存与持久历史绑定 genesis/profile/SDK 身份；冷启动缺失 coverage 可回填或选择 self-build，不能据此宣告执行无效。
7. SDK0.22 的 EL registration/preregistration/exit 必须贯通真实系统合约、VM bridge 和 native runner。旧2404-byte请求保留，安装 precompile 的测试不能代替真实1556-byte调用。
8. 区分升级前 Heze 登记与已激活 PQ：`780d3d1f` 的 PQ `apply_parent_execution_payload` 不再执行旧 validator/builder PQ-registration handlers，旧列表仍参与承诺和长度检查。新入网走原生 preregistration/deposit，不能通过废弃请求改变已激活的 XMSS/VRF 身份。已有旧 profile 的冻结处理保持原样。
9. VRF 公共材料需覆盖实际签名窗口并绑定注册 root。私有2²⁰-slot前缀到期不能靠 PQ 后已移除的登记处理自动延长；应在到期前停止该有限前缀网络或使用完整树的有效窗口材料。签名历史/fence始终保留。完整树后续窗口加载/恢复也应单独验收。

## 必须完成的验证

- 旧 BLS/native IL 的真实验签、member/branch/domain/family/byte-bound、截止时间、两份有效消息、equivocation、并发及 RPC 保留窗。
- 实际 HTTP JSON/SSZ、SSE、gossip 和 Req/Resp 中的原始 native 签名与限额，错误输入不污染状态。
- Builder 注册/激活/退出、错 key/slot/parent/proposer、缺失或错误 coverage、到达顺序、候选遮蔽、late IL、取消及空库回填。
- 真实 proof-aware payload，执行 VALID 但 IL-unsatisfied 的 EMPTY 选择；不能改为 invalid execution payload。
- 整个签名器的 concurrent duty、u32末尾、失败烧叶、完整历史恢复及独立 fence 回滚检测。
- 所有冻结根值/编码不变；完整构建和原有测试通过；再运行包含 EL、CL、VC、external builder、独立8288 aggregation service 和 Dora 的本机完整网络。
- 最终精确提交的适用 CI 全绿后，才提交 review-ready PR。

## 自包含 IL 材料组件（2026-12-08）

Core 的 `InclusionMaterial` 以规范草案的三元包进行有界 canonical RLP 传输：
`[transactions, deps_hash, dependency_proof]`。它保留完整交易顺序和原证明，
交易总字节8192、proof1MiB，并独立于 mempool wrapper 的16依赖限制。
空 IL 的显式空 proof 可验证；缺失 proof 不能通过，零值对象不能导出认证材料。
`BuildInclusionProof` 使用真实 builder 递归合并/裁剪路径，并对最终完整声明复验。
真实 SDK 的17依赖包完成生成/导出/编码/解码/复验及篡改、不可用和取消控制。
这一层只提供交易 crypto authority，不提供 committee 身份或 mandatory-set verdict。
下一步必须把同一自包含材料接入已签名 CL IL 的生产、传播/回填、独立 EL 验证、
build/import/retained 恢复和 mode5 omission predicate；不能只传声明或依赖本地 pool
恰好已有材料，就宣告8288 FOCIL完成。native bid/block 的冻结 SSZ 根保持不变。

## Material-aware private Engine integration plan

The fifth private newPayload argument remains the authenticated CL IL union.
An optional sixth DATA array carries complete canonical RLP IL material tuples.
Existing five-argument calls without dependencies retain their meaning; every
dependency transaction needs exact verified complete IL authority. Bare claims
or an arbitrary block superset proof cannot supply that authority. FCU attributes
carry the same private `dependencyInclusionMaterials`; legacy profiles reject
these materials. Each build/import owns immutable scopes, and pending records
retain and reverify the original packages after restart.

The mode5 omission predicate is selected only by the explicit native IL profile.
It uses transaction-end state, authenticated BLOCKHASH ancestry, actual remaining
execution/state gas and payload byte capacity. Only Frame preconditions and its
VERIFY prefix run, on an isolated state copy. EXEC runtime failure is never an
omission excuse. Native verifier/state/ancestry outages remain local errors.
Execution validity and IL satisfaction stay distinct. Signed CL package intake,
peer/cold retrieval and external-builder selection remain separate required gates.
No native bid/block field or frozen expected root changes.

The separately advertised `engine_newPayloadPqIlV2` requires all six parameters,
so a material-aware CL cannot mistake an older V1-only EL for this bridge. V1
remains available for existing five-argument callers. Both FCU JSON naming
conventions carry material packages as bounded DATA arrays. No fallback grants
IL coverage from a block proof or the local transaction pool.

Native IL prefix execution uses actual consensus environment, including real
BLOCKHASH ancestry, and keeps public-mempool trace restrictions on their old
path. A shape/work budget needing more than the implemented prefix evaluator
can establish is local unavailable, never a false exemption/FULL verdict. This
unsupported-shape gate remains required before claiming all-draft IL coverage.
A pending payload whose native verifier becomes unavailable also returns a
local error rather than INVALID. File-store compaction preserves the native
predicate version independently of the historical7805 cache version.

### Native material production and verification service

Two separately negotiated private Engine methods serve the CL material pipeline.
`engine_getInclusionListPqV1(parentHash: DATA32, timestamp: QUANTITY)` selects an
owned admitted-pool snapshot under the explicit native profile and returns one
canonical RLP material tuple as DATA. Only exact native pool coverage admits
mode5; missing or evicted sources and entropy/prover failures are errors, not an
empty-success fallback. Ordinary requests retain their original method/policy.

`engine_verifyInclusionListPqV1(material: DATA, timestamp: QUANTITY)` verifies the
complete original statement and returns a crypto-only Boolean. It does not
assert committee membership, timing, branch eligibility or mandatory coverage.
A completed cryptographic/encoding rejection is false; local SDK availability
or cancellation is an RPC error. Both methods use HTTP request cancellation,
backend shutdown and bounded work deadlines. Signed CL intake must validate its
own source/committee/authentication before treating the material as an IL.

The producer component reuses an exact retained recursive proof without falling
back to raw witnesses. The native backend campaign also exercises real public
pool admission and exports/verifies the material through HTTP. This is not a
one-second SLA result: startup and repeated native verification remain measured
performance gates. The existing pool currently bounds its entire active union
to16 dependencies so one round fits one wrapper. That local global bottleneck
must become bounded multi-wrapper scheduling before claiming full multi-list
production; per-wrapper16 policy remains unchanged. The core complete IL
verifier already accepts17-claim original statements and uses its wider bounded
claim budget rather than the wrapper relay policy.


## 2026-12-08：通用共识前缀与 body-dependent VERIFY

原先的公共池前缀 grammar/100k work 限制不能证明所有共识有效的 IL 交易。
新私有 native predicate 按8141 d44d2fd4 的真实付款批准边界，在独立末状态
副本中执行完整付款前前缀，允许普通调用失败、状态写入/原子回滚及拆分批准。
公共池的原有限制和历史 profile 保留。

通常不执行付款后 body。若付款后存在 VERIFY，它可能读取此前 body 的
写入并使整笔交易无效；prefix-only 接口返回专用 unavailable，Engine 再在
独立副本中、同一 verifier deadline 内检查完整共识有效性。普通 EXEC/ASSERT
的 paid failure 不能豁免遗漏；仅导致整笔交易无效的验证失败可豁免。真实
mode5 原证明、body 写入后 VERIFY、body 回滚后验证成功/失败、最终 payload
满足度和不泄漏费用/nonce/状态均有组件验收。

持久化 native predicate 升为2：旧0/1保留视图必须带原材料重验，已压缩旧
结果不能直接授予 FULL。证据见
`docs/reviews/draft8288-runtime/native-il-consensus-prefix.json`。这仍不代表
完整 devnet；最新版8141公共池规则、全网/外部builder/性能和CI另行关闭。
