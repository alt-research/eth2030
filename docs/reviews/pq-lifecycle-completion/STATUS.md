# PQ completion campaign status

Started December 4, 2026 (Asia/Shanghai) on merged PR #182.
The D0–D6 catalog remains an obligation inventory, not preexisting pass evidence.
Current work verifies upstream authority and implements the remaining native
account lifecycle before connecting selected aggregation/network interfaces.
Undefined upstream consensus/proof combinations require explicit source closure;
they are not filled in with local consensus defaults.

The new immutable leanSPHINCS primary/recovery wallet, one-way EOA migration
bootstrap and storage-free PQ sponsor are implemented. The real native campaign
passes ten sequential stages: legacy ERC-20 deployment/holdings, same-address
migration and old-key rejection, PQ ETH/token payments, approve/spend/revoke,
atomic business rollback and fees, rotation and revoked-key rejection, two-node
restart/recovery, invalid rotation with fees, zero-ETH sponsored token payment
and exact-byte reorg reinclusion with asset/authority rollback. Both nodes use
actual HTTP, pool, builder, execution, Engine forkchoice and disk databases.
This is EL acceptance; independently signed CL finality remains outstanding.

The fork CL is `jiayaoqijia/lighthouse:eth2030` at `e021d1bb`. Its upstream
`sigp/lighthouse:pq-devnet-2` candidate is `4c2f2166`; an in-memory merge reports
22 conflicts. Integration is being prepared in the independent sibling repo.
