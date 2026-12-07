# 完整 EIP-8288 需求、设计与交付门槛

日期：2026-12-07。目标规范：Ethereum EIPs `7188434ff8a816c192663fb8b150ae344ad52fa3` 的 EIP-8288；EL 基线 `dab7dafa2fdfa16d00ab73d1920aa53fdd3fa355`。

**本文完成需求与实现设计，不宣称尚未开发的节点链路已经实现。** 151 项需求记录中包含 120 项协议、密码学、策略和安全要求，以及 31 项上下文/示例覆盖。全部 597 行、49 个 Markdown 小节、14 个常量、11 个原始测试场景均有来源与去向。条款详见 [逐条矩阵](REQUIREMENTS.zh-CN.md)，机器可读输入见 [requirements.json](requirements.json)。

<a id="d01"></a>
## D01：规范边界与证据

1. 直接固定已发布草案的 git commit、原文 SHA-256 和行号；`refs/` 只读。不能把落后参考文件的 mode 4 当成最新版的 mode 5，也不能漏掉新增 calldata-floor 费用。
2. 优先级为：明确的有效性/保留状态约束 > 说明性例子 > 动机中的预期性能。测试例子不能开启被规则保留的 scheme。
3. 构建源码、SDK、worker、profile、创世根、EL/CL fork 参数、实际容器镜像和运行数据分别记录。分支合并不等于运行服务已升级。
4. `AGGREGATED_VK`、`DEPS_HASH` 仍是上游 TBD；公共 fork 的 Engine 方法版本、FOCIL 精确传输线格式也未完整分配。本文给出可实现的本项目绑定和拒绝门槛，不能把这些绑定命名为官方已定共识。
5. Draft 中“链上验证费用只由 builder/mempool 支付”的解释性措辞，不能覆盖区块有效性明确要求的每个验证 EL 验证 proof。性能分析以实际测量为准，不把 fixed-overhead 的动机写成证明体积必定缩小。
6. 既有 `pkg/research/pq8288` 原生实验、`pkg/core/pq8288` 私有区块接入、EIP-8504 wrapper 与通用 STARK tick 都保留。只有真实注册进本项目节点 ingress、pool、peer、builder、Engine、CL 路径并取得对应证据，才更新实现状态。

<a id="d02"></a>
## D02：激活、profile 与身份

| 范围 | 现有私有网络 | 最新草案实验网络 |
| --- | --- | --- |
| profile | `pq8288-87000095-sighash-v1` | 拟定独立 `eip8288-7188434f-leanvm17cb-v1`；属于本项目标识 |
| dependency 来源 | 可聚合 mode-3 PROOF 的准确声明、完整/剥离形式 | mode-5 的 96-byte triples；直接 witness 存 wrapper，不放入 mode-5 tx |
| Frame 基础 | 私有六字段 genesis 组合 | latest8141 的模式与 witness-bound ID；keyed nonce/ASSERT 若启用须固定组合版本 |
| header deps digest | 既有 Keccak 私有规则 | 电路原生 digest 的显式绑定，不能用私有 Keccak 冒充 |
| 启动 | 已运行网络、原库和原密钥历史保持 | 新 genesis；无需兼容 BLS 启动，但同样需要旧功能的回归 |

新配置必须携带 source revision、激活时间、SDK/guest/proof protocol、可导出的固定 VK 及 digest 描述；未知或不一致则启动失败。不能允许 verifier 接收 peer 或请求临时指定的 VK。公共 presets 默认关闭；旧数据库持久化 profile、chain ID、genesis、fork 配置，重开时不接受另一种解释。

`FrameExtensions` 中新增独立 dependency8288 选择，不复用 `PQ8288` 或 `Proof8504`。新 mode 5 与 mode 3 PROOF、mode 4 ASSERT 明确分离，旧 mode 4 PROOF/8504 历史实现不重编号。交叉组合只有在明确配置和向量覆盖时可启用。

交易 ID 使用 latest8141 的 `keccak(0x06 || RLP([compute_sig_hash, keccak(ordered proof digests)]))`；mode-5 data 不被 elide。纯 mode-5 交易的 raw 签名在 wrapper 中，替换 wrapper witness 不改变交易 ID；混合 mode-3 PROOF 时仍须承诺那些 PROOF witness。不能把私有 signature-hash ID 作为新网络默认，也不能把 RLP 哈希前像写入交易 trie。

对现有私有 profile 的 wrapper 扩展可先开发，但必须采用它已有的 ID/claims 规则，并单独出具证据，不能因此宣称公共 mode-5 支持。公共路径不得调用私有 StripProofs8288；mode-5 transaction 已经只包含声明，根本不需要该私有剥离格式。

<a id="d03"></a>
## D03：mode-5 codec 与静态约束

`Dependency{Scheme byte, DataHash Hash32, VerificationKey Hash32}` 使用固定宽度的三元组。wire 为 `zero31 || scheme || message32 || key32`。frame data 必须恰为 96*k、k=1..256；scheme 只准 0x10。key 是完整 `PK.seed || PK.root`；草案没有额外的 nonzero-key 静态限制，不能擅自沿用私有 key=0 的 codec 拒绝规则，密码学可拒绝无效公钥/证明。

字段要求：mode=5、flags=0、target=nil、value=0、state limit=0、execution limit=3000*k。target=nil 与 20-byte 零地址不同。前一帧 atomic flag 也必须为零；新 mode 不能作为 batch terminator 被跳过。mode-3 PROOF 仍须在其它帧之前；mode-5 没有独立的“必须处于所有 VERIFY 前”规则。ASSERT 尾缀等组合按其 EIP 保持。

解码器在 reflection allocation 前检查 typed-wire/RLP 长度、collection count 和深度；失败不改变调用者输入。共享交易不允许在读 hash 后以普通字段突变切换规则。新 profile 的结构校验、签名 hash、识别 hash、gas budget、simulation、pool、IL、block import 都必须调用同一组规则。

