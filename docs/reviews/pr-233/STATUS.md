# Izar scope review for [#229](https://github.com/alt-research/eth2030/issues/229)

[PR #233](https://github.com/alt-research/eth2030/pull/233) was rebased and verified on 23 December 2026 against `9d5c76d3`, the merge of [#230](https://github.com/alt-research/eth2030/pull/230) into master. This change updates the tracker and site only.

## Decisions and local evidence

- [ACDC #194](https://github.com/ethereum/pm/blob/master/.github/ACDbot/artifacts/acdc/2026-12-22_194/tldr.json) selected [EIP-8558](https://github.com/ethereum/EIPs/blob/255a0b123e449404e1fa8c732cd14a5afda3ca2b/EIPS/eip-8558.md) for inclusion. The proposal is Draft. The [consensus integration](https://github.com/ethereum/consensus-specs/pull/6044) merged, and the [mainnet epoch](https://github.com/ethereum/consensus-specs/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/configs/mainnet.yaml#L64-L66) remains unset.
- Izar has one scheduled entry and zero Complete labels. The local key registration and Dilithium attestation tests do not exercise Orbit committee selection, individual leanXMSS votes or the fork transition. EIP-8558 therefore carries the Planned implementation label.
- The [fork logic](https://github.com/ethereum/consensus-specs/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/specs/izar/fork.md) and [execution requests](https://github.com/ethereum/consensus-specs/blob/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/specs/izar/beacon-chain.md#executionrequests) describe transition work. The [pending consolidation chain change](https://github.com/ethereum/consensus-specs/pull/6039) was open at review time.
- [Pectra](https://eips.ethereum.org/EIPS/eip-7600) includes EIPs 7251 and 7549. Unassigned prototypes remain searchable under long-term research. The [draft Orbit path](https://pq.ethereum.org/plan/) places leanSPHINCS transaction aggregation after Izar. EIP-8288 is a J* candidate dependent on leanVM, with no confirmed mainnet date. Hegotá retains EIP-8141.

## Verification

The site production build, all 35 Node tests, static export checks and the tracker path audit passed. Chrome checks covered the existing Izar fragment, preview and detail navigation, search, filters and remaining work in both themes at 320, 375, 768, 1024 and 1440 pixels. The Go build and selected EIP-8288 tests in `core/types` and `core/vm` passed.
