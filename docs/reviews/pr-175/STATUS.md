# PR #175 status

Updated December 1, 2026 (Asia/Shanghai). The native implementation campaign
extends the M0 launch at `550b47c6ffa0a7e39f773a1e87bfafd6e9d6674d`.
Public activation and unresolved combinations remain disabled.

## Implemented and locally verified

- A shared six-field native codec and signing/gas rules, with the research CLI
  using aliases rather than a second authoritative implementation. Historical
  readers preserve bytes; admission and execution require the explicit profile.
- Pure EVM execution, opcode allowlist, active-precompile-only STATICCALL,
  private access sets, delegation rejection, full proof charges, PROOFPARAM,
  proof visibility and proof-index default authorization. Precompile forwarding
  does not read deployed delegation bytes in the pure context.
- Explicit `proof12714Time` and three verifier assignments, configuration,
  persisted identity and incompatible-composition checks. Public presets stay
  unscheduled. 8504, keyed nonce, ASSERT, SSZ, state-dependent recovery and
  later experimental precompile combinations are rejected by this profile.
- Real signed default/self/sponsor execution, failed approval and invalid proof
  rollback, paid body failure, canonical helper matching, reservation/withdrawal
  accounting, replacement/removal and helper-change revalidation.
- The exact #12714 Solidity/Yul sources are archived. Compiler 0.8.38, optimizer
  200 and Osaka reproduce local paymaster/helper artifacts with explicit private
  addresses. Solidity CBOR metadata is disabled to keep non-code metadata out
  of the instruction-based mutable-code classifier. This is a private artifact
  assignment, not an upstream canonical-address announcement. Old #12041
  recognition remains a separate profile and cannot be selected with PROOF.
- Separate immediate and #12716 deferred adoption: own-code checks, immutable
  pending-code capture, repeated-write pricing, top-level/per-frame boundaries,
  creation completion and nonempty-return rejection, normal revert semantics,
  and net BAL hash origins. The deferred candidate removes the immediate
  profile's extra proxy-dependency cap. Lost-key/module bypass remains rejected.
- An authenticated account fixture migrates from 7702 delegation to regular
  wallet code, switches to P-256 authorization, rejects its retired primary key
  and replays, and rotates through a separate recovery signer. This is an EVM
  account-policy test, not a production wallet/security-level qualification.
- Actual native RPC, public P2P, pool, Engine build/import, historical bodies,
  receipts/state, sibling reorg/restoration and disk restart are exercised.

## Validation and CI

`NATIVE_QUALIFICATION.json` binds 21 required native criteria and the actual
complete/race logs to source fingerprints. The complete module run passed
24,597 named tests/subtests across 249 completed packages; the required race
campaign passed 9,546 across 48 completed packages.
Existing optional-fixture skips retain their exact reasons in the A inventory;
none of the 21 required M1 criteria is skipped. Build, both binary version
checks and vet pass. The historical failed race invocation naming nonexistent
`p2p/eth` was replaced with the actual `p2p/ethproto` package and is not used
as qualification evidence. A vet failure from newly external alias literals
was fixed with keyed fields before final verification.

A-E qualification was refreshed using complete actual logs, retaining all
normative pins, oracles and release gates. Historical evidence remains in Git;
no old log was relabelled as a current execution. Python tooling currently has
141 tests, including devnet false-positive and phase-order controls.

All 17 checks for the previously pushed launch head `550b47c6` passed, including
the seven original independent-CL lanes. Results for the native campaign head
must be tracked independently; launch success is not native devnet evidence.
The new workflow runs both adoption variants with actual signed secp256k1,
P-256 and leanSPHINCS claims, pure-contract verification, sponsorship, canonical
paymaster, paid/atomic rollback, expiry, adoption and negative/replay/schema
controls. It checks both ELs, real finalized CL bids, historical state and
restart retention. The corrected private campaign passed at PR head `a71f8fa4`, tested merge
`19e7327f`; its saved raw observations are independently re-admitted in
[DEVNET_QUALIFICATION.json](DEVNET_QUALIFICATION.json).

## Remaining qualification and isolated gates

