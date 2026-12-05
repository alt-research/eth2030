# Private fresh-genesis PQ request contracts

This is the explicit `pq-fe2a31bd-xmss-v1` request subprofile of
`pq8288-87000095-sighash-v1`. Enable it with `pq8288.requests` in genesis.
It implements the ten-family request composition from consensus-specs
`fe2a31bd5314a673b4fcb21ae8b6a353ca824f35`. Published EIP-8205 at
`26eb9245919439fad389fc6802a34f9589aa1929` still describes BLS verification on
CL and leaves contract bytecode/addresses TBD. The PQ feature instead requires
EL XMSS verification and omits signatures from emitted records. The following
contract addresses, ABI, ownership domain, fee targets and verifier gas are
**private network choices**, not upstream assignments.

| Role | Private address | Request type | Emitted record | Drain cap | Fee target |
| --- | --- | --- | --- | --- | --- |
| Validator preregistration | `0x00000000000000000000000000000000000081b7` | `0x07` | XMSS key32 + withdrawal credentials32 + VRF root32 | 64 | 16 |
| Builder preregistration | `0x00000000000000000000000000000000000081b8` | `0x08` | XMSS key32 + withdrawal credentials32 | 4 | 1 |
| Voluntary exit | `0x00000000000000000000000000000000000081b9` | `0x09` | XMSS key32 | 16 | 4 |

For a user submission, calldata is the emitted record followed by the exact
2,404-byte XMSS signature. The message is
`keccak256(domain32 || chain_id_BE32 || contract_address_BE32 || emitted_record)`,
where `domain32 = keccak256("eth2030 private pq8288 request ownership v1")`.
All record bytes, chain and role are bound. Zero keys are rejected. Any actual
leaf index carried by a valid signature is accepted. Signing tools must reserve
a fresh leaf durably before signing each different message; these contracts
never require reusing the EIP-8483 registration leaf zero.

Verifier `0x00000000000000000000000000000000000081a4` takes
`key32 || message32 || signature2404`, costs exactly 13,300 execution gas, and
returns a 32-byte zero/one word for completed invalid/valid verification. It
uses the hash-pinned disposable leanVM 0.19.2 worker, not a signature stub.
Panic, process failure, worker saturation and unavailable backend abort local
execution. An EVM-local failure journal survives reverted or caught nested calls;
such failures cannot publish a receipt or mark a block cryptographically invalid.

Queues use EIP-8205's storage slots 0 excess, 1 current-block count, 2 head, 3 tail,
then packed 32-byte record words from slot 4. Fees are
`fake_exponential(1, persisted_excess, 17)`, with checked uint256 arithmetic.
Submissions in a block share its opening fee. The system call updates excess
with that block's count and the role's target, then clears count. Accepted
records emit anonymous `LOG0`; overpayment is not refunded. An empty, zero-value
user call returns the current fee. Other user input widths revert.

Private outstanding queue capacity is 4,096 records. This admission bound is
separate from each per-payload drain cap. Permissionless replay of the same
signed bytes is allowed; as in EIP-8205, preregistration expiry/admission and exit
eligibility are enforced by CL. Replaying bytes does not sign a new XMSS message.
System calls from `0xfffffffffffffffffffffffffffffffffffffffe` have 30,000,000
dedicated gas, drain in FIFO order, clear consumed storage and reset empty
pointers. A nonempty system input disables admission through the inhibitor;
the next empty system call re-enables it. Missing code or system-call failure
invalidates finalization atomically, including earlier queues and withdrawals.

Genesis must explicitly allocate the frozen runtime at each address with nonce
1 and empty queue storage. Queues begin active with excess zero. Both ordinary
genesis validation and the native JSON loader reject missing/replaced runtimes
or nonempty queues. No fork/import path installs or repairs allocations. The
post-PQ private profile stops producing legacy `0x05/0x06` EIP-8483 requests;
their code, configurations and historical tests remain available.

`RequestQueue.yul` compiles with Solidity `0.8.38+commit.1835d247`, optimizer 200,
Osaka target. `generate.py` freezes `runtimes.json`, records source SHA-256 and
refuses to overwrite different artifacts. Set `SOLC` to the pinned compiler
command and regenerate to a temporary `--output` path to compare. Native tests
verify real signatures across disposable processes; independent Geth EVM tests
compare actual admission/drain state. Those tests do not replace CL/EL/VC process
finality or exact-head hosted CI acceptance.
