# PR #216 roadmap review

## Hegotá preview correction (2026-12-22)

The [review](https://github.com/alt-research/eth2030/pull/216#discussion_r5014285796)
identified a scheduling change since the November Strawmap. The
[December 11 revision of EIP-8081](https://github.com/ethereum/EIPs/blob/c4f09a4fa8e12556072091e93746f3af99767eff/EIPS/eip-8081.md)
declines FOCIL and Quick Slots. The collapsed preview now links only to
Frame transactions and post-quantum key registration for validators
and builders. Registration spans both layers under
[EIP-8483](https://eips.ethereum.org/EIPS/eip-8483).
The six stages now show 15 preview links in total. The 53 tracker entries
and counts are unchanged. [Issue #213](https://github.com/alt-research/eth2030/issues/213)
tracks the wider fork and detail page updates.

On Node 22 all 18 tests, the production build, static export checks and
425 path checks passed. The EIP-7885 matrix note remains. Chrome showed
no overflow in the summary or previews at 15 widths from 320 to 1440 px.
Both links returned HTTP 200 and the previews reappeared after collapse.

## Merge verification (2026-12-22)

Merged master `c56bf9c6` into PR #216 at `93ab773f`. The only conflict
was in the root STATUS.md. Both root trackers match master, and the
original roadmap entries appear below and in [CHECK.md](CHECK.md).
The site matches the PR head byte for byte. All other files outside this
review directory match master.

On Node 22, all 17 tests passed, the production build generated 159 pages
and the static export checks passed. All 425 package paths resolved.
The verifier still reports the existing EIP-7885 documentation matrix
note. The full Go build in `pkg` and whitespace checks passed.

## Roadmap stage hover (2026-12-22)

Each upgrade now highlights the entire area between dividers on hover or
keyboard focus. The preview links keep their own hover treatment and the
stage stays highlighted when expanded. Chrome checks covered all six
upgrades, both themes, touch, keyboard and reduced motion. The site build,
static export checks and 17 unit tests passed.

## Release gate interactions (2026-12-22)

The Hegotá release gate rows use one full-width hover and click target.
The labels stay steady while the background fades. Supporting browsers
animate opening and closing, with immediate changes for reduced motion.

Chrome verified the edges, row changes, expansion and collapse, keyboard
focus and touch input. Both host pages passed the layout and accessibility
checks. The site build, static export checks and 17 unit tests passed.

## Hegotá verification report (2026-12-22)

The shared roadmap and homepage report compares required native consumer
counts for A–E and lists all four open release gates. Each of the seven
private profiles links to its recorded CI job. Group E tasks and supporting
evidence expand independently. The original 13 destinations are retained.

The production build, static export checks and 17 unit tests passed.
Chrome checks covered both themes at 140 widths on each page, plus
keyboard, touch, direct navigation and interaction without JavaScript.

## Roadmap upgrade summaries (2026-12-22)

The six upgrade summaries now show a goal, the official Glamsterdam
scope or an estimated year, status counts and the number of open items.
Sixteen highlights link to representative entries. Expanding a stage
shows its full list. All 53 entries, tracker labels and targets remain
unchanged.

The site build, 15 unit tests and static export checks passed. Chrome
checks covered 129 widths in both themes, touch and keyboard navigation,
direct links, expansion and collapse with and without JavaScript.

## Roadmap upgrade highlights (2026-12-22)

Each collapsed upgrade shows two links with their layer and tracker
status. Strawmap headliners take priority, with remaining slots filled
in tracker order. Opening a row replaces its preview with the full list.
The six upgrades retain all 53 entries and their previous counts.

Chrome verified the two themes at 64 widths, keyboard and touch links,
fragment navigation, and preview restoration after collapsing a row.
The production build, export checks and 14 unit tests passed.

## Roadmap resource arrows (2026-12-22)

All three resource links now use an explicit arrow direction. The square
tail stays fixed while the shaft extends and the tip keeps its shape.
Hover and keyboard focus now extend the shaft by 25% (about 2.6px on
desktop), half its previous travel. Timing stays at 230ms out and 160ms back.
Reduced motion keeps the color feedback with a stationary arrow.

Chrome checks covered both themes at 19 widths, rapid pointer changes,
keyboard focus, touch links and reduced motion. The production build,
13 tests and export checks passed.

## Roadmap hierarchy (2026-12-22)

The roadmap compares six upgrades in a connected list. Each segment
represents one tracker entry. Expand a row to see its scope, status counts
and links by layer. The verification section keeps Hegotá's private test
results and outstanding public release gates visible. Remaining work
shows 29 upgrade entries and two later proposals before supporting records.

The default page height at 1440px fell from 7,622px to 1,686px. Chrome
verified all 180 main-content link destinations, the original anchors and
the order of the 53 linked upgrade entries. Checks covered 64 widths in
both themes, keyboard and touch, reduced motion, native disclosures without
JavaScript, and navigation from search, home and EIP details. Automated
accessibility checks passed on mobile and desktop.

The production build, 13 tests, static export and 425 file references
passed. The existing EIP-7885 documentation matrix note remains.
