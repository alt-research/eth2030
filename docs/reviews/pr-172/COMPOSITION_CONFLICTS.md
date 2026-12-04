# Cross-group composition review

> Superseded scope notice (December 3, 2026): merged EIPs #12723 now adds byte-capacity checks and excludes Frames/blob carriers from base FOCIL. The [current follow-up](../eip7805-merged-20261203/README.md) updates native consumers and cache version 4. The dated rules, results and C01/C02 reproductions below remain historical; they are not current unresolved base-rule conflicts. Frame enforcement, omitted-witness composition and Engine lifecycle gaps remain separate.

Reviewed November 30, 2026 (Asia/Shanghai).

Implementation under review: published PR #172 head
`4d8fc5c556c00461fb8e4b34e71b28ca62b2c43a`, on master
`cc31afffaa12919bbc08dc854c03af1e1928dc3c`. PR #172 remains open and mergeable.
This separate `codex/hegota-composition-audit` branch contains review records
and overlay probes only. It changes no production code, fork schedule,
read-only reference, independent expected oracle, or published PR branch.

Current EIPs master: `b747d44e474129ddc4f70e34eb1e61e7e97f5d8a`.
The selected Group E snapshot remains `c24e3301`; subsequent source changes and
open proposals do not retroactively change the selected runtime semantics.
The November 28 updates fix EIP-8250's fee example and EIP-8369's fee/nonce
wording. Frozen source snapshots remain historical evidence.

## Findings and boundaries

The [root-cause classification](SPEC_CONFLICT_CLASSIFICATION.md) refines this
inventory: C01/C02 are selected-rule composition conflicts; C03/C04 are missing
protocol contracts; C05 is an alternative revision; C06-C08 are economic/model/
local-policy issues. This inventory is not a list of eight cross-EIP conflicts.

| ID | Classification | Result |
| --- | --- | --- |
| C01 | Conditional selected-rule composition conflict | General EIP-8141 Frame validation and merged EIP-7805 pre-execution-only enforcement can leave an unbuildable requested IL. |
| C02 | Defined-rule capacity conflict | EIP-7934 actual-block validity and merged EIP-7805 omission rules can disagree near the size limit. |
| C03 | Interoperability risk reproduced | Repeated newPayload calls with different ILs replace the retained FCU verdict for one payload. |
| C04 | Missing protocol composition; explicit runtime gate | EIP-8504 included witnesses work; authentication of an omitted dependency-bearing IL transaction remains unspecified and returns an error. |
| C05 | Proposal compatibility boundary | Immediate EIP-8298 adoption implements the selected mainline; it conflicts with the unmerged deferred-effect/own-code proposal #12716. |
| C06 | Economic composition risk | EIP-7906 body rollback can erase token repayment while preserving the approving paymaster's ETH payment. |
| C07 | Inactive reference-model mismatch | The informational Profile 2 research helper is not the pending enforcing profile and cannot become its activation implementation. |
| C08 | Local policy quality issue | Identical pool views use the same fee ordering for IL selection, with no explicit diversity mechanism. |

These results distinguish a conflict between selected specifications, an
unspecified interoperability decision, an intentionally unsupported composition,
and an implementation defect. This review found no new demonstrated deviation
in the shared fee/nonce execution path or the tested witness/recovery isolation.
That result does not certify the combined public release.

### C01: general Frame execution versus the base omission predicate

`pkg/node/backend/engine_bogota.go` calls the same
`ValidateFramePreconditions8141` used before execution. Passing means context,
structure/protocol signatures, selected nonce state, aggregate fees and capacity
are valid. It deliberately does not establish that the account's VERIFY code
will approve. The merged EIP-7805 explicitly forbids candidate execution during
omission evaluation.

`TestGroupELatest7805FramePreExecutionAndVersionMigration` uses a funded sender
with permanently reverting `0x5f5ffd` code. An empty payload is execution-valid
but returns `VALID/false` for the omitted Frame. Actual execution cannot include
that Frame successfully. `TestGroupEBuilderRejectsUnsatisfiedViewAndRetries`
separately proves that the builder fails rather than publishing an unsatisfied
own-view result, and that a real ordinary state transition can make a different,
state-dependent verifier buildable on retry. The publication guard is correct;
it does not remove the underlying inclusion-versus-execution conflict.

