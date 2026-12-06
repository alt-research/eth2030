# Retained private-network rollout checklist

- [x] Start from merged EL mainline 6007734a and preserve every previous PQ implementation.
- [x] Diagnose private ENR admission against the existing CL CLI/table filter and consensus discovery requirements.
- [x] Enable private discovery only in the owned Docker network runner.
- [x] Preserve recorded observer images and independently trusted checkpoint settings through ordinary Compose regeneration.
- [x] Reject malformed overrides and retained-state first-use initialization.
- [x] Pass all 15 runner tests and 178 source/evidence tests in normal and optimized modes, plus both unchanged EL command builds.
- [x] Reproduce all five new regression methods against the exact original runner.
- [x] Verify complete stopped signer/common-key backups and resume the same keys and databases.
- [x] Verify all three peers, new nonoptimistic finality, retained archive, native authentication, original receipts/tries, explorer and telemetry.
- [x] Preserve evidence and record separate official-profile and cold-start performance work.
- [x] Publish source-bound qualification with all applicable CI/review gates required for normal merge and separate merge-commit checks.
