# EIP-8288 全量需求与逐条验收矩阵

规范来源与版本见 [sources.json](sources.json)。每一行都是待实现/待重新验收的需求，**设计覆盖不等于实现完成**。源文件为未修改 CC0 快照，逐物理行覆盖见 [source-coverage.json](source-coverage.json)。机器检查不能证明自然语言语义无遗漏，仍须评审每行验收。

## 常量

| 常量 | 固定值 | 源行 |
| --- | --- | --- |
| `DEP_VERIFY_FRAME_MODE` | `5` | 37 |
| `MAX_DEPENDENCIES_PER_FRAME` | `256` | 38 |
| `LEANSPHINCS_SCHEME` | `0x10` | 39 |
| `LEANSTARK_SCHEME` | `0x11` | 40 |
| `LEANSPHINCS_VERIFICATION_GAS` | `3000` | 41 |
| `LEANSTARK_VERIFICATION_GAS` | `30000` | 42 |
| `AGGREGATED_VK` | `TBD` | 43 |
| `DEPS_HASH` | `TBD` | 44 |
| `AGGREGATION_INTERVAL` | `1000` (milliseconds) | 45 |
| `MAX_SIGS_PER_TX` | `16` | 46 |
| `MAX_STARKS_PER_TX` | `1` | 47 |
| `MAX_LEANSIG_DEPS_PER_WRAPPER` | `16` | 48 |
| `MAX_LEANSTARK_DEPS_PER_WRAPPER` | `1` | 49 |
| `MAX_DEPENDENCY_PROOF_BYTES` | `1048576` (1 MiB) | 50 |

## consensus

