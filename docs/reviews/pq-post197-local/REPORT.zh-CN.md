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

已启动独立聚合服务、EL1/2、CL1/2、两个VC、Dora及collector。genesis前HTTP/peer就绪不等于已出块。最终确认、空库observer、真实服务生成proof、SDK攻击控制、144笔收据/状态和Dora检查将在完成后附上实际记录。

| 本机入口 | 地址/端口 |
| --- | --- |
| Dora | http://127.0.0.1:51080 |
| EL1/2/3 | 51001 / 51011 / 51021 |
| CL1/2/3 | 51152 / 51252 / 51352 |
| 聚合服务 | 51488，认证HTTP；不公开token |

## 旧网恢复边界

恢复旧网前先正常停止本次新网VC及各服务，再使用旧目录原 `compose.json` 启动，保留原库、genesis及完整keys。不要再运行prepare、首次start或unused-key初始化。旧host-bind库冷启动可能很慢，不能套用新native-volume成绩；collector另查文件写入健康，其旧退出错误不改写成通过。
