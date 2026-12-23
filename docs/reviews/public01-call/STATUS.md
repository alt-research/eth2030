# Public-01 call consistency

## Cause and scope

The public-01 Engine reconstructs calldata gas fields. With `EIP7706HashFields=false`, the Lighthouse-compatible RLP encoding omits them. The same block hash could therefore charge an extra 32 wei for an unfunded identity call with `0x1234` while resident and zero after decoding. Before this change, an actual local HTTP call against the Amsterdam fixture failed with RPC -32015.

Simulation now uses only committed calldata fee fields. A non-validating call with all price fields zero also skips the separate monetary surcharge on networks that commit those fields. The change applies to both ordinary execution paths, including estimates. Execution gas, intrinsic gas, value and caller identity remain intact. The [EIP-7706 transaction charging rules](../../../refs/EIPs/EIPS/eip-7706.md), validation, header encoding, block hashes, signatures and fork settings are unchanged.

## Qualification on 2026-12-23 UTC

- Source `49109e417a7e24eb0df663e5d6682683fbfac655` on master `29f1e691`. Both binaries identified the tested source. Vet, all 12 historical baseline comparisons and the Hegota A–E and native checks passed. The [previous reports](qualification-history/receipt.json) were archived byte for byte.
- The full and race executions each covered 263 packages and passed identical sets of 27,494 named tests and subtests. The previous 49 named skips were unchanged. All 233 named LeanVM race cases passed. Both Python checker modes passed 183 cases each.
- Local HTTP checks used latest, number and canonical hash selectors, including cold historical reads and restart. Focused tests cover explicit price, zero caps, unfunded value, estimation, committed fees and normal validation. The public block timestamps, gas limits and base fees were also replayed against an isolated identity precompile before and after header serialization. This comparison used synthetic state.

## Public samples

Read-only EL RPC and Dora downloads provided the transactions, receipts, commitments and proof bytes. The replay rebuilt the 32 transaction IDs and their sorted dependency sets, resolved the signing hash sentinels and ran `public8288.Verifier.VerifyCommitments` with the pinned v6 package. Both proofs passed.

| Execution height | Beacon slot | Claims | Bytes | Proof Keccak-256 |
| --- | --- | ---: | ---: | --- |
| 19741 | 19783 | 16 | 168080 | `0xaf6d117b1519e8f4bfd87ebec04f29cf172870dcf94238787b364b8222eb1559` |
| 19749 | 19791 | 16 | 168432 | `0x6066e57fe3c9738a67d1074925738358cb68491a091623068559bb77b5380c08` |

The [Blockscout fix](https://github.com/fyInALT/blockscout/pull/2) covers conflict handling and download recovery. No running devnet service was changed. Live validation of the upgraded RPC and direct private Lighthouse comparison remain deployment checks.
