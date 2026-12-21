# ETH2030 site discovery

The site now exports robots.txt, sitemap.xml, and llms.txt. Each of the 155 HTML routes in the sitemap has a self-referencing canonical URL. The homepage identifies ETH2030 as experimental source code and links to the repository in its structured data.

The site's EIP file verification, static build and export checks passed locally on Node.js 22. The browser check verified that the EIP tracker filters still work and that the crawler endpoints are served by the static export. Hosted status is tracked in [PR #206](https://github.com/alt-research/eth2030/pull/206).