<a id="d04"></a>
## D04：依赖提取与承诺

依赖提取顺序：

1. 根据明确激活规则验证 transaction/frame 结构；其它交易类型贡献空集合。
2. 计算该交易 canonical signing hash；每个零 `data_hash` 解析成这个值，不改写原帧 data。
3. 按 `(scheme, resolved message, key)` 字节顺序排序去重；交易/mempool 限额在去重后检查。
4. block/FOCIL/wrapper 都从各自真实交易集合重算并集；不能使用对方宣称的 deps 替代。
5. 传入原生 SDK 的数据为严格匹配的 `(message,key)` 列表。scheme 当前固定 0x10，拒绝其它 scheme。
6. `get_deps_hash` 由固定电路导出，header 与验证器使用同一 digest。必须提供空集、单项、排序、重复、共享 claim、多项与跨层 merge 的不变向量。

三个计数必须分开：每帧原始声明数用于 gas；每交易去重数用于 mempool；最终并集去重数用于 statement。交易 A 消失，只有 A 独有的 claim 可以删；如果 B 仍引用该 claim，引用计数仍大于零。

SDK 目前的原生 verification API 能按准确 claims 验证，但“外部传整份 claims”不自动等于草案要求的“header digest 是电路 public input”。新 profile 激活前必须完成 digest/VK 的导出及双向验证向量；只绑定 worker binary SHA 不足以替代这个门槛。

<a id="d05"></a>
## D05：执行、可见性、费用与收据

mode-5 为 transaction-body 声明，不调用 EVM。逐帧执行器为其生成 status=1、execution gas=精确 limit、state gas=0、空日志的收据；任何普通帧 revert 均不能删除声明。保留每个 frame 的索引与 receipt entry，`FRAMEPARAM` 05/0A/0B 和累计日志位置不能漂移。

`FRAMEPARAM` 02/04、`FRAMEDATACOPY` 暴露原 mode/data；原零 message 仍为零。账户 VERIFY 可以遍历 mode-5 data，核对 storage 中可信公钥和零 sentinel/明确 signing hash；由于区块有效性验证该交易所有依赖，不能只检查“存在任意一个攻击者自选 key”。

latest8141 的 HASCLAIM 只定义 mode-3 PROOF claims。EIP-8288 未明确把 mode-5 映射成 HASCLAIM；默认**不扩展此 opcode**，不让声明直接冒充另一类已验 claim。需要 HASCLAIM 的钱包仍按 mode-3 语义运行；mode-5 钱包使用依赖 introspection。两类钱包必须分别验收，不能把旧私有 HASCLAIM 钱包当作新 mode-5 钱包。

令 `n` 为所有 mode-5 帧原始三元组数量，重复项也计数：

```
extra = checked_mul(30000, n)
intrinsic_new = checked_add(intrinsic_8141, extra)
floor_new = checked_add(calldata_floor_8141, extra)
dependency_frame_execution = 3000 * its_raw_declaration_count
```

在计算标准 execution budget、EIP-7825 cap、max fee/escrow、交易/区块 gas、refund/floor settlement 及 RPC estimate 时使用同一结果。proof overhead 是 execution gas，由 payer 支付，不能再次按整个 block proof 字节收费。floor 绑定时 extra 不被吸收；state gas 仍在 execution floor 外另加。revert/atomic rollback 不退回声明费用。算术溢出是结构/预算错误，不得 wrap。

收据必须比较 payer、gas、逐帧结果、logs/bloom、累计 gas 及 receipt root；没有 transaction-level status 的共识 receipt 不允许硬造字段。RPC 可以派生展示状态，但须说明口径。修复 Dora/EL 现有 `frameReceipts`/`frameResults` 及 `to=sender/null` 表示差异之前，不宣称 JSON 完全相同。

<a id="d06"></a>
## D06：区块、导入与历史持久化

header 在激活 fork 的完整原字段末尾追加 `dependency_proof_hash`、`block_deps_hash`。不能把当前私有 fork 的23+2硬编码为所有未来 header 长度。proof hash 为 Keccak 原字节；deps hash 为电路 digest。proof 不在 header，也不在 RLP body，独立保存并由 Engine payload 携带。

验证顺序：预检 proof 大小 <=1MiB；重算交易依赖；重算 deps/proof commitments 和完整 header hash；原生准确 statement 验证；正常执行。可并行 crypto/execution，但两者都成功前不得提交 state、head、receipts 或证明有效缓存。proof 有效不能覆盖 nonce/payer/root 等失败。

三态/四种材料语义：

| 材料/执行结果 | 语义 | Engine |
| --- | --- | --- |
| pre-activation | 不适用；历史返回 null | 按旧 fork |
| active、empty deps、明确 empty proof | 可验证的空证据 | 正常验证其它部分 |
| active、proof 缺失/已裁剪 | 材料不可用，先 fetch | SYNCING 或 error |
| 确定不合法：超长、格式坏、错承诺、已完成的crypto拒绝 | 无效 | INVALID |
| worker/SDK/prover本地异常、busy、timeout、cancel、存储错误 | 无法完成验证 | SYNCING 或 error |

私有和公共证明 record 必须包含 profile/version、block hash、proof hash、完整 bytes/availability；available-empty 不用 nil 混同。proof、body、header、receipts 的提交要有 WAL/crash 一致性；原始 RLP 与历史根保持。reopen 时校验 side-record 与 header，不能因为有body就把缺proof判有效。

