# Progress against the merged PQ devnet plan

PR #181's [development sequence](../../plans/pq-devnet-2026-12-04/DEVELOPMENT_AND_DEMOS.md)
and [catalog](../../plans/pq-devnet-2026-12-04/README.md) are frozen planning and
acceptance inventories. This implementation supplies new native evidence; it
does not rewrite those original observations or promote their `not_run` cases.

| Package | Delivered or remaining boundary |
| --- | --- |
| R1 / D1 native authorization | #180 delivers selected c7dc1a49 PROOF/HASCLAIM across the node. |
| R2 / D1 adoption | #182 adds selected 8e888ebe deferred adoption authority, BAL last-write rules, same-index protocol transaction scopes, pool controls, native two-node lifecycle, snap code completion and real PQ wallet upgrade/restart authorization. |
| R2 selected combinations | Latest PROOF + keyed/recent-root/ASSERT/SSZ still needs its own selected representation/rules. The base-Frame ASSERT/adoption test does not activate PROOF/ASSERT. |
| R0 / D0 network authority | Source pins for this private experiment are explicit; an official target release, complete launch/genesis/fixtures/images and independent network admission remain separate. |
| R3 / D1 final user lifecycle | P-256 migration/recovery and a real PQ wallet upgrade are tested paths. They do not establish a complete legacy-EOA-to-PQ asset/application demo with independent EL/CL finality. |
| R5/R6 / D2 aggregation | Existing signer/aggregation/pruning components remain reusable. Identity/stripping/transport gates and full node/network integration remain open. |
| R4/R7 / D3-D5 | PQ-CL duties/registration, selected PQ DC and PQ DA require companion implementations and their own pinned statements and network evidence. |
| D6 applications and operations | No ERC20/NFT/DEX ecosystem driver or full combined-network soak is qualified by these storage-contract/native unit tests. |

Continue with the D0 manifest/authority and D1 user-facing signing/application
path for an explicitly selected network. Add independent client/finality bindings
before claiming the account demonstration complete. Keep aggregate/PQ-CL/DC/DA
work behind their own normative decisions; no source lock or missing-proof rule
is silently inferred by this PR.
