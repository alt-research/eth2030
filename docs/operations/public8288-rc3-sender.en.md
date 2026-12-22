# Send fresh Mode 1 transactions on a persistent RC3 devnet

Run `p0-sender` on the **client host**, as the owner of the existing Sidecar sockets. It signs locally and submits one proof-bearing wrapper to a single EL. Both ELs must confirm every transaction before the next batch. This tool generates fee-paying wallet verification traffic with no value transfer. It does not run the nodes, change genesis, manage VC keys or start GPU workers.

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

The examples use Bash on Linux amd64, Python 3 with ctypes, OpenSSL, a private local filesystem and the verified RC3 client package. Start in a shell with the operator environment. Adjust paths to the existing installation.

```bash
set -euo pipefail
umask 077
export RUN=/srv/p0/run-01 P0_HOME=/srv/p0/public-01
export BUILD="$RUN/build" S3_TENANT_PLAN="$RUN/plan"
export CLIENT="$HOME/.local/bin/p0-sender"
export WALLET="$HOME/.local/share/p0/public-01"
export KEY_PASS="$HOME/.config/p0/public-01.pass"
mkdir -p "$(dirname "$CLIENT")" "$(dirname "$WALLET")" "$(dirname "$KEY_PASS")"
echo "6d209d304bdfab95077ae9b1c426df9b25fea86bb1f37159f6491e391b8cd943  $BUILD/n.nupkg" | sha256sum -c -
```

For the prebuilt add-on, verify the archive digest received through an independent channel before extraction. From the extracted directory run the following commands.

```bash
sha256sum -c SHA256SUMS
echo '44ede5cbadef9e2284afd2cf0eaaa127e4442ddb451a6b615eaae10c4bbabcff  p0-sender-linux-amd64' | sha256sum -c -
install -m 0700 p0-sender-linux-amd64 "$CLIENT"
```

For a source build, use a separate checkout containing the sender commit or copy the kit's `pkg/devnet/public8288/sender` directory into a **disposable copy** of the tagged tree. Keep the live pinned checkout clean. Run from the build copy's root with Go 1.26.8.

```bash
(
  cd pkg
  export P0_SENDER_NUPKG="$BUILD/n.nupkg"
  go test -count=1 -mod=readonly ./devnet/public8288/sender
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false \
    -mod=readonly -o "$CLIENT" ./devnet/public8288/sender
)
```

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

Wait for both ELs and BNs to agree on the chain and for finality to advance. Supply the independently authenticated SHA-256 of this chain's `release/manifest.json`, in lowercase hex without a prefix. The RC3 archive and inventory digests are different. Recreate the environment and arrays on every new shell.

```bash
export MANIFEST_SHA256="${MANIFEST_SHA256:?set the approved chain manifest digest}"
args=(-dir "$WALLET" -password-file "$KEY_PASS" -package "$BUILD/n.nupkg"
      -manifest "$P0_HOME/release/manifest.json" -manifest-sha256 "$MANIFEST_SHA256"
      -plan "$S3_TENANT_PLAN/plan.json" -tenant alpha
      -rpc http://127.0.0.1:8545 -peer http://127.0.0.1:8546)
policy=()
# For an existing 1–15 wallet chain only, explicitly select the local prover.
# policy=(-allow-small-cpu)
"$CLIENT" check "${args[@]}" "${policy[@]}"
"$CLIENT" send "${args[@]}" "${policy[@]}" -batches 1
```

`check` validates chain ID 8288002, the exact genesis, profile, local route, wallet code, fee coverage and both canonical nonces. It does not submit a GPU job. One verified `send` exercises the complete route. For beta use `-tenant beta` and swap the two EL URLs. Use two distinct loopback endpoints. Leave the certificate-checked plan and sockets available even for a small batch.

The default `-max-fee 1000000000` is a total budget per transaction in wei. The tip cap is 1 wei per gas. If the base fee exceeds the budget, review the fee and balance before increasing the budget. RC3 maps pending nonce reads to the canonical head. Keep these wallets exclusive to this sender. It reads both heads before signing and again after proving.

For optional light traffic, run this foreground command after the first batch succeeds.

```bash
"$CLIENT" send "${args[@]}" "${policy[@]}" -batches 0 -interval 8s
```

Eight seconds is a minimum spacing within this process. Signing, proving, EL admission and receipt waits can reduce throughput. Use a positive `-batches` for bounded traffic. Interrupting the sender leaves the operator network up. Do not configure automatic restart or an external retry loop.

## Interpret events and recover

- `prepared` means the signed Mode 1 bytes, transaction IDs and nonces are durable in the encrypted vault. Only the aggregate wrapper is sent to `eth_sendDependencyWrapper8288`.
- `accepted` means the selected EL returned the exact ordered IDs. It does not imply inclusion.
- `included` requires successful matching receipts and membership in the canonical blocks on both ELs. Independently compare nonzero finalized checkpoints on both BNs and verify that finality advances beyond the included payloads.
- For GPU evidence, correlate the proof SHA-256 in Sender stderr with Builder logs and increasing coordinator CUDA counters. Check `uploaded=16`, `remote_hit=true` and `small_cpu=false`. A Builder may reuse the submitted proof.

After an error, interruption or timeout with an unresolved submission, resume using the same vault and manifest. The default `-timeout 90s` applies separately to proving and waiting for receipts. Only read requests automatically back off on HTTP 429.

```bash
"$CLIENT" resume "${args[@]}" -timeout 120s
```

This polls the original IDs without signing, proving or submitting again. After inclusion it advances the stored nonce floor. If there is no pending submission, run `check` before continuing. For a partial inclusion, a failed receipt, a nonce regression or disagreement, stop and investigate the two nodes, pool and canonical history. Never delete the vault to clear a pending submission.

Only after independent reconciliation confirms a lost submission, use `"$CLIENT" resume "${args[@]}" -rebroadcast`. The sender requires every transaction and receipt to be absent on both RPCs and all nonces unchanged. It resends the identical persisted bytes once. RPC absence alone cannot establish that a remote pool is empty. Never restore a stale wallet backup while the original writer may still be active.
