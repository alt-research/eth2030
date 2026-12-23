# Public-01 EL upgrade readiness

The [maintenance guide](../../operations/public01-el-upgrade.en.md) selects EL commit `c4b7c49ee9a40c4291736555cf913266d01d35df` for both nodes on resume. The original RC3 files and all consensus, signing and GPU configuration remain in place.

## Offline results

- Clean clone build with VCS metadata and a Linux amd64 cross-build passed. The real cross-built executable passed the operator preflight. Execution on Linux is pending.
- `go test -mod=readonly -count=1 ./rpc ./rpc/ethapi ./rpc/types ./node/backend ./node ./core/dependency8288` passed at the pinned commit.
- `bash docs/reviews/rc3-operator/test-operator.sh` passed with simulated units, synthetic keys and SQLite history. It covers initial startup, old and upgraded restarts, mismatched or absent binary approvals, invalid revisions, symlinks, dirty builds, stale history and incomplete stops.
- `python3 -B docs/reviews/public01-upgrade/test_public01.py` passed in normal and optimized modes. The public-01 checker rejects mismatched tag bodies and receipts, invalid v6 metadata, fresh proof loss and gateway errors.
- The retained RPC data for public-01 block 16127 contained 16 receipts and a reported size of 792 bytes. Reconstructing the block locally matched its hash, all transaction IDs, 16 claims and the dependency commitment. The EL encoded size was 3,249 bytes. The offline replay supplied no proof bytes.

No live node, gateway or T4 configuration changed. Remote administrative access, clean maintenance stop, approved binary and history digests, finality advances, gateway policy and a new finalized batch remain operator checks.

## Dora operator handoff

The [Dora upgrade guide](../../operations/public01-dora-upgrade.en.md) pins the merged `eth2030` tree `e537af0e` and both client submodules. The five Bash blocks passed syntax checks. Dora's configuration reader loaded the generated YAML with both client pairs, the private listener and isolated SQLite and Pebble paths. Mocked upstream responses exercised the identity and proof comparisons. Changing one downloaded byte caused rejection. Live systemd deployment, same-slot checks against both Lighthouse nodes and public route acceptance remain pending.
