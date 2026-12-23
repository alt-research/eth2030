# Upgrade the two public-01 execution clients

For the explorer, use the [Dora upgrade guide for a running public-01 network](public01-dora-upgrade.en.md). Dora can be staged independently while the chain stays online.

This maintenance procedure is for the existing Linux amd64 network. It keeps the original RC3 source checkout, checksummed binaries, genesis, GPU services, tenant plan, validator assignments and sender vault. Both EL services switch together during a controlled stop. Budget for missed slots while the services are down.

Use the [operator script](rc3-operator.sh) and [read-only checker](check_public01.py) from the same reviewed operations revision as this guide. Save both under `/srv/p0/operator` alongside the existing operator files. Keep a copy of the previous script outside the release and data directories. Do not run the commissioning or rehearsal commands.

## Stage before maintenance

Confirm administrative access to the client and GPU hosts, a working recovery console, current backups and external signing records. Verify the active units and both beacon finalized roots using [operator Section 5](public8288-rc3-operator.en.md#5-check-finality-and-enable-light-traffic-independently). Record the gateway policy and current heads. Resolve any existing disagreement before proceeding.

Use the service owner's Bash shell and original [Section 2 environment](public8288-rc3-operator.en.md#2-set-the-client-environment). Keep `EL` at the original RC3 commit. Build the replacement in a separate **clean clone** with Git metadata and the RC3 Go toolchain. The reviewed [EL source](https://github.com/alt-research/eth2030/commit/c4b7c49ee9a40c4291736555cf913266d01d35df) includes the small-batch Builder update, [fork-choice body fix](https://github.com/alt-research/eth2030/pull/224) and [Explorer RPC](https://github.com/alt-research/eth2030/pull/227). The replacement is an operational update outside the original RC3 bundle.

```bash
export OPS=/srv/p0/operator
export REV=c4b7c49ee9a40c4291736555cf913266d01d35df
export STAGE="$RUN/upgrade-$REV"
export GENESIS_TIME=1797945763
export MANIFEST_SHA256=5899288af268030a5d85dc057102b779a89da5e35cf74f5d3f78f8cf3d646dcc
source "$OPS/rc3-operator.sh"
(
  set -euo pipefail
  umask 077
  test "$(uname -sm)" = "Linux x86_64"
  test "$P0_HOME" = /srv/p0/public-01
  printf '%s  %s\n' "$MANIFEST_SHA256" "$P0_HOME/release/manifest.json" | sha256sum -c -
  sha256sum -c "$RUN/clients.sha256"
  mkdir "$STAGE"
  git clone --no-checkout https://github.com/alt-research/eth2030.git "$STAGE/src"
  cd "$STAGE/src"
  git checkout --detach "$REV"
  test "$(git rev-parse HEAD:pkg)" = c9044913223c36d6c8ef936252f764ae58c0450b
  test -z "$(git status --porcelain)"
  cd pkg
  go version
  go test -mod=readonly -count=1 ./rpc ./rpc/ethapi ./rpc/types ./node/backend ./node ./core/dependency8288
  go build -mod=readonly -buildvcs=true -o "$STAGE/el" ./cmd/eth2030
  go version -m "$STAGE/el" | grep -E 'path|vcs\.|GOARCH|GOOS'
  sha256sum "$STAGE/el"
)
```

Stop on any failure. Review the build receipt and retain the approved binary digest outside the client. Supply that digest separately for every subsequent resume. Do not replace `$BUILD/el` or regenerate `clients.sha256`. The initial manifest and replacement binary have distinct digests.

```bash
export P0_EL_SHA256="${P0_EL_SHA256:?set the independently approved Linux EL digest}"
p0_check_upgrade "$STAGE/el"
```

## Maintenance window

1. Pause new submissions, drain the sender and preserve its vault. Record any unresolved transaction IDs. Close public traffic. Leave the T4 lanes, tunnel and Sidecars running.
2. Follow [controlled stop](public8288-rc3-operator.en.md#6-controlled-stop) with `p0_stop`. Require a clean stop and review both signers' high water marks. Keep the latest approved `HISTORY_SHA256` independently. Preserve the stopped EL, BN, VC and sender data including sidecars. A partial stop requires operator recovery.
3. Install once in the empty upgrade directory. The directory indicates that a replacement is mandatory. An absent file, missing approval, wrong revision or changed binary stops startup before either EL launches.

```bash
(
  set -euo pipefail
  p0_check_upgrade "$STAGE/el"
  mkdir -m 700 "$P0_HOME/el-upgrade"
  install -m 500 "$STAGE/el" "$P0_HOME/el-upgrade/el-$REV"
  p0_check_upgrade "$P0_HOME/el-upgrade/el-$REV"
)
```

4. Confirm all six units are collected. Check the Sidecars, both lanes and tunnel using the [restart procedure](public8288-rc3-operator.en.md#routine-starts-and-restarts). Use the original release approval and the newly approved stopped history.

```bash
export HISTORY_SHA256="${HISTORY_SHA256:?set the latest reviewed stopped-state digest}"
p0_start resume
```

Repeat the operator health checks. Confirm both VCs have 16 enabled validators each, the two BNs agree at the same finalized epoch and finality advances at least twice. Check the executable of both running ELs via their systemd main PIDs. Keep the updated operator script and approved binary digest for future resumes. Never use `first` or reinitialize slashing protection.

```bash
(
  set -euo pipefail
  for name in alpha beta; do
    pid=$(systemctl --user show -p MainPID --value "p0net-el-$name.service")
    test "$pid" -gt 0
    test "$(readlink "/proc/$pid/exe")" = "$P0_HOME/el-upgrade/el-$REV"
  done
  python3 -B "$OPS/check_public01.py"
)
```

The historical check uses finalized block 16127, with 16 successful transactions, 16 claims and 3,249 RLP bytes excluding the separately retained proof. A pruned historical proof can report `proofAvailable=false`. A fresh batch must have a retained proof. The checker compares each tag with the immutable hash and height it actually returned. A quiet chain may have empty tag bodies. Repeat with transactions before accepting the upgrade.

## Gateway and fresh traffic

The public gateway has a separate operator-managed policy. Add the exact method **`eth_getBlockAggregation8288`** to its existing read allowlist. Allow a single 32-byte block hash, with the optional second argument omitted or JSON `false`. Apply the policy to each batch item and keep the existing rate limits. Keep raw proof requests (`true`) private. If the gateway only filters method names, add parameter validation before publishing the method. Keep the existing write policy, including `eth_sendDependencyWrapper8288`, unchanged. Never expose the node HTTP, admin, Engine or signing endpoints. Stage access for the operator first.

```json
{"jsonrpc":"2.0","id":1,"method":"eth_getBlockAggregation8288","params":["0x23d4b6f8e32654951891a4456b373e45b6e8765d3415c884e3be6f2a71ed8340"]}
```

Expect a v6 result with `uniqueClaims=0x10` and no raw proof. HTTP 403 with JSON-RPC -32601 from the gateway indicates a denied method. Test both loopback endpoints before changing the gateway. Record the head immediately before resuming the [existing sender](public8288-rc3-sender.en.md). Reconcile outstanding IDs in its original vault first.

```bash
python3 -B "$OPS/check_public01.py" --gateway
before=$(p0_rpc 8545 eth_blockNumber '[]' | jq -er '.result | select(test("^0x[0-9a-f]+$"))')
printf 'Pre-sender head (decimal) %d\n' "$before"
```

After resuming the existing 16-transaction, eight-second cadence, wait until a new batch finalizes. Run the check again with the recorded height. Require at least one transaction-bearing result for each tag across the observations. Check T4 worker, coordinator and Builder logs for new work and verify both nodes import the proof. The RPC check establishes matching metadata, receipt success and proof retention. It cannot establish GPU execution or cryptographic verification independently.

```bash
python3 -B "$OPS/check_public01.py" --gateway --after "$((${before:?use the pre-sender height}))"
```

The operational checks allow up to 32 seconds of head age and 40 blocks of finality lag during recovery. These thresholds apply only to this four-second network. The checker searches the last eight common finalized heights for a fresh batch. Use it while the sender is running. Reopen normal public traffic only after all checks succeed.

## Recovery

For a gateway-only failure keep the new route closed and restore the previous gateway policy. For a node failure pause submissions, preserve logs and follow the controlled stop or incident procedure. If rollback is approved, move the entire stopped `el-upgrade` directory aside outside the data tree, unset `P0_EL_SHA256`, verify the original client hashes and resume only with the latest reviewed history and compatible current databases. Never restore an earlier signing database, replay a sender seed, approve a stale digest or delete a WAL. The original binary will again have the tag and size defects. Keep the new RPC route closed on rollback.
