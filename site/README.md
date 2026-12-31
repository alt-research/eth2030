# ETH2030 website

Next.js exports separate static pages for ETH2030 Go, Rattle, Blood and C++. Go uses `/`, `/eips/` and `/roadmap/`. Rattle, Blood and C++ use the same routes under `/rattle/`, `/blood/` and `/cpp/`. The same path convention covers entry details, post-quantum notes, terms and privacy. Each document contains one implementation. You can read the reports and follow the implementation links without JavaScript. Interactive filtering and search require JavaScript.

The selector follows the URL. With JavaScript enabled it carries filters and equivalent sections between implementations. For example, switching from `/rattle/#eth-cl-rattle` to Blood opens `/blood/#eth-cl-blood`. Switching to or from Blood or C++ without a matching page or section opens the target overview with an explanation. The `from` parameter retains the original local link for the return trip.

The [tracker registry](src/lib/trackers.ts) supplies canonical IDs and aliases to navigation and the sitemap. The [search export](src/app/search/[index]/route.ts) generates one static JSON index per implementation. The first search on a page loads only the active index. If the file is unavailable, page and project search still work. Reopening the dialog retries the index. Publish the entire `out/` directory, including `out/search/`.

### Legacy link redirects

The static export includes a small inline redirect by default. For example, `/eips/?impl=rattle&q=8141#fork-hegota` opens `/rattle/eips/?q=8141#fork-hegota`. A single `impl=go` on a former shared path is removed. Other query parameters and fragments survive when the target exists. A Go-only detail with `impl=rattle` opens the Rattle tracker and drops the detail fragment. The redirect uses `location.replace` to avoid adding an extra history entry. It ignores homepages, explicit implementation paths, unknown values and repeated implementation parameters.

Run `ETH2030_LEGACY_IMPL_REDIRECTS=false npm run build` to omit the redirect. With redirects disabled or JavaScript unavailable, the browser displays the static page at the requested path. The site does not store an implementation preference.

The [retired Rattle paths](src/app/rattle/eips/[id]/legacy.ts) cover 93 details and three aliases published before the catalogues split. A direct visit such as `/rattle/eips/eip-7495/` opens `/rattle/eips/` even when legacy query redirects are disabled. The inline redirect keeps query parameters except `impl` and drops the detail fragment. With JavaScript disabled, an HTML refresh opens the unfiltered tracker. These paths stay out of search and the sitemap. A live Rattle record takes precedence if the proposal enters the catalogue later.

See the [release review](../docs/reviews/238-rattle-site/STATUS.md) and [evidence review](../docs/plans/issue-238/EVIDENCE.md).

## EIP catalogues

The [Go tracker](src/data/eips.ts) retains 106 numbered EIPs and 53 roadmap features. [Rattle](src/data/rattleCatalogue.ts) builds a separate inventory from [repository evidence](src/data/rattleEntries.ts). An entry needs a numbered proposal and a reviewed source path at the revision in [projects.ts](src/data/projects.ts). The tracker groups by upgrade or client interface. All four views share protocol diagrams when available. Each has its own search results, navigation order, list filters and sitemap entries. When switching between Go and Rattle, a detail with no counterpart opens the destination tracker.

The 29 December 2026 Rattle review found 124 distinct numbers, including 58 outside the Go tracker. Counts overlap across projects.

