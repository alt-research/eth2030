# EIP tracker integration for master

PR #220 landed on the Roadmap branch after that branch had merged into master. This review brings its merge commit `33190edf` forward on top of #225 at `d6b89de8`. The base for [#226](https://github.com/alt-research/eth2030/pull/226) at publication was master at `407c6a6e`. Merge #225 first with a merge commit to retain the shared history.

## Conflict resolution

- Kept the tracker filters, source navigation, diagrams, examples and evidence from #220. Replaced the tracker and detail page arrows with the shared LinkArrow from #225. Kept the focus indicator on the search field wrapper and preserved the detail banner animation.
- Kept the #225 PQ Notes layout and review date. Preserved the report and policy link styles from #220. Combined the homepage metadata layout with the separate trace and arrow styles from #225.
- Extended the export checks to verify the shared arrow structure and direction on every tracker row and each previous or next link.

## Local verification

- Node 22.24.0 passed all 29 site tests. The production build generated 159 routes. Export checks passed. The EIP verifier checked 149 entries and 425 paths with no missing files. The existing EIP-7885 documentation matrix note remains.
- Local Chrome checked the 149 detail layouts at ten widths from 320 to 1440 pixels, all six interactive examples, filtering, keyboard navigation, clipboard feedback, theme changes, search focus and reduced motion.
- Checked Roadmap popovers, PQ Notes, homepage and policy pages. Automated accessibility checks reported no violations in the tested regions of eight sample details, the Roadmap stage list and PQ Notes.
- No changes to the execution client, specification references or shared root trackers.
