# Reproduce the M0 launch and M1 primitive slice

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