The `ErrProfile2NotSpecified` gate does not exclude general Frames from the
merged base predicate. Local pool admission is also not a sufficient protocol
defense: an authenticated committee member can list a transaction that did not
pass that pool. A combined release needs an authoritative eligibility rule and
bounded validation procedure. Silently ignoring all Frames, running candidate
EVM code in the base omission check, or adopting an open proposal would change
the selected rules and is not a review-only correction.

Sources: [merged EIP-7805](https://github.com/ethereum/EIPs/blob/b747d44e474129ddc4f70e34eb1e61e7e97f5d8a/EIPS/eip-7805.md),
[pending enforcing proposal #12394](https://github.com/ethereum/EIPs/pull/12394),
[restricted-profile discussion](https://ethereum-magicians.org/t/eip-7805-committee-based-fork-choice-enforced-inclusion-lists-focil/21578/19).
The last is a discussion suggestion, not an adopted alternative.

### C02: block-byte validity versus omission capacity

The builder applies complete block RLP size validity. The base omission
predicate checks independent execution/state reservations and does not invent
a size exemption. `TestGroupELatest7805SizeIsNotAnOmissionExcuse` and the exact
builder byte-boundary consumers pass with those distinct contracts.

Near the limit, adding a transaction may invalidate the actual block while
omitting it leaves an unsatisfied IL. This is the upstream #12723 problem, not
a reason to undo either existing check. That proposal remains unmerged at
`b495152d31a9a77d0c1c3ea40c954edcca40b9c6`; the latest discussion also separates
EL RLP capacity from CL envelope/BAL/request capacity. Combined high-gas release
qualification remains blocked until the selected rule and its bounds converge.

Source: [#12723](https://github.com/ethereum/EIPs/pull/12723).

### C03: the retained verdict has an implicit last-view policy

The new native RPC overlay probe submits one unchanged empty payload with:

1. view A containing the funded reverting Frame: `newPayload=VALID/false`,
   followed by `FCU=VALID/false`;
2. an empty view: `newPayload=VALID/true`, followed by `FCU=VALID/true`;
3. view A again: both calls return `VALID/false` again.

Observed payload:
`0x2ebd9f62df170ec35db12f2c323ba21a0311967675d2d30b34b3b29bef42edc6`.
`ProcessBlockV6` creates a new record for each request and writes it under the
payload hash. `ForkchoiceUpdatedBogota` reads that single retained record. Each
newPayload result answers the current request, but the later FCU result depends
on the most recently submitted view.

This is an interoperability/lifecycle risk, not evidence that a known-valid CL
decision changed: the Heze decision component preserves completed decisions,
and the probe does not run a multi-CL fork-choice attack. Nevertheless, retries,
pruning, late equivocation and multiple CL views need one specified policy.
Do not add the proposed first-view-wins error code as if it were merged.

Sources: [Engine issue #1025](https://github.com/ethereum/execution-apis/issues/1025),
[#1027](https://github.com/ethereum/execution-apis/issues/1027),
[competing interface #911](https://github.com/ethereum/execution-apis/pull/911),
[#960](https://github.com/ethereum/execution-apis/pull/960).

### C04: included PQ authentication does not define omitted authentication

The selected EIP-8504 profile preserves canonical transaction identity while
carrying witnesses separately. Actual block validation verifies exactly the
included dependency union. Builders can reuse an authenticated pool wrapper;
the imported block is independently verified.

For an omitted, precondition-valid dependency transaction that fits capacity,
`engine_bogota.go` returns an explicit unavailable error. It neither treats
missing local pool data as an omission excuse nor puts an extra omitted witness
into the block's exact witness union. Configuration allows the optional direct
profile after Hogota; this omission subcase is guarded at runtime, not rejected
as an entire genesis configuration. Consequently, successful PQ construction
or byte carriage does not qualify arbitrary PQ FOCIL enforcement.

The second overlay probe exercises a different concern: a corrupted real
leanSPHINCS witness is rejected, then another connection submits the correct
witness for the identical transaction hash and is admitted. The wrapper hashes
differ. Both the ordinary and race runs pass, so no cross-connection canonical
hash poisoning was found in this path. The current `hgtp/1` implementation is
an isolated selected transport, not eth/75 or the alternative #12714 protocol.

Sources: [selected #12672](https://github.com/ethereum/EIPs/pull/12672),
[alternative #12714](https://github.com/ethereum/EIPs/pull/12714),
[transport proposal #12712](https://github.com/ethereum/EIPs/pull/12712),
[parked proof-carrying-IL proposal #12475](https://github.com/ethereum/EIPs/pull/12475).
The latter is closed without merging; it is not an adopted witness composition.

### C05: code adoption follows mainline, not the proposed compatibility fix

`opSetCodeFrom8298` immediately changes stored code while the current frame
continues its already-loaded code. Existing tests explicitly exercise immediate
reentry, initcode adoption, DELEGATECALL/CALLCODE, rollback and durable adopted
bytecode. These pass and match the selected mainline semantics.

Open #12716 proposes deferred effect and own-code restrictions. Its reviewers
also disagree about deferring to the outermost account frame versus the whole
transaction. Adopting it would require coordinated VM, journal, creation, BAL,
pool-dependency and migration-test changes; it cannot be mixed with the current
runtime by changing one guard. Its reported sudoswap/Safe attacks were not
independently reproduced in this review. Mainline conformance is not ecosystem
compatibility certification. EIP8298Time remains optional and nil by default.

Sources: [#12716](https://github.com/ethereum/EIPs/pull/12716),
[forum follow-up](https://ethereum-magicians.org/t/eip-8298-setcodefrom-code-reuse-instruction/28779/24).

### C06: assertion rollback and sponsor repayment are different guarantees

`TestAssertion7906PaymasterTokenFalseReturnRetryAndAtomic` executes the exact
PR-12041 paymaster. ASSERT failure restores token/body state and logs while
retaining payer ETH expenditure and sender nonce. It also distinguishes a
token returning false from an EVM revert, and tests a separately authorized
retry. This is current specified rollback behavior, not accounting corruption.

An autonomous sponsor that approves a transaction while relying on a repayment
inside the rollbackable body remains economically exposed. This does not show
that every paymaster policy is exploitable: the selected canonical runtime
requires authorization of the transaction. A compensation exception or new
validation-prefix token-write permission needs its own specification and policy.
Local v1 and PR-12041 are mutually exclusive recognition profiles, and consensus
executes deployed code independently of that local recognition choice.

Sources: [7906 discussion](https://ethereum-magicians.org/t/eip-7906-transaction-assertions-via-state-diff-opcode/23130/35),
[canonical runtime proposal #12041](https://github.com/ethereum/EIPs/pull/12041).

### C07: reference Profile 2 is not a pending consensus implementation

`FillProfile2Reference` is called only by reference tests, not by the native
omission path. It deliberately sums declared execution and state limits as a
local experiment and strips only the expiry frame for four-shape matching.
The pending enforcing proposal instead specifies execution-only VERIFY work,
an optional recent-root verifier, and further replay rules. Its latest author
comments also propose narrowing devnet-0 to self-paid shapes.

The current informational source snapshot predates merged fee/nonce wording
repairs. Neither that snapshot nor the helper should be copied into an enforcing
implementation. The existing public-pool grammar correctly handles the separate
EIP-8272 recent-root prefix, and the native executor correctly implements the
two-fee/keyed composition. Profile 2 activation remains closed with thirteen
enumerated prerequisites. This is an inactive model/target mismatch, not an
active consensus gas or prefix disagreement.

Sources: [#12394](https://github.com/ethereum/EIPs/pull/12394),
[#12396](https://github.com/ethereum/EIPs/pull/12396),
[EELS review](https://github.com/ethereum/execution-specs/pull/3777#pullrequestreview-6090653584).

### C08: IL selection inherits deterministic fee ordering

`GetInclusionList` passes `PendingFlat()` into the canonical byte selector.
PendingFlat orders sender heads by effective price with a transaction-hash tie
break. With identical pool/head views and sufficient candidates, nodes select
the same byte-limited list. There is no explicit randomization or committee
partitioning at this interface. Selection strategy is implementation-defined,
so this is not EIP nonconformance. It limits how much independent coverage can
be inferred from a 16-member committee.

The source supports this conditional observation; this review did not run a
16-node adversarial diversity or bribery experiment. Any local diversity policy
must retain exact-byte limits, nonce/funding usability and existing admission
rules without changing attester consensus.

Source: [IL selection discussion](https://ethereum-magicians.org/t/eip-7805-committee-based-fork-choice-enforced-inclusion-lists-focil/21578/6).

## Shared paths with no newly demonstrated conflict

- Base/keyed schemas, signing hashes and witness-length commitments remain
  distinct and timestamp-selected. Empty nonce keys and key zero have different
  semantics; single-use consumes MAX; body rollback retains approved nonce use.
- `prepareFrame8141` and `Payment` share fees and reservations across execution
  and static omission checks. Pool exposure reserves max_fee; actual approval
  uses the block-specific escrow. These are deliberately different contracts.
- Recent roots use explicit slots, canonical verifier code and complete age/
  storage dependencies. The public-pool grammar includes both optional protocol
  verifiers without changing the transaction envelope.
- Paid EIP-8151 reads classify raw code and preserve signer-class dependencies
  through both adoption and assertion journals. Pure signature recovery is not
  cached as a state-dependent final answer.
- Local paymaster recognition profiles are mutually exclusive and do not change
  block validity. Optional EIPs and historical Frame prototypes are explicitly
  scheduled; the 8504/7807 undefined block-identity composition is rejected.
- Direct dependency authentication cannot be replaced by successful no-code
  execution or an unsupported legacy proof/STF backend. No 8288 recursive
  aggregation activation is inferred from the direct profile or proof CI.

## Executed review validation

Production source is byte-identical to `4d8fc5c5` throughout this branch. All
required registered consumers were freshly observed passing: A 62, B 79,
C 102, D 55, E 45. This uses the actual complete Go event identities, not a
successful command with no matching tests. The normal ten-package run contains
6,540 named pass events and 74 inventoried skips; those skips are outside the
mandatory registered consumers and include absent optional JSON VM fixtures.
The remaining registered consumers were run separately in their own packages.

The ten-package targeted race run, including both new native overlay probes,
has 577 named pass events and no skips or failures. Further missing consumers
ran with race where appropriate; the fixture-only EFT oracle ran normally.
Full Go build, targeted vet and the 12/12 differential baseline pass. Existing
A–E source/evidence checkers pass in the original pinned-reference worktree,
whose implementation is unchanged. No external CL devnet, hosted CI, public
tail-latency run or reported application exploit was rerun by this audit.

See [machine-readable evidence](COMPOSITION_CONFLICTS_EVIDENCE.json) for commands,
source identities, raw-log hashes, mandatory consumers and skip inventory.

## Reproduce the additional probes

The files in `probes/` are review artifacts outside the Go module. They compile
into the actual existing native test packages using a Go overlay, leaving
production and ordinary test sources untouched. From the repository root:

```sh
python3 - <<'PY'
import json
from pathlib import Path
root = Path.cwd()
probes = root / 'docs/reviews/pr-172/probes'
overlay = {
    'Replace': {
        str(root / 'pkg/node/zz_composition_review_test.go'):
            str(probes / 'composition_node_test.go'),
        str(root / 'pkg/eth/zz_composition_review_test.go'):
            str(probes / 'composition_eth_test.go'),
    }
}
Path('/tmp/hegota-composition-review-overlay.json').write_text(json.dumps(overlay))
PY
env -u GOROOT GOFLAGS=-p=4 go -C pkg test -race \
  -overlay /tmp/hegota-composition-review-overlay.json \
  ./node ./eth -run '^TestCompositionReview' -count=1 -v
```

Before public composition, resolve C01/C02 eligibility and capacity, specify C03
view lifecycle, and close C04 witness carriage. Treat C05 adoption alternatives
and C06 sponsor policy as explicit decisions. Replace the C07 reference only
after selecting a normative enforcing profile; measure C08 as local policy.
