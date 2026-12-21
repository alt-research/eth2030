# Experimental PROOF wallet

This reference targets EIP-8141 candidate `c7dc1a49` and, for migration,
EIP-8298 candidate `8e888ebe`. It never selects a public fork or deploys a
contract automatically. `Runtime()` embeds the selected leanSPHINCS verifier
address and checks `HASCLAIM(verifier, stored_key, TXPARAM(SIG_HASH))`.

Slot 0 is the primary key commitment. Slot 1 is a recovery key commitment, or
zero to disable recovery. Either key grants full authority; this is not a
multisig. Each 64-byte signed self-call is `uint256(command) || bytes32(key)`:
command 1 replaces the nonzero primary, and command 2 replaces/disables recovery.
The execution branch requires SENDER mode, `CALLER == ADDRESS`, and the same
transaction sender. VERIFY grants the frame's allowed approval scope only after
authenticating the complete canonical transaction. The runtime has no modules,
DELEGATECALL, SETCODEFROM, ECDSA administrator or arbitrary recovery bypass.

`MigrationRuntime(template)` is the explicitly delegated EOA bootstrap. Its
secp256k1 address claim authenticates a self-call containing two key commitments.
The call writes them and adopts the pinned immutable PQ template. The resulting
account keeps its address, assets and nonce; it can no longer authorize through
the bootstrap's classical path. Deployment manifests must bind the actual
template address and runtime hash. The native acceptance uses a real legacy
token holder and real signatures, rather than treating code replacement alone
as an asset migration demonstration.

`SponsorRuntime(key)` is a non-canonical paymaster with an immutable PQ key.
It reads no sponsor storage, as generic public validation permits SLOAD only
on the transaction sender. It approves payment for a canonical transaction
signed by that key and has no withdrawal or key-update entry point. Funding
can therefore leave this fixture only as authorized fees. A new sponsor key
requires a new instance. The normal public-pool reservation/quota rules apply.

`contracts/DemoAssets.sol` provides a bounded ERC-20, factory, owner-checked
spender and intentional reverter. It is compiled with solc
`0.8.38+commit.1835d247`; settings, ABI, creation/runtime bytes and source hash
are retained in `contracts/demo-assets.json`. Rebuild with
`python3 tools/hegota/build_frame_wallet_fixtures.py` from the repository root.
These fixtures do not certify third-party DApps, ERC-1271, legacy permits,
NFTs, bridges or PQ security outside account authorization.

Sources: [pinned EIP-8141](../../../specs/hegota/experiments/proof-hasclaim-native/eip-8141.md),
[pinned EIP-8298](../../../specs/hegota/experiments/pq-8288-i0-i2/eip-8298-8e888ebe.md),
[ERC-20](https://eips.ethereum.org/EIPS/eip-20).

## Explicit mode5 profile

`DependencyRuntime8288()` is a separate immutable runtime; it does not change
`Runtime()` or any historical HASCLAIM contract bytes. Store full 32-byte
`PK.seed || PK.root` values in slots0/1. The mode5 runtime scans raw frame data
with FRAMEPARAM/FRAMEDATACOPY and accepts only a scheme0x10 declaration with a
zero raw message and a complete nonzero stored primary/recovery key. Zero is
resolved to the containing transaction's canonical signature hash by the
protocol, not by changing those raw bytes. A mode3 claim is not authorization
for this runtime. Signed SENDER self-calls use the same rotation commands.

Deployment must explicitly select the mode5 genesis profile and install this
runtime and its public-key slots together. Keys from public qualification
fixtures must never be used for funded wallets. The native component test
signs the actual transaction with the public test SPHINCS key, verifies its
direct wrapper and real aggregate block proof, and requires identical replay
state roots. This does not close production key tooling or full devnet gates.
