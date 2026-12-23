# PQ Notes review status

The updated page is ready for local review at `/pq-roadmap/`. The three research directions show their limitations alongside links to the pinned code and tests. The experimental warning stays visible while readers can expand the historical context. The research date now sits beside the Research notes label in the hero. The site header provides home navigation, so the duplicate return link was removed. All 10 original external destinations remain available. All six code paths were checked at revision `81951e52`.

## Local verification

- All 19 site tests, the production build and static export checks passed.
- Chrome layout checks at 118 widths from 320 to 1920 pixels found no overflow or overlap between the date and illustration.
- Automated accessibility checks reported no violations at five representative sizes in both themes with the scope panel closed and open.
- Verified hover, keyboard and touch interactions, reduced motion, theme switching, back navigation and the native disclosure with JavaScript disabled.
