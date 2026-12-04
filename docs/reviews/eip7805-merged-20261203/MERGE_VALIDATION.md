# PR #177 merge reconciliation

December 4, 2026, Asia/Shanghai. Merge parents: PR head
`9addfb70d1d63604c96cd4b5da3daae1392b208d` and upstream master
`09848f0743c05ae5cc3b0d6952b1066fcd2e5a87` (including PR #176).
Current source hashes and run identities are recorded in
[MERGE_QUALIFICATION.json](MERGE_QUALIFICATION.json) and the regenerated A-E/M1
reports. The December 3 [qualification](QUALIFICATION.json) remains historical.

## Resolution decisions

- Keep merged EIP-7805 `fa75b0dd` Frame/blob exclusions, the independent final
  payload byte budget, authenticated requests/BAL reconstruction and cache v4.
- Preserve all 31 package files changed by upstream's security repair
  byte-for-byte. Keep its explicit AA fixture opt-in and default rejection.
- Preserve the upstream removal of Heze/PROOF hosted workflows and the
  bridge-backend proof lane. Remove deleted workflow paths from current source
  manifests, without weakening source/criterion checkers or changing pins.
- Use upstream's archived `baselines/group-e.json` for M0. It is byte-identical
  to the PR's `group-e-pr173.json`, with unchanged SHA-256
  `d1b0fe33fa6e196519d5a7198e5b36ea0ba652da9cccded1118ce5159655f3fe`.
  Keep the archived devnet document and both branches' dated status history.
- Regenerate current execution evidence from completed merged-source logs.
  Neither side's old fingerprints or passing counters qualify the combined tree.

## Semantic integration correction

EIP-7805 step 3 applies the current chain's pre-execution rules. With I+ active,
FOCIL previously returned an unavailable-policy error for a canonical AA/LocalTx
that PR #176's chain allowlist disables. Such a transaction cannot be appended
and must be skipped. The Engine omission check now applies that allowlist after
canonical decoding and Frame/blob exclusion, before state reconstruction.

`TestMerged7805OmissionRespectsSecurityTypeGates` builds and imports a real
payload. It verifies inactive AA and LocalTx are skipped, a valid ordinary
transaction in the same view still makes the omission unsatisfied, and an
explicitly enabled research type retains the unspecified-policy error.
Removing the new gate compiles and fails this exact test. Excluded Frames still
bypass omission checks without bypassing normal block validation. Error-only
outcomes were not cached, so this correction does not require another cache
version transition.

## Verification

Final counts, commands and log digests are in MERGE_QUALIFICATION.json.

The completed checks include the full uncached module, 48 affected/required race
packages, full build/vet and both entrypoints, the 12-case direct-Geth historical
baseline, pinned encoding/semantic/nonce/PROOF goldens, normal/optimized Hegota
and devnet script controls, and the website production build/export checks.
Eight existing semantic-removal controls cover Frame/pool exclusion, payload
capacity, final BAL/requests, request commitments/persistence and final system
accounting; the ninth removes the new type gate. Every control must compile and
fail its intended consumer. Missing tests and build failures are not passes.

Reproduce the main checks from the repository root:

```sh
env -u GOROOT GOFLAGS=-p=4 go -C pkg test -json -count=1 -timeout=15m ./... > /tmp/pr177-full.jsonl
env -u GOROOT GOFLAGS=-p=4 go -C pkg test -race -count=1 -timeout=15m ./node ./node/backend ./core/types ./core/config ./core/execution ./focil/...
env -u GOROOT GOFLAGS=-p=4 go -C pkg build ./...
env -u GOROOT GOFLAGS=-p=4 go -C pkg vet ./...
python3.14 tools/hegota/check.py
python3.14 tools/hegota/check_b.py
python3.14 tools/hegota/check_c.py
python3.14 tools/hegota/check_d.py
python3.14 tools/hegota/check_e.py
python3.14 tools/hegota/check_native_m1.py
python3.14 -m unittest discover -s tools/hegota -p 'test_*.py'
python3.14 -O -m unittest discover -s tools/hegota -p 'test_*.py'
python3.14 -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
python3.14 -O -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
npm --prefix site ci --no-audit --no-fund
npm --prefix site run build
node site/scripts/check-export.mjs
```

The historical 53-control campaign and prior devnet observations retain their
original sources. No new Docker/Kurtosis, independent-client network or public
activation is claimed. Current hosted CI and mergeability are checked directly
on PR #177 after publication.