默认先不 pruning；这天然满足至少 WS 窗口，但必须计量容量。若启用 pruning，需明确从哪个 finality/clock/WS 参数计算保留边界，同时保护 reorg、在途同步和强制历史 pin；删除 marker 只能表示 pruned，不得伪造 empty proof。EL 历史 bodies by hash/range 必须保留 null/empty/bytes 三种结果。CL 的 root-only 可选裁剪是本地merkleized storage节点保留原SSZ tree commitment，不能替换成 Keccak，不能把网络ByteList编码偷换成32字节root，也不能使窗口内 re-execution 丢材料。

<a id="d07"></a>
## D07：原生 SDK、固定 VK 与递归任务

沿用隔离 native worker 和独立 aggregator service：prover 可远程，**各 EL 必须本地验真**。服务 token 仅用于任务授权；不接受 signer 私钥，不替用户签名。固定 build receipt 要包括源码/SDK/ABI、guest、电路/trace 参数、proof protocol、VK 导出、digest 导出与 binary SHA，而非只有来源描述。

设计的统一任务：`Aggregate(verified children, direct witnesses, exact keep)`。所有 child 先按准确 claim set 验证；所有 direct witness 按 scheme 验证；求并集，保留 exact keep，生成并重新验证 output。输出缺失/额外 claim 均失败。proof 是相同 bare aggregate 格式，mempool、IL、block 只改变输入交易 scope。

分步骤 merge tree 绕过每 job 的本地 child 数预算，不把资源预算变成共识限制。多层递归不应要求传播完整递归树：wire 只有最终 proof，SDK 在内部验证递归 soundness。输入声明可以公开，prove 工作队列不能无限制；一个可取消 job 拥有所有 native handles，进程退出后释放峰值分配器。

`DEPS_HASH` 的候选选择 BLAKE2s/BLAKE3 不能凭名称决定序列化、domain、endianness、空值或VK；只有 SDK 导出向量与独立实现一致才定新 profile。若当前 SDK 不能导出固定 VK 或支持所需 statement，必须增加原生 ABI/guest 接口或明确阻止激活，不能用私有 Keccak bridge 冒充公共支持。

保留 raw SPHINCS 验证；不通过未知/custom verifier shortcut 认定一个 arbitrary STARK 有效。scheme0x11 是 reserved，当前不能准入；recursive aggregate 本身是 STARK，并不等于已经支持用户 leanSTARK dependency。

<a id="d08"></a>
## D08：Engine、CL、同步与服务就绪

Engine 结构/方法版本属于激活 fork 的契约。active newPayload 省略或传null给必需的proof字段不得当作合法empty；参数形态错误在RPC边界返回明确参数错误，历史/同步材料尚未获取才走unavailable/fetch。本项目新 profile 可以绑定现有扩展承载版本，但必须明确是实验组合；不能凭草案自封一个官方 V8 等方法。普通/async/builder bid/恢复/历史客户端必须实现相同 dependencyProof 字段，并检查不匹配 profile。

CL 使用 `ByteList[MAX_DEPENDENCY_PROOF_BYTES]`，空值有真实 SSZ 承诺；envelope、payload、signed bid、blockHash 均绑定。newPayload、forkchoice、optimistic path、payload bodies recovery、validator proposal 与重新下载都不得漏字段。变更 SSZ container 后需新 fork digest/版本及独立 genesis，不在旧库重解码。

旧 BLS 启动不属于本项目新 genesis 的必要门槛；CL XMSS signer、叶索引 domain 与 recovery history 仍独立保留，EL SPHINCS 聚合不得替代 CL attestation/proposer 验证。restart 不重建 keys、不重用 reservation，不复制旧密钥到另一个同时出块的新网络。

同步：header/body/proof 可不同步到达；先做内容寻址与限长，缺 proof 暂存为 unavailable；按 hash/range 获取并验证后才能执行。重试有 byte/peer/并发预算；已证明无效 peer 可降分，本地资源失败不永久污染 bad-block cache。

就绪检查分开记录：容器、HTTP、prover、fresh EL header、非 optimistic CL head、最终确认推进、完整 source pin、实际 SDK 验证。现有 cached sync flags 不能代替 execution/finality progression。旧保留网实际 source 与新主线分别记录，先 clone 数据做升级兼容，再滚动部署。

<a id="d09"></a>
## D09：wrapper 编码、准入及证明所有权

wire：RLP `[transactions, mode, [deps, proofs-or-proof]]`。每个 tx item 为不超过 envelope 预算的完整 typed byte string，或恰32字节 ID。deps 使用严格规范三元组表示，proofs 是与规范deps一一对应的 byte-string list；mode1 是单 byte string。RLP 非最小整数/length、尾数据、未知mode、arity/type错误、集合过大在分配前拒绝。详细 wire 绑定属于 D15 的项目决定，草案没有指定所有 RLP 细节。

解析与准入次序：

1. 验 capability/profile/chain，限长/计数；解码为不可变 owned bytes。
2. 全部 hash ref 从本地已知 transaction store 解析；未知 ref 暂不验收，不信任对方声明deps去补造交易。每peer有有界 pending/ref请求与deadline，无法resolve则拒绝/请求完整wire。
3. 在同一个 head generation 中验证真实 transaction 类型、链ID、身份、结构、费用、nonce和prefix政策。先从完整wire重算ID，防止32-byte hash碰到另一profile缓存。
4. derive canonical tx deps；逐项比较 wrapper deps；按去重数检查16/1，scheme0x11仍拒绝。
5. mode0逐项 native verify direct proof；mode1 verify exact native aggregate。获得私有构造的 `VerifiedCoverage`，外部调用者不能自造此授权。
6. 原子提交 txpool transaction、payer reservation、owned proof、依赖refcounts和head generation；任何一项失败回滚全部。crypto可在锁外，提交前CAS head generation并重验证受影响prefix。

事务性 ownership 模型：

