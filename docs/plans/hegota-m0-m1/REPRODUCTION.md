# Reproduce the M0 launch and M1 native experiments

Run from the repository root. A Go toolchain compatible with `pkg/go.mod` and
Python 3.9+ suffice for the new offline tools. The existing complete tooling
suite requires Python 3.14. No node, wallet secret, Docker or devnet is needed
for this slice. Fixed known-answer inputs contain only public verification data.

```sh
git submodule update --init refs/EIPs refs/consensus-specs
python3 tools/hegota/check_m0_m1.py
python3 tools/hegota/proof12714_goldens.py
python3 tools/hegota/proof12714_cases.py
env -u GOROOT go -C pkg test -count=1 -race ./research/hegota/proof12714 ./cmd/hegota-lab
env -u GOROOT go -C pkg build -o /tmp/hegota-lab ./cmd/hegota-lab
python3 tools/hegota/check_m0_m1.py --binary /tmp/hegota-lab
python3 -m unittest discover -s tools/hegota -p test_m0_m1.py
python3 -O -m unittest discover -s tools/hegota -p test_m0_m1.py
```

The reference submodules must be initialized at the repository's existing pins
to reproduce the ordinary A-E checks; never move those pins to test a proposal.
New immutable proposal snapshots are separate files in
`specs/hegota/experiments/m0-m1/upstream`.

## One case

```sh
/tmp/hegota-lab < specs/hegota/experiments/m0-m1/cases/lean-kat.json
```

`lean-kat` must complete one real builtin leanSPHINCS verification. Its explicit
message comes from the upstream KAT: it is not a signature authorizing the
transaction. `lean-invalid` changes the witness and must exit 1;
`unknown-verifier` must exit 1 because custom-verifier pure execution is not
implemented here. `inspection-only` evaluates structure/hash/gas without
verifying the witness. Missing verifier support is never converted to a pass.

`case-schema.json` and `result-schema.json` describe the portable JSON contract.
The runner rejects unknown fields, duplicate JSON keys, trailing JSON and a
request exceeding its local 2 MiB input bound. The checker independently derives
expected wire/hash/pricing, binds each exact request digest, checks expected
exit codes and proof counts, and rejects any authorization, transaction-validity
or public-activation claim. Result `outcome: completed` means only that the
explicitly requested offline primitives completed.

## Evidence and failure controls

The source manifest binds all captured source files and dated upstream states.
Preserved baseline digests ensure existing C/D/E implementation records have not
been repurposed. The decision register identifies R01-R10 and the evidence each
needs next. Tests exercise altered source identities, missing profiles, wrong
hashes/fees, duplicate JSON, missing proofs and inflated result scope.

The 14 independent Python wire/hash/pricing goldens are unsigned. Their scope
does not include state-dependent validity. Their normal check mode never rewrites
expected results. `--write` is a maintenance operation requiring specification
review, not a method of repairing a failing implementation.

Before reporting a broader result, record the tested source tree, exact binary
or image digest, configuration and original machine-readable outputs. Preserve
failed attempts separately. M1 runtime and devnet results need their own cases
and admission rules; these primitive results cannot be promoted into them.


## Native execution and private network campaign

The historical launch qualification remains in `QUALIFICATION.json` at PR #175.
Current native evidence is `docs/reviews/pr-175/NATIVE_QUALIFICATION.json`; never
use the offline runner's result as account or transaction authorization.

```sh
env -u GOROOT go -C pkg test -race -count=1 ./core/config ./core/vm ./core/execution ./node ./txpool ./cmd/hegota-feature-fixture ./research/hegota/proof12714
python3 tools/hegota/check_native_m1.py
SOLC=/path/to/solc-0.8.38 python3 pkg/core/framepay/contracts/proof12714/generate.py --check
```

To obtain a fresh criterion report, capture the native tests as Go JSON and pass
`--log` to `check_native_m1.py`. Multiple complete logs are supported so an
explicit final changed-package run can supplement a complete regression run;
failed/incomplete logs and missing criteria are rejected. `--write` updates
source-bound evidence only after those checks succeed.

