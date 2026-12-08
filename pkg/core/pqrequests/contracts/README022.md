# Private native SDK0.22 execution requests

This is the separately selected `pq780d3d1f-xmss022-v1` request subprofile of
`dependency8288`. It follows PQ consensus-specs
`780d3d1f6f2d70e54adf277ae124a53b95011bc2`: validator/builder preregistration
binds an XMSS key before deposit; voluntary exits are execution requests.
After PQ activation, the old validator/builder PQ-registration handlers are
removed. Their committed lists are still bounded; they cannot rotate a live
validator's fixed VRF identity.

The addresses, ownership domain, fee schedule, gas price and bytecode here
are explicit private-genesis choices. They are not published EIP assignments.
The historical2404-byte request subprofile and all its frozen artifacts remain
unchanged. Merely changing the profile name in an existing genesis is rejected.

## Selection and allocation

Set `dependency8288.requests` to `pq780d3d1f-xmss022-v1` in an otherwise valid
source-pinned mode5 fresh genesis. Allocate the result of
`config.NativePQGenesisRequestContractAlloc()` before computing the genesis
state/header. Genesis validation requires exactly these1556-byte runtimes,
nonce1, empty queues and no code at the private verifier address. Import and
fork processing never install or repair them. Native request verification uses
the configured SDK0.22 dependency worker; it does not require an SDK0.19 worker.

| Request | Private address | Tag | Unsigned emitted record | Per-payload cap |
| --- | --- | --- | --- | --- |
| Validator preregistration | `0x00000000000000000000000000000000000081b7` | `0x07` | XMSS key32 + withdrawal credentials32 + VRF root32 |64 |
| Builder preregistration | `0x00000000000000000000000000000000000081b8` | `0x08` | XMSS key32 + withdrawal credentials32 |4 |
| Voluntary exit | `0x00000000000000000000000000000000000081b9` | `0x09` | XMSS key32 |16 |

A submission is `record || signature1556`. Its message is
`keccak256(domain32 || chain_id_BE32 || contract_address_BE32 || record)`, where
`domain32 = keccak256("eth2030 private pq780d3d1f request ownership sdk022 v1")`.
The Go signing-message helper and an independent Rust fixture generator agree
on every byte. Key, credentials, VRF, chain and contract role are bound.
The SDK verifies the signature's actual carried leaf; no slot or fixed PoP leaf
is substituted. A production signer must durably reserve a fresh global leaf
and advance its independent fence before signing a different message.

The private verifier at `0x00000000000000000000000000000000000081a4` accepts
`key32 || message32 || signature1556`, with the existing private13300-gas
assignment. It returns a32-byte zero/one word for completed invalid/valid
verification. Invalid signatures revert admission normally. An unavailable,
saturated or failed native worker is a local execution failure: it must not
produce a receipt or retain transaction state, fees, nonce or gas reservations.
RPC override maps preserve the selected signature family while rebinding their
failure journal to the actual EVM execution.

## Queue behavior and qualification

Storage slots, FIFO packing, admission/inhibitor rules, outstanding4096 bound,
fee exponent17 and role targets16/1/4 follow the retained private queue design.
A successful submission emits an anonymous request log. Under active EIP-7708,
the nonzero value transfer also emits its required preceding Transfer log.
The drained records contain no signature. Preregistration expiry, membership,
matching deposits and exit eligibility remain CL rules.

`RequestQueue022.yul` and `generate022.py` use the same pinned
`0.8.38+commit.1835d247` compiler,200-run optimizer and Osaka target. The separate
`runtimes022.json` freezes source hash, domain and bytecode. CI regenerates both
old and native artifacts and compares exact bytes.

The mandatory native campaign is:

```bash
bash pkg/research/dependency8288/qualify.sh /path/to/new/component-evidence
```

It retains the original prove/merge/prune/recursive/header controls and adds
real SDK0.22 request fixtures. Go tests execute all three roles through ordinary
transactions, the latest Frame dispatcher, request drainage and an independent
Geth interpreter/storage-root comparison. Wrong key/message/leaf/role/chain,
credentials/VRF mutation, old signature width and native outage are covered.
No signature-success stub, skipped test or changed historical expected root
qualifies this path.

The worker's `--public-pq-request-fixtures` command has no seed/message input
and signs only fixed, explicitly public test messages/keys. Those pruned keys
are not full-tree KATs and must never be used as network operator keys.
The production fenced request-signing CLI, native genesis/runbook integration,
paired CL consumption/deposit/exit lifecycle, external builder, complete private
devnet and final hosted CI remain separate acceptance gates.
