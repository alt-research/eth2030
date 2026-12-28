# EIP and feature source inventory

Working list for [issue 238](README.md), checked 28 December 2026. Follow the source links in a row before writing a claim. The site should publish only reviewed records from the [evidence plan](EVIDENCE.md). This worksheet measures how easily an editor can find a source.

## What the counts mean

The [site inventory](../../../site/src/data/eips.ts) has 159 unique IDs, 106 numbered EIPs with spec URLs and 53 features. Four old slugs resolve to numbered entries. The primary layers are 91 EL, 32 CL, 15 DL and 21 cross. The Go view has 144 entries with implementation paths, 124 with test paths, 122 with both and 27 with verification references. Eleven have none of those three fields populated. A path indicates where to look. It does not certify a test result.

| Site scope | Numbered EIPs | EL table matches | CL table matches | Both tables | Either table | EVM README mentions | Individual EL test counts |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Glamsterdam scheduled core | 20 | 14 | 7 | 2 | 19 | 13 | 12 |
| Hegotá, 17 December snapshot | 7 | 5 | 3 | 1 | 7 | 0 | 4 |
| Izar scheduled item | 1 | 0 | 1 | 0 | 1 | 0 | 0 |
| Other numbered entries | 78 | 36 | 11 | 9 | 38 | 9 | 28 |
| Total | 106 | 55 | 22 | 12 | 65 | 22 | 44 |

**Reading the gaps.** The 41 rows outside the two client tables need another source or a scope decision. EIP-7495 is the unmatched scheduled Glamsterdam item. EIP-8163 is in an EL rule-change table with no work required. A simple match count would give a misleading picture in both cases. Twelve overlaps also show why one layer field cannot decide applicability. EIP-7843 is labelled EL in the tracker, yet the CL has a payload hashing obligation.

## Method and boundaries

1. Use the named EIP column of each Markdown table above the “Not here” heading in the [EL matrix](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md) and [CL matrix](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md). Split grouped numbers, retain repeated references, deduplicate by EIP number and intersect with the site's numbered entries. The primary tables contain 93 EL and 39 CL numbers before intersection. Exclude incidental links, prose and numbers in the notes column. Read the omitted sections separately for exclusions and partial coverage, especially networking, 7805 and 8025.
2. Count an EL result candidate only if a single-number row gives at least one numeric state or blockchain count. Preserve an absent cell as an em dash. Follow the suite heading above that row. The 44 single-number candidates exclude the shared 7976 and 7981 sample. Of 55 EL matches, 53 reference local source paths, 7997 and 8163 describe rules without such a link. All 22 CL matches point to source. CL tests are grouped by fork.
3. Scan the [EVM README](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md) and [leanVM README](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/README.md) for explicit EIP numbers, including linked paths, case-insensitively. All 22 EVM matches overlap the client tables. leanVM has no such match. Absence of a mention in a README says nothing about the rest of its repository.
4. Group by the [reviewed core list](../../../site/src/data/official-glamsterdam.json) and the site's Hegotá and Izar sets. The last group includes references, older forks and research. Keep these figures out of the UI. Recompute when changing revisions. No project has a shared definition of completion across this set.

## Numbered entries

Each EL count pair is **state / blockchain**. The source link gives the exact table row. A shared sample appears twice for navigation only. CL links lead to code references. EVM links lead to mentions requiring a property-level review. A blank source is shown as an em dash. Each entry ID opens the existing Go page.

### Glamsterdam core

