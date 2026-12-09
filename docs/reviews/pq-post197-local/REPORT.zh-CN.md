# PR197 合并后的支持情况与本地新 genesis

审阅主线：`1bb1315c36c4275282e65b741f07792846476065`。

## 支持结论

PR197 只合并设计与检查工具，`pkg/` 运行代码无变化；完整公开8288仍未实现。120项运行需求的逐项判断见 `requirement-review.json`，区分既有私有实现、可复用SDK组件和待开发路径，不能把它们全部标成通过或全部不存在。

离线实际调用当前Frame结构校验：mode5返回 `frame 0: invalid mode or flags`；新draft profile也被配置拒绝。probe未签名、未发送交易、未改变节点状态。原生mode0/mode1 wrapper、1000ms peer-known调度、FOCIL/attester、retained coverage builder消费仍未完整接通。8504 wrapper与通用STARK tick是保留实现，不能作为这些路径已接入的证明。

## 旧网暂停与新网身份

用户选择暂停旧保留网并创建全新genesis。旧网九个核心服务均exit0，无OOM；collector退出1，其file exporter关闭时报告ENOSPC，单独保留失败。旧EL/CL/Dora数据库和容器全部保留；两份最新签名历史完整clone并SHA校验，SQLite integrity均ok，signed_leaves分别330342/330409，各64个genesis绑定保留。

新目录：`/Users/fy/Projects/.eth2030-pq-post197-20261207-a`；project `eth2030-pq-d54913592d`；daemon `eth2030-pq`。现有主网络49080继续运行。新128个验证者使用新加密密钥，与两套旧网公钥集合不相交；CL genesis与EL header、state root、时间绑定校验通过。

配置为已实现的 `pq8288-87000095-sighash-v1`，从genesis激活私有PQC/PROOF/HASCLAIM聚合；不是尚未实现的公共mode5 profile。

| 组件 | 实际固定来源 |
| --- | --- |
| EL/独立聚合服务 | source1bb1315c，image93329cef；真实SDK17cb5cc6/protocol2 |
| CL/VC/lcli | sourced60a798a，image1e1352d3；与维护forketh2030 tip8b0baeb2源码树完全相同 |
| Dora | source33c2e3c9，image60940756，保留已验收导出与展示修复 |
| EL存储 | 三个独立Docker native volume；旧bind库不迁移、不覆盖 |

默认CL工作区0d4730eb不包含维护eth2030分支的全部接入，不能直接据默认HEAD构建替换；本次选择维护分支的完整已验收实现。

## 启动与验收

已启动独立聚合服务、三个EL/CL、两个VC、Dora及collector，已取得实际出块与最终确认。空库observer、真实服务生成proof与SDK攻击控制已通过；144笔收据/状态、重启历史及Dora最终检查的结果以下文及对应JSON为准。

| 本机入口 | 地址/端口 |
| --- | --- |
| Dora | http://127.0.0.1:51080 |
| EL1/2/3 | 51001 / 51011 / 51021 |
| CL1/2/3 | 51152 / 51252 / 51352 |
| 聚合服务 | 51488，认证HTTP；不公开token |

## 旧网恢复边界

恢复旧网前先正常停止本次新网VC及各服务，再使用旧目录原 `compose.json` 启动，保留原库、genesis及完整keys。不要再运行prepare、首次start或unused-key初始化。旧host-bind库冷启动可能很慢，不能套用新native-volume成绩；collector另查文件写入健康，其旧退出错误不改写成通过。

## 已完成的阶段验收

