# Mode5 bounded verification backpressure

Runtime repair complete and deployed from frozen source
`fd9f46b01b7d49fb6d0a3b4d8dc32262cc1ff80d`, on top of PR199's
`620df1b6723b0a81f258d8b970136a7de122f6ac`. See [REPORT.md](REPORT.md) for the
admission/lifecycle design, test counts, actual exclusions, retained evidence and
operational limits. CPU v3, independent CPU/CUDA v4 and pinned local SDK022
verification remain present.

Complete main default/race suites each passed 25,296 test/subtest events; the
full native campaign passed 2,204, and the nested genuine-PQ race suite passed
233. Vet, source-stamped builds, all 12 unchanged baseline cases, operator
105-test suites and source-checker 182-test suites passed. The independent CUDA
consumer passed; a fresh 16-signature request confirmed two GPU trees and exact
independent CPU verification. No expected root or test exclusion was introduced.

The owned retained-genesis network was safely upgraded with histories/fences
preserved. A 48-call live burst changed from 29 availability errors to zero;
another 160 calls under transaction load returned the correct verdicts. Eleven
positive combinations, 11 paired rejection controls, recursive service union/prune
and three multi-key cases passed. Dora checked 14 new workload blocks, and original
PTC authentication passed with 8/8 payload-present positions. Finality advanced
from epoch 29 to 33; external builder 0 resumed selection at slot 280 after its
bounded journal was pruned by the actual finalized checkpoint. No signing history
was deleted to release capacity.

The [public receipt](RECEIPT.json) records the final head 283, 40 matching receipts,
15 new Dora-verified workload blocks and a fresh external-builder mode1 transfer
at slot 282. All 17 fence high-water values remained monotonic (sum 2,428 → 2,715).
231 paired health samples observed zero EL-offline, optimistic or syncing states.
Published as [PR200](https://github.com/alt-research/eth2030/pull/200), targeting
PR199’s branch. Hosted CI is not awaited and no merge was performed. Do not restore the
pre-upgrade snapshot: the current signing histories and fences have advanced.
The user explicitly requested a separate PR and no CI wait; do not merge it.
