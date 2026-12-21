# EIP-8288 complete requirements and implementation design

Read [DESIGN.zh-CN.md](DESIGN.zh-CN.md) and the
[requirements matrix](REQUIREMENTS.zh-CN.md). This is a complete-source design
review, not a declaration of implemented public-profile conformance.

The [leanPCS feasibility review](LEANPCS-FEASIBILITY.zh-CN.md) compares the open
proof-frame proposal with the implemented signature backend and records separate
PCS, privacy and formal-verification gates. It does not mark leanPCS implemented.

- `eip-8288.snapshot.md`: unchanged CC0 draft at the exact pinned upstream commit.
- `eip-7805.related.snapshot.md`, `eip-8141.related.snapshot.md`: pinned CC0 companion sources, including the Frame-exclusion and transaction-identity rules.
- `sources.json`: source SHA-256, draft commit and implementation review baseline.
- `requirements.json`: 120 runtime requirements and31 context/example records.
- `source-coverage.json`: every source line and heading mapped to requirements.
- `constants.json`: all14 constants, including unresolved upstream TBD values.
- `coverage-check.json`: mechanical validation only; not crypto/devnet evidence.

From the repository root:

```sh
python3 tools/audit_eip8288_design.py
python3 -m unittest discover -s tools -p test_audit_eip8288_design.py
python3 -O -m unittest discover -s tools -p test_audit_eip8288_design.py
```

All11 original draft scenarios are tracked. Reserved leanSTARK examples remain
rejection tests. Mode5, intrinsic/floor charging, exact native statements,
wrapper ownership, actual peer traffic, scheduling, expiry/reorg, FOCIL,
builder consumption, Engine/CL/history and deployment/presentation have explicit
gates. Existing private genesis and witness-bound public transaction identities
are not conflated.

M0 is the requirements/design deliverable. M1–M8 are implementation and runtime
qualification stages, explicitly pending until their source-bound evidence
exists. Mechanical full-line coverage cannot prove semantic completeness or
substitute for manual specification review.