The full M1 plan is not marked complete. The actual two-pair network uses two
ETH2030 ELs with an independently pinned Lighthouse CL. It does not qualify an
independent EL. The ethrex A2 M1 prototype is an independent implementation at
`af1dc758683ff2adab621dc75077361ef2978db7`, but the published comparison states
that it has no multi-node/CL-driven network evidence and retains gas-regression
caveats. Its measurements do not substitute for our cross-client acceptance. The pinned
source also uses different temporary verifier assignments and advertises older
newPayload/forkchoice versions than this Heze CL campaign. See the concrete
[compatibility audit](INDEPENDENT_EL.md).

Official verifier/helper addresses, devnet-3 release pin and released EELS
vectors remain unassigned. 8250/7906/8272, FOCIL invalid-VERIFY/omission, omitted
PQ witnesses and Profile 2 compositions remain isolated. No consensus exception
or lost-key migration bypass is invented. Protocol execution, account fixtures,
private network acceptance and a public release have separate evidence.

See [reproduction](../../plans/hegota-m0-m1/REPRODUCTION.md),
[plan](../../plans/hegota-m0-m1/PLAN.md), and the [checklist](CHECK.md).


## First hosted campaign and repair

Run `46582990931` at native source `4a880467` failed both PROOF lanes during
private-genesis adaptation, before a node or transaction test started. The
wrapper had replaced the original module's profile registry, breaking its own
delegated base-selector call. Installation now preserves those base entries,
and a regression exercises the actual `wrapper.main()` path, temporary genesis
copy and both candidate selectors. A separate readiness regression requires
both heads to be non-optimistic Heze before transaction submission.

The failed artifacts and cleanup outcomes are retained in
[DEVNET_ATTEMPTS.json](DEVNET_ATTEMPTS.json). No transaction/network pass is
inferred from that run. The wrapper-repair normal/optimized Python suites each passed
139 tests at that historical source. Go runtime sources are unchanged from `4a880467`; the repair changes
the private harness and its evidence only. The corrected hosted run passed both variants; that observation remains bound
to its tested source rather than being relabelled as a later runtime execution.


## Private campaign evidence and final boundary correction

Run [46584206859](https://github.com/alt-research/eth2030/actions/runs/46584206859)
passed ten positive and nine negative cases per candidate, including real
secp256k1/P-256/leanSPHINCS verification, pure contract verification,
self/sponsored/canonical payment, paid/atomic rollback, expiry and adoption.
All twenty tested payloads have exact non-optimistic finalized beacon-bid
bindings and complete restarted historical readbacks. Both enclaves were
removed. Downloaded ZIP SHA-256 matches GitHub's published artifact digests.

The [preserved archive](devnet/) includes complete feature observations and
exact selected native Engine verdicts. Its [independent re-admission script](verify_devnet.py)
passes in normal and optimized Python and rejects 32 mutations covering missing
cases, changed proof gas/fees/nonce/storage, missing Engine acceptance, stale
finality/restart, wrong source/profile/images and inflated qualification claims.

Final review found an overbroad local gate: a paid ordinary body targeting the
recent-root address was rejected as though it were a recent-root validation
prefix. The guard now applies to VERIFY frames only. A new native regression
requires ordinary body state effects, ensures prefix simulation does not execute
the body, and keeps the unselected VERIFY composition rejected. Consensus
execution rules are unchanged. Complete module and required race suites were
rerun after this correction; current-head hosted acceptance is tracked separately
from the successful `a71f8fa4` network baseline.


Current-head CI is evaluated through the required checks on
[PR #175](https://github.com/alt-research/eth2030/pull/175/checks). The result of
that live campaign belongs to its actual source. The archive and this dated
review retain their fixed tested identities. Documentation-only follow-ups do
not alter the qualified Go source fingerprints or the archived observations.


## Final Heze CI ordering repair

At source `853457e5`, all native PROOF lanes and six of seven existing Heze
lanes passed. The remaining Heze lane continued live controls after its
isolated, quiescent CL restart. One unpeered EL then lacked a parent and
returned SYNCING, while the other returned VALID/true for the invalid-IL
control. This fixture qualifies retained restart verdicts, not live catchup.

All live invalid-IL, full-capacity and PQ transport controls now run before
the final omission/restart control. No assertions or consensus rules change.
Two regressions enforce the phase order and failure propagation. Both Python
modes pass 141 tests; Go source remains identical to `797046a6`, with its
24,597 full-suite and 9,546 race test passes. The failure identity, artifact
digest and test-log hashes are retained in [HEZE_CI_REPAIR.json](HEZE_CI_REPAIR.json).
The resulting PR head must pass the hosted campaign before acceptance.
