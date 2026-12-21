# 2026-12-08：最新 PQ 与 8288 完整节点接入补充

> Superseded for current implementation by [PQ_780D3D1F_ADDENDUM.zh-CN.md](PQ_780D3D1F_ADDENDUM.zh-CN.md). Preserved below as historical evidence.
本补充更新 M6/M8 实现计划，不是完成验收记录。EIP-8288 最新修改仍为
`7188434ff8a816c192663fb8b150ae344ad52fa3`，其 `AGGREGATED_VK` 和
`DEPS_HASH` 仍未分配。独立网络继续显式使用项目已固定的 SDK0.22/VK/digest；
旧私有 protocol1 聚合实现及历史不能被此实现覆盖。

## 新发现的上游变化

2026-12-08重新查询的 consensus-specs `pq` 为
[`97ce1a2d340024498c9f22fa02a6830f9211c41e`](https://github.com/ethereum/consensus-specs/commit/97ce1a2d340024498c9f22fa02a6830f9211c41e)。
相对维护中的 `fe2a31bd`，该分支新增四个提交。已检查其规范 diff；
继续实施前还须逐行阅读新完整文件、独立执行其测试并保存固定输入。

| 变更 | 对当前代码的影响 | 验收要求 |
| --- | --- | --- |
| Python SDK0.19→0.22、XMSS2404→1556bytes | CL现有固定数组、SSZ签名容器、旧登记验证器不能直接复用 | 新旧类型/codec隔离，真实SDK签署/验证，原根值向量不改 |
| 固定slot/职责叶分区→显式leaf参数和持久化counter | 旧offset5的PQ IL方案撤回；新profile不能强制slot推导的leaf | 全职责key级原子预留；实际签名携带leaf与调用参数一致；32-bit范围/耗尽/崩溃/回退/并发测试 |
| PTC_SIZE_PQ主网128、minimal8 | 当前继承旧PTC长度的状态、投票位图、阈值不能宣称最新PQ | 新schema独立genesis向量；committee、SSZ、投票阈值、历史pre-fork语义验证 |
| 聚合消息和bid最大字节数减少848bytes | gossip/HTTP/RPC上界需按schema选用 | 满容量positive及超限negative，保留旧上界 |
| PTC投票方法及eip8453相关接口变化 | 不能只改签名长度或genesis配置 | 实际producer/attester/forkchoice和paired Engine测试 |

## 实施顺序

1. **完成当前mode5接入基础并保全旧实现。** 真实EL/RPC/cold recovery、
   CL profile-selected header hashing、真实RLPx all-active广播与引用恢复均已有
   本地测试。每秒tick不等于每秒证明完成，错过轮次必须可观察；完整性能门槛未关闭。
2. **锁定最新PQ签名和schema边界。** 阅读固定commit的完整PQ文件及SDK公开API，
   独立生成1556-byte签名和真实leaf的正负向量。当前2404-byte container不在原位改写；
   新revision必须有独立类型、fork/schema选择和存储身份，防止改旧测试根值来适配新代码。
3. **持久化counter贯穿签名职责。** 生成新genesis的新key；登记/PoP、proposal、
   attestations、aggregation、PTC、preferences、builder bid/envelope及IL共享key历史。
   先提交预留再签名，失败也不回收叶；恢复要校验profile/genesis/key和完整高水位。
   旧SDK历史、旧leaf策略和旧网络keys原样保留。
4. **PQ IL自包含证明和真实beacon transport。** 单独验证IL的全部交易声明和准确
   aggregate statement，不借用mempool16依赖限制；新proof-aware SSZ边界与1556-byte
   XMSS签名绑定整个消息。经真实committee/domain、gossip和Engine adapter接入attester。
   仅显式新profile解除无blob mode5 Frame的7805排除，保留其它FOCIL规则。
5. **Builder最终集合闭环。** 同时消费direct wrapper、aggregate-only wrapper、
   authenticated IL；不可从缺失的原始签名伪造材料。全IL证明先验证，后state/mandatory
   判定；最终exact keep执行merge/prune，输出proof/header/Engine历史材料。
   worker不可用保持availability错误，不能放宽mandatory约束或认定INVALID。
6. **外置8288聚合服务和本机新genesis。** 新服务与旧protocol1服务分别部署、认证、
   固定二进制/SDK/VK并本地重验输出。旧4套网络已清理并完整保留密钥、签名历史和冷备；当前没有运行中的持久devnet。
   新网络必须EL/CL/VC/prover/Dora全部推进，真实stored-key零message钱包能改变状态，
   覆盖direct/recursive/IL、恶意proof、重启/历史/observer及Dora数据核对。
7. **最后交付门槛。** 正常、race、原生SDK、原根值、完整CL/build及source-bound
   evidence检查全部通过，再运行最终提交的全部CI；满足后提交英文PR。阶段commit或
   536项CL组件测试通过均不能代替完整devnet/CI验收。

最新规范来源：
[PQ beacon chain](https://github.com/ethereum/consensus-specs/blob/97ce1a2d340024498c9f22fa02a6830f9211c41e/specs/_features/pq/beacon-chain.md)、
[validator](https://github.com/ethereum/consensus-specs/blob/97ce1a2d340024498c9f22fa02a6830f9211c41e/specs/_features/pq/validator.md)、
[builder](https://github.com/ethereum/consensus-specs/blob/97ce1a2d340024498c9f22fa02a6830f9211c41e/specs/_features/pq/builder.md)、
[fork choice](https://github.com/ethereum/consensus-specs/blob/97ce1a2d340024498c9f22fa02a6830f9211c41e/specs/_features/pq/fork-choice.md)、
[fork](https://github.com/ethereum/consensus-specs/blob/97ce1a2d340024498c9f22fa02a6830f9211c41e/specs/_features/pq/fork.md)。

## SDK0.22 与钱包组件检查点（2026-12-08）

CL `96356206a` 已加入独立1556-byte真实XMSS、官方KAT/SSZ负例、
明确pruned key范围及认证cache，并把持久化counter接到提交后才调用的
真实签名adapter。block/attestation保留同事务slashability检查；其它职责
共享key级counter和精确重试绑定。57+2项slashing、15项XMSS、旧fake
构建下3项新真实密码学测试及独立双SDK pin突变检查通过，五个主CL包
cargo check通过。新签名schema/PTC/fork选择及producer调用仍未完成。

EL新增独立mode5存储公钥钱包runtime，保留旧HASCLAIM原字节。真实SDK
对实际交易签名哈希签署，direct wrapper与aggregate block proof均验证，
认证轮换和区块证明回放state root一致；另有公钥双半部替换、显式message、
无声明及未授权轮换负例。生产密钥工具、完整网络与最终CI仍是开放门槛。

## 轮次输入顺序检查点

已在真实dep5 peer入口标记不可由RLP/RPC指定的本地provenance，原交易与
wrapper字节不变。轮次先保留上轮可用claim（exact keep裁剪过期项），再
按新增active交易贡献动态选择peer来源，最后按用户priority fee选择材料。
每个来源须增加至少一个所需claim，重复claim不再重复传签名/child；完整
active交易ID集合没有裁掉。来源标记不作持久化密码学权威，冷恢复重新验签
后按普通来源调度。完整queued/includable、reorg/expiry与1000ms性能门槛
仍开放；单纯每秒tick和这些组件排序测试不能关闭最终M5。
