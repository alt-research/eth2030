# ETH2030 Blood website review

Reviewed [PR 243](https://github.com/alt-research/eth2030/pull/243) on 30 December 2026 for [issue 242](https://github.com/alt-research/eth2030/issues/242). The branch starts at `232252ac`, the merge of [PR 241](https://github.com/alt-research/eth2030/pull/241). The change covers the website only.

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
- Ran the [site checks](../../../site/README.md#local-checks) with Node 22. All 57 unit tests passed. The Go tracker verifier checked 454 paths across 159 entries.
- The build generated 432 static outputs including three search indexes. Export checks passed with 323 canonical sitemap URLs, including 28 Blood URLs.
- Requested all 163 former Rattle detail and alias URLs from the production export over HTTP. All returned 200, including 67 live pages and 96 compatibility redirects. An unknown slug returned 404.
- Chrome checks passed with scripts enabled, delayed and disabled. Covered keyboard navigation, active labels, search, project filters, reload, history, legacy redirects and fragment placement. Tested both themes at widths of 320, 390, 640, 768, 1024 and 1280 pixels.

## Follow-up review of `8fab87b4`

### Data and navigation

- **P1** The original grouping placed EIP-7805 alongside the scheduled Hegotá entries. The [default request](https://github.com/alt-research/eth-cl-blood/blob/b070fb3ce1a4274a7df8f72129d38812179e74ad/pkg/engine/calls.blood#L44-L56) selects V5 without inclusion lists in Heze and Izar. The [V6 helper](https://github.com/alt-research/eth-cl-blood/blob/b070fb3ce1a4274a7df8f72129d38812179e74ad/pkg/engine/calls.blood#L93-L107) accepts a list. Blood now lists this under Client interfaces with an explicit qualification. The detail label identifies the layer of the reviewed code.
- **P1** A test count attached to an EIP could mark a second client as tested if its source was added later. Each result now carries its client, revision, suite and runner. The [source verifier](../../../site/scripts/verify-blood.mjs) checked 46 source links and both command sequences against the archives above. It independently summed 71,135 Amsterdam cases and 97,952 consensus and library cases. It checked 38 interchange and 512 deposit tree cases against their library rows. All 22 proposal titles were compared with their EIP documents, including [EIP-8141](https://eips.ethereum.org/EIPS/eip-8141) and [EIP-8483](https://eips.ethereum.org/EIPS/eip-8483).
- **P2** Exact-number filters could preserve an empty section after switching views. The selector now looks up the target group. A search for EIP-7805 moves between longer-term research in Go, the Rattle Hegotá group and Blood client interfaces. Global search drops filters incompatible with the selected entry. Tests also cover the shared top anchor, failed index loads and retries.

### UI and performance

The site keeps its existing typography, two palettes and protocol artwork. The main visual issues involved alignment, fallback notices and long shell commands. The table records a manual assessment of the reviewed pages.

| Dimension | Before | After | Finding and resolution |
| --- | ---: | ---: | --- |
| Accessibility | 2/4 | 3/4 | P2. Corrected the status element and landmarks for fallback messages, terms and the back-to-top link. Repeated Hoodi links now identify their client. |
| Performance | 2/4 | 4/4 | P2. The shared header serialized every implementation's EIP search results. The Blood tracker HTML dropped from 158,464 to 61,922 bytes before compression. Its separate 6,330-byte index loads on first search. |
| Responsive layout | 2/4 | 4/4 | P2. Fixed a broken heading at 900 px, uneven client rows and build commands split inside flags. Added Chrome alignment checks around tablet breakpoints. |
| Themes | 4/4 | 4/4 | Selected implementation, links and warnings remain visible in both themes. |
| Visual consistency | 3/4 | 4/4 | P3. The paired builds now share a single warning on wide screens. Stacked builds each keep the warning alongside their own commands. |
| Total | 13/20 | 19/20 | The review found no remaining release blocker in the tested flows. |

Chrome 159 and axe-core 4.10.3 checked the 28 canonical Blood pages plus five navigation and interaction states in two theme and viewport combinations. All 66 scans passed the enabled WCAG A, AA and best-practice rules. This is an automated check with separate keyboard tests. A screen reader user study was outside the review.

## PR review of `54a766ee`

Reproduced the [filtered tracker regression](https://github.com/alt-research/eth2030/pull/243#discussion_r5096470805) in Chrome. Switching from `/rattle/eips/?q=7805&project=eth-rattle&layer=EL#fork-hegota` mapped the project to `eth-blood` and retained the execution layer. Both filters hid the only Blood entry, which documents a consensus client helper.

The selector now checks mapped filters against the destination entry using the same rules as global search. The reported switch opens `/blood/eips/?q=7805#fork-infra`. Back restores the original filters. Compatible filters remain active, including the execution client and cross-layer selection for EIP-8282. The header groups route IDs by their available filters. The Blood tracker HTML now measures 66,194 bytes before compression.

- All 59 unit tests passed. The catalogue regression exercised 554 switches across shared numbered entries, source projects and both anchored and unanchored URLs.
- Chrome 159 passed the navigation and layout suite. The reported entry and heading were visible at 320, 390 and 1280 px in both themes. The suite also covers reverse navigation and a compatible EIP-8282 switch.
- The pinned Blood source check verified 46 links, build instructions and counts. The Go check verified 454 paths. The production build and export checks passed with 432 outputs and 323 canonical URLs. All 163 historical Rattle URLs still worked and an unknown entry returned 404.

## Screenshots

| Page | Desktop at 1280 px | Mobile at 390 px |
| --- | --- | --- |
| Selector and client overview | [Dark](previews/overview-desktop-dark.png) | [Light](previews/overview-mobile-light.png) |
| EIP-8282 evidence | [Light](previews/evidence-desktop-light.png) | [Dark](previews/evidence-mobile-dark.png) |

Tablet checks include the [aligned builds at 810 px](previews/tablet-build.png) and [roadmap heading at 900 px](previews/tablet-roadmap.png).