- tx记录：profile+ID、owned wire、解析frame、head validation generation、expiry、sender/nonce-key/sequence、payer、fee、依赖集合。
- proof记录：profile+digest+proofhash、owned proof bytes、精确claims、verified receipt/source、refcount、retention pin、artifact generation；不保留对调用者可变切片的引用。
- coverage索引：txID→所需deps；dep→被哪些active tx引用；artifact→其全部deps。superset artifact可保留为输入，但不能对subset直接输出授权，必须原生prune产生准确subset证明。
- 所有 byte、proof、tx、payer reservation 计入总pool预算，不能免费持有来自peer的巨大verified artifacts。替换和逐出按完整ownership释放。

wrapper 不成为链上交易，不调用普通 `eth_sendRawTransaction` 解码“成功后丢内容”。需要明确的本地 RPC 与协商后 P2P ingress，并有 route→handler→admission→pool→builder 的真实进程测试。旧8504 wrapper和通用tick的接入点不能当作此路径已实现。

<a id="d10"></a>
## D10：scheduler、peer 状态、expiry 与 reorg

每个node有单一scheduler owner和单一active generation。1000ms monotonic tick 触发快照；不并发启动重复proving job，不积累无限tick队列。上一job完成时仅能发布仍与当前active集合和profile一致的结果。job赶不上tick时不发送stale或缺覆盖wrapper，记录missed_round，进入可观察的degraded状态；这是未满足该轮调度验收，不能报告“仍每秒全量成功”。

资源不足的顺序固定：上一轮自身aggregate→清理invalid/expired→按新增有效tx数量排序的peer aggregates→按priority fee排序用户tx；可以在后两类间交替。所有排序只在同一head snapshot中计算；peer重复包不得刷new-count。sender/nonce-key有序性、payer reservation、余额与有效期不被费用排序绕过。

wrapper去重上限16与“全量active”要求并存时，本项目初始**active dependency集合只准入至16个唯一SPHINCS claims**。超过容量的候选明确resource-refusal或进入不属于active/builder候选的有界waiting队列，不悄悄留在active再只广播前16。这个本地策略满足每次输出覆盖全部active的约束，但限制吞吐；未来更大active池如何与draft单wrapper16上限共存必须请求上游澄清，不能通过分片多发wrapper冒充“恰好一个”。无dependency普通交易按正常传播，不混成一份无statement的假STARK。

peer状态包含协商profile、已成功发出的txID集合（有界LRU）、在途发送generation、peer已宣告信息、hashref pending、rate score。只有发送完成才记known；重连/capability变化清空；不能因为收到对方一个wrapper就推断对方知道所有本地tx。full/hash选择逐peer进行；未协商的peer不收到不能理解的新wire。

当前head变更使included/same-sender nonce消费、keyed nonce overlap、过期、余额/代码/paymaster依赖触碰的交易重新验证。删除tx后更新claim refcounts；先形成准确keep，再做nativeprune。reorg需要比较共同祖先，恢复被移出链的owned wire/coverage，在新head重新验证；缺签名/coverage不伪造授权。wallet未重新签名，CL未复用叶索引。

冷重启读取journal中的公开wire和proof材料，校验checksum/profile/commitment与容量，再native重验和prefix重验。序列化不能保留“已验证”布尔就跳过crypto。journal失败不会消耗peer allowance或损坏原pool；原子temp-write/fsync/rename/fsync，损坏记录隔离并报告。默认retention保留可恢复的aggregate-only tx；由operators明确区分mempool过期与链上WS材料保留。

<a id="d11"></a>
## D11：FOCIL、CL认证与attester验证

FOCIL逻辑内容为 `[transactions,deps_hash,dependency_proof]`。补充来源固定为 EIP-7805 `fa75b0dd6ddc156bc9dddccd1ff21d2cbb703fac`（2026-12-02），其规范第2步明确跳过所有Frame交易。这与8288的Frame+FOCIL场景不能直接原样组合，必须有显式实验扩展，不能声称只开启两个fork开关就完成互操作。实际Heze结构还需要slot、validator index、dependent root、正确committee签名/domain与时效；不能拿这个三项描述取代已认证Heze容器。修改container会改变签名root和fork digest，EL/CL必须一起固定codec与golden SSZ。当前EL `pkg/focil/heze/types.go` 是96-byte签名，Lighthouse `consensus/types/src/execution/signed_inclusion_list.rs` 也是BLS `Signature`，尚未成为PQ IL签名路径。M6新PQ容器使用明确版本的XMSS签名类型、完整IL signing domain与durable reservation；不得用BLS验证捷径或复用其它职责的叶。2026-12-08重新核对的PQ `97ce1a2d` 已改用SDK0.22的1556-byte签名和持久化叶计数器。2404-byte类型仅保留在旧profile，不能在原位更改其SSZ含义。详见 [最新PQ修订补充](PQ_97CE1A2D_ADDENDUM.zh-CN.md)。

PQ IL签名的本项目拟定绑定为：沿用`DOMAIN_INCLUSION_LIST_COMMITTEE=0x10000000`，通过新fork version和genesis validators root形成完整domain；签署包含transactions、deps_hash和proof字段的新IL signing root。旧设计参考`0d4730eb`拟使用offset5的slot分区；该提议已被上游`97ce1a2d`的counter规则取代，不得作为新profile的共识期望叶。新签名器从全局按key持久化计数器分配叶，在签名前事务提交key/genesis/profile/purpose/signing root/leaf；同一请求重试可返回已有签名，不能分配或签署冲突请求到已用叶。验证器使用签名实际携带的leaf，并核对SDK32-bit范围，不假定slot推导的叶；本项目请求绑定必须与SDK的实际签署叶一致。全部职责（含登记/PoP、builder、IL）共享该key的完整历史，导出/恢复包含计数器和所有预留；缺失或回退历史拒绝启动。旧profile已有叶分区和历史继续按原规则保留。gossip允许转发有效IL用于发现恶意equivocation，不授权诚实VC签署冲突IL。