| ID / 设计 | 需求 | 必须具备的验收 |
| --- | --- | --- |
| FR01 / [D03](DESIGN.zh-CN.md#d03) | 只在新 profile 激活 dependency mode 5；其它未分配 mode 仍非法 | 未激活/6/255 拒绝，mode3 PROOF、mode4 ASSERT 各按自身规则执行 |
| FR02 / [D03](DESIGN.zh-CN.md#d03) | 每帧 data 为 96*k 字节，1<=k<=256 | 长度0/95/97、257项拒绝；1/256边界通过 |
| FR03 / [D03](DESIGN.zh-CN.md#d03) | scheme word 高31字节必须为零，低字节仅接受0x10 | 每个 padding 字节逐一污染拒绝；0x11和未知scheme拒绝 |
| FR04 / [D03](DESIGN.zh-CN.md#d03) | 公钥为 PK.seed16||PK.root16 原32字节；不再次哈希或颠倒 | key与逆序key负例、native公钥向量交叉验证 |
| FR05 / [D03](DESIGN.zh-CN.md#d03) | target 必须 absent，而非零地址，resolved_target=sender | nil通过，address(0)拒绝，FRAMEPARAM返回sender |
| FR06 / [D03](DESIGN.zh-CN.md#d03) | value=0、flags=0、limits.state=0 | 每个字段单独篡改拒绝 |
| FR07 / [D03](DESIGN.zh-CN.md#d03) | 禁止 dependency 帧作为 atomic batch 成员或终止帧 | 当前/前驱batch flag以及失败跳过路径均拒绝 |
| FR08 / [D03](DESIGN.zh-CN.md#d03) | limits.execution 精确等于声明数*3000 | 少1/多1拒绝；重复声明也计费 |
| FR09 / [D03](DESIGN.zh-CN.md#d03) | dependency 帧不执行 EVM，但保留 status1、全额execution limit、state0、空日志的收据 | 与执行帧交错时索引不移动，receipt root及FRAMEPARAM一致 |
| DP01 / [D04](DESIGN.zh-CN.md#d04) | 交易依赖遍历每个dependency帧，逐一解析scheme/message/key | 多帧、多交易、混合普通交易的独立解析向量 |
| DP02 / [D04](DESIGN.zh-CN.md#d04) | encoded message=0替换为该交易compute_sig_hash，原data保持不变 | 零/显式消息、两交易同key不同sig_hash、不可变wire对照 |
| DP03 / [D04](DESIGN.zh-CN.md#d04) | 先按scheme,data_hash,key的字节字典序排序再去重 | 置换、重复、相同key不同message及不同key同message向量 |
| DP04 / [D04](DESIGN.zh-CN.md#d04) | block dependencies 是所有被包含交易依赖的去重并集 | shared claim、tx乱序、空块、被排除tx的负例 |
| DP05 / [D04](DESIGN.zh-CN.md#d04) | 签名hash覆盖完整帧data中的零占位，不能填回自身hash | oracle重算签名preimage；回写占位导致签名失败 |
| VI01 / [D05](DESIGN.zh-CN.md#d05) | FRAMEPARAM(0x02,i)返回mode5，0x04返回原始data长度 | 多帧索引、边界、不可见PROOF与可见dependency帧区分 |
| VI02 / [D05](DESIGN.zh-CN.md#d05) | FRAMEDATACOPY复制原始96字节三元组，零message仍为零 | 截断copy、越界、zero sentinel与真实消息分别核验 |
| VI03 / [D05](DESIGN.zh-CN.md#d05) | 默认/VERIFY/SENDER可按正常8141可见性检查依赖 | account从storage取可信key，禁止只检查任意攻击者key |
| VI04 / [D05](DESIGN.zh-CN.md#d05) | 不能把PROOF禁读限制误套到dependency帧，也不能擅自改变HASCLAIM规则 | PROOF仍禁读；mode5仅声明不自动成为mode3 HASCLAIM |
| BH01 / [D06](DESIGN.zh-CN.md#d06) | 在激活fork现有完整header之后依序附加proof hash和deps hash | 使用fork原字段数N而非固定23；新长度N+2，旧root不变 |
| BH02 / [D06](DESIGN.zh-CN.md#d06) | proof hash为原始proof bytes的Keccak256 | byte flip、更换proof但未改header、先限长再hash |
| BH03 / [D06](DESIGN.zh-CN.md#d06) | 空依赖必须空proof，proof hash为Keccak(empty) | 空块与无dependency交易块；nonempty proof拒绝 |
| BH04 / [D06](DESIGN.zh-CN.md#d06) | get_deps_hash使用电路实际statement digest，同一函数绑定header与验证器 | native导出digest/VK向量与Go独立实现逐字节一致 |
| BH05 / [D06](DESIGN.zh-CN.md#d06) | proof字节不进入header或RLP block body | block RLP与side-record/Engine payload分开对照 |
| BH06 / [D06](DESIGN.zh-CN.md#d06) | 只持有header+proof可以验statement，只持有header+tx可以验digest | 对两条独立路径分别篡改输入 |
| BH07 / [D06](DESIGN.zh-CN.md#d06) | 原始交易trie仍存typed wire，不存交易ID或wrapper | full/stripped仅旧私有profile；新profile向量不可改写 |
| BH08 / [D06](DESIGN.zh-CN.md#d06) | proof可独立fetch/retain/prune，不能因body存在就视为proof可用 | body先到/proof后到、缺失、损坏、恢复测试 |
| BV01 / [D06](DESIGN.zh-CN.md#d06) | header deps hash等于所有交易的实际依赖digest | 缺失、额外、错序、错message的承诺拒绝 |
| BV02 / [D06](DESIGN.zh-CN.md#d06) | proof长度不超过1048576，在hash/SDK之前检查 | 1048576/1048577边界与预分配资源测试 |
| BV03 / [D06](DESIGN.zh-CN.md#d06) | proof hash等于实际payload proof的Keccak | truncation、trailing bytes、proof替换拒绝 |
| BV04 / [D06](DESIGN.zh-CN.md#d06) | 空依赖只接受显式空proof；有依赖必须成功原生验proof | null与空分开，缺失材料unavailable；空proof不能授权 |
| BV05 / [D06](DESIGN.zh-CN.md#d06) | 交易仍须满足全部8141及其它交易类型规则 | nonce、payer、fees、rollback、receipts/root失败即拒绝 |
| EN01 / [D08](DESIGN.zh-CN.md#d08) | ExecutionPayload携带dependencyProof，版本由激活fork选定 | 所有生产get/newPayload与builder变体往返，不私造官方版本号 |
| EN02 / [D08](DESIGN.zh-CN.md#d08) | newPayload对过长、格式错误、空依赖非空proof及确定验签失败返回INVALID | 各原因独立fixture，并验证latestValidHash处理 |
| EN03 / [D08](DESIGN.zh-CN.md#d08) | 本地verifier不可用/超时/崩溃不能返回INVALID | 进程kill、队列满、checksum错、网络prover断开返回SYNCING或error |
| EN04 / [D08](DESIGN.zh-CN.md#d08) | getPayload将准确选中交易聚合为一个proof并填入payload | wrapper-only输入、FOCIL+wrapper并集和候选变化 |
| EN05 / [D08](DESIGN.zh-CN.md#d08) | blockHash必须覆盖重建的完整header及两项承诺 | proof有效但header hash错仍INVALID |
| EN06 / [D08](DESIGN.zh-CN.md#d08) | 验证proof可与execution并行但提交必须等待两者成功 | cancellation、任一失败、共享state无提前写入 |
| EN07 / [D08](DESIGN.zh-CN.md#d08) | CL用ByteList[1048576]保存proof并承诺SSZ根 | 空/最大长度、多EL/CL codec及actual REST SSZ一致 |
| EN08 / [D08](DESIGN.zh-CN.md#d08) | 历史getPayloadBodiesByHash/Range都返回proof | 顺序、unknown block、limit、available-empty与pruned-null |
| EN09 / [D08](DESIGN.zh-CN.md#d08) | 完整proof至少保留weak-subjectivity窗口 | 边界epoch、深reorg、WS参数缺失时禁prune |
| EN10 / [D08](DESIGN.zh-CN.md#d08) | 可选CL裁剪仅用原SSZ hash_tree_root替换且保留Merkle承诺 | 独立H_TR重建；不得用proof Keccak代替SSZ根 |
| IL01 / [D11](DESIGN.zh-CN.md#d11) | FOCIL携带transactions,deps_hash,dependency_proof | codec与真实签名root/fork digest黄金向量 |
| IL02 / [D11](DESIGN.zh-CN.md#d11) | FOCIL deps由其真实交易并集推导，proof精确覆盖 | 提供错误deps_hash、少/多claim和proof替换拒绝 |
| IL03 / [D11](DESIGN.zh-CN.md#d11) | FOCIL不是普通wrapper；保留Heze slot/validator/dependent root认证边界 | 无签名、错committee/slot、迟到/equivocation处理不退化 |
| IL04 / [D11](DESIGN.zh-CN.md#d11) | CL与EL绑定同一套扩展字段和传输契约 | 两客户端独立serialize/verify，EL不伪造CL shuffling |
| AT01 / [D11](DESIGN.zh-CN.md#d11) | attester确定mandatory集合前验证交易正常有效性及FOCIL proof | proof有效但交易nonce/payer非法，不能强制包含 |
| AT02 / [D11](DESIGN.zh-CN.md#d11) | local crypto unavailable不能当对方proof invalid或已验证 | 三态结果贯穿CL/EL边界 |
| AT03 / [D11](DESIGN.zh-CN.md#d11) | 有效dependency不能因局部没有raw签名就丢出mandatory集合 | aggregate-only IL可验证、builder必须消费coverage |
| BU01 / [D12](DESIGN.zh-CN.md#d12) | 接收并统一验证FOCIL与两种mode的mempool wrapper | FOCIL-only、wrapper-only、混合及普通transaction输入 |
| BU02 / [D12](DESIGN.zh-CN.md#d12) | 选择交易满足有效FOCIL强制包含、nonce、余额、gas等规则 | deadline、冲突、capacity、invalid IL各有规范原因 |
| BU03 / [D12](DESIGN.zh-CN.md#d12) | 收集所选交易实际deps及覆盖它们的所有direct/child proofs | 不能只从完整签名调用Prove(nil,signatures,nil) |
| BU04 / [D12](DESIGN.zh-CN.md#d12) | 对proof并集做exact keep/prune，删除未包含交易的专属deps | subset、shared claim、replacement、reorg向量 |
| BU05 / [D12](DESIGN.zh-CN.md#d12) | 生成单个最终recursive proof并本地再次验精确statement | 远程prover返回错claims/假proof不进入payload |
| BU06 / [D12](DESIGN.zh-CN.md#d12) | 填ExecutionPayload proof及两项header承诺 | build-getPayload-newPayload-commit全链一致 |
| BU07 / [D12](DESIGN.zh-CN.md#d12) | 复用mempool/FOCIL相同聚合任务与proof格式 | 同一artifact可被其它EL独立verify |
| BU08 / [D12](DESIGN.zh-CN.md#d12) | builder不能用本地16wrapper/256raw/16children预算判block INVALID | 多层合并超过单job数量仍可接受valid block |
| GA01 / [D05](DESIGN.zh-CN.md#d05) | 每dependency frame执行limit按每条声明计3000，不按唯一deps计 | 相同dep重复n次receipt execution=n*3000 |
| GA02 / [D05](DESIGN.zh-CN.md#d05) | 每transaction附加proof intrinsic=30000*全部声明数 | 多帧/重复/显式message，边界溢出checked arithmetic |
| GA03 / [D05](DESIGN.zh-CN.md#d05) | 同一附加费用同时加入calldata floor | calldata floor绑定仍支付全额proof intrinsic |
| GA04 / [D05](DESIGN.zh-CN.md#d05) | proof intrinsic计入transaction gas和block gas，由payer支付 | 余额、escrow、refund、tip/burn与收据cumulative对照 |
| GA05 / [D05](DESIGN.zh-CN.md#d05) | 除上述外不按block proof大小再次收gas | 同statement不同合法proof长度不改变transaction费用 |
| GA06 / [D05](DESIGN.zh-CN.md#d05) | execution revert不撤销声明/依赖也不退还相应费用 | DEFAULT/SENDER revert、atomic失败，依赖仍验证 |
| GA07 / [D05](DESIGN.zh-CN.md#d05) | 重复dependency允许但逐条计费，mempool去重限额分离 | 同时校验gas增长和唯一claim计数不增长 |
| GA08 / [D05](DESIGN.zh-CN.md#d05) | 依赖帧不可因为skip改变收据索引或省略其gas | 所有帧位置与FRAMEPARAM 05/0A/0B一致 |
| GA09 / [D05](DESIGN.zh-CN.md#d05) | state gas/floor/refund规则保持latest8141双维结算 | floor-bound加state、不把proof费用混入state维度 |

## crypto

| ID / 设计 | 需求 | 必须具备的验收 |
| --- | --- | --- |
| CR01 / [D07](DESIGN.zh-CN.md#d07) | 直接proof逐项验证依赖对应的原生SPHINCS签名 | 真签名、改key/message/signature三类拒绝 |
| CR02 / [D07](DESIGN.zh-CN.md#d07) | 递归child必须先验证固定VK及准确child statement | 假child、错claim清单、superset冒充subset拒绝 |
| CR03 / [D07](DESIGN.zh-CN.md#d07) | 合并直接依赖和所有child依赖，并允许相同声明去重 | direct+child、多child、重复child、跨层共享claim |
| CR04 / [D07](DESIGN.zh-CN.md#d07) | 按单依赖digest应用discards，最后计算规范最终依赖digest | 删除不存在项、删除共享tx仍需claim、保留/丢弃集合边界 |
| CR05 / [D07](DESIGN.zh-CN.md#d07) | 最终public inputs绑定准确deps_hash和固定AGGREGATED_VK | 正确proof用于错digest或不同VK拒绝 |
| CR06 / [D07](DESIGN.zh-CN.md#d07) | 不能信任proof旁边的claims，必须从真实tx重算 | 修改manifest但不改交易、缺失/多余claim拒绝 |
| CR07 / [D07](DESIGN.zh-CN.md#d07) | 无限深递归是proof系统安全要求，不等于允许无限transport嵌套 | 多层原生merge向量；本地deadline/child资源上限不变成区块INVALID |
| CR08 / [D07](DESIGN.zh-CN.md#d07) | SDK固定电路、协议、field/trace约束及proof序列化 | SDK替换、错误protocol/VK、trace超过2^24边界拒绝或不予激活 |
| CR09 / [D07](DESIGN.zh-CN.md#d07) | LEANSTARK直接依赖当前必须拒绝；递归聚合STARK仍可使用 | reserved scheme负例与SPHINCS-only递归正例同时保留 |
| CR10 / [D07](DESIGN.zh-CN.md#d07) | 新profile不能沿用私有Keccak(claim list)冒充电路digest | 私有既有根值不变；跨profile digest互验失败 |
| LE01 / [D07](DESIGN.zh-CN.md#d07) | 使用原生Lean SPHINCS及递归STARK，不用hash伪造verify | native enable正例与disabled返回unavailable，不能fallback为success |
| LE02 / [D07](DESIGN.zh-CN.md#d07) | circuit处理平坦deps/witnesses/children/discards，不信任交易语义 | 同样crypto可用于mempool、FOCIL、block，交易验证独立 |
| LE03 / [D07](DESIGN.zh-CN.md#d07) | 固定协议level VK由电路构造导出并绑定genesis | 构建receipt+导出VK双向自检，不接受request/peer传入的VK |
| LE04 / [D07](DESIGN.zh-CN.md#d07) | 将SDK/ABI/guest/VK/digest一致性作为激活门槛 | 不同worker/SDK二进制启动失败，保留原profile |

## mempool

| ID / 设计 | 需求 | 必须具备的验收 |
| --- | --- | --- |
| WR01 / [D09](DESIGN.zh-CN.md#d09) | wrapper是RLP三项[transactions,mode,content]，不是有效链上transaction | 非canonical RLP、arity错误、wrapper作为eth_sendRawTransaction拒绝 |
| WR02 / [D09](DESIGN.zh-CN.md#d09) | transactions项是完整Frame typed wire或已广播交易的32字节ID | 非Frame、重复ID、错误大小、truncated typed tx拒绝 |
| WR03 / [D09](DESIGN.zh-CN.md#d09) | mode仅0或1，content两项[deps,proofs-or-proof] | mode未知、类型错、额外字段拒绝 |
| WR04 / [D09](DESIGN.zh-CN.md#d09) | mode0每个规范dep有且只有一个直接proof且原生验签 | 缺proof、多proof、交换proof与dep、无效signature拒绝 |
| WR05 / [D09](DESIGN.zh-CN.md#d09) | mode1恰好一个STARK且statement为deps的精确digest | list代替bytes、空proof、superset/subset/错VK拒绝 |
| WR06 / [D09](DESIGN.zh-CN.md#d09) | 两种mode的deps都必须等于真实交易依赖的排序去重并集 | peer声明合法但与tx不一致仍拒绝 |
| WR07 / [D09](DESIGN.zh-CN.md#d09) | 每wrapper最多16个去重SPHINCS及1个STARK依赖 | 16/17边界，reserved STARK仍拒绝而非因此被允许 |
| WR08 / [D09](DESIGN.zh-CN.md#d09) | mode1每秒一个wrapper覆盖本地全部active交易 | bounded-active窗口、空池无依赖、证明赶不上tick的行为按D10验收 |
| WR09 / [D09](DESIGN.zh-CN.md#d09) | mode0允许SPHINCS-only节点选择直接转发优化 | 默认mode1；显式mode0策略不得混入reserved STARK |
| WR10 / [D09](DESIGN.zh-CN.md#d09) | 已广播项可用hash减少流量但不改变交易身份 | 多peer不同known集、unknown ref、disconnect/reconnect、reorg |
| WR11 / [D09](DESIGN.zh-CN.md#d09) | wrapper/FOCIL/block统一使用同一原生aggregate proof格式 | 三条路径交叉原生verify，禁止复用通用tick模拟proof |
| WR12 / [D09](DESIGN.zh-CN.md#d09) | 不能把wrapper proof本身当交易验证/nonce/payer/费用通过 | crypto通过但EVM prefix不合法时不准入 |
| MP01 / [D10](DESIGN.zh-CN.md#d10) | 接收wrapper后先完成crypto及正常pool验证再原子发布 | 任一tx失败、验证超时、head改变时无半准入 |
| MP02 / [D10](DESIGN.zh-CN.md#d10) | included、same-sender nonce消费或其它expiry规则触发依赖裁剪 | 当前head包含、nonce替换、时间到期、state invalidation |
| MP03 / [D10](DESIGN.zh-CN.md#d10) | 每1000ms生成本轮准确mode1聚合并只发当前active快照 | 单job、tick合并、超时不发stale/superset proof |
| MP04 / [D10](DESIGN.zh-CN.md#d10) | 先复用上一轮自己的已验证aggregate | previous round复用，资源紧张不丢现有覆盖 |
| MP05 / [D10](DESIGN.zh-CN.md#d10) | 优先移除失效依赖，再合并peer aggregate | pending discard优先级高于新增tx |
| MP06 / [D10](DESIGN.zh-CN.md#d10) | peer aggregate按新增有效交易数量降序选择 | 重复/已有交易不能刷new-count；确定性tie-break |
| MP07 / [D10](DESIGN.zh-CN.md#d10) | 用户交易按priority fee降序，允许与peer aggregate交替 | 固定head准确effective fee与nonce/payer约束 |
| MP08 / [D10](DESIGN.zh-CN.md#d10) | 复用proof时去掉排除交易，但保留其它交易共享的claim | 引用计数2到1不prune，1到0再prune |
| MP09 / [D10](DESIGN.zh-CN.md#d10) | reorg后重新验证交易/证明覆盖，不能回放签名或重用XMSS叶 | journal恢复完整wire及已验proof，head generation CAS |
| LM01 / [D09](DESIGN.zh-CN.md#d09) | 每transaction最多16个去重SPHINCS、1个STARK依赖 | >16声明但<=16唯一依赖可准入；reserved scheme仍拒绝 |
| LM02 / [D09](DESIGN.zh-CN.md#d09) | 每wrapper同样执行去重后的scheme数量上限 | transaction各合法但并集17拒绝 |
| LM03 / [D09](DESIGN.zh-CN.md#d09) | 上述是mempool策略，不能误加为block共识上限 | block含>16合法依赖仍验收 |
| LM04 / [D09](DESIGN.zh-CN.md#d09) | 每帧256和每交易MAX_FRAMES64与gas限制独立存在 | 全重复数据也受帧/编码/gas限制 |
| LM05 / [D09](DESIGN.zh-CN.md#d09) | byte/CPU/并发/peer与proof引用预算单独限制DoS | 解码前限长、16child本地budget、压力和取消回收 |
| LM06 / [D09](DESIGN.zh-CN.md#d09) | 限制active集合而非广播遗漏active交易 | 17个独立claim同时到来明确resource refusal，不能悄悄只发前16 |

## activation

| ID / 设计 | 需求 | 必须具备的验收 |
| --- | --- | --- |
| BC01 / [D02](DESIGN.zh-CN.md#d02) | 新mode/header/payload字段必须显式fork激活 | public presets默认关闭，未激活拒绝mode5及额外字段 |
| BC02 / [D02](DESIGN.zh-CN.md#d02) | 普通交易行为不变，原私有mode3链解释不变 | 原vectors、trie/receipt/header roots、DB reopen和旧SDK证据不改 |
| BC03 / [D02](DESIGN.zh-CN.md#d02) | 不实现的节点拒绝新block/transaction，不能降级丢字段 | capability协商、旧peer、Engine unknown-field严格性 |
| BC04 / [D02](DESIGN.zh-CN.md#d02) | 激活需要EL+CL配置一致的network upgrade或独立genesis | 本项目选择新profile独立genesis，禁止原库更改profile |

## security

| ID / 设计 | 需求 | 必须具备的验收 |
| --- | --- | --- |
| TR01 / [D13](DESIGN.zh-CN.md#d13) | 依赖原生电路正确性，验证器soundness不能用unit stub证明 | pinned native正反控与独立实现、审计来源 |
| TR02 / [D13](DESIGN.zh-CN.md#d13) | header digest必须是电路实际hash；BLAKE2s当前、BLAKE3仅候选 | 两算法向量互不混淆，未评估不升级 |
| TR03 / [D13](DESIGN.zh-CN.md#d13) | 递归任意深度soundness与用户VK风险需要额外crypto审查 | 错VK、递归坏child、资源压力；不宣称有限测试等于形式化证明 |
| TR04 / [D13](DESIGN.zh-CN.md#d13) | signature key顺序及claim重放domain严格绑定 | chain/profile/signature hash不同的负例 |
| DS01 / [D13](DESIGN.zh-CN.md#d13) | 同时执行tx、wrapper、frame、gas所有界限 | 每项上限及组合攻击单独测试 |
| DS02 / [D13](DESIGN.zh-CN.md#d13) | 在分配/解析前限制wire和proof大小，hash前限制proof | 巨大RLP计数/递归深度/压缩bomb早拒绝 |
| DS03 / [D13](DESIGN.zh-CN.md#d13) | peer限速和CPU/内存预算不得改变共识validity | peer滥用降分；本地耗尽仍unavailable而非INVALID |
| DS04 / [D13](DESIGN.zh-CN.md#d13) | 避免开放无限证明队列，取消必须终止native进程并回收 | queue saturation、deadline、cancel、shutdown无goroutine/handle泄露 |
| DS05 / [D13](DESIGN.zh-CN.md#d13) | 评估PQ比ECDSA更高的实际DoS成本 | 有资源上限的真实签名/proof负载、tail latency和peak RSS |
| DS06 / [D13](DESIGN.zh-CN.md#d13) | 保留ERC7562/8141验证prefix策略，而非仅验crypto | 第三方storage、opcode与paymaster预留失效触发重验证 |

## context

| ID / 设计 | 需求 | 必须具备的验收 |
| --- | --- | --- |
| CTX01 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX02 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX03 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX04 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX05 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX06 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX07 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX08 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX09 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX10 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX11 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX12 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX13 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX14 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX15 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX16 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX17 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX18 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX19 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX20 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX21 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX22 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX23 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX24 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX25 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX26 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX27 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX28 / [D14](DESIGN.zh-CN.md#d14) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX29 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX30 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
| CTX31 / [D01](DESIGN.zh-CN.md#d01) | 保留并审阅该段的动机、说明、示例或法律/待定状态；不把非规范说明扩展成已激活功能。 | 源快照逐段覆盖；测试示例的规范冲突按D14显式处理。 |
