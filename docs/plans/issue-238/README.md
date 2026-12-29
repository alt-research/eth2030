# ETH2030 Go and ETH2030 Rattle

Design proposal for [issue 238](https://github.com/alt-research/eth2030/issues/238), 28 December 2026. Based on [master e62871d7](https://github.com/alt-research/eth2030/tree/e62871d721e5ba5eb7dac81e634eb36620ed4189/site).

**Give the site two homepages and one protocol catalogue.** The implementation choice answers whose work is being shown. The project answers where to start. A result answers what a particular build demonstrated and where the claim stops. Switching changes the website only. It makes no connection to a node, wallet or network.

Ship the four projects and a small set of traceable results. Keep all existing Go routes and the reviewed Go tracker. Defer Rattle completion metrics until each project has a reviewed scope, denominator and rule for shared work. Keep deployment on GitHub Pages. Client changes, benchmarks, a new backend, repository renames and fork scheduling are outside this plan.

- [Publication review](EVIDENCE.md) checks the 16 project destinations, the four example reports and five public beacon blocks. It explains the leanVM revision choice and a discrepancy in the public Hegotá cutoff.
- [Source inventory](INVENTORY.md) lists all 159 site entries with candidate sources. The two client matrices match 65 of 106 numbered EIPs, 12 in both. Only 44 have individually attributed EL fixture counts in the inspected tables. CL suites use a fork as the unit. The 53 features need manual mapping.
- [Review status](../../reviews/238-rattle-site-plan/STATUS.md) records baseline checks. The changes below are proposed work.

## The first visit

| Visitor intent | Shortest path | Result |
| --- | --- | --- |
| Continue using Go | Existing bookmark or `/` | Go selected, familiar actions and progress, existing build instructions |
| Find the four projects | Select Rattle anywhere on the Go homepage | `/rattle/` opens directly on the project directory |
| Build a validator client | Search for “validator” or select Consensus client | `/rattle/#eth-cl-rattle` with the build link above any research report |
| Check a claim | Follow “See what’s proved” or an EIP result | Project, property, build, date or version, limitation and pinned source together |
| Compare the same fork | Switch at `/roadmap/#fork-i` | Keep Izar open. Go shows its tracker label. Rattle shows CL references and fork tests |
| Check an unreviewed entry | Open a shared detail with no result | Retain the explanation, specification and a path to the project. Explain the gap without assigning a status |

### Global entry

Keep the ETH2030 mark. Put a visible **Implementation** label immediately after it, with Go and Rattle as adjacent real links. Style the selected name with a solid contrasting fill and use `aria-current="true"` inside a separately labelled navigation landmark. Leave `aria-current="page"` to the main navigation. Give the control a short description that it changes the site view only. Preserve copy link, middle-click, modified click and open in new tab.

```text
Wide
ETH2030   Implementation [ Go ][ Rattle ]   Home   Roadmap   EIPs   PQ notes   GitHub   Docs   Search   Theme

Compact
ETH2030                                      Search   Theme   Menu
Implementation                               [ Go ] [ Rattle ]
```

Use the existing [Swiss grid, typography and palette](../../../site/.impeccable.md). At 1280 CSS pixels the existing header has about 298 px between the last menu link and Search. At 1024 it has only 80 px. Collapse the menu before the switcher collides, starting near 1180 px and checking actual fit. Use the second row on small screens. Keep search and theme in row one. At 320 px the inner width is 288 px. Allow wrapping and 44 px touch targets. At high zoom or on short displays, let the header scroll away if its sticky area would dominate the viewport.

Replace the fixed 55 px tracker offset and independent page scroll padding with a shared measured sticky height, with CSS defaults for the one- and two-row layouts. Use it in menu placement, tracker controls, group index and scrolling. Add only the toolbar height as extra scroll margin when applicable. Preserve disclosure-specific spacing. Check focus outlines on yellow and carbon, both themes, reduced motion and 200% zoom.

### Go overview

Use **ETH2030 Go** as the H1 and the issue's introductory copy. Adapt the [current hero](../../../site/src/components/Hero.module.css) for the longer name. Keep the existing illustration, warning and layout scale. Two actions carry the main tasks. “Explore the roadmap” opens `/roadmap/`. “Build and run” jumps to the existing `/#getting-started`. Keep the source repository directly available. In a short line before Upgrade progress, add “Exploring consensus clients or virtual machines? Meet the four ETH2030 Rattle projects.” Link the second sentence to `/rattle/`. Keep the Go evidence, research, open work and setup below it.

### Rattle overview

Use **ETH2030 Rattle**, a compact two-sentence introduction from the issue and a visible experimental warning. Use a short yellow title field with the current diagonal motif. Reserve the bulk of the first screen for selecting a project. The actions jump to `#projects` and `#evidence`. List clients before virtual machines. Use a single ruled grid of two six-column sections per row, stacking below about 740 px. Give the project purpose priority over the repository slug.

| Section | Question the project answers | Stable target |
| --- | --- | --- |
| Ethereum execution client | How do transactions change state and how does a client check a payload? | `/rattle/#eth-rattle` |
| Ethereum consensus client | How does a beacon node select a head and how do validators vote and propose? | `/rattle/#eth-cl-rattle` |
| leanVM | How can a batch of post-quantum signatures be checked with a proof? | `/rattle/#leanvm-rattle` |
| Ethereum Virtual Machine | What should an instruction return, how much gas should it use and what state should change? | `/rattle/#evm-rattle` |

Each section has a linked heading, a one-sentence purpose, the exact repository name as a prominent link, then Build, Proof scope and Tests. Qualify repeated accessible names with the repository name. Avoid a whole-card click target around other links. On mobile, wrap actions without truncating names. Keep the first repository visible early and the remaining projects in normal document order.

Below the grid, retain this sequence.

1. **How these fit together.** Show `eth-cl-rattle ⇄ Engine API ⇄ eth-rattle` as a request/response exchange. A CL chooses the head and requests payload work. An EL executes and returns payloads or validation results. A compatible client on each side suffices for a paired node. Give both VM projects separate captions with no dependency arrow. The [EL has its own interpreter](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/README.md#design). The [client pairing](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/README.md#what-is-in-the-core), [consensus interface](https://github.com/ethereum/consensus-specs/blob/d2021d2719235f0df4726a1d330502cb15aa8ea3/specs/bellatrix/fork-choice.md#executionengine) and [Engine API](https://github.com/ethereum/execution-apis/blob/a9e9095c453d7b3c95b89abfcf46afb2eff4e1b7/src/engine/common.md#message-ordering) support the single connection.
2. **What’s proved and what’s tested** at `#evidence`. Use short rows for each property. Keep the limitation in view next to the result. Put detailed methodology behind the source link. Give each record a stable fragment for sharing.
3. **Devnet results and open work** at `#devnets`. Give public Hegotá and private Izar separate headings. Identify builds and participants. Attribute the public example to the patched setup. Use the verified slot example pending reconciliation. Place proposals under a separate Planned label.
4. **Build and run** at `#getting-started` and **Source repositories** at `#repositories`. Generate the two named lists from the same four records. Link directly to each build guide or repo. Explain when a quickstart uses a different build from the proof report. Leave the Go commands on Go.

## Navigation contract

Make the URL the sole authority. A preference in storage creates conflicting results for copied links and second tabs. Keep the existing theme preference independent. Use a pure resolver for view, home, switching, shared links, source links and canonical paths. Apply it to the brand, Home, footer, mobile menu, calls to action, search, breadcrumbs, related links, Next and Previous.

| Current location or action | Expected behavior |
| --- | --- |
| `/` and `/rattle/` | The overview path wins over redundant or contradictory parameters. Generate only the clean paths. Switching overviews drops project fragments. Selecting Go from a project opens `/`. |
| Shared paths | `/roadmap/`, `/eips/`, all generated EIP and feature details including four legacy slugs, `/pq-roadmap/`, `/terms/` and `/privacy/` stay on the current path. Policy content stays shared. |
| Shared selection | Exactly one `impl=rattle` selects Rattle. Absence, unknown values and conflicting or repeated selections resolve to Go without redirects. Set or delete only `impl` on an explicit switch. |
| Switch twice | `/eips/?q=8141&layer=EL&type=eip&status=partial#fork-hegota` gains `&impl=rattle` before the hash, then returns to the original parameters and section. Preserve unrelated keys including repeated ones. Never send view parameters to external sites. |
| Same-page links | Start from the current URL. Replace only the fragment. Changing a filter deliberately clears a stale group anchor. Switching implementations must bypass that filter-reset path. |
| Tracker to detail and back | Carry the tracker filters into the detail, Previous, Next and return link. Restore the originating group when available. For unrelated internal destinations propagate the view and destination's own query, without leaking the search text to other pages. |
| Shared page, unique Go report | Keep the shared path and fragment. At a target such as `#qualification`, `#hegota-group-e` or `#remaining-work`, render one stable anchor with a scoped explanation and a link back to the Go report when no counterpart exists. Do not reinterpret the report. |
| A page with no counterpart | Link to the other overview and explain the destination beside the switch. On 404 retain root-relative recovery links. Do not manufacture a counterpart or redirect invalid requests. |
| Resources | Go keeps [GitHub](https://github.com/alt-research/eth2030) and [Docs](https://github.com/alt-research/eth2030/tree/master/docs). Rattle uses the two local directory fragments. Replace the Go-only Issues link in Rattle with project-specific issue destinations in the source list. Scope Go's footer license label to Go. Link each Rattle project to its license. Flag Go-specific Terms wording for owner review before extending its scope. |

The overview precedence, duplicate parameter behavior, treatment of policy pages and report-only anchors are explicit design choices where the issue leaves details open.

### Static export and history

[Next static export](https://nextjs.org/docs/app/guides/static-exports) produces one document per path. A request for a shared page with a query receives the same HTML as Go. Reading a query in a late effect alone would briefly show the wrong project. Keep the [existing export](../../../site/next.config.ts) and use this implementation sequence.

1. Export distinct overview content and navigation. Resolve their initial view from the concrete path, including in the prerendered header and footer. Keep shared explanations and anchor containers readable in the exported HTML. Render the current Go evidence there with explicit Go attribution.
2. Use a small, tested, synchronous initializer before visible content, following [theme initialization](../../../site/src/lib/theme.ts). Derive the requested view from the path and query only. Set an HTML data attribute. CSS hides mismatched implementation blocks, status controls and navigation until they match. Keep an immediate, neutral section heading and the Rattle overview link. Never hide the entire document or duplicate IDs. A shared URL without JavaScript can only show the explicitly labelled static default. Provide a no-script explanation and a direct Rattle overview link.
3. Use a single client provider for live URL state. Keep its initial render identical to the exported markup. Subscribe to path, search, hash, Back/Forward and restored pages. Read the query in a small [Suspense-bounded client component](https://nextjs.org/docs/app/api-reference/functions/use-search-params#static-rendering) so the rest remains prerendered. Update the attribute and visible model together. Render only the selected evidence in a section. Pass server-rendered Go content as children and small per-page Rattle records. Do not serialize all reports into every route.
4. Give the switcher actual destination hrefs. Enhance only unmodified primary activation on the same shared path with a new history entry and no scroll reset. Keep ordinary navigation for overview changes. Preserve filter edits with replace-state. Notify the same provider on those edits. Do not rely on `popstate` alone. Close search and menus on selection changes. Recompute links after every query or fragment update.
5. Once the correct disclosure and rows exist, open enclosing details from outside in and restore the anchor below the sticky stack. Reuse the [shared disclosure handler](../../../site/src/components/Implementation.tsx) and the tracker's post-filter alignment. Avoid forcing a scroll on ordinary history restoration with no hash. Keep focus on the switch for same-page changes. Announce the new view in a polite live region.

### Search

Generate neutral protocol results, two full-name homes and four project results at build time. Within the active view, exact repo names, IDs and whole aliases outrank prefixes, then titles, then body terms. Promote exact project hits ahead of incidental substrings in any view. Resolve short aliases as tokens. Prefer the active view among equally relevant hits. Mark a cross-view hit with explicit text such as “Opens ETH2030 Rattle”. Use the final href in the result. Expose shortcuts for the active overview and projects on empty input.

- Map EL and execution to eth-rattle. Offer ETH2030 Go as the active EL choice in Go.
- Map CL, beacon and validator to eth-cl-rattle. Map EVM to evm-rattle and leanVM to leanVM-rattle.
- Rattle finds the overview and all four projects. Retain numeric EIP lookup, Hegotá normalization, old slugs and related proposal aliases.
- Rebuild subtitles in context. The current search [index](../../../site/src/app/layout.tsx) embeds Go status. The [dialog](../../../site/src/components/SiteHeader.tsx) currently uses a substring score and compares a string against pathname plus hash. Compare parsed pathname, search and hash separately. A change of view is a navigation even with the same path.

## Shared pages and data

| Surface | Keep shared | Select by implementation |
| --- | --- | --- |
| Roadmap | Fork names, reviewed inclusion lists, dates, protocol descriptions, research qualifications, disclosure targets | Go fractions, histograms, pending lists and historical A–E reports stay in Go. Rattle shows project, layer, dated result and limitations. Keep summaries, highlights, accessible labels and hover titles consistent. |
| EIP index | Numbered entries and features, group order, query, type and layer | Go keeps its status filters. Rattle rows identify relevant projects and evidence kinds. Replace Go status distribution, priority, completeness and source popover. No invented progress denominator. |
| EIP detail | Mechanism diagram, protocol description, upstream EIP, protocol placement and related IDs | Separate project note, status, source paths, tests, gaps, qualification, companion client attribution and related-row labels. Do not let Go's planned-only branch suppress Rattle results. Audit special cases 7732 and 8558. |
| PQ notes | Sources, research background and `#registration`, `#signatures`, `#proofs` | Keep the six links and caveats tied to Go revision `81951e52`. Rattle separates CL simulation, private rehearsal, port tests and upstream proposal, each with its own date or version. Avoid a single Go snapshot date for both. |

**Filter decision.** Keep `status=partial` as a filter on the Go tracker cohort when carried to Rattle. Show a removable control labelled “Go entries marked Partial” with an explanation that Rattle evidence is independent. Preserve the same matching records and all other filters until the reader clears it. Do not derive Rattle status from this filter. On a fresh Rattle view omit the Go status strip. Use “No matching entries” only for an empty filter result. For an existing entry with no reviewed record use “No published evidence yet” scoped to this catalogue. A separate evidence-type filter can wait.

### Proposed boundaries under site/src

- `data/eips.ts`, `lib/mechanisms.ts`, `lib/roadmap.ts`. Keep the current authoring source. Project an allowlist of protocol fields, including canonical ID, legacy ID, number, title, grouping, layer, spec link and reviewed placement. Split fork membership from Go progress. Keep `summary`, local estimates, file paths, gaps and tracker status behind the Go reader. Review mixed prose before sharing it.
- `data/projects.ts`. Keep the Go project and four Rattle projects as typed records. Separate stable ID, repository casing, view, purpose, client or VM role, layers, aliases and resource links. Preserve attribution to companion clients such as Lighthouse in Go qualifications.
- `data/evidence.ts` and `lib/evidence.ts`. Store named records keyed by stable ID. Join them through explicit subject references to a project, fork, canonical entry or PQ topic. Distinguish direct evidence from related context. Maintain source references separately from outcomes. A code path alone is a source link. A fork suite stays a fork suite.
- `lib/implementation.ts`, `components/ImplementationProvider.tsx` and a shared internal link helper. Own URL parsing, switching, resource destinations and context. Update `SiteHeader`, `SiteFooter`, `Policy`, 404 recovery, `Hero`, `app/layout.tsx`, `app/page.tsx` and `app/rattle/page.tsx`. Extract ranking into a pure tested helper.
- `app/roadmap/Upgrade.tsx`, `app/eips/EipTracker.tsx`, `app/eips/[id]/page.tsx`, `Evidence.tsx` and `app/pq-roadmap/`. Consume the same view model as search. Keep expensive Go report components server-rendered. Keep existing `pkg/` URL construction in the Go reader only.

### Result contract

Use a discriminated union. Every result carries an ID, owner project, subject and relation, layer or role, property, environment, source URL at a revision, report date, optional observation time, reviewed date, build description, result and limitation. Distinguish missing build identifiers from the report revision. Preserve the granularity of the source date. Never infer a run timestamp from a commit date.

| Kind | Additional required data |
| --- | --- |
| Proved | Executable or component, specification or model, build mode, assumptions and exclusions |
| Tested | Suite or comparator, version, cohort, unit, sample size, outcome and any skips |
| Observed on a devnet | Public or private, network, date and UTC cutoff if known, participants, build and patch details, event type, block references if available |
| Planned | Proposal source, proposed change and open decision. No successful outcome implied |

Choose applicability independently per project and property. Use “Not applicable” only when a reviewed scope rule excludes that responsibility. Default to unknown when the mapping is absent. A planned record can coexist with earlier tests. Never collapse mixed records to the strongest label. Share one record across pages by ID. For example, join the 200,000 generated cases directly to the EL project and Hegotá comparison. Link that comparison as context on EIP-8141. Keep the EIP-specific fixture counts in another record.

## Delivery and acceptance

| Order | Deliverable | Acceptance gate |
| --- | --- | --- |
| 1 | Catalogue, claim review, pure URL and evidence selectors, Go adapter | Protect published Go counts and alias routes. Validate the sample records and a multi-owner EIP. No public switch yet. |
| 2 | Two overviews, shared layout, footer and search, URL bootstrap | Desktop and mobile previews. Verify every action, home path and first paint in a cold tab. Keep this on the feature branch while shared surfaces are incomplete. |
| 3 | Shared roadmap, tracker, detail and PQ integration | Exercise the matrix below. Check visible text, source links, tooltips and accessible names for misplaced Go claims. |
| 4 | Discovery, contributor instructions and regression suite | Run the production export and browser checks. Attach evidence and ship the complete journey together. Defer only unqualified claims. |

Index `/` and `/rattle/` separately. Give both unique title, description, full-name social preview, image and canonical. Maintain one site identity and distinguish Go software from a Rattle collection of four linked repositories in structured data. Use a neutral shared social title naming both views, a single query-free canonical per protocol page and the active name in the browser title. Static crawlers see one shared card. Keep legacy canonical targets. Update `sitemap.ts`, `public/llms.txt` and the exact route, hero, footer, image and structured-data assertions in `scripts/check-export.mjs`. Preserve existing Go evidence comparisons.

### How to extend or refresh

1. Add a project once in the catalogue. Set its stable slug, role, aliases and four destinations. Check README heading slugs against rendered GitHub HTML. Generate directory, menu and search from the same data.
2. For a result, read the pinned report, its assumptions and the earlier version. Check incident dates, build mode, named participants, sample units and negatives. Add a distinct record for a new experiment. Keep old report links stable. Record the reviewer and review date in the PR.
3. Join only reviewed subjects. Reject duplicate project, result or fragment IDs, invalid references, inconsistent scopes, missing qualifiers, floating numeric sources and duplicate sample attribution. Validate generated internal paths and anchors offline. Make optional upstream rechecks a maintenance action, outside the runtime and required build.
4. Run the following in `site/`. Include the unit test step in the site CI workflow. Add browser regressions against a local static server so history and first paint are tested independently of the development server.

```sh
node --experimental-strip-types scripts/verify-eips.ts --files
node --experimental-strip-types --test tests/*.test.mjs
npm run build
node --experimental-strip-types scripts/check-export.mjs
```

| Case | Check |
| --- | --- |
| Fresh direct entry | Both homes, all four anchors and a shared Rattle deep link. Delay JavaScript to catch incorrect first paint. Check the static fallback separately. |
| URL round trip | Hegotá, Izar, PQ proof section, filtered EIP, legacy alias and Go-only report. Preserve unrelated keys and hash, open the disclosure and survive Back, Forward, reload and two tabs. |
| Content separation | 2537 for mixed VM and EL evidence, 8483 for EL and CL roles, 8558 for fork-only counts, 7495 for Go-only review, `feature-wormholes` for unknown, a CL on a VM-only property for inapplicability. |
| Search and menus | All repo names and aliases, exact numeric lookup, keyboard, pointer, Escape, return focus, mobile, cross-view label and jump. Check brand, docs, GitHub, footer and internal links in each state. |
| Responsive access | 320, 390, 768, 1024 and 1280 CSS px, both themes, 200% zoom, visible focus, accessible current state, announcements, touch and reduced motion. Verify anchor clearance under both sticky bars. |
| PR record | Desktop and mobile previews of both homes, the selector, one shared view and a gap. Record commands, results, report revisions, unresolved claims and a preview URL if available. |