EIP-7805已经定义基本IL gossip topic与InclusionListsByIndices以及Engine V1/V6/V5表面；8288尚未给出带proof的新容器对应的codec/版本和proof跨CL/EL传输桥接。推荐本项目新fork中将proof字段纳入同一个被签名的IL container，通过Lighthouse真正的beacon网络传播；EL只通过受认证CL adapter获取已确认上下文。不能把node内`TopicManager`或旧RLP committee-root helpers宣传成真实beacon gossipsub。

gossip包结构/committee认证、proof内容有效性、交易当前state有效性和fork-choice包含判定是分离层。原Heze允许的invalid transaction bytes不能因新增crypto检查无故变成整个gossip包的共识拒绝；只有被成功验证且符合实际FOCIL有效性/capacity规则的交易进入mandatory集合。错误proof和unavailable分开，不能把未知当验证通过或用本地资源拒绝让有效IL被审查。可解析但当前state无效的交易仍参与其声明集合的crypto验证，再按FOCIL规则决定是否mandatory；无法解析就不能推导该IL准确statement，明确记录内容验证失败，不能填造空deps或用未验证的subset冒充整个IL通过。transport层的接收/保留与内容有效性继续分离。

attester经由真实EL验证transaction语义和exact dependency proof；本地wrapper或coverage材料不改变他人IL的有效性。IL中的aggregate-only交易即使没有raw签名，也应可由其有效proof覆盖。本项目新profile拟定仅对带mode5且无blob的Frame解除7805第2步排除，仍要求完整8141 prefix、payer、nonce-key、proof、双维gas与size检查；其它Frame和blob保持原7805排除。这是本项目组合规则，需要固定source/profile并独立验收，不能冒称现有7805原文已支持。每个missing tx都对同一post-transaction/pre-withdrawal state独立检查，不能在验证satisfaction时逐个执行并改变状态。构建器则逐次包含后重新计算状态/容量，两者不可混用。

原Heze的时限、重复、equivocation、ancestry与inclusion bits约束保留；新增proof失败/超时不能暗中清空mandatory集合然后报告FOCIL满足。

容量必须重审：7805的旧payload_size只计算交易+4byte framing、BAL和requests，不含8288 proof；原先2MiB的CL余量不能再免费容纳额外1MiB proof。拟定新profile在其计算中预留MAX_DEPENDENCY_PROOF_BYTES并额外计入经独立SSZ测定的PQ fixed-container差值；只有完整signed envelope上界证明/向量通过后才固定MAX_IL_PAYLOAD_SIZE扩展规则。不能未经证明沿用8,384,512字节阈值。IL本身的tx部分仍限8KiB，但proof可达1MiB，signed-IL总大小另含XMSS/SSZ开销，旧41,112-byte cap不可沿用。16人committee、每人两份IL的最坏传播成本约32MiB/slot以上，必须纳入带宽/验签时限测试，不宣称保持旧IL廉价传播。若精确上界尚未建立，禁止新组合激活。

IL依赖保留窗口覆盖至少仍需fork-choice判定/请求和builder消费的范围；不能用mempool eviction顺手删除仍被IL或区块引用的proof。IL creator、builder和attester均必须真实进程执行所设计路径，单个SDKmerge测试不构成FOCIL接通。

<a id="d12"></a>
## D12：builder准确覆盖闭环

候选构建器输入为所选transactions及其已验证coverage handles，来源包括direct wrapper、recursive wrapper、已认证FOCIL和本地保留aggregate。不要仅把原始签名传给 `Prove(nil, signatures, nil)`；也不能因找不到raw witness排除已被证明且强制包含的交易。

构建步骤：验证FOCIL/包装来源→按正常容量/nonce/付款规则选择并满足强制集合→重算selected deps→收集有覆盖的child及direct witness→去重并集→精确keep/prune→生成单一proof→本地独立verify输出→填完整header和payload→正常执行/roots检查→发布候选。

不可能覆盖的selected claim使构建失败/unavailable，不得自动剥离、返回空proof或接受superset。deadline到时，只能按明确fork规则使用已验证且仍满足FOCIL的候选；不能静默遗漏强制交易。若不存在有效候选，真实proposal失败应如实记录。

builder选择变化、txpool replacement、head reorg、IL到达都会改变generation；旧proof不能附到新交易集合。payload cache key包含profile、parent、attrs、selected tx IDs/statement、IL set/generation，而非只按旧payload ID复用。async cancellation应终止native任务，不能在旧head完成后偷偷提交缓存。

证明validity与FOCILsatisfaction都要独立检查；一个成功proof不能证明交易全部被包含，区块正常执行也不能证明IL约束被满足。真实getPayload→newPayload→forkchoice→第三EL同步链路是最终证据。

<a id="d13"></a>
## D13：资源、安全与运维

| 限制 | 类型 | 处理 |
| --- | --- | --- |
| proof <=1MiB、frame triple<=256、max frames及gas cap | 规范约束 | 确定违反则拒绝，不先hash/分配大对象 |
| tx/wrapper去重signature<=16、STARK<=1且reserved仍禁 | 公共mempool政策 | 准入拒绝；不可直接判合法block无效 |
| worker children16/direct256、jobs1..16、request64MiB等既有值 | 当前实现本地预算 | 拆任务、排队/退避、取消或unavailable；不能固化为公共区块共识 |
| 当前私有MaxClaims87381/展示maxRows128 | 私有/本地实现值 | 不从名称推断为新公共draft常量；按实际fork限制重新评估 |
| peer消息大小、peer-known LRU、pending refs、byte ownership | 新profile本地transport policy | 可配置有界资源、明确refusal原因；不改变claims/validity |