- 3EL/3CL、2VC、独立8288聚合服务、Dora、collector全部运行。空库EL3/CL3在主链已最终确认后加入，追上相同canonical链和最终检查点。
- gossipsub与生产重启后的announce-pull均取得真实聚合服务生成日志：proof SHA与链上canonical证明相符，而非只观察ready计数。两次均在三个EL执行真实SDK正向、篡改证明、改变claim控制。
- 生产重启命令总耗时21.3299秒；保留genesis、数据库、完整签名历史，并移除首次启动的初始化参数。这是整条重启命令耗时，不是隔离的EL加载基准，也不代表旧bind存储启动问题已解决。
- 新网12次、原主网6次独立健康采样均确认实际EL新鲜区块、非optimistic/非offline CL以及持续前进的最终性。
- 重启前后各一个实际区块的提议者签名独立计算SSZ header root、domain、signing root及XMSS叶索引后，使用固定真实SDK验证；两次正向和两项负向控制通过。所有共识签名继续由实际CL验证；这里不声称重新独立验证了全部attestation证明。
- 主线六个受影响Go包的race测试通过；56项devnet工具测试在正常及`-O`模式均通过。新镜像的完整EL/SDK构建成功，见日志SHA绑定。

启动时复现发送脚本的nonce竞态：读取nonce后，链可能导入新区块或reorg，随后RPC按新的nonce拒绝。修复仅在该特定拒绝且复读nonce确实改变时延后重试，记录`admission_deferred`；不计成功提交或收据。nonce未变、加密/策略错误和错误交易ID仍然失败。原失败采样保留，六项新增控制覆盖该修复。

## 运行观察与未关闭范围

这不是“零错误”的性能验收。共享主机/4核VM、6秒slot运行下，CL日志出现晚广播（约2.7–3.6秒）及VC请求不到PQ aggregate的CRIT；EL有构建取消/worker取消记录。证明服务也记录过失败请求。最终确认可前进并不消除这些时序问题，仍需单独剖析调度、聚合截止时间和资源竞争。

本次为128个genesis验证者，未部署合资格退出用的第129个验证者。固定工作负载包含私有预登记和未知公钥退出请求字节；不能把它解释成完成了最新公开登记/PoP或合资格验证者退出的全部规范验收。此前独立campaign的合资格退出证据继续保留。

公开8288的剩余开发继续按M1–M8推进：先接通mode5与精确gas/receipt/dependency规则，再完成原生摘要/VK绑定、完整Engine/CL保留、mode0/1 wrapper所有权与递归证明、实际peer-known/1000ms调度、FOCIL/attester以及builder覆盖消费。最新7805排除Frame，组合规则必须单独版本化；维护CL/EL的IL签名目前仍为BLS。`AGGREGATED_VK`、`DEPS_HASH`仍为草案TBD，不能杜撰为上游赋值；保留的0x11方案按最新规范继续拒绝。详细120项判断见本目录JSON。

## 本机查看、验证和生产重启

下面是已启动的本机独立网络；不要执行prepare、start或重新生成密钥来恢复它。

```bash
export DEVNET_ROOT=/Users/fy/Projects/.eth2030-pq-post197-20261207-a
export DEVNET_TOOLS=/Users/fy/Projects/eth2030-pq-local-acceptance/pkg/devnet/pq8288-genesis
export DEVNET_PY=/tmp/pq-replay-venv/bin/python
export DOCKER_CONFIG=/tmp/eth2030-pq-full-docker-config
export DOCKER_HOST=unix:///Users/fy/.colima/eth2030-pq/docker.sock
unset DOCKER_CONTEXT
"$DEVNET_PY" "$DEVNET_TOOLS/full_network.py" status --root "$DEVNET_ROOT"
curl -fsS -H 'Content-Type: application/json' --data '{"jsonrpc":"2.0","id":1,"method":"eth_getBlockByNumber","params":["finalized",false]}' http://127.0.0.1:51001
curl -fsS http://127.0.0.1:51152/eth/v1/beacon/states/head/finality_checkpoints
curl -fsS http://127.0.0.1:51352/eth/v1/node/syncing
"$DEVNET_PY" "$DEVNET_TOOLS/full_acceptance.py" --root "$DEVNET_ROOT"
```

浏览器入口为 http://127.0.0.1:51080/pqc 。EL为51001/51011/51021；CL为51152/51252/51352；独立聚合服务51488需要内部认证（无认证readyz返回401正常），不要向浏览器暴露token或JWT。

计划维护时先停止自己拥有的监控/发送任务并确认退出，再运行：

```bash
"$DEVNET_PY" "$DEVNET_TOOLS/full_network.py" restart --root "$DEVNET_ROOT" --transport announce-pull
"$DEVNET_PY" "$DEVNET_TOOLS/full_network.py" status --root "$DEVNET_ROOT"
```