| EIP | Site layer | Go references | eth-rattle | eth-cl-rattle | evm-rattle |
| --- | --- | --- | --- | --- | --- |
| [2780](https://eth2030.com/eips/eip-2780/) | EL | Code Tests Review | [608 / 653](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L92) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L218) |
| [7495](https://eth2030.com/eips/eip-7495/) | EL | Code Tests Review | — | — | — |
| [7688](https://eth2030.com/eips/eip-7688/) | CL | Tests Review | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L27) | — |
| [7708](https://eth2030.com/eips/eip-7708/) | EL | Code Tests Review | [203 / 213](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L93) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L221) |
| [7732](https://eth2030.com/eips/eip-7732/) | CL | Code Tests Review | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L28) | — |
| [7778](https://eth2030.com/eips/eip-7778/) | EL | Code Tests Review | [1 / 239](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L94) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L220) |
| [7843](https://eth2030.com/eips/eip-7843/) | EL | Code Tests Review | [50 / 57](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L95) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L29) | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L223) |
| [7916](https://eth2030.com/eips/eip-7916/) | EL | Code Tests | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L27) | — |
| [7928](https://eth2030.com/eips/eip-7928/) | EL | Code Tests Review | [182 / 2,607](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L96) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L104) |
| [7954](https://eth2030.com/eips/eip-7954/) | EL | Code Tests Review | [136 / 163](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L97) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L224) |
| [7976](https://eth2030.com/eips/eip-7976/) | EL | Code Tests Review | [Shared 1,268 / 1,283](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L98) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L219) |
| [7981](https://eth2030.com/eips/eip-7981/) | EL | Code Tests Review | [Shared 1,268 / 1,283](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L98) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L219) |
| [7997](https://eth2030.com/eips/eip-7997/) | EL | Code Tests Review | [114 / 121](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L99) | — | — |
| [8024](https://eth2030.com/eips/eip-8024/) | EL | Code Tests Review | [860 / 866](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L100) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L223) |
| [8037](https://eth2030.com/eips/eip-8037/) | EL | Code Tests Review | [993 / 1,695](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L101) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L216) |
| [8038](https://eth2030.com/eips/eip-8038/) | EL | Code Tests Review | [602 / 613](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L102) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L217) |
| [8045](https://eth2030.com/eips/eip-8045/) | CL | Review | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L30) | — |
| [8061](https://eth2030.com/eips/eip-8061/) | CL | Review | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L31) | — |
| [8246](https://eth2030.com/eips/eip-8246/) | EL | Code Tests Review | [24 / 1,327](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L103) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L222) |
| [8282](https://eth2030.com/eips/eip-8282/) | cross | Code Tests Review | [— / 361](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L104) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L33) | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L104) |

### Hegotá

| EIP | Site layer | Go references | eth-rattle | eth-cl-rattle | evm-rattle |
| --- | --- | --- | --- | --- | --- |
| [7851](https://eth2030.com/eips/eip-7851/) | EL | — | [871 / 1,063](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L106) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L119) | — | — |
| [8015](https://eth2030.com/eips/eip-8015/) | CL | — | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L34) | — |
| [8141](https://eth2030.com/eips/eip-8141/) | EL | Code Tests Review | [1,794 / 1,856](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L107) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L120) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L121) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L122) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L123) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L124) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L125) | — | — |
| [8151](https://eth2030.com/eips/eip-8151/) | EL | Code Tests | [845 / 850](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L108) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L126) | — | — |
| [8163](https://eth2030.com/eips/eip-8163/) | EL | — | [Rule](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L127) | — | — |
| [8365](https://eth2030.com/eips/eip-8365/) | CL | — | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L35) | — |
| [8483](https://eth2030.com/eips/eip-8483/) | cross | Code Tests Review | [— / 138](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L109) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L128) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L36) | — |

### Izar

| EIP | Site layer | Go references | eth-rattle | eth-cl-rattle | evm-rattle |
| --- | --- | --- | --- | --- | --- |
| [8558](https://eth2030.com/eips/eip-8558/) | CL | — | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L56) | — |

### Other EIPs

| EIP | Site layer | Go references | eth-rattle | eth-cl-rattle | evm-rattle |
| --- | --- | --- | --- | --- | --- |
| [150](https://eth2030.com/eips/eip-150/) | EL | Code Tests | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L151) | — | — |
| [152](https://eth2030.com/eips/eip-152/) | EL | Code Tests | [585 / 585](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L57) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L164) | — | — |
| [170](https://eth2030.com/eips/eip-170/) | EL | Code | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L155) | — | — |
| [196](https://eth2030.com/eips/eip-196/) | EL | Code Tests | [20 / 20](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L58) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L158) | — | — |
| [197](https://eth2030.com/eips/eip-197/) | EL | Code Tests | [10 / 10](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L59) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L158) | — | — |
| [778](https://eth2030.com/eips/eip-778/) | cross | Code Tests | — | — | — |
| [1108](https://eth2030.com/eips/eip-1108/) | EL | Code | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L165) | — | — |
| [1153](https://eth2030.com/eips/eip-1153/) | EL | Code Tests | [369 / 375](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L27) | — | — |
| [1186](https://eth2030.com/eips/eip-1186/) | cross | Code | — | — | — |
| [1459](https://eth2030.com/eips/eip-1459/) | cross | Code Tests | — | — | — |
| [1559](https://eth2030.com/eips/eip-1559/) | EL | Code Tests | [5 / 5](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L63) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L171) | — | — |
| [2124](https://eth2030.com/eips/eip-2124/) | cross | Code Tests | — | — | — |
| [2200](https://eth2030.com/eips/eip-2200/) | EL | Code Tests | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L165) | — | — |
| [2537](https://eth2030.com/eips/eip-2537/) | EL | Code Tests | [1,986 / 1,986](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L33) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L203) |
| [2718](https://eth2030.com/eips/eip-2718/) | EL | Code Tests | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L169) | — | — |
| [2929](https://eth2030.com/eips/eip-2929/) | EL | Code Tests | [5 / 184](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L64) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L170) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L238) |
| [2930](https://eth2030.com/eips/eip-2930/) | EL | Code | [2,665 / 2,665](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L65) [Update](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L169) | — | — |
| [2935](https://eth2030.com/eips/eip-2935/) | EL | Code Tests | [— / 40](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L34) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L104) |
| [3529](https://eth2030.com/eips/eip-3529/) | EL | Code Tests | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L172) | — | — |
| [3540](https://eth2030.com/eips/eip-3540/) | EL | Code Tests | — | — | — |
| [3855](https://eth2030.com/eips/eip-3855/) | EL | Code | [40 / 40](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L24) | — | — |
| [3860](https://eth2030.com/eips/eip-3860/) | EL | Code | [248 / 248](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L25) | — | — |
| [4337](https://eth2030.com/eips/eip-4337/) | EL | Code | — | — | — |
| [4444](https://eth2030.com/eips/eip-4444/) | cross | Code Tests | — | — | — |
| [4762](https://eth2030.com/eips/eip-4762/) | EL | Code Tests | — | — | — |
| [4788](https://eth2030.com/eips/eip-4788/) | cross | Code Tests | [— / 194](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L28) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L12) | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L104) |
| [4844](https://eth2030.com/eips/eip-4844/) | DL | Code Tests | [3,295 / 6,991](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L29) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L13) | — |
| [4895](https://eth2030.com/eips/eip-4895/) | cross | Code Tests | [— / 196](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L26) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L11) | — |
| [5656](https://eth2030.com/eips/eip-5656/) | EL | Code Tests | [279 / 279](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L30) | — | — |
| [6110](https://eth2030.com/eips/eip-6110/) | cross | Code Tests | [— / 151](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L35) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L17) | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L116) |
| [6404](https://eth2030.com/eips/eip-6404/) | EL | Code Tests | — | — | — |
| [6780](https://eth2030.com/eips/eip-6780/) | EL | Code Tests | [469 / 536](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L31) | — | — |
| [7002](https://eth2030.com/eips/eip-7002/) | cross | Code Tests | [— / 94](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L36) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L18) | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L104) |
| [7069](https://eth2030.com/eips/eip-7069/) | EL | Code Tests | — | — | — |
| [7212](https://eth2030.com/eips/eip-7212/) | EL | Code Tests | — | — | — |
| [7251](https://eth2030.com/eips/eip-7251/) | CL | Code Tests | [— / 100](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L37) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L19) | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L104) |
| [7480](https://eth2030.com/eips/eip-7480/) | EL | Code Tests | — | — | — |
| [7516](https://eth2030.com/eips/eip-7516/) | EL | Code Tests | [13 / 14](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L32) | — | — |
| [7547](https://eth2030.com/eips/eip-7547/) | CL | Code Tests | — | — | — |
| [7549](https://eth2030.com/eips/eip-7549/) | CL | Code Tests | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L20) | — |
| [7594](https://eth2030.com/eips/eip-7594/) | DL | Code Tests | [10 / 12](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L42) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L23) | — |
| [7610](https://eth2030.com/eips/eip-7610/) | EL | Code Tests | [225 / 225](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L22) | — | — |
| [7620](https://eth2030.com/eips/eip-7620/) | EL | Code Tests | — | — | — |
| [7623](https://eth2030.com/eips/eip-7623/) | EL | Code Tests | [972 / 972](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L38) | — | — |
| [7685](https://eth2030.com/eips/eip-7685/) | EL | Code Tests | [— / 108](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L39) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L21) | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L116) |
| [7691](https://eth2030.com/eips/eip-7691/) | DL | Code Tests | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L40) | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L22) | — |
| [7698](https://eth2030.com/eips/eip-7698/) | EL | Code | — | — | — |
| [7701](https://eth2030.com/eips/eip-7701/) | EL | Code Tests | — | — | — |
| [7702](https://eth2030.com/eips/eip-7702/) | EL | Code Tests | [1,100 / 1,210](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L41) | — | [Mention](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L60) |
| [7706](https://eth2030.com/eips/eip-7706/) | EL | Code Tests | — | — | — |
| [7742](https://eth2030.com/eips/eip-7742/) | DL | Code Tests | — | — | — |
| [7745](https://eth2030.com/eips/eip-7745/) | EL | Code Tests | — | — | — |
| [7805](https://eth2030.com/eips/eip-7805/) | CL | Code Tests Review | [Code](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L105) | — | — |
| [7807](https://eth2030.com/eips/eip-7807/) | EL | Code Tests | — | — | — |
| [7825](https://eth2030.com/eips/eip-7825/) | EL | Code Tests | [40 / 44](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L44) | — | — |
| [7864](https://eth2030.com/eips/eip-7864/) | EL | Code Tests | — | — | — |
| [7885](https://eth2030.com/eips/eip-7885/) | EL | Code Tests | — | — | — |
| [7898](https://eth2030.com/eips/eip-7898/) | cross | Code Tests | — | — | — |
| [7904](https://eth2030.com/eips/eip-7904/) | EL | Code Tests | — | — | — |
| [7906](https://eth2030.com/eips/eip-7906/) | EL | Code Tests | — | — | — |
| [7918](https://eth2030.com/eips/eip-7918/) | DL | Code Tests | [— / 115](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L47) | — | — |
| [7932](https://eth2030.com/eips/eip-7932/) | cross | Code Tests | — | — | — |
| [7939](https://eth2030.com/eips/eip-7939/) | EL | Code Tests | [598 / 599](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L49) | — | — |
| [7975](https://eth2030.com/eips/eip-7975/) | cross | Code Tests Review | — | — | — |
| [7999](https://eth2030.com/eips/eip-7999/) | EL | Code Tests | — | — | — |
| [8025](https://eth2030.com/eips/eip-8025/) | EL | Code Tests | — | — | — |
| [8051](https://eth2030.com/eips/eip-8051/) | cross | Code | — | — | — |
| [8070](https://eth2030.com/eips/eip-8070/) | DL | Code Tests Review | — | [Code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L73) | — |
| [8077](https://eth2030.com/eips/eip-8077/) | EL | Code Tests | — | — | — |
| [8079](https://eth2030.com/eips/eip-8079/) | EL | Code Tests | — | — | — |
| [8136](https://eth2030.com/eips/eip-8136/) | CL | Tests Review | — | — | — |
| [8159](https://eth2030.com/eips/eip-8159/) | cross | Code Tests Review | — | — | — |
| [8189](https://eth2030.com/eips/eip-8189/) | EL | Code Tests Review | — | — | — |
| [8198](https://eth2030.com/eips/eip-8198/) | CL | Code Tests | — | — | — |
| [8250](https://eth2030.com/eips/eip-8250/) | EL | Code Tests | — | — | — |
| [8272](https://eth2030.com/eips/eip-8272/) | EL | Code Tests | — | — | — |
| [8288](https://eth2030.com/eips/eip-8288/) | EL | Code Tests | — | — | — |
| [8411](https://eth2030.com/eips/eip-8411/) | cross | Code | — | — | — |

## Features

Use the canonical slug for manual review. A topic match is a way to find related work. It cannot establish integration. The four leads below concern different properties. Every other feature needs a separate editorial decision before attaching a Rattle result.

| Site entry | Layer | Go references | First Rattle review |
| --- | --- | --- | --- |
| [feature-1-eth-includers](https://eth2030.com/eips/feature-1-eth-includers/) | CL | Code Tests | — |
| [feature-1-round-finality](https://eth2030.com/eips/feature-1-round-finality/) | CL | Code Tests | — |
| [feature-51-attack-recovery](https://eth2030.com/eips/feature-51-attack-recovery/) | CL | Code | — |
| [feature-attester-proposer-separation](https://eth2030.com/eips/feature-attester-proposer-separation/) | CL | Code Tests | — |
| [feature-attester-stake-cap](https://eth2030.com/eips/feature-attester-stake-cap/) | CL | Code Tests | — |
| [feature-blob-streaming](https://eth2030.com/eips/feature-blob-streaming/) | DL | Code Tests | — |
| [feature-block-in-blobs](https://eth2030.com/eips/feature-block-in-blobs/) | EL | Code | — |
| [feature-canonical-zkvm](https://eth2030.com/eips/feature-canonical-zkvm/) | EL | Code Tests | — |
| [feature-cl-shielded-pool](https://eth2030.com/eips/feature-cl-shielded-pool/) | cross | Code Tests | — |
| [feature-decentralized-state](https://eth2030.com/eips/feature-decentralized-state/) | EL | — | — |
| [feature-decoupled-consensus](https://eth2030.com/eips/feature-decoupled-consensus/) | CL | Code Tests | — |
| [feature-distributed-blob-reconstruction](https://eth2030.com/eips/feature-distributed-blob-reconstruction/) | DL | Code Tests | — |
| [feature-distributed-block-building](https://eth2030.com/eips/feature-distributed-block-building/) | CL | Code Tests | — |
| [feature-encrypted-mempool](https://eth2030.com/eips/feature-encrypted-mempool/) | EL | Code | — |
| [feature-endgame-finality](https://eth2030.com/eips/feature-endgame-finality/) | CL | Code Tests | — |
| [feature-endgame-state](https://eth2030.com/eips/feature-endgame-state/) | EL | Code | — |
| [feature-ethp2p-unification](https://eth2030.com/eips/feature-ethp2p-unification/) | EL | — | — |
| [feature-evm-asm-canonical-quest](https://eth2030.com/eips/feature-evm-asm-canonical-quest/) | EL | Code Tests | — |
| [feature-evmify-long-tail-precompiles](https://eth2030.com/eips/feature-evmify-long-tail-precompiles/) | EL | Code Tests | — |
| [feature-fast-confirmation](https://eth2030.com/eips/feature-fast-confirmation/) | CL | Code Tests | — |
| [feature-gas-futures](https://eth2030.com/eips/feature-gas-futures/) | EL | Code Tests | — |
| [feature-gigagas-l1](https://eth2030.com/eips/feature-gigagas-l1/) | EL | Code Tests | — |
| [feature-lean-crypto](https://eth2030.com/eips/feature-lean-crypto/) | cross | — | — |
| [feature-lean-sphincs-pq-transactions](https://eth2030.com/eips/feature-lean-sphincs-pq-transactions/) | EL | Code Tests | — |
| [feature-leancl-stf](https://eth2030.com/eips/feature-leancl-stf/) | CL | Code Tests | — |
| [feature-leanda-pq-sampling](https://eth2030.com/eips/feature-leanda-pq-sampling/) | DL | Code Tests | [Known answers](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/docs/TESTING.md#known-answers) include commitments. Sampling needs its own evidence. |
| [feature-leanpcs-frames](https://eth2030.com/eips/feature-leanpcs-frames/) | EL | Code Tests | [leanPCS comparisons](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/docs/TESTING.md#the-lean-specification) leave Frame integration open. |
| [feature-leanvm-pq-proofs](https://eth2030.com/eips/feature-leanvm-pq-proofs/) | cross | Code Tests | [Port aggregation tests](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/docs/TESTING.md#the-lean-specification) only. No deployed voting claim. |
| [feature-leanxmss-pq-attestations](https://eth2030.com/eips/feature-leanxmss-pq-attestations/) | CL | Code Tests | [CL validator simulation](https://github.com/alt-research/eth-cl-rattle/blob/a7f6f1d4e8159473aedf0be1b13d54f4222db1f8/docs/TESTS.md#validators-in-izar) with a mock node. |
| [feature-mandatory-proofs](https://eth2030.com/eips/feature-mandatory-proofs/) | EL | Code Tests | — |
| [feature-modernized-beacon-state](https://eth2030.com/eips/feature-modernized-beacon-state/) | CL | Code | — |
| [feature-payload-chunking](https://eth2030.com/eips/feature-payload-chunking/) | EL | Code | — |
| [feature-payload-sampling](https://eth2030.com/eips/feature-payload-sampling/) | EL | Code Tests | — |
| [feature-pq-blobs](https://eth2030.com/eips/feature-pq-blobs/) | DL | Code | — |
| [feature-pqc-suite](https://eth2030.com/eips/feature-pqc-suite/) | cross | Code Tests | — |
| [feature-proof-aggregation](https://eth2030.com/eips/feature-proof-aggregation/) | EL | Code | — |
| [feature-proofs-of-custody](https://eth2030.com/eips/feature-proofs-of-custody/) | DL | Code Tests | — |
| [feature-pureth-purges](https://eth2030.com/eips/feature-pureth-purges/) | EL | Code Tests | — |
| [feature-real-time-cl-asm-proofs](https://eth2030.com/eips/feature-real-time-cl-asm-proofs/) | CL | Code Tests | — |
| [feature-remove-blob-transactions](https://eth2030.com/eips/feature-remove-blob-transactions/) | DL | — | — |
| [feature-return-1m-attesters](https://eth2030.com/eips/feature-return-1m-attesters/) | CL | Code Tests | — |
| [feature-secret-proposers](https://eth2030.com/eips/feature-secret-proposers/) | CL | Code Tests | — |
| [feature-sharded-mempool](https://eth2030.com/eips/feature-sharded-mempool/) | EL | Code Tests | — |
| [feature-short-dated-blob-futures](https://eth2030.com/eips/feature-short-dated-blob-futures/) | DL | Code | — |
| [feature-ssf](https://eth2030.com/eips/feature-ssf/) | CL | Code Tests | — |
| [feature-state-asm](https://eth2030.com/eips/feature-state-asm/) | EL | Code | — |
| [feature-tapered-issuance-burn](https://eth2030.com/eips/feature-tapered-issuance-burn/) | CL | — | — |
| [feature-tech-debt-reset](https://eth2030.com/eips/feature-tech-debt-reset/) | CL | Code Tests | — |
| [feature-teragas-l2](https://eth2030.com/eips/feature-teragas-l2/) | DL | Code | — |
| [feature-validity-only-partial-state](https://eth2030.com/eips/feature-validity-only-partial-state/) | EL | Code Tests | — |
| [feature-variable-size-blobs](https://eth2030.com/eips/feature-variable-size-blobs/) | DL | Code | — |
| [feature-vdf-randomness](https://eth2030.com/eips/feature-vdf-randomness/) | CL | Code Tests | — |
| [feature-wormholes](https://eth2030.com/eips/feature-wormholes/) | EL | — | — |
