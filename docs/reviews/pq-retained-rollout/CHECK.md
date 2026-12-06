# Retained private-network rollout checklist

- [x] Start from merged EL mainline 6007734a; preserve all previous PQ implementations.
- [x] Diagnose private ENR admission and compare the CL CLI/table-filter behavior with the consensus discovery requirements.
- [ ] Enable private discovery only in the owned private Docker network runner.
- [ ] Render recorded observer images and independently trusted checkpoint settings during ordinary restarts; reject malformed or fresh-initialization overrides.
- [ ] Add regression coverage and run the complete Python suite normally and with optimization, plus unchanged EL build checks.
- [ ] Exercise the retained-history rollout with complete stopped signer backups, the same keys/databases and all applicable CI passing.
- [ ] Preserve original evidence and update the final devnet/spec comparison and delivery state.
