# ETH2030 website

The Next.js export has two overview paths, `/` for ETH2030 Go and `/rattle/` for ETH2030 Rattle. Shared protocol and policy pages accept one `impl=rattle` parameter. Unknown or repeated values select Go. The site never stores the choice. Theme storage remains separate. See the [release review](../docs/reviews/238-rattle-site/STATUS.md) and [evidence review](../docs/plans/issue-238/EVIDENCE.md).

## Maintain the catalogue

1. Add the project ID and record in [projects.ts](src/data/projects.ts). Keep repository case, a lowercase stable target, layer, aliases and purpose. Verify the repository, build, proof, test and license links on GitHub. The homepage, project search and resource lists use that record.
2. Pin each report in [evidence.ts](src/data/evidence.ts). Name the property, build, environment, unit, scope and limitations. Document dates use UTC commit dates. A dated run needs an independent report statement. When a report uses a different pin, update `reportDate`. Keep published experiments at their original revisions if a project pin changes.
3. Use [rattleEntries.ts](src/data/rattleEntries.ts) for EL and CL matrix rows and EVM references. Read the pinned row, the table preamble and the linked code. Verify paths against the repository tree. Record the actual line, case counts and fixture version. Omit missing counts. Preserve shared samples in a single row. Never allocate a fork total to an EIP.
4. In [evidence.ts under lib](src/lib/evidence.ts), qualify direct properties and inapplicable roles. Join broader context through `subjects` in the data file. A source or related experiment does not imply feature support. Unmapped entries stay unknown. Review the [Go tracker](src/data/eips.ts) and the relevant EIP and consensus specifications before changing protocol context.
5. Use `ViewLink` for internal links on shared pages and `ByView` for project-specific content. Notify `urlChanged()` after changing a query with the History API. Keep implementation choices and same-page fragment links usable as ordinary anchors. Add regression cases for any new report-only targets.

## Local checks

Use Node 22 and run from `site/`. The browser check uses an installed Google Chrome through the development-only Playwright driver.

```sh
npm ci --no-audit --no-fund
node --experimental-strip-types scripts/verify-eips.ts --files
node --experimental-strip-types --test tests/*.test.mjs
npm run build
node --experimental-strip-types scripts/check-export.mjs
python3 -m http.server 43822 --bind 127.0.0.1 --directory out
```

In a second terminal, run the following from the same directory. Set `PREVIEW_DIR` to save desktop and mobile screenshots outside the export.

```sh
node --experimental-strip-types scripts/check-views.mjs http://127.0.0.1:43822
```

Run the browser checks after the build completes. They block third-party requests and exercise delayed JavaScript, the static fallback, selection, copied URLs, keyboard and mobile search, history, both themes and anchor clearance. Upstream checks belong in the publication review. The build works from checked-in data.
