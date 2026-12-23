# PQ Notes review status

The updated page is ready for local review at `/pq-roadmap/`. The three research directions show their limitations alongside links to the pinned code and tests. The experimental warning stays visible while readers can expand the historical context. The research date and all 11 existing link destinations are preserved. All six code paths were checked at revision `81951e52`.

## Local verification

- All 19 site tests, the production build and static export checks passed.
- Chrome layout checks found no overflow across 118 widths from 320 to 1920 pixels.
- Automated accessibility checks reported no violations at five representative sizes in both themes with the scope panel closed and open.
- Verified hover, keyboard and touch interactions, reduced motion, theme switching, back navigation and the native disclosure with JavaScript disabled.
