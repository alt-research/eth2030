# Roadmap evidence review for [#214](https://github.com/alt-research/eth2030/issues/214)

[PR #230](https://github.com/alt-research/eth2030/pull/230) was rebased onto `c4b7c49e` after [#228](https://github.com/alt-research/eth2030/pull/228) merged on 23 December 2026. All 44 audited page IDs remain available.

## Scope and evidence

- The [22 December EIP-7773 snapshot](https://github.com/ethereum/EIPs/blob/255a0b123e449404e1fa8c732cd14a5afda3ca2b/EIPS/eip-7773.md) retains 20 scheduled core EIPs. All 20 headers read Last Call. EIPs 7864, 7999 and 8079 remain Draft. The tracker links to canonical specifications and dated headers.
- The [network announcement](https://blog.ethereum.org/2026/12/01/glamsterdam-hoodi-reschedule) and [mainnet configuration](https://github.com/ethereum/consensus-specs/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/configs/mainnet.yaml#L60) supply activation information. [ACDC #194](https://github.com/ethereum/pm/blob/master/.github/ACDbot/artifacts/acdc/2026-12-22_194/tldr.json) selected EIP-8560 separately and chose PQ Orbit as the interim Izar headliner.
- The implementation labels retain the scope of the [execution tests](../glamsterdam-postmerge-20261121/RESULTS.json) and [companion client record](../remaining-20261123/CURRENT_STATE.json). This site review does not qualify the client against the December specification changes.
- The [gas target review](https://github.com/alt-research/eth2030/pull/230#discussion_r5029305019) checked the [Gloas mainnet schedule](https://github.com/ethereum/consensus-specs/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/configs/mainnet.yaml#L269-L271) and the merged configurations for [Lodestar](https://github.com/ChainSafe/lodestar/pull/11188), [Prysm](https://github.com/OffchainLabs/prysm/pull/18084) and [Teku](https://github.com/Consensys-Incorporated/teku/pull/11993). The 200M default follows informational [EIP-8261](https://eips.ethereum.org/EIPS/eip-8261). The core count stays at 20, including state creation and access repricing under EIPs 8037 and 8038.

## Research placement

The [14 December drawing](https://strawmap.org/) and [change log](https://pq.ethereum.org/updates/) move the PQAI L1 goal to Izar. The [transition plan](https://pq.ethereum.org/plan/) describes the dependencies on consensus design and leanVM. The estimates apply to mapped research only.

| Group | Audited pages | Placement |
| --- | ---: | --- |
| Izar | 3 | Attestations, data sampling and Frame aggregation |
| J* | 5 | Binary tree, purges, older decoupling research, blob reconstruction and partial state |
| K* | 8 | Fees, issuance, payload sampling, precompiles, leanCL, mandatory proofs, decentralized state and blob transaction removal |
| L* | 6 | Networking, rollups, finality, role separation, cleanup and consensus proofs |
| Unassigned prototypes | 2 | The local leanVM experiment and standalone type 0x07 signer differ from the H* research targets. They remain outside the seven scheduled Hegotá rows. |

## Local verification

- Compared the 44 original IDs with the exported inventory and checked all 23 numbered titles, statuses and canonical links against the pinned EIPs.
- Site build, 33 Node tests and static export checks passed. The path verifier found all 454 referenced paths. The existing EIP-7885 matrix note remains outside this audit.
- Chrome checked both themes at 320, 375, 768, 1024 and 1440 pixels, including search, filters, fragment jumps and remaining work. All 44 detail pages passed layout and return-link checks at 320 and 1440 pixels in both themes.
- `go build ./...` passed in `pkg`. Selected prototype tests passed in rollup, VOPS, reconstruction, sampling, post-quantum blob and attestation packages, consensus cleanup, Frame execution, proofs and zkVM.
