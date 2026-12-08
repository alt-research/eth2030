# 2026-12-08：PQ780d3d1f 完整节点计划

本文件替代97ce1a2d补充中的当前实施目标。历史补充、旧SDK、旧私有聚合、
旧BLS/PQ2404类型及其预期根值保留。这里只规划我们自己的独立8288/PQC网络；
完整实现和组件检查闭环以前，不启动新的持久devnet，不提交review-ready PR。

后续 producer/PQ IL 的分项门槛和新一轮组件结果见
[SDK0.22 producer 与 PQ IL/builder 剩余接入门槛](SDK022-PRODUCER-PQ-IL-GATES.zh-CN.md)。
该补充不会把组件通过标为完整 devnet 通过。

## 最新来源和边界

- EIP8288仍固定为`7188434ff8a816c192663fb8b150ae344ad52fa3`。
- [consensus-specs pq](https://github.com/ethereum/consensus-specs/tree/780d3d1f6f2d70e54adf277ae124a53b95011bc2/specs/_features/pq)
  最新为`780d3d1f6f2d70e54adf277ae124a53b95011bc2`，比97ce1a2d又新增10个提交。
  已下载完整固定源码，并与此前19份规范/配置/测试的SHA256逐份核对。
- [SDK0.22](https://github.com/leanEthereum/leanVM/tree/9d84a9bf3f07f812c6ad7b7126787defa8db61f4)
  固定为`9d84a9bf3f07f812c6ad7b7126787defa8db61f4`，聚合protocol5、XMSS签名1556bytes。
- PTC主网从97ce计划中的128更新为32，minimal为8；旧512/16窗口与其阈值不能原位改写。
- 新CL profile为`eip8288-7188434f-pq780d3d1f-v1`，私有genesis fork version为
  `0x82880003`。旧`0x82880001/02`及其历史不被重新解释。EL保留独立的
  `eip8288-7188434f-leanvm022-v1`身份；配对启动材料必须明确记录两侧profile。
- `AGGREGATED_VK`/`DEPS_HASH`仍是上游TBD，0x11仍保留且无效。固定SDK/VK及
  已批准的signature-hash交易身份属于显式私有genesis组合规则，不宣称官方分配。

## 已完成的组件基础

CL增加了独立Pq022类型和追加式存储selector。1556-byte签名、32/8 PTC窗口、
当前实际fork的计票阈值、空attestation块必须空proof、单持久子网分配及低成本
slashing检查均已有组件控制。PTC多数票为主网17票、minimal5票；本地尚未取得
payload时，不能仅凭PTC投票宣称本地payload可用。

未修改的最新pyspec生成52份完整容器/状态/块向量，同时交叉验证独立Python
stdlib的固定容器和PTC向量。Rust检查完整编码、双层digest、直接/缓存根值、
显式fork解码，以及body裁剪后的新签名和8288证明恢复。原有预期根值不变。

真实SDK0.22 backend已加入。它验证实际签名携带的叶，能够直接证明、递归合并，
并拒绝旧2404-byte witness、reference拼接证明及真实旧SDK证明。旧backend保持
独立固定。新genesis节点必须选择protocol5原生backend；reference编码不构成
该genesis的兼容共识配置。完整producer和网络路径尚未因此自动完成。

组件已通过types442+21、proto_array43、prover15及focused genesis6/transition3，
并通过两份独立oracle检查。完整可执行程序构建、所有原始回归、producer、
网络和最终CI仍须按下列门槛验收，不能把这些组件数字当成完整devnet通过。

## 关闭顺序与验收条件

| 阶段 | 必须交付 | 实际验收条件 |
| --- | --- | --- |
| P0-A：完整CL构建/上下文 | 完整Lighthouse binary、最新API/gossip/RPC fork上下文、实际消息长度与单子网规则 | 新格式1556不能落入旧2404/BLS解码；旧上下文及固定根值全部保留；真实编译/链接和所有适用检查通过 |
| P0-B：producer与恢复 | 新缓存/keystore/新genesis密钥工具、所有职责共享SDK0.22 allocator、独立持久恢复fence | 预留先提交，独立fence在SDK签名前单调推进；并发/重试/fsync失败/进程重启/部分与完整回滚/范围耗尽全部控制；缺失历史拒绝fresh初始化 |
| P0-C：CL聚合与出块 | 新SingleAttestation签名池、真实证明准备/合并、proposer/PTC/preferences/bid/envelope生产和验证 | 相同私有genesis下真实1556签名和protocol5 proof经过HTTP、gossip、block、Engine、存储恢复；无旧backend回退；无attestation时proof必须为空 |
| P0-D：PQ IL与builder | 单独的proof-aware SSZ、真实committee/domain/dependent root/新forkdigest、签名与self-contained证明、attester及mandatory集合 | 声明完整验证不受mempool16限制；验证后再做资格/mandatory判断；错误committee/domain/签名/证明/依赖/材料不可用均正确区分；保留旧BLS IL |
| P0-E：CL/EL闭环 | IL真实beacon gossip/RPC/Engine创建、接收、历史恢复；builder最终集合与EL登记/PoP | direct、recursive、aggregate-only、17依赖IL与混合来源经exact keep merge/prune回放；SDK0.22合约/VM桥单独版本化，不覆盖旧bytecode；真实登记/退出/PoP及恶意输入通过正负验收 |
| P1-A：调度与恢复 | queued/includable、own/prune优先、peer新增贡献、priority fee、expiry/reorg/WS及资源预算 | 正确集合与相同根；1000ms冷/变化轮次单独测量，missed round不计通过；worker不可用不得变成共识INVALID |
| P1-B：展示和运维 | Dora全页面及我们自己的编译、genesis、EL/CL/VC/8288聚合服务/Dora启动与验证文档 | 页面明确profile/SDK/实际证明来源/IL/round/worker/验证与历史状态；步骤都有验证命令；旧网络和密钥历史不丢失 |
| 最后：完整独立网络/CI/PR | 所有前述缺口关闭后新genesis完整campaign，最终source-bound证据 | 真实PQC签名、8288钱包状态变化、负例、跨节点、重启、observer/history/reorg和Dora均通过，再通过最终提交全部适用CI，提交英文PR |

叶索引的两条规则必须分清：最新共识接受签名携带的合法叶，aggregate statement
只含key/message；不能把旧slot-derived leaf或其溢出条件强加给新fork。诚实签名器
则必须使用**已持久预留的实际叶**，签后核验其一致性。外部最低高水位只是输入
基础；producer还必须实现独立fence的持久推进，不能仅凭同一份可回滚DB证明历史完整。

## 运行顺序

旧4套网络已经清理，密钥、8份签名数据库和1091841条叶预留及冷备均保留。
新网络必须生成全新密钥、独立genesis和恢复fence；不得重新利用旧网络的叶空间。
目前不启动新的完整网络。所有最终验收标志仍为false；本文不会把尚未执行的
完整节点或CI检查写成通过。
