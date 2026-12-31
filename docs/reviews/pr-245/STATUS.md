# ETH2030 C++ website review

Reviewed [PR 245](https://github.com/alt-research/eth2030/pull/245) on 31 December 2026 for [issue 244](https://github.com/alt-research/eth2030/issues/244). The branch starts at `5a07d468`, the merge of [PR 243](https://github.com/alt-research/eth2030/pull/243). The work covers the website only.

## Scope

Go remains the default. C++ has a static overview, EIP tracker and details, roadmap, post-quantum notes, terms and privacy under `/cpp/`. Blood and C++ use the same two-client layout. Search loads an index for the selected implementation. Equivalent sections and compatible filters survive a switch. A missing C++ counterpart opens the destination overview and preserves the original link for the return trip. The [maintenance guide](../../../site/README.md#maintain-c) explains how to refresh both clients.

## Source review

| Client | Reviewed snapshot | Coverage |
| --- | --- | --- |
| eth-cpp | [Execution](https://github.com/alt-research/eth-cpp/tree/fdb9dd69d0540a56cdd153268cb94d0b49fc7d28) | 11 proposals. C++23, CMake and CTest. No license file at the repository root in this snapshot. |
| eth-cl-cpp | [Consensus](https://github.com/alt-research/eth-cl-cpp/tree/7231fc5ddfa6e4b6d7ffc396e3109fe7394e38e5) | 9 proposals. C++20 and Make. Checkpoint replay and a disposable-key test attester. |

The [20 client records](../../../site/src/data/cppCatalogue.ts) cover 16 proposals. EIP-7594, EIP-7805, EIP-8282 and EIP-8483 have separate execution and consensus records. EIP-7805 covers Engine handling only. Live inclusion-list enforcement remains unverified.

Reviewed the repository's [EIP snapshot](https://github.com/ethereum/EIPs/tree/ade9e9cab7e148bba4cd293f916a4a189cd7a8aa/EIPS) and [consensus snapshot](https://github.com/ethereum/consensus-specs/tree/d2021d2719235f0df4726a1d330502cb15aa8ea3/specs), with [later proposals](https://github.com/ethereum/EIPs/tree/7e9692c7af4ce1a83de5d62e9716bac94f24c732/EIPS) and [Izar rules](https://github.com/ethereum/consensus-specs/tree/f6c5571616b2e22b1975a7da6757a026f909c49b/specs/izar) for the newer work. The Hegotá devnet 1 frame path uses RLP before the [EIP-8141 SSZ revision](https://github.com/ethereum/EIPs/blob/7e9692c7af4ce1a83de5d62e9716bac94f24c732/EIPS/eip-8141.md?plain=1#L452-L478). The [devnet genesis](https://github.com/ethpandaops/ethereum-devnets/blob/4d5921e0eba8378b0de957a87b760f318d22498c/networks/hegota/devnet-1/config/network-config/genesis.json#L904-L913) and [later EIP-8483 draft](https://github.com/ethereum/EIPs/blob/7e9692c7af4ce1a83de5d62e9716bac94f24c732/EIPS/eip-8483.md?plain=1#L48-L62) use different registration addresses.

## Evidence boundaries

- The [Hegotá log](https://github.com/alt-research/eth-cl-cpp/blob/7231fc5ddfa6e4b6d7ffc396e3109fe7394e38e5/docs/results/hegota-1-paired.jsonl) spans 19 contiguous ranges through slot 2,624. The later check at slot 7,488 ran without eth-cpp.
- The [paired Orb replay](https://github.com/alt-research/eth-cl-cpp/blob/7231fc5ddfa6e4b6d7ffc396e3109fe7394e38e5/docs/ORBIT.md?plain=1#L357-L419) covers 416 blocks in seven ranges. The [execution-only history](https://github.com/alt-research/eth-cpp/blob/fdb9dd69d0540a56cdd153268cb94d0b49fc7d28/docs/orbit.md) reached block 18,438. The two mainnet reports cover archive recovery and stateless comparison. None establishes independent continuous sync.
- The [execution report](https://github.com/alt-research/eth-cpp/blob/fdb9dd69d0540a56cdd153268cb94d0b49fc7d28/docs/linux-2660671.json) counts 925,991 runs per backend at `26606715` across overlapping releases. Four of 81 Besu comparisons still differed. The [consensus runs](https://github.com/alt-research/eth-cl-cpp/blob/7231fc5ddfa6e4b6d7ffc396e3109fe7394e38e5/docs/CONFORMANCE.md) count 97,952 cases per host. The only individually attributed counts are 8,456 frame cases for EIP-8141, 38 slashing history cases for EIP-3076 and 512 deposit snapshots for EIP-4881.
- The website uses upstream reports. This review checked their sources and recalculated counts without building the C++ clients or repeating their network runs.

## Local verification

- Node 22.24.0 passed the tracker check across 454 paths, 63 unit tests, TypeScript checks, the production build and export validation. The build generated 456 static outputs. The sitemap includes 22 canonical C++ pages among 345 URLs.
- The optional source scripts checked 70 C++ links and 46 Blood links against local archives, including code ranges, report files and README commands.
- The local HTTP server returned 200 for all 471 exported directory pages, including the 22 C++ pages and one alias. An unknown C++ detail returned 404.
- Chrome covered scripts enabled, delayed and disabled, keyboard search, history, compatible filters, fallback links and anchor clearance. Both themes passed at 320, 390, 640, 768, 1024 and 1280 pixels.

## C++ homepage artwork

The new [SVG processor](../../../site/src/components/CppProcessor.tsx) frames the Ethereum crystal with an open C-shaped circuit. The two raised plus signs represent the execution and consensus clients. A signal runs around the rim, then the keys light up in sequence. The static frame keeps the C++ silhouette and appears in the [social card](../../../site/public/og-cpp.png).

The export check verifies the C++ board and both keys. Chrome checks cover reduced motion, the staggered highlights and the shared pause control. At a 1280-pixel viewport with reduced motion, the Go, Rattle and Blood illustration captures were byte-for-byte identical to the previous revision.

## Previews

[Desktop overview](previews/cpp-1280-dark.png), [mobile overview](previews/cpp-390-light.png), [tracker](previews/cpp-tracker-390-dark.png) and [EIP-8483 detail](previews/cpp-evidence-390-light.png).
