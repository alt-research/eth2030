# Follow-up bug review

This record describes the first review. The latest independent pass and two
additional evidence fixes are in [SECOND_REVIEW.md](SECOND_REVIEW.md), with
fresh source/log identities in `SECOND_REVIEW.json`.

Reviewed head 98c3b37d on 3 December 2026 (Asia/Shanghai). The following issues
were found in the isolated I0–I2 laboratory and fixed on the same PR. None was
used to resolve an EIP conflict or change activated consensus behavior.

| Priority | Finding and impact | Fix and regression coverage |
| --- | --- | --- |
| P1 | The Python qualifier trusted a supplied executable's zero exit code. `/usr/bin/true` produced `crypto_qualified: true` with an otherwise valid bundle/log. This invalidated that wrapper's evidence guarantee. | Require the actual Go command identity, native build settings and pinned unreplaced SDK; verify module contents and compare an exact rebuild from current sources. Re-admit valid data and require rejection of each corrupt proof with its digest updated. A real no-op executable is a negative unit control. |
| P2 | RLP lists were fully decoded before checking their arity. A small list of thousands of one-byte elements could allocate thousands of objects despite the envelope byte limit. | Bound outer fields, frames, frame fields and stripped pairs while splitting. Public decoder tests exercise all four layers with 10,000 elements and observe only 2/3/6/7 allocations locally. Existing upstream hash vectors and complete/stripped tests still pass. |
| P2 | Native child proofs were imported and retained before obtaining the proving lock. Concurrent queued jobs could retain native objects outside the advertised serialized budget. Invalid union/prune requests also reached expensive native verification unnecessarily. | Serialize import, proving and native cleanup together. Check union budgets and prune coverage before imports. Real concurrent pruning and preflight rejection tests pass with the race detector. Callers must still bound their queue; native work is not cancellable through a Go context. |
| P2 | Go accepted duplicate/case-aliased JSON fields that Python rejected. The two tools also admitted different evidence workloads: Go stripped only frame zero, while Python stripped all PROOF frames. Duplicate rows could inflate a claimed fresh-case count or trigger misleading exact-set controls. | Define the schema-1 workload explicitly: one transaction-bound leanSPHINCS PROOF followed by an empty VERIFY, with a distinct resolved claim per row. Both tools enforce it. Reject unknown/missing/duplicate fields, invalid schema, ambiguous metadata and duplicate rows. Bound JSON case parsing before allocating the entire array; metadata has at most 64 names. These are evidence restrictions only; the draft library continues to support shared claims. |
| P2 | Source checking accepted an empty archive inventory, repeated blocker IDs and duplicate candidate entries. Module version/checksum tests used substrings. | Require the full archive inventory, unique candidates bound to their archives, exactly B01–B08, and whole module/checksum entries. Tamper tests cover each omission. Full qualification additionally checks and rebuilds the resolved native dependency. |

## Validation and limits

`REVIEW_VALIDATION.json` records this review's source/tool hashes and results:
99 named native/VM tests and subtests across five packages, zero skips/failures,
including race checks; nine PQ Python tests in both normal and optimized modes;
native build/vet/module verification and default/cgo-disabled controls. The
existing two-case and 256-case bundles were re-admitted with the updated native
runner. The full qualifier checked a fresh build and both digest-preserving
negative proof probes. The 256-case proving measurement in `VALIDATION.json` is
historical; it was not regenerated or relabeled during this review.

The reproducible-build check assumes a trusted compiler, module verification and
host. Logs must come from an authentic test run. This is component evidence, not
a signed provenance system, cryptographic security audit, independent EL result
or new devnet qualification. Hosted results must be read at the actual pushed
head; the earlier 21 green checks belong to 98c3b37d.

B01–B08 remain isolated. In particular, latest 8141 witness-bound identity and
8288 stripping, protocol-verifier access/BAL/outside-call behavior, reference
qualification and adoption composition remain unresolved. No new canonical
paymaster runtime, public fork schedule or FOCIL inclusion exception was added.
