# PQ Notes review status

The updated page is ready for local review at `/pq-roadmap/`. The three research directions show their limitations alongside links to the pinned code and tests. The experimental warning stays visible while readers can expand the historical context. The research date now sits beside the Research notes label in the hero. The site header provides home navigation, so the duplicate return link was removed. All 10 original external destinations remain available. All six code paths were checked at revision `81951e52`.

## Local verification

- All 19 site tests, the production build and static export checks passed.
- Chrome layout checks at 118 widths from 320 to 1920 pixels found no overflow or overlap between the date and illustration.
- Automated accessibility checks reported no violations at five representative sizes in both themes with the scope panel closed and open.
- Verified hover, keyboard and touch interactions, reduced motion, theme switching, back navigation and the native disclosure with JavaScript disabled.

## Shared link arrows

All navigation arrows in this branch use `LinkArrow`. The five directions share one animation. The square and shaft origin stay fixed while the shaft extends and the tip moves forward. Reduced motion keeps the arrow still. Inline arrows stay with the preceding word on narrow screens.

- The export checks cover arrow structure, direction and fallback text glyphs.
- Compared all 4,808 link destinations and their order across 179 generated HTML files with the previous build. No destinations changed.
- Verified hover and return geometry for 36 links in Chrome across home, Roadmap, PQ Notes, the EIP index and detail, Terms, Privacy and 404. Checked keyboard focus, reduced motion and layouts from 320 to 1440 pixels.

## Roadmap stage lists

The seven stage controls under Remaining work open native popovers. The browser anchors each list to its button and chooses the side with more space. Browsers with popovers but without CSS anchor positioning use a centered panel. The stage counts and all 31 entry destinations are unchanged.

- Chrome checks across seven viewport sizes confirmed that all 49 open and close cases preserved the card coordinates, document height and page scroll position. A short-screen check also scrolled to the last item within the panel.
- Tested touch, switching stages, outside clicks, keyboard focus, Escape, automatic dismissal on scroll, link navigation and opening a list without JavaScript. The open panel passed automated accessibility checks.
- The production build, static checks for all seven popover targets and all 19 site unit tests passed.

## EIP filter focus

The search input now draws the focus outline inside the existing border. Chrome checks at 320, 390 and 1440 pixels in both themes confirmed a single 2px focus indicator with no geometry change on click or keyboard focus. Filtering, the production build, export checks and all 19 site tests passed.

## Publication

[PR #225](https://github.com/alt-research/eth2030/pull/225) targets master. After integrating `407c6a6e`, the site build, static export checks and 19 site tests passed on Node 22. The EIP verifier checked 149 entries and found all 425 source paths. It flagged the existing EIP-7885 documentation matrix note. The root review trackers match master.
