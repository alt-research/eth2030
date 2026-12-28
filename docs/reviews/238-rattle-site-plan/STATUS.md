# Issue 238 design review

28 December 2026, branch `docs/238-rattle-site-plan` based on `e62871d7`. [Design and release plan](../../plans/issue-238/README.md), [publication decisions](../../plans/issue-238/EVIDENCE.md) and [source inventory](../../plans/issue-238/INVENTORY.md).

Scope is research and design. The production website, client code, reference submodules and deployment are unchanged. The issue had no comments when reviewed. The local reference directories were unpopulated. The review used upstream documents at the repository's gitlink revisions, plus newer explicit site and client pins for the reviewed Glamsterdam list and the Izar draft.

## Baseline checks

Ran in `site/` with Node 22.24.0, npm 10.9.9 and the existing dependencies.

| Command | Observed outcome |
| --- | --- |
| `node --experimental-strip-types scripts/verify-eips.ts --files` | Passed. 159 entries, 100 matrix rows parsed and 454 paths checked with none missing. |
| `node --experimental-strip-types --test tests/*.test.mjs` | 35 passed, no failures or skips. |
| `npm run build` | Passed. Next.js 16.4.5 generated the static export. |
| `node --experimental-strip-types scripts/check-export.mjs` | Passed. The existing module-type warning was non-blocking. |

Chrome against the local static export showed a 55 px header including its border. The 320 and 1024 px light layouts and 390 and 1280 px dark layouts had no horizontal homepage overflow. The desktop menu left 80 px before Search at 1024 and 298 px at 1280. Direct entry to `/roadmap/?impl=rattle#fork-i` opened the Izar disclosure but kept Go navigation. The filtered tracker linked to `/eips/eip-8141/` without the query. Searching for Rattle or evm-rattle gave no result. These observations describe the baseline.

## Document and interaction checks

The worksheet has 159 distinct IDs corresponding to exported pages. Checked the EL and CL matrix line links, EL count pairs and EVM mentions against the pinned files. Compared all 16 resource destinations and four issue report links with GitHub's rendered documents. Resolved 25 referenced GitHub blob documents, checked named fragments and verified local Markdown targets. Compared the saved sample headers, blocks, configuration and genesis response with the table of slots, times and roots.

A separate interactive design sample exercised Go and Rattle, the Izar view change, search by validator and CL, EIP-2537 and the EIP-7495 gap. Its grid fit 320, 736 and 1024 CSS pixels without horizontal overflow. The sample illustrates selected journeys. Its displayed URLs simulate navigation. Browser history, cold loads, coverage of the full tracker and production accessibility checks belong to the implementation.

## Evidence limits

The public Hegotá explorer returned an HTTP 403 challenge. The public beacon API supplied all five sample headers and blocks. The last example falls after the stated cutoff. The full proposal list and binary identities remain unverified. Before publishing that total, reconcile the discrepancy described in the publication review. Keep the issue's v17 leanVM example distinct from the inspected v18 protocol snapshot of the port.

The inventory is a snapshot of explicit references in selected documents. It excludes negative sections and does not measure implementation coverage. No tests or proof jobs from the four external repositories were run. Future implementation work includes all proposed navigation, data, rendering and accessibility regression checks and the production PR previews.
