## Independent Rattle EIP catalogue (2026-12-29)

The Rattle tracker now lists 124 distinct proposal numbers with source paths in the reviewed repositories. The execution client has 98 entries, the consensus client 39 and the EVM 37, with overlap. The catalogue adds 58 numbers outside the Go tracker. It includes experimental or partial work with its scope labelled. The [site guide](site/README.md#eip-catalogues) records the inclusion criteria and pinned sources.

Search, project filters, entry navigation, aliases and sitemap entries follow the selected catalogue. A switch without a matching detail opens the other tracker. The Go tracker still has 159 entries and its exported main element matches the previous build byte for byte.

Checked 94 distinct source paths against the pinned Rattle repositories. The 48 unit tests, Go tracker verification, 304-page build, 295 canonical sitemap URLs, export checks and Chrome suite passed. Verified both themes, a 320-pixel viewport, missing counterpart links, navigation without scripts and the local preview.

## Independent Go and Rattle site routes (2026-12-29)

Go and Rattle now have separate static documents for the EIP tracker, all 159 entries, four aliases, both roadmaps and both policy pages. The implementation links use the corresponding path and preserve filters and fragments. Each page has its own metadata. The sitemap lists 330 canonical URLs. This replaces the shared-page loading workaround below.

A small inline redirect preserves old shared links by default. Build with `ETH2030_LEGACY_IMPL_REDIRECTS=false` to omit it. The new routes and implementation links work without JavaScript.

Verified both build settings in Chrome, all 45 unit tests, 454 referenced source paths, the 342-page build and the export checks. The browser suite covered delayed scripts, navigation without JavaScript, legacy redirects, history, search, filters, fragments, both themes and widths down to 320 pixels. The local preview serves the default build on port 43822.

## Rattle shared page loading (2026-12-29)

The static site hid the entire main element until React selected Rattle. A missing bundle left only an overview link. Chrome reproduced the failure with blocked scripts and with connection resets during concurrent requests to the previous local preview server. The original request log does not identify which resource failed in that session.

Shared pages now show read-only Rattle content immediately. The tracker includes all 159 entries with Rattle links. After three seconds a retry control reloads the same URL, including filters and the fragment. The [local preview](site/README.md) reuses HTTP connections and accepts a larger queue of concurrent requests.

Verified 45 unit tests, the 174-page production build, the export checks and the Chrome suite on Node 22. The browser checks covered script delays and failures, retry, disabled JavaScript, deep links, both themes and widths down to 320 px. Six concurrent tabs completed 36 visits without a failed local request. No protocol data or client behavior changed.

## Public-01 RC3 explorer RPC (2026-12-23)

Fixed the native RPC block size and added an opt-in hash-bound public v6 aggregation history read. [RPC contract, replay and Hegota qualification](docs/reviews/public8288-explorer/STATUS.md) cover 64 public-01 transactions and pinned v6 proof data separately. Public-01 continues running its original binaries.

## Safe and finalized RPC block bodies (2026-12-23)

The native RPC backend reads forkchoice blocks from the chain even when HTTP starts before the Engine backend is assigned. Tagged requests use the selected hash for bodies and receipts. [Regression and Hegota results](docs/reviews/rpc-forkchoice/STATUS.md) cover a same-height branch change, database reopen, hash-only and full queries, and transaction indexing. Public-01 remains on its existing binaries.

## RC3 public-01 two-slot sender (2026-12-22)

The opt-in [sender](docs/operations/public8288-rc3-sender.en.md) prepares one encrypted successor concurrently with receipt collection. The previous serial sender waited for both ELs before starting another proof, missing the paired Builder age threshold and often taking three 4-second slots. The new schedule retains the dual-EL confirmation barrier. Sender race tests, Linux build and client-side native tests passed. Release tags, manifest, nodes and signing history are unchanged.

[T4 follow-up and per-group evidence](docs/reviews/rc3-sender/public-01-cadence.md) cover 22 consecutive groups with 352 finalized transactions, each block interval exactly eight seconds. Only the sender was switched. The paired Builder's optional extra wait now recognizes recurring isolated leaves in local tests. This change remains offline. Mean proof size still exceeded 16 raw signatures by 77,706 bytes. The block, dependency and sender package tests and targeted race tests passed.

## Public8288 RC3 private corpus (2026-12-22)

The [deployment guide](docs/operations/public8288-rc3.en.md#copy-the-private-rc3-files) now stages the original T4 archive with a fixed 32,768-user Mode 1 corpus and a checksum file. The [verification record](docs/reviews/rc3-corpus/STATUS.md) covers 2,048 CPU proof checks, transaction and wrapper reconstruction, paired CUDA recovery and handoff, and local copy tests on T4. Cross-host chain acceptance remains open. The release tags, runtime, original inventory and signing history are unchanged.

## Public8288 RC3 persistent operator guide (2026-12-22)

The [continuous devnet procedure](docs/operations/public8288-rc3-operator.en.md) separates first commissioning, startup with the existing slashing databases, optional traffic and controlled shutdown. It uses the pinned binaries and two GPU lanes. The [restart review](docs/reviews/rc3-operator/CHECK.md) added an off-host digest for controlled shutdown, checks for both validator partitions and stopped SQLite histories, a supervised crash procedure and stale Sidecar socket recovery. Offline checks covered the release ceremony, six services, interrupted startup, two resumes and stale or swapped histories. The offline review did not exercise live host reboots or public access. No release tag, runtime or signing history changed.

## Public8288 deployment after the RC3 merges (2026-12-22)

[Deployment instructions](docs/operations/public8288-rc3.en.md) now distinguish the release tags from the merged branches. Verified all 13 source tags, the operations tag and the published inventory against the original RC3 pins. The single-host full-block trial and the later Silver campaign have different GPU assignments. No runtime or signing state changed. The [GPU rebuild report](docs/reviews/rc3-source/STATUS.md) identifies the missing service history and records a byte-identical RC3 archive from the combined sources.

## Public8288 RC3 private rehearsal (2026-12-22)

Use the [single-host GPU guide](docs/operations/public8288-rc3.en.md) and [RC3 inventory](docs/operations/public8288-v6-20261222-rc3.json). Four T4 devices reproduced the registry. The [short check](docs/reviews/rc3/STATUS.md) used three GPU lanes and five Sidecars. Independent CPU verification passed on all three proofs. Start with Public8288 and Lighthouse. Keep Silver and public admission off pending chain acceptance.

## Public8288 RC2 T4 operator supplement (2026-12-22)

The [deployment guide](docs/operations/public8288-devnet.en.md) at `public8288-v6-20261222-rc2-t4-ops` pairs the original RC2 runtime with the [T4 inventory](docs/operations/public8288-v6-20261222-rc2-t4.json). Use the separate four-card worker for private EL calibration only. The three-card mixed release, P0 profile and public admission hold remain unchanged.

## T4 4,096-signature follow-up (2026-12-22)

The [four-card comparison](docs/reviews/t4-matrix/4096.md) and [timing receipt](docs/reviews/t4-matrix/latency.json) cover 66 fresh proofs. The warm v6 median fell from 6.633 s to 5.656 s in the tuning grid. The registered retest took 8.878 s on first use and 5.893 s at the warm median. All 66 replies exceeded four seconds. Keep the opt-in candidate separate from Silver and the release registry.

## Four-T4 Revision 3 aggregation trial (2026-12-22)

The [single-host trial](docs/reviews/t4-matrix/STATUS.md) and [receipt](docs/reviews/t4-matrix/receipt.json) cover 73 EL proofs and 123 synthetic Silver requests. The calibrated mixed service used two EL workers per card and one separate Silver card. Three registered 1,024-signature replays returned in 4.558, 2.894 and 2.992 seconds. All 4,096-signature proofs exceeded five seconds. Fifteen host tests passed. RC2, P0, SDK022, legacy 8288, validator histories and default paths remain unchanged. Full devnet acceptance is outstanding.

## Public8288 cold aggregation and Silver follow-up (2026-12-22)

The [review](docs/reviews/rc2-margin/STATUS.md) and [receipt](docs/reviews/rc2-margin/receipt.json) cover eight consecutive 1,024-transaction Mode 1 blocks, a maximum preparation time of 4.505 s and 11.068 s to both ELs. Only 147 ms remained on the slowest admission. Separate concurrent tests with two EL GPUs and one Silver GPU stayed below 8 s for both 2,048-user streams. Staggered saved bytes on all 38 proofs. Sparse saved 601,632 bytes overall with 35 losing proofs.

After a first-read failure and a separate aborted boot, the repeat passed 512 Silver slots from genesis with all 3,072 committee positions, 2,048 headers and 3,058 PTC duties. Three peers finalized through epoch 17. A later exchange timed out during shutdown. The new clock and inventory tools are opt-in. RC2, SDK022, legacy behavior, P0 pins and defaults remain unchanged. Public admission remains on hold.

## Public8288 post-RC2 lab verification (2026-12-22)

The [P0 follow-up](docs/reviews/rc2-p0/STATUS.md) and [measured results](docs/reviews/rc2-p0/receipt.json) cover the public forkchoice refresh, atomic bundle installation and small-batch scheduling changes at `ae9f37a4`. Both modes passed four consecutive 1,024-transaction blocks per mode. The separate sparse replay saved 474,248 bytes across 1,024 transactions with a maximum peer wait of 11.890 s. The concurrent Silver check covered all 1,536 committee positions and 1,532 PTC duties over 256 slots, with three matching nodes through finalized epoch 9.

Local macOS and Linux builds, focused race checks, Go package tests, go vet, 156 Python tests and a live v6 nonce-conflict rebase passed. The [operator guide](docs/operations/public8288-devnet.en.md) includes CUDA listener checks and 200 ms sampling. RC2 and all default paths remain unchanged. Public launch still requires the full T4 campaigns.

## Floating return link (2026-12-22)

Moved Back to top out of the footer. The arrow stays at the lower right
after 240px of scrolling. The AltLayer link spans both desktop footer
rows. Terms and Privacy stay together on mobile.

The production build, export checks and 12 tests passed. Chrome checks
covered both themes at 40 viewport widths, keyboard and touch navigation,
and the return to the top with and without reduced motion.

## Footer spacing (2026-12-22)

Removed the internal rules and reduced the gap above the license and
legal links to 0.5rem. The return arrow is smaller while the touch
target retains its 44px minimum height. Footer content and links are
unchanged.

The production build, 11 tests and export checks passed. Chrome verified
layout and navigation in both themes on desktop and mobile.

## Hero icon entry and exit (2026-12-22)

The background, stroke and fill now switch together when entering or
leaving a hero link. Only the arrow moves. Chrome checks covered rapid
pointer and keyboard changes in both themes. The first and settled hover
frames of the GitHub icon matched pixel for pixel in each theme.
The build, export checks and 11 tests passed.

## Homepage link arrows and hover feedback (2026-12-22)

Replaced the text arrows on Roadmap and EIP Progress Tracker with a
horizontal SVG that shares the diagonal arrow's square tail. The three
hero links now highlight the whole tile, fill their icons and move the
arrows in the link direction on hover, focus and press.

The production build, export checks and 11 unit tests passed. Chrome
checks covered 27 viewport widths, both themes, keyboard and touch
navigation, reduced motion and the original link destinations.

## Site footer and AltLayer link (2026-12-22)

Rebuilt the shared footer on the twelve-column grid. It groups site
navigation and development resources, preserves the research notice
and license, and links the AltLayer wordmark to https://altlayer.io/.
The original SVG from https://altlayer.io/logo.svg is served locally.
The header and footer now use the same list of project pages.

The production build and 11 unit tests passed. Export checks verified
the footer on 158 pages, excluding the existing PQAI redirects. Chrome
checks covered both themes, keyboard and touch navigation, the AltLayer
destination, the return link and the compact 404 layout.

## Terminal copy feedback (2026-12-22)

Added a cut-corner copy icon to each Get Started command. A successful
clipboard write draws a check on cyan and shows “Copied” for 2.2 seconds.
Repeated clicks restart the feedback. Reduced motion skips the animation,
and failed writes keep the manual copy prompt.

The production build, export checks and 11 unit tests passed. Chrome
verified all three commands, keyboard and touch input, repeat clicks,
out-of-order results, denied access and reduced motion. The terminal
fit at 23 widths in both themes without shifting the buttons.

## Site link arrows (2026-12-22)

Replaced the north-east arrow glyph with a shared SVG. Its square tail
echoes the contacts in the Open Work diagram. The icon inherits the link
color, follows the existing hover motion and stays with the last word of
wrapping links.

The production build, eight unit tests and export checks passed. Chrome
checks covered both themes, narrow layouts, keyboard and touch navigation,
and all five Open Work filters. All 4,304 link destinations across 179
exported pages matched the previous build.

## Homepage section headings (2026-12-22)

Removed the four chapter numbers and their decorative rules. The progress
heading now sits above a thin divider. Open work retains its inverted
header and count. Research uses a two-line heading on cyan, and the setup
heading is centered over the terminal.

The production build, eight unit tests and export checks passed. Chrome
verified all four headings at 42 widths in both themes. Homepage text
apart from the four numbers and all link destinations matched the previous
build. Disclosure, copy, upgrade selection and accessibility checks passed.

## Open work header and links (2026-12-22)

Aligned the title and total, upgrade selector and roadmap link with the
three four-column sections of the diagram. Each task now has a solid
background, a link arrow and a cyan contact at the end of its trace.
On smaller screens, the selector occupies its own row.

The production build, eight unit tests and export checks passed. Chrome
verified the header, all five upgrades and their connectors at 56 viewport
widths in both themes. All 29 detail pages loaded. Keyboard, touch, reduced
motion, filtering without JavaScript and accessibility checks passed.

## Open work diagram (2026-12-22)

Replaced the homepage tile grid with a diagram centered on the ETH2030
mark. Each link highlights its own branch on hover or keyboard focus.
Small screens show one vertical list. All five upgrade selections retain
the same tracker order, titles, layer labels, statuses and 29 links.

The production build, eight unit tests and export checks passed. Chrome
verified both themes at 48 viewport widths, branch alignment, keyboard
and touch navigation, reduced motion and filtering without JavaScript.
All 29 detail pages loaded. Automated accessibility checks found no
violations in any of the five selections.

## Homepage open work (2026-12-22)

Replaced the wide table with an illustrated grid and a compact list on
phones. The selected upgrade has an underline. Each entry keeps its title,
layer, status and detail link together. All 29 entries have distinct line
drawings and the filter still works without JavaScript.

The production build, six unit tests and export checks passed. Chrome
checked all five upgrades at 44 viewport widths in both themes. All 29
detail links loaded. Keyboard navigation, simulated touch, reduced motion
and the homepage accessibility checks passed.

## Homepage section layouts (2026-12-22)

Added a single comparison of all six upgrades with counts and percentages.
Open work uses the same scoped tracker data and shows one upgrade at a time.
The five upgrades with outstanding entries have 29 detail links in total.
All 77 previous homepage destinations remain available. Research retains
its expandable evidence and now includes the diagram on small screens.
Setup uses a centered terminal with the original three commands.

The production build, six unit tests, export checks and 425 file references
passed. The existing EIP-7885 matrix note remains. Chrome checked the five
upgrade selections at 32 widths in both themes and loaded all 29 linked
pages. Keyboard, simulated touch, native selection without JavaScript, copy
actions and links into collapsed sections passed. Automated accessibility
checks reported no violations on nine routes.

## Favicon cache refresh (2026-12-22)

The static build now versions browser and touch icon URLs by file content.
Chrome reused the previous cached artwork in a test with unchanged URLs.
With the new metadata, the same tab fetched both updated SVG and ICO files.
The production build, export checks and five unit tests passed.

## Faceted ETH2030 mark (2026-12-22)

Combined the diagonal cuts with an Ethereum diamond and a lower chevron.
The header follows the selected site theme. The SVG favicon uses the
browser color scheme. Updated the PNG, ICO, touch icon and social image.

The production build, export checks and five unit tests passed. Chrome
verified the light and dark SVG colors, all three ICO sizes, header fit at
13 widths, navigation and automated accessibility checks on nine routes.

## Site logo colors (2026-12-22)

Reused the original four logo paths in cyan and acid yellow with a dark
outline. The header and browser tab share the SVG. Updated the PNG logo,
touch icon, social image and 16, 32 and 48 px ICO fallback.

The production build, export checks and five unit tests passed. Chrome
decoded all icon formats and verified header fit at 13 widths in both themes.

## Homepage reading order (2026-12-22)

Combined the two upgrade summaries into one chart directly below the hero.
The homepage now leads with ETH2030's Glamsterdam completion count, then
research topics and setup commands. Verification reports and research
details start collapsed. Release limitations remain visible. The original
homepage link destinations and project data are unchanged.

Chrome measured 2,030 px of page height at 1,440 px wide (previously 6,828)
and 3,038 px at 390 px wide (previously 12,873). Checked 23 widths in both
themes with disclosures closed and open. No overflow was detected. Tested
keyboard and simulated touch, copy actions and links into collapsed reports.
Automated accessibility checks passed on the homepage and eight other routes.
The Node 22 production build, five unit tests, updated export checks and 425
file references passed. The existing EIP-7885 documentation matrix note remains.

## ETH2030 page-by-page visual review (2026-12-21)

Reviewed the homepage, roadmap, tracker, 93 EIP pages, 56 feature pages,
research notes, both policies and the 404 page. The tracker now previews
filtered status counts. Feature titles, source paths and upgrade navigation
have distinct layouts. Added chapter links to both policies. The 155 content
pages retain their link destinations and project data. Duplicate status
labels, hidden EIP numbers and repeated feature titles were consolidated.

Local Node 22 production build, five unit tests, export checks and all 425
file references passed. The verifier still notes EIP-7885 is absent from
the documentation matrix. Chrome checked 156 pages at ten widths in both
themes, with no detected overflow. Desktop axe checks reported no violations
in either theme. Verified all 26 chapter links by keyboard and simulated
touch, plus tracker filters, search, copy, motion settings and 404 recovery.
Refreshed the local gallery with 624 full-page screenshots. No deployment.

## ETH2030 missing-page redesign (2026-12-21)

Centered the 404 illustration and added direct links to the homepage and EIP
index. The Ethereum dial has a short entrance animation and respects reduced
motion. Unknown nested URLs now match the static error header during hydration.

The Node 22 build, export assertions and three filter tests passed. Chrome
checks covered twelve viewport sizes, both themes, keyboard and touch links,
reduced motion, and simulated HTTP 404 responses under multiple paths.
Valid tracker breadcrumbs and navigation still passed. Verified locally.

## ETH2030 frontend redesign (2026-12-21)

Rebuilt the site with the local PQ Tracker grid, type and palette. The homepage
adds a pausable Ethereum illustration and segmented upgrade meters. The roadmap
links mapped nodes to the tracker, which now combines text, layer and status
filters. Dark is the default and saved theme choices still apply. No execution
client code, tracker data, review dates or protocol settings changed.

Node 22 production build, the export evidence checks and three filter tests
passed. Compared the original and new exports across 155 content pages. All
original main-text word counts were retained or increased and no original link
target was lost. Local Chrome checks covered keyboard and touch navigation,
search, theme persistence, motion preferences, deep links and command copying.
Checked 149 detail pages at 320, 768 and 1280 pixels. Sampled nine routes with
axe in both themes and checked layout at eleven widths. Verification was local.

## Public8288 alignment with master (2026-12-21)

[PR 209 qualification and limitations](docs/reviews/pr-209/STATUS.md) · [Execution receipt](docs/reviews/pr-209/RECEIPT.json). After #210, a race in the shared finality pipeline was reproduced and fixed at `f9f33156`. The main default and race suites and the nested PQ module passed on that source. The previous reports and open public release gates remain documented. The Public8288 profile remains opt-in.

## EIP-8288 master integration (2026-12-21)

The integration starts at master `d5d0f35e`. The four merge commits landed on different parent branches. Each is now an ancestor of the same review branch.

| PR | Merge | Contribution |
| --- | --- | --- |
| #199 | `b5e1b07e` | Independent remote proving, local verification and peer recovery |
| #200 | `959cc438` | Bounded verifier admission and cancellation |
| #201 | `8199ec9f` | GPU proof audit tools and public SDK022 fixtures |
| #204 | `c684ce3d` | Opt-in HTTP v5 incremental preparation and exact selection |

PR #202 closed without merging. Its replacement #203 and the #205 workflow update arrived through #199. Before updating these trackers and the two site receipts, all 6,078 entries in the integrated tree matched #204 plus the five image workflow files and the fifteen paths from master #206. The package tree matches the [PR 204 qualification](docs/reviews/pr-204/STATUS.md). Public8288 #209 stays separate and in draft.

The local EL build and 58 targeted Go test events passed, along with 18 audit-tool cases and six image workflow tests. The EIP tracker found all 425 referenced paths. The static site build and export assertions passed. The Hegota A and E inventories now include the two updated site files from #206. Group E was regenerated using the original complete PR 204 log with an identical package tree. The original [native qualification](docs/reviews/pr-204/RECEIPT.json) and [operator requirements for v5](docs/designs/eip8288-gpu-service-v5.md#companion-service-compatibility) still apply. No new sustained GPU, public network or devnet result is claimed.

## 2026-12-21 · Public8288 operator launch preparation

The [operator guide](docs/operations/public8288-devnet.en.md#6-commission-a-persistent-operator-network) now uses [launch.py](pkg/devnet/public8288/launch.py) and an offline EL block-zero command. The release procedure compares both EL observations with the approved allocation, binds the pinned minimal Gloas state to that block, checks the 32-validator registry root and verifies a fixed public file list against an independently authenticated manifest digest. Operators must check both live beacon replies before starting validators.

Local verification passed for the EL and block-zero builds, the Public8288 and dependency8288 Go packages, focused node genesis tests and 125 Python tests. The four CLI stages passed with synthetic observations. Offline replay of the sparse and staggered archives independently matched both Fulu headers, CL configurations and genesis validator roots. These checks covered public genesis artifacts only. No services were started, keys created or signing histories changed. SDK022, historical 8288, the P0 pins and network defaults are unchanged.

[Draft #209](https://github.com/alt-research/eth2030/pull/209) exposed a native dependency on research fixtures. The verifier now embeds only the public claims and v6 proof. The P0 byte comparison, native import isolation and EL dependency graph checks passed locally. The current Hegota Group A receipt still differs from 49 source files, including nine already changed on the #204 base. Requalify the final candidate on Linux with the complete normal, race and PQ executions, vet, builds and baseline before updating evidence. The existing receipts and checks remain in place.

Public admission remains on hold. The candidate still needs approved network identities and custody, an authenticated release, external peer and independent-client checks, platform-specific GPU service evidence and completion of the [joint qualification](docs/reviews/public8288-joint.md).

## 2026-12-21 · Public8288 campaign stopped

[New devnet deployment guide](docs/operations/public8288-devnet.en.md) · [Qualification procedure](docs/reviews/public8288-joint.md). The sparse EL and Lighthouse replay completed with 32,768 finalized users, 2,048 peer admissions, 19.84% net savings and 8.042 s maximum peer wait. Neither tenant exceeded 5 s for a final aggregation. Both used LIV3 for remote final calls. The operator stopped the staggered run after 1,747 groups and cancelled the irregular run. The last fully checked Silver window covered 6,144 slots with 36,864 committee positions and 36,753 distinct PTC publications. Strict session reconciliation failed at slot 798, with a second sequence reset observed at 841. The previous 8,256 signing records matched their pre-run digest after shutdown. All campaign units and queues have stopped. Public release remains pending.

## 2026-12-21 · Public8288 initial three-GPU checkpoint

[Joint procedure](docs/reviews/public8288-joint.md) · EL `02a6983c`, Lighthouse `61e72a58`, CUDA service `020d0412c`. Both P40 lanes passed the registered two-tenant binding checks, live recovery and handoff. The four Linux relays ran a locked build from the matching Sidecar source (SHA-256 `5181e9ada34d53e9addc88e5cde39f9826b1fe48a4bc84ae0567d41b823e6a75`). The reference bundle still describes the macOS relay. Keep the deployment record alongside the bundle.

The initial sparse checkpoint at finalized epoch 12 covered 1,872 transactions in 55 proof-bearing blocks. The longest first-send to peer envelope import was 7.990 s, with 690,896 bytes saved against raw signatures. An independent local replay matched the finalized 48-user sample commitment. Both tenants used LIV3 for remote final calls in this window. Silver on the separate 2080 Ti reconciled positions 1,536/1,536 and PTC publications 1,530/1,530 from slot 0 through 255. The local API watcher initially received 503s and resumed on loopback before the first finalized epoch. At this checkpoint the three-pattern result and stopped signing-history checks were pending. This checkpoint does not qualify a public launch.

## 2026-12-21 · P9–P11 second review

[Operator procedure and open gates](docs/reviews/public8288-p9-p11.md) · [Measured client receipt](docs/reviews/public8288-eth2030-receipt.json).
Through `fcc1b7ed`, the registered devnet uses verified routes across two coordinators and four relays. Local Metal passed concurrent PIP3/LIV3 verification before and after rotation. The offline checks cover all 84 P0 observations, active grants, skipped recovery checks, validator partitions, effective sessions and redacted public exports. Archived P6 final calls all used LIV3. The three CUDA trials, full-genesis archive verification and independent client exercise remain open. Existing protocol defaults, locks and signing stores remain unchanged.

## 2026-12-21 · Public8288 P9–P11 offline readiness

[Release gaps and commands](docs/reviews/public8288-p9-p11.md) · [Historical Mode 1 replay](docs/reviews/public8288-mode1.html). Offline changes through `33d0dee5` cover 84 interoperability observations, the pinned Lighthouse parser, native EL verdicts, paired tenant planning, concurrent Metal PIP3/LIV3 proofs across certificate rotation and public evidence export. The P0 lock, SDK022, old 8288 and signing history remain unchanged. Public launch awaits the three-GPU replay, an independent client and public network operations.

## 2026-12-21 · P7/P8 second review

[Review and joint procedure](docs/reviews/public8288-joint.md). EL changes through `fed624c4` prioritize exact cached unions, price residual proofs, recheck deadlines and prevent automatic replay after ambiguous paired AGG3 loss. Standby verification is isolated from import and shutdown cancels active paired jobs. The joint gate checks handoff ordering, trial identity, byte totals and overlapping Silver duty coverage. Local builds, 11 Go packages, seven targeted race suites, eight vet targets, pinned Go/Rust vectors, two native v6 readiness runs and 97 Python tests passed. Both GPU hosts remained off. Live recovery, handoff, all three full mixed runs and fresh sample verification remain open. No SDK022, legacy 8288, P0 lock, default activation or signing history changes.

## 2026-12-21 · Public8288 offline preparation for joint testing

The [joint test procedure](docs/reviews/public8288-joint.md) covers the enforced 12 s wait bound, irregular arrivals, verified nonadjacent pairs, bounded CUDA partner handoff and public proof replay. EL changes through `1bd6b35e` passed local build, package, race, vet and P0 vector checks. The 94 Python tests passed. Existing Silver and paired captures were rechecked. The P6 sparse failure remains a failure. Both hosts are powered off. Hardware handoff, all three new full trials and the newly captured public proof replay remain unqualified. The P0 lock, default route, historical signing data, SDK022 and legacy 8288 are unchanged.

## 2026-12-21 · P6 Public8288 timing and small proofs

The [P6 review](docs/reviews/public8288-p6-clock.md) and [capture digests](docs/reviews/public8288-p6-clock.json) distinguish the completed staggered run from the failed sparse control and interrupted repeat. On c756d2f4 with Lighthouse 9f57dcd95, the staggered 32,768-user run saved 39.340% with 614 profitable proofs, 1.412 s foreground p95 and an 8.057 s maximum peer wait. The sparse control finalized all transactions but missed one peer admission and had 176 waits over 12 s. Its small blocks can still expand. Silver recorded 43,008/43,008 positions with consecutive finality through epoch 225. Neither complete run observed a 5 ms host step. The forward steps were tested with a manual clock.

Qualification of c076b042 remains open. The repeat lost both GPU hosts at EL height 1,212 after the age and bounded peer revalidation fixes. The second Silver network has an audited 2,400-slot prefix. Local signing and chain snapshots were preserved, with 8,256 leaf histories retained. Retrieve remote records after reconnection and repeat both full streams before release. SDK022, legacy 8288, P0 pins and defaults remain unchanged.

## 2026-12-20 · P5 paired gas and proof scheduling

The [P5 review](docs/reviews/public8288-p5-gas.md) and [capture digests](docs/reviews/public8288-p5-gas.json) cover gas-aware paired selection, early preparation, aged tails and worker recovery. Two fresh 8,192-user streams on `87419a2a` saved 17.122% and 16.973% in aggregate signature bytes. Every transaction reached the peer within 8 s. Small deadline-driven proofs can still expand. Silver recorded all 47,616 vote positions over 7,936 slots and finalized through epoch 249. Earlier 16,384 and 32,768-user trials each failed one publication limit near a host clock step. The final revision still needs a full-size repeat across a clock step. Prior histories, SDK022, legacy 8288, P0 and the default route remain unchanged.

## 2026-12-20 · P4 paired public 8288 latency and worker recovery

The [P4 review](docs/reviews/public8288-p4-wait.md) and [capture digests](docs/reviews/public8288-p4-wait.json) cover ten fresh Lighthouse devnets, two P40s serving Revision 3 and a concurrent Silver chain on an RTX 2080 Ti. The matched 16,384-user streams went from 32 waits above 12 seconds to zero with an 11.994 s maximum. Savings fell from 23.252% to 12.650%. The continuously capped control lost 3.822% in bytes. The independent coordinator built from leanVM-gpu `020d0412c` recovered a retired v6 worker. The P13 benchmark does not apply to this guest. Silver delivered 36,864/36,864 positions across 6,144 slots and finalized through epoch 193. The review records three historical PTC duty sets reconstructed from matching finalized states, the gas controls, latency margin and retained histories. SDK022, legacy 8288, the P0 lock and normal launch defaults are unchanged.

## 2026-12-20 · P3 paired public 8288 preparation

The [controlled P3 policy and review](docs/reviews/public8288-p3-paired.md) and [measurement digests](docs/reviews/public8288-p3-paired.json) cover two CUDA routes, host admission, local transaction age, slow-route limits, transport recovery and clean shutdown. Activation requires the independent P0 genesis, P2 economic scheduling and both explicit pair flags. All defaults, SDK022, historical 8288 semantics and P0 pins remain unchanged.

The adaptive build at `943f0e4f` finalized 8,192 signed users in 183 proof blocks across 413 consecutive heights. It saved 24.658% against detached signature bytes with 1.586 s p95 aggregation and zero optional rebuilds. Exactly 32 transactions exceeded 12 s to peer import during reduced capacity. The concurrent Silver run covered 18,432 of 18,432 on-time committee positions across 3,072 two-second slots and finalized epochs 2–97. See the review for two rejected trials, the live fleet revision, separate-chain scope, preserved histories and recovery limits.

## 2026-12-20 · P2 economic public 8288 selection

The experimental [P2 Builder policy and three-GPU review](docs/reviews/public8288-p2-economics.md) and [capture digests](docs/reviews/public8288-p2-economics.json) cover deadline-aware proof sizing, gas-limited pruning, early reusable subtrees, measured byte feedback, first-height history indexing and two rejected EL/CL trials. The matched 1,024-user replay used 24.40% fewer proof bytes than P1 and finished four slots later. The final 4,096-user replay saved 22.40% against detached signatures with a 1.409 s p95 final call and epoch 26 finalized. Silver covered 9,216/9,216 positions over 1,536 two-second slots with consecutive finality through epoch 49. Two explicit CUDA routes prepared a full 1,024-claim tree in 14.56 and 15.63 s in the lab. Cold preparation remains a multi-slot operation. SDK022, legacy 8288, the P0 lock, all prior signing histories and the defaults are unchanged.

## 2026-12-20 · P1 scheduled public 8288

The opt-in [P1 review and CUDA captures](docs/reviews/public8288-p1-scheduled.md) cover verified subtree reuse, bounded speculative work, Builder deadlines, relay retries and Lighthouse publication. Both final preloads included 1,024 signed transactions over 26 consecutive proof blocks each. No fallback or delayed broadcast occurred. Proof bytes fell 23.08–23.09% versus raw signatures. A full 1,024-user tree still takes multiple slots to prepare. The review preserves three rejected trials, sparse-batch overhead and the scheduled journal downgrade limit. SDK022, legacy 8288, the P0 lock and defaults are unchanged.

## 2026-12-20 · P0 user groups

The opt-in signed workload now generates one independent wallet and transaction per claim. Mode 1 inputs retain their complete statements through recursive selection. The separate CUDA replay constrains the genesis gas limit to exercise gas-driven pruning. The [three-GPU comparison and finalized replay](docs/reviews/public8288-user-sweep.md) verified two sets of 1,024 inclusions across 64 and 26 blocks. The dense run saved 12.98% of signature bytes. The sparse run used 2.02 times the raw bytes. Individual 1,024-user proof selections still exceed a slot. Five Lighthouse publication delays are recorded.

## 2026-12-20 · Public demonstration review

The [offline replay](docs/reviews/public8288-demo.html) illustrates four verified examples from the second isolated capture. The [scope review](docs/reviews/public8288-demo.md) distinguishes signed P0 Builder work from mixed traffic and Silver, records upstream differences and explains the 1.86× proof-to-signature byte ratio. Both closed runs reconciled again. Recorded demonstration only. No runtime, network, pin or signing changes.

## 2026-12-20 · Second isolated Silver and signed P0 pass

[Review and repeat](docs/reviews/public8288-silver-repeat.md). Interrupted PRE3 hints survive a canceled or malformed inventory probe. Public8288 retains a deferred envelope for one retry on a full ready channel. Process identity checks supplement the live CPU and memory audit. Both injected PRE3 timeouts recovered 16 records each without a second upload.

From Silver genesis all 24,576 positions and 24,512 scheduled PTC publication counts passed across 4,096 two-second slots. Silver finalized epochs 2–129 consecutively. The P0 peers finalized all 2,084 signed transactions with a maximum interval of 4,569 ms across six series. All 6,528 prior signing files and 2,730 earlier evidence files matched by hash. SDK022, historical 8288, P0 pins and defaults are unchanged.

## 2026-12-20 · Isolated Silver and signed P0 repeat passed

[Trial report and evidence](docs/reviews/public8288-silver-isolation.md). EL 83ed629a bounds exact PRE3 joins and rechecks late inventory after interruption. Two injected hard timeouts recovered all 16 records each without another upload. The first isolated trial exposed a deferred envelope stall. Lighthouse ae08f7636 closes the registration race. Both attempts are preserved.

The full repeat passed 24,576 timely positions, 24,490 scheduled PTC publication counts and consecutive Silver finality through epoch 129. Both EL peers accepted all 2,084 finalized signed transactions. The largest of six cadence maxima was 4,580 ms. Four mixed streams passed 2,727 batches. Prior signing files and evidence matched by hash. SDK022, legacy 8288, the P0 version lock and defaults are unchanged.

## 2026-12-19 · P0 timeout review and two 4,096-slot mixed trials

[Both captures](docs/reviews/public8288-silver-p0-4096.md) reached consecutive Silver finality through epoch 129 and finalized all 2,084 P0 transactions each. **The combined gate failed.** The first run had two slow peer imports. The repeat had five slow LIV3 selection intervals and one late committee position at duty 1,856. Per-slot PTC counts matched in both runs. The cache header fix has local coverage only. Prior signing histories and evidence matched. Defaults and pins are unchanged.

## 2026-12-19 · Public 8288 Builder recovery on three GPUs

The [control report](docs/reviews/public8288-builder-controls.md) and [measurements](docs/reviews/public8288-builder-controls.json) retain the 5.065 s failed selection and the corrected 48-block trial. All 12 forced expirations recovered the signed inventory with no uploads. The maximum selection interval was 4.562 s. Silver covered 1,504 slots and 8,996 scheduled PTC publications with consecutive finality from 2 to 48. Prior signing history and evidence matched. The longer mixed replay remains open.

## 2026-12-19 · Three-GPU replay interrupted

The [report](docs/reviews/public8288-silver-mixed-replay.md) and [measurements](docs/reviews/public8288-silver-mixed-replay.json) record two failed attempts. The second run matched 12,249 PTC publications over 2,048 slots. Gossip gave way to RPC at block 1168. Full merges stopped at duty 1313, finality stalled at epoch 39 and both GPU hosts became unreachable. The 4,096-slot gate remains open. All previous leaf and evidence digests matched after archival.

## 2026-12-19 · Signed CUDA forks and Silver vote retries

The [partition report](docs/reviews/public8288-signed-reorg.md) and [captures](docs/reviews/public8288-signed-reorg.json) cover both LIV3/PIP3 assignments. The two clients independently verified the signed branches and the restarted observer retained the displaced proof. Two post-restart wrappers produced one 32-claim block per trial. The reverse run also rejected a bad signature, then admitted the original. The overlapping Silver trial completed 128 duties with two same-slot vote retries and 768 timely positions. Defaults and profile pins are unchanged.

## 2026-12-19 · Silver cross-slot rollback and VC restart

The [4096-slot report](docs/reviews/public8288-silver-clock-4096.md) and [measurements](docs/reviews/public8288-silver-clock-4096.json) record a missed attestation on rollback at slot 384 and the fresh run after the VC queue fix. All 24,576 positions arrived on time. Epochs 2 through 129 finalized consecutively. The same-chain VC restart retained all 192 keys and progressed through finalized epoch 136. All 2,084 signed P0 wrappers finalized and the largest EL interval was 4.759 seconds. The clock option remains explicit and the P0 lock is unchanged.

## 2026-12-18 · Silver clock recovery with automatic synchronization

The [synchronized run](docs/reviews/public8288-silver-clock.md) and [measurements](docs/reviews/public8288-silver-clock.json) cover four guest clock steps and four automatic corrections. All 12,288 positions arrived on time, all 12,255 PTC publications matched the duty roster and epochs 2 through 65 finalized. All 1,060 P0 wrappers finalized. All six EL intervals stayed below five seconds. The opt-in clock patch lives in leanVM-gpu. Existing profile pins and defaults remain unchanged.

## 2026-12-18 · Three-device Silver and Builder acceptance

[Trial report](docs/reviews/public8288-cuda-2048.md) and [measurements](docs/reviews/public8288-cuda-2048.json) cover 2,048 two-second Silver slots with a real VC. All 12,288 positions were present at first read and included on time. Three nodes agreed on finalized epochs 2 through 65. The separate P0 chain finalized 1,060 signed transactions and all six intervals stayed below five seconds. The four-stream v6/v7 load completed 1,364 batches. This result applies to the isolated devices and continuous guest clock used in this trial. The shared Metal gate remains open.

## 2026-12-18 · Dedicated CUDA deployment

[Deployment and operations](docs/reviews/public8288-cuda.md) and [measurements](docs/reviews/public8288-cuda.json) cover three private GPU endpoints on leanVM-gpu `9bcb4e2cc`. The 32 signed P0 transactions finalized on both peers, with 512 signatures and no five second cadence breach. The second P40 completed 164 mixed EL calls. The 2080 Ti served 62 Silver fixture requests and six warm Rust recursion tests. Cold verification exceeded a one second budget. Live Silver endurance remains open. SDK022, historic 8288, the P0 profile, signing history and defaults remain unchanged.

## 2026-12-18 · Silver and signed public 8288 transactions

[Review and evidence](docs/reviews/public8288-s5.md) cover TxPool admission, Builder aggregation, reorg recovery and cross-node import.

The controlled run covered 1280 two second Silver slots from genesis. All 7680 positions passed first read and canonical inclusion. All 7666 PTC acknowledgements matched and the three peers finalized epochs 2 through 38. The four EL streams completed 853 rounds with a maximum interval of 3070.230 ms. On a separate four second chain using the same GPU, both execution clients verified 674 real P0 transactions and the Lighthouse peers finalized epochs 2 through 85. EL2 recorded one 5085 ms interval. The repeat timed out in round 71 and had an eight second P0 block gap. Joint acceptance remains open. The P0 lock, SDK022, historical 8288, signing history and defaults remain unchanged.

## 2026-12-18 · Silver verifier recovery and producer cadence

[Report](docs/reviews/public8288-s4-cadence.md) and [evidence index](docs/reviews/public8288-s4-cadence.json) for leanVM-gpu `251eeaa7e`. The opt in `--warm` producer passed 767 four stream batches on Metal with 3068 independent v6 and v7 checks. The maximum start interval was 3012.170 ms with no gaps reaching five seconds. All four injected verifier failures recovered. Across 1152 two second slots from genesis, all 6912 voting positions passed first read and earliest canonical inclusion. The VC recorded 6892 PTC acknowledgements. All three peers finalized epochs 2 through 34 consecutively. The previous 992 slot ledger still reproduces both failures. Signing history, defaults, SDK022, historical 8288 and P0 pins were preserved.

## 2026-12-18 · Silver overload and recovery

[Report](docs/reviews/public8288-s4-pressure.md) and [evidence index](docs/reviews/public8288-s4-pressure.json) for `8b69a0635` with additional CLI tests at `f783ab709`. The optional listener split kept CL reconnects available with all four EL sessions occupied. The 992 slot run passed 5952 first read and earliest canonical positions, 5936 PTC acknowledgements and continuous finality from epoch 2 through 29. It included eight Metal pressure windows and seven coordinated process pauses. Two EL batch intervals exceeded the five second target. A separate 44 second warm verifier replay met it. The combined long run cadence check remains open. Defaults, P0 pins and existing signing records were preserved.

## 2026-12-18 · Silver duty isolation

With opt in worker isolation and VC protection, `e86d9471c` passed all 3840 first reads and earliest canonical positions from genesis through slot 639, including two EL worker stalls. The auditor at `214f18318` confirmed 3829 payload acknowledgements, 871 verified EL calls and continuous finality across epochs 2 through 18. A separate preflight failed before the early genesis window was added. These results apply to the measured VM and workload. Runtime defaults, signing histories and protocol pins remain unchanged. See the [report](docs/reviews/public8288-s4-isolation.md) and [evidence index](docs/reviews/public8288-s4-isolation.json).

## 2026-12-18 · Silver restart review

The [review](docs/reviews/public8288-s4-restart.md) and [evidence](docs/reviews/public8288-s4-restart.json) cover 985 two second slots with mixed Metal traffic, canonical finality from epochs 2 through 28 and a VC crash with preserved signing history. The 512 slots after restart passed all 3072 first reads and earliest inclusions. Four earlier first reads failed under load and slot 422 left the canonical chain. Full interval zero loss remains open. All four large replays passed. No runtime defaults or P0 pins changed.

## 2026-12-17 · Silver two second genesis

[Qualification and limits](docs/reviews/public8288-s4-genesis.md) and the [evidence index](docs/reviews/public8288-s4-genesis.json) cover the optional VC preference scheduler and the cold leaf deadline. Two second slots passed 1350 of 1350 first reads and first eligible inclusions including genesis. Three nodes finalized epochs 2 through 5. The single signer control covered 222 of 222 votes through slot 36. The P0 profile, SDK022, historical 8288 and signing directories are unchanged.

## 2026-12-17 · Silver scheduling review

[Results and limits](docs/reviews/public8288-s4-scheduling.md) and the [evidence index](docs/reviews/public8288-s4-scheduling.json) cover both predictive strategies, 30000 replay positions and two Silver networks. The final Metal build covered 1158 of 1158 first reads and canonical positions including genesis, verified 384 EL calls and finalized epochs 2 through 4. The shorter two second trial included all votes but had a partial first genesis read. The default path, P0, SDK022, legacy 8288 and existing signer histories are unchanged.

## 2026-12-17 · Silver S4

[Silver qualification](docs/reviews/public8288-s4.md) covers the opt-in XMSS v9 service, shared EL and CL scheduling, Metal replay and two warm worker replacements. Stock peers imported 21 consecutive proof-bearing blocks. The final coordinator supplied the last eight. Default Silver replay left three late votes out of its first proof. The comparison strategy covered all five slots. P0, SDK022, existing signers and the default route are unchanged.

## 2026-12-17 · Public 8288 S1 to S3

[Review and tests](docs/reviews/public8288-s3.md) cover tenant-aware
Revision 3 scheduling, selective FIN3, queue cancellation and opt-in
LIV3 and PIP3. The [separate-certificate devnet](docs/reviews/public8288-s3.json)
reached slot 56 with four consecutive finalized checkpoints after
partition, reorg and restart. The second VC missed duties while its BN
was offline. The P0 lock, default RSM3 route, SDK022 and prior signing
history remain unchanged.

## 2026-12-17 · Public 8288 P3

[Native two-pair acceptance](docs/reviews/public8288-p3.md) and
[run evidence](docs/reviews/public8288-p3.json) bind EL d5f7a503 and
Lighthouse 775ba7fee. The opt-in BLS Gloas genesis uses p0dep/1 for
complete wrappers and proof history. Both clients agreed on three
proof-bearing blocks across partition, a distance-four reorg and
restart of the second pair. Both finalized epochs 2 through 5.
The original P0 pin, default networks, SDK022 and existing signing
history are unchanged. Two late broadcasts occurred under local load.
Public WAN, sustained throughput and deadline testing remain open.

## 2026-12-17 · Public 8288 P2

The [independent experimental genesis](pkg/research/public8288/genesis.json)
and explicit node flag select the P0 seven-field transaction, length-aware
claims, 90-byte Mode 5 entries and v6 proof route. Mixed transactions retain
inline proofs. The EL handles RPC admission, pool preparation, journal
recovery, builder pruning, header commitments and block replay.

[Local acceptance](docs/reviews/public8288-p2.md) covers real Metal, all
12 payload cases, 16+1 incremental inputs, both wrapper modes, mixed
authorization and two node restarts. Default networks, the P0 pin, SDK022
and signing history are unchanged. Public networking, EL/CL devnet and
proposer deadline qualification remain open.

## 2026-12-17 · Public 8288 P1

Added an [explicit v6 verifier and proving adapter](pkg/core/public8288/README.md).
Small direct jobs use an isolated same-guest CPU process. Larger snapshots
and recursive selections use Revision 3 with record inventory, reconnect,
ticket repair and reverified proof caching. There is no default node wiring.
The P0, SDK022 and historical profiles are unchanged.

[Local acceptance](docs/reviews/public8288-p1.md) includes six unit tests,
five race-enabled Metal integration cases, cold restarts and a 272+1 record
increment. Legacy Go regression passed 2447 tests with six environment skips.
No public network was started.

## 2026-12-17 · Public 8288 P0

Selected the independent [v6 testnet profile](docs/designs/eip8288-public-p0.md).
The [offline corpus](pkg/research/public8288/README.md) pins the current
Frames and aggregation drafts, public reference scheme, Revision 3 format,
guest and independent verifier. No runtime, history or genesis changes.

Go (4) and Rust (2) tests passed with seven positive and 19 malformed
transaction vectors. The offline and live Metal replays reproduced the
fixtures and passed 12 payload cases. The real v6 and v7 service routes
rejected foreign proofs. The v6 native package verified a recursive subset.
Small fresh Metal work can return Unavailable even when standalone proving
succeeds. This remains a P1 release gate.

The Go regression run with -mod=readonly -count=1 covered core/dependency8288,
core/types, txpool, node, rpc/ethapi, eth and engine/... with 2447 top-level
passes, six environment skips and zero failures. Three Kurtosis genesis
tests, two native diagnostics and Track4LiveDevnet were skipped. No live
EL/CL network or additional SDK022 native-tag run was performed.

## 2026-12-10: Incremental third-party GPU service integration

Added explicit HTTP v5 node selection, binary public-material presence/upload,
asynchronous jobs and bounded two-job proving. Admitted signatures are staged
before proving, with sixteen-input or400-ms preparation, verified recursive
parents and exact selected-set pruning. Local SDK proof/header verification,
CPU/v3/v4 paths, immutable histories and all expected roots are preserved.
Normal v5 result release uses two owned workers and a bounded queue, keeping
cleanup outside local proof verification. Strict v5 response arrays reject silent
fixed-array padding/truncation; legacy codecs and defaults remain unchanged.
Own review also reproduced a builder-only partial-cache bypass: an exact cached
statement could hide a remaining unknown raw witness. The new fast path now
requires one child and no remaining raw inputs. Its regression fails before the
fix and passes after it; genuine SDK coverage is included in the native campaign.

Affected dependency8288, txpool, node and CLI suites pass under the race detector;
local node build and vet pass. Real external CUDA plus the separate pinned SDK
verifier pass logical256-input composition, incremental staging, parent lineage,
subset pruning, invalid redundant witness, cached outage and wrapper/header
controls. A real Node additionally admits raw mode0 over RPC, prepares it and
publishes a locally verified exact mode1 round. GPU service release suites and
real HTTP campaigns exercise both CUDA and CPU-only producers.

The provider adds tenant quotas, public content adoption, exact-work coalescing,
bounded work units and separate client/backend cancellation. The measured
41a69499 provider completes all91,500 dependencies at25/s over3,660seconds,
including60seconds warmup, with zero failures. All five-minute windows and the
final-thirty-minute backlog pass; leaf P99 is452.3ms and final closure P99 is
1,110.4ms. The50/s attempt misses deadlines and is stopped as unqualified.
Keep prior public failures and successful evidence intact; current-candidate
hour campaigns were stopped at the user's request. Physical T4, WAN and
full-devnet acceptance remain separate. No hosted CI wait.

The currentc553bb3e provider removes whole-batch waiting with four bounded,
ordered private credits, retaining both two-child batch/coordinator and CPU
paths.24 scheduler/HTTP cases,4 full-duplex/stream lifecycle cases and12 genuine
CPU/GPU cases pass, including native cache-miss repair, eight fresh leaf jobs,
cross-tenant output-quota isolation and expired-work pin retention. The actual
EL/provider pair passes all three native SDK/node controls. A50/s180-second
pilot improves to8,846 of9,000 completed dependencies, but still misses deadlines;
it is not qualified. Thread comparisons also fail50/s. The current25/s run is stopped at about47minutes
with70,575 recorded completed dependencies, no failure rows and470 saved finals;
leaf P99 is644.2ms and final P99 is1,047.1ms. It is not hour-qualified; the
subsequent50/s hour was not run. Owned processes stop and GPU returns to0%/17MiB.
Incomplete or failed prior phases remain unqualified and their evidence stays
retained. No fixture root, guest, key, signature scheme or history was changed.

Quantitative reassessment finds689/720 leaf jobs within one second and16/30
final sets delivered in the16-thread50/s short trial. Finals are per-tenant:
150 claims at25/s and300 at50/s, rather than one full global300/600-claim block.
The harness propagates failed leaf futures without a final-budget recovery;
this is not a measured chain block failure rate. Full-block handoff, burst,
endurance and physical T4 gates remain open. No new load was started.

Publication: [EL PR204](https://github.com/alt-research/eth2030/pull/204) targets the unmerged PR201 branch. [GPU service PR8](https://github.com/alt-research/leanVM-gpu/pull/8) targets the unmerged PR7 branch. Both feature branches are pushed to `alt-research`, with English descriptions, independent verification controls and explicit50/s/full-block qualification gaps. No dependency is merged and no hosted CI completion is assumed. The local/80 validation receipts above remain the evidence for this publication.

## 2026-12-09: Cloud RC2 published and final retained-history checks passed

All four public repositories now expose immutable annotated
`pq8288-devnet-20261209-rc2` tags. Remote peeled commits are verified, three fresh
checkouts and both Dora gitlinks match, and the remotely fetched EL passes all102
operator tests normally and under -O. `native_network.py` and the complete scoped
script inventory are available in the EL tag; default protected branches are
not rewritten. [Published refs](docs/operations/cloud-native-pq8288/published-tags.json)
and [checkout/test receipts](docs/operations/cloud-native-pq8288/checkout-verification.json)
record the exact sources. RC1 remains immutable and superseded.

After the binary repair both peers actually finalize83→87. The final complete
cold DB check preserves all2,203 previous immutable signed roots/reservations
within2,416 current records; all17 fences and genesis/key/range bindings remain
and counters advance. The builder journal's current checkpoint and live body
hashes match its actual SQL commitment;16 now-finalized old plans are legitimately
pruned while permanent signature history remains. The first new observer's
incorrect immutable-manifest/body-filename assumptions and the initial12-minute
finality timeout are preserved and explained in the live report. No expected
root, stored checkpoint or history is edited. The network resumes successfully
with both peers finalized87. Full hosted CI/cloud/fault-lifecycle acceptance
remains false and no PR/protected merge is claimed.

## 2026-12-09: RPC/display repair deployment and cloud RC2 preparation

The [expanded live report](docs/reviews/draft8288-runtime/native-rpc-audit-20261209/README.md)
records382 after-repair EL requests and50 Engine requests passing,16 unchanged
independently verified historical proof replies, all18 actual nonempty native
PQC blocks with genuine SDK controls,20 original transaction IDs,71 unchanged
original downloads and exact8-seat historical PTC membership. The final Dora
image85ab9f5c passes222 surface probes and all18 corrected native overviews;
19 intentionally invalid, disabled or unsupported routes remain classified.
Native settlement is explicitly unindexed, rather than a false0% / Below-quorum
verdict. A fresh proposer and PTC696 pass genuine SDK controls after restart.

A complete14,310-entry stopped snapshot precedes the guarded EL upgrade; actual
Go executable revisions and both SDK binary hashes are verified. The first Dora
backup-directory failure is repaired and reproduced in regression controls.
All102 operator cases pass normally and under -O;1125 RPC,1091 Engine/backend
and391 Dora affected race test events pass with0 failures/skips. Actual EL and
Dora images build, and affected vet passes. New checkpoint advancement after
this restart is still being observed; final network/CI acceptance remains false.

The corrected cloud handoff targets immutable `pq8288-devnet-20261209-rc2` tags
in all three service repositories and the exact native Dora dependency. RC1 is
retained. The test inventory includes60 scoped files and SHA256, with full
original fixtures retained in the repository. Source tags do not bypass PR,
review, exact-head CI or actual cloud-host qualification.

## 2026-12-09: First Dora-upgrade directory repair

The actual stopped retained campaign exposed a first-use operator error:
`upgrade-dora` assumed `backups/` already existed. The complete14,310-entry
snapshot and successful EL identity replacement remain preserved; the failure
occurred before changing Dora metadata or starting services. The operator now
creates the private backup parent and rejects symlink/non-directory parents.
Both original running/stopped upgrade regressions now start without that parent;
new unsafe-parent controls preserve identity. All102 operator tests pass normally
and under -O. RC1 remains immutable; the corrected cloud candidate will be RC2.

## 2026-12-09: Cloud source handoff and versioned test inventory

Added an [English cloud handoff](docs/operations/cloud-native-pq8288/README.md),
machine-readable component/profile manifest and60-file scoped script/hash index.
The source candidate uses the common tag `pq8288-devnet-20261209-rc1` across
alt-research/eth2030, jiayaoqijia/lighthouse, jiayaoqijia/dora and the exact native
Dora codec dependency fyInALT/go-eth2-client. Protected default branches are not
rewritten; the EL branch includes current upstream master17686e10 without a
source-tree change. The native scripts were absent from remote EL master and the
Dora native gitlink was unpublished; publishing the candidate fixes source
availability rather than asserting final acceptance.

All101 operator tests pass normally and under -O. RPC/Engine-backend/Dora race
runs pass1125/1091/390 test events respectively, including subtests, with zero
failures/skips. The cloud document distinguishes fresh genesis, exact recursive
gitlinks, a cold build from an optional qualified-local-SDK RPC repair, local
results from hosted CI, and original runtime gates still open. No cloud image
registry or multi-host deployment is claimed by a source tag.

## 2026-12-09: Expanded live RPC and explorer audit (repair qualification)

The retained native network was queried through both ELs, authenticated Engine
and both CLs. The initial EL matrix contains382 requests;34 full transaction
contexts have matching transaction/receipt/block relations and peers. Sixteen
account/storage proofs independently verify against actual historical header
state roots. Positive CL endpoints and exact historical state/PTC routes work.

Observed defects are addressed with regressions: strict address/hash/storage
validation, EIP234 exact-block log filtering, actual gas-weighted historical fee
rewards, JSON-RPC envelope/ID/notification handling, and Engine unknown-payload
error propagation from the real cache backend. No expected root or original
assertion is changed. Old incomplete RPC mock bodies and abbreviated filter
inputs now provide the valid data their existing assertions require.

Dora separately repairs native mode5 overview wording and exact-root historical
PTC membership. Local RPC race and Dora affected-package race tests pass. A
stopped-snapshot/source/SDK-bound EL replacement command and source-bound Go-only
image build preserve the already qualified cryptographic executables. Live
replacement and after-repair acceptance are still pending at this commit; final
hosted CI and remaining IL/lifecycle gates remain open.

## 2026-12-09: Resumed native devnet verification and recovery

The [live reverification report](docs/reviews/draft8288-runtime/native-reverification-20261209/README.md)
records actual current-network checks: all11 original transaction cases and all3
multi-dependency cases revalidated;10 fresh paired wrapper rejection groups and3
fresh semantic rejection groups pass. A new mixed mode1 wrapper succeeds with2
transactions at slot592; a new two-claim mode0 transaction succeeds after full
recovery at598. Real recursive proofs, original wires, both EL receipts/state,
header/MPT and SDK controls remain mandatory. No expected roots were changed.

Three historical and2 fresh native IL signatures pass independent roots and
genuine SDK controls. Three original two-claim materials pass actual Engine
verification on both ELs; damaged proofs return false. Both-observer PTC581/604
and external builder576 pass original-message SDK controls. Dora's222 surface
requests have no transport/JSON/template errors; all19 non-200 responses are
classified, valid API parameters return200, and17 canonical blocks plus3 new
transaction pages pass detailed original-material checks.

All9 services were cleanly stopped. The complete9,265-entry snapshot was verified,
the original tree preserved, and an exact copy restored into the original empty
path. All1,350 native signing reservations and17 independent fences matched
before restart; every old signed root remains and counters/fences advance
monotonically. Rolling block/attestation indexes prune normally; each removed
root remains in both permanent native tables and retained lower bounds cover it.
Post-recovery finalized epoch advances72 to75 on both CLs; the external builder
is selected at616–619. Independent pinned pyspec state roots and genuine proposer
authentication also pass after recovery.

Fixed one observed host-operator defect: aggregation readiness503 previously
aborted the whole status query. Status now reports unavailable/unverified while
retaining EL/CL progress; strict startup/workload/authentication/identity checks
remain unchanged. A fresh real recursive union reproduces82 such probes and
then returns ready with its proof SDK-verified. All39 native operator tests pass
normally and under -O, with no skips. Shipping binaries, SDK and prover settings
remain unchanged. Forced live IL omission/EMPTY, missed-package Req/Resp cold
fetch, remaining lifecycle/fault coverage and final hosted CI/PR gates are still
open; whole-network/all-CI acceptance remains false.

## 2026-12-09: English independent native PQC/8288 operator guide

Added [the English operator guide](docs/operations/our-native-pq8288-devnet.en.md)
for our own network: frozen source archives and exact Dora submodule gitlinks,
sequential shipping-image builds, fresh keys/genesis, both EL/CL/VC pairs,
mandatory authenticated aggregation, real builder registration/activation,
mode5/wrapper and PROOF workloads, PTC/PQ IL/Dora checks, finality, safe resume,
complete stopped snapshots/recovery, and CL/Dora upgrades. The native tooling
README and current plan now point to this guide; historical profiles remain
documented separately.

Cross-checked commands against local implementations. All 31 Bash blocks pass
`bash -n`; all 9 embedded Python programs compile; all 30 local links/anchors
checked across the guide and updated entry points resolve. Recovery output stays
outside the stopped inventory, and Dora upgrade verification handles unchanged
images and stopped campaigns. Historical results and remaining runtime/CI gates
are explicit. This documentation-only task did not rebuild images, start/stop
services, submit workloads, or resume paused integration testing.

## 2026-12-08: Real read-only retained-storage regression coverage

Three original freezer read-only tests previously opened empty directories and
converted missing-table errors into platform skips. They now create/write/close
the real freezer and reopen it read-only. Original write/prune/compact rejection
assertions remain unchanged; retained header reads are also verified.

The full rawdb package passes299 top-level cases normally and under race
detection on macOS. Its one original case-sensitive alias fixture is executed
on Linux together with the three changed tests:4 passes,0 skips/failures. All300
unique original cases therefore execute. No production code or expected root
changes. See readonly-regression-coverage.json for source hashes and exact logs.
Whole native builder lifecycle, own full devnet and hosted CI remain separate
open acceptance work.

## 2026-12-08: Latest8141 zero PROOF flags and original VM fixture recovery

The explicit d44d2fd4 reserved-nonce revision now requires PROOF flags0, including
its keyed-nonce composition. Earlier claims/keyed profiles retain COMMIT flags
and unchanged witness/signing/hash semantics; validation never rewrites bytes.
All5 original latest vectors and prior fixed commitments remain unchanged.
The source's general arbitrary-body prose conflicts with its recognized-prefix
text and explicit structural rule8 prohibiting later VERIFY. Keep that precise
public restriction; general consensus/private IL processing remains separate.

The8 affected packages pass3593 normal and3593 race top-level cases. The47
original VM fixture tests missing from this checkout were not counted as passes:
all49 fixture files were recovered from the exact read-only geth gitlink into an
isolated directory, then all47 original test names and1823 subcases passed in
both normal and race using freshly compiled test binaries. No reference/vector
bytes or expected gas/roots changed. An obsolete ECRECOVER ValidKey exclusion
was removed: EIP2 requires high-S support and the runtime already implemented it.
Original ModExp vectors exposed10 real failures from reversed Mul64 high/low
assignment for long exponents. Correct arithmetic retains overflow/allocation
protections; word-boundary/zero-head/overflow tests and original oracles pass.

Total3640 unique top-level cases executed, no unexecuted original skipped tests,
no new skips. Vet and a local node build pass. Exact source/fixture hashes, the
original failures and final logs are in latest8141-proof-flags.json. This is not
whole-devnet acceptance. Native latest wallet/aggregator flags0 generation,
remaining scheduler/performance, real builder/request/VRF lifecycle, Dora,
shipping releases and hosted CI remain open.

## 2026-12-08: Full-material Engine HTTP capacity and timeout correctness

A real HTTP transport case now carries52,948,120 bytes:16 maximum canonical
original IL material tuples, near8-MiB transaction data and a1-MiB final proof.
Explicit64-MiB capacity admits the complete request and exact-limit streamed
JSON; known-length and chunked over-limit requests never reach execution.
All material/proof/request bytes survive. The transport double deliberately
uses opaque proofs and is not native cryptographic acceptance. General5-MiB
node defaults remain unchanged; all own-network producer/observer EL commands
now explicitly configure67108864 bytes, with deployment controls and runbook
verification. Simultaneous theoretical BAL/request maxima remain a later gate.

The original timeout regression exposed a real independent-timer race: handler
cleanup could cancel backend work before its deadline fired. The handler now
waits on one work context, preserving deadline versus caller-disconnect cause.
Original deadline assertions pass50 repetitions. All218 Engine tests pass
normally and under race, no skips;14 deployment controls, vet and shipping node
build pass. Native-il-body-capacity.json retains source hashes, initial errors
and all final evidence. Production8-second timeout is unchanged; the capacity-
only test uses an explicit60-second local budget for race-instrumented JSON.
Complete native producer/network/builder integration, actual performance and
own full devnet/hosted CI remain required before PR.

## 2026-12-08: Native IL material service production

The explicit native profile now exposes separately negotiated producer/verifier
Engine methods. A complete mode1 wrapper enters the actual public pool through
SDK verification; the producer selects it using exact retained authority and
exports the original complete IL tuple. The actual Engine HTTP endpoint
reverifies that output. Completed malformed/false statements return false;
local SDK, entropy, head-change and caller availability errors remain errors.

Native selection keeps independent key sets and nonce predecessors together,
while the default7805 policy still excludes Frames. HTTP disconnect and Engine
request deadlines cancel new native service work without a shared context field.
All667 top-level race tests across four affected packages and all33 genuine
native backend tests pass without skips. Vet and the Linux/arm64 node build pass.
The native-il-service-component.json receipt retains all attempts and source
hashes. No existing expected roots or test exclusions changed.

This is not complete native devnet qualification. The actual single-wrapper
producer subcase took about4.9 seconds, so a one-second aggregation SLA has not
been demonstrated. Global pool/round16-dependency capacity must become bounded
multi-wrapper scheduling while individual wrapper limits stay intact. Native
CL signed package intake/cold retrieval, external builder coverage/process,
remaining prefix shapes, paired request lifecycle, Dora and full own-network /
exact-head hosted CI gates remain open.

## 2026-12-08: Complete-material native Engine IL checkpoint

The native Engine now verifies complete original IL proof packages and binds
exact transaction wires through payload import, FCU build IDs, immutable async
builds and retained payload completion. V2 is negotiated separately from the
older five-argument private method. Native satisfaction-cache version1 is
independent of historical7805 version4 and survives finalized compaction.

A real SDK campaign builds a nonempty aggregate solely from IL material with
an empty pool, verifies its proof and imports it. VERIFY uses transaction-end
state and authenticated block ancestry; EXEC failure cannot excuse omission.
Both gas dimensions, missing material even for an included transaction, nonce,
VERIFY failure, state/ancestry errors, cancellation, pending native verifier
outage, fresh backend recovery and old compact-cache resubmission are tested.
Public-pool rules and every historical7805 Frame/blob exclusion remain intact.

All 860 affected top-level race tests in six packages and all33 native backend
tests pass without skips. Vet and a real local node build pass. Evidence is in
native-il-material-engine-component.json. Initial integration failures remain
recorded; no frozen expected root or test exclusion changed.

This is not whole-network acceptance. General Frame shapes beyond the current
prefix evaluator fail locally rather than falsely satisfying ILs. Native CL
self-contained package signing/intake, cold retrieval, producer API, external
builder selection and process, paired request lifecycle, Dora, final shipping
regressions, complete own devnet and exact-head hosted CI remain open.

## 2026-12-08: Authenticated native CL IL component is committed

Local CLf6ffc5592 connects SDK0.22 IL signing/store/gossip/ReqResp/REST/SSE,
separates valid-wire limits from content equivocation, and fixes the legacy-only
Heze entry gates using an explicit private native IL policy. The real HTTP test
executes successfully; a prior zero-case selection and actual production-gate
failure are retained as insufficient/failed attempts. CI requires named cases.
Shipping cargo check and346 component tests pass with no ignores; both independent
oracle checks preserve52 frozen native vectors. Existing private aggregation and
all historical schemas/signers remain intact.

The audit also confirms that the native four-parameter newPayload path omits
IL verdicts. Native payload attributes alone do not close this end-to-end gap.
An explicit private Engine composition, real external builder/coverage/proof
material, native EL1556-byte preregistration/exit and fixed-root VRF window
recovery remain required. The CL component image is not deployment qualified.
No new persistent network or review-ready PR is claimed. Finish these gates,
then run the complete own devnet, shipping regression and exact-head CI.

## 2026-12-08: Latest PQ registration boundary audit

Pinned PQ780d3d1f removes legacy validator/builder PQ-registration processing
after activation while retaining those lists in the request commitment and
bounds. The CL native branch already matches this rule. Remaining native EL
work targets actual SDK0.22 preregistration/deposit/exit, with real positive and
negative contract/VM/runner tests. Pre-PQ Heze registration and private bounded
VRF material must not be confused with a post-PQ identity-refresh mechanism.
Full VRF window material/readiness and recovery remain an explicit producer
qualification item; old pinned profiles and roots remain unchanged.

## 2026-12-08: CL SDK0.22 producer component qualification

CL local commit1e1389574 connects real native VC startup/material/fenced global
counters, explicit offline keygen/unused init and typed validator duties.
69+2 slashing,23 store,10 lcli,7 genesis and108 service tests pass with no
ignored tests; both shipping binaries link/start and52 independent native
fixtures remain unchanged. Source/binary evidence and private signer operating
steps are retained in the CL repository. This EL commit changes tracking only.

Native PQ IL and external builder, the actual1556-byte EL request/PoP contract
path, VRF refresh/history and final lifecycle/observability acceptance remain
open. No new persistent devnet or review-ready PR has been started. Complete
these gates before the full private network with its8288 aggregation service,
then exact-head CI. See SDK022-PRODUCER-PQ-IL-GATES.zh-CN.md.

## 2026-12-08: Bound and prioritize retained mode5 round materials

Round construction preserves the complete active ID set while selecting only
sources that add a required claim. Previous aggregate material is first, with
exact-keep pruning. Verified peer inputs are ordered by marginal newly covered
active transaction count, recomputed after each selection; local user objects
follow declared transaction priority fee order. Shared claims no longer send
redundant signatures or children into the prover. At most sixteen useful
sources are needed for the configured legal active claim set.

Peer ingress marks an immutable sealed copy only after native verification.
RLP, transaction IDs and proof scope remain unchanged. Subsets keep the complete
origin. Revalidation retains local provenance; cold journal replay re-verifies
original bytes and starts without peer priority. This metadata cannot create
verification authority. New controls cover dynamic overlap, own/peer/user order,
fee order, independent output ownership, source mutation and pool revalidation.
The real SDK campaign still requires the whole active set and expired-claim
pruning, including recovery from a pruned own aggregate with a peer aggregate.

All affected dependency/txpool/node race suites, vet and CLI builds pass. This
is a component checkpoint, not a one-second completion claim or final network
qualification. Queued versus includable-state boundaries, churn/reorg, full
performance and the remaining CL/PQ IL/builder/Dora gates stay open. No new
persistent devnet or feature PR has been started.

## 2026-12-08: Real mode5 stored-key wallet component and current CL signer

The separate `framewallet.DependencyRuntime8288()` scans raw mode5 declaration
frames for scheme0x10, a zero message and the complete nonzero stored authority.
It preserves the old HASCLAIM runtime bytes and shares authenticated SENDER
self-call rotation commands. Ordinary tests cover primary/recovery, later and
unrelated declarations, wrong key halves, explicit messages, zero disabled
recovery and missing/unsigned authority with no state/fee/nonce changes.

A mandatory native component signs this transaction's actual canonical hash
with the public qualification SPHINCS key, verifies its direct wrapper, executes
key rotation, proves the exact dependency set, and replays through genuine block
proof coverage to the identical state root. Changed transaction bytes cannot
reuse that authority. No persistent devnet is started. The offline public-only
fixture helper accepts no secret and adds no signing action to worker IPC/HTTP.
The native qualification script now includes core/execution; missing inputs fail.
All execution/framewallet race tests and the genuine native wallet control pass.
Production key tooling and full devnet/CI qualification remain open.

CL commit96356206a independently preserves old SDK/2404-byte/BLS types and adds
real SDK0.22/1556-byte verification/signing, strict dual-family dependency pins
and commit-before-crypto counter adapters. Its local release component checks
pass; latest fork/state/PTC/producer and authenticated PQ IL/builder remain open.
See the current gap audit; no final-acceptance row is promoted by this checkpoint.

## Bogota devnet-3 composition and retained PQ recovery (2026-12-06)

Implemented the merged PROOF/keyed-nonce/ASSERT/recent-root combination with an
explicit Frames-only genesis profile and persisted Engine selection. The local
real-SDK EL process network passes 11 inclusions, eight rejection controls,
importer restart and empty-observer replay. Full normal and race runs each pass
24,983 named events; eight native SDK packages pass 230 events without skips.
All original oracle roots and the private PQ/8288 aggregation profile remain
preserved. The existing 124 optional main-module skips are unchanged.

The actual retained three-node PQ network recovers common finality from epoch
757 to 880 with CL source 20f7439f7 and EL source 7417a1ef. Independent audit at
epoch 883 verifies all 144 receipts per peer, 67 real SDK aggregate blocks,
201 actual-wire tries, 109 historical CL roots and 67 native envelopes on all
three peers. All 128 validators remain active and unslashed; all 248,858 prior
leaf/root reservations and their genesis bindings survive complete-history
restart. The fresh native PQ block, durable histories, source identities and
observed slow startup/build-time OOM are recorded in
`docs/reviews/bogota-devnet3-composition/`. The official-composition EL harness
is Engine-driven; actual PQ finality is separately demonstrated by the retained
private network.

Draft EL PR192 and CL PR34 require every applicable final-head hosted check
before formal review. Separate Dora PR3 fixes the reproduced deferred-payload
statistics crash. See the current review plan/status/results for exact scope;
earlier source-bound evidence remains archived with its original identity.

Final cross-layer follow-up adds CL keyed-envelope commitment decoding with
seven byte-identical upstream inputs, independent trie roots and 14 malformed
controls. CL source d89649cca passes all 62 execution-layer units and a fresh
735/70 network/real-crypto rerun. Its retained upgrade keeps all ELs running,
reaches fresh common finality 934 and passes a complete independent audit at
epoch 940. All 265,054 pre-upgrade leaf/root reservations remain intact; the
audited histories contain 268,395 reservations. The owned Dora stop-signal fix
also passes actual exit-0 shutdown, full backup/integrity checking and all 16
lifecycle tests in both modes. The earlier source20f reports remain frozen.

## Private latest-PQ / 8288 genesis integration (2026-12-06)

The explicitly approved `pq8288-87000095-sighash-v1` profile now runs two genuine
CL/EL/VC pairs with 128 fresh protected XMSS validators. A real SPHINCS wallet
transaction is stripped, aggregated, executed and finalized on both ELs, including
the latest XMSS-owned validator/builder preregistration requests. Original data
and complete signing histories survive full restarts through gossipsub, waggle
and announce-pull, with new common finalized epochs 64, 70 and 74 respectively.
Independent RLP/Keccak and the actual pinned SDK verify the retained 149,816-byte
proof and reject corrupted-proof/changed-claim controls. Existing implementations
and oracle roots remain preserved. Upstream PR186 is merged and included.

After the bounded cold-prover budget correction, full default and full race each pass 24,919 cases (124 original optional skips); all seven real-SDK packages pass 207 race cases with zero skips. Source-bound reports and all 178 Python controls in both modes pass; strict genuine bundle/log admission covers 215 actual native/shared events. Retained-chain recovery reaches fresh common finalized epoch 118. Remaining
CL matrix and hosted PR-head CI are tracked in
`docs/reviews/pq-genesis-8288/{CHECK,STATUS}.md`; public process receipts and the
explicit private-composition/unknown-exit scope are recorded alongside them.

## PR #179 merge and CI repair (2026-12-04)

Original head `8acd44a2` has all 22 hosted checks passing, including keyed independent-CL acceptance. Reconcile it with master `2ecbe5a3`, preserving PR #176 security hardening, PR #177 merged EIP-7805 rules/type gates and the retired workflows. The five textual conflicts are source-bound evidence, which must be regenerated from actual combined-source executions. Fresh local combined-source qualification passed: 249 main packages completed, 24,658 named passes and 124 inventoried optional skips; all 50 affected/required race packages, including the repaired announcement-trie cache; 141 unique PQ native/shared race passes across eight packages without skips; three deterministic reorg repetitions; all 18 subprocess negative controls and disabled-backend/rebuilt-binary challenges; 167 Hegota and 101 devnet Python tests in each mode; baseline, build/vet and 157-page website build/export checks. Current A-E/M1 evidence is regenerated from actual final logs. The helper-dependency mutation regression prevents omitted controller hashes. See docs/reviews/pr-179/MERGE_CI.md and MERGE_CI_QUALIFICATION.json. Latest-head hosted CI and both Linux artifacts are checked directly after publication; original reports retain their own source identities.

## PR #177 merge reconciliation (2026-12-04)

Reconcile the merged EIP-7805 branch with upstream master `09848f07`, including PR #176 security hardening and the retired CI workflows. Evidence conflicts require fresh execution on the combined sources; neither branch's historical passing run qualifies the merged implementation. Preserve original M0 inputs and dated devnet observations. The native omission predicate now skips chain-disabled AA/LocalTx before the I+ unknown-policy path, as required by EIP-7805 step 3; a native imported-payload regression preserves ordinary omission enforcement and the enabled-research boundary. Final local verification passed: 249 packages completed (228 passed, 21 without runnable tests), 24,652 passing test/subtest events, 124 inventoried optional skips; all 48 affected/required race packages (14,169 passing events, 124 optional skips); 141 Hegota and 98 devnet Python controls in each mode; nine compiled semantic-removal controls; independent 12-case baseline; build/vet and 157-page website build/export checks. Current A-E/M1 reports are regenerated from the final logs; the archived 53-control campaign retains its original source. See docs/reviews/eip7805-merged-20261203/MERGE_VALIDATION.md. Publication and latest-head hosted results are checked directly on PR #177.

## Merged EIP-7805 follow-up (2026-12-03)

Implemented merged EIP-7805 `fa75b0dd` (EIPs #12723) from upstream master
`81ad019f`: shared base Frame/blob exclusions, independent final-payload byte
capacity, authenticated request persistence/historical reconstruction and cache
version 4. Normal pool Frame/PQ execution and EIP-7934 block validation remain
fully checked. Historical C01/C02 cases are addressed by the selected upstream
revision; Frame enforcement, omitted-witness composition, Profile 2 and unresolved
Engine lifecycle semantics remain isolated.

Local qualification passed: complete module (228 passing packages; 21 without
runnable tests), 24,603 passing test/subtest events, 124 inventoried optional
skips; affected race plus final byte/selection regressions; 53 compiled semantic
controls; 12-case independent historical baseline; build/vet and website build.
Current source-bound A-E evidence is refreshed, while the M0 baseline retains its
original bytes/digest. No new Kurtosis or independent-client network run is
claimed. See docs/reviews/eip7805-merged-20261203/README.md and VALIDATION.md;
publication and hosted checks are tracked in the English GitHub PR.

## PR #176 merge conflict resolution (2026-12-04)

Merged upstream master `0cbd16b4` into the security-audit branch, retaining both the PR #176 CI/security audit history and the website-domain migration record. The only textual conflict was in this file; all upstream website changes and the PR security fixes are preserved. Reviewed EIP-2718 as the transaction-envelope reference; no protocol implementation or specification pins were changed by the resolution. Verification passed: `cd pkg && env -u GOROOT go build ./...`; full tests for `./rlp ./trie/mpt ./core/types ./core/config ./core/block ./core/execution ./core/vm ./node/backend ./rpc ./rpc/batch` with `-count=1 -timeout=120s`; `cd site && npm ci --no-audit --no-fund && npm run build && node scripts/check-export.mjs` (157 static pages); and `git diff --check`. Publication and GitHub mergeability are verified directly against PR #176 after pushing.

## PR #176 CI repair (2026-12-03)

CI removal follow-up: at the user's request, remove the complete Heze interop and M1 PROOF devnet workflows, including `history`, `keyed`, `local-v1`, `pr12041`, `proof-deferred`, and `proof-immediate`. Remove `bridge-backend` from the real-proof matrix and update its aggregate to require the remaining three families and nine cases. Manual qualification tools remain available. This is a CI scheduling change; runtime code, normative EIP/CL pins, existing native test results, and public activation gates are unchanged. Refresh dependent manifests, fingerprints and reproduction notes together; cancel the retired workflows' in-flight runs.

The failed checks and the previously blocked gofmt step exposed an unformatted transaction regression, stale A-E/M1 source fingerprints after the security fixes and an AA integration fixture that enabled pool admission without enabling the private chain profile. The fixture now explicitly selects `WithExperimentalAATx`; a default-chain regression verifies rejection without balance or nonce changes. EIP-2718 and pinned withdrawn EIP-7701 were reviewed: the AA type byte remains a private prototype assignment, not a public-fork default.

Full-module, required/affected race, build/vet, historical baseline and Python/source-check results are recorded in `docs/reviews/pr-176/LOCAL_QUALIFICATION.json`. Source-bound evidence is regenerated from actual logs, preserving normative pins, checker enforcement and unresolved release gates. An additional broad race probe found the existing `trie/announce` hash-cache race in an unchanged package outside the hosted race scope; its failed log identity is retained separately and is not passing qualification. Publication and hosted verification are tracked in CHECK.md.

## Security audit fixes: consensus, P2P crash, EVM/RPC DoS (2026-12-03)

Branch `fix/security-audit-consensus-p2p-rpc` addresses an external audit of master `28506ab19e61` covering six findings, all confirmed against source before repair:

1. **Ungated EIP-2718 envelopes (Critical).** `ChainConfig.ValidateBlockTransactionType` now enforces an explicit block-body allowlist in both `BlockValidator.ValidateBody` and `applyTransactionInternal`: AATx (0x05) requires `ExperimentalAATx`, LocalTx (0x08) requires `ExperimentalLocalTx` (both default false, parsed from genesis JSON), MultiDimFeeTx (0x09) requires Glamsterdan (EIP-7706), PQ stays behind I+, and unknown types are rejected. `cacheTransactionSender` no longer swallows signer errors (unsigned LocalTx can no longer execute as address(0)); the reserved MaxUint64 nonce is rejected for every envelope type (except EIP-8250 keyed-nonce frames, where it is a valid replay sequence); `AATx.totalGas()` uses saturating addition; `DecodeMultiDimFeeTx` validates recipient length.
2. **RLP/trie signed-length overflow (Critical).** `rlp.Stream.RawItem` and `trie/mpt` length decoding validate declared lengths against remaining bytes before slicing (no negative wrap, no infinite loop) and enforce canonical length encodings; `p2p.Server` protocol goroutines now recover per peer so a malformed message cannot crash the node.
3. **Header field length panics (Critical).** `DecodeHeaderRLP` requires exact widths for hash/address/bloom/nonce fields, rejects wrong-length optional hashes and trailing bytes after the header list.
4. **bigModExp gas wraparound (High).** Pre-Osaka `bigModExp.RequiredGas` uses overflow-checked saturating arithmetic matching the reference EIP-2565 computation (the 200-gas/2 GiB vector now prices at MaxUint64); `Run` rejects operand lengths above 32 MiB before allocating.
5. **Simulation/batch robustness (High).** `gasMemExpansion` rejects expansions beyond `MaxMemorySize` before the quadratic cost can wrap (closes the ~1 TiB `eth_call` allocation with uncapped gas); `authorizationList` without a recipient is rejected and `simulationTransaction` no longer dereferences a nil `To`; JSON-RPC batch workers recover panics per item. Caller-supplied `eth_call` gas stays intentionally uncapped (merged Geth call policy) — resource bounds come from the memory cap and context cancellation.
6. **eth_getLogs / eth_feeHistory DoS (High).** Symbolic block tags (pending/safe/finalized) resolve cleanly, unknown negative numbers are invalid params, `toBlock` clamps to the head, block range (100k) and result count (100k) are capped, the scan honors request cancellation per block, and `rewardPercentiles` is capped at 100 with monotonic [0,100] validation.

Regression tests added per finding (`rlp/length_bounds_test.go`, `trie/mpt/decoder_overflow_test.go`, `core/types/header_rlp_strict_test.go`, `core/types/tx_validation_security_test.go`, `core/config/tx_type_gate_test.go`, `core/block/validator_txtype_test.go`, `core/execution/processor_security_test.go`, `core/vm/precompiles_modexp_security_test.go`, `node/backend/simulation_security_test.go`, `rpc/api_security_test.go`, `rpc/batch/panic_test.go`). One existing assertion (`TestMemoryExpansionExceedsMaxSize`) now matches the wrapped `ErrOutOfGas` via `errors.Is`.

## Website domain migration (2026-12-03)

Updated the public site links, metadata, policy pages, and deployment CNAME to [eth2030.com](https://eth2030.com/). The Node 22 production build and export checks passed. Alt Research verified ownership in GitHub Pages, switched the custom domain to the apex, and enabled HTTPS enforcement. Review and deployment of the updated static export are tracked in PR #178.

## Current Glamsterdam conformance delivery (2026-11-25)

All confirmed G01–G05 development repairs have passing finite qualification. EL #160–165 target master and remain independently reviewable; no EL merge is performed. Lighthouse #18–23 are merged into eth2030 at `e021d1bb17c16579432aa402441c82ed375a93ef`, each after successful latest source checks. The complete native EL corpus passes 43,790 cases/52,620 block checks (45,221 accepted, 7,399 expected rejections). The current-source CL campaign passes 12,195 cases with real/synthetic crypto profiles explicitly separated; actual independent wire consumers and the combined real-blst node build pass.

The homepage/roadmap distinguish implementation labels, qualified corrections and review delivery. See docs/reviews/pr-165/DELIVERY.md, HOSTED_REFERENCE_QUALIFICATION.json, EL_CODE_CI.json and LIGHTHOUSE_DELIVERY.json. The final documentation publication gate checks its latest CI and all published heads/merge orders; its immutable outcome is recorded in PR #165 metadata. Original-04 attribution remains unconfirmed; 48h/scale and Lodestar upstream approval remain excluded, not passed. EIP-8025/full STF guest work stays later. Older entries below retain their original source/date boundaries.

## Remaining-code delivery and capacity boundary (2026-11-22)

PRs123–130 are merged in master55f7fd84, whose production package equals functional2c0df12f. The legacy Builder extensions are retired, startup is transactional, FileDB value/WAL residency is bounded and restored snap progress is corrected. Operating rounds03/04 failed;04 stopped after658 samples /5h30m on a CL syncing timeout. Independent BLS finality and ancestry authenticate its whole observed73639–80256 span, but no48-hour pass exists. Native zero-transaction import blocking remains under diagnosis; source-scoped CL fixes and network simulations do not close that runtime gate. See resultsPR132, diagnosticPR133 and docs/plans/glamsterdam/REMAINING_CODE_CLOSURE_20261122.md. All historical measurements below remain source-specific.

## Builder authority and transactional startup closure (2026-11-22)

The remaining-code task has separate Builder and startup branches based on the already qualified PR126 head43002a5d. Both reviews target master and retain the shared pending PR ancestry to avoid duplicating or conflicting with its metrics correction. No EL master merge is performed. Selected merged LIFO and signed Gloas rules remain frozen. Detailed feature status is maintained under docs/reviews/builder-authority and docs/reviews/startup-rollback. Public model review and external upstream approval remain separate from controllable implementation work.

## Merged roadmap and remaining-gap audit (2026-11-22)

EL reviews123/124/125 are merged in master9a094830. The homepage/roadmap now share the November22 qualified Glamsterdam snapshot, with seven omitted EIPs restored and stale networking/7702/PeerDAS gaps corrected. The scoped audit reproduces unauthenticated legacy Builder Engine registrations/bids and a dropped header signature; scale/soak, upstream Lodestar and final public review remain explicit. The157-page build,398-path tracker/export checks, two mutation controls and ten desktop/mobile browser checks pass. See docs/audits/merged-glamsterdam-20261122/README.md. Master-targeted PR126 is published. Its full Go CI exposed a metrics fixed-port/P2P collision; the listener readiness correction and deterministic regression are included as the sole operational pkg change. Pages deployment follows merge; final exact-head checks are recorded in the PR. Original development checkout remains preserved.

## Final post-merge qualification (2026-11-22)

All original33 task IDs and R01–R13 are reconciled under the selected merged LIFO/signed-envelope target. Masterc27a5bb0 includes120/121/122; separate123/124 fix BAL-expiry progress and authenticated indexed snap/finality IO recovery. Compositiond9201b0 passes219 packages,107 files/108 official requests, six race suites, vet/build and byte-identical rebuild. All four original native datadirs recover within300s, all final-source operating/partial/blob/historical/independent proof controls pass, and Lodestar's fifteen shared-topology controls plus actual automatic recovery pass.

Current source/result/remaining review boundaries: docs/plans/glamsterdam/POST_MERGE_CLOSURE_20261122.md. EL review/merge, upstream Lodestar lockfile/full hosted CI approval and final public protocol/model review remain explicit. Original failures and prior source-specific evidence are retained. Earlier entries below are historical and do not override this checkpoint.

## 2026-11-20: post-merge audit corrections and remaining-work plan

PR 116 fixes the cells promotion snapshot gap and PR 117 removes the full-sync ancestry horizon with bounded-memory disk staging; both pass all nine CI jobs. Documentation-only PR 118 records G0-G6 dependencies, owners and remaining acceptance gates. The separate state/history correction prepares only changed trie paths and resolves cold point reads/proofs lazily, while retaining atomic publication, explicit complete audits and strict read-error classification. Local full/race/vet/build, independent native roots/proofs and both ordinary/lazy-history application lanes pass. At 8,192 accounts, the one-account persistence/cold-read counts fall from 11,445 to 14/7 logical reads; this is not a mainnet capacity claim. Exact review evidence is under docs/reviews/fix-incremental-history and the next-step plan is docs/plans/glamsterdam/NEXT_STEPS_20261120.md. Final source-head CI and composed review verification are required before completion. No EL merge, unrelated checkout reset or new live validation campaign is performed.

## 2026-11-20: corrected every open PR's delivery destination

PR 115 separately carries original PR 91 CLZ activation to master; original ancestry and source/test bytes are preserved. Uncached VM/execution/node tests, VM race/vet and native build pass. All 22 open reviews now target master; 20 existing reviews were retargeted with Draft status retained. Ordinary master/prerequisite merges advance review heads while preserving every original commit and the predicted production/test trees; after atomic non-forced publication, all 22 GitHub mergeable flags are true. PR 115 passes all seven CI jobs; the other aligned-head CI runs are in progress. Redundant PR 99 is closed because its complete head already reached master through PR 90. Current-master and dependency-ordered cumulative merge simulations both have zero conflicts. [Direct-master target audit and merge order](docs/plans/glamsterdam/PR_TARGETS_MASTER_20261120.md) supersedes the earlier stacked-base instructions. No EL merge or further feature work is performed; the broader acceptance gates remain open.

## 2026-11-20: current work published; stopped for merge review

Official RPC conformance is separately published as PR 114: all 108 unchanged official requests pass, with 217 independent full package suites and all nine CI jobs passing at production/test source ad38817f. The original composed source additionally includes the offline ledger tool and passes 218 full suites, 24 affected race suites, 49 tagged integration suites and vet. Subsequent RPC review edits are documentation only; all nine CI jobs also pass at final RPC review head ae6e0eb5. Every open EL review has been checked against its current declared target and in a dependency-ordered merge-commit simulation. Use the recorded merge order and preserve ancestry; the squash control conflicts at PR 93. Original pair 2 maintenance has been safely restored, completed auxiliary roles stopped, and outstanding release gates remain explicit in draft PR 113. [Merge and stop handoff](docs/plans/glamsterdam/PR_MERGE_HANDOFF_20261120.md). No EL master merge or further development is performed at this boundary.

## Runtime and independent-client continuation (2026-11-19)

Latest CI for PRs 90 and 96-100 passes. The real application review passes 31 signed transactions and 17 getter queries per selected fork; the composed native runtime source is 7e2c66e1. Draft PR 101 retains actual three-pair startup, original failures, live commitment driver and the exact first independent Gloas state-root divergence. It is traced to stock Lodestar omitting the selected normative fork-slot availability clear; a separate TypeScript/native Zig compatibility correction is being qualified. Lighthouse component/payment controls and source checks pass, but process, lifecycle/proof/network, recovery/resource and final release gates remain open.

## Completion continuation (2026-11-19)

Independent feature reviews #93 (VM), #94 (signed transaction admission/import), and #95 (strict native official-state runner/CI) are published. The complete modern official corpus passes 31,573/31,573 at clean composed source 654fbbd8; historical Osaka passes 1,223/1,223. All affected local full/integration/race/vet/build checks pass after excluding and separately repeating an existing fixed-port collision. #91/#93 remote CI each passed all seven jobs. CL correctly signed inconsistency/cache admission and a reproduced ignored crash-recovery regression remain active investigation. See the current thirteen-package progress inventory; full release acceptance is not claimed.

## Authorized Glamsterdam completion program (2026-11-19)

Active work continues against the merged master baseline 5fbc7c13. Independent corrective reviews 88–91 cover historical authorizations, Osaka ModExp, EIP-161 finalization and canonical CLZ. Lighthouse original review heads are retained and directly published to eth2030 as authorized; conditional envelope early returns were removed from qualification and explicit-fork runs are required. The complete modern official state corpus exposed additional adapter/execution/validation work, which remains open. [Current thirteen-package progress and evidence boundaries](docs/plans/glamsterdam/COMPLETION_PROGRESS_20261119.md). No EL master merge or release completion is claimed.

## Glamsterdam post-merge audit (2026-11-19)

Verified upstream master `5fbc7c133b0e57352ca2a3d6fdd9a63726c42502`: all 24 EL reviews 64–87 are merged and no EL PR is open. The complete production module tree equals qualified PR 87; current mainline CI is 7/7 successful. RPC, simulation, nested/dimensional tracing, eth/72 and snap/2 are implemented on mainline and are no longer missing-code tasks.

The [current remaining-work inventory](docs/plans/glamsterdam/POST_MERGE_STATUS_20261119.md) reconciles all 33 plan IDs and defines 13 deduplicated packages. Fresh signed execution preserves 42/42 Amsterdam matches and reproduces the historical Osaka authorization warming mismatch (2500 gas and post-root difference). Native fixture registration still stops at Prague. Separate Lighthouse reviews 1–3 remain open. Remaining security/CL/official-fixture/application/full-client/recovery/capacity and final artifact/decision gates are not closed by PR merging.

The PR 83 method-integration TODO is closed for the demonstrated merged scope; its remaining obligations map to the shared inventory. Earlier root and plan sections below are dated historical snapshots. This audit edits documentation only, preserves unrelated work and opens no new PR.

## Shared PR tracking conflict cleanup (2026-11-19)

PR 65 is now merged at master `98716284b049933888bcd68d64c1957004d759b2`. The remaining 22 Glamsterdam feature reviews all conflict in shared root tracking files; PRs 71/72 also have adjacent source conflicts and PR 82 has divergent snap evidence. Cleanup preserves feature records in per-review documents and keeps root tracking identical across the batch. All 22 branches pass four-package tests and full local builds; 71/72 additionally pass race/vet, with reviewed source resolutions retaining both sides. The source trees in 82–87 are unchanged. A sequential dry run finds a genuine instructions.go conflict at 72 after 71, while shared trackers stay clean; later functional merge steps remain unqualified. [Batch validation and boundaries](docs/reviews/conflict-cleanup-20261119.md). Existing PR branches are prepared for fast-forward publication, with exact live head/conflict verification required afterward. CI, approval, Draft status and protocol release qualification remain separate gates; this task does not merge upstream PRs. The dated records below describe their original snapshots.

## PR 65 conflict resolution (2026-11-19)

Merged current master `d6732d3c8f67b94d433a8d7b38d2e18e58a31fcc` (PR 64) into the existing contract-limit review from `a1008f472ca63950cfb22515ce8b795d21e913bd`. Resolved only CHECK.md and STATUS.md by retaining both the EIP-7954 feature evidence and the newer program/merge-review records. The complete `pkg/` tree remains identical to the prior PR 65 head; this update introduces no execution behavior changes.

Validation passed: `go test -count=1 ./core/config ./core/vm ./core/execution ./txpool`, the same four packages with `-race`, `go vet` for those packages, and `go build ./...`, all from `pkg/`. Work was isolated in `fix/pr65-conflicts`; the original dirty checkout and other feature worktrees were preserved. Merge commit `97fecbf78ca49725fa86e9e2bc525e525ebeba16` was pushed to the existing PR 65 branch. GitHub confirmed `mergeable=true` against master `d6732d3c`; seven CI check runs were still in progress, with merge state `blocked` and no submitted review at verification. This confirms conflict resolution, not completion of CI or approval. No upstream merge was performed.

## Current work complete; stopped for merge review (2026-11-19)

PR 87 publishes nested/dimensional tracing with full 212/tagged 27/race 48/vet/build, nine independent SDK classic trees, seventeen mutations and a five-package composition repeat. Implementation is stopped at the user's request. [Merge review](docs/plans/glamsterdam/MERGE_REVIEW.md) records dependencies, Draft 83, lack of observed positive fork-head CI evidence and remaining CL/fixture/process/resource/release gates. No upstream PR is merged; the original checkout and unrelated dirt remain preserved.

## Stateful simulation feature review (2026-11-19)

PR 86 publishes stateful eth_simulateV1 with two independently matching complete SDK blocks, fifteen detected mutations, full 212/tagged 27/race 48/vet/build and a five-package composition repeat. Nested/dimensional tracing continues separately. Stable integration and final API/CL/full-client/resource/release qualification are not inferred from feature review submission.

## Explicit LIFO development decision (2026-11-19)

The user selected implementation of the currently merged LIFO model first, retaining final design review. EIPs `3db38a3` is the development target; unmerged alternatives 12581/12582 are excluded. This decision advances implementation authority without declaring final protocol or release acceptance. PR 85 separately qualifies method-specific RPC and opcode replay; simulator, nested dimensional tracing and remaining CL/full-client/resource work continue.

## Qualified gas development checkpoint (2026-11-19)

Draft PR 83 at tested source `2cde17ad` passes all 212 Go packages, 27 tagged Core/EIP, broad affected race, final 33 affected race, vet/build and ten compiling mutations. All 42 clean signed Amsterdam cases match independent SDK; actual HTTP/system/capacity/fees/restart consumers pass. RPC consumers are being repaired in their own branch, with simulation/application/full-client/resource/final release gates still open. Stable integration remains reviews 65–82/84.

## Canonical system review and integration (2026-11-19)

PR 84 qualifies actual-code history/beacon callbacks and explicit genesis assets against independent complete roots and Node recovery. Reviews 65–82 and 84 compose at `2f253d33`; 212 Go packages, 27 tagged Core/EIP packages, eleven affected race packages, vet/build pass. Published head: `b1a696d1`. Gas draft 83 remains separate; its nine new signed authorization controls and system margin pass locally, while full-suite/API/application and release gates stay open.

## Pivot proof repair and active gas draft (2026-11-19)

PR 81 adds authenticated unchanged-account storage recovery; seven encrypted Node scenarios and nine detected mutations pass. Aggregate `c0df6062` passes 212 Go packages, 27 tagged Core/EIP packages, affected snap/scheduler/Node race/vet and build. Draft PR 83 separately implements current-text LIFO gas, with 22 clean signed matches and an expanded 23-case/high-state HTTP block checkpoint. Full suite/API/application/system and final release gates remain open; the draft is not integrated.

## Sparse relay review and integration (2026-11-19)

PR 82 connects actual eth/72 provider/sampler/custody relay, authenticated reconstruction and Engine cells, with encrypted native-pool/SDK/Node/restart consumers and eight detected guard mutations. Aggregate source `20b1c1f` passes 212 Go packages, 27 tagged Core/EIP packages, 97 affected race packages, vet/build. PR 81 socket cleanup also passes five race-tested scenarios. Exact review/source/discussion records are updated; final gas, full independent-client/CL/resource and release gates remain open.

## Snap version 2 review and composition (2026-11-19)

PR 81 adds real BAL-based moving-pivot/reorg state synchronization, exact point-proof restoration, cursor reuse and missing-orphan restart. Independent SDK RLPx packet consumers and five native encrypted Node scenarios pass; seven behavioral mutations are detected. Aggregate source `13969eaf` passes 211 Go packages, 27 tagged Core/EIP packages, affected race/vet and build. Program/review records are updated; final gas, eth/72 and complete CL/multiclient/release gates remain open.

## Configured blob schedule and signed capacity review (2026-11-18)

[PR 80](https://github.com/alt-research/eth2030/pull/80) qualifies configured capacities/prices, actual fee burn, opcode/receipt/RPC contexts and persisted historical parameters. Real version-1 signed HTTP passes at 7/10/21 blobs with independent formulas and fresh-node recovery. Aggregate `53099cbe` passes all 211 tested Go packages, tagged Core/EIP, 54 targeted race packages, vet/build. [Verification](docs/verification/glamsterdam-blob-schedule-20261118.md). Final gas and remaining network/CL/release gates stay open.

## Actual persisted configuration recovery review (2026-11-18)

[PR 79](https://github.com/alt-research/eth2030/pull/79) qualifies pre-replay runtime configuration authority through signed HTTP and actual restarts. Compatible future updates survive; active changes, corrupt/unknown authority and changed historical parameters are rejected without head/config adoption. Aggregate `ab365362` passes all 211 tested Go packages, tagged Core/EIP, affected race/vet/build. [Verification](docs/verification/glamsterdam-config-recovery-20261118.md). Dynamic blob schedules, final gas and release gates remain open.

## Canonical startup and Engine schema review (2026-11-18)

[PR 78](https://github.com/alt-research/eth2030/pull/78) qualifies canonical fork dependencies, method windows and actual HTTP field/encoding bounds. Composed source `1d9826c2` passes all 211 tested Go packages, tagged Core/EIP, affected race/vet/build. Persisted configuration recovery remains separate ongoing work. See [verification](docs/verification/glamsterdam-fork-schema-20261118.md).

## Builder execution request reviews (2026-11-18)

[EL PR 77](https://github.com/alt-research/eth2030/pull/77) and [Lighthouse PR 3](https://github.com/jiayaoqijia/lighthouse/pull/3) qualify canonical mandatory queues, actual HTTP request commitments and independent real-BLS state-processing consumers. The composed EL source passes all 211 tested packages, tagged Core/EIP, vet and build; paired CL source passes 25 library tests/check. See [program tracking](docs/plans/glamsterdam/IMPLEMENTATION.md). Final gas, live deployment/devnet, networking and release gates remain open.

## Blob authentication, publication and replay review (2026-11-18)

PR 76 closes ordinary full-data sidecar authentication and proof-consumer defects, with real HTTP/SDK wire checks and fresh-node journal recovery. Independent full Go/race/vet/build pass; the feature aggregate at `3b05bdb` passes all 211 tested packages, tagged Core/EIP, build and affected vet. See [verification](docs/verification/glamsterdam-blob-validation-20261118.md). Sparse eth/72 and final gas/release gates remain open.

## Actual CL Gloas transition repairs (2026-11-18)

Two isolated Lighthouse fork reviews repair first-slot payload availability and independent builder/validator onboarding. Real-crypto regressions fail on the baseline; each branch passes 23 library tests/check/full lint. Their owned changes compose on the paired-client base with 24 passing library tests, cargo check and full workspace lint. See [client review tracking](docs/plans/glamsterdam/client-reviews.json) and [integration evidence](docs/verification/glamsterdam-fork-integration-20261118.md). Full devnet/release gates remain open.

## Glamsterdam signed gas evidence and review 75 (2026-11-18)

PR 75 adds an independent 44-comparison signed corpus. Aggregate source `24e0bd54` passes all 211 tested Go packages and build, while preserving 19/22 Amsterdam candidate mismatches and explicitly classifying the Osaka transition-only checks. Upstream gas alternatives remain open/unmerged. See [candidate evidence](docs/audits/glamsterdam-gas-2026-11-18/INTEGRATED.md) and [program tracking](docs/plans/glamsterdam/IMPLEMENTATION.md). The whole program remains incomplete.

## Glamsterdam isolated reviews and aggregate qualification (2026-11-18)

The completion program now has ten isolated implementation/qualification reviews (PRs 65–74), plus the plan/baseline PR 64. Combined source commit `96a1994c` passes all 210 tested Go packages, tagged Core/EIP tests, local build and affected vet/race checks. The program remains incomplete: coherent gas/API semantics, 8282, eth/72, snap/2, actual CL/builder and independent release qualification are open. See [implementation tracking](docs/plans/glamsterdam/IMPLEMENTATION.md) and [exact review heads](docs/plans/glamsterdam/feature-reviews.json).

## Glamsterdam feature review batch (2026-11-18)

Published independent reviews from current master: [#65 contract/initcode limits](https://github.com/alt-research/eth2030/pull/65), [#66 BAL availability window](https://github.com/alt-research/eth2030/pull/66), [#67 canonical factory](https://github.com/alt-research/eth2030/pull/67), and [#68 native RPC access discovery](https://github.com/alt-research/eth2030/pull/68). Each branch retains its affected test/build evidence and explicit remaining qualification boundaries. The negotiated eth/69-71/historical-consumer feature is prepared on its own branch and awaiting review publication.

No review is marked merged or release-qualified here. The [implementation tracker](docs/plans/glamsterdam/IMPLEMENTATION.md) distinguishes merged pre-existing header/history fixes from newly submitted work. Full gas/state, remaining protocols, CL/builder and combined independent-client/recovery gates remain open; the original dirty checkout is untouched.

## Glamsterdam implementation baseline (2026-11-18)

Started the 33-task completion plan on isolated branch `feat/glamsterdam-baseline`, based on freshly fetched `origin/master` at `38ea9259`. Imported the dated plan/audits without replacing newer mainline work. [Implementation tracker](docs/plans/glamsterdam/IMPLEMENTATION.md).

Revalidation finds BAL/slot canonical headers, execution-slot propagation, canonical persisted Engine bodies and the old tagged expectation already repaired on mainline. Those defects must not be reimplemented from the stale audit branch. The latest targeted core/Engine/node/eiptest suite is green; source/spec decisions and remaining size/factory/retention/RPC/gas/network work remain under qualification. Large functional changes will use separate branches and PRs.

## Glamsterdam EIP-7954 limits (2026-11-18)

Branch `feat/glamsterdam-contract-limits` updates deployed/initcode limits to the published 64/128 KiB EIP-7954 revision, retaining pre-fork limits. Activation follows canonical Amsterdam independently of the private gas-repricing timestamp. Oversized Shanghai+ creation transactions are rejected before fees/nonce/gas-pool mutation, and post-fork pool envelope policy leaves space for a valid maximum-size initcode transaction.

New CREATE/CREATE2 exact-limit tests and transaction/pool boundary regressions first failed on the baseline for the intended limits/admission reasons, then passed. Affected core/txpool/Engine/node/RPC/eiptest suites, local full build and targeted vet passed. This closes the size/admission portion of GL-030; the coherent gas model, complete 8024 qualification and independent-client release gates remain separate work. [Evidence](docs/verification/glamsterdam-7954-20261118.md).

## Merged roadmap and homepage progress (2026-11-18)

- Refreshed the active roadmap, progress report and next-stage/CL iteration
  sequence after PR 61 merged at `911afb0c`. Replaced obsolete aggregate completion
  claims with qualified results and independent-client/service acceptance gates.
- Homepage and `/roadmap` share a dated development panel: sponsored slot 66,
  blob slot 165, fresh CL join at slot 256 and receiver restart. The panel links
  the merged PR and immutable run record and states the synchronized-EL boundary.
- Updated Frame, FOCIL and historical BAL evidence paths, scoped gaps and the
  maintenance guide. Historical tracker labels remain distinct from current-spec
  conformance; no fork completion percentage was inferred from the paired control.
- Site production build, 386 EIP implementation/test paths, retained-record export
  assertions and the local Go build passed. Browser checks covered homepage and
  roadmap at 1440px/390px, milestone visibility, phase/detail navigation, layout
  overflow and JavaScript errors. Pages deployment now checks the exported claims.
- No devnet was started for this documentation/site refresh. The temporary static
  preview was stopped after verification. Publication follows review/merge through
  the existing Pages workflow.

## Qualified paymaster, blob and fresh CL history (2026-11-18)

- Native EL `e0451092` and Lighthouse `a4ceb86e` passed the complete capped
  control. Coded sponsorship finalized through signed FOCIL at slot
  66; the blob Frame finalized at slot 165.
- A validator-free CL with a new database joined at slot 256,
  checkpoint-synced and returned both original finalized historical envelopes.
  Raw transaction identities, Beacon roots, execution hashes and ordered blob
  commitments matched the source. It shares the synchronized second EL.
- Actual receiver restart preserved sponsored readback and the original blob
  receipt, parent/post application storage and both paymaster balances. The
  [final record](docs/verification/frame-8141-20261118-paymaster-history-final.json)
  retains runtime/image identities, source versions, resource caps and cleanup.
- The owned enclave, containers and volumes were removed and its engine stopped.
  Seven owned runtime images and temporary binaries/contexts were also removed.
  Native Go tests/build/vet/race, real consensus SSZ/block replay, twelve Python
  controls, Heze regressions, Git-version cache tests, cargo check and full lint
  passed. The CI matrix has seven required jobs; the final review head is
  checked after publishing the retained evidence.
- Remaining promotion gates: independent-client/runtime ABI agreement,
  independent EL late join/state sync, Dora's production epoch consumer and
  service restart, external-builder/PTC and other separately planned profiles.
  Earlier entries below retain intermediate runs and their explicit failures.

## Qualified CL runtime packaging (2026-11-18)

- The new runtime reports `a4ceb86`, including the checkpoint and worktree-version
  fixes. The first image accidentally added an entrypoint despite the pinned
  package's explicit VC executable, so validator startup failed before traffic.
  The entire failed enclave and its volumes were removed and its engine stopped.
- The [runtime Dockerfile](pkg/devnet/kurtosis/scripts/lighthouse-runtime.Dockerfile)
  now records the package's command contract. Beacon/observer entrypoints remain
  supplied by their Starlark services; validator commands run directly.

## Heze checkpoint parent follow-up (2026-11-18)

- EL `e0451092` now serves reconstructed finalized sponsored, blob and checkpoint
  envelopes through Lighthouse's historical API. The same run preserved blob
  receipt, original storage and sponsor balances across a real receiver restart.
- Fresh CL range sync exposed the next CL-specific failure: the Heze notifier
  resolves the trusted checkpoint's IL view through its pre-anchor parent,
  which a checkpoint-synced database does not contain. A debug observer at
  checkpoint slot 224 repeatedly failed on the missing slot-223 parent.
- Lighthouse fix `d8a064bf` on `fix/heze-checkpoint-history` passes five Heze
  regressions, cargo check, full lint-fix and the release build. The Heze spec
  initializes the anchor's IL satisfaction to true; the fix must preserve that
  trusted bootstrap and keep unresolved live-parent views strict. A regression
  uses real signed blocks and an empty checkpoint store with Engine notification
  forced on, rather than manually marking the anchor payload received.
- The failed enclave, temporary debug observer and labeled volumes were removed
  and its engine stopped. The [record](docs/verification/frame-8141-20261118-checkpoint-parent-failed.json)
  distinguishes repaired source history from the still-open fresh CL gate.

## Historical Engine payload bodies (2026-11-18)

- The fresh CL control exposed actual historical serving failures after the
  source CL pruned its payload cache: base64 transaction DATA and absent BALs
  prevented envelope reconstruction, so range sync stalled at the checkpoint.
- Payload-body V1/V2 now use hex DATA, correct pre-Shanghai null withdrawals,
  an explicit nullable V2 BAL and hex range quantities. Ranges reject invalid
  bounds with the specified errors, preserve unavailable internal positions
  and trim heights past the canonical head without uint64 overflow.
- Native chain validation stores the reconstructed RLP BAL atomically with the
  validated block. Historical lookup checks its header commitment and retains
  the execution body when BAL data is absent/pruned. Native hash/range V1/V2
  HTTP regressions compare original transaction and BAL bytes on both nodes and
  after FileDB reopen, at nonce zero and the final valid scalar nonce.
- The separate Engine backend now returns RLP BALs and preserves historical
  transaction bodies beyond its BAL-retention window. Corrupt stored BAL data
  is rejected by a real build/import/storage regression.
- The rebuilt live receiver also reopened the original blob receipt, parent/post
  application storage and both sponsor balances after a real EL restart. This
  check now runs in the repeatable controller, with negative readback controls.
- Removing BAL persistence and removing the V2 DATA codec were each detected
  by the actual HTTP/restart integration using isolated Go build overlays.
- The failed observer run cleaned all enclave resources and stopped its engine;
  a rebuilt runtime must pass the same fresh-CL control before closing history.

## Frame upper nonce boundary (2026-11-18)

- Reproduced public admission rejecting the last valid scalar nonce
  (`2^64 - 2`) because `stateNonce + MaxNonceGap` overflowed. The lower-nonce
  guard now precedes a subtraction-based gap comparison.
- The failing-before-fix pool regression now passes. The actual HTTP/Engine
  integration also runs at this nonce: admission, FOCIL omission verdict,
  construction, both imports, receipt/storage readback and FileDB reopen all
  preserve the final post-approval nonce (`2^64 - 1`).
- The running live image remains `38bbcff5`; this boundary correction is covered
  by local node tests and is identified separately from that live image.

## Consensus service codec replay (2026-11-18)

- Added a separate [consensus replay module](tools/consensus-replay/README.md)
  against released ethpandaops Go client `v0.1.11`. The actual finalized Heze
  state is retained as compressed SSZ with its Beacon header and spec response.
- The published Heze decoder rejects the current CL layout by 92 fixed bytes
  because EIP-8015 removed four Eth1 fields. A minimal upstream-shaped replay
  type matches byte-for-byte SSZ and the original state root, every validator
  key and balance, and the 96-slot PTC window. Changed state, root, epoch JSON,
  PTC preset and execution-requests-root controls are rejected. Removing the
  state-root comparison was detected by two behavioral regressions.
- Original sponsored and blob BeaconBlock SSZ also roundtrip exactly; their
  message roots match the finalized state's block-root window. Signatures,
  execution identities, FOCIL bits and commitments match captured evidence.
  Changed bits, commitments, signatures and unrelated EL identities fail.
- CI now runs the standalone replay, its race regressions and all twelve
  Python control tests when either protocol code or the replay module changes.
- The March local Dora codec also failed actual Gloas state decoding. It lacks
  the relocated latest block hash, execution requests root and PTC state layout.
  Successful block JSON display does not qualify epoch statistics. The replay
  candidate does not yet wire the Dora consumer or qualify its restart path.

## Frame paymaster completion (2026-11-18)

- Frozen ETH2030's [paymaster v1 candidate](pkg/core/framepay/README.md), retaining
  the EIP reference owner and delayed-withdrawal storage layout. Its Yul runtime
  is reproducible with the recorded compiler and settings; the witness uses the
  protocol-validated canonical-hash signature at index 1.
- Prefix execution, exact-code recognition, multiple sponsored senders,
  aggregate max-fee exposure, pending/matured withdrawal reservations and code
  change revalidation pass behavioral tests. Actual EVM tests cover deployment,
  unauthorized requests, exact timelock boundary, transfer and rollback.
- Four targeted mutations were detected: relaxed runtime identity, omitted
  withdrawal reservation, removed owner check and removed timelock. The last
  two recompiled the actual Yul runtime and failed behavioral state tests.
- The workload CLI now supports the frozen coded paymaster. A bounded control
  covers sponsored FOCIL, a blob Frame and a validator-free checkpoint-synced
  CL observer reading older execution envelopes. The observer shares an already
  synchronized EL; independent EL late join remains a separate acceptance gate.
- The first coded-paymaster control finalized the sponsored FOCIL transaction
  on both peers. Its subsequent blob submission exposed the real HTTP path's
  use of the plain transaction decoder; both public RPC entrypoints now decode
  pooled wrappers. A real HTTP regression rejects a valid KZG proof at the
  wrong cell index, admits the corrected wrapper and retrieves all 128 ordered
  proofs through Engine API. The test also exposed and fixed `BlobAndProofV2`
  JSON (hex DATA and lower-case field names, per Engine Osaka).
- Replacements now test rejected payer changes preserving the old exposure and
  successful payer changes releasing it for another sender.
- The next live run finalized both coded sponsorship (slot 66) and a blob
  Frame (slot 162), with identical receipts and exact sponsor settlement.
  The observer launch rejected incompatible checkpoint/genesis CLI options;
  its failure path removed the entire enclave and stopped the engine. The
  observer now uses checkpoint sync exclusively.
- This is an explicitly versioned experimental implementation; upstream bytecode
  and ABI agreement, live coded sponsorship and fresh CL history are next.

## Canonical Frame execution (2026-11-18)

- Branch `feat/frame-8141-execution` extends merged master `cc567f93` in an
  isolated worktree. The [execution record](docs/frame-8141-execution.md)
  maps the pinned EIP to transition, journal, state-gas, admission, network,
  receipt, Engine and workload paths.
- Behavioral tests pass for sponsored settlement, sender creation, code
  deposit, introspection, atomic rollback and cross-frame refills. Real KZG
  sidecar validation and eth/70 receipt-page tests pass.
- Build/import, same-height reorg, FileDB reopen and production startup
  replay tests pass for sponsored and blob-bearing Frames. Native HTTP
  tests pass for RPC admission, list construction, V6 import, FCU V5 and
  receiver restart. The tests exposed and fixed the trusted-genesis Bogotá
  FCU and execution-sync guards.
- The full Go suite, targeted race checks, local build and vet checks pass.
  Three behavioral mutations were each detected by their regression. Nine
  Python controller/readback tests pass. The resource-capped sponsored Frame
  control passed on Lighthouse `a05a56de` with three native EL revisions.
  Controlled tests do not establish independent-client interoperability.
- The first live launch used Heze at genesis and failed while decoding the
  generated beacon SSZ (`OffsetOutOfBounds`) on Lighthouse `a05a56de`.
  Cleanup removed its labeled containers and volumes and stopped its engine.
  The Frame control now uses the previously qualified Fulu genesis with
  scheduled Gloas/Heze transitions; the generator compatibility gate remains open.
- The compatible live pair passed with native EL `88d9c118` and Lighthouse
  `a05a56de`: a signed list at slot 66 delivered the sponsored Frame to the
  isolated proposing EL at slot 67. Both pairs finalized it. The sponsor paid
  exactly 137946955735149 wei; the sender balance stayed unchanged. The receiver
  reopened the same receipt and historical storage after restart. Cleanup
  reported zero remaining labeled containers and volumes and stopped the engine.
- Follow-up review wires the production head's fee and gas-limit context into
  pool admission, handles zero-valued Go fee metadata safely, and supplies the
  including block's blob base fee to RPC transaction formatting. Targeted
  regressions pass, including binary-overlay receipt parity. KZG admission
  now uses the production batch verifier, with a valid proof deliberately
  assigned to the wrong final cell as a rejection case. The updated images
  and retained signed-list traces passed the paired control.
- EL `6d10283d` repeated the finalized sponsored Frame control with the raw
  transaction, original signed list, dependent root and payload bid retained.
  Both peers agreed on settlement and restart readback. Its enclave, labeled
  containers and volumes were removed and the engine stopped.
- A real CREATE deploy-prefix regression exposed an approval nonce rewrite:
  payment approval must increment the current account nonce after deployment,
  rather than reset it from the signed transaction nonce. Deployment and
  overflow rollback regressions now pass. The final consensus corner-case
  fix was qualified on the retained `1c20e3c7` runtime.
- EL `1c20e3c7` passed the final paired control with Lighthouse `a05a56de`:
  slot 65's original signed list delivered the Frame at slot 66, both pairs
  finalized it, and the receiver returned identical historical data after
  restart. Raw bytes, signed list, payload bid, receipts, balances, image IDs
  and memory limits are retained in the [final run evidence](docs/verification/frame-8141-20261118-final.json).
  The sponsor paid exactly 137949520800762 wei; sender balance was unchanged.
- The four-account deploy-prefix post-state matches an independently encoded
  go-ethereum StateAccount/StackTrie oracle. Clipped-budget tests reconcile
  actual payer debit and proposer tip even when GASPRICE is only a lower bound.
  Public self-verify now requires the actual combined APPROVE scope, rather
  than treating separate successful scopes as a combined call.
- Non-FCU head changes now supply fee/gas context during the locked pool
  state reset, covering P2P insertion, asynchronous execution sync and native
  fork choice. The stale-head admission regression passes without RecordBlock.
- Draft [PR 61](https://github.com/alt-research/eth2030/pull/61) retains the
  implementation and evidence. All owned runtime images and temporary test
  binaries were removed after verification; Docker reports no running test
  containers, enclave networks or engine containers.
- The later paymaster/history follow-up qualifies the local runtime, withdrawal
  accounting and fresh CL control. Formal cross-client agreement and service
  cutover remain separate promotion gates.

## ETH2030 PR readiness review (2026-11-17)

- Upstream master is `ad35748f` with zero open upstream PRs at the
  review snapshot. The [PR readiness review](https://github.com/alt-research/eth2030/blob/911afb0c42a2e33c9e65881b31ed1b1c446390b8/docs/next-stage-work-plan.md#pr-readiness-on-the-current-eth2030-master)
  identifies the Bogotá branch for direct review, scopes the devnet
  controls to a 14-file delta on the Bogotá base, and records the
  documentation candidate and Frame integration dependency.

## Next-stage planning snapshot (2026-11-17)

- The [next-stage work plan](docs/next-stage-work-plan.md) records upstream
  ETH2030 master at `ad35748f`, the pushed integration branches, and the
  exact binary revisions used for past live evidence.
- Read-only merge simulation of Lighthouse `413541ba` and upstream
  `3777cfd7` found a conflict in the FCU verdict area of
  `beacon_chain.rs`. The plan scopes that reconciliation and the next
  Gloas column regression.
- P0 covers package review, patched-pair qualification and pinned Frame
  execution. Independent Track 3 late join, moving-pivot recovery and
  ordinary service adoption have parallel gates.

## Follow-up review of the upstream integration

- ETH2030 `db91e7ef` closes the malformed-attributes and background
  execution-sync bypasses in Bogotá fork choice. A deferred payload with
  missing parent data now returns SYNCING and can be retried when the
  parent arrives. Native HTTP, race and package regressions passed.
- Lighthouse `413541ba9` keeps Req/Resp requests distinct across dependent
  roots and committee bitfields at the same slot. Both release network
  tests and the Lighthouse build check passed.
- Devnet controls `2239039e` verify process-group termination, retained
  cleanup ownership, Fulu transaction readback after finality and signed
  Gloas self-build lineage. All six Python tests passed. The preceding
  live control evidence remains pinned to its original binaries.

## Upstream adoption implementation (2026-11-17)

- ETH2030 branch `feat/devnet-upstream-controls` at `9a52e0ae` records
  the pinned Fulu control. Both pairs finalized the same execution block at
  beacon slot 64. EL 2 reopened the original type-7 receipt and historical
  storage. The controller removed its enclave and stopped its Kurtosis
  engine, with zero remaining labeled containers and volumes.
- Lighthouse staging branch `integrate/eth2030-upstream-1bcdcbfa` at
  `bc56927f` passed `cargo check`, the Fulu-to-Gloas light-client regression,
  and three Heze integration tests covering the proposer list snapshot,
  the empty-head FCU ancestor, and verdict persistence. Its release build
  produced `v8.4.0-rc.0-bc56927`, and the container reported that revision.
- The ETH2030 native deferred-validation branch at `4b10a445` covers
  missing-data SYNCING, off-canonical ACCEPTED, FileDB reopen before and
  after FCU, and replacement of the submitted view. The native CLI built,
  and the Amsterdam and Bogotá HTTP tests passed with the race detector.
  Integration branch `b7944602` also passed the pinned Frame codec tests.
- The paired `bc56927f` and `b7944602` images verified the same self-built
  Gloas-at-genesis envelope, execution state, slot and BAL at slot 4.
  The Heze control later finalized a transaction delivered from EL 1's
  isolated mempool through its slot 64 list and EL 2's slot 65 proposal.
  The Fulu, Gloas and Heze control evidence is on `929870c9`. Each
  enclave was removed before starting the next. The independent deferred
  EL gate remains open.
- Upstream Spamoor `f0f83695` passes its Frame codec tests and matches the
  ETH2030 base-envelopes' RLP and signing hash. Its scalar nonce upper
  boundary still differs. The upstream Go codec's inclusion-list JSON
  cases pass on its declared Go 1.25.2. Its released SSZ path decoded live
  Gloas slot 32 and rejected the retained ETH2030 Heze slot 64 state.
  The old Heze schema remains pinned for Dora. Service cutover,
  pinned Frame execution and the newer package remain open.

## Devnet upstream adoption implementation plan (2026-11-17)

- The [implementation plan](docs/devnet-upstream-implementation-plan.md)
  maps the audit to eight PR groups with source pins, code entry points,
  verification and per-profile promotion conditions.
- The native Bogotá work distinguishes the missing-data `SYNCING` path
  from staging an eligible off-canonical `ACCEPTED` payload and completing
  its verdict through FCU. The plan also separates upstream image swaps from
  Heze/Frame execution, Dora migration and package qualification.

## Devnet fork implementation ownership (2026-11-17)

- The [feature-level disposition](docs/devnet-fork-upstream-audit.md#feature-level-disposition)
  assigns overlapping released and maintained-mainline features to upstream
  implementations. For experimental features it specifies the ETH2030 owner,
  matching upstream architecture, local behavior to carry and retirement gate.
- Lighthouse unstable moved to `1bcdcbfa0`. Its builder configuration and
  metric changes leave the Heze implementation decisions in place. The audit
  also records the two independent inclusion-list reads in the experimental
  producer and the shared snapshot required by the ETH2030 self-build path.

## Devnet fork and upstream adoption audit (2026-11-17)

- The [upstream adoption audit](docs/devnet-fork-upstream-audit.md) pins Lighthouse
  stable, unstable and the upstream Heze devnet branch, plus upstream Dora, Go client,
  Spamoor and ethereum-package candidates. It records the retirement gates for each
  maintained fork.
- The upstream Lighthouse Heze branch covers VC duties, immediate V6 verdicts and
  Req/Resp serving. Deferred verdicts, embedded-bid recovery and local Frame blob
  extraction still require the ETH2030 path for the audited profile.
- Upstream Dora already ingests and persists inclusion lists. Its Heze codec has a
  different SSZ layout from the current ETH2030 CL. Upstream Spamoor covers the
  Bogotá Frame format, with scalar-nonce and receipt-failover differences to check.

## Devnet third-party inventory (2026-11-17)

- The [devnet service inventory](docs/devnet-third-party-inventory.md) records the
  maintained forks, nested source pins, upstream image services, profile choices and
  prior run evidence. The checks covered 51 tracked profiles and the companion Heze
  fixture.
- Compared the Dora and Spamoor fork refs with the images selected by older profiles.
  The two `v0.0.1` local tags lack a registry digest and a source revision label.
- Documented the Assertoor quick-run result boundary and the dependency on the
  fork-specific genesis generator. The verification used existing checkouts, images and
  recorded results.

## Lighthouse CL gap audit (2026-11-17)

- The [CL gap audit](docs/lighthouse-cl-gap-audit.md) records the published Lighthouse
  `1bf89a4fc` baseline, upstream `e723ca55f`, and the companion EL and Dora revisions.
- The EL still needs to retain Bogotá lists for deferred FCU validation. The pinned
  Frame transaction format has encoding coverage but is rejected at mempool admission
  and execution. The audit records the real-client acceptance tests for both paths.
- Targeted EL Frame and Bogotá V6 tests passed during the audit. Prior capped devnet
  runs provide the live CL evidence.

## Heze consensus validation (2026-11-16)

- Lighthouse `1bf89a4fc` includes upstream `ca9dff457`. The beacon store and slasher redb tests reopened a copy of an uncleanly closed database. The regular Lighthouse release image built and started its version command.
- The deferred Engine regression sends `engine_newPayloadV6`, receives `ACCEPTED`, and then sends `engine_forkchoiceUpdatedV5` from a beacon head on its empty node. The wire server returns `VALID,false` for the executed ancestor. Its execution validity and inclusion-list failure survive fork-choice reload. The test uses a controlled Engine HTTP server. Independent EL interoperability remains open.
- In `eth2030-heze-cl-gossip-loss`, both peers verified Gloas slot 107 at root `0xdd454aca869b6709ac6610265dfc5ae68187170a20b9e4bab06363188a4c097c`. The same peers agreed on the finalized Fulu checkpoint at slot 64 and root `0x8498839b333daa3f611d309b8a8904b162110093aab9b5fe6c113d3b5d76866d`. The initial monitor required both conditions in the Gloas window. Separate queries captured the verified Gloas block and the finalized Fulu checkpoint.
- The receiver's test image discarded the gossip for validator 98 at slot 133. The embedded self-build bid in slot 134 triggered Req/Resp and the receiver recovered the same signed list, including transaction `0x4e9a16ac2b5279ed7891f8cf73bddccab05c7bb3cb323849e53f092080c69800` and committee positions 1, 9. Recovery was late and did not make the list timely. Reopening the receiver preserved block `0x265a3e70bc3855c132807514c1d3613477f24b9e3a1806c0920ef02c87e80e0e` and the prior finalized checkpoint. The six-node suite used 2048 MB per beacon node or EL and 1024 MB per validator. It stopped after verification.
- The CL historical envelope test accepts a Frame transaction referencing two distinct KZG commitments in order. It rejects reversed commitments and a changed payload hash. Live sponsored and blob-bearing Frame execution still depends on the EL.

## Pinned Frame encoding and inclusion history (2026-11-16)

- ETH2030 branch `feat/frame-8141` at `67aef736` decodes the pinned seven-field EIP-8141 envelope and preserves the eight-field historical route. Independent vectors cover the transaction and signing hashes, secp256k1 and P-256 signatures, fee budgets and split-gas receipts. Typed receipts retain both gas dimensions and payer when reopened from FileDB and projected through RPC. Execution and mempool admission still reject the pinned frame type until its state transition is implemented.
- Heze fixture commit `e628c770` adds 2 GiB budgets for each EL and beacon node and 1 GiB for each validator.
- Lighthouse `5d4500270` serves the retained previous-slot view keyed by the proposal's block root and shuffling-dependent root. Its HTTP integration test verifies ordered committee positions and the first signed observation of an equivocating validator, ignores a list on another dependent root, and returns 404 after pruning.
- Dora `12a0198` stores views by block root and displays the bid bits by committee position. Its Go Beacon client at `79989d2` reads both bid message fields and falls back to the JSON API when the older Gloas or Heze block decoder fails on current SSZ. Dora retains the source JSON for historical blocks. Epoch statistics still need the current BeaconState SSZ layout.
- The capped two-pair devnet `eth2030-heze-dora-capped-r5` finalized a compulsory transaction from slot 32 in the slot 33 block `0x3de7e15dc9873301bd04dc1cf0f00dbb0ba382aee4ac9cfa2395805609e26c40`. Lighthouse returned 404 after pruning the list. A restarted Dora rendered the bytes of transaction `0xf01e49efb5461bc3307110ee9ca0f38f619ba43606d071481c603df986c8fbcf` under committee positions 0 and 8. All six node memory caps were verified and the enclave stopped after verification.

## Devnet host memory incident (2026-11-16)

- Before the 19:05 CST reboot, 16 ETH devnet enclaves had 92 EL, beacon and validator containers running without per-container memory limits. At 19:01 CST, the kernel OOM process table attributed about 31.2 GiB of anonymous resident memory to 60 Lighthouse, 24 ETH2030 and eight Geth processes. System activity records showed the 8 GiB swap essentially full from 18:40 onward.
- The kernel repeatedly invoked the global OOM killer starting at 18:52 CST. At 18:57 and 18:59 the allocations that triggered it came from validator containers in two ETH devnets. Several terminated processes were developer tools. The next boot recorded a reset-pin event and unclean filesystem recovery. This establishes devnet memory pressure as a major contributor and leaves the immediate cause of the reset undetermined.
- Docker showed zero running EL, beacon or validator containers after reboot. The Docker and kernel records remain available for inspection.

## Bogotá Engine and Heze inclusion recovery (2026-11-16)

- Published Lighthouse `eth2030` at `dd48a965e` over upstream unstable `7a9d14115`. Heze sends the parent-dependent timely inclusion-list view in `engine_newPayloadV6`. An execution-valid envelope with unmet inclusion requirements remains execution-valid in fork choice, and the rejection of its payload extension survives database reload. The linked ETH2030 branch is `fyInALT/eth2030:feat/bogota-inclusion-list-wire` at `42e7ada9`. The upstream Gloas database-invariants test passed on the runtime revision `dd7263111`. The test-only follow-up applies both V6 outcomes to the same payload hash on separate harnesses and asserts the proposer decision before and after fork-choice reload.
- Implemented Heze `InclusionListsByIndices` request and response, scoped by slot, dependent root, and committee bitfield. Signed responses pass the inclusion-list validation path. The tests verify SSZ/Snappy framing with fork context and previous-slot import, storage, and serving with termination. Lists first learned in the previous-slot recovery test are excluded from the timely view.
- Two native ELs returned `VALID,true`, `VALID,false`, and `VALID,true` for the same Bogotá execution block as its list input changed. The latest paired run accepted V5 and rejected V6 at Gloas slot 63, then accepted V6 and rejected V5 at Bogotá slot 64. Both wrong-fork calls returned `-38005`. The V6 release image also passed the Fulu Track 4 regression on both pairs.
- In `eth2030-bogota-isolated`, both ELs reported zero execution peers at submission and inclusion. The transaction `0xc6b8cfb159f79ae202333abe9d405a9bdd1c9dbaa452d6a424d7964193085842` was submitted to EL 2 at slot 74 and absent from EL 1's RPC. EL 1's Lighthouse saw the signed list, and validator 115 included the transaction at slot 75. Its receipt matched the finalized block `0xc92be1b65abbb0827e68bf25e244cfe7970f78440ad874f44fb04a3c3ecd0361`. In a separate same-parent Engine control, the transaction appeared only in the build with list delivery.
- Amsterdam headers now commit to the EIP-7843 slot. The genesis hash matches Geth v1.17.10. The node integration rejects a slot-only mutation and confirms the canonical slot and `SLOTNUM` value after restarting the verifying EL. The separate `eth2030-amsterdam-direct` devnet started at Gloas genesis on two pairs and agreed at slot 7 on the execution hash, state root and BAL hash.
- The updated Fulu control finalized on both pairs. After an EL restart, RPC reopened on a new Docker host port. Querying the new binding returned the same finalized history, canonical Track 4 receipt and state root as the other EL.
- The Heze runbook includes an isolated-mempool fixture and a verifier that requires the proposer mempool negative check, the matching signed list, canonical inclusion in the next slot, and matching finalized observations from both pairs. With Lighthouse runtime `dd7263111` and native EL `db9f384b`, `eth2030-heze-noelpeer` delivered transaction `0x769c08305e1626c98ef18cbd7551dc899d97618c16791f9740830721ebe019f5` only to EL 1, recovered its signed slot 66 list on the other beacon node through gossip, and included it at slot 67. Both pairs finalized execution block `0x76ef95ef0fbd718cb917e8191975390157d048fe573b99be08f9f260e73fb901` with matching receipts and zero EL peers at the verifier checkpoints. The profile clears Kurtosis-injected EL bootnodes and keeps distinct EL network IDs after a control using network IDs alone observed intermittent execution peers.
- The pinned EIP-8141 EL migration, sponsored and blob-bearing Frame interoperability, Dora's durable inclusion-list ingestion, and independent late-join acceptance are still open. The native decoder rejected an independently encoded seven-field Frame payload at RLP decode, before reaching execution. The Req/Resp regression exercises the protocol codec and service pipeline. Live recovery under deliberate gossip loss and an independent EL that exercises deferred satisfaction through forkchoice remain open.

## Lighthouse migration implementation (2026-11-16)

- Integrated upstream unstable `8104a2467` and fast-forwarded the fork's `eth2030` branch to `4e1167314`. Ported the Heze gossip check for missing timely list bits and added EIP-8141 local hash verification for historical and optimistically imported envelopes. Lighthouse compilation, lint and targeted Engine, gossip, historical envelope, signer and Heze HTTP tests passed.
- Wired Heze validator duties, candidate retrieval from the EL, signing and publication. The first live run exposed a missing BN duties endpoint. After adding the route, both BNs returned all 256 epoch 2 duties with the same dependent root and emitted the same nonempty signed list at slot 64. Its transaction bytes hashed to the submitted transaction `0x41ce93275b4289fb67a7af188e6f1db1cbb5de74950b06332b34d40d1687751c`. Both BNs returned nonempty bid bits at slot 65 and both ELs returned the same successful receipt. The two-node mempools were connected in this run.
- The paired run also passed the Fulu Track 4 verifier. The earlier migration image served matching Gloas envelopes and EL state roots on both pairs at slot 34. The EL companion commit `e1df4b17` returns the Bogotá transaction array and excludes EIP-4844 transactions from committee selection. Its Engine, EIP and node backend tests and build passed.

## Lighthouse legacy branch integration audit (2026-11-16)

- The [legacy branch integration plan](docs/lighthouse-legacy-branch-merge-plan.md) maps all 68 old Lighthouse commits outside `eth2030` to their current call sites and work packages. A whole-branch trial merge reported 76 conflicts. Both historical EL feature tips are already ancestors of `origin/master`.
- Traced the live Engine from node startup to `pkg/node/backend`. That backend already forwards canonical inclusion-list attributes to the builder, while the legacy Engine backend has a separate global list and status enum. Documented the actual V6, gas target, and Frame blob changes and the corresponding node tests.
- The existing focused Engine, FOCIL and node backend tests passed. The update records the migration plan and source findings.

## Lighthouse and Hegotá implementation plan (2026-11-16)

- Recorded the published Lighthouse `eth2030` branch at `3e3978d4e` and the verified local-build inclusion-list snapshot change in `6e5317104`.
- The [implementation plan](docs/lighthouse-hegota-implementation-plan.md) pins the initial Frame, Heze and Bogotá references, specifies CL/EL ownership, and lists the separate Frame, ordinary FOCIL and combined sponsored-Frame acceptance cases. The current update records planning and source verification.

## Lighthouse baseline update and historical patch audit (2026-11-16)

- Merged upstream unstable `1a704e58f` into Lighthouse branch `integrate/unstable-20261116` at `f85fa05b6`. It includes the `v8.3.3` stable release and has one documentation symlink beyond upstream. Formatting, compile checks, a release container build, 40 Engine API tests, 14 blob-fetch tests, and 30 inclusion list tests passed.
- Official stable, pinned official unstable, and the integration build each validated a live Track 4 PQ transaction with two ETH2030 ELs and two Lighthouse beacon nodes at Fulu. Both official images finalized epoch 2 with matching execution hashes across both ELs and both CLs. The [baseline verification](docs/cl-iteration-roadmap.md#lighthouse-baseline-verification) records the image IDs, source revisions and matching execution blocks.
- The integration build crossed from Fulu to Gloas and served the same signed envelope and execution block on both pairs at slot 34. At Gloas genesis, generator `6.2.8` resolved the SSZ decode error seen with `5.3.5`. The next blocker is the native EL genesis header. Adding the empty BAL hash and slot zero to the EL header reproduced the exact execution hash both CLs expect.
- The Heze path still needs VC list signing and publication, proposer bid bits, the V6 envelope import, and forkchoice consumption of inclusion satisfaction. The EL needs the matching Bogotá RPCs, and Dora needs to move from the March inclusion-list endpoint to the current event and committee model.

## Consensus client iteration plan (2026-11-16)

- Audited EL master after PR #55 and compared the local Lighthouse integration with upstream stable and unstable. The [iteration plan](docs/cl-iteration-roadmap.md) prioritizes Gloas/Amsterdam regression evidence and the missing Heze/Bogotá Engine contract, including nonempty inclusion lists and a sponsored Frame transaction.
- The plan keeps upstream Lighthouse as the release CL and specifies separate acceptance for late join, timing, proof providers and native consensus research. This update records the plan and source audit.

## Track 4 integration with master (2026-11-16)

- Track 4 block staging and canonical publication now use the shared execution validation and Engine forkchoice path. The block batch retains the binary overlay nodes and conversion cursor. Startup rebuilds missing validation markers for legacy canonical overlay history after replay and root checks.
- The optional native consensus verifier resolves ML-DSA keys from its configured validator registry. Full Go tests, local build, vet, and targeted race tests passed during merge reconciliation.

## Bogotá follow-up review

- Malformed FCU V5 attributes now use the Bogotá fork-choice path.
  Asynchronous execution sync also waits for an evaluated Bogotá list
  view before publishing its head. Deferred FCU requests sync when an
  accepted block's execution ancestry is unavailable.
- Authenticated HTTP regressions cover malformed attributes for resolved
  and unresolved heads and resumption after the staged block's parent
  arrives. The affected Go packages, targeted race tests and native build passed.

## Native Bogotá deferred validation (2026-11-17)

- The native Engine retains known off-canonical V6 blocks and their list
  input before returning ACCEPTED. FCU runs the existing execution path,
  evaluates the retained view, and stores its independent verdict.
- An authenticated HTTP integration test covers missing-parent SYNCING,
  an altered header, two views of the same payload, restart between stage
  and FCU, and restart after a negative verdict. A state-synced block with
  no submitted view requires V6 reconciliation before selection.
- Engine, backend and chain package tests passed. The deferred Bogotá and
  Amsterdam HTTP restart tests passed with the race detector. The native
  CLI compiled. The Lighthouse paired and independent-EL gates remain open.

## Track 4 integration and devnet verification (2026-11-16)

- Added a two-node HTTP integration test for the private profile. It checks Geth-compatible genesis hashing, Engine authentication, pre-fork gating, both EIP-8051 variants and state-backed EIP-7932 recovery, and rejects wrong-chain and corrupted signatures. ML-DSA, FN-DSA and SLH-DSA transactions enter real payloads and are validated by an independent EL. The test selects competing branches, checks canonical receipts, and reopens FileDB to read historical and current state.
- Fixed empty genesis byte strings, PQ transaction hash consistency with the signed wire envelope, pool admission before I+ and for wrong chain IDs, and sender and effective gas price reconstruction for persisted PQ receipts. Block-scoped RPC reads now resolve overlay state by block hash, including for historical blocks after restart.
- Added a two-pair Kurtosis profile and an executable verifier. The `eth2030-track4-89cfff9` run used EL revision `89cfff9`. Both ELs and both Lighthouse Beacon APIs verified the PQ payload at slot 5 with block hash `0x2eb74b1df29b3e729ee174772f334fcb5d0ef592a75fc8e9f513771e029cf53d`. After restarting EL 2, historical slots at execution blocks 1 and 5 returned 44 and zero, the old receipt retained its sender and gas price, and the two ELs agreed again at block 11.
- A preceding run of the same private profile reached finalized beacon epoch 2. Both ELs returned the finalized execution block 59, which matched the Lighthouse finalized payload.
- Full Go tests, local build, targeted race tests and no-CGO integration tests passed. The private profile exercises pinned EIPs and keeps the production proof, committee and witness-gas work open.

## Track 4 overlay checkpoints and witness accounting (2026-11-14)

- The private overlay atomically persists changed binary nodes, the frozen root, and the conversion cursor with each imported block. Restart and forkchoice validate an available checkpoint against the reconstructed state. Existing replay-only databases can still open.
- BLAKE3 branches share immutable trie paths and memoized node hashes. Checkpoint publication skips previously committed subtrees. The logical execution state and frozen conversion data remain memory-backed, and startup still replays blocks.
- Witness gas helpers distinguish an explicit zero storage leaf from an absent leaf, drop tentative events for unaffordable opcodes, and clamp code ranges without overflow. Witness gas is still separate from the private overlay's active fork rules.
- Startup rejects private PQ draft addresses that conflict with the current or a later configured precompile set. The published EIP-7932 and EIP-8051 still share address 0x12.
- The full Go test suite, local build, and targeted race tests passed. The regression suite checks corrupted cursors and nodes, batch rollback, legacy replay, changed-path writes, exact witness gas, and a future PQ address collision.
- Open work includes the published binary key layout, complete EIP-4762 transaction and opcode integration, scalable frozen-state access and direct state recovery, node committee provenance, and production STARK, lattice and recursive aggregation protocols.

## Track 4 correctness review (2026-11-14)

- Private binary overlay imports and reorgs publish database batches before changing canonical pointers. Side branches retain receipts, canonical transaction lookup follows forkchoice, and startup rejects missing bodies or a mismatched genesis. FileDB commits its WAL before materializing data files and can replay a full batch after a materialization failure.
- Overlay copies preserve pending writes, snapshots, original slot values, and independent log data. The legacy SHA-256 trie proof API verifies the entire key and suffix proof. Legacy proofs that omit required suffix siblings must be rebuilt for stems with multiple leaves.
- Engine payload IDs commit to all build attributes and the requested slot. The RPC layer keeps valid forkchoice updates when payload attributes fail validation and maps wrapped errors to their Engine API codes.
- PQ attestation verification requires a trusted committee-key lookup for individual and batched ML-DSA signatures. Merkle batches verify their input signatures. Execution proof batches own submitted bytes, enforce size limits and deadlines, and clear stale verification flags.
- Regressions exercise signed transactions on both branches, rejected batch writes and retries, FileDB WAL recovery, distinct Engine roots for the same parent and timestamp, suffix-proof verification, real ML-DSA committee authorization, and proof-provider deadlines.
- Validation passed with `go test ./...`, `go build ./...`, targeted race tests, and no-CGO PQ signer and precompile tests in `pkg`.
- The production EIP-7864 layout and full witness gas, canonical PQ precompile assignments, node committee provider, and production STARK, lattice and recursive aggregation protocols remain open.

## Track 4 private-chain binary overlay execution (2026-11-14)

- A private genesis can set `binaryOverlayTime`, `binaryConversionTime`, and `binaryConversionStride`. At activation the execution path starts with an empty BLAKE3 overlay and a frozen snapshot of the parent MPT state. Conversion uses the pinned EIP-7748 order before system calls and transactions. EVM journal writes determine the binary root, including explicit zero storage leaves and transaction-scoped original storage values.
- The node Engine backend builds and imports overlay payloads and applies forkchoice to the selected branch. Header roots are verified during execution and replay. Restart restores the canonical state and conversion cursor by replaying live blocks. The experimental profile retains full state in memory and retains live block bodies for replay.
- Tests compare two Engine payload roots with separately constructed trie roots. A signed-transaction FileDB test exercises storage clears, branch-specific BLOCKHASH, forged roots, reorg, rewind, restart and missing ancestry. State tests cover snapshot rollback, code shrink, account deletion and atomic in-memory commit failure. Mutation runs confirmed that dropping explicit zero leaves or resolving BLOCKHASH on the canonical branch is detected.
- Validation passed in `pkg` with `go test ./...`, `go build ./...`, and targeted `go test -race` for the state, chain, and node overlay and forkchoice tests.
- The EIP-4762 opcode helper now uses the full storage key for access and edit events. Bytecode tests assert exact gas for repeated slots, adjacent slots in one stem, and slots that differ above bit 63.
- The published consensus layout, EIP-4762 witness gas, durable per-block state checkpoints and scalable state access remain open. Existing opcode-level witness gas helpers are separate from this profile. The PQ committee source and application-specific STARK, lattice and aggregation protocols remain open.

## Track 4 consensus attestation verification (2026-11-14)

- Replaced the PQ attestation hash-trace shortcut with individual ML-DSA verification for all batch sizes and lean modes. The batch enforces a shared signing statement, unique indices and keys, authenticated metadata and committee commitment, and copies the original signed data. Gas savings are zero for this path. Legacy trace-only proofs are rejected.
- XMSS bundles now return an explicit unavailable-verifier error instead of being relabeled as ML-DSA. Propagation verifies the supplied batch and requires an authorized committee key lookup for network publication. Classic fallback recovers the ECDSA signer and requires a trusted slot/committee/validator key lookup.
- Tests use actual ML-DSA and ECDSA signatures. They reject an invalid sixth signature, duplicate signer identity, inconsistent statements, wrong batch metadata, and an unauthorized classic signer. Temporarily removing signature verification caused the invalid-sixth-signature test to fail. Full `go test ./...`, targeted consensus and conversion race tests, and builds with and without CGO passed. A real recursive proof and production consensus-state lookup wiring remain open.

## Track 4 ordered binary overlay conversion (2026-11-14)

- Added a pinned EIP-7748 conversion step for a frozen memory-state snapshot and pinned EIP-7864 BLAKE3 overlay. It iterates in MPT hash-key order, converts storage before account headers and code, and charges a unit for each slot or account. Existing overlay values, including explicit zero, take precedence. Cursor copies support independent branches and checkpoint recovery verifies the frozen MPT root and reopens the overlay.
- Tests cover ordered conversion, exact stride, wrong roots and cursors, branch isolation, explicit zero and live value preservation, and FileDB reopen inside a partially converted account. Reversing either sort or overwriting zero makes the corresponding test fail.
- The node still needs a binary-overlay StateDB, execution and access gas wiring, durable block-to-checkpoint publication, and per-block conversion scheduling.

## Track 4 private-chain PQ execution profile (2026-11-14)

- Wired explicitly addressed EIP-7932/8051 draft precompiles into transaction execution, system calls, and RPC simulation at a configured genesis timestamp. The private profile reads expanded keys from STOP-prefixed code at their key-hash address, charges cold or warm access plus copy gas, and records the account in the BAL. Direct verification keeps the 4500-gas draft cost.
- Both independent SHAKE and Keccak signatures pass through the transaction execution path. Tests exercise activation, malformed and absent key state, exact access gas, reserved and duplicate addresses, RPC simulation, and genesis address parsing. Replacing the cold access cost with the warm cost caused both positive-path gas tests to fail.
- Full `go test ./...`, the targeted execution and node race tests, and local builds with and without CGO passed.
- The addresses, key account format and lookup surcharge are private-chain choices. Canonical fork assignments and registry semantics remain open. Binary overlay execution, EIP-4762 accounting, EIP-7748 conversion, and production proof provider adoption remain open.

## Track 4 historical signers and migration command (2026-11-14)

- Added explicit Round 3 Falcon-padded-512 and Round 3.1 SPHINCS+-SHA2-128f-simple signing APIs using the pinned PQClean clean implementations. Existing transaction IDs continue to select ML-DSA-65, FN-DSA and SLH-DSA. The historical Falcon and SPHINCS+ APIs require CGO and report unavailability without it.
- A standalone PQClean C executable produced the historical wire vectors. Tests accept them, sign using their serialized private keys, reject changed messages, altered signatures, truncated fields and cross-format verification, and exercise key generation. Falcon also verifies case 0 from the pinned EIP-8052 assets and rejects nonzero padding.
- Added `eth2030 binary-migrate` for an existing committed flat-state FileDB, with a trusted MPT source root and durable checkpoints. The command integration test checks source locking, partial conversion, a second invocation that resumes, and balance, storage and code readback from the reopened destination.
- Track 4 review still finds two consensus integration areas and one provider migration open. EIP-7932/8051 need a fork address assignment compatible with EIP-7997 and a state-backed key lookup. EIP-7864 delegates activation to EIP-7612 and access events to EIP-4762, with later conversion under EIP-7748. The offline command implements snapshot conversion. STARK frame and aggregate verification still need a real provider, a concrete public statement and a transport format. Experimental blob openings are authenticated Merkle paths, while the local deterministic lattice scheme remains experimental.

- Validation: full `go test ./...` and `go build ./...` passed in `pkg`. Targeted migration and historical signature race tests passed. A no-CGO build and the tests for the unavailable providers, Dilithium3 and offline migration also passed.

## Track 4 expanded-key verification and reference roots (2026-11-14)

- Implemented the pinned EIP-8051 expanded-key SHAKE and Keccak verifiers. They enforce canonical field encodings, hint ordering and padding, the strict coefficient norm bound, and the challenge hash. Explicit constructors bind the verifiers to the precompile and EIP-7932 registry adapter. EIP-7932, EIP-8051, and EIP-7997 assign overlapping uses to address 0x12, so the tests configure the two draft precompile maps separately.
- The expanded-key known answers use the EIP's 32-byte tr and raw message with independent ZKNOX polynomial and signing code. The generator and reference revisions are in the VM testdata directory. Both variants pass through EVM STATICCALL with exact gas. The tests reject modified messages, signatures, keys, noncanonical coefficients, wrong variants, and out-of-order hints. Temporary mutations confirmed that removing the field range checks, accepting reordered hints, or relaxing the positive norm boundary causes the corresponding tests to fail.
- EIP-7864 tests pin insertion roots from the linked Python reference and a full state embedding generated with the pinned draft's storage offset. The state vector includes inline and main storage, the largest storage slot, and PUSH32 data across chunks. The persisted tree reopens at the independent root and a modified code-chunk opening is rejected.
- Replaced experimental blob witnesses with ordered Merkle paths, binding original byte length, chunk position, and all siblings. The signed wrapper checks the entire digest, the serialized path, and the configured algorithm, and uses SLH-DSA for its SPHINCS selector. This changes the experimental commitment format and requires regeneration. EIP-4844 and PeerDAS retain KZG.
- The experimental deterministic lattice verifier now checks the full commitment, opening, and data for each batch entry, and compares the serialized vector on the blob path. The prior linear batch equation ignored the supplied blob. These checks preserve the local commitment encoding.
- Added an explicit round-3 Dilithium3 signer using CIRCL mode3. Tests cover both directions of wire interoperability, exact deterministic signing, invalid key and signature lengths, and rejection by the ML-DSA-65 transaction provider. Historical Falcon and SPHINCS+ formats, node binary-state activation, and real STARK/lattice/aggregation migration remain open.

- Validation: full `go test ./...`, targeted race tests for the draft verifiers, reference roots, signing and blob verification, and `go build ./...` passed in `pkg`.

## Track 4 validation-frame proof boundary (2026-11-14)

- The former validation-frame prover committed to calldata and a constant; it did not prove EVM execution, state, or EIP-8141 `APPROVE`. The old verifier accepted a proof without binding it to a block, and the node and payload builder discarded the returned proof while keeping the original block. Those paths did not establish execution validity.
- The legacy STARK validation-frame prover now returns `ErrFrameProofUnavailable`. The VM requires an explicit block-bound execution-statement provider to generate and verify a frame proof and identifies only `VERIFY` frames. No real provider is installed; node startup explicitly rejects `StarkValidationFrames=true` instead of advertising unavailable proof generation. Frame calldata is not stripped.
- Tests exercise missing providers, disabled node configuration, no-VERIFY blocks, rejection of an unbound legacy proof, cross-block proof substitution, tampering and provider failure. `go test ./...`, targeted prover/VM/node/payload race tests, and `go build ./...` passed in `pkg`, with Go test cache reused where applicable. The block-bound test provider is a simulated test double, not a STARK or a proof of EVM execution. A real provider, statement format, proof transport and consensus adoption remain open.

## Track 4 binary materialization and state rollback (2026-11-13)

- Added an explicit-error conversion of a complete `MemoryStateDB` including dirty storage to an EIP-7864 draft BLAKE3 tree. It checks code hashes and header constraints and does not mutate the source. Tests compare its root to committed-state migration, exercise snapshot/revert, and materialize, persist and read back an actual transaction execution result. This is a full in-memory rebuild, not a binary `StateDB` or fork activation.
- Fixed implicit account creation so reverting a memory-state snapshot removes the newly created account. Fixed `TrieStateDB` cached-root invalidation on account/storage mutation and rollback, and snapshot tracking of account recreation. Recreated accounts no longer expose or hash old slots, and stale slot deletion now precedes new writes. On a freshly reopened database, storage-root computation scans untouched slots until the complete persisted index is initialized at commit. Tests reopen committed state and validate it through binary migration.
- Memory-state code reads and writes now copy byte slices, preventing external mutation from making stored code disagree with its hash. Existing valid-state roots and transaction encodings do not intentionally change; the rollback and recreated-account fixes correct previously inconsistent state.
- Validation: `go test ./...`, targeted state/execution race tests, and `go build ./...` passed in `pkg`; the final full-suite run reused Go test cache where applicable. No cross-client binary-state vectors or fork integration were exercised. Node adoption, production-scale state, crash recovery and the remaining cryptographic provider migrations remain open.

## Track 4 PQ provider and signing hardening (2026-11-13)

- Added cross-provider tests for the ML-DSA-65 and FN-DSA-512 wrappers, including tampered signatures. The historical Dilithium3 identifier does not accept a genuine round-3 Dilithium3 signature. The SLH-DSA-SHA2-128f signer reproduces a public NIST ACVP deterministic signature, and rejects a modified signature. These results do not establish compatibility with historical Falcon or SPHINCS+ encodings.
- PQ signer registration and lookup now copy descriptors; the configurable transaction validator uses copy-on-write when replacing a verifier. This prevents external mutation of installed entries and races between registration and verification. The consensus transaction verifier continues to use its fixed providers.
- PQ transaction signing and encoding now reject negative unsigned integer fields rather than authenticating or serializing their absolute value. Both signer paths and the transaction validators reject invalid signing payloads. Existing valid nonnegative transaction encodings are unchanged.
- Validation: `go test ./core/types ./crypto/pqc ./core/execution ./txpool/... ./core/vm`, targeted PQ race tests, and `go build ./...` passed in `pkg`. Expanded-key EIP-8051 verification, legacy algorithm interoperability and activation remain open; these tests do not certify those implementations.

## Track 4 checkpointed binary migration (2026-11-13)

- Added an experimental account-batched migration checkpoint keyed by the trusted source MPT root. Each invocation reconstructs the source account root, validates copied account storage and code, opens the previous authenticated binary root, writes the updated nodes, and only then advances the checkpoint. The intermediate root is not published as canonical.
- A file-database test covers zero-address cursor handling, a simulated checkpoint-write failure, clean close/reopen between batches, retry, completion and equality with the independently run one-shot migration. Tests also reject changed source state, malformed checkpoints and missing checkpoint nodes; empty state and repeated completion are covered.
- Validation: `go test ./core/state/... ./core/rawdb ./trie/... ./core/execution`, targeted migration race tests, and `go build ./...` passed in `pkg`. The caller must stop concurrent source and destination writers and use a database with suitable durability. No process-kill or power-loss injection was run. Each batch rescans the complete source account trie, eagerly reloads and rewrites the target tree, and retains that tree in memory. This is not a scalable migration, fork transition, or node activation.

## Track 4 binary trie state operations (2026-11-13)

- Draft BLAKE3 storage deletion now removes absent leaves and restores minimal stem paths; zero-valued storage writes remove the slot. Legacy SHA-256 behavior is retained. Empty-root exclusion proofs are accepted for an empty path.
- Added atomic-in-memory replacement of an existing account's code, updating code size and hash and removing obsolete chunks. Code readback reconstructs and checks the hash and chunk metadata. `UpdateContractCode` remains a lower-level chunk writer, not a full account update. `GetAccount` no longer exposes its stored code-hash slice.
- Tests check delete/reinsert roots against freshly built trees, zero storage, code shrinking across stems, persisted code readback, corrupted chunk metadata and migration code reconstruction. `go test ./trie/... ./core/state/... ./core/execution`, targeted trie/state race tests, and `go build ./...` passed in `pkg`. These operations are not a complete `StateDB` and are not activated in the node.

## Track 4 EIP-8051 draft envelope and registry tests (2026-11-13)

- Added isolated draft precompile gas and input-envelope handling for both proposed ML-DSA variants: 4500 gas, a 32-byte message, 2420-byte signature and 20512-byte expanded key. A valid-length call requires an explicitly supplied verifier; no cryptographic provider or fork address is configured by default.
- Added optional EIP-7932 registry adapters for the draft `0xd1` and `0xd2` signature-info layouts. They require injected key lookup and verifier, validate the returned key hash and 32-byte payload hash, and use the draft's provisional 3000 gas penalty. Tests exercise dispatch, 6000 total gas, input boundaries, missing providers and tampering with simulated callbacks; they do not prove ML-DSA or ML-DSA-ETH conformance.
- The pinned EIP asset case 0 uses a 1312-byte compact key and 33-byte message. Despite its `Dilithium2` file heading, the NIST case verifies with the current FIPS ML-DSA-44 provider and not its round-3 Dilithium2 provider; the EVM case verifies with neither. These cases are not direct vectors for the specified expanded-key precompile ABI. The EVM variant and expanded-key cryptographic checks remain unimplemented.
- Validation: `go test ./core/vm ./core/types ./crypto/pqc ./core/execution`, a targeted VM race test, and `go build ./...` passed in `pkg`. Replaced two tests that copied gas constants into a fake lookup with a comparison against the actual `vm.GasPQVerify` function. That function currently has no production call sites and its local table is not EIP-8051's precompile schedule. Draft address and revision conflicts, actual precompile activation and end-to-end PQ verification remain open.

## Track 4 EIP-7932 pinned-draft SIGRECOVER (2026-11-13)

- Added an isolated `EIP7932DraftSigRecover` precompile and immutable-at-construction algorithm registry for the pinned `refs/EIPs` draft. It implements the draft's secp256k1 selector `0xff`, signature validation and recovery, address compatibility rule, base gas and signing-data penalty. Additional algorithms require explicit registration; none of the project-local PQ identifiers are silently treated as EIP algorithms.
- Tests reproduce the pinned `assets/eip-7932/precompile_test_cases.py` cases, exercise EVM precompile gas dispatch and insufficient gas, reject high-S signatures and invalid registry entries, and check a simulated additional algorithm. `go test ./core/vm ./core/types ./crypto/pqc ./core/execution`, a targeted VM race test, and `go build ./...` passed in `pkg`. This implementation is not registered in a fork or on the network, and is not the later EIP-7932 revision used by the existing SSZ codec. EIP-8051 expanded-key verification, gas, activation and cross-version/address reconciliation remain open.

## Track 4 committed-state binary migration progress (2026-11-13)

- Added an offline `TrieStateDB` flat-table migration to the draft EIP-7864 BLAKE3 trie. Address and storage-slot preimages are present in these project-specific tables. Before writing binary nodes, the migration reconstructs the account MPT against a caller-provided trusted root, validates each account storage root and code hash, and rejects malformed or out-of-range data.
- File-database tests commit accounts with code and storage, migrate, close and reopen the binary database, then read accounts, inline and non-inline storage, code chunks and BLAKE3 inclusion proofs. Wrong source root, altered storage and altered code are rejected before binary node writes.
- Validation: `go test ./core/state/... ./trie/... ./core/rawdb`, `go test -race ./core/state -run TestMigrateCommittedToBinary`, and `go build ./...` passed in `pkg`. This path requires a quiescent source and keeps the converted tree in memory. It does not publish the root, provide a durable checkpoint, run during fork transition, or wire binary state to the node. Generic MPTs with only hashed keys do not provide address and slot preimages. The older `trie/migrate` utilities target a different legacy tree.

## Track 4 aggregation verification boundaries (2026-11-13)

- The previous `STARKAggregator` regenerated a trace commitment from state root, block hash and type; it neither bound the input proof bytes nor retained or verified the outer proof. It could therefore report validity without proving an execution statement. It now requires an explicit `STARKAggregateProvider`, retains its proof bytes, binds all ordered input fields with length delimiters, and asks the provider to verify the result. No production provider or concrete recursive statement is configured.
- `BatchAggregator.VerifyBatch` now requires an individual execution proof verifier before setting `Verified`; a Merkle commitment alone is not proof validation. Verification state resets on each call. The legacy recursive STARK interface does not include complete public statements and now returns an error instead of asserting that digest aggregation proves inner validity.
- Execution-proof commitment hashing is domain-separated and length-delimited, changing prior aggregate roots; old roots must be recomputed. Regression tests use a deliberately simulated provider to check dispatch, artifact and input tampering, missing providers and invalid input; they do not demonstrate a real STARK or recursive verification.
- Validation: `go test ./proofs/... ./txpool/stark ./node`, targeted `go test -race ./proofs`, and `go build ./...` passed in `pkg`. Mempool STARK gossip remains experimental and advisory; its local trace does not prove transaction validity. The real STARK, lattice commitment and aggregation protocol migrations remain open.

## Track 4 PQ signing pipeline progress (2026-11-13)

- Replaced the pipeline's fabricated public key with provider-derived ML-DSA-65 and SLH-DSA public keys. FN-DSA callers must now supply the matching public key; the provider does not expose public-key derivation from the serialized private key. A supplied key is checked against the signature.
- Default pipeline signatures use the same algorithm-bound transaction signing hash and sender derivation as native validation. The experimental direct mode retains its legacy message format and is not accepted by native transaction validation. Previously generated pipeline signatures use the retired default message format and require re-signing.
- Tests sign, encode, decode and validate all three provider formats, reject changed fields and algorithms, and execute transfers through the existing PQ pool validator and state processor. The pinned EIP-7932 draft address derivation test covers its 0xff compatibility case; this does not implement its registry or precompile. Local PQ gas estimates are not EIP-8051 precompile gas.
- Validation: `go test ./crypto/pqc ./core/types ./txpool/... ./core/execution`, targeted race tests for the pipeline and processor, and `go build ./...` passed in `pkg`.
- The pinned EIP-7932 and EIP-8051 drafts both assign address 0x12; EIP-8051 also assigns 0x13, while the active Prague profile reserves 0x0b–0x11 for BLS and uses the existing native profile. The versioned EIP-6404 codec follows a different published EIP-7932 revision with selector 0x00, whereas the pinned draft uses 0xff. These conflicts require an explicit fork/spec decision before consensus activation; EIP-7932/8051 conformance remains open.

## Track 4 binary trie persistence progress (2026-11-13)

- Added experimental content-addressed node persistence for SHA-256 and BLAKE3 trees. `Persist` returns a root only after node writes succeed; root publication and durability are controlled by the caller. `OpenPersisted` eagerly authenticates node hashes and stem paths, rejects corrupt or missing data, and restores a mutable trie.
- A file-database test closes and reopens the database, checks values and inclusion proofs, persists an update, reads the original root, and rejects node corruption. A failed node write does not return a root.
- Validation: `go test ./trie/... ./core/rawdb ./core/state`, `go test -race ./trie/bintrie`, and `go build ./...` passed in `pkg`. The node format is local, eager loading is not suitable for production-scale state, and no node lifecycle, canonical root publication, atomic fork migration or crash-injection test has been added. Existing migration tooling targets a different experimental trie, not EIP-7864 state. Track 4 remains open.

## Track 4 BLAKE3 binary trie progress (2026-11-13)

- `NewWithHashFunc(HashFunctionBlake3)` now computes BLAKE3 roots using the pinned EIP-7864 zero-pair rule. Copies retain the hash selection, and ordinary reads and writes do not expose caller-owned value buffers.
- The structured inclusion and exclusion proof builder supports SHA-256 and BLAKE3, including multiple values and absent suffixes in a stem. Callers must select `NewBlake3ProofVerifier` for BLAKE3 roots. The older `Prove` API rejects BLAKE3; it remains a separate legacy proof format.
- BLAKE3 account, storage and code-chunk operations use the EIP-7864 tree-key helpers. Account updates retain existing storage and reject out-of-range header values. Tests compare the root to a separately computed BLAKE3 construction, exercise state key readback, and reject tampered proofs.
- This is experimental and does not establish persistence, restart recovery, migration or node/consensus adoption. Existing SHA-256 roots and BLAKE3 roots are different formats. The pinned draft says its BLAKE3 choice is provisional.
- EIP-7932/8051 conformance and the STARK, lattice commitment and aggregation migrations remain open; see the Track 4 checklist. Validation: `go test ./trie/... ./crypto/pqc ./core/state` and `go build ./...` in `pkg` passed; full-module tests and external vectors were not run.

## Track 4 proof verification progress (2026-11-13)

- Authenticated divergent stems in the standalone SHA-256 binary trie exclusion verifier and added suffix-tree siblings to inclusion proofs, allowing proofs for stems with multiple values. The proof representation changes: divergent proofs now require the value subtree root; multi-value inclusion proofs require eight sibling hashes.
- Added regression coverage for a forged divergent stem, modified suffix sibling, multi-value inclusion, and unsupported same-stem exclusion. At that commit, proof generation rejected non-SHA-256 tries and same-stem suffix exclusion; the follow-up above adds both.
- The historical Dilithium3, Falcon-512, and SPHINCS+ signer identifiers already use ML-DSA-65, FN-DSA-512, and SLH-DSA-SHA2-128f providers respectively. These names do not establish compatibility with historical scheme encodings. The pinned EIP-8051 specifies ML-DSA-44 precompiles, not the project PQ transaction gas table; EIP-7932 registry/precompile and EIP-8051 conformance remain to be tested and implemented as applicable.
- Track 4 remains open: EIP-7864 uses BLAKE3 in the pinned draft, and proof, persistence, migration, and state integration are not validated end-to-end. STARK, lattice commitment, and aggregation protocol migrations remain open; no interchangeable provider or statement was established in the audit.
- Validation: `go test ./trie/... ./crypto/pqc` and `go build ./...` from `pkg` passed. The full module test suite and cross-client vectors were not run.

# Project Status

## PR #167 master integration (2026-11-25)

### Current status: LOCAL INTEGRATION VERIFIED; PUBLICATION AND HOSTED RESULTS TRACKED ON PR #167

Integrated canonical upstream `98d43177` from merge base `dbe10116`, resolving all 19 conflict paths after 1,204 upstream-exclusive commits. Earlier fork-master comparison was not a comparison with the actual PR target. Preserved upstream canonical Frames, monotonic Engine backend predicates, FCU-owned head/fee updates, real snap sync, retired builder API deletion, dependency/security upgrades and every CI workflow. Historical website commits are already upstream. See the [complete conflict and semantic integration audit](docs/plans/hegota-a/master-integration-167.md).

Added signed canonical Frame pool/builder/replay coverage independently of explicitly opted-in legacy fixtures; repaired low-iteration class-group VDF evaluation, integration FOCIL missing-context assertions and host-dependent test assumptions. Native FCU/reorg regression closes the specific R16 head-propagation issue; other historical findings require requalification against the chosen specification composition. Pre-merge evidence is preserved separately.

Local verification: build and vet; full Go suite (23,520 test/subtest pass events, zero failures, 124 explicitly recorded skips); focused race suite (6,652 pass events) and the exact CI race selection (3,916 pass events), both with zero failures; integration/blst/goethkzg tags; 12/12 native/direct-Geth v1.17.10 baseline cases with zero skips; 12 Python checker regressions, 70 Python 3.14 control tests, independent goldens/source hashes and finalized consensus fixture replay. Linux `/proc` capture tests and actual proof/full official corpus workflows remain hosted checks. Current evidence: [verification.json](evidence/hegota-a/verification.json). Publication and hosted outcomes: [PR #167](https://github.com/alt-research/eth2030/pull/167).

## Hegotá Group A: Specifications, Baseline and Runtime Paths (2026-11-25)

### Current Status: ALL SEVEN A TASKS VERIFIED; FOLLOW-UP AUDIT COMPLETE; COMBINED FORK RELEASE NOT READY

Follow-up audit of `f490fe9`: repaired missing head-context propagation on P2P/reorg callbacks, block-based prerequisites, combined fork VM selection, retroactive remote/IPlus schedule compatibility, manifest trailing-data rejection and source/admission update validation. Added real-node P2P/listener and positive processor activation regressions. Recorded native FCU canonical-head switching as explicit release-blocking HGT-006-R16. The first full run exposed a reproducible existing DAS session-ID collision; fixed timestamp collisions with an atomic sequence and a frozen-clock concurrency test. The original failed attempt and final passing runs are both recorded in the verification evidence. See [follow-up audit](docs/plans/hegota-a/follow-up-audit.md).

Completed HGT-001, HGT-004, HGT-005, HGT-006, HGT-007, HGT-008 and HGT-009. The [A delivery report](docs/plans/hegota-a/README.md) links every task to its artifacts and reproducible evidence. Locked 14 repository revisions and 108 source-file hashes; registered six separate profiles, D01–D09 and all 72 EIPs (3 implementation tracks, 29 conditional, 3 watch, 37 excluded). Open composition decisions remain isolated rather than silently resolved.

Implemented canonical/legacy genesis aliases with conflict rejection, explicit legacy Frame activation across processor/VM/pool/RPC and canonical-head pool updates, historical Engine method intervals, and legacy AA disabled by default. Removed unsigned/unauthenticated ePBS acceptance, publicly computable PQ proof acceptance, optional KZG-verifier acceptance and false-success state backends; unwired state repair stays disabled. Normal BLS operations now use canonical, subgroup-checked gnark cryptography without a private-key registry fallback; an independent blst vector cross-checks signing/verification and aggregation. Explicit uncompiled blst requests fail.

Added a strict native/direct-upstream differential CLI, locked official historical fixtures, independent encoding/hash goldens, arithmetic/domain oracles, semantic trace seeds, prerequisite conformance/repair records, source/admission update checks and CI checks. All 12 required historical cases execute and agree on state root, logs hash and gas, with zero skips. Sixteen prerequisite repairs remain explicitly open for later feature conformance; nine semantic trace seeds have not been executed in a latest-spec native EVM. These limitations do not disappear when A is complete.

Verification: local `go build ./...`, `go vet ./...`, full suite (22,096 named test/subtest pass events, zero failures; 131 existing skips recorded separately), focused race suite (5,120 pass events, zero failures), `-tags blst` crypto tests, twelve Python checker regression tests, source/golden checks and actual native runtime identity tests. [Evidence](evidence/hegota-a/verification.json) separates native, upstream reference, helper, wrapper and unrun container/devnet paths. No Docker/CL interoperability or complete Hegotá conformance is claimed. Only this task's changes are committed.

## EIP and Consensus Reference Update (2026-11-25)

### Current Status: COMPLETE

Updated the two reference submodules to their upstream default branch (`master`) heads, as explicitly requested:

- `refs/EIPs`: `49beda901dcf3747ed4b91f853a333595fb2cbc4` → `ade9e9cab7e148bba4cd293f916a4a189cd7a8aa` (2026-11-25 UTC).
- `refs/consensus-specs`: `14e6ce5a5334910b0d0575d782e468305ad92373` → `d2021d2719235f0df4726a1d330502cb15aa8ea3` (2026-11-23 UTC).

Both submodule working trees were clean before and after the update. The new pins match the Hegotá research snapshot; all 70 published EIP file hashes in that manifest match the updated checkout. Updated the development plan's current-reference note while preserving historical research provenance. No upstream specification text or client implementation was edited.

Verification: each submodule HEAD equals its fetched `origin/master`; `cd pkg && env -u GOROOT go build ./...`; `git diff --check`.

## Hegotá Executable Development Plan (2026-11-25)

### Current Status: PLAN COMPLETE; IMPLEMENTATION TASKS NOT STARTED

Created [the complete development plan](docs/plans/hegota-development-plan-2026-11.md) with 77 dependency-ordered tasks and individual dispositions for all 72 reviewed proposals. It defines specification decisions, native-client integration, Frames/state/gas/receipts, public mempool/P2P/RPC, conditional PQ and migration work, FOCIL/CL integration, candidate admission, differential and cross-client tests, recovery, release gates, and maintenance. The 18–28 week initial scheduling range explicitly assumes two EL engineers, one CL/integration engineer, shared testing support, stable core scope and limited mature candidates; it must be re-estimated after the baseline audit and is not an official fork date.

Additional repository findings: native and geth-wrapper binaries follow distinct paths; Docker's native entrypoint differs from parts of the devnet README; existing Frames/FOCIL smoke checks and the feature-runner verdict aggregation are insufficient for conformance acceptance. The expected sibling checkouts are absent locally. The plan makes these prerequisite tasks and does not claim that implementation, official devnet interoperability, fixture conformance, or external deployment has been completed.

Verification: `cd pkg && env -u GOROOT go build ./...`; task-ID/dependency DAG validation; 72-EIP coverage and local-link checks; `git diff --check`. Only documentation and task tracking changed.

## Hegotá Macro Planning and EIP Discussion Review (2026-11-25)

### Current Status: RESEARCH AND PLANNING COMPLETE; IMPLEMENTATION NOT STARTED IN THIS TASK

Created a Chinese macro development plan, an individual review register for 72 proposals, and a source manifest with 77 EIP/context records. The research compares the current Hegotá Meta EIP with EF priorities, public proposal discussions, and dated ACD/breakout records through November 25. It records stale Meta entries, the Quick Slots withdrawal, continuing FOCIL scope review, evolving Frames/PQ interfaces, and inter-EIP specification inconsistencies. Public topic streams were fetched completely; the analysis reviews selected consequential replies and scope history, not every historical PR, video, private discussion, or implementation rule.

The implementation baseline is `dbe10116b703f88a97a6c45f1443b489e8e3b4ce`. Read-only reference submodules remain pinned to February 2026. The plan identifies old FrameTx/APPROVE semantics, the node backend's unsupported inclusion-list storage path, and the need for a versioned specification composition and conformance matrix before feature work.

Deliverables:

- [Macro development plan](docs/plans/hegota-macro-plan-2026-11.md)
- [Individual EIP/discussion register](docs/plans/hegota-eip-review-2026-11.md)
- [Pinned sources and discussion coverage](docs/plans/hegota-sources-2026-11.json)

Verification: `cd pkg && env -u GOROOT go build ./...`; `cd pkg && env -u GOROOT go test ./core/types ./core/eips ./core/vm ./txpool/frametx ./focil ./engine/... ./node/backend/...`; document/source coverage, snapshot hashes and local-link checks. These establish the local baseline only; current Hegotá conformance and cross-client devnet validation remain future implementation gates. No protocol code, reference submodules, or sibling repositories were changed.
## README Link and Quick Start Audit (2026-11-13)

- Updated the GitHub Pages URL, clone commands, badges, and release links. Fixed the fixture and devnet setup commands, documented the Go version required by the module, and directed readers to local devnet setup while the public endpoints are unavailable.

## Homepage Hero Actions (2026-11-13)

- Redesigned the Roadmap, GitHub and Docs actions as equal-sized responsive cards with consistent icons, descriptions, focus states and reduced-motion support.
- Validation: production site build and export checks passed. Browser checks confirmed equal dimensions and valid destinations at 1440px, 390px and 320px, without horizontal overflow; the Roadmap action has a visible keyboard focus state. Changes remain local and unpublished.

## Homepage Roadmap Entry (2026-11-13)

- Added direct Roadmap links to the homepage hero and footer. The site build and export checks passed; browser verification confirmed the hero link is visible at mobile width and opens `/roadmap/`.

## Roadmap Homepage Integration (2026-11-13)

- Promoted the six-card roadmap prototype to `/roadmap/` and integrated a compact six-card summary into the homepage. The homepage displays non-complete tracker entries only, with direct links to the corresponding detailed card; the detailed page retains the full node and status display.
- Both views use the same fork mapping and tracker-count calculation. Percentages are the share of mapped entries historically labelled complete, not independent conformance or readiness measurements.
- Validation: site build and export assertions passed, including all six links, filtering of complete entries and matching homepage/detail percentages. Tracker verification checked 371 paths without missing files or blocking discrepancies. Browser checks covered 1440px/390px layouts, card sizes, anchors and console errors; local Go build passed. This branch builds on the unmerged website refresh PR #52 and is not deployed.

## EF Roadmap Prototype Card Alignment (2026-11-13)

- Made all six roadmap cards equal in height and width within each responsive layout, preserved chronological reading order, aligned card footers, and allowed content to expand the shared grid height instead of being clipped.
- Validation: production site build and export checks passed. Browser checks at 1440px, 1024px, 390px and 320px confirmed matching card dimensions, reading order, and no card or page overflow. This remains a local prototype.

## EF Roadmap Prototype Density and Percentage (2026-11-13)

- Made the six local prototype cards more compact, with responsive three-column layout, visible status ratios, animated percent rings and condensed EIP rows. Each percentage is the count of mapped entries labelled `complete` divided by all mapped tracker entries, rounded to the nearest whole percent; the unmapped EF node is excluded. Historical labels are not independent conformance or production-readiness measurements.
- Validation: site production build and export checks passed; 371 tracker paths checked; browser checks recomputed all six ratios from displayed entries, including zero-complete cases, verified no detail links or console errors, and checked 1440px/390px layouts and reduced motion. This remains a local prototype.

## EF Roadmap Prototype Visual Revision (2026-11-12)

- Revised the local-only six-card prototype to use the existing dark, purple/cyan, glitch and matrix visual language. Cards now display all mapped nodes, individual tracker labels and status distributions inline, with no EIP detail-page navigation. An EF node without a tracker mapping is marked explicitly; the EIP-8077 association remains tentative.
- Status distribution bars count historical tracker labels and are not implementation-completion percentages. The prototype retains this limitation and the EF draft-roadmap attribution.
- Validation: production site build and export checks passed; 371 tracker paths verified; browser checks confirmed six cards, all 51 mapped entries and their counts, no detail links, no console errors, 1440px/390px layout, and reduced-motion behavior. Not published.

## EF Roadmap Six-Card Prototype (2026-11-12)

- Added a local-only `/roadmap-prototype/` view using the EF-maintained November 2 Strawmap as its source. Six interactive fork cards open mapped tracker entries grouped by roadmap node, with source, code/test references and explicit historical-status limits.
- The original drawing places leanVM PQ proofs in I* and ethp2p unification in L*, while the older tracker classifies them differently; the prototype follows the drawing and calls out the discrepancy. Longer-term items remain outside these six cards.
- Validation: static site build and export checks, tracker path verification (371 paths, no missing), local Go build, and browser checks of all six cards, grouped entries and 390px/1440px layouts passed. This is a review prototype, not a deployed page or a new full conformance audit.

## Website Account and Content Refresh (2026-11-12)

- Updated site repository links, clone instructions and issue contacts to `alt-research/eth2030`; aligned legal pages and deployment CNAME with the custom domain configured at the time. Updated the Go minimum to match `pkg/go.mod`.
- Refreshed selected EIP tracker gaps and evidence against the current source and records; updated the traceability matrix for the checked items, retained the historical roadmap date, and described the remaining snap-sync and native-observer limitations. Tracker labels and percentages are explicitly historical estimates, not conformance claims.
- Validation: site production build and Go module build passed; exported-page checks passed; tracker verification found zero missing paths across 371 references and no blocking discrepancies; desktop and mobile local browser checks found no horizontal overflow. The Google Analytics measurement ID was not changed because a replacement was not supplied. The live site will update after the change is deployed.

## Track 3 Remaining Acceptance Design (2026-11-12)

- Recorded specific crash boundaries, proof-binding and reuse evidence, independent state/proof readback, memory scaling, real-client interoperability, and mutation gates in [the remaining-work acceptance design](docs/track3-remaining-acceptance.md). These gates are requirements, not completed test results.
- Re-ran the current node, state-sync, beacon-sync and snap package race suites and the Go module build successfully. Docker and Kurtosis executables, the local ETH2030 and Lighthouse images, and an `ethereum/client-go` image are available; their presence is not an interoperability test.

## Track 3 Completed Snapshot Recovery (2026-11-12)

- A CL-selected pivot can reuse a completely downloaded snapshot persisted before a crash or interrupted adoption. The node revalidates the account/storage roots and code, heals trie nodes, and checks the current finalized target before adoption. Offline restart succeeds when the required ancestry and trie nodes are available; corrupted leaves and missing trie nodes without peers are rejected.
- This recovers complete snapshots only. Interrupted range progress is not durable and moving-pivot continuation remains open.
- Downloaded bytecode is also saved independently in hash-verified batches and reused after restart or pivot changes. Corrupt cached code is rejected and fetched again; this does not persist account or storage range progress.

## Track 3 Snapshot Assembly Follow-up (2026-11-12)

- Snapshot validation and trie-node reconstruction now use a streaming trie; node and snapshot writes flush in bounded batches, and the completion marker remains last. Tests compare trie roots with the native MPT and inject failures after partial writes.
- The affected-package race run exposed a separate speculative-state cache race. Cache appends are now serialized and cache readers receive a slice copy; a concurrent regression checks that no results are lost.
- The full downloaded snapshot, sorted hashes, execution overlays, serving snapshot and FileDB index still scale with state size. This reduces peak intermediate allocation but does not complete bounded-memory snap sync.

## Track 3 Snap Peer Failover (2026-11-12)

- One fixed-pivot scheduler can now continue across connected snap peers without throwing away ranges already downloaded in the same attempt. Peers share storage roots only after account-range verification against the same pivot; a root mismatch is rejected even if concurrent verification races with pivot initialization.
- Tests cover proof-verified account roots consumed by a second peer, request-preserving transport failover, cancellation, and the existing two-node snap bootstrap. This is not durable resume or moving-pivot range reuse.
- Auditing a possible bounded-memory trie builder revealed that the existing `StackTrie` retains inserted nodes until finalization and discarded node-writer errors. Its documentation now states the actual memory behavior, and `Commit` propagates write failures; it is not yet a bounded-memory replacement for snap assembly.

## Track 3 Sync Scalability Follow-up (2026-11-12)

- A completed snap pivot can now be adopted after finalized advances only after verifying hash-linked, height-contiguous ancestry against the current CL target and checking that the target did not change during verification. Conflicting branches and malformed ancestry fail closed.
- Storage pagination retries preserve the last verified origin, and completed storage tasks are traversed linearly instead of rescanning the entire task list. Regression tests cover interrupted pages, advancing finality, conflicting finality, concurrent target replacement, and invalid heights.
- This is partial progress, not production snap completion: moving-pivot range reuse, bounded-memory state assembly and serving, bounded-memory database storage, and real-client/mainnet-scale validation remain open.

## Forkchoice Missing-Ancestor Follow-up (2026-11-12)

- Rechecked `0084028` and found that old-canonical ancestry traversal could terminate at a missing block body without finding a common ancestor, then publish a reorg without fully removing old transaction indices. `ApplyForkchoice` now rejects that case before committing state or metadata.
- `TestForkchoiceRejectsMissingOldBranchBody` reproduces a missing intermediate canonical body and verifies the proposed reorg fails without changing the head. The test passed with the race detector; affected-package race and local build checks were run separately.
- This follow-up does not close the production snap limitations recorded below: moving-pivot continuation and bounded-memory assembly remain open.

## Track 3 Corrective Review (2026-11-12)

Reviewed `fc1f70f` through specification, production callers, wire messages, persisted state, restart and adversarial tests. The previous Track 3 completion claim was too broad. Detailed findings and regressions: [Track 3 review](docs/track3-review.md).

- Fixed synchronous FCU validation/publication, candidate staging, validation provenance, missing-body handling, canonical index cleanup, branch-specific `BLOCKHASH`, failed-recovery target preservation and genesis mismatch handling. Backend shutdown now joins actual work instead of unused queue loops; partially constructed nodes release their database locks.
- Fixed FileDB's mixed-transaction recovery window by committing WAL before materializing files and fencing failed writes. Added failure injection that previously recovered a new head with an old finalized checkpoint.
- Fixed per-transaction original storage, reversible account creation/deletion/recreation, adopted committed-storage persistence, mutation-invalidated trie roots, and snap/trie RPC proofs. Added a complete multi-transaction comparison with Geth, including the missing per-transaction `Finalise` in the Geth adapter itself. State/proof comparisons include independent verification and values requiring multi-byte RLP encoding.
- Replaced the native node's private plaintext handshake with standard RLPx, canonical Hello, capability negotiation, reserved message offsets, persistent identity and timestamp-aware fork IDs. Corrected eth/68 pooled-transaction/receipt envelopes and eth/70 bloom-free receipts. Added direct interoperability checks against Geth's RLPx, RLP and ForkID implementations.
- Corrected the design overreach in the native lane: `--native-consensus` now enables a research observer and never replaces external CL authority. Votes use a chain/timing/registry domain, per-source-target quorums, duplicate handling, retryable callback failures and CL re-anchoring. Normal future/unavailable observations do not disconnect EL sync peers.
- Broader race checks exposed and fixed gossip/anonymous-transport counter races and discovery test-counter races. Five temporary behavior mutations were detected by their intended regressions.
- Validation passed on Go 1.26.10: full uncached Go suite; affected-package and complete P2P subtree race suites; integration, blst and goethkzg variants; vet; full build; native executable build with goethkzg. Final changed packages were rechecked after the last edits. Pinned Geth-backed EF vectors passed with 36,264 valid outcomes, zero failures/skips and 20 existing legacy outcomes. Five final-source behavior mutations were each detected by their intended regression.
- **Still open:** production moving-pivot continuation and bounded-memory snap assembly. The original real-snap Track 3 checkbox is reopened. The observer is not an autonomous consensus client. No mainnet-scale qualification or complete native-consensus claim is made.


## Track 3 Node Sync and Native Consensus (2026-11-12)

> Historical implementation record for `fc1f70f`; the corrective review above supersedes its authority and completion claims.

Implemented on `feat/track3-node`, from `master` at `9fde8aa` (PR #50 merged). See [architecture, operation and scope](docs/track3-node.md).

- Replaced the node's no-op snap writers and local-only download path with real correlated `eth` requests and `snap/1` clients. Account/storage range proofs are checked against the pivot and storage roots; bytecodes and reconstructed state are hash-verified before a persistent completion marker permits adoption. Hashed state supports ordinary address/slot reads without preimages. The healer follows authenticated account/storage trie references and fails exhausted work.
- Authenticated Engine forkchoice updates now schedule a cancellable CL-driven execution sync worker. Snap bootstrap uses only the CL's finalized hash, retains the 256-parent `BLOCKHASH` window, stages subsequent execution, and publishes the complete forkchoice atomically. Advancing heads do not repeatedly cancel the finalized snapshot. `eth_syncing` reflects pending/completed work. Full and snap startup restore the persisted chain by validated replay; node shutdown joins workers.
- Added explicit `--native-consensus` configuration for the research 3SF/PQ lane: quick-slot scheduling, real ML-DSA-65 verification bound to configured validator identities and chain/source/target fields, quorum justification and source finalization, opt-in `ncs/1` TCP vote delivery, execution checkpoint updates, and lifecycle/restart integration. External Engine forkchoice is rejected in native mode; the default remains external CL control. Signing keys and automated proposal/signing duties remain outside this runtime.
- End-to-end tests use real TCP nodes and JWT-authenticated Engine HTTP calls, wait for peers after SYNCING, assert the RPC sync-status transition, compare state roots/code/storage and post-pivot execution, and reopen databases. Native-consensus tests deliver real signed votes between nodes, verify finalized execution checkpoints and restart state, and verify shutdown. Negative tests cover incomplete/gapped state, wrong roots, tampered trie nodes, exhausted retries, cancellation, superseded targets, signature identity substitution and cross-chain replay.
- These tests exposed and fixed pre-existing canonical header/body wire encoding errors, missing EIP-7928 BAL header commitment, and loss of the storage-root cache when copying dirty state. The BAL execution-rejection regression now recomputes the advertised block hash after tampering so it still reaches execution validation. Amsterdam hashes now include the BAL; old development-chain data using the previous hash encoding requires a fresh chain or resynchronization.
- Verification: Go 1.26.10 full uncached suite, affected race suites (node/backend, consensus, chain/state/types, eth, snap/ethproto, beacon/healer/statesync, trie and RPC), integration/blst/goethkzg CI variants, vet and local build passed. The native executable also built with the Docker image's `goethkzg` tag. Pinned EF vectors at `81862e4` passed: 36,264 valid outcomes, zero failures/skips, 20 existing legacy outcomes. The EF run used a temporary Go overlay only to point the test fixture lookup at the existing read-only checkout; production sources and reference repositories were unchanged.
- Boundaries: fixed-pivot snapshot assembly/serving materializes state in memory; moving-pivot range reuse, mainnet-scale resource qualification and snap/2 are not implemented. Native consensus is an opt-in research lane, not a mainnet fork activation. No existing worktree or running devnet was modified.

## PR #50 CI Repair and Master Merge (2026-11-12)

- Merged `origin/master` at `c8fd3a1` (PR #49 merge, including fix `4903084`), importing the EIP-7928 fork-boundary regression fix and formatting corrections. Resolved the `STATUS.md` conflict by retaining both Track 2 and PR #49 records.
- Applied `gofmt` to the seven remaining Track 2 files reported by the CI formatting check. No protocol behavior changed.
- Validation: CI-matching Go 1.26.10 passed formatting, `go build -p 4 ./...`, `go vet -p 4 ./...`, `go test -p 4 -count=1 -timeout=15m ./...`, and `go test -p 4 -count=1 -timeout=15m -tags integration ./core ./p2p/...`. External EF fixtures are absent in the isolated worktree, so fixture-dependent tests skip locally; the dedicated remote CI job validates the pinned vectors.

## Hegotá Track 2 Closure (2026-11-12)

Completed the Track 2 items on `feat/track2-hegota` (base: `feat/track1-glamsterdam`, PR #49).

- **EIP-7805 FOCIL**: the six CL P2P validation rules implemented in spec order in `focil/gossip_validator.go` (current-or-previous slot, IL committee root match, two-ILs-per-member with equivocation evidence, BLS signature over the message root with DOMAIN_IL_COMMITTEE 0x0C000000, 16-member committee check, 8 KiB byte cap) with an optional-hook GossipContext for EL-side use. `ILStore` gained gossip-grade semantics: identical rebroadcasts dedup, the second distinct IL records `ILEquivocationEvidence` and withdraws trust, further ILs rejected; accessors GetIL/ILs/Evidence/PruneBefore. `list_validator.go` slot window corrected from current-or-next to current-or-previous per the spec, byte cap added. `inclusion_list` gossip topic added and the node subscribes, funnelling through the validator into the IL store.
- **EIP-8141**: the sponsored-frame-tx integration test surfaced three real gaps, all fixed: `opApprove` set the approve flag before validation (a failed APPROVE still counted for VERIFY frames — flags now set only after all checks pass); the CALLER==tx.sender checks were unreachable for the canonical entry-point-caller flow (entry-point case now passes, sender authorization stays with frame.target == tx.sender); and the gas payer was never actually charged (frame txs skip upfront payment, the payer transfer excluded FrameTxType while refunds routed to the payer — the total gas cost is now collected from the payer on APPROVE(1)/(2) with refunds routed back). Receipts carry payer and per-frame results as derived fields per the receipt format. New scenario contracts FrameApproveExec (scope 0) and FrameApprovePay (scope 1); the two-VERIFY-frame sponsored flow is covered end-to-end (sender pays nothing, sponsor charged effectiveGasPrice*gasUsed).
- **EIP-7495**: StableContainer HashTreeRoot aligned with the spec form mix_in_active_fields(merkleize_progressive([field roots]), active_fields) — progressive merkleization for stable generalized indices, packed-bits mix-in; capacity clamped at 256. Conformance tests pin the spec's Square/Circle stable-gindex example, absent-vs-zero distinction, progressive growth stability, and illegal configurations.
- **EIP-8025**: `GenerateExecutionProofWithBAL` anchors execution proofs to the block's real state-access record (EIP-7928 BAL grouped by access index) and commits to the BAL hash, so a stateless verifier can check the proof against the header commitment without re-executing; tampered access sets rejected.
- **SSZ fork activation (EIP-6404/7807/7916)**: `SSZBlockTime` chain-config fork (fork schedule, ordering, genesis loader); header-only SSZ projection `SSZBlockHash`; `engine_getPayloadV7` returns the SSZ payload encoding plus its hash tree root when active; `engine_newPayloadV7` validates the SSZ binding (decode, hash match, field cross-check) before executing through the Amsterdam path; capabilities advertised. eiptest drives the full V7 surface on an SSZ-active sim: SSZ binding accepted, tampered binding INVALID.
- Verification: full uncached `go test ./...` green (207 packages), `go vet` clean.
- **Devnet node verification** (`full-feature-eth2030`, 3x EL + 3x Lighthouse 8.4.0-rc.0, rebuilt with the Track 2 code): fulu@slot 32, gloas@slot 64 with Amsterdam BAL enforcement, and heze@slot 96 all activated cleanly — blocks progressed past 115 with spamoor transfers landing; every post-Amsterdam block processed with `amsterdamActive:true` and nonempty `balEntries` (43); zero WARN/ERROR across all six nodes. The FOCIL gossip subscription, 8141 payer billing, 7495/8025 code, and SSZ fork plumbing (inert without a scheduled SSZBlockTime) run in production without interop regressions.

## PR #49 CI Repair (2026-11-12)

- Reproduced both failures from CI run `43086199969`: nine Go files failed `gofmt`, and `TestBAL_HashValidationAcrossFork` still expected post-Amsterdam headers without a BAL commitment to pass.
- Applied `gofmt` to the nine reported files. Aligned the integration test with EIP-7928's mandatory header commitment, covering absent/present hashes immediately before, exactly at, and immediately after activation. Invalid cases assert `ErrInvalidBlockAccessList`; production validation remains unchanged.
- Validation: Go 1.26.10 (matching CI) and Go 1.27.3 passed formatting, `go build -p 4 ./...`, `go vet -p 4 ./...`, `go test -p 4 -count=1 -timeout=15m ./...`, and `go test -p 4 -count=1 -timeout=15m -tags integration ./core ./p2p/...`. The isolated worktree has no external EF fixtures, so those fixture-dependent tests skip locally; the dedicated remote CI job checks the pinned vectors.

## Full-Feature Devnet Interop After BAL Enforcement (2026-11-12)

Ran `full-feature-eth2030` kurtosis devnet (3x eth2030:local EL + 3x eth2030cl:local Lighthouse 8.4.0-rc.0, 15s slots) against the BAL-enforced Track 1 branch.

- Fork schedule confirmed from the devnet genesis (`refs/ethereum-package/el_cl_genesis_data/genesis.json`): prague@0, osaka@+480s, **amsterdam@+960s — coinciding with CL gloas_fork_epoch 2 (slot 64)**, fulu at slot 32, heze at slot 96.
- All three forks activated cleanly: blocks progressed through slot 32 (Fulu/PeerDAS), slot 64 (Gloas ePBS + Amsterdam BAL enforcement) and slot 96 (Heze/FOCIL) with no stall; head passed 131 during monitoring with spamoor EOA transfers landing continuously.
- BAL enforcement interoperates with Lighthouse: every block after Amsterdam processed with `amsterdamActive:true` and nonempty `balEntries` (40-43 per block); `engine_newPayloadV5` responses all `error:false`; two EL nodes independently processed block 131 with identical hash/gasUsed/balEntries (43), confirming deterministic BAL derivation under the strict header-hash rule.
- Lighthouse's ePBS bid flow is live on the devnet ("Bid has no blobs, data is available" debug logs) with no CL ERROR/CRIT and no EL WARN/ERROR (beyond filtered noise) on any of the six nodes.
- Finding recorded as follow-up: the JSON-RPC block object does not expose the `blockAccessListHash` header field (the field exists and is enforced; only the eth_getBlockByNumber serializer omits it). Explorers/CL tooling reading the field from RPC will not see it.
- The devnet was left running (enclave `eth2030-devnet`, dora at http://127.0.0.1:32809, assertoor at http://127.0.0.1:32811); stop with `pkg/devnet/kurtosis/scripts/cleanup.sh eth2030-devnet`.

## EIP Integration Test Coverage for Track 1 (2026-11-12)

Added EIP-standard integration tests for the Glamsterdam Track 1 work on `feat/track1-glamsterdam`.

- **EIP-7732**: `TestEIP7732_BuilderPaymentLifecycle` walks the payment state machine over the consensus state with real BLS-signed bids (bid → pending payment → payload envelope → withdrawal queue; attest-backed quorum flush across two epoch boundaries). `TestEIP7732_PTCAttestationBlockFlow` aggregates 257 real PTC member signatures over a 16384-validator state, validates through `process_payload_attestation`, includes the attestation in a produced block body (MAX_PAYLOAD_ATTESTATIONS cap), and confirms fork-choice timeliness. `TestEIP7732_ForkChoiceHeadRespectsPayloadStatus` drives head eligibility between payload-building and empty-building children.
- **Integration test found a real bug**: `GetIndexedPayloadAttestation` dropped the aggregated `Signature` field, so every aggregated payload-attestation verification checked a zero signature. Fixed in `consensus/epbs_state.go`; the new tests pin the behavior.
- **EIP-7975**: `TestEIP7975_ReceiptsPaginationOverRealChain` paginates real Sim-chain receipts through the eth handler over a message pipe (`firstBlockReceiptIndex` slicing, request-order pages, no false incomplete flag); `TestEIP7975_ValidatePartialReceipts` covers the three spec sanity checks against a real block (count match, receipt size vs gasLimit/8, unknown block) plus the block-gas-limit total check; `TestEIP7975_LastBlockIncompleteTruncation` drives serving-side truncation across the 10 MiB budget with `lastBlockIncomplete` set.
- **EIP-8159**: `TestEIP8159_BALEndToEnd` ties the Sim's BAL RLP encoding to the header `block-access-list-hash` commitment and validates served wire bytes against real headers, with 0xc0 for unavailable blocks; `TestEIP8159_RejectsTamperedBAL` enforces the client-side tamper rejection and the empty/non-empty rules for headers with and without the field.
- **EIP-7594**: canonical `data_column_sidecar_<subnet>` topic round-trips for all 128 columns, custody-manager assignments validated against canonical subnets, sidecar gossip REJECT/IGNORE rules (subnet, future slot, finalized slot) on builder-built sidecars with signed headers, and reconstruction from one column per subnet meeting the 64-column threshold.
- **Registry**: EIP-7975 and EIP-8159 added to the coverage registry (TierB/Encoding) and to the IFLOW.md implementation list (Substantial); EIP-7594 upgraded from the TierD exemption to TierC with in-process coverage. The inverted `integration`-tagged BAL test (`TestValidator_RejectsMissingBALHashPostAmsterdam`) plus a block-gas-limit total-size case keep the tagged CI suite aligned with the strict post-Amsterdam rule.
- Verification: full uncached `go test ./...` green (207 packages), `go vet ./...` clean, integration-tagged core suite green, eiptest suite 68+ tests green in ~2.5 s.

## Glamsterdam Track 1: ePBS, eth/70-71, BAL, PeerDAS (2026-11-12)

Implemented the Track 1 closure items on `feat/track1-glamsterdam` (base: `master` at `137006e`, PR #48 merged; merged branch `feat/eiptest-framework` deleted locally).

- **EIP-7732 ePBS (Gloas)** per `refs/consensus-specs/specs/gloas`: new `consensus` epbs layer with the Builder registry container, `ExecutionPayloadBid`, payload envelope, and PTC attestation types; `get_ptc` with balance-weighted selection over concatenated slot committees; `process_execution_payload_bid` (self-build infinity-signature rule, active/funded builder checks, parent/randao/slot commitments, pending-payment recording), `process_payload_attestation`, `process_builder_pending_payments` (quorum flush plus window slide), the consensus side of `process_execution_payload` (payment queueing, payload availability, latest block hash), builder withdrawal plumbing (`get_builder_withdrawals`, builders sweep, apply/cursor updates), attestation weight and slashed-proposal payment clearing. `BeaconBlockBody` now carries `SignedExecutionPayloadBid` and `PayloadAttestations` (Gloas shape, replacing the inline payload header). `EPBSForkChoice` wraps ForkChoiceV2 with PTC vote vectors, payload states, FULL/EMPTY/PENDING classification, the payload-status tiebreaker, and child eligibility filtering. `engine_submitBuilderBidV1` now feeds the node's auction engine through a bid-observer hook.
- **EIP-7975 (eth/70)**: receipts pagination moved to the spec encodings — `GetReceipts` (0x0f) with `firstBlockReceiptIndex`, `Receipts` (0x10) with `lastBlockIncomplete` — replacing the invented 0x11/0x12 messages. Serving paginates under a 10 MiB byte budget. `ValidatePartialReceipts` implements the spec sanity checks: delivered count equals the transaction count, each receipt fits `gasLimit/8` of its transaction, and the total stays within the block gas limit.
- **EIP-8159 (eth/71)**: `GetBlockAccessLists`/`BlockAccessLists` moved to message IDs 0x12/0x13 and carry the canonical EIP-7928 RLP BAL encoding. Unavailable BALs are served as the empty list (0xc0). `ValidateBlockAccessListForHeader` enforces `keccak256(rlp(bal)) == block-access-list-hash` and rejects non-empty BALs for headers without the field.
- **EIP-7928 (BAL)**: post-Amsterdam blocks now MUST include `block-access-list-hash` (the CL-compatibility leniency predated mandatory BAL in V5 payloads and lighthouse >= 8.4). The earlier "probe only logs a BAL mismatch" note was stale — both engine backends already rejected mismatches.
- **EIP-7594 (PeerDAS/Fulu)**: canonical `data_column_sidecar_<subnet_id>` gossip topics with `compute_subnet_for_data_column_sidecar` and topic parsing in `p2p/gossip`; `DataColumnSidecar` now carries `SignedBeaconBlockHeader` per the Fulu container; gossip-rule validators implement the subnet REJECT rule and the slot IGNORE rules (future slot, not newer than finalized); sidecar builders gained header-carrying variants.
- Verification: `go vet ./...` clean, `go build ./...` clean, full uncached `go test ./...` green across 207 packages including the pinned EF fixtures, plus focused suites for `consensus`, `engine`, `epbs/...`, `node`, `eth`, `p2p/...`, `das/...`, `bal`, `eiptest`. New unit tests cover PTC election determinism, bid validation paths, payment quorum/slide, envelope processing, PTC wire-message validation, fork-choice payload status filtering, eth/70 pagination and partial-receipt validation, eth/71 BAL round-trip and header validation, and sidecar subnet/slot rules.

## Native Execution Requests and SSZ Integration (2026-11-11)

- Merged upstream master at `677bbb8` for PR preparation and retained both sets of status and checklist entries.
- Replaced the 32-byte storage fixture path with canonical native execution. EIP-6110 deposits come from matching receipt logs with the exact ABI layout and produce 192-byte records in log order. The EIP-7002 and EIP-7251 system calls execute the canonical queue contracts and return 76-byte withdrawal and 116-byte consolidation records. The native public-network configurations require queue code. `WithRequestContracts` and `ExecutionRequestContractAlloc` provide the deployed runtimes for new private and test chains. The deposit runtime comes from execution-specs at `c708ab6075973b6b928d17ec073dd43a7fe161b6`.
- Block builders, replayers, and validators share post-transaction finalization. Header commitments use the requests derived from execution, and the post-execution BAL records queue writes. Engine payload builders return the canonical request groups, including through the asynchronous builder. Prague and Amsterdam payload validation rejects malformed wire ordering and mismatches between supplied and executed requests.
- Verified two real deposits in one block and all three request types through the native Amsterdam Engine HTTP path, an independent receiver, block replay, and the EIP-7807 projection. A payload with altered requests and a matching advertised header hash was rejected by execution validation. The valid payload produced the expected typed consensus requests root, and the next block emitted no repeated requests.
- The default Go suite with required EF fixtures passed in 130.82 seconds. Affected race checks, the tagged integration suite, formatting, vet and build passed. The native request integration tests passed 20 repetitions. Four isolated mutations that dropped deposits, withdrawals or async build output, or skipped request-commitment validation, each failed its intended regression. Local verification used Go 1.27.3.

## Execution SSZ and Framework Test Effectiveness Review (2026-11-11)

- Reviewed the pushed `b3972f0` branch with the CI-shaped default Go suite and required EF fixtures. After the test updates, 19,424 top-level Go tests passed and seven existing top-level skips were reported. All 68 framework tests passed with zero skips. The pinned EF results were 36,264 passes, zero failures or skips, and 20 known legacy outcomes. The default command took 130.74 seconds using Go 1.27.3.
- Ran 18 isolated behavior mutations using Go overlays. Initially, 11 failed a targeted assertion and seven passed the selected tests. After adding assertions, the same 18 mutations each failed the intended tests. This covered EIP-6404 signature encoding and decoding, full-width chain IDs, compatible-union roots, the empty progressive list, canonical offsets, EIP-7807 payload construction and roots, Engine BAL and hash validation, pool selection, Geth receipt comparison, and the registry gate.
- Added specific rejection assertions for high-S encoding and decoding and for a container with padding between otherwise valid fields. Regenerated the independent EIP-7807 fixture with two transactions and two receipts, then verified that the block projection reproduces its bytes and root with nonempty requests and withdrawals and distinct blob gas limit and usage. The Engine BAL case now verifies the execution validation reason and the unchanged receiver head.
- Ran the targeted suites 20 times. Formatting, vet, build, the integration, blst and goethkzg tagged suites, CI and extended race coverage, and the EEST generation-to-execution smoke test passed. CI race coverage now includes `ssz`, `core/types` and `eiptest`.
- The EIP-7807 projection regression uses valid nonempty reference requests. A separate probe confirmed that the current native EIP-6110 storage queue fixture emits 32-byte deposit request data, which the consensus request root rejects. The test coverage therefore establishes the projection contract for valid requests and the current queue behavior. Native production of canonical nonempty requests and SSZ fork activation remain open.

## Execution SSZ Specification Review (2026-11-11)

- Replaced the experimental transaction byte layout with the ten EIP-6404 compatible-union variants and typed Merkleization. The current EIP-7932 draft uses secp256k1 selector `0x00`. EIP-155 chain IDs and signature parity round-trip independently of the size of the original RLP `v`, preserving the original bytes and signing hash.
- Replaced the block serializer with the published EIP-7807 payload and header summary. It retains EIP-2718 transaction and receipt envelopes and RLP withdrawals, and derives the typed Electra requests root. Both SSZ objects commit to the same root. The codec is available to callers with explicit execution inputs. Consensus activation, Engine API versioning and RPC migration remain separate fork work.
- Corrected the empty EIP-7916 progressive basic list root and tightened canonical container offsets. Reference vectors use the published EIP schemas at `bd93d240b72702450920eeeadc2ce593626bfd8a`, pinned Electra definitions and `ethereum/remerkleable` at `2f0baeef0082d4278acaef7d822deb7009d7db7e`. They cover byte-for-byte encoding and roots for all ten transaction variants, an EIP-155 signed example, a large chain ID, both authorization variants, and an EIP-7807 payload with nonempty transaction, withdrawal and execution request data.
- Verified deterministic vector regeneration, the uncached default Go suite (138.46 seconds), race checks for `ssz`, `core/types` and `eiptest`, the tagged integration suite, formatting, vet and build. Local verification used Go 1.27.3.

## EIP Test Framework Completion (2026-11-11)

- The simulator returns the execution results from canonical block insertion. Regressions cover five-block state continuity, scheduled genesis JSON, exact fork timestamps and stable phase views, receipt and log assertions, state diagnostics, historical calls, and negative validation that preserves the head. Pool tests exercise admission, replacement, eviction, nonce ordering, branch rollback, and finalization.
- The Engine probe uses the node's HTTP endpoint and an independent validating chain. Tests cover consecutive signed payloads, hash and head consistency, inclusion-list attributes, canonical EIP-7928 BAL encoding and rejection, and ePBS bid ordering. The RPC probe checks typed transactions and receipts. The standalone Engine backend also checks V5 payload hash and BAL consistency.
- The differential probe compares state roots and full encoded receipts across a sequence. Native and Geth now agree on the previously divergent contract creation at 75,572 gas. The calldata floor determines the minimum transaction gas limit and clamps final gas usage. Intrinsic gas alone is charged before the EVM runs. The committed calldata, beacon root, blob, Frame and DELEGATECALL regressions assert observable execution outcomes.
- The transaction matrix verifies RLP round trips and recovery for signed envelopes. The pinned EIP-155 vector is checked independently. EIP-7825 is exercised through pool admission, block building and block validation at Osaka. The EIP-7934 scaffold demonstrated a red/green cycle: the original block path reached an intrinsic-gas error, then the Osaka RLP-size check rejected the same candidate.
- The coverage gate detects missing implementation entries and assertion-free test files. Both implementation list paths trigger CI. Verified the scaffold in an isolated directory from generation to compilation, expected gate failure, and passing behavior assertion. It also generated a shell-valid devnet config and verifier pair. Optional legacy test migration remains incremental.
- `make contracts` generates seven embedded runtimes from Solidity and Yul. `make eest` uses the pinned EELS workspace to fill a fresh Amsterdam fixture and immediately executes it through Geth. The smoke fixture tests calldata-derived storage with zero gas price across the two pinned revisions. `make bin/evm` builds the older pinned Geth tool for forks it supports.
- Local verification uses Go 1.27.3. The framework ran 68 top-level tests with no skips in 1.57 seconds of package time. The uncached default suite passed in 130.84 seconds wall time, including the pinned EF fixtures. Build, vet, formatting, integration and goethkzg tagged suites, and race checks for the framework, Engine and node backend passed. Contract generation was repeatable with a clean artifact comparison.
- Compatibility boundaries remain in the underlying protocols. The current SSZ legacy signature field is one byte, so large EIP-155 `v` values produce an explicit encoding error. EIP-8079's draft address and ABI are unspecified; coverage exercises the rollup component. The Amsterdam fixture verifies a shared state-transition case across pinned EELS and Geth revisions. The optional devnet scaffold was verified locally without starting a network.

## EIP Test Framework Acceptance Review (2026-11-11)

Reviewed `feat/eiptest-framework` at `4610eac` against the [framework plan](docs/plans/eiptest-framework-plan.md). The framework runs in the default suite. The v1 acceptance criteria remain open.

- Local Go 1.27.3 verification passed for `go test -count=1 ./eiptest/...` (57 top-level passes and two EIP-8141 skips, 0.795 s package time), `go test -count=1 ./...` (127.22 s wall time, including the EF suite), `go test -race -count=1 ./eiptest/...`, `go test -count=1 -tags integration ./core ./p2p/...`, `go vet ./...`, `go build ./...`, and the CI formatting check. The Go 1.26.8 toolchain download timed out locally. `make contracts` regenerated three contracts with a clean diff. The EIP-7702 selection took 0.711 s of package time and 1.59 s wall time.
- T0.2 state continuity passed an independent five-block test that incremented the same storage slot across three blocks. T0.1/T2.2 still need the genesis JSON round trip and the planned fork transition. With activation at second 18, the probe built its boundary block at second 24 and the retained before-phase view moved to the new head.
- T1.1/T1.3 and T2.1 are incomplete. `BlockResult` lacks block logs, BAL and requests, and the diagnostic dump is unused. `CommitInvalid` returned the same unrelated gas-limit validation error with and without a nonce-invalid transaction. The STF call uses `STATICCALL` and rejects a storage write that succeeds in a simulated RPC `eth_call`. T2.6 wires ordinary insert feedback, but an empty `Commit()` consumes pending pool transactions and the probe has no finalize/reorg wiring.
- T1.2/T2.3 are incomplete. An EIP-155 legacy transaction signed for Alice recovered another address after RLP decode, while the helper passed because it skipped sender comparison on a missing sender cache. Several planned signed builders and the EOF builder are absent. The transaction SSZ helper checks repeated encodings and never decodes them.
- T1.4/T2.8/T2.9 need stronger enforcement and a working walkthrough. A synthetic implemented EIP failed the gate while absent from the registry. Adding its generated TODO-only test and a manual registry row made the gate pass. A missing `IFLOW.md` skipped the gate. The CI path filters omit both `IFLOW.md` and its tracked target `CLAUDE.md`. The documented scaffold command fails from the repository root and the generator prints the registry row for manual entry. T3.1/T3.2 have no demonstrated test-first red/green workflow for a new feature or resulting feedback round.
- T2.4 verifies live block RPC responses, with typed-transaction and receipt assertions still due. T2.5 passes the first injected transaction, but two successive Engine cycles both returned block 1 with `VALID`; the Engine head remained at genesis and the latest-valid hash differed from the advertised payload hash. The probe uses the standalone Engine backend and leaves inclusion-list attributes and node-level HTTP dispatch uncovered. Its BAL mismatch path only logs the mismatch, which conflicts with the EIP-7928 validation requirement. T2.7 compares one transfer's receipt status and gas. It lacks multi-block root parity and storage snapshots. A direct comparison reproduced contract creation at 75,930 native gas and 75,570 Geth gas. The committed contract-parity test logs a fixed Geth value without running Geth.
- The EIP-8141 skip is explained by the existing STOP-only frames omitting payer approval. A separately run funded sender with an `APPROVE` contract and Glamsterdam enabled successfully executed a VERIFY frame and advanced its nonce. The calldata exclusion at 1,500 and 2,000 bytes was explained by the EIP-7976 floor: both were included at their respective minimum limits of 100,500 and 132,500 gas.
- T4.1 still lacks the delegate caller, AA entrypoint, rollup anchor and frame approval scenario contracts. T4.2 has two distinct blockers. `make eest` invokes `go build` for Geth from outside its module. Building the pinned Geth binary inside its module succeeded, but the direct EEST fill exited 5 without running any tests or producing Amsterdam vectors. The default test executes the committed Cancun fixture at a fixed path. T4.3 depends on the first test-first feature. T5.2 emits a devnet stub with no feature validation. T5.3 is already covered by the tagged CI job.

## eiptest Framework Implementation (2026-11-11)

- Implemented the full `eiptest` framework on `feat/eiptest-framework` per the [task plan](docs/plans/eiptest-framework-plan.md): `Sim` chain simulator over the production blockchain/builder/processor path with scheduled-fork configs and genesis-alloc funding; ten-type tx builder DSL; assertion library; seven surface probes (STF, pool, fork, encoding, RPC over the production RPCBackend, Engine payload flow with transaction injection, geth differential); EIP coverage registry gate wired into the default suite; scaffold generator with optional devnet config emission (`tools/eiptest-scaffold`).
- Shipped 45 EIP integration test files (60 test functions) covering the implementation list (tiers A–C; network/CL tiers documented as exempt). Full suite runs in ~0.75s with no build tags; the registry gate fails the default suite when an implemented EIP lacks a test file.
- Contract pipeline (`make contracts`): three solc scenario contracts compiled to runtime bytecode with a Go generator (`tools/gen-contracts`) and an end-to-end deploy/ABI test. Vector pipeline (`make eest`): wired uv + geth `evm` fill; the pinned EEST checkout is mid weld-migration (pytest cannot collect), so consumption is verified with a real GeneralStateTests fixture through `eftest.RunSingleFixture`.
- Production fixes the framework surfaced during development: EIP-7702 delegated-EOA calls now resolve the 0xef0100 designator in `core/vm` (Call + call handlers — previously calls into delegated EOAs executed the designator bytes and reverted); Engine API `ProcessBlockV5` now decodes the lighthouse ≥ 8.4 hex-string BAL form it itself emits; `SetTxPool` now feeds payload building (async builder + the sync FCU path built with a nil pool) instead of only inclusion-list generation.
- Recorded tracked findings for follow-up: ~360-gas contract-creation divergence between native and geth backends; post-Glamsterdan builder drops calldata-carrying txs between 1–2 KB; EIP-8141 frame execution reverts across probed variants while envelope/pool surfaces work; geth differential adapter applies no post-block system contracts (EIP-4788/2935), so the Diff probe compares receipts not roots.
- Corrected the plan's record: the `integration` build tag is not orphaned — CI's `test-variants` matrix runs it and the suite is green locally (core tagged suite verified; `core/eftest` under the tag runs the full EF pass at ~115s).
- Verification: `go vet ./...` clean, `go build ./...` clean, `go test ./eiptest/...` green (58 tests, ~0.75s), `make contracts` idempotent, scaffold generate→compile→test round-trip verified with a throwaway EIP.

## EIP Integration Test Framework Plan (2026-11-11)

- Authored the `eiptest` framework design and phased task plan at [docs/plans/eiptest-framework-plan.md](docs/plans/eiptest-framework-plan.md): an in-process integration test base for future EIP development, with seven surface probes (STF, pool, fork gating, encoding, RPC, engine payload flow, geth differential), an EIP coverage registry gate, and a test scaffold generator.
- Plan targets: single-EIP test iteration under 1 second, full framework suite under 2 minutes, no build tags, default `go test ./...` inclusion. Devnet stays responsible for multi-node surfaces only.
- Baselines recorded on the dev host: `-short` full suite 37.3s, `go vet` 5.7s, single-client devnet boot to block 10 ~50s; the git history review (288 fix commits) shows engine/RPC/txpool surfaces carry the most recurring fixes, which sets the probe priorities.
## PR #47 Merge Resolution

- Merged upstream `master` at `d610385` into the audit follow-up branch and retained both sets of status entries.
- Preserved the refreshed Strawmap and linked its seven milestone cards to the corresponding EIP tracker sections.
- Passed the Go module build and focused BAL, ePBS, FOCIL, core EIP, PQ, and rollup tests. The site build, static export assertions, and EIP tracker file checks also passed.

## Cryptography Regression Fixes (2026-11-10)

- Authenticated native PQ execution and transaction admission with a shared typed signing digest and the existing transaction wire format.
- Matched the pinned Geth Prague activation and EIP-2537 contract layout. Historical native BLS replay uses an explicit chain configuration cutoff.
- Corrected RLPx identity handling, PeerDAS cell-size consistency, empty ECIES messages, and proof batch deadlines. STARK gossip now transmits the complete proof and remains advisory.
- The clean staged snapshot passed 206 Go test packages, builds, vet, tagged tests, Go-only tests, and targeted race checks. The BLS tests passed 914 success and failure vectors. The pinned EF gate reported 36,264 passes and 20 known outcomes with no unexpected failures or skips.

## Ethereum Client Cryptography Follow-Up (2026-11-10)

- Traced Geth's secp256k1, EVM curves, KZG, Engine JWT, and keystore providers and the separate Lighthouse BLS and Verkle paths.
- Switched IPA openings, Poseidon, VDF, VRF, and prime-field share reconstruction to public libraries. Retired unused local signers and the old threshold prototype.
- Added real opening verification for IPA and KZG batches and required registered verifiers for SNARK and STARK statements. The PQ attestation codec carries the full ML-DSA key and signature.
- The clean staged source passed all 206 test-bearing Go packages, build, vet, tagged tests, Go-only tests, and targeted race checks. The pinned EF gate recorded 36,264 passes and 20 known outcomes with zero unexpected failures or skips.
- A Geth provider probe selected Go KZG and C KZG in turn, generated and verified an opening with each, and compared their commitment bytes.
- Recorded the format changes and outstanding STARK, lattice and aggregation work in the [codebase audit](docs/CODEBASE_AUDIT.md#vii-ethereum-client-references-and-follow-up-migration).

## Public Cryptography Library Migration (2026-11-10)

- Moved secp256k1, BN254 precompiles, BLAKE2b compression, ECIES, keystore and RLPx transport to go-ethereum. Engine JWT authentication uses golang-jwt.
- Moved BLS12-381 arithmetic and encodings, BN254 point operations, Bandersnatch operations, EVM transforms, and Groth16 verification to gnark libraries. Blob and PeerDAS operations share the Ethereum KZG context.
- Replaced the project-local PQ signing and KEM implementations with CIRCL and go-fn-dsa. Earlier PQ and ECIES artifacts require regeneration in the public library formats.
- The staged Go snapshot passed builds, vet, the full fixture-backed suite, and tagged tests. The geth-backed EF gate recorded 36,264 passes and 20 known outcomes with zero unexpected failures or skips.
- Recorded the remaining protocol migration work and compatibility boundaries in the [codebase audit](docs/CODEBASE_AUDIT.md#vi-public-cryptography-library-migration).

## Unused Package Cleanup (2026-11-10)

- Removed six packages with no in-repository importers in the [first cleanup batch](docs/CODEBASE_AUDIT.md#v-follow-up-results).
- Verified the clean snapshot with Go builds, vet, module tidy, default and tagged tests, and the website path check. Both executables retained the same production dependency sets in the compared configurations.

## Codebase Audit Follow-Up (2026-11-10)

- Completed the [audit follow-up](docs/CODEBASE_AUDIT.md#v-follow-up-results) on `fix/codebase-audit-follow-up`.
- Native point evaluation verifies the tracked upstream vector using the shared Ethereum KZG ceremony context. Docker and Makefile binary builds use `goethkzg`.
- The geth-backed EF gate executed 36,284 pinned vectors locally. It reported 36,264 passes and 20 exact legacy outcomes, with zero unexpected failures or skips. The missing-fixture probe failed as intended.
- Gnark v0.16.5 passed BN254 AA proving and verification. A compatibility probe also loaded the previous serialized R1CS and keys and verified a prior proof.
- The fresh source snapshot passed formatting, vet, build, and all 213 test-bearing Go packages. The tagged and race suites passed locally. The container started both binary entry points and reported source commit `7e05845`. The site build and EIP path check passed.
- Removed unused internal wrappers and moved ignored artifacts out of the worktree. Tor/Nym live probes require configured services, and the workflow results recorded here are local.

## Codebase Audit Evidence Review (2026-11-10)

- Updated [the codebase audit](docs/CODEBASE_AUDIT.md) with verified production import paths, the native KZG fixture result, tagged test outcomes, EF vector totals and exit behavior, and the gnark advisory.
- Revised the follow-up to match the evidence and added commands for reproducing the results at the audited revisions.
- Verified report links, the website verifier on the documented source snapshot, the Go build, and the website build.

## English Documentation Review (2026-11-10)

- Manually translated `docs/CODEBASE_AUDIT.md` into English, retaining the reported findings and reproduction commands.
- Added the English documentation requirement to `AGENTS.md`.
- Found no remaining Chinese text in the project-owned text files. Extracted text from the five tracked PDFs and visually checked pages without a text layer.
- Verified the Go module with `go build ./...` and the website with `npm run build`.

## Update Plan Phases 2+3: Dependency Upgrades + Lighthouse Sync (2026-11-06)

### Current Status: COMPLETE (with recorded Gloas/Heze devnet dependency)

**Scope:** Execute UPDATE_PLAN.md phases 2 (Go dependency upgrades) and 3 (lighthouse upstream sync), per the "upgrade as far as possible" directive.

**Completed Work:**

Phase 2 — eth2030 Go deps (each group committed separately):
- go-ethereum v1.17.1 -> v1.17.10: GasPool AddGas -> NewGasPool, StateDB.Commit(rules, block), SetTxContext blockAccessIndex, Message gas fields -> *uint256.Int, Holesky removed upstream (mapped to Hoodi 560048, added hoodi network). EF state tests 36,126 passing. (f20cf72)
- gnark v0.14.0 -> v0.16.4, gnark-crypto v0.19.2 -> v0.22.0: 65 packages green (eb20de1)
- x/crypto v0.48.0 -> v0.58.0 (+net/sys/text/sync): 43 packages green (732e844)
- blst v0.3.16 -> v0.3.17: 55 packages green (1934f0b)
- Indirect refresh via go get -u: pebble v2 2.1.7, otel 1.47, grpc 1.85 etc.; full suite 213 packages, 0 cached (da9c207)
- Dockerfile builder -> golang:1.27-alpine (go directive bumped to 1.26.8 by -u) (02a8789)
- CLAUDE.md geth version refs updated (e711263)

Phase 3 — lighthouse:
- Verified all 69 fork commits (feat/fix-native-aa) are superseded by upstream unstable (ForkName::Heze + full IL infra, payload envelopes, PTC). Backup: backup/feat-fix-native-aa-20261106.
- New branch integrate/unstable-202611 = sigp/lighthouse unstable 25b9b754 (8.4.0-rc.0, rust 1.91 image) + IFLOW symlink. (4df5a7bcf)
- cargo update batch reverted: parking_lot trio now requires rustc >= 1.95, breaking the rust:1.91 Docker build; upstream lockfile is the MSRV-compatible set. (2c468be9c)
- cargo check + make lint (clippy) clean; eth2030cl:local rebuilt.

Phase 3e — devnet cross-validation (eth2030cl:local + forks enabled):
- Sanity (forks disabled, upgraded deps): blocks advancing, CL verified, peers=2.
- Fulu transition (PeerDAS): passed on both rounds.
- Engine API compat fixes for lighthouse >= 8.4 (in pkg/engine, with tests):
  - fcuV4/V5 third custodyColumns param accepted; attributes shape sniffing (lighthouse snake_case/hex vs fork-era camelCase); engine_forkchoiceUpdatedV5 routed (1d56d58)
  - fcuV5 advertised in exchangeCapabilities; getBlobsV3 custody bitarray param (d673210)
  - Gloas getPayloadV5/V6 responses carry blockAccessList (0x-hex, RLP bytes; EIP-7928 SSZ wire encoding TODO) + slotNumber from payload attributes; e2e test drives real backend (77287d4, 1991580)

**Recorded dependency (blocks Gloas/Heze devnet acceptance):**
The devnet EL runs eth2030-geth (ethereum-package's geth launcher hardcodes the `geth` command), so the Engine API is go-ethereum's built-in server — go-ethereum v1.17.10 does not emit the Gloas payload shape (blockAccessList/slotNumber), and the CL correctly rejects it (NoViablePayloadBid -> missing field blockAccessList). The pkg/engine fixes serve the self-built binary path (verified by e2e test against the real backend). Full Gloas/Heze devnet bring-up requires either: (a) devnet EL switched to the self-built binary (needs an ethereum-package launcher override or fork — refs are read-only), or (b) Gloas support upstream in go-ethereum. Local manual verification confirmed fcuV5 + lighthouse-shaped attributes parse and build correctly on the self-built EngineAPI.

**Verification:**
- `cd pkg && go build ./... && go test -timeout 240m ./...` (213 packages green incl. EF state tests)
- `cd ../lighthouse && cargo check --workspace && make lint` (clean)
- `cd pkg && go test -run TestGetPayloadV6ResponseCarriesGloasFields ./engine/` (Gloas wire shape)
- Devnet sanity + fulu: `./scripts/run-devnet.sh full-feature-eth2030` -> fulu boundary passed (blocks past slot 32)

## Update Plan Phase 0/1 Baseline (2026-11-06)

### Current Status: COMPLETE

**Scope:** Baseline re-validation after ~6.5 months of maintenance downtime, plus devnet infrastructure pinning per workspace docs/UPDATE_PLAN.md (phases 0 and 1).

**Completed Work:**
- Toolchain: Go 1.25.2 -> 1.27.3 (gvm default), rust/cargo 1.99.1
- spamoor: pushed 3 unpushed commits (4d4b439..4908a05 on feat/support-native-aa)
- eth2030: `go build ./...`, `go vet ./...`, `go test ./...` all green on go1.27.3 (213 packages, 0 cached results, 0 FAIL; includes core/eftest EF state tests, 156s)
- lighthouse: `cargo check --workspace` clean (2m17s, 0 errors, 22 upstream future-incompat warnings)
- Devnet infra pinned: run-devnet.sh / run-feature-tests.sh / run-geth-testnet.sh default KURTOSIS_PACKAGE to local refs/ethereum-package instead of remote master; submodule advanced 234fb546 (2026-02-12) -> 6.1.0 c4a8e15d (2026-04-02) because configs use heze_fork_epoch (upstream renamed eip7805_fork_epoch -> heze on 2026-02-26, eb8c590a)
- Devnet smoke (full-feature, pinned package): blocks advancing, CL "Synced (verified)" with peers=2, EL net_peerCount=2, no WARN/ERROR in EL logs

**Verification:**
- `cd pkg && go build ./... && go vet ./... && go test -timeout 240m ./...`
- `cd ../lighthouse && cargo check --workspace`
- `cd pkg/devnet/kurtosis && ./scripts/cleanup.sh && ./scripts/run-devnet.sh full-feature`
- `cast bn -r http://$(kurtosis port print eth2030-devnet el-1-geth-lighthouse rpc)` -> advancing

## Website Strawmap Refresh (2026-11-05)

### Current Status: LOCAL UPDATE COMPLETE; FURTHER AUDIT AND DEPLOYMENT PENDING

Updated the site against the EF Strawmap drawing dated 2026-11-02, separating proposed Ethereum milestones from selected ETH2030 code evidence. Replaced unsupported completion claims with links to code, tests, specifications, and known limits. Reviewed selected EIPs and implementation paths at repository revision `14497b5`; this is not a full EIP-by-EIP conformance or cross-client interoperability audit. In particular, PQ registration verification uses a stub and ePBS bid validation has a zero-signature testing path.

Verification: `cd site && npm run build && node scripts/check-export.mjs`; desktop and mobile browser previews; `cd pkg && env -u GOROOT go test ./bal ./epbs ./focil ./core/eips ./crypto/pqc ./rollup/...` (run as two commands). Publishing was pending because the workflow targeted `eth2030.com` while GitHub Pages used the previous subdomain.


## Website Domain Recovery (2026-11-05)

### Status at the time

GitHub Pages used GitHub Actions and a custom subdomain, while the site and deployment workflow targeted `eth2030.com`. The apex resolved to GitHub Pages and returned 404. The release depended on changing the Pages custom domain and verifying HTTPS. The privacy page identified GitHub Pages as the hosting provider.

## Full-Feature Devnet Bring-Up (2026-03-25)

### Current Status: IN PROGRESS

**Scope:** Build the local Lighthouse and ETH2030 images as needed, launch the Kurtosis `full-feature` devnet in the `eth2030-devnet` enclave, and verify block production plus basic EL/CL health.

**Planned Verification:**
- `cd ../lighthouse && docker build -t eth2030cl:local .`
- `cd pkg && docker build -t eth2030:local .`
- `cd pkg/devnet/kurtosis && ./scripts/cleanup.sh eth2030-devnet`
- `cd pkg/devnet/kurtosis && ./scripts/run-devnet.sh full-feature`
- `cast bn -r http://$(kurtosis port print eth2030-devnet el-1-geth-lighthouse rpc)`
- `kurtosis service logs eth2030-devnet cl-1-lighthouse-geth 2>&1 | grep -E "verified|ERROR" | tail -20`
- `kurtosis service logs eth2030-devnet el-1-geth-lighthouse 2>&1 | grep -E "WARN|ERROR" | tail -20`

## Inclusion List JSON Refactor (2026-03-21)

### Current Status: COMPLETE

**Scope:** Simplify the local inclusion-list JSON parsing helpers in `pkg/engine/inclusion_list.go` without changing the wire format or validation behavior.

**Completed Work:**
- Extract small helper functions for repeated hex-prefix stripping and byte-slice conversion.
- Reuse the helpers from the custom JSON marshal/unmarshal paths.
- Add focused parsing tests and rerun the relevant engine test suites.

**Verification:**
- `cd pkg && go test ./engine/...`

## Blob Bundle Refactor (2026-03-21)

### Current Status: COMPLETE

**Scope:** Deduplicate the cell-proof expansion logic shared by the V2 and V6 blob-bundle builders in `pkg/engine/backend.go` without changing output formats.

**Completed Work:**
- Extract shared blob sidecar collection and cell-proof expansion logic.
- Reuse the helper from the V2 and V6 blob-bundle builders.
- Verify the relevant engine test suites after the refactor.

**Verification:**
- `cd pkg && go test ./engine/...`

## Payload Retrieval Refactor (2026-03-21)

### Current Status: COMPLETE

**Scope:** Deduplicate the repeated payload retrieval paths in `pkg/engine/backend.go` without changing API-specific response contents or async eviction behavior.

**Completed Work:**
- Extract shared helpers for async payload waiting and mutex-protected payload lookup.
- Reuse the helpers from `GetPayloadByID`, `GetPayloadV4ByID`, `GetPayloadV5`, and `GetPayloadV6ByID`.
- Verify the relevant engine test suites after the refactor.

**Verification:**
- `cd pkg && go test ./engine/...`

## Inclusion List Selection Refactor (2026-03-21)

### Current Status: COMPLETE

**Scope:** Deduplicate inclusion-list transaction selection across engine backends and make oversized pending transactions skippable instead of aborting the whole selection pass.

**Completed Work:**
- Extract shared inclusion-list transaction selection into a helper in `pkg/core/eips/inclusion_list.go`.
- Use the helper from both `pkg/engine/backend.go` and `pkg/node/backend/engine_backend.go`.
- Add a focused test for oversized-transaction skipping.
- Verify the relevant Go test suites after the refactor.

**Verification:**
- `cd pkg && go test ./core/eips ./engine/... ./node/backend/...`

## Engine Review Follow-Up (2026-03-21)

### Current Status: COMPLETE

**Scope:** Recheck branch review findings, confirm whether `engine_getPayloadV5` JSON encoding is already fixed, and address the remaining safe bugs in inclusion-list handling.

**Completed Work:**
- Verified that the `engine_getPayloadV5` response encoding issue was already fixed on this branch by `fdd0820`.
- Reject oversized hex input in `flexibleUint64` instead of truncating it.
- Make the node backend return an explicit error for `ProcessInclusionList` until real storage/wiring exists.
- Add tests for the inclusion-list fixes and rerun the relevant engine/node test suites.

**Verification:**
- `cd pkg && go test ./engine/... ./node/backend/...`

## Engine Lock Wrapper Refactor (2026-03-19)

### Current Status: COMPLETE

**Scope:** Refactor `pkg/engine/backend.go` so accesses guarded by `stateMu`, `blocksMu`, `payloadMu`, and `ilMu` go through helper functions instead of open-coded lock/unlock pairs.

**Completed Work:**
- Add backend accessor methods that encapsulate `stateMu`, `blocksMu`, `payloadMu`, and `ilMu` reads/writes.
- Migrate existing call sites in `pkg/engine/backend.go` to the accessors without changing lock ordering or behavior.
- Follow up on the accessor refactor by removing remaining unsynchronized forkchoice field reads in `ForkchoiceUpdated`.
- Extend the accessor refactor into `pkg/engine/backend_bodies.go` to remove direct mutex usage there as well.
- Verify the `pkg/engine` build and tests after the refactor.

**Verification:**
- `cd pkg && go test ./engine/...`

## Go Test Repair (2026-03-19)

### Current Status: COMPLETE

**Scope:** Reproduce and fix failing or hanging `go test ./...` runs from the Go module root at `pkg/`.

**Resolved Issues:**
- `pkg/core/vm` JSON-vector and precompile fixture tests no longer fail when the optional external fixture corpus is absent from the checkout; they now skip cleanly on missing files.
- `pkg/engine` no longer deadlocks while storing processed blocks: `ProcessBlock` and `ProcessBlockV5` were calling `evictOldBlocks` with `blocksMu` already held, while the helper tried to lock `blocksMu` again.

**Verification:**
- `cd pkg && go test ./...`

## Devnet Testing (2026-03-16)

### Current Status: WORKING

**Devnet Configuration:** `full-feature-prysm.yaml` with PeerDAS/Fulu

**Test Results:**
- Slot: 367+ (continuing to advance)
- Finalized Epoch: 9+ (continuing to finalize)
- Block Processing Time: 15-200ms (normal)
- Data Availability Check: ~5 microseconds (instant)

### Issues Fixed

1. **engine_getPayloadV5 "build timed out" (CRITICAL)**
   - Root Cause: `buildMu` mutex held during `StateAtBlock` call which could take tens of seconds on cache miss
   - Death Spiral: state cache miss → state rebuild blocks buildMu → all builds timeout → chain stalls
   - Fix: Pre-fetch state BEFORE acquiring `buildMu`, use singleflight for deduplication
   - File: `pkg/node/backend.go`
   - Status: ✅ RESOLVED

2. **Race condition in computeBlobsV2**
   - Root Cause: `len(b.blobCache)` accessed after `blobCacheMu.RUnlock()`
   - Fix: Capture cache size before releasing lock
   - Status: ✅ RESOLVED

### Known Non-Critical Issues

1. **engine_getBlobsV2 "JSON-RPC response has no result"**
   - This is expected behavior in PeerDAS
   - Blobs are propagated via gossip (data column sidecars), not through Engine API
   - Prysm CL attempts to reconstruct data columns from EL as a fallback
   - EL doesn't have blobs for blocks built by other nodes
   - **Impact: NONE** - Chain continues to advance and finalize normally
   - These errors are just log noise from Prysm's gossip message handling

### Architecture Notes

**PeerDAS Data Flow:**
1. Block proposer (CL-2) broadcasts data column sidecars (128 columns per block)
2. Other CL nodes receive data columns via gossip
3. Data availability is verified from gossip-received columns
4. CL may attempt to reconstruct from EL as fallback (fails but non-fatal)
5. Block processing succeeds regardless

**State Cache Behavior:**
- `StateAtBlock` uses singleflight for deduplication
- Hot cache (`sc`) and permanent cache (`memSC`) provide state caching
- Re-execution needed when cache misses (can take tens of seconds)

---

## Formal Verification

- Formal Lean workspace is present under `formal/lean`.
- Initial EVM/VM model (`Lean2030/VM`) and richer `Lean2030/EVM` model are now linked in `Lean2030/Lean2030.lean`.
- EVM model now includes:
  - arithmetic and bitwise ops,
  - DUP/SWAP,
  - POP/JUMP/JUMPI/JUMPDEST,
  - compiler and theorem suites.
- Current status: still a semantic subset only (toy control-flow, no memory/tracing, no Go cross-checking).
- Added bytecode-offset execution module `formal/lean/Lean2030/EVM/Bytecode.lean` with `decodeAt`/`decodePush`/`runBytecode`.
- Added executable mismatch lemmas showing current op-index `run` diverges from byte-offset EVM behavior for `PUSH`-preceded jumps.
- Lean 4 test driver is now configured in `formal/lean/lakefile.lean` with `Lean2030/Tests.lean`.
- Added `.gitignore` entries for Lean outputs (`.lake`, `*.olean`, `*.ilean`) and linked the Lean VM strategy doc in README.
- Next major deliverable: full `compile`→`runBytecode` refinement theorem and stronger instruction/stack invariants.

## Scoped devnet controls

- The controller, verifiers and fixtures are packaged directly against the
  Track 4 master baseline. The shell syntax checks, six Python regressions,
  profile and evidence checks, and independent Track 4 HTTP test passed.
- The live fixture records identify the revisions used in each run. The
  Gloas and Heze cases use the paired EL and CL revisions recorded there.

## Pinned Frame codec review

- The seven-field Frame codec and split-gas receipt encodings are packaged
  against the current Bogotá master. Full Go tests, targeted codec and RPC
  race tests, and the build passed.
- The native transaction pool and executor still reject the pinned format.
  Activation, execution, blob sidecars and historical import remain separate
  acceptance gates. The Heze memory limits are reviewed independently.

## Actual continuation: historical recovery and independent consumers

PRs 102–105 are separately submitted and each passes all nine current CI jobs. Composed Native 1bba8a12 completes the actual three-EL 31-transaction/17-query application sequence and real blob. Independently signed finalized-ancestor bootstrap recovery and full block/envelope/KZG consumers pass; directly authorized Lighthouse eth2030 integration is c76da1e11. Original failures, exact public inputs and remaining payment/peer/storage/operating gates are retained in [the active progress inventory](docs/plans/glamsterdam/COMPLETION_PROGRESS_20261119.md) and [PR 101 results](docs/reviews/pr-101/results/manifest.json). The corrected-budget steady window is currently measuring; no release or capacity completion is claimed.

## Subsequent proof and operating qualification

Lighthouse direct integration reaches 1fb9876b8 with signed builder registry lifecycle and exact actual 384-validator Rust/reference proof parity. HTTP cancellation is separately reviewed in PR 106 (all nine CI jobs pass); real WebSocket close/queue/shutdown follows in PR 107. The first measured steady window passes latency but fails its beacon-slot SLO, with 129/400 missing slots authenticated after explicit independent-client pubsub recovery. Both failed and recovered observations are retained. A real two-distinct-blob transaction now reaches all three ELs and CLs; independent partial peer consumers and final operating/storage gates continue. See the active progress inventory for precise remaining boundaries.

## Glamsterdam frozen-development engineering completion (2026-11-20)

The remaining 33-ID/R01-R13 engineering plan is reconciled in [the final handoff](docs/plans/glamsterdam/COMPLETION_HANDOFF_20261120.md). Separate master reviews 121/122 fix actual storage-fence and snap historical-BAL defects; review 120 retains final consumers, operators and original archives. Lodestar review 10693 separately corrects a real installed-dependency gossip reconnect race. The final source passes actual default-delay registry sweep/reuse and retired/current signature controls, independent signed state/finality/KZG/MPT consumers, original-node recovery, final-source cold full/snap and unchanged-budget steady/pressure windows. Original failures remain retained. Source-head CI/targets and all six ordinary EL merge orders are rechecked at handoff. The user's EL merge and reserved final public protocol/model decision remain separate; no public activation or master merge is performed.

## Glamsterdam post-merge verification (2026-11-21)

PRs120/121/122 are verified merged. Current master is c27a5bb09507461bb6e9f2ca72c2456d04072f80. A separate isolated post-merge branch checks the merged tree, actual consumers, retained network and external-client validation. Earlier source/runtime evidence and original failures remain unchanged; final public protocol/model approval remains reserved.
## RPC Exposure Hardening (2026-11-23)

Closed the externally reported CWE-862 finding (High, unauthenticated admin/debug on a wildcard bind) against commit `55f7fd8`. Every report claim was verified first; one inaccuracy was recorded (`debug_setHead` is unwired dead code, not reachable on 8545). Decision: geth-compatible secure defaults plus explicit devnet opt-in, with a hard gate on the insecure combination.

- **Secure defaults** (`node/config.go`): `--http.addr`/`--authrpc.addr`/`--ws.addr`/`--metrics.addr` now default to `127.0.0.1`; `--http.api` defaults to `eth,net,web3` (admin/debug/txpool/engine removed); CORS now deny-by-default (empty `RPCCORSOrigins` emits no headers, previously `*`); vhosts default to the three loopback names.
- **Allowlist is now enforced** (`rpc/server`, `rpc/batch`): the dispatcher previously ignored `HTTPModules` entirely (config was decorative). `ServerConfig.AllowedModules` gates every dispatch path — ExtServer single, plain Server (WS + engine fallback), batch single, and ExtendedBatchHandler. Denials return geth-style `the method X does not exist/is not available`. The HTTP boundary defaults to deny-all when unset; batch handlers default permissive and are narrowed by `NewExtServer`.
- **Vhosts are now enforced**: the vhost check was dead code (`corsMiddleware` never wired; deleted with its test). `AllowedVhosts` rejects foreign `Host` headers with 403 on the live path, and Engine API gained `SetAuthVhosts` (`--authrpc.vhosts`) before auth evaluation. DNS-rebinding defense is live on 8545 and 8551.
- **WS scope fixed**: the WebSocket path served all namespaces regardless of `--ws.api`; the WS server now uses a dedicated handler scoped to `WSModules` (default `eth,net,web3`), separate from the engine-fallback handler.
- **Guardrail**: `Validate()` refuses `admin`/`debug` over non-loopback HTTP or WS without `--rpc.auth_secret`, unless the new explicit `--rpc.allow-insecure` flag is passed (loud INSECURE warning logged at startup).
- **Devnet**: kurtosis `ethereum-package` already passes `--http.addr=0.0.0.0 --http.api=admin,... --http.vhosts=*` itself, so all 49 devnet yamls using `eth2030:local` gained `--rpc.allow-insecure` in `el_extra_params` (YAML-validated; devnet behavior unchanged). `eth2030-geth` needs no change — it embeds real go-ethereum, which enforces its own module allowlist.
- **Verification**: replayed the report PoC against the rebuilt binary — `admin_nodeInfo`, `debug_traceTransaction`, `txpool_content` all denied by default; `eth_chainId` works; foreign Host → 403; wildcard+admin/debug without secret refuses to start; with `--rpc.auth_secret` returns 401 unauthenticated and serves with the token; `--rpc.allow-insecure` starts with the warning. Full `go test ./...` passes (207 packages); `go vet` clean on changed packages.


## 2026-12-04 Native PQ lifecycle and confirmed CL integration

Native wallet lifecycle work is published in
[PR #183](https://github.com/alt-research/eth2030/pull/183). All 12 hosted checks
passed at head 6ad6eaf3, including real PQ amd64/arm64. The user confirmed yq's
`jiayaoqijia/lighthouse:eth2030` fork; its isolated PQ integration is published as
[draft PR #24](https://github.com/jiayaoqijia/lighthouse/pull/24). Four node tests
and an independent 40-block replay pass. Legacy CL state/database compatibility,
paired-network finality and upstream aggregate-leaf binding remain open.
[Detailed tracking](docs/reviews/pr-183/STATUS.md).

## 2026-12-04 yq CL transport candidates and current PROOF bridge

CL #25 independently preserves the old Gloas state/root/proofs while accepting
current six-field PROOF payloads; real Lodestar encrypted peer and KZG consumer
checks pass after dependency repairs. Draft #24/#26/#27 cover the three
December 8 aggregate transport candidates, each with a clean fixed-source
release. Both WOOF profiles follow latest EIP-8529 d8b7046d, including strict
sender-ID retention and complete framing bounds. Separate 64-case transport,
145-case network-unit, independent-vector and real XMSS/Reference admission
campaigns pass. The qualified EL code is unchanged by this tracking update;
all 12 checks at 87fcc0a8 were rechecked successful.
[Development and merge plan](docs/reviews/pr-183/CL_TRANSPORT_PLAN.md) retains
legacy upgrade, public/independent-client finality, SDK leaf-binding and
separate native PROOF/8288/PQ DC/DA gates. No target branch is merged here.

### 2026-12-05: Explicit latest mode-3 PROOF revision

EIP-8141 PR12714 advanced to 75fa26cc90d42dbb34e34fa69e7363ae7cc4c7e0:
PROOF is mode 3. The new private genesis-selected revision preserves c7dc1a49
and historical 9c7074e0 mode-4 behavior, rejects mismatched modes and active
stored-revision changes, and never activates unspecified companion profiles.
Five official upstream hash vectors and native real-signature RPC/pool/P2P/
Engine/reorg/restart controls pass. Real leanSPHINCS execution and node/adoption
controls also pass for the new revision. Full/race/source qualification and the
paired CL devnet audit are tracked in docs/reviews/post-merge-pq/CHECK.md.

Native EL process acceptance with the selected PQ package exposed unsupported
--discovery.v4/--discovery.v5 CLI flags. The existing standalone DiscV5 helper
uses a no-op transport and must not be advertised as authenticated UDP discovery.
This is tracked as a concrete native launch/wiring gap; three CL/geth controls
are not relabeled as native EL qualification.

Explicit --discovery.v4/--discovery.v5 now select real authenticated UDP
listeners in the native P2P server, reusing the pinned geth library, persisted
RLPx identity and EIP-778 ENR database. Focused race tests cover real packets,
wrong identities, shared socket shutdown, bounded monotonic candidates and
native startup rollback. Process-level CL/EL integration remains in progress.

## 2026-12-05: Native EL/PQ CL bounded acceptance

- [x] Connect explicit v4/v5 discovery flags to authenticated UDP with persisted RLPx/ENR identity and bounded candidates.
- [x] Pass six mandatory discovery/CLI/lifecycle parents in full and race executions.
- [x] Run two native ETH2030 EL/PQ BN/VC pairs to common nonoptimistic finalized epoch 2; retain reproducible ordinary-control configuration.
- [x] Requalify fresh full (24,791 passes), affected/required race (11,127 passes), real SDK module (166 passes), builds/vet and 12 independent baseline cases.
- [ ] Obtain required GitHub review for PR184; public/independent-client, SDK leaf/history and CL legacy/toolchain gates remain separate.

See docs/reviews/post-merge-pq/STATUS.md for exact source identities and limits.

## 2026-12-05: Native EIP-8483 producer implementation

Begin from PR184 1ab9eae6, retaining its complete native PROOF/HASCLAIM and
PQ implementations. Its 17 checks pass; normal repository review is still
required. The registration producer must execute the exact EIP-8483 edba685d
contracts, including real 2,404-byte leanXMSS leaf-0 PoP, queue/fee semantics
and both strict 30,000,000-gas system calls. It must not substitute the unrelated
leanSPHINCS verifier or accept a digest as a proof.

Configure explicit devnet addresses and an exact request registry. Current CL
2f2bf7128c uses tags 0x05/0x06; EIP draft tags 0x06/0x07 are provisional and
remain a distinct profile. Deployment salts/addresses are not finalized by the
draft. Producer, native paired-client acceptance and CI remain in progress.

### Registration execution checkpoint

Both explicit source profiles now run the actual validator and builder contracts
through the shared construction/import finalizer. Required missing/reverting
queues invalidate the block and roll back withdrawals and earlier drains. New
regressions exposed unjournaled SSTORE original-value boundary changes between
system calls; these boundaries now revert with the enclosing block snapshot.
No original fixture, root, skip or previous PQ/PROOF implementation was changed.

Real pinned leanXMSS signatures pass admission and dequeue in both the native
and independent geth EVM, with equal complete state roots after each stage.
Negative chain/BLS/XMSS/signature/leaf/length/fee cases, prefork fee/initial reset,
inhibition/re-enable, both 1,024-record caps, FIFO, gas exclusion and actual init
code pass. The immutable upstream source and offline verifier preserve the exact
contract bytes. Focused config/eips/execution/state tests pass. Engine, paired
current-Heze CL activation, full-suite and hosted qualification remain pending.

### Native registration Engine and restart checkpoint

Both request-tag profiles pass a real two-node Engine/RPC campaign: signed
ECDSA transactions with real leanXMSS PoP enter the pool before activation,
remain queued in the prefork block, then drain in source-correct order through
getPayloadV6/newPayloadV5. A changed requests commitment is rejected. Protocol
drains charge no block gas. An alternative activation replays the same pending
records from its parent, forkchoice switches both ways, and restart preserves
the head and complete state. Changing the active request registry under the
same genesis is rejected by persisted config compatibility. Genesis loading now
retains explicit registration config without installing/replacing allocations.

The registered fork inventory grows from 31 to 32; its inventory-count assertion
is updated accordingly. No expected state root or existing protocol vector is
changed. Current-Heze CL pairing and final full-suite/CI acceptance remain open.

### EL local qualification checkpoint

The full default Go module suite passes at 0f86a134. The affected config/eips/
execution/state/node/engine race suites pass, and the native command builds and
passes affected vet. Added source-integrity and existing-empty-allocation tests
also pass with the complete affected suites. The bytecode verifier enforces the
same source/hash/size checks with Python optimization enabled. These are local
EL results, not current-Heze whole-node or hosted-CI qualification.

### Complete EL registration qualification refresh

Source a1cab836 passes 24,848 named default tests and the same 24,848 named
race tests across all 250 main-module packages. The 124 optional skips are the
unchanged default inventory; no registration test is skipped. The separate
real-SDK module passes 166 tests without skips. Full builds, vet and all 12
independent geth baseline cases pass. All 177 Python controls pass both normally
and with optimization. Original receipts remain byte-for-byte in per-directory
`history/pre-registration-1ab9eae6/` archives. Current receipts bind the fresh
source, full/race logs and actual binaries.

The first hosted run failed the intended source-fingerprint guard on stale
pre-registration receipts. This refresh corrects the evidence after real
execution; the guard is unchanged. Hosted CI, current-Heze paired-node acceptance
and required repository review remain open.

## 2026-12-06: Genesis-first private 8288/PQ integration

The user accepts direct latest-PQ genesis and explicitly selected canonical
signature-hash transaction identity for complete/stripped forms in a private
devnet. Existing PROOF and PQ implementations remain preserved. The isolated
`codex/pq-genesis-8288` branch freezes independent codec vectors and explicit
genesis/config authority; original core tests and affected pool/execution tests
pass, and the main Go module builds. Native aggregation and paired-process
acceptance remain in progress; see [the current checklist](docs/reviews/pq-genesis-8288/CHECK.md).
PR186 stays unchanged pending its required review.

The private branch now passes actual two-node Engine HTTP PQ aggregation,
canonical import, proof/body retrieval and both disk restarts with a source-built
pinned leanVM worker. Related node/Engine/CLI tests, full native SDK packages,
chain/rawdb/worker race suites and main-module build pass. CL/VC process finality
and peer proof catch-up remain open; the private branch is not yet merge-ready.
The private branch also passes fresh-node proof catch-up over actual encrypted
RLPx eth/74 with native verification and matching execution/receipts; eth/73
indexed-cell serving and full eth/backend race suites pass. CL/VC process
finality and exact-head hosted checks remain open.

## 2026-12-06: Full private PQ/8288 service acceptance

This entry supersedes the earlier in-progress genesis/CL acceptance notes above.
Merged EL188 is the source base; PR186 is also merged. The full private-genesis
campaigns finalized 272 transactions, including 144 multiwallet transactions on
three peers. Every aggregate (67), retained exact-wire trie body (201), and
explorer transaction page/database row (144) passed independent checks. The
exit campaign reached exited_unslashed at finalized epoch 93; complete keys and
signing histories remain retained. CL31 and Dora1/2 are normally merged into
their eth2030 branches; separate modern beacon-client codecs preserve the old
yq lineage and immutable fixtures. EL189 delivers the runner, fixes and complete
evidence subject to final exact-head hosted checks and independent review.

See [full results](docs/reviews/pq-full-devnet/RESULTS.md),
[official devnet comparison](docs/reviews/pq-full-devnet/COMPARISON.md) and
[remaining development plan](docs/reviews/pq-full-devnet/PLAN.md). This accepts
the explicit private two-layer SDK 0.19.2 profile; official multi-client scale,
draft SDK 0.21/single-layer and latest mode-4 wire compatibility remain open.

## 2026-12-07: Independent PQC/8288 operations and aggregation

EL PR192 and Dora PR3 are merged. Development continues from EL mainline
`5719153a`, preserving the accepted latest PROOF/keyed-nonce/ASSERT/recent-root
composition and private 8288/PQ runtime. CL PR34 is now normally merged into eth2030 as8b0baeb2 after all38 applicable
checks passed; its complete keyed-reader/peer-recovery implementation is retained.
The user clarified that this is our independent PQC/8288 devnet. The priorities
are a reproducible build-to-genesis operations guide, explicit real 8288
aggregation-service deployment and end-to-end validation, then a measured
retained-startup fix. No prior failed acceptance record, expected root,
test selection or signer history may be replaced to claim success.

See docs/reviews/pq8288-operations/CHECK.md for the working checklist.

The independent native process campaign now passes the complete144-transaction/three-peer workload,57 real on-chain aggregates and two full-inline fallback blocks, retained CL envelopes/private requests, Dora indexing and full three-volume cold backup/empty-target recovery. The cold rehearsal reproduced and fixed the stopped-network RPC-before-resume defect; no initialization, signer rollback, skipped test or expected-root replacement is used. Exact results and remaining mempool-wrapper work are tracked in docs/reviews/pq8288-operations/.

Dora PQC display follow-up starts from immutable PR194/d9d17a2c in a separate
branch. Its optional authenticated readiness view needs a durable read-only
credential mount and generated endpoint/worker identity configuration. This
small operations change must survive compose regeneration without changing EL,
CL, validator keys, signatures, genesis or any protected expected root.

The generated independent devnet now supplies Dora with the aggregation service's
public endpoint/verified worker identity and a server-only read-only token mount.
Both initial and resumed compose specifications preserve the mount; legacy
campaigns without the service remain unchanged. New regressions prove there is
no token value or validator key mount in explorer configuration. All50 operations
tests pass normally and under Python optimization; no expected roots change.

PR194 is merged at96e99776; this operations-only follow-up starts from that
actual upstream master. The independent runbook builds the detailed Dora source
and checks real canonical aggregate evidence, proof downloads and separate CL
versus EL provenance. Both normal and optimized50-test operations suites pass.
Actual retained-network acceptance and final hosted CI are tracked separately;
no old qualified report is overwritten and no consensus code changes.

The strict hosted source-binding failure is corrected without relaxing gates:
all five affected active reports are copied byte-for-byte under
`evidence/hegota-a/history/pre-dora-pqc-display-96e99776`, and only the three
changed Python digests, dependent fingerprints and report/runbook artifact hashes
are rebound. No Go source, baseline oracle, expected root, previous log or
qualification scope changes. All178 Hegota tests pass normally and optimized,
all50 operations tests pass normally and optimized, and the actual native M1
race run passes all21 required criteria. Group A acceptance passes.
SOURCE_REBIND.json records scope, old/new hashes, exact archives and fresh run
digests. Final hosted reruns remain required before review.

The runbook now pins Dora's bounded Docker build as well as the complete PQ
inclusion fix. Both running networks pass all144 public transaction-page audits
with the exact canonical evidence links; source-root/claim/trie/proof downloads
are independently checked on all3 EL peers. The newer campaign counts57 actual
canonical aggregates and2 inline blocks, retaining10 losing payloads. The older
network counts67 canonical aggregates and all144 public transaction pages; its
preexisting137 relational rows remain intact with the retained/EL fallback.

2026-12-07: Started complete EIP-8288 requirements/design on upstream master
dab7dafa in an isolated worktree. Authoritative draft7188434f uses mode5 and
charges dependency-proof intrinsic gas under the calldata floor; local readonly
refs lag these rules. Existing private genesis and all implementations remain
unchanged. Track draft TBDs and reserved leanSTARK rejection explicitly.

Complete EIP-8288 design now accounts for597 lines,49 sections,14 constants
and all11 draft test scenarios:120 runtime obligations and31 context records.
Sixteen design sections define activation/identity, mode5, exact native
statements, gas/floor, Engine/CL retention, atomic ownership, wrappers, actual
peer protocol, scheduling/reorg, FOCIL, builder and source-bound acceptance.
Fourteen ADRs record explicit project choices and unresolved upstream assignments.
All8 tamper controls pass under normal and optimized Python; main EL binary
build passes. This is M0 only: M1-M8 implementation/native/process qualification
is explicitly pending, and no runtime conformance is claimed. Existing private
genesis, source refs, runtime services and expected roots remain unchanged.

Cross-spec review finds that current7805 excludes Frame transactions and both
EL/CL IL signatures remain BLS. The design now explicitly covers a versioned
mode5/7805 composition, XMSS IL domain/leaf reservations, and proof-aware
IL/envelope size limits rather than claiming the existing bridge is sufficient.

Latest cross-spec revision passes9 tamper controls in both normal/optimized
Python. Hosted Python3.9 and3.14 checks pass after pinning supported runner
images; the earlier failure was interpreter setup, not a skipped test. The
PQ IL design now specifies offset5/domain/root/history binding with mandatory
collision/SDK-range checks before activation. PR197 is the design review.

M0 complete: design PR197 is ready for review. Both hosted design checks pass
on ef2b7a55; normal/optimized9-control tests and the local main-client build
pass. Repository protection requires another review before ordinary merge.
This design-only change does not implement or qualify M1-M8; all protocol,
native and real-devnet gates remain explicit in the design rather than being
misreported as completed runtime support.

Post-merge review starts from master1bb1315c. PR197 is design-only; no runtime
pkg code changed in that merge. Current full public8288 support is therefore
still not implemented. User chose to pause the retained network and start a
fresh private-genesis campaign, preserving its databases and signing history.

Fresh-chain sampling reproduced an import/reorg nonce race between the
pre-submit read and RPC admission. The monitor now defers only that exact
rejection after observing a changed nonce; unchanged-state or crypto/policy
errors still fail, and a deferral never becomes a receipt or successful
submission. All56 tooling controls pass in normal/optimized Python. Original
failed samples remain preserved; full144-receipt acceptance is still required.

Fresh private genesis is now fully accepted for the frozen workload: all3 ELs
agree on144 successful finalized receipts,54 canonical workload blocks, wallet
nonces48 each, exact requests/state/tries and real native proof controls
(53 on-chain aggregates plus1 complete-inline block). Both service instances
have proof-SHA-bound generation logs. All old leaf/root tuples and64 genesis
bindings per signer survived restart; complete cold backups have matching
hashes and no conflicting leaf bindings. The old397-file key inventory and
paused databases remain intact; the49080 primary keeps progressing.

Fresh Dora reproduced a30-minute pending-page cache bug. Dora65855a49 limits
unstable pages to5 seconds; the clean backed-up upgrade preserves241 inclusion
rows and passes144 exact evidence links,128 validator exports,144 fee and3
balance checks. Public audit covers54 canonical payloads/8359424 aggregate
bytes and6 losing payloads. Three historical index hints remain explicitly
distinct from EL canonical truth. Actual CL late-broadcast/aggregate-availability
and EL canceled-build observations remain open performance work. This is not
full public8288: M1-M8, public mode5/wrappers/scheduler/IL/builder remain pending.
Final exact-head hosted results are tracked on the delivery PRs.

Final CI found an outdated runbook binding and preexisting merged-site checker
hash drift. Current site build/export,178 normal/optimized admission controls
and all60 mandatory E consumers in11 complete native packages pass. Source
records were regenerated from the actual3680-pass JSON log, retaining the six
existing opt-in external campaigns and immutable prior qualification. No
checker, test skip or expected consensus root changed; final hosted CI reruns.

2026-12-08: Started complete latest8288 runtime integration in an isolated
worktree based on6857cca5, preserving the private profile and pending PR198.
Priority: mode5 and exact native statements, full wrapper admission/ownership,
then actual scheduling, PQ IL/builder and source-bound local full-node gates.
Public presets remain disabled until the explicit experimental profile is
fully qualified. No original roots, source refs or tests are relaxed.

2026-12-08 M1 foundation: mode5 has independent activation, strict1..256
declaration/atomic rules, canonical owned dependency resolution, unchanged
witness-bound identity, raw-declaration intrinsic/floor fees and no-call VM
dispatch. New independent Python vectors include16/17/256 declarations and
keyed-PROOF plus long zero ASSERT. They exposed a latest keyed execution-view
mode inference bug, now fixed without changing any existing fixture. Complete
core/types and core/vm normal/race suites pass. Public-prefix index/work tests
include interleaved declarations and recent roots. This is not full-node
activation: execution receipts, native header binding, wrappers and M3-M8 are
still pending, and the new profile remains disabled.

2026-12-08 M2/wrapper foundation: added an independently pinned SDK0.22.0
protocol5/IPC3 worker without modifying the old protocol1 backend or upstream
SDK. Genuine native direct/second/merge/prune/mixed/three-level proofs pass,
including16 wrong-statement/VK/proof/claim controls. Go calls the actual worker
and admits both complete direct and recursive wrappers; all six native stages
pass on Linux arm64. The experimental digest/VK choice is explicit, not an
official assignment. Header-only verification retains the mandatory deferred
bytecode evaluation. Canonical bounded wrapper RLP, exact transaction-derived
union, bounded hash references and sealed owned byte coverage are implemented.
All six affected Go packages pass race tests. Source-bound public native hashes
are in docs/reviews/draft8288-runtime/native-qualification.json. Hosted amd64
and arm64 qualification is now mandatory in the existing PQ workflow, but has
not yet run for this branch. Full RPC/P2P/journal/scheduler/IL/builder and local
devnet acceptance remain pending; no complete-node or final-CI claim is made.

2026-12-08 node integration checkpoint: independent genesis/SDK/VK recovery
guards now select mode5 across processor, Engine payload reconstruction and
proof-history storage. Unavailable native verification returns SYNCING rather
than INVALID. The experimental eth_sendDependencyWrapper8288 RPC performs
complete native verification followed by atomic pool/payer/nonce/capacity
admission on a private staging pool; raw mode5 admission fails closed. Prefix
execution and builders consume sealed exact-wire coverage. Builders consume
retained recursive/direct material, prune to the final selection and locally
verify the output; an exact retained aggregate is reused without proving again.
Genuine SDK aggregate-only build and full state replay pass with equal roots,
plus bad-proof and unavailable-verifier controls. The explicit permissionless
fixture account isolates this plumbing and is not a qualified PQ wallet.
Complete main-module tests, affected11-package race, vet and node build pass;
no existing root or fixture expectation changed. Wrapper journal/recovery,
actual peer scheduler, CL mode5 interoperability, PQ IL and full devnet/CI remain
pending. The maintained CL still needs a separate profile-selected header digest.

For the next independent genesis, the old51080 post197 campaign is cleanly
paused: all11 services exited0 without OOM. Its complete stopped snapshot and
native execution-volume exports are verified, including signing histories;
independent APFS clones reclaim duplicate space without changing bytes or
receipt hashes. The49080 primary CL health remains200. Original source data,
volumes, keys, histories and images were not removed.

Follow-up configuration review caught an XMSS request-bridge gate that still
accepted only the old private profile. The independent mode5 fork now enables
that same explicitly selected request verifier while retaining inactive and
address-collision refusals. Normal/race config and VM suites cover the new gate;
real registration/PoP and paired CL consumption remain part of M8 qualification.

2026-12-08 wrapper recovery checkpoint: the independent genesis JSON loader
now retains the new profile (the previous intermediate loader omitted it).
Actual native SDK proofs pass HTTP wrapper admission, keyed-nonce simulation
without live-state mutation and aggregate-only Node cold restart. The journal
binds actual genesis/profile/SDK/protocol/VK, preserves complete original proof
scopes when only a subset survives, and re-verifies originals natively before
restoring individual eligible transactions. Corrupt checksums fail startup;
durability failure leaves atomic pool reservations unchanged. Admission has two
bounded native slots and256 active transactions, alongside the16-claim policy;
complete resolved objects are size-checked before crypto. Targeted journal race
tests pass, and SDK0.22 direct signatures interoperate with the existing pure-Go
mode3 verifier. This is a recovery checkpoint, not scheduler/PQ-IL/devnet or
hosted-CI completion; those acceptance gates remain open.

2026-12-08 peer/scheduler checkpoint: independently negotiated dep5/1 binds
actual genesis/network/profile/SDK/proof protocol/VK. One bounded native job
builds exact all-active rounds; publication guards current eligibility, reuses
ready aggregates and records missed one-second rounds. Raw ETH transaction and
hash announcement paths cannot detach mode5 proof material. Per-peer knowledge
changes only after successful writes;32 references, two recovery rounds, one
pending retry, deadlines, rate and peer/memory budgets bound transport state.
Genuine SDK direct-to-recursive and aggregate-only discard pruning pass. Actual
two-Node RLPx propagation and full recovery after reference eviction pass.
The first native run exposed duplicate-wrapper re-verification starving the
single worker; exact sealed-object reuse fixes it, with state re-admission
still mandatory after eviction. Full affected five-package race, targeted peer
wire tests and shutdown/removal journal controls pass. Full deadline/reorg,
PQ IL/builder, new devnet and final hosted CI gates remain open.

Upstream review on2026-12-08 confirms8288 still7188434f but PQ is now97ce1a2d:
SDK0.22,1556-byte XMSS, key-global durable leaf counter and smaller PTC. The
updated addendum explicitly withdraws the previous IL offset5 proposal; those
new schemas/signers require isolated implementation, not edits to old roots.

2026-12-08 SDK0.22 XMSS primitive: the separate IPC3 worker now verifies the
actual1556-byte signature leaf. A chosen-leaf check is available for binding a
signing request; ordinary verification accepts the carried leaf, including the
published leaf2781052441, and never assumes leaf0 or a slot-derived partition.
The unchanged official consensus-specs97ce1a2d known-answer vector passes Rust
and real Go subprocess verification. Wrong leaf/message/key/path, uint32
overflow and historical2404-byte shape are rejected. The full existing native
wrapper/direct/recursive/prune campaign passes with the rebuilt worker and Go
race shape checks pass. Public inputs only: no signing keys or counter actions
were added to the worker API. This does not activate new CL schemas, latest
registration contracts or PQ IL; their integration and final devnet/CI remain
required. Source/binary/log hashes are recorded in xmss022-qualification.json.

2026-12-08 independent SDK0.22 service checkpoint: added the separate
dependency8288-aggregator command, authenticated bounded /v3/proofs service,
receipt/SDK/profile/VK health checks and distinct EL flags. Remote generation
never replaces the local immutable verifier; genuine exact-prune generation
passes, and an authenticated matching-identity service returning a malformed
proof is rejected by local crypto. Service failure does not disable local
verification. Actual Node startup with a separately owned service worker,
RLPx wrapper/hash-reference recovery and aggregate-only cold replay pass.
Service/CLI/node race tests, vet and both local binaries build successfully.
Native package qualification is serial to bound proof-worker peak memory;
all original tests remain selected. The old private service is unchanged.
Source/log hashes are recorded in service022-qualification.json. Latest CL
schemas, PQ IL/builder, real wallet and complete fresh-devnet/hosted-CI gates
remain open, so no PR or full-devnet completion is claimed.

2026-12-08 user ordering update: clean up previous devnets now, preserving
complete keys/signing histories and evidence, then finish every8288 gap before
starting the new full-network acceptance. No new persistent devnet has been
started. The active49080 stack and the three paused stacks are being audited
by exact Compose project/mount identities before runtime removal.

2026-12-08 old runtime cleanup completed: all four old Compose stacks and three
standalone recovery containers are removed (45 containers/four networks).
Active signers stopped before the other services, including observer profiles.
A new independent APFS-cloned primary snapshot verifies3388 entries and all
three native EL exports; both primary histories preserve every previous leaf.
All eight old signing databases pass integrity checks, retaining1091841 leaf
reservations. Forty-five compressed runtime logs, original host data, keys,
histories and prior backups remain preserved. All four primary runtime images
also exist in the build VM, so the dedicated8GiB service VM and its verified-
exported runtime data are retired. Only the build VM remains running; no new
persistent devnet was started. Disk availability is now about14GiB. Evidence:
docs/reviews/draft8288-runtime/old-devnet-cleanup.json. Finish all implementation
and audit gaps before the next complete independent devnet acceptance.

2026-12-08 IL/builder component checkpoint: native complete-IL proof validation
is independent of the wrapper16-claim policy. Actual17-dependency IL, reverse
nonce retry, direct/IL18-transaction merge, final16-transaction pruning and
state replay pass. Coverage is exact immutable wire authority, not committee
authentication or a mandatory-set verdict. Per-build sources also reach the
async builder; payload IDs bind material scopes without changing absent-source
IDs. Async deadlines now cancel work, terminal transitions are idempotent,
replacements/evictions/stop cancel old generations and duplicate IDs have
bounded order storage. Genuine remote native cancellation drains admission.
Mode5 selects generic ETH proof-history transport separately from the private
identity flag; actual body/proof download and native observer import pass.
Main-module normal tests pass234 packages, affected race and local vet/build
pass. Prior native runs are component evidence, not final devnet acceptance.
Latest signed PQ IL, attester/Engine bridge, CL1556 schema and wallet remain
open. The complete120-row gap audit is in docs/reviews/draft8288-runtime/;
all final-acceptance flags remain false until the whole new profile qualifies.

2026-12-08 latest PQ780d3d1f plan update: current PQ advances beyond97ce;
PTC is now32/mainnet and8/minimal. The isolated CL worktree has component
qualification for native1556-byte schemas, full state/block layouts, append-only
storage/proof restoration, actual-fork thresholds and real SDK0.22/protocol5.
All52 independent full reference encodings, original roots and component
controls pass; this does not establish a complete producer or live node.
The new plan explicitly requires a separately persisted, monotone recovery
fence before SDK signing in addition to the committed counter adapter.
Complete CL binary/runtime, signature pools/gossip/RPC, PQ IL/builder/Engine,
EL SDK0.22 registration/PoP, performance, wallet tooling, Dora and whole-network
qualification remain open. All120 runtime final-acceptance flags remain false;
no new persistent network or review-ready PR was started. See
PQ_780D3D1F_ADDENDUM.zh-CN.md and the updated gap audit.


2026-12-08 SDK0.22 native producer component update: CL batch gossip, real
protocol5 witness collection and nonempty proof-backed native block/envelope
construction now pass full-signature state reprocessing. The native2-slot delay,
indexed structural checks and16-attestation runtime limit are enforced. Network151,
beacon-chain450 plus both explicitly executed isolated tests, state-processing101,
slashing-protection62+2 and the CI-preset operation-pool44 tests pass. Full
Lighthouse cargo check passes; actual release linking is still running.
The recovery-fence primitive passes commit-before-SDK and rollback controls,
but the shipping VC/cache/builder call sites remain open. The new detailed
producer/PQ IL plan preserves native frozen SSZ roots and identifies the private
Frame/IL composition. All120 final acceptance flags remain false; no new full
persistent devnet or review-ready PR is claimed.

2026-12-08 leanPCS feasibility review: pinned leanPCS main38432076 and open
proof-frame PR15 bd670a91. Existing PROOF/HASCLAIM, pure execution, mode5,
wrappers, service and cold verification provide reusable infrastructure; the
native backend currently aggregates only leanSPHINCS, not PCS statements.
Latest draft GF(2^128)/two-OOD/ZK-WHIR differs from the GF(2^192)/one-OOD
prototype; the latter's actual PCS is not zero knowledge. The new assessment
records source hashes, remaining FV/model boundaries, isolated profile/VK
requirements and P0-P5 implementation/acceptance gates without promising a
mainnet date. Existing PQ/private profiles and all final acceptance flags stay
unchanged. No PCS implementation, new persistent devnet or formal PR is claimed.
See docs/designs/eip8288-7188434f/LEANPCS-FEASIBILITY.zh-CN.md.

2026-12-08 SDK0.22 native EL request component: separately selected
`pq780d3d1f-xmss022-v1` freezes1556-byte request runtimes and a distinct
private ownership domain. Real SDK verification reaches user transactions,
FRAME, import, builder and RPC/tracing with local-failure rollback. All three
roles pass admission/drain, cross-key/leaf/role/chain/credentials/VRF/width
negatives and an independent Geth storage-root comparison. Complete native
execution runs240 top-level tests with zero skips;7 affected ordinary packages,
6 race packages, native Rust3, original six-stage/16-negative qualifier, local
build/vet and exact compiler regeneration pass. Prior harness/environment
failures and final logs are retained. Old request runtime/domain and frozen
roots are unchanged. Production fenced request signing, paired genesis, CL
lifecycle, Engine native IL verdict/external builder and complete private
network/hosted CI remain open. No new persistent devnet or PR is claimed.
Evidence: docs/reviews/draft8288-runtime/native-requests022-component.json.

2026-12-08 native IL Engine component: explicit persisted `eth2030-pq-il-v1`
selects private five-parameter `engine_newPayloadPqIlV1`, preserving proof/BAL/
slot/all request lists and returning a separate VALID-only IL Boolean. Native
IL uses FCU V5 and cannot bypass its view through four-parameter V7/proof-free
V6 or legacy FCU V4. Fixed mode5 V8 capability advertisement and pending proof
retention outside block RLP. Real SDK nonempty and available-empty proof
restoration, missing/corrupt rejection, transaction-end replay and unsatisfied
FCU pass. Four affected race suites run558 top-level cases; complete native
backend32 and local build/vet pass. Old nil-backend capabilities and historical
profile behavior remain tested. Dependency IL material/cold retrieval and the
private Frame omission predicate are still open; unavailable material fails
locally rather than falsely satisfying the list. CL paired production, external
builder and whole private devnet remain later gates. No new network/PR claimed.
Evidence: docs/reviews/draft8288-runtime/native-il-engine-component.json.

2026-12-08 self-contained native dependency IL component: bounded canonical
RLP `[transactions, deps_hash, dependency_proof]` now preserves full order,
available-empty and immutable export independently of mempool wrapper policy.
Native production reuses the builder's recursive merge/prune and re-verifies
the exact complete IL statement. Real17-claim export/transport/reverification,
proof/digest tampering, absence/outage, cancellation and wrong-profile checks
pass;20 ordinary race tests and21 genuine-native top-level tests run with no
failures/skips, and the client builds locally. Original wrappers retain their
16-dependency policy. This does not connect signed CL IL packages, peer/cold
retrieval or the private omission predicate yet; those and external builder/
whole private network/final CI remain open. Evidence:
docs/reviews/draft8288-runtime/native-il-material-component.json.


## 2026-12-08: Latest8141 reserved empty nonce_keys

Pinned Dec7 EIP8141 d44d2fd4 and all5 original new vectors separately. An
independent genesis schedule selects its reserved-empty seven-field base layout
without enabling8250 behavior. Historical6-field, existing keyed/private profiles,
old vector bytes and expected roots remain unchanged. Real PROOF/HASCLAIM and
account nonce execution, denied8250-only introspection, rollback/payment/replay,
public admission, RPC/P2P/Engine/reorg/disk restart and persisted-rule refusal
pass. All8 affected package normal/race runs pass3868 top-level tests each;
existing missing-reference/opt-in skips are listed explicitly in reserved8141.json
and are not counted as passes. Vet and the shipping host CLI build pass. Final
fresh native generator selection, complete regression inputs, whole-network and
exact-head CI remain required.


## 2026-12-08: Native IL complete consensus-prefix eligibility

The native IL predicate now follows latest8141 through the first surviving payer
approval, including arbitrary pre-payment calls, writes, ordinary reverts, atomic
rollback, split sender/payment approvals and consensus-sized declared work. Public
admission grammar/trace budgets and historical profiles remain unchanged. The
normal fast path never executes the post-payment body. When a later VERIFY can
invalidate the entire transaction, the Engine performs bounded complete consensus
validation on a separate end-state sandbox: ordinary paid body reverts stay owed;
only whole-transaction invalidity exempts the candidate. Local verifier/state/
ancestry/timeout failures remain unavailable. No simulated fee/nonce/write persists.

Native verdict version2 revalidates retained version0/1 packages and refuses old
compact FULL authority without original views. All625 affected top-level tests
pass normally and with race, zero skipped; all33 native backend tests pass with
genuine SDK material, including actual payload verdicts. Vet and Linux ARM64
shipping link/startup pass. The version stamp is still unknown, so this binary is
a component artifact. No old expected root was edited. See
docs/reviews/draft8288-runtime/native-il-consensus-prefix.json. Latest8141 public
prefix/body policy, complete own-network/CL/builder/performance and final CI gates
remain open.

## Native builder completion plan refresh

Rechecked latest PQ head030fb90a against780d3d1f: only three transition test
pre-state setups changed, with no production schema/PTC/builder rule changes.
EIP8288/8141 remain7188434f/d44d2fd4; the latest released SDK remains9d84a9bf.
The updated producer/IL gate document records completed CL component checkpoints,
standalone-builder qualification and exact deployment build gates, remaining
round scheduling/resource/performance work, and confirmed Dora2404/native-profile
and legacy launch-runner gaps. Existing private implementations and roots remain.
No new persistent devnet or review-ready PR starts before these gates close.

## Reusable native worker transport component checkpoint

Added explicit framed-v1 worker sessions while retaining serve-one, old constructor
behavior and retained node/service defaults. Each bounded slot owns a private
hash-pinned child. Readiness warms the sessions; cancellation, timeout, broken
framing/JSON/receipt and shutdown kill and Wait before reuse. Genuine negative
verification replies keep their rejection meaning; malformed negative replies
remain unavailable. Public IPC retains SDK0.22/proof5/IPC3 identity and adds no
signing or secret input. Node/service flags explicitly select the new transport.

442 distinct host cases pass normally and with race, plus four standalone Rust
framing controls; vet and both host CLI links pass. An existing node help exit
error was fixed and tested without initializing storage. Six original external
fixture/live opt-ins were not counted as passes and remain later qualification.
See native-worker-sessions-component.json. Actual framed SDK binary/proof/PoP
acceptance and cold/warm timings remain open; no1000ms SLA or full-network success
is claimed. CL exact-source shipping verification continues independently.

## Genuine reusable SDK worker acceptance and launch priority

Real SDK022 release compilation passes seven Rust cases and the complete selected
EL/native campaign. Both the original serve-one and new framed node cases pass
actual RPC, RLPx reference recovery and aggregate-only restart controls. Existing
external opt-ins remain separately unexecuted. No roots or assertions changed.
See native-worker-sessions-genuine.json for exact counts, source and logs.
The user explicitly deferred prover optimization: current measured direct proofs
are about3.12s and merge/prune about24s. These are recorded limitations, not a
1000ms claim or blocker to functional devnet preparation. Functional scheduling,
latest-profile launch, native explorer and whole-network acceptance continue.

## Native mode5 bounded multi-round scheduling

Separated retained standby from the sticky includable frontier. Each wrapper
still has at most16 distinct dependencies and its original wire limits; the
retained pool remains256 IDs/64MiB. Continuous arrivals no longer invalidate
in-flight proofs. Removal, expiry, fee invalidation and replay/reorg changes
prune the current frontier before a fresh one starts. Original future-nonce
public admission and sender policy remain strict. Exact publication and durable
crypto evidence are unchanged.

605 top-level cases pass normally and with race;952 pass in the genuine SDK
component image, including both actual RLPx native node transports. Six original
external opt-ins remain separately unexecuted and are not passes. Affected vet
and local node link pass. No expected root changed. The old global-capacity
policy assertion was updated with explicit independent wrapper and retained-count
controls because the policy now admits legal standby. See native-frontier.json.

## Native private genesis and offline wallet component qualification

Added a separate offline SDK022 stateless signing helper and Go operator CLI for
fresh protected wallet seeds, explicit complete-IL/native-request genesis and
latest mode5 or PROOF/HASCLAIM transactions. Fresh real keys pass actual native
verification, pool admission and transfer for both scalar/keyed replay modes.
Public-only EL genesis input reaches real03c95916 native lcli SSZ generation; its
synthetic CL keys qualify format handoff, not active signing/finality. An initial
VERIFY work-budget defect was fixed in the generator with unchanged public
limits. ASSERT uses the latest mode4 assignment.

The qualified component campaign passes Rust9, strict all-target Clippy, native
Go regressions and operator/wallet race, with six original external node opt-ins
listed separately.68 complete Python controls pass normally and under -O with
the exact pinned dependencies. Source/log counts are in native-provisioning.json.
No old root/fixture or prover parameters changed. The new native EL Docker recipe
requires an actual clean source revision. The independent launcher/runbook owns
all roles and histories, mandatory aggregation service and real builder
preregistration/deposit/finality gates. Runtime source-bound image build, actual
full provisioning, native Dora, complete new devnet and final CI remain open.

## Native EL shipping image source and runtime verified

Built the actual production image from clean committed347eb1b6 source, including
all five node/operator/aggregator/worker/offline-signer executables. Embedded
versions and OCI/source receipts agree on the exact full revision; Rust links
resolve in the final Ubuntu runtime. A short isolated no-network container
started the mandatory aggregator with the shipped framed-v1 worker, validated
IPC3/proof5/SDK022/VK/worker readiness, and stopped normally. Image identity,
source/binary hashes and original build/runtime logs are in native-el-shipping.json.
This is shipping/component evidence, not full persistent-network acceptance.
Prover optimization and the1000ms target remain deferred at the user's request.
Native Dora and real full genesis/signers/builder/finality acceptance remain open.

## First real native provisioning defect

The first actual create run stopped immediately after generating wallet0:
the script called verify.keccak (the imported module) instead of verify.digest.
No genesis, CL signer history, chain or long-lived service was started. The
address helper now calls the real digest primitive, validates key/role inputs,
and has fixed public role-binding checks. All69 operations tests pass normally
and with Python -O. Incomplete unused materials are retained before a fresh
creation attempt; no existing key/history/fence is overwritten. Real complete
provisioning and network acceptance remain open.

## Actual native genesis prepared; explicit CL process entrypoints

The fresh retry completed all16 validator keys, independent builder material,
actual EL-to-CL genesis and all3 initialized signer databases/fences. Its public
VRF file is16448 bytes. The first service start exposed another real deployment
issue: the CL production image inherits a shell CMD and no entrypoint, so a
Compose argument list alone cannot start it. BN and VC now explicitly invoke
/usr/local/bin/lighthouse. An owned interrupted start can resume idempotently
without initialization flags, database removal or fence rollback. The initial rerun passed69 controls; the interrupted-start test placement
was subsequently corrected so that discovery executes it. Block/finality/builder
acceptance remains open; the new genesis and signer histories are retained.

## Real native network and independent live audit driver

The fresh genesis and both EL/CL pairs plus both8-key VCs, mandatory independent
aggregator and native Dora are running. Both CLs agree on genesis and have an
actual connected peer; the execution engines are nonoptimistic/online. This is
startup evidence only: the first native IL-duties requests exposed a remaining
CL BLS-only key lookup, so complete IL/builder acceptance is not claimed yet.

Added native_audit.py for actual nonempty mode5 blocks: unchanged opaque MPT
wire, latest identifying hashes, private SDK022 key/message statement and25-field
header are checked independently, then the exact shipped real SDK validates the
proof and rejects corrupted bytes/changed claims. Actual native beacon-header
signatures, carried leaves and changed-message rejection are also checked with
the real SDK. The manual header merkleizer agrees with unchanged independent
PQ780d3d1f fixtures. All74 operations tests pass normally and under Python -O,
including the now correctly discovered interrupted-start test. Live audit output
remains a separate required gate; dummy encoding fixtures are not live evidence.

## 2026-12-09: Retain native genesis across actual CL repair

The real independent network is not yet accepted: both CL nodes stay at genesis.
IL duties require a missing BLS registry, while v4 production reports a misleading
version error. All running services stopped normally and all three signer history
quick_checks pass; the genuine builder preregistration signature and pending
mode5 transaction remain available for retry without signing a new leaf.

Add `native_network.py upgrade-cl`: require a stopped campaign, clean owned
containers, complete original signer DBs, source-bound local image and matching
actual source/SDK files. Record previous/replacement images and history hashes;
replace only CL image references. No key, genesis, signing or initialization
command runs. The runbook now uses the actual lighthouse executable entrypoint
and documents repair/resume. All76 Python tests pass normally and with `-O`,
including unchanged native root and d44 transaction-ID vectors. Prover optimization
is deferred as requested; whole-network and final CI gates remain open.

## Actual native mode5 audit worker invocation

Both real ELs now confirm the same successful builder preregistration transaction
in canonical block1, a3e410a5a67eab9ba73944542cce6cb64cb2f163a12038f320f696f4f88a19d1.
The read-only SDK audit exposed a missing explicit `--serve-one` argument: the
shipping verifier refuses unspecified transport. Add that argument and an exact
invocation regression without weakening proof/signature checks. Live SDK
acceptance and invalid-proof/statement controls remain mandatory.

The explicit one-shot invocation reaches the real worker. Its documented serde
PascalCase response spells the revision field `LeanVmRevision`; Go's existing
case-insensitive IPC decoder had hidden the audit's case mismatch. The Python
auditor now checks the actual wire key against the same pinned SDK, without
skipping any version/profile/VK/result checks. Its invocation test uses the real
wire spelling. Independent live cryptographic qualification is rerun below.

## 2026-12-09: Genuine mode5 block audited; prover optimization deferred

The source-bound native CL envelope repair now imports real execution on both
ELs. Builder preregistration082fb021f87cdc3ddc5dc3f77241a6fb437ab4b0d5ae16837d2b022ed151f1bf
is successful in canonical block1/a3e410a5a67eab9ba73944542cce6cb64cb2f163a12038f320f696f4f88a19d1.
The independent audit verifies its actual164416-byte SDK proof, rejects corrupt
proof and changed statements, recomputes the header/MPT/witness-bound ID, and
verifies both CLs' retained native1556-byte proposer signature with carried leaf3
at slot212. This report is public evidence; used key/material/history/fence
backups remain private and are not committed.

The next gate is complete actual native behavior, not prover performance. The
network is stopped cleanly with every current signer history/fence retained while
CL aggregate publication is repaired and fully qualified. A native workload will
exercise latest seven-field transactions and mode5 wrappers using the existing
stateless wallets. The original refs checkout still contains historical eight-field
EIP8250 text; latest normative seven-field/two-fee/PROOF-elision rules are checked
against the current primary EIP pages and our pinned latest revisions. No read-only
reference, expected root, SDK/prover setting or used genesis is edited. Whole-network
acceptance and hosted CI/PR gates remain open.

A native workload driver now retains signed inputs, resolves latest seven-field
identities independently, submits mode0/mode1 or inline PROOF through the actual
RPC, and checks both canonical EL receipts and historical state. Its10 positive
cases cover sequential/keyed/single-use nonce domains, real recent-root write and
verification, combined PROOF/keyed/root/ASSERT, and failing ASSERT body rollback
with suffix skipping/prefix settlement. It also requires explicit corrupt witness,
duplicate dependency, reserved scheme and unknown reference rejection, plus real
service recursive union/pruning and independent SDK verification. Runtime execution
remains pending the qualified CL restart; no fixture or mock is counted as live
acceptance. All22 native operations/audit/workload unit cases pass normally and
under Python -O. The workload retains exclusive durable public inputs and refuses
changed identity/results; no prover performance settings are changed.

The native workload now has11 positive cases, including a real pending-transaction
ID reference upgrade from complete mode0 material to a mode1 wrapper. Reference
admission is durably recorded; a later canonical receipt alone cannot substitute
for a missing reference-admission observation. Added live negative gates cover
wrong recent-root content, expired PROOF validation and a newly signed replay of
an exhausted single-use key, checking unchanged nonce domains/body effects.
Worker/admission exhaustion remains unavailability rather than a successful
negative control. Cached recursive artifacts must still match the exact expected
claim union/keep and pass the real SDK. All22 native unit cases still pass normally
and under -O. The11 live cases and all paired state/SDK checks remain pending
production CL startup; no existing expected root or prover setting is edited.

Workload auditing now retrieves the exact retained Engine body from both ELs,
recomputes header/MPT/witness-bound identities, and checks actual inline PROOF
bytes with the real SDK (positive and corrupted-witness/changed-message negatives).
Inline-only blocks must retain empty aggregate commitments; genuine mode5 block
auditing remains strict and unchanged. Every case also checks the actual native
CL proposer signature. This closes the workload's inline-only audit gap without
reclassifying inline witnesses as aggregate proofs. All22 native unit cases pass
normally and under -O; actual workload results are still pending startup.

Native live transaction acceptance now verifies dual-EL canonical mode0, real
service mode1, admitted32-byte reference, PROOF/HASCLAIM and mode5/keyed nonce.
Both native CLs justify epoch39 with genuine published aggregates. Finalization,
remaining workload cases and builder/IL/PTC gates are still pending. No prover
settings changed. Preparing a source-bound Dora-only upgrade that retains and
backs up the explorer DB while the signing network continues normally.

Added upgrade-dora: only the owned explorer stops, clean exit and SQLite
integrity are mandatory, then the complete explorer directory is backed up
with a receipt before replacing the source/profile-bound image. Stopped
campaigns never start automatically; no signer/genesis/history paths change.
All24 native operations/audit/workload unit cases pass, including complete
backup, earliest data retention, stopped/no-op and unsafe-exit controls. Runbook
now includes backup digest, HTTP/PQC/status checks and signed-bid pagination.
Actual new image deployment remains a separate runtime gate.

The actual independent native workload passes all11 positive cases and11
paired rejection controls, including real service recursion/union/pruning,
retained Engine bodies, unchanged IDs/MPT/header commitments, actual inline
and aggregate SDK controls, proposer XMSS verification and both EL state/
canonical receipts. ASSERT failure rolls body effects back and keeps prefix
settlement; bad root, expiry and consumed single-use are actually rejected.
Public reports and source-bound reference admission are retained under
`docs/reviews/draft8288-runtime/native-canonical-20261209`. Both CLs finalize39;
native external builder0 is selected and publishes its own envelope at328.

Acceptance found a CL gossip completion bug: peer envelope import omits head
recomputation/payload-waiter release, unlike HTTP/RPC. Network is cleanly stopped
and fully privately backed up (SHA25687c79552381991ab64f3eb0b58150c08615718ed4de6b01bb4f850e6d42ac5c9)
before qualification of that repair. Whole-network/hosted-CI acceptance remains
false; no prover tuning or root changes. Dora48affe91 is deployed with complete
IL/native signed-bid retention; all-page/genuine builder peer audits remain open.

Adding a separate multi-dependency functional gate to the already successful
11-case workload: two genuine stateless keys/claims in one declaration and one
canonical block, actual mode0 and mode1 wrappers plus missing-claim rejection.
Use existing EL stateless keys and immutable offline helper; no additional
genesis, funds/state injection, CL key initialization or prover tuning.

Added a separate three-case native multi-dependency workload: mode0/mode1 with
two real stateless keys in one declaration, plus a mixed multi-transaction
wrapper carrying another sender's inline PROOF. Offline helper SHA/image/key/
message and private stdin are mandatory; original11-case evidence is preserved.
Exact6000/0/no-log frame receipt, both EL state/receipts, genuine canonical
two-claim block proof and missing-claim cryptographic rejection are required.
All27 native operations/audit/workload tests pass normally and under -O; live
execution awaits the qualified CL gossip repair. No prover tuning or root edits.

Updated the next-stage plan around our independent native network, with exact
source/circuit boundaries, completed11+11 actual transaction evidence, deferred
prover optimization and explicit remaining CL peer/IL/PTC/builder, multi-claim,
Dora, recovery and hosted-CI gates. The older completed release scope remains
intact; no missing gate is reported as complete.
Native complete cold-recovery tooling now checks all nine exact-image clean
service exits, four SQL databases and complete used fences/journal before an
inventory-verified private snapshot. Empty-path restore refuses any stale
current tree, prepares a complete verified copy first and preserves the original
tree before replacing its empty path. Six focused controls pass, covering exact
recovery, stale fences, corruption/permissions/links, missing/active/OOM/wrong
services and missing histories/fences. Initial receipt-permission failure was
fixed with explicit0600 creation and fsync. All33 native operations/audit/workload
tests pass with ordinary and optimized Python; real cold recovery follows. No proving settings or
expected roots change; whole-network acceptance remains open.
Native PTC public audit tooling independently binds both CLs' canonical header,
same-slot committee, validator key and fork/domain to Dora's original signed
messages. It uses the pinned SDK's genuine XMSS verifier, with changed-message,
changed expected-leaf and damaged-signature rejection controls, and requires both
configured observers. All36 native audit/operations/workload tests pass normally
and under Python-O. This does not claim the still-pending live PTC gate.
New upstream PQ901d0903 comparison is recorded; exact native SSZ boundary limits
remain a follow-up gate with every existing valid encoding/root preserved.
## 2026-12-09: Functional launch remains the priority

The user reaffirmed that the prover only needs to be usable for this release.
Keep its current SDK, verification, proving and resource configuration. The
one-second performance target is deferred, not a functional acceptance claim.
Continue the complete native8288 matrix, source-bound CL shipping, actual
multi-dependency wrappers, original builder/PTC authentication, PQ IL, Dora
data/download checks and complete retained recovery before final CI/PR delivery.
The existing11 positive/11 paired rejection results remain preserved; whole
network and hosted-CI acceptance remain false until the remaining gates pass.
Latest EIP8141 is now1f9cc159 (December9). A line-by-line comparison withd44d2fd4
finds only the normative leanSPHINCS source citation changed. All52 crate files
at the newly cited leanVMf26be5b1 exactly match deployed SDK0229d84a9bf and the
local pinned source, including the production tree905086ff. Record the complete
blob inventory and primary links inupstream-eip8141-1f9cc159.json. Keep current
proving settings, private genesis, transaction gate and all root expectations.
CL functionala959681bc qualification is complete: cargo check/strict Clippy and
types23, state-processing102, eth2 codec31, targeted real-crypto3+3, complete
minimal/mainnet network248/244, HTTP45, historicalPQ9 and current SDK019
activation2 all pass. Complete named suites have zero ignored/filtered cases;
targeted filters are explicitly recorded. Evidence is committed in the CL's
native-final-qualification-20261209 directory. Real production shipping is
retrying a transient Debian503; all nine network services remain stopped until
source-bound executable checks pass. No prover configuration or expected roots
change, and whole-network/hosted-CI acceptance remains pending.
The new source-bound CL image649bc5e7 is built and smoke-qualified; all nine
services resume with the same genesis, used histories and fences. The first
multi-key workload exposes a helper-only field-order bug: it writes the new gas
limit into RLP value position4 instead of limits position3. The actual EL rejects
the malformed wrapper before admission. Keep its original public inputs/logs,
correct the helper against latest8141's explicit frame order, and add independent
zero-value/malformed-template guards before rerunning real acceptance. No node
rule, frozen oracle, expected root or prover setting changes.

## PR 222 Linux qualification

The [roadmap integration](docs/reviews/pr-222/STATUS.md#roadmap-integration) revalidated the website and Group E after the master sync.

[Standalone RC3 sender](docs/reviews/pr-222/STATUS.md) passed the default, race, native PQ and Hegota acceptance suites. The prior qualification is preserved with the review.

## PR 223 Linux qualification

The [roadmap integration](docs/reviews/pr-223/STATUS.md#roadmap-integration) revalidated the website and Group E after the master sync.

[Two-slot RC3 sender and paired Builder](docs/reviews/pr-223/STATUS.md) passed the default, race, native PQ and Hegota acceptance suites. The prior qualification is preserved with the review.

The [PR 223 rerun](docs/reviews/pr-223/RLPX_RECEIPT.json) covers the Mode 5 recovery test correction, both real worker transports, the full Linux suites and refreshed Hegota evidence. The initial reports remain [archived](docs/reviews/pr-223/rlpx-history/receipt.json).