重启流程先正常停止签名者并完整备份两份目录，再恢复已有EL/CL/VC；不能添加`--initialize-unused-pq-keys`或`--init-slashing-protection`。完整的新机器编译、创建新genesis、启动及每步验证见 [独立网络运维文档](../../operations/our-pq-devnet.zh-CN.md)。

旧保留网目录`/Users/fy/Projects/.eth2030-pq-full-20261206-b`保持暂停；新网使用同一个`eth2030-pq` daemon，不能同时恢复占满RAM。旧网最新397个签名目录文件与暂停时清单逐项相同，所有数据库/容器仍保留。旧collector退出1/ENOSPC是独立故障，严格cold-resume会拒绝它；不能假造exit0或跳过检查。恢复旧网前需先正常停止并备份新网，处理旧collector故障，再按原网络身份和完整历史恢复。现有49080主网始终保留运行。

## 最终本机验收结果

完整原脚本通过：3EL各144笔相同成功且最终确认的收据，3个钱包nonce各48，54个实际工作负载区块（53个链上聚合、1个完整内联签名），CL保留历史、私有请求、状态、header和trie均逐项验证。真实SDK按唯一聚合区块执行正向、坏proof、改claim控制；内联块单独验证完整原始签名。没有将内联块计成聚合。

两份签名历史分别从1306/1276条增长至3896/3880条；旧leaf/root集合全部保留、各64个genesis绑定未变，冲突leaf绑定为0。两套完整目录各197文件冷备份逐项SHA相同。在线读取遇锁的失败保留，最终使用签名者正常停止后的可靠冷读取。一次维护期间并行触发的验收因严格running-signer检查而失败，原日志保留；维护结束后完整重跑通过，没有降低检查。

Dora发现并修复提前查询pending交易后缓存30分钟的真实缺陷：同一overview URL原先仅有零root，而新frames标签已经正确。新source65855a49/imageb10f7960保留全部既有实现，未最终确认/未绑定实际root的视图最多缓存5秒，并升级cache key使旧v2条目失效。旧Dora正常exit0，SQLite及Pebble完整目录30文件冷备份哈希一致，保留241条inclusion及280条slot记录，仅更新本次新网Dora。

修复后全部144个交易详情链接实际canonical证明；公开分析覆盖54个canonical载荷、8359424字节聚合证明、6个保留的losing载荷。128个validator公钥/VRF/export、144笔canonical fee、97条孤块inclusion以及3个余额均一致。3条历史索引payload状态提示为orphaned但EL为canonical，页面和报告明确区分二者，未重写历史。原生SDK证明验收与Dora只读哈希核对分别留证。

枚举117个注册GET面，实际请求821次；无transport、JSON或template错误。参数缺失/故意坏参数的400以及未启用的attester/提交/外部tracing功能404完整列在dora-surfaces.json，不能声称821次均200或所有可选Dora功能已启用。此前使用退役slot363的首轮扫描也保留在/tmp；最终driver使用实际finalized slot。

Dora完整Go race/vet、7项主题和5项审计工具控制通过，EL构建和六包race、56项正常/优化工具控制通过。新网后续6次健康采样再次确认持续EL出块和最终性。浏览器检查PQC、交易、slot、验证者列表/详情，最后保留在新网PQC页面。最终提交的GitHub检查与PR链接以交付记录为准。

最终CI首轮发现验收登记保存旧runbook哈希，另有主线52732ee3更新export checker后遗留旧哈希。网站完整构建和导出检查通过，178项登记控制正常/优化均通过；重新执行11个必需原生包（3680个通过、60个mandatory consumer全部通过），使用原checker从真实JSON日志生成E记录，随后更新A绑定。六项原有外部snapshot/Track4/Kurtosis/显式故障诊断因未提供专门输入维持原opt-in状态，未新增或修改skip，也不计作该外部campaign验收。历史源、旧哈希和qualification保留，不改检查器或预期共识根。详见ci-artifact-refresh.json；最终head会重跑所有适用CI。