| Repository | Numbered entries | Reviewed scope |
| --- | ---: | --- |
| [eth-rattle](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md) | 98 | Execution rules, historical forks, devnet rules and client networking or RPC with source paths |
| [eth-cl-rattle](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md) | 39 | Consensus transitions and client interfaces, including three historical validator standards now maintained as ERCs |
| [evm-rattle](https://github.com/alt-research/evm-rattle/tree/944cb5be7ca492756cb4186a9cbb49e23db8e100) | 37 | EVM rules and tools with code references, including EIP-3155 in the trace writer |
| [leanVM-rattle](https://github.com/alt-research/leanVM-rattle/tree/e4d9b97da10d9114e7ccefc1eaee770137503a1b) | 0 | The reviewed project reports describe VM and signature work without a direct numbered implementation mapping |

Treat the catalogue as a reviewed snapshot. A code path can cover part of a proposal or an experimental fork. For example, EIP-7805 has execution checks with inclusion lists disabled on the reviewed devnets. EIP-7997 and EIP-8163 require no dedicated client change in the matrix. A guest input test for EIP-8025 alone does not qualify. Preserve those distinctions when updating sources. Use [protocol descriptions](src/data/protocolDescriptions.ts) for entries without a shared mechanism diagram. Verify linked files at their pinned revisions, then update the unit and export checks.

## Maintain Blood

The [Blood review](../docs/reviews/pr-243/STATUS.md) covers selected code paths in two clients. The inventory can grow independently of Go and Rattle.

1. Update `bloodProjects` in [projects.ts](src/data/projects.ts) for aliases, supported features, limitations, requirements, build commands, repository URLs and revision pins. Check commands against each README. Keep both card anchors stable. Use current project links for getting started and immutable links for results.
2. Check each number against its proposal and the relevant consensus spec. Add one scoped client reference in [bloodCatalogue.ts](src/data/bloodCatalogue.ts) for each reviewed path. Shared titles and upgrade groups live in [catalogue.ts](src/lib/catalogue.ts). Verify the file and line references whenever a revision changes.
3. Keep tests, private rehearsals and public observations separate in [bloodEvidence.ts](src/data/bloodEvidence.ts). Record the run date when available, the report revision, environment, client pairing and limits. Maintain case counts, run dates, revisions and runners in [bloodRuns.ts](src/data/bloodRuns.ts). Pass an explicit revision to `bloodReport` to retain an older report after a pin changes. Each sample belongs to a specific run and EIP. Only add one when the report and runner identify the same test suite. Leave individual counts unknown for fork-wide results.
4. Review the [Blood roadmap](src/app/blood/roadmap/page.tsx) and [PQ notes](src/app/pq-roadmap/PQRoadmapPage.tsx) alongside those records. Update [Blood tests](tests/blood.test.mjs) and run the local checks below. The website does not fetch upstream data during the build.

When refreshing the Blood records, run the optional source check from `site/` with the paths to both client repositories. The script reads committed files at the pinned revisions using Git. It also accepts directories extracted from those exact archives when all reports share the project pin. Check out or download the revisions first. The script checks links, line bounds, README commands and fixture counts. Review the meaning of each cited code path and the limits of each network experiment separately.

```sh
node --experimental-strip-types scripts/verify-blood.mjs ../../eth-blood ../../eth-cl-blood
```

## Maintain C++

The C++ catalogue covers 16 selected proposals across [eth-cpp](https://github.com/alt-research/eth-cpp/tree/fdb9dd69d0540a56cdd153268cb94d0b49fc7d28) and [eth-cl-cpp](https://github.com/alt-research/eth-cl-cpp/tree/7231fc5ddfa6e4b6d7ffc396e3109fe7394e38e5). Four proposals have records from both clients. Blood and C++ share the [catalogue builder](src/lib/clientCatalogue.ts), [overview](src/components/ClientOverview.tsx), [detail](src/app/eips/[id]/ClientEntryPage.tsx) and [upgrade list](src/app/roadmap/ClientRoadmap.tsx). Each view owns its source records and reports.

1. Refresh the two pins and README commands in [projects.ts](src/data/projects.ts). Keep `#eth-cpp`, `#eth-cl-cpp` and their build anchors stable. Only publish a license link when the repository supplies one. The execution snapshot has no root license file.
2. Review each [client reference](src/data/cppCatalogue.ts) against the EIP and consensus rules used by the relevant network. Compare Hegotá devnet 1 with the later EIP-8141 signing rules and EIP-8483 contract addresses. Keep Engine inclusion-list helpers in the interface group until live enforcement is established. Review the [roadmap](src/app/cpp/roadmap/page.tsx) and [PQ notes](src/app/pq-roadmap/PQRoadmapPage.tsx) at the same time.
3. Record report revisions separately from binary revisions in [cppRuns.ts](src/data/cppRuns.ts). Count execution fixtures per backend and consensus fixtures per host. Releases overlap. The targeted table supports an individual count for EIP-8141 only. The consensus logs separately identify EIP-3076 and EIP-4881.
4. Keep paired ranges, execution history and witness replays separate in [cppEvidence.ts](src/data/cppEvidence.ts). Record who supplied data and finality. A fixed checkpoint replay cannot establish continuous sync. Recheck the boundaries and totals in [verify-cpp.mjs](scripts/verify-cpp.mjs) and update the [regression tests](tests/cpp.test.mjs).

Run the optional source check against local Git repositories or exact archives as described for Blood. The script checks cited files and commands, recomputes fixture counts and checks replay ranges against the published logs. The site build uses the checked-in review data only.

```sh
node --experimental-strip-types scripts/verify-cpp.mjs ../../eth-cpp ../../eth-cl-cpp
```

## Maintain Rattle

1. Add the project ID and record in [projects.ts](src/data/projects.ts). Keep repository case, a lowercase stable target, layer, aliases and purpose. Verify the repository, build, proof, test and license links on GitHub. The homepage, project search and resource lists use that record.
2. Pin each report in [evidence.ts](src/data/evidence.ts). Name the property, build, environment, unit, scope and limitations. Document dates use UTC commit dates. A dated run needs an independent report statement. When a report uses a different pin, update `reportDate`. Keep published experiments at their original revisions if a project pin changes.
3. Use [rattleEntries.ts](src/data/rattleEntries.ts) for EL and CL matrix rows and EVM references. Read the pinned row, the table preamble and the linked code. Verify paths against the repository tree. Record the actual line, case counts and fixture version. Omit missing counts. Preserve shared samples in a single row. Never allocate a fork total to an EIP.
4. In [evidence.ts under lib](src/lib/evidence.ts), qualify direct properties and inapplicable roles. Join broader context through `subjects` in the data file. A source or related experiment does not imply feature support. Unmapped entries stay unknown. Review the [Go tracker](src/data/eips.ts) and the relevant EIP and consensus specifications before changing protocol context.
5. Use `ViewLink` for implementation-specific links in shared components. Notify `urlChanged()` after changing filters with the History API. Keep implementation links and same-page fragments usable as ordinary anchors.
6. Define all four routes for a new shared page, render the appropriate content in each server component and update the sitemap and path list in [implementation.ts](src/lib/implementation.ts). Add regression cases for any new report-only targets.

## Local checks

Use Node 22 and run from `site/`. The browser check uses an installed Google Chrome through the development-only Playwright driver.

```sh
npm ci --no-audit --no-fund
node --experimental-strip-types scripts/verify-eips.ts --files
node --experimental-strip-types --test tests/*.test.mjs
npm run build
node --experimental-strip-types scripts/check-export.mjs
python3 scripts/preview.py
```

In a second terminal, run the following from the same directory. Set `PREVIEW_DIR` to save desktop and mobile screenshots outside the export.

```sh
node --experimental-strip-types scripts/check-views.mjs http://127.0.0.1:43822
```

Run the browser checks against a default build. They block third-party requests and exercise static navigation without scripts, delayed JavaScript, legacy redirects, keyboard and mobile search, history, both themes and anchor clearance. Upstream checks belong in the publication review. The build works from checked-in data.