威胁矩阵须包括canonical RLP攻击、list/depth/size炸弹、假hashref、跨chain/profile replay、raw/proof/claim替换、VK替换、共享claim错误删除、superset错用、queue flooding、反复相同aggregate刷优先级、取消/进程崩溃、WAL部分写、历史proof缺失、SSZ/Keccak混淆、签名叶恢复、恶意IL和错误forkchoice数据。每项有明确negative fixture和错误类别。

现有两网审计已发生host ENOSPC及VM只读故障。后续测试必须先预检host/guest可用容量与预估峰值；数据库使用已验证native volumes，备份用完整可校验clone，记录clone/import/readiness分别耗时。不要把buffer cache命中成绩当冷恢复成绩，也不把网络目录迁移写成已完成。

运维验收包括全部EL/CL真实推进、prover健康与真实proof生成、独立nativeverify、重启/空目标恢复/历史查询、fee/root不变、完整签名history保留。new genesis用新密钥和新输出目录；不复用在线VC签名历史，不向旧网络发重复nonce或重签XMSS。

Dora需展示profile/revision、mode5声明、direct/recursive/FOCIL/block来源、proof长度/commitments、digest/VK绑定、verify结果及来源、mempool active/waiting/expiry、hashref miss、round耗时/错过、canonical/orphaned、retained/pruned/unavailable。只读展示不能自动变成签名/退出/提款动作。

<a id="d14"></a>
## D14：全部原始测试场景及验收矩阵

| 草案场景 | 必需执行与预期 | 限制或额外控制 |
| --- | --- | --- |
| TC01 单SPHINCS | mode5零message+真实stored-key VERIFY，真实状态改变及费用/根验证 | key/message/signature错误均拒绝；HASCLAIM不隐式扩展 |
| TC02 多LEANSTARK依赖 | 当前规范下拒绝0x11 | 保留为negative；未来另profile才能成为positive |
| TC03 混合区块 | 普通8141、mode5及其它合法tx，真实aggregate和两项承诺 | 交易trie仍typedwire，全部receipts/root对照 |
| TC04 无效STARK | 错digest/错proofhash/无效proof分别INVALID | timeout/SDK故障必须unavailable |
| TC05 direct wrapper | 多tx准确union和逐项native签名verify | hashref先resolve；漏/多/换proof拒绝 |
| TC06 recursive wrapper | SPHINCS-only正例；草案引用TC02的reserved输入必须拒绝 | 不能以说明例子覆盖reserved规则 |
| TC07 每轮mempool递归 | 多真实peer、1000ms scheduler、active全量输出 | 16/17边界、赶不上deadline和known hash缓存 |
| TC08 已计算的recursive wrapper | 对另一peer/EL可独立验相同proof和deps | 假peer claim manifest、superset/subset攻击 |
| TC09 带proof FOCIL | 真实签名IL、attester验证、builder消费及区块proof | 原Heze上下文、时限、invalid tx语义不丢 |
| TC10 discards | expiry/inclusion/replacement/reorg后exact prune | 两tx共享claim不能误删，raw-only fallback不得假验收 |
| TC11 FOCIL组合区块 | 强制集合+pool选择+dependency proof+区块satisfaction | 真实CL proposer/attester、EL importer和第3EL同步 |

除此之外执行：

- **编码/向量**：独立Python或第二客户端重算RLP、signing/ID、排序、digest、完整header和SSZ根；冻结输入/预期值。不以实现自己计算的输出作为期望。
- **执行与池**：PROOF/HASCLAIM、mode5可见性、ASSERT、keyed nonce、recent roots、ERC7562、默认账户/自定义钱包/代付、gas floor+state、rollback、expiry、nonce替换和reserved scheme；覆盖新profile及原profile回归。
- **密码学**：raw signatures、direct→aggregate、aggregate+aggregate、direct+aggregate、subset prune、重复/共享claim、3层及更多递归；对每条正例至少错proof和错statement各一负例；支持平台amd64/arm64原生执行，无native不可跳过。
- **节点进程**：RPC及真实P2P ingress、hashref request/response、disconnect、bounded admission、same sender nonce/key conflict、payer reserve、tick+job竞态、builder exact coverage、get/newPayload、proof/body晚到、head reorg和冷恢复。fake worker只用于故障分类/可控竞态，不能用作crypto验收。
- **CL/FOCIL**：新SSZ/domain/forkdigest、IL真实签名、proof+tx双验证、invalid/unavailable、mandatory集合、late/equivocation/capacity、提议/见证/分叉选择与历史下载。
- **历史与恢复**：WS边界、null/empty/pruned、proof hash损坏、WAL部分写、无proof body、导入后立即kill、原库及空目标恢复、签名reservation不丢、重复启动拒绝profile变更。
- **展示与运维**：全部启用页面类别、分页/缓存、raw tx/proof/block/header/receipt下载，逐字段对照EL/CL；两网版本不得混报，空表与没验收分开。
- **性能**：固定SDK/电路参数和受控签名预算，batch=1/2/4/8/16及block多wrapper；记录raw bytes、proof bytes、总wire、P50/P95/P99 prove/verify、queue、CPU/RSS、每tick是否满足deadline、mempool churn和cold startup。盈亏平衡只报告实测；当前8.25~9.34倍不隐藏。

独立PQC devnet另外保留跨EIP门槛：真实EL登记/PoP到CL状态应用、预登记TTL清理、eligible validator exit、真实builder入金/激活/退出、冷启动与签名历史恢复。它们不是8288自身条款，不能因本矩阵覆盖而标记已验收；M8仍须以真实状态改变和新工作负载完成。ENR/RLPx等仍含传统身份算法，也不能称全部网络身份已PQ化。

每一条120项运行需求都有专属acceptance文字；这里的矩阵为跨组件组合门槛。只有真实进程/native/历史证据齐全，才能将对应implementation_status从pending改为qualified。源码coverage工具只检需求链接，不是上述功能测试替代。

