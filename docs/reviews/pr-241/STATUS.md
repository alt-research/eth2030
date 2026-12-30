# PR 241 review follow-up

On 30 December 2026, the production export at `19b4da74` returned HTTP 404 for `/rattle/eips/eip-7495/` and `/rattle/eips/feature-quick-slots/`. The [review](https://github.com/alt-research/eth2030/pull/241#discussion_r5084150768) identified 93 dropped details and three aliases.

The export now includes a static redirect to the Rattle tracker for each retired path. A live record takes precedence. The [site guide](../../../site/README.md#legacy-link-redirects) describes query handling and the fallback without JavaScript.

## Local verification

- Loaded the 159 IDs and four aliases from `site/src/data/eips.ts` at `e8650525` and requested each prefixed URL over HTTP from the new export. All 163 returned 200. Of those, 67 served Rattle details and 96 served redirects. An unknown ID returned 404.
- Node 22.24.0 passed all 49 unit tests and verified 454 Go file paths. Both the default build and the build with `ETH2030_LEGACY_IMPL_REDIRECTS=false` produced 400 pages and passed `scripts/check-export.mjs`. The Rattle tracker retains 124 entries and the sitemap retains 295 canonical URLs.
- Chrome passed `scripts/check-views.mjs` against the default build, including direct HTTP requests for both examples, history, blocked application bundles, disabled JavaScript, both themes and narrow viewports. With query redirects disabled, Chrome still opened the tracker from the retired path with and without JavaScript.
