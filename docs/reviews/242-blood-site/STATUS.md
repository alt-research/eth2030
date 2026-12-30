# ETH2030 Blood website review

Reviewed on 30 December 2026 for [issue 242](https://github.com/alt-research/eth2030/issues/242). The branch starts at `232252ac`, the merge of [PR 241](https://github.com/alt-research/eth2030/pull/241). The change covers the website only.

## Scope

The selector opens a static Go, Rattle or Blood document. With JavaScript enabled, equivalent pages keep their sections, search terms and matching client filters. Switching to or from Blood without a matching section opens the selected overview with a notice and a link back through the selector. Without JavaScript, the exported links still open the corresponding page or the overview with the notice.

The [maintenance guide](../../../site/README.md#maintain-blood) covers client links, builds, evidence, catalogue updates and regression commands.

## Source review

| Client | Sources | Reviewed scope |
| --- | --- | --- |
| eth-blood | [README](https://github.com/alt-research/eth-blood/blob/e591be1cc1382cdd69697b49030e66b8e9eebccd/README.md), [Amsterdam](https://github.com/alt-research/eth-blood/blob/e591be1cc1382cdd69697b49030e66b8e9eebccd/docs/AMSTERDAM.md), [tests](https://github.com/alt-research/eth-blood/blob/e591be1cc1382cdd69697b49030e66b8e9eebccd/docs/TESTS.md#results), [Hoodi](https://github.com/alt-research/eth-blood/blob/e591be1cc1382cdd69697b49030e66b8e9eebccd/docs/NET.md#hoodi) | 13 execution references. Amsterdam tests span state, blocks, payloads, sync and transactions. Disk testing covers a subset. Lighthouse drove the Hoodi runs. |
| eth-cl-blood | [README](https://github.com/alt-research/eth-cl-blood/blob/b070fb3ce1a4274a7df8f72129d38812179e74ad/README.md), [tests](https://github.com/alt-research/eth-cl-blood/blob/b070fb3ce1a4274a7df8f72129d38812179e74ad/docs/TESTS.md#results), [networks](https://github.com/alt-research/eth-cl-blood/blob/b070fb3ce1a4274a7df8f72129d38812179e74ad/docs/DESIGN.md#the-network-and-a-node-that-follows-a-chain) | 10 consensus references. The private Izar validator rehearsal is separate from the public observations. Hoodi ran without an execution client. The 61-minute orb-devnet-1 observation used eth-rattle. Neither public observation included validators. |

The 23 source references cover 22 selected proposals. EIP-8282 has separate references for execution and consensus. EIP-7997 has no dedicated execution change in the reviewed Amsterdam matrix. Only the EIP-3076 interchange and EIP-4881 deposit tree suites have individual counts in this selection. Missing counts remain unknown. The two Blood clients have no joint run in the reports presented here.

Protocol references include the repository's [EIP snapshot](https://github.com/ethereum/EIPs/tree/ade9e9cab7e148bba4cd293f916a4a189cd7a8aa/EIPS), [consensus specs](https://github.com/ethereum/consensus-specs/tree/d2021d2719235f0df4726a1d330502cb15aa8ea3/specs) and the [Izar draft](https://github.com/ethereum/consensus-specs/tree/b0ed6f5e2ab2394043b97d2c45f70fc1d4f79dc5/specs/izar). The EIP snapshot predates [EIP-8483](https://github.com/ethereum/EIPs/blob/b02c5f5f8915879a3fad6748505c53c9709d3742/EIPS/eip-8483.md) and [EIP-8558](https://github.com/ethereum/EIPs/blob/b02c5f5f8915879a3fad6748505c53c9709d3742/EIPS/eip-8558.md).

## Local verification

- Checked both build command sequences, repository paths, Markdown sections and source references against the pinned project snapshots. Upstream test and network results are attributed to their publishers. This review did not build the clients or repeat those runs.
- Ran the [site checks](../../../site/README.md#local-checks) with Node 22. All 54 unit tests passed. The Go tracker verifier checked 454 paths across 159 entries.
- The production build generated 429 static pages. Export checks passed with 323 canonical sitemap URLs, including 28 Blood URLs.
- Requested all 163 former Rattle detail and alias URLs from the production export over HTTP. All returned 200, including 67 live pages and 96 compatibility redirects. An unknown slug returned 404.
- Chrome checks passed with scripts enabled, delayed and disabled. Covered keyboard navigation, active labels, search, project filters, reload, history, legacy redirects and fragment placement. Tested both themes at widths of 320, 390, 640, 768, 1024 and 1280 pixels.

## Screenshots

| Page | Desktop at 1280 px | Mobile at 390 px |
| --- | --- | --- |
| Selector and client overview | [Dark](previews/overview-desktop-dark.png) | [Light](previews/overview-mobile-light.png) |
| EIP-8282 evidence | [Light](previews/evidence-desktop-light.png) | [Dark](previews/evidence-mobile-dark.png) |