<a id="d15"></a>
## D15：决策记录、上游未定项与实现顺序

| 决策 | 选择及边界 | 完成门槛 |
| --- | --- | --- |
| ADR01 旧私有规则 | 保留原genesis及root；mode5新profile独立启动 | 旧vectors/root/history回归；配置互斥测试 |
| ADR02 VK/digest TBD | 从固定native guest导出并双向绑定；不先填假常量 | native ABI+独立向量+安全review；未满足禁止新profile激活 |
| ADR03 LEANSTARK reserved | 当前只实现明确拒绝；general STARK另profile | TC02/TC06 reserved负例 |
| ADR04 active16与全量tick | 本地active claim容量16，明确refusal/waiting边界 | 同时17个distinct及共享dep压力测试；吞吐限制公开 |
| ADR05 wrapper RLP细节 | 本项目profile固定三项RLP、typed bytes/hash32、deps三元组list、mode0proof list/mode1proof bytes | 本项目wire向量+第二解码器；上游未完整指定的部分不称官方唯一编码 |
| ADR06 FOCIL容器/transport | 扩展真实已签名Heze container；新forkdigest，CL负责beacon transport | 新SSZ和签名向量、真实CL网络测试；未完成不得标FOCIL接通 |
| ADR07 HASCLAIM | 不把mode5声明自动映射mode3 claim | 两类钱包独立测试；若未来规范变更必须新revision |
| ADR08 genesis/Engine版本 | fresh genesis，无旧BLS迁移门槛；Engine surface明确实验绑定 | 配置和codec两客户端一致；非官方分配须注明 |
| ADR09 deadline | 证明未就绪不发stale wrapper；记录missed_round | 1000ms稳定性单独性能门槛，未达到不称调度完成 |
| ADR10 pruning | 默认不剪枝；可选SSZ root-only需保留WS与依赖pin | 容量监控；WS/pruned/null/历史重执行测试 |
| ADR11 zero key | 不添加草案不存在的codec限制 | 原生verify决定有效性，测试零key错误类别 |
| ADR12 empty pool | 不造nonempty proof；本项目空声明快照不广播mode1假STARK | 空池行为是明确本地例外，需上游确认空轮“exactly one”的含义 |
| ADR13 7805排除Frame | 新实验profile仅解除无blob的mode5 Frame排除；保留其它交易规则与独立state检查 | 真实FOCIL positive及旧规则negative并列；未绑定不得激活 |
| ADR14 PQ IL签名/大小 | 版本化XMSS IL domain/持久化计数器和proof-aware容量规则，保留旧BLS容器 | native IL签名、无叶复用、SSZ上界、满容量和拒绝向量 |

未定项不等于遗漏：每项已给出保守行为、实现边界和验收条件；无法从草案推出的官方固定VK、future fork版本、generic STARK定义不会被本项目擅自宣布定稿。尤其empty池不可能产生有效非空claim proof、以及大active池/单wrapper16的冲突，必须保留可检索的上游澄清事项。

实现阶段及真实入口：

| 阶段 | 涉及文件/仓库 | 交付门槛 |
| --- | --- | --- |
| M0 规范/设计 | 本目录、source锁与检查工具 | 全行/小节/常量/TC覆盖；人工语义审阅 |
| M1 codec/VM/费用 | `pkg/core/types/frame_proof12714.go`、`frame_extensions_d.go`、`frame_8141_fees.go`、`pkg/core/execution/frame_8141.go`、`pkg/core/vm` | mode5全部静态/可见性/gas/receipt/hash向量，原mode3/ASSERT不退化 |
| M2 native statement | `pkg/core/pq8288/worker.go`、`pkg/research/pq8288/crypto`、真实SDK/guest ABI | 固定VK与digest暴露、merge/prune/错statement原生门槛 |
| M3 block/Engine/history | `pkg/core/block/builder.go`、`pkg/core/pq8288`、`pkg/core/rawdb/pq8288.go`、`pkg/engine/payload`、`pkg/node/backend/engine_pq8288.go` | 完整hash、valid/invalid/unavailable、历史proof、WS恢复 |
| M4 wrapper与ownership | `pkg/txpool/txpool.go`、`pkg/txpool/journal`、拟新增独立8288 wrapper/store | 原子准入、真实hashref、精确claims、bounded memory、冷恢复 |
| M5 peer/scheduler | `pkg/p2p/dispatch`、`pkg/node/node.go`、拟新增8288 capability/round coordinator | 实际网络广播、per-peer known、1000ms任务、reorg/expiry exact prune |
| M6 CL/FOCIL | Lighthouse独立提交；`pkg/focil/heze`、`pkg/node/heze_inclusion.go`、CL/EL adapter | SSZ/domain、真实committee、attester、mandatory集合与IL请求恢复 |
| M7 builder闭环 | `pkg/core/pq8288/builder.go`、`pkg/core/block/builder.go`、`pkg/engine/payload/async_builder.go` | aggregate-only+FOCIL+direct mixed、准确keep、candidate generation取消 |
| M8 运维/展示 | `pkg/devnet/pq8288-genesis`、独立Dora/spamoor仓库 | 新genesis全组件服务、原生负控、重启/恢复、所有页面与性能报告 |

M1与M2提供M3接口；M4依赖M1/M2，M5依赖M4；M6依赖M2/M3及CL新fork；M7把M3/M4/M5/M6接入最终选择；M8在全部前置就绪后验收。可以在功能分支分阶段提交reviewable PR，但只有M0不等于功能完成，不将阶段PR绿灯等同全部8288通过。任何阶段不改既有预期根值、不跳过测试、不丢旧实现。

<a id="d16"></a>
## D16：具体接口、传输和存储契约

