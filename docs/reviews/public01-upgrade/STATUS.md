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

## Published GAR image

[Run 51281987609](https://github.com/alt-research/dora/actions/runs/51281987609) published Dora `pq8288-devnet-20261223-rc3` for Linux amd64 at `sha256:367acce1382d3ff1cca17488522b5659110cf360e7bbb5b0dcebfe72c82cd652`. All three tags and the pull receipt agreed. The workflow checked both the source revision and v6 profile. This supersedes the source-build installation above.

The pinned script downloaded successfully and matched SHA-256 `097d1340b910d8a51f4c21edf226b98fe9bb6d3b3bc41689b74a8c455a535988`. Run `python3 docs/reviews/public01-upgrade/check_dora_gar.py /path/to/dora/config/default.config.yml` with PyYAML and the tagged defaults to repeat the mocked checks. These covered incorrect profile, occupied listener, conflicting finality, wrong chain, existing data and modified YAML. The tagged Dora reader loaded the generated config for port 18081 and both private client pairs. Live Docker staging and cutover remain operator tasks.

## Lane 1 diagnostic

The one-shot client selects beta/1 from the existing certificate-checked plan, checks the relay, listener and GPU mapping, and sends a 15-claim selection from the public 16-claim v6 readiness vector. It has no wallet, signing, broadcast, service-management or chain RPC path. The pinned verifier checks the input and result locally.

The Linux amd64 build, adapter and command race tests, and offline native readiness test passed. With the pinned verifier package, `python3 -B docs/reviews/public01-upgrade/check_lane1.py /path/to/n.nupkg` used a temporary Unix socket and rejected the unmodified 16-claim proof returned for the 15-claim selection. Physical Lane 1 still requires a live operator observation.
