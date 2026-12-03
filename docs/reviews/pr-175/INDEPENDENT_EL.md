# Independent EL acceptance boundary

Observed December 1, 2026 (Asia/Shanghai). This is a source audit, not an
execution result or a claim that the independent implementation is invalid.
Two ETH2030 ELs running with an independent CL do not close this acceptance.

## Available independent implementation

The [comparison repository](https://github.com/lambdaclass/pq-hegota-comparison)
identifies the ethrex A2 M1 implementation at
[`af1dc758683ff2adab621dc75077361ef2978db7`](https://github.com/lambdaclass/ethrex/commit/af1dc758683ff2adab621dc75077361ef2978db7),
with measured tree `d4f4ef78b0af831716176769f807434294cc4e94`, targeting the same
PROOF proposal revision `9c7074e01b8698e057aa46363761a902f4e3edd8`.
Its published [compatibility record](https://github.com/lambdaclass/pq-hegota-comparison/blob/main/COMPATIBILITY.md)
states that its tests did not run a multi-node network or a CL driving the EL.
Its [limitations](https://github.com/lambdaclass/pq-hegota-comparison/blob/main/LIMITATIONS.md)
also preserve the A2 gas-regression qualification caveat. Published measurements
are useful reference evidence; they are not this repository's network results.

## Explicit differences to reconcile before a mixed network

| Surface | Independent pinned source | Current ETH2030 private campaign | Required acceptance |
| --- | --- | --- | --- |
| Verifier addresses | secp256k1 `0x12`, P-256 `0x13`, leanSPHINCS `0x14` | Explicit `0x1001`, `0x1002`, `0x1003`; current local guard reserves the lower range | Choose a separate mutually agreed experiment assignment, verify active-map collisions and rebuild/sign the cases; no official address is implied |
| Engine capabilities | Advertises `engine_newPayloadV1` through `V5`, `engine_forkchoiceUpdatedV1` through `V4`, and `engine_getPayloadV6` | Independent Heze CL campaign consumes native `newPayloadV6` and `forkchoiceUpdatedV5` | Select an actually compatible CL/API contract or an upstream native implementation; do not synthesize satisfaction/validity in the proxy |
| Adoption revision | Must be checked independently of the PROOF rewrite | Immediate and #12716 deferred candidates are separate profiles | Pin and compare the same revision; no mixed semantics |
| Gas and state | Published report retains A2 gas caveats | Exact intrinsic, 2D reservation, proof charge and payer deltas are checked | Run the same raw transactions with independent state/receipt/root oracles; retain each mismatch |

The verifier constants are in the pinned
[`transaction.rs`](https://github.com/lambdaclass/ethrex/blob/af1dc758683ff2adab621dc75077361ef2978db7/crates/common/types/transaction.rs).
The capability inventory is in pinned
[`engine/mod.rs`](https://github.com/lambdaclass/ethrex/blob/af1dc758683ff2adab621dc75077361ef2978db7/crates/networking/rpc/engine/mod.rs).
A capability-list observation is not a runtime test of every unadvertised
method. No mixed-client network is claimed on that basis.

## Closure conditions

Archive the selected independent EL/CL sources, configuration and binary/image
identities. Run the shared six-field/hash/gas/authorization cases before network
startup, with every divergence retained. Then run signed gossip/admission,
build/import, receipt/state/root comparisons, invalid controls, finality,
reorg and restart under the same profile. Require raw results from both clients.
Official devnet release pins, verifier assignments and unresolved witness/FOCIL
compositions remain separate gates. M1's independent-EL item stays open until
these observations exist; it cannot be closed by the two-native-EL campaign.