The private genesis selects `proof12714Time` plus explicit 20-byte addresses
for `secp256k1`, `p256` and `leansphincs` in `proof12714Verifiers`. The two network
fixtures use `0x1001`, `0x1002`, `0x1003`; the local canonical helper is at
`0x7410`. These are experiment assignments. `eip8298Time` selects adoption, and
`eip8298DeferredTime` at the same timestamp selects #12716 instead of the
immediate revision. A transition between adoption revisions is not selected.
All required prior fork/gas rules must also be scheduled. Never reuse this
private genesis as a public-network configuration.

The hosted `hegota-m1-devnet.yml` workflow was removed from CI at the user's
request on December 3, 2026. Manual reproduction uses the actual native binary,
the SHA-pinned independent Lighthouse image and pinned ethereum-package,
and selects `proof-immediate` or `proof-deferred`. The qualification
wrapper edits an owned private genesis copy; the native node enforces the
configuration and execution rules. No proxy manufactures Engine verdicts.

For a Docker/Kurtosis host with those images and package checkout available:

```sh
env -u GOROOT go -C pkg build -o /tmp/hegota-feature-fixture ./cmd/hegota-feature-fixture
python3 tools/hegota/run_proof12714_devnet.py --profile proof-deferred --package /path/to/pinned-ethereum-package --fixture-tool /tmp/hegota-feature-fixture --output /tmp/proof-deferred-evidence
```

Run from the repository so the fixture can locate the pinned leanSPHINCS KAT.
The harness requires ten positive cases and nine negatives, both native peers,
exact proof charges, payer balance deltas, storage/log rollback, consumed nonce,
real finalized beacon-bid bindings and restart retention. Typed RPC errors and
pool/chain absence are required for rejected inputs; replay must preserve the
already included historical transaction. The saved artifacts are re-admitted
in a separate workflow step. Missing observations are failures.

Local development here has no running Docker daemon or Kurtosis CLI; actual
network qualification runs on the hosted Docker runners. Two native ELs plus
an independent CL are not an independent-EL network. Official release pins,
released fixtures and unresolved composition rules remain separate gates.


The private wrapper preserves the original selector's profile registry when
installing the PROOF adapters. Readiness requires two non-optimistic Heze heads,
not merely a reachable beacon endpoint. `test_proof12714_devnet.py` exercises
both the real wrapper entrypoint and pre-fork/optimistic negative controls.


## Preserve and independently re-admit the actual campaign

Run `46584206859` tested PR head `a71f8fa4` at merge checkout `19e7327f`.
`docs/reviews/pr-175/DEVNET_QUALIFICATION.json` records the two original artifact
IDs/digests, merge parents, image identities and retained file digests. Raw
feature observations and exact selected Engine events are committed under its
`devnet/` directory, so artifact expiry does not remove the required evidence.

```sh
env -u GOROOT go -C pkg build -o /tmp/hegota-feature-fixture ./cmd/hegota-feature-fixture
python3 docs/reviews/pr-175/verify_devnet.py --fixture-tool /tmp/hegota-feature-fixture
python3 -O docs/reviews/pr-175/verify_devnet.py --fixture-tool /tmp/hegota-feature-fixture
```

The verifier requires both profiles' 20 positive/18 negative observations,
checks all finality/restart bindings and rejects 32 evidence mutations. The
archive's source identity is fixed to the actual tested checkout. A subsequent
ordinary-body/prefix isolation correction is qualified by fresh native tests
and current-head CI rather than by relabelling this archived run.


## Existing Heze live controls and isolated restart

The existing Heze campaign deliberately isolates the EL network IDs. Run
invalid-IL, full-capacity and PQ transport/resource live controls before the
final omission control, which includes a quiescent CL restart. That restart
qualifies retained verdicts; it does not qualify live-chain catchup without EL
peers. `followup_controls()` enforces the order and propagates any failed
control. No control or acceptance assertion is optional. The observed failure
and the normal/optimized 141-test repair qualification are recorded in
`docs/reviews/pr-175/HEZE_CI_REPAIR.json`.
