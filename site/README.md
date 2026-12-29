# ETH2030 website

Next.js exports separate static pages for ETH2030 Go and ETH2030 Rattle. Go uses `/`, `/eips/` and `/roadmap/`. Rattle uses `/rattle/`, `/rattle/eips/` and `/rattle/roadmap/`. The same path convention covers entry details, post-quantum notes, terms and privacy. Each document contains one implementation. You can read the reports and follow the implementation links without JavaScript. Interactive filtering and search require JavaScript.

### Legacy link redirects

The static export includes a small inline redirect by default. For example, `/eips/?impl=rattle&q=8141#fork-hegota` opens `/rattle/eips/?q=8141#fork-hegota`. A single `impl=go` on a former shared path is removed. Other query parameters and fragments survive. The redirect uses `location.replace` to avoid adding an extra history entry. It ignores the two homepages, explicit Rattle paths, unknown values and repeated implementation parameters.

Run `ETH2030_LEGACY_IMPL_REDIRECTS=false npm run build` to omit the redirect. With redirects disabled or JavaScript unavailable, the browser displays the static page at the requested path. The site does not store an implementation preference.

See the [release review](../docs/reviews/238-rattle-site/STATUS.md) and [evidence review](../docs/plans/issue-238/EVIDENCE.md).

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
