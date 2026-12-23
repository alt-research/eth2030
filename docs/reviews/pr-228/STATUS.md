## Hegotá roadmap and Izar (2026-12-23)

[Issue #213](https://github.com/alt-research/eth2030/issues/213) now tracks
the [17 December scope](../../EIP_TRACKER.md#fork-placement-baseline) across
the homepage, roadmap, tracker, search and remaining work. All seven entries
have numbered pages. The 22 December decisions appear separately. Izar keeps
`#fork-i`. FOCIL retains its historical Heze evidence under long-term research.
The Frame and registration pages distinguish the tested profiles from the
21 December drafts. No client behavior or fork activation changed.

The production build generated 172 pages. All 31 site tests, export checks,
442 package paths, the Go build and focused tests in seven Go packages passed.
The verifier still notes the existing EIP-7885 matrix omission. Chrome checks
covered both themes at 320, 375, 768, 1024 and 1440 pixels, including search,
keyboard navigation, legacy links and the remaining-work lists.

## Integration with master

The original PR head was `f3a54047dc282a72caee9c677a12107473ce49da`. The merge with `a045027a4f06679b5dd84fc6ffebd50be05c5351` moved the issue #213 records here and kept both shared trackers identical to master. The results above describe the original feature validation.

The merge changed seven site files tracked by Hegota A and E. The qualifier verified the Go inputs against `ad29eca9`, reused its full, race, LeanVM, binary, vet and baseline receipts, and preserved the [prior reports](qualification-history/receipt.json). Both Python modes passed 183 tests each. All 15 Hegota scripts and the compiled lab check passed.

The merged tree passed 31 site tests, a 172-page production build and the static export check. The tracker resolved all 442 package paths. A fresh Go build and tests for `rpc/ethapi`, `rpc/types` and `node/backend` passed.
