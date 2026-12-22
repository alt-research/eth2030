# Send fresh Mode 1 transactions on a persistent RC3 devnet

Run `p0-sender` on the **client host**, as the owner of the existing Sidecar sockets. It signs locally and submits one proof-bearing wrapper to a single EL. Both ELs must confirm every transaction before the next batch. This tool generates fee-paying wallet verification traffic with no value transfer. It does not run the nodes, change genesis, manage VC keys or start GPU workers.

## GCP T4 quick start

[Sender 1 release](https://github.com/alt-research/eth2030/releases/tag/public8288-v6-20261222-rc3-sender.1) · [Pinned persistent operator guide](https://github.com/alt-research/eth2030/blob/f777f4e80d1643f7794694e6e3476b129a669be2/docs/operations/public8288-rc3-operator.en.md) · [Qualification evidence](../reviews/rc3-sender/STATUS.md)

1. Keep the two v6 coordinators on T4 lanes 0 and 1, the private tunnel to 9445 and 9446, and the four paired Sidecars running. Use the existing certificate-checked tenant plan. Keep the RC3 T4 worker at `dc7d0f0c0d5c1984dafefcc6d301f204c855c349` and the coordinator at `020d0412c51e32bd374d0659f29e8b89d0728979`. The sender needs no extra GPU, direct lane, CUDA installation or inbound firewall rule.
2. On the **Linux amd64 client VM**, [install Sender 1](#install-separately-from-the-runtime). Reuse your current paths, approved manifest and wallet vault. If you only have retained seeds, [import them once](#provision-once). For a new allocation, provision the wallets before commissioning.
3. On a running network, skip Section 5, genesis preparation and node restarts. [Check and submit](#check-and-submit) one wrapper. Inspect both ELs and finalized checkpoints before enabling continuous traffic. Run only one sender per allocation.

The [original RC3 trial](../reviews/rc3-sender/STATUS.md) used two P40 GPUs. The [public-01 follow-up](../reviews/rc3-sender/public-01-cadence.md) used the optional two-slot sender on T4. Validate your T4 route with the first live wrapper. These instructions leave public RPC admission closed.

## Choose the allocation before commissioning

| Situation | Action |
| --- | --- |
| New operator chain, GPU traffic required | Initialize **16** distinct wallets and use the resulting public allocation before `p0_prepare`. |
| Existing chain, 16 funded P0 wallets with retained seeds | Import exactly those addresses and seeds once, or reuse their current Sender vault. Skip genesis preparation. |
| Existing chain, 8 funded P0 wallets with retained seeds | Import the eight. Add `-allow-small-cpu` to both `check` and `send`. This produces real Mode 1 traffic using the local small prover. It cannot demonstrate the remote GPU route. |
| Only addresses, public keys or Section 5 artifacts available | Keep the network running. Obtain the original signing material through the operator's custody process. Public allocation data cannot restore private keys. |

RC3 accepts up to 16 dependencies per wrapper. Its v6 client selects the small prover below 16. This sender uses one independent claim per wallet. Repeating wallets, replaying signed qualification data or funding a plain address will not supply the missing P0 wallet code. If genesis is already fixed, do not rerun `p0_prepare` to change it.

## Install separately from the runtime

Keep the EL checkout on `public8288-v6-20261222-rc3` at `cfdf6b87b02db566d089439c00c1a5733a4f7101`. The RC3 and RC3-ops tags predate the sender. Use the add-on built from `d961a407db79579e3fc88b5e7945e5dfa85a1a6f`. Leave the [RC3 deployment](public8288-rc3.en.md), tenant certificates, approved GPU policy and running services intact. Use the persistent operator procedure for commissioning and recovery. Section 5 of the deployment guide is unnecessary for sending.

The examples use Bash on Linux amd64, curl, jq, GNU coreutils, tar, Python 3 with ctypes, OpenSSL, a private local filesystem and the verified RC3 client package. Start in a shell with the operator environment. Adjust paths to the existing installation.

```bash
set -euo pipefail
umask 077
test "$(uname -sm)" = "Linux x86_64"
export RUN="${RUN:-/srv/p0/run-01}" P0_HOME="${P0_HOME:-/srv/p0/public-01}"
export BUILD="${BUILD:-$RUN/build}" S3_TENANT_PLAN="${S3_TENANT_PLAN:-$RUN/plan}"
export CLIENT="$HOME/.local/bin/p0-sender"
export WALLET="${WALLET:-$HOME/.local/share/p0/public-01}"
export KEY_PASS="${KEY_PASS:-$HOME/.config/p0/public-01.pass}"
mkdir -p "$(dirname "$CLIENT")" "$(dirname "$WALLET")" "$(dirname "$KEY_PASS")"
echo "6d209d304bdfab95077ae9b1c426df9b25fea86bb1f37159f6491e391b8cd943  $BUILD/n.nupkg" | sha256sum -c -
```

Download the two release assets into a fresh directory. Compare the pinned archive hash, the companion checksum, the extracted file inventory and the qualified executable. Keep the existing sender stopped during installation. The GitHub source archives do not include the executable.

```bash
(
  set -euo pipefail
  tag=public8288-v6-20261222-rc3-sender.1
  kit="$tag-linux-amd64"
  archive="$kit.tar.gz"
  url="https://github.com/alt-research/eth2030/releases/download/$tag"
  stage=$(mktemp -d)
  cd "$stage"
  for asset in "$archive" "$archive.sha256"; do
    curl -fLsS --proto '=https' --proto-redir '=https' --retry 3 -o "$asset" "$url/$asset"
  done
  echo "3d1d3b6d90f6b4ab0e71af92af189b375c1dab2f927915522f2b71466ae9e239  $archive" | sha256sum -c -
  sha256sum --strict -c "$archive.sha256"
  tar -xzf "$archive"
  cd "$kit"
  sha256sum --strict -c SHA256SUMS
  echo '44ede5cbadef9e2284afd2cf0eaaa127e4442ddb451a6b615eaae10c4bbabcff  p0-sender-linux-amd64' | sha256sum -c -
  install -m 0700 p0-sender-linux-amd64 "$CLIENT"
  "$CLIENT" send -h
)
```

### Optional source build

For a source build, use a separate checkout containing the sender commit or copy the kit's `pkg/devnet/public8288/sender` directory into a **disposable copy** of the tagged tree. The [Sender tag](https://github.com/alt-research/eth2030/tree/public8288-v6-20261222-rc3-sender.1) includes the full build tree. Keep the live pinned checkout clean. Run from the build copy's root with Go 1.26.8.

```bash
(
  cd pkg
  export P0_SENDER_NUPKG="$BUILD/n.nupkg"
  go test -count=1 -mod=readonly ./devnet/public8288/sender
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false \
    -mod=readonly -o "$CLIENT" ./devnet/public8288/sender
)
```

The Sender 1 archive digest above applies to the distributed artifact. Its Linux binary was reproduced by cross-compiling from Darwin arm64. A native Linux rebuild produced a different digest with the same Go version. Record your build host, toolchain and binary digest separately. See the [reproduction results](../reviews/pr-222/STATUS.md). Never bypass the archive checksum when installing the published kit.

## Provision once

Skip this section when reopening an existing vault. Use one writer and one directory per allocation. Never initialize a second live copy. Store the password separately, with owner-only access. Back up the password and the latest stopped vault separately. An old backup can predate a submitted wrapper.

```bash
( set -o noclobber; openssl rand -hex 32 > "$KEY_PASS" )
base=(-dir "$WALLET" -password-file "$KEY_PASS" -package "$BUILD/n.nupkg")
```

**New wallets only**. The default balance is 10^18 wei per wallet. Change `-balance` to the approved decimal amount if needed.

```bash
"$CLIENT" init "${base[@]}" -wallets 16 -balance 1000000000000000000
export FUNDING="$WALLET/funding.json"
```

Review the addresses, public keys and amounts. Merge any other approved allocation entries separately before the ceremony. Use the approved public JSON as `FUNDING` in the operator guide. Retain the encrypted `wallet.enc` locally. Only the public funding map is needed for genesis.

**Import instead of generating**. Use a private regular file with mode 0600 containing a JSON array of objects. Each object has two strings, `address` (20 bytes) and `seed` (32 bytes), encoded as lowercase hex with a `0x` prefix. The seed is the original RC3 leanSPHINCS seed. A different private key format is not interchangeable. The importer derives and sorts the public keys. The live preflight compares them with the deployed wallet code. Retire the plaintext import file under the operator's custody policy.

```bash
"$CLIENT" init "${base[@]}" -import /path/to/private/retained-wallets.json
```

Never send the password, seed file, vault or validator data to the GPU host. The native signer uses a private pipe. The Revision 3 service receives public proving inputs.

## Check and submit

Wait for both ELs and BNs to agree on the chain and for finality to advance. Supply the independently authenticated SHA-256 of this chain's `release/manifest.json`, in lowercase hex without a prefix. The RC3 archive and inventory digests are different. Recreate the environment and arrays in each new shell. This first block sends no transactions.

```bash
export MANIFEST_SHA256="${MANIFEST_SHA256:?set the approved chain manifest digest}"
test -r "$P0_HOME/release/manifest.json"
test -r "$S3_TENANT_PLAN/plan.json"
test -r "$WALLET/wallet.enc"
args=(-dir "$WALLET" -password-file "$KEY_PASS" -package "$BUILD/n.nupkg"
      -manifest "$P0_HOME/release/manifest.json" -manifest-sha256 "$MANIFEST_SHA256"
      -plan "$S3_TENANT_PLAN/plan.json" -tenant alpha
      -rpc http://127.0.0.1:8545 -peer http://127.0.0.1:8546)
policy=()
# For an existing 1–15 wallet chain only, explicitly select the local prover.
# policy=(-allow-small-cpu)
```

**First submission only.** Run the following commands separately and stop on error. For an interrupted sender, go directly to [recovery](#interpret-events-and-recover) with the same vault and compatible binary. Skip this smoke transaction when resuming traffic.

```bash
"$CLIENT" check "${args[@]}" "${policy[@]}"
"$CLIENT" send "${args[@]}" "${policy[@]}" -batches 1
```

`check` validates chain ID 8288002, the exact genesis, profile, local route, wallet code, fee coverage and both canonical nonces. It does not submit a GPU job. One verified `send` exercises the complete route. For beta use `-tenant beta` and swap the two EL URLs. Use two distinct loopback endpoints. Leave the certificate-checked plan and sockets available even for a small batch.

The default `-max-fee 1000000000` is a total budget per transaction in wei. The tip cap is 1 wei per gas. If the base fee exceeds the budget, review the fee and balance before increasing the budget. RC3 maps pending nonce reads to the canonical head. Keep these wallets exclusive to this sender. In the default mode it reads both heads before signing and again after proving.

Expect `ready`, then `prepared`, `accepted` and `included`. For the GPU case require 16 transaction IDs and `els=2` at inclusion. On the client, compare the following outputs twice, allowing several epochs for finality to advance. Both BNs must agree at a common finalized epoch. Stop if either is optimistic or finality stalls.

```bash
for port in 5052 5053; do
  curl -fsS --max-time 10 "http://127.0.0.1:$port/eth/v1/beacon/states/head/finality_checkpoints" |
    jq -e '{execution_optimistic, finalized: .data.finalized}'
done
```

For optional light traffic, run this foreground command after the first batch succeeds.

```bash
"$CLIENT" send "${args[@]}" "${policy[@]}" -batches 0 -interval 8s
```

Eight seconds is a minimum spacing within this process. Signing, proving, EL admission and receipt waits can reduce throughput. Use a positive `-batches` for bounded traffic. Interrupting the sender leaves the operator network up. Do not configure automatic restart or an external retry loop.

### Optional two-slot pacing for public-01

Copy only `pkg/devnet/public8288/sender` from commit `646550e73d521a138b0d599f594954fe69317998` into a disposable copy of the pinned RC3 build tree. Use the source build above with Go 1.26.11 for the tested Linux binary. The original sender.1 binary lacks this flag. Set `CLIENT` to a separate path for the paced binary. Stop only the old sender. Use the new binary and the **same** vault, fee, manifest and endpoints. If a group is pending, run [`resume` without rebroadcast](#interpret-events-and-recover) before `check`. This polls both ELs and updates the local vault after confirmation. Leave the EL, BN, VC and GPU services running.

```bash
"$CLIENT" send -h 2>&1 | grep -F -- -slot-paced
"$CLIENT" check "${args[@]}"
"$CLIENT" send "${args[@]}" -batches 0 -interval 8s -slot-paced
```

This mode requires 16 dedicated wallets and the four-second RC3 paired Builder. Eight seconds is a target on the genesis clock. A delayed launch can correct up to 100 ms on the next cycle. The sender targets +660 ms and skips missed windows after +800 ms. A late import can therefore cost a slot. Use only one continuous sender.

The sender signs and proves one local successor with projected nonces during the previous receipt wait. A `staged` event is private preparation only. It checks successful canonical inclusion on both ELs, then checks the live chain, wallet code, funds, fees, nonces and exact transaction IDs before promoting the sealed stage to a durable submission intent. Only one group can be pending on the network. Measure intervals between `prepared` events, RPC acknowledgements between `accepted` events and actual inclusion using both EL block timestamps. A 16-claim proof can exceed the raw signatures in size.

On interruption use the paced-capable binary for all commands. Reconcile any `pending` group as described below. A remaining local stage survives `resume`. Run `check` and continue with the same `-slot-paced` command. Never downgrade a staged vault, discard a stale stage or rebroadcast it manually. Investigate any mismatch before continuing.

## Interpret events and recover

- `prepared` means the signed Mode 1 bytes, transaction IDs and nonces are durable in the encrypted vault. Only the aggregate wrapper is sent to `eth_sendDependencyWrapper8288`.
- `accepted` means the selected EL returned the exact ordered IDs. It does not imply inclusion.
- `included` requires successful matching receipts and membership in the canonical blocks on both ELs. Independently compare nonzero finalized checkpoints on both BNs and verify that finality advances beyond the included payloads.
- For GPU evidence, correlate the proof SHA-256 in Sender stderr with Builder logs and increasing coordinator CUDA counters. Check `uploaded=16`, `remote_hit=true` and `small_cpu=false`. A Builder may reuse the submitted proof.

After an error, interruption or timeout with an unresolved submission, resume using the same vault and manifest. The default `-timeout 90s` applies separately to proving and waiting for receipts. Only read requests automatically back off on HTTP 429.

```bash
"$CLIENT" resume "${args[@]}" -timeout 120s
```

This sender command is independent of the operator’s `p0_start resume` for stopped nodes. It polls the original IDs without signing, proving or submitting again. After inclusion it advances the stored nonce floor. If there is no pending submission, run `check` before continuing. For a partial inclusion, a failed receipt, a nonce regression or disagreement, stop and investigate the two nodes, pool and canonical history. Never delete the vault to clear a pending submission.

Only after independent reconciliation confirms a lost submission, use `"$CLIENT" resume "${args[@]}" -rebroadcast`. The sender requires every transaction and receipt to be absent on both RPCs and all nonces unchanged. It resends the identical persisted bytes once. RPC absence alone cannot establish that a remote pool is empty. Never restore a stale wallet backup while the original writer may still be active.
