# ETH2030 website

Next.js exports separate static pages for ETH2030 Go and ETH2030 Rattle. Go uses `/`, `/eips/` and `/roadmap/`. Rattle uses `/rattle/`, `/rattle/eips/` and `/rattle/roadmap/`. The same path convention covers entry details, post-quantum notes, terms and privacy. Each document contains one implementation. You can read the reports and follow the implementation links without JavaScript. Interactive filtering and search require JavaScript.

### Legacy link redirects

The static export includes a small inline redirect by default. For example, `/eips/?impl=rattle&q=8141#fork-hegota` opens `/rattle/eips/?q=8141#fork-hegota`. A single `impl=go` on a former shared path is removed. Other query parameters and fragments survive when the target exists. A Go-only detail with `impl=rattle` opens the Rattle tracker and drops the detail fragment. The redirect uses `location.replace` to avoid adding an extra history entry. It ignores the two homepages, explicit Rattle paths, unknown values and repeated implementation parameters.

Run `ETH2030_LEGACY_IMPL_REDIRECTS=false npm run build` to omit the redirect. With redirects disabled or JavaScript unavailable, the browser displays the static page at the requested path. The site does not store an implementation preference.

The [retired Rattle paths](src/app/rattle/eips/[id]/legacy.ts) cover 93 details and three aliases published before the catalogues split. A direct visit such as `/rattle/eips/eip-7495/` opens `/rattle/eips/` even when legacy query redirects are disabled. The inline redirect keeps query parameters except `impl` and drops the detail fragment. With JavaScript disabled, an HTML refresh opens the unfiltered tracker. These paths stay out of search and the sitemap. A live Rattle record takes precedence if the proposal enters the catalogue later.

See the [release review](../docs/reviews/238-rattle-site/STATUS.md) and [evidence review](../docs/plans/issue-238/EVIDENCE.md).

## EIP catalogues

The [Go tracker](src/data/eips.ts) retains 106 numbered EIPs and 53 roadmap features. [Rattle](src/data/rattleCatalogue.ts) builds a separate inventory from [repository evidence](src/data/rattleEntries.ts). An entry needs a numbered proposal and a reviewed source path at the revision in [projects.ts](src/data/projects.ts). The tracker groups by upgrade or client interface. Rattle and Go share protocol diagrams when available. Each has its own search results, navigation order, list filters and sitemap entries. Switching from a detail with no counterpart opens the destination tracker.

The 29 December 2026 review found 124 distinct numbers, including 58 outside the Go tracker. Counts overlap across projects.

| Repository | Numbered entries | Reviewed scope |
| --- | ---: | --- |
| [eth-rattle](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md) | 98 | Execution rules, historical forks, devnet rules and client networking or RPC with source paths |
| [eth-cl-rattle](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md) | 39 | Consensus transitions and client interfaces, including three historical validator standards now maintained as ERCs |
| [evm-rattle](https://github.com/alt-research/evm-rattle/tree/944cb5be7ca492756cb4186a9cbb49e23db8e100) | 37 | EVM rules and tools with code references, including EIP-3155 in the trace writer |
| [leanVM-rattle](https://github.com/alt-research/leanVM-rattle/tree/e4d9b97da10d9114e7ccefc1eaee770137503a1b) | 0 | The reviewed project reports describe VM and signature work without a direct numbered implementation mapping |

Treat the catalogue as a reviewed snapshot. A code path can cover part of a proposal or an experimental fork. For example, EIP-7805 has execution checks with inclusion lists disabled on the reviewed devnets. EIP-7997 and EIP-8163 require no dedicated client change in the matrix. A guest input test for EIP-8025 alone does not qualify. Preserve those distinctions when updating sources. Use [Rattle descriptions](src/data/rattleDescriptions.ts) for entries without a shared mechanism diagram. Verify linked files at their pinned revisions, then update the unit and export checks.

## Maintain the catalogue

1. Add the project ID and record in [projects.ts](src/data/projects.ts). Keep repository case, a lowercase stable target, layer, aliases and purpose. Verify the repository, build, proof, test and license links on GitHub. The homepage, project search and resource lists use that record.
2. Pin each report in [evidence.ts](src/data/evidence.ts). Name the property, build, environment, unit, scope and limitations. Document dates use UTC commit dates. A dated run needs an independent report statement. When a report uses a different pin, update `reportDate`. Keep published experiments at their original revisions if a project pin changes.
3. Use [rattleEntries.ts](src/data/rattleEntries.ts) for EL and CL matrix rows and EVM references. Read the pinned row, the table preamble and the linked code. Verify paths against the repository tree. Record the actual line, case counts and fixture version. Omit missing counts. Preserve shared samples in a single row. Never allocate a fork total to an EIP.
4. In [evidence.ts under lib](src/lib/evidence.ts), qualify direct properties and inapplicable roles. Join broader context through `subjects` in the data file. A source or related experiment does not imply feature support. Unmapped entries stay unknown. Review the [Go tracker](src/data/eips.ts) and the relevant EIP and consensus specifications before changing protocol context.
5. Use `ViewLink` for implementation-specific links in shared components. Notify `urlChanged()` after changing filters with the History API. Keep implementation links and same-page fragments usable as ordinary anchors.
6. Define both routes for a new shared page, render the appropriate content in each server component and update the sitemap and path list in [implementation.ts](src/lib/implementation.ts). Add regression cases for any new report-only targets.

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