以下为本项目实现接口的设计，不冒称草案已分配这些名字或包号；接口须在M4/M5实现后才能对外开放。

```go
// 不导出可由调用者任意构造的 VerifiedCoverage 字段。
type DependencySource interface {
    Resolve(ctx context.Context, profile ProfileID, id TxID) (OwnedTransaction, error)
}
type NativeBackend interface {
    Identity(ctx context.Context) (CircuitIdentity, error) // fixed VK/digest/ABI
    VerifyDirect(ctx context.Context, dep Dependency, proof []byte) error
    VerifyExact(ctx context.Context, deps DependencySet, proof []byte) error
    AggregateExact(ctx context.Context, children []VerifiedArtifact,
        direct []VerifiedWitness, keep DependencySet) (VerifiedArtifact, error)
}
type Pool8288 interface {
    Admit(ctx context.Context, peer PeerID, wrapper []byte, head HeadGeneration) (AdmissionReceipt, error)
    Snapshot(head HeadGeneration) (ImmutableSnapshot, error)
    Revalidate(ctx context.Context, oldHead, newHead HeadGeneration) error
    Coverage(ids []TxID, head HeadGeneration) (OwnedCoverage, error)
}
```

`OwnedTransaction`必须包含wire副本和按显式profile计算的ID；`VerifiedArtifact`只由完成原生verify的代码构造。proof+claim+profile+fixedVK绑定保存在同一不可变对象；`AggregateExact`返回值必须再次验证。`HeadGeneration`是原子递增的本地head版本，不以墙上时间代替。

### 本地RPC

- 拟定实验namespace `pq8288_submitWrapper(hexRLP)`：一次原子准入，返回accepted IDs、head hash/generation、mode、statement digest；duplicate可幂等返回，但不重复预留payer、不重复计费memory。
- `pq8288_poolStatus()`：只读计数、owned bytes、active/waiting claims、inflight generation、round/missed_round、hashref miss、已配置identity；不暴露token或密钥。
- wrapper不是transaction，不能沿用transaction submission的返回值假装其ID为wrapper hash；普通`eth_sendRawTransaction`不会静默剥掉wrapper。RPC错误区分malformed、unsupported-profile、unknown-reference、invalid-proof、transaction-policy、resource/unavailable。

### 真正的peer协议

推荐新增本项目实验capability `pqagg/1`，而不是改写已用的eth消息或复用通用STARK tick。最终名字和编码通过profile锁固定，未协商peer保持原协议，不进行向其不理解格式的广播。消息建议：

| code | 内容 | 约束 |
| --- | --- | --- |
| 0 Status | `[network_id,genesis,fork_digest,profile_digest,circuit_identity_digest]` | 各字段固定长度/标量校验；双向完成前不接受其它消息 |
| 1 Wrapper | 规范wrapper本身 | 完整native验证与pool admission；不因peer宣告可信而跳过 |
| 2 GetTransactions | `[request_id, tx_ids]` | 有界request和超时；只查正确profile |
| 3 Transactions | `[request_id, typed_transactions]` | 逐项重算ID；不接受超出所请求集合、重复/伪造响应 |
| 4 GetProofs | `[request_id, block_hashes]` | 保留窗口与peer速率；unknown/pruned不伪造empty |
| 5 Proofs | `[request_id, [[block_hash,proof_or_null],...]]` | hash binding、1MiB单proof、精确响应集合；缺失另行retry |

拟定本地资源起点：active最多8192个tx、active wire总量6MiB、16个唯一SPHINCS deps；wrapper消息总量8MiB（含至多1MiB proof与RLP开销）；单次tx请求最多16项、proof请求最多4项，响应同时受8MiB限制；每peer最多2个未完成请求、pending ref总数64、10秒deadline；全node最多8个ref请求。known-ID LRU每peer8192项。全部是本地资源政策，不是新的区块共识上限；测量后可调，并记录拒绝/等待语义。slot/wallclock不参与签名hash或statement。

GetProofs是独立fetch手段，不能替代Engine历史body methods；proof响应不带可信claim列表，收方从已知真实交易或header statement验真。无法resolve的hashref不进入active，不消耗永久known状态。超过message预算先限长，不能让RLP decoder申请无限内存。

### worker与服务接口

现有private worker protocol2保持。新profile拟定protocol3，ready响应导出完整CircuitIdentity：SDK/guest build digest、native proof protocol、固定VK digest、deps digest算法和序列化版本。verify/prove请求必须携带profile digest及预期statement digest，输出必须回显并经本地重算；不接受远端换VK。

native ABI必须提供typed错误码，区分cryptographic rejection、malformed proof、本地unavailable/panic；不能对升级后未知的错误字符串默认判INVALID。远端prover只拥有公开proof/witness，不持signer keys。HTTP请求/响应、连接、队列和运行deadline分别受限；本地mandatory verify不依赖远端健康。

### 持久化与锁顺序

拟定新profile前缀 `eip8288/v1/<profile_digest>/`，保存交易wire/ID、artifact proofhash/statement/profile、tx-dep/artifact引用及journal generation。链上block→proofhash/availability与pool artifact索引分开，不能因pool drop删除链上WS材料。旧私有rawdb key不重命名。

锁顺序固定为head snapshot→pool state→ownership index；native工作和网络I/O在锁外，写入时CAS generation。一次admit/replace/drop的payer reservation、tx表、proofrefcount和memory bytes原子更新。持久化失败先回滚临时状态，不在pool发布half-admitted tx。pool journal可丢失未确认候选但不能损坏链上数据；恢复不相信旧verified标志，必须重验。

完整checkpoint的文件清单、byte/hash、profile和schema version必须可核对；损坏或legacy journal按明确恢复路径处理。禁止通过删WAL、清库、修改预期root或迁移时静默丢aggregate-only交易来“通过”恢复门槛。
