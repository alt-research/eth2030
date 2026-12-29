# Issue 238 implementation review

28 December 2026 on `feat/238-rattle-site`. The [design](../../plans/issue-238/README.md), [publication review](../../plans/issue-238/EVIDENCE.md) and [source worksheet](../../plans/issue-238/INVENTORY.md) record the baseline. This change affects the static website and its checks. There are no client, protocol schedule or deployment changes.

## Review paths

The header now shows only Go and Rattle in the selector and retains its accessible name. Both homepages share the six-column title and six-column illustration. Rattle uses four three-column project entries on desktop and two per row on narrow screens. The evidence index and build directory use a four-column heading and eight-column list.

Each prominent number links to one test sample. The samples have different units and do not measure completion. The 19 records remain in the static page, grouped by project, devnet observation or proposal. Opening a record reveals its version, result, source and limits together. The browser can open a direct link inside the native disclosures even without JavaScript.

Chrome measurements at the same viewport widths compare the default Rattle main element before and after this revision. Word counts use visible whitespace-separated tokens containing a letter or digit and exclude the header and footer.

| Viewport width | Previous height | Revised height | Previous words | Revised words |
| --- | --- | --- | --- | --- |
| 1280 px | 6,047 px | 1,681 px | 1,388 | 147 |
| 390 px | 10,570 px | 2,303 px | 1,388 | 139 |

| Page | Desktop | Mobile |
| --- | --- | --- |
| Go home and selector | [Dark](previews/go-1280-dark.png) | [Dark](previews/go-390-dark.png) |
| Rattle home and project directory | [Dark](previews/rattle-1280-dark.png) | [Light](previews/rattle-390-light.png) |
| Izar fork and project evidence | [Light](previews/izar-1280-light.png) | [Light](previews/izar-390-light.png) |
| EIP-2537 with distinct EL, EVM and CL scopes | [Dark](previews/2537-1280-dark.png) | [Dark](previews/2537-390-dark.png) |
| Missing Rattle evidence | [Light](previews/gap-1280-light.png) | [Light](previews/gap-390-light.png) |

Start at `/rattle/`, `/roadmap/?impl=rattle#fork-i`, `/eips/eip-2537/?impl=rattle#rattle-evidence` or `/eips/feature-wormholes/?impl=rattle`. Use `/eips/?q=8141&layer=EL&type=eip&status=partial#fork-hegota` for a filtered round trip. The Go filter remains removable in Rattle.

## Sources and decisions

- All 16 issue destinations matched the directory links. Reviewed the four license paths, pinned report headings, client code paths and line references. The [EL](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md) and [CL](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md) tables reference 55 and 22 listed EIPs, with 12 in common. The 22 [EVM references](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md) overlap that set. Only 44 of these have separate EL fixture counts. EIP-7976 and EIP-7981 share a sample.
- Beyond that worksheet, the [EIP-8025 guest test report](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/TESTS.md#blocks-as-a-proof-gets-them) supports a comparison of 26,804 responses. The [program limits](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/README.md?plain=1#L174) leave zkVM proof generation open. Witness tests are a separate sample. [Fast confirmation](https://github.com/alt-research/eth-cl-rattle/blob/a7f6f1d4e8159473aedf0be1b13d54f4222db1f8/docs/TESTS.md#by-suite) has 1,686 minimal preset cases. [Fork results](https://github.com/alt-research/eth-cl-rattle/blob/a7f6f1d4e8159473aedf0be1b13d54f4222db1f8/docs/TESTS.md#by-fork) count some of those cases too. Do not sum the tables.
- The site links 66 numbered entries and eight research features to direct results, references or related experiments. Eighty-five entries lack a reviewed Rattle record. These are editorial counts. No Rattle completion percentage or conformance claim follows.
- Checked historical tracker labels against the pinned [Dencun](https://github.com/ethereum/EIPs/blob/ade9e9cab7e148bba4cd293f916a4a189cd7a8aa/EIPS/eip-7569.md), [Pectra](https://github.com/ethereum/EIPs/blob/ade9e9cab7e148bba4cd293f916a4a189cd7a8aa/EIPS/eip-7600.md) and [Fusaka](https://github.com/ethereum/EIPs/blob/ade9e9cab7e148bba4cd293f916a4a189cd7a8aa/EIPS/eip-7607.md) lists. Corrected the period shown for the matching historical entries. Tracker order, progress, implementation status and reviewed future fork scopes are unchanged.
- The public result uses the patched Cargo setup and the sample at slot 74838. Five saved beacon blocks agree with their headers on slot and proposer. Slot 75066 falls after the quoted cutoff. Withhold the cumulative total until the run owner reconciles the window. Keep the private Izar rehearsal separate.
- The leanVM figures use the [v18 port report](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/docs/TESTING.md) and keep v17 accessible. Upstream Rust adoption is a proposal. This review did not rerun external proofs, client tests or devnets. The site points to individual licenses. Existing policy text still describes the Go project and needs owner review before extension.

## Validation

Ran on Node 22.24.0 with Chrome against the static export. See the [maintenance guide](../../../site/README.md) for commands.

| Check | Result |
| --- | --- |
| EIP verification | Passed for 159 entries, 100 Go matrix rows and 454 paths with none missing |
| Node unit tests | 43 passed with no failures or skips |
| Production build | Next.js 16.4.5 generated 174 static pages during the build |
| Export checks | Passed, including existing Go comparisons, social cards, canonical URLs, project links, anchors and UI punctuation |
| Chrome checks | Passed delayed hydration, no-script fallback, two tabs, history, legacy paths, keyboard search and focus, shared anchors, mobile menu and both themes |
| Rattle directory | Verified the project sample counts and links, all 19 report fragments, source links and limits, keyboard reopening of a collapsed target and a no-script public Hegotá link |
| Rattle roadmap | [Glamsterdam highlights](previews/glamsterdam-1280-dark.png) share title and metadata rows. Checked title, arrow, layer, EIP and project positions at ten widths between 320 and 1280 CSS px. |
| Layout | Checked 320, 390, 640, 768, 1024 and 1280 CSS px, reduced motion and a 640 by 450 CSS viewport at scale factor two |
| Additional local sweep | Opened all 159 Rattle detail routes, checked content separation, IDs, links and horizontal overflow. Checked 404 recovery at nested paths. |

The browser title follows the active view. Crawlers receive a single shared canonical and a neutral social title. A browser with JavaScript disabled can use both overviews and the labelled default Go report. The existing Node warning about inferring module format is non-blocking.
