// Editorial descriptions of protocol behavior. Implementation status and evidence
// live in the tracker. Keep these diagrams independent of fork scheduling.
export type ExampleKind = 'fees' | 'schedule' | 'auction' | 'inclusion' | 'frames' | 'blobs';

export type Schematic =
  | [
      kind: 'flow' | 'join' | 'split' | 'opcode' | 'history' | 'cells' | 'recover' | 'tree',
      left: string,
      middle: string,
      right: string,
    ]
  | [kind: 'packet', name: string, first: string, second: string, third: string]
  | [kind: 'exchange', sender: string, request: string, receiver: string, reply: string]
  | [kind: 'compare', labelA: string, a: number, labelB: string, b: number, unit: string];

export type Diagram = [ExampleKind] | Schematic;

export type Mechanism = {
  purpose: string;
  note: string;
  diagram: Diagram;
  related: string[];
};

function describe(purpose: string, diagram: Diagram, note: string, related: (number | string)[]): Mechanism {
  return {
    purpose,
    diagram,
    note,
    related: related.map((id) => (typeof id === 'number' ? 'eip-' + id : 'feature-' + id)),
  };
}

// EIP numbers refer to the corresponding documents in refs/EIPs. Examples
// illustrate one case, and field diagrams intentionally omit unrelated fields.
const proposals: Record<number, Mechanism> = {
  1559: describe(
    'Each unit of gas pays a base fee that is burned and a tip for the block’s fee recipient.',
    ['fees'],
    'Raise the base fee to see how the fee cap limits the tip. The sender keeps any unused allowance.',
    [4844, 7918, 7999],
  ),
  7928: describe(
    'A block records which accounts and storage slots each transaction touches, including the values it writes.',
    ['schedule'],
    'A scheduler can use these accesses to find independent work. The result must still match block order.',
    [8159, 8189, 2930],
  ),
  7732: describe(
    'A builder supplies the execution payload while a proposer chooses a bid for the beacon block.',
    ['auction'],
    'The beacon block commits to a bid before the builder reveals the payload.',
    [8282, 7898, 'distributed-block-building'],
  ),
  7805: describe(
    'A committee publishes transaction lists that attesters check before voting for the next block.',
    ['inclusion'],
    'An attester checks listed transactions against the proposed block and its remaining gas.',
    [7547, '1-eth-includers', 7732],
  ),
  7702: describe(
    'An account can authorize another address’s code to run in its own context.',
    ['flow', 'Signed permit', 'Delegation', 'Code lookup'],
    'The account stores a pointer to the delegate. Calls use the delegate’s code with the original account’s address and storage.',
    [7701, 4337, 8141],
  ),
  7701: describe(
    'Contracts can set the rules for authorizing transactions and paying for gas.',
    ['split', 'Validation', 'Sender check', 'Gas sponsor'],
    'Authorization and fee payment can involve different contracts. Both checks must pass before execution.',
    [8141, 4337, 7702],
  ),
  8070: describe(
    'Execution nodes can sample blob cells instead of downloading every blob in the pool.',
    ['cells', 'Blob pool', 'Custody cells', 'Sample check'],
    'For most incoming blob transactions a node requests cells aligned with its custody assignment. It still fetches some blobs in full.',
    [7594, 8136, 4844],
  ),
  7685: describe(
    'Execution contracts send typed requests to the consensus layer through a common interface.',
    ['flow', 'EL contracts', 'Request list', 'Beacon state'],
    'Requests are grouped by type. A hash in the execution header commits to the list passed to consensus.',
    [6110, 7002, 8282],
  ),
  7708: describe(
    'ETH transfers produce logs that wallets and indexers can follow.',
    ['split', 'ETH transfer', 'Balances', 'Transfer log'],
    'A transfer inside a contract call can be visible in the receipt, so an indexer can find it without replaying the call trace.',
    [7975, 7745, 8246],
  ),
  7918: describe(
    'Blob pricing takes the execution cost of processing blobs into account.',
    ['join', 'EL base fee', 'Blob price', 'Reserve test'],
    'Below the reserve price, the excess blob gas calculation skips its usual target deduction. This puts upward pressure on the next blob fee.',
    [4844, 1559, 7516],
  ),
  7904: describe(
    'Benchmarks compare the time spent running EVM operations with the gas charged for them.',
    ['join', 'Run time', 'Gas charged', 'Time per gas'],
    'The analysis highlights operations that consume more compute per gas. The report makes no gas schedule changes.',
    [8038, 2780, 150],
  ),
  7778: describe(
    'Gas refunds reduce the sender’s bill while preserving the block’s execution budget.',
    ['split', 'Gas used', 'Block total', 'User bill'],
    'If a storage clear earns a refund, the sender pays less. The full work still counts toward the block gas limit.',
    [3529, 2200, 7825],
  ),
  2780: describe(
    'Intrinsic gas reflects the resources a transaction needs before execution starts.',
    ['join', 'Base cost', 'Extra work', 'Intrinsic gas'],
    'A plain ETH transfer to an existing account still costs 21,000 gas. Creating an account adds work and a separate charge.',
    [8037, 8038, 7702],
  ),
  8037: describe(
    'A separate meter prices the persistent state a transaction creates.',
    ['join', 'New bytes', 'Cost per byte', 'State gas'],
    'New storage slots and deployed code add bytes to the state. A cost per byte ties their price to a state growth target.',
    [8038, 2780, 7954],
  ),
  8038: describe(
    'State access and state modification carry distinct gas charges.',
    ['packet', 'State operation costs', 'Access', 'Write', 'Creation'],
    'Reading a cold account pays for the lookup. A write incurs an extra charge, with new state priced separately.',
    [2929, 8037, 2200],
  ),
  7623: describe(
    'A minimum gas charge limits how much calldata a block can carry.',
    ['join', 'Standard gas', 'Data floor', 'Higher cost'],
    'A data-heavy transaction with little execution can hit the floor. More compute can move the standard charge above it.',
    [7976, 7981, 7706],
  ),
  7976: describe(
    'A higher floor makes calldata-heavy transactions more expensive.',
    ['compare', 'Old nonzero byte', 40, 'Proposed byte', 64, 'gas'],
    'The previous floor charged 10 gas per zero byte and 40 per nonzero byte. The proposal charges 64 for either byte.',
    [7623, 7981, 7706],
  ),
  7981: describe(
    'Addresses and storage keys in access lists count toward the data floor.',
    ['join', 'Calldata', 'Access list', 'Floor charge'],
    'Moving data from calldata into an access list still consumes block space. Both encodings contribute to the minimum charge.',
    [2930, 7623, 7976],
  ),
  7997: describe(
    'A common factory lets developers deploy a contract to the same address across chains.',
    ['join', 'Factory', 'Salt + code', 'Address'],
    'CREATE2 uses the deploying factory’s address, a salt and the initcode hash. Keeping those inputs identical gives the same destination.',
    [7610, 3860, 7702],
  ),
  7610: describe(
    'Contract creation fails if the destination already has nonempty storage.',
    ['split', 'Storage test', 'Empty', 'Occupied'],
    'An empty storage trie passes this check. Existing storage blocks deployment even when the destination has no code and a zero nonce.',
    [6780, 7997, 8246],
  ),
  7954: describe(
    'Larger contract and initcode limits allow more logic in a single deployment.',
    ['compare', 'Current code cap', 24, 'Proposed cap', 64, 'KiB'],
    'The proposed runtime limit rises to 64 KiB. The corresponding initcode limit rises from 48 to 128 KiB.',
    [170, 3860, 8037],
  ),
  7939: describe(
    'CLZ counts zero bits before the first set bit of a 256-bit word.',
    ['opcode', '0x01', 'CLZ', '255'],
    'The value one has a single set bit in the last position. A word with no set bits returns 256.',
    [3855, 8024, 5656],
  ),
  8024: describe(
    'Three instructions let EVM code copy or reorder items deeper in the stack.',
    ['opcode', 'A  B  C', 'EXCHANGE', 'A  C  B'],
    'In this example A is the top item. EXCHANGE swaps the two values beneath it without disturbing A.',
    [3855, 3540, 7939],
  ),
  7843: describe(
    'Contracts can read the beacon slot corresponding to the current block.',
    ['opcode', 'Block slot', 'SLOTNUM', 'Slot number'],
    'A skipped slot advances the slot counter without adding a block. Contracts can distinguish slot time from block height.',
    [4788, 2935, 'quick-slots'],
  ),
  7975: describe(
    'Peers can fetch part of a large receipt list and resume from an offset.',
    ['exchange', 'Sync node', 'Block + offset', 'Peer', 'Receipt slice'],
    'A bounded reply can cover only part of a block. The next request continues from the first missing receipt.',
    [7708, 7745, 8159],
  ),
  8159: describe(
    'Peers can request block access lists directly for synchronization and execution.',
    ['exchange', 'Sync node', 'Block hashes', 'Peer', 'Access lists'],
    'The requester identifies blocks by hash. Returned lists can be checked against the commitments in their headers.',
    [7928, 8189, 7975],
  ),
  8141: describe(
    'A transaction is a series of contract calls that can validate, pay for and execute an operation.',
    ['frames'],
    'An account can authorize a call while a paymaster approves the fee. Each frame has its own gas budget.',
    [7701, 7702, 4337],
  ),
  7547: describe(
    'A proposer can name transactions for inclusion in a subsequent block.',
    ['flow', 'Proposer', 'Signed list', 'Next block'],
    'The list commits to inclusion requirements. A transaction already included in the proposing block can satisfy its requirement early.',
    [7805, 7732, '1-eth-includers'],
  ),
  7742: describe(
    'Consensus controls the maximum and target number of blobs per block.',
    ['split', 'CL settings', 'Limit check', 'Target to EL'],
    'Consensus checks the maximum. Execution receives the target it needs for the blob fee calculation.',
    [7691, 4844, 7898],
  ),
  7898: describe(
    'The execution payload can travel separately from the beacon block that commits to it.',
    ['split', 'Payload', 'Header in CL', 'Data + proof'],
    'The beacon block carries the header. Nodes also need the matching payload and its inclusion proof before import.',
    [7732, 7742, 'fast-payload-broadcast'],
  ),
  7706: describe(
    'Calldata gets its own gas budget and base fee alongside execution and blob gas.',
    ['packet', 'Fee dimensions', 'Execution', 'Blobs', 'Calldata'],
    'Demand for one resource changes its own base fee. A transaction can express separate limits for each dimension.',
    [7999, 7623, 1559],
  ),
  6404: describe(
    'SSZ gives transaction fields a structure that supports selective proofs.',
    ['tree', 'Tx field', 'Merkle path', 'Tx root'],
    'A verifier can authenticate a selected field against the transaction root without receiving the full transaction.',
    [7807, 2718, 7495],
  ),
  7807: describe(
    'Execution blocks use SSZ to make block data easier to prove and access.',
    ['tree', 'Block field', 'SSZ branch', 'Block root'],
    'Structured fields give a verifier a path from a value in the block to the root that commits to it.',
    [6404, 7688, 7916],
  ),
  7745: describe(
    'A scalable index helps clients find matching event logs across blocks.',
    ['flow', 'Log query', 'Index lookup', 'Candidates'],
    'An address or topic narrows the search to likely matches. Clients can then inspect the receipts for the exact events.',
    [7708, 7975, 4444],
  ),
  7916: describe(
    'A progressive SSZ list grows its Merkle tree as more elements arrive.',
    ['tree', 'List item', 'Subtree', 'List root'],
    'Small lists need fewer hashes because the structure grows in stages instead of reserving a full tree up front.',
    [7495, 7688, 7807],
  ),
  7495: describe(
    'SSZ container fields keep stable positions as new fields are introduced.',
    ['tree', 'Field index', 'Stable path', 'Root'],
    'A proof can keep using the same field index across compatible schema changes. The active fields identify which positions are present.',
    [7916, 7688, 6404],
  ),
  7691: describe(
    'Higher blob targets let rollups publish more data in each block.',
    ['compare', 'Previous target', 3, 'New target', 6, 'blobs'],
    'The target doubles from three to six blobs per block. The maximum rises separately from six to nine.',
    [4844, 7742, 7594],
  ),
  8077: describe(
    'A transaction announcement includes the sender and nonce before a peer requests the body.',
    ['packet', 'Announcement fields', 'Tx hash', 'Sender', 'Nonce'],
    'Peers can spot transactions competing for the same account nonce and decide which bodies to fetch.',
    [8070, 2718, 'sharded-mempool'],
  ),
  8025: describe(
    'A validator could use a valid execution proof to check a block without replaying every transaction.',
    ['split', 'Block check', 'Local replay', 'Verify proof'],
    'The proposal keeps local execution available. The proof path needs a proof for the specific state transition being verified.',
    ['mandatory-proofs', 'canonical-zkvm', 8079],
  ),
  7999: describe(
    'One fee budget can cover several independently priced resources.',
    ['join', 'Compute fee', 'Data fee', 'Total fee'],
    'The transaction declares a maximum total fee. The combined price of its resource use must fit that budget.',
    [7706, 1559, 8037],
  ),
  7864: describe(
    'A binary state tree groups account metadata, code and storage in one structure.',
    ['tree', 'State leaf', 'Binary path', 'State root'],
    'Leaves with a shared stem form groups of 256. Nearby values can share most of their proof path.',
    [4762, 1186, 'decentralized-state'],
  ),
  7885: describe(
    'A precompile exposes forward and inverse number theoretic transforms to contracts.',
    ['opcode', 'Coefficients', 'NTT', 'Evaluations'],
    'The forward operation changes a polynomial’s representation. The inverse operation returns it to coefficient form.',
    [8051, 2537, 'pqc-suite'],
  ),
  7932: describe(
    'A common registry identifies which signature scheme an account uses.',
    ['join', 'Scheme ID', 'Signed data', 'SIGRECOVER'],
    'The identifier selects the registered verification rule. The recovery interface returns the corresponding account address on success.',
    [8051, 7212, 'pq-registrations'],
  ),
  8051: describe(
    'Contracts can call a dedicated precompile to verify ML-DSA signatures.',
    ['join', 'Public key', 'Signed input', 'Verification'],
    'The proposed verification variants have distinct costs. A caller supplies the signature and message with the public key.',
    [7932, 7885, 'pqc-suite'],
  ),
  7594: describe(
    'Nodes sample portions of blob data across peers to check availability.',
    ['cells', 'Data columns', 'Peer samples', 'Availability'],
    'Each node stores assigned columns and requests samples from peers. Together these checks cover more data than any one node downloads.',
    [4844, 8136, 8070],
  ),
  7251: describe(
    'Compounding validators can consolidate more stake under one validator key.',
    ['compare', 'Entry minimum', 32, 'Compounding cap', 2048, 'ETH'],
    'The activation minimum stays at 32 ETH. A validator using compounding credentials can accrue effective balance up to 2,048 ETH.',
    [8061, 7002, 4895],
  ),
  7549: describe(
    'Moving the committee index outside signed attestation data lets more votes aggregate together.',
    ['join', 'Committee A', 'Committee B', 'Aggregate'],
    'Votes for identical attestation data can share one aggregate. Committee bits identify the participating committees.',
    [8045, 'ssf', 'return-1m-attesters'],
  ),
  4762: describe(
    'Witness gas reflects the state data needed to verify execution.',
    ['tree', 'State key', 'Witness', 'State root'],
    'The first access can bring new branches and chunks into a witness. Later accesses can reuse parts already present.',
    [7864, 2929, 'validity-only-partial-state'],
  ),
  8079: describe(
    'A rollup contract can ask Ethereum to check an execution state transition.',
    ['opcode', 'State + data', 'EXECUTE', 'New state'],
    'The proposed precompile exposes the state transition function so a rollup can delegate execution checks to the protocol.',
    [8025, 'canonical-zkvm', 7864],
  ),
  150: describe(
    'Calls retain a fraction of the caller’s gas and state-heavy operations cost more.',
    ['split', 'Gas left', 'Forwarded', 'Retained'],
    'After call costs, at most all but one sixty-fourth of the remaining gas can be forwarded, subject to integer rounding.',
    [2929, 7069, 8038],
  ),
  152: describe(
    'A contract can run the BLAKE2 compression function through a precompile.',
    ['opcode', 'State + block', 'BLAKE2 F', 'New state'],
    'The caller specifies a round count and one message block. The precompile returns the updated chaining value.',
    [196, 2537, 7212],
  ),
  170: describe(
    'Contract deployment has a size limit on the runtime code it returns.',
    ['split', 'Runtime size', 'Up to 24 KiB', 'Over 24 KiB'],
    'Returning more than 24,576 bytes from contract initialization fails creation. The limit applies to deployed code.',
    [3860, 7954, 7610],
  ),
  196: describe(
    'Contracts can add curve points and multiply a point by a scalar using native operations.',
    ['opcode', 'P and Q', 'ECADD', 'P + Q'],
    'ECADD combines two points on the alt_bn128 curve. A separate ECMUL call takes one point and a scalar.',
    [197, 1108, 2537],
  ),
  197: describe(
    'A single pairing check lets contracts verify a relation across several pairs of curve points.',
    ['opcode', 'Point pairs', 'Pairing', 'True / false'],
    'The precompile evaluates the combined check for the supplied pairs and returns a boolean for well-formed input.',
    [196, 1108, 2537],
  ),
  1108: describe(
    'Faster curve implementations allow lower gas charges for proof verification.',
    ['compare', 'ECMUL before', 40000, 'ECMUL after', 6000, 'gas'],
    'The scalar multiplication example shows the largest fixed-cost change. Addition and pairing checks also become cheaper.',
    [196, 197, 7904],
  ),
  1153: describe(
    'Contracts can share temporary values across calls in the same transaction.',
    ['history', 'TSTORE', 'TLOAD', 'Tx ends'],
    'A later call can read an earlier transient write in the same storage context. The value disappears at transaction end.',
    [2200, 3529, 5656],
  ),
  2200: describe(
    'The gas cost of a storage write depends on how the slot changed during the transaction.',
    ['packet', 'SSTORE values', 'Original', 'Current', 'New'],
    'Writing an untouched slot differs from rewriting a modified one. Restoring the original value can earn a refund.',
    [3529, 2929, 1153],
  ),
  2537: describe(
    'Precompiles expose BLS12-381 group operations and pairing checks to the EVM.',
    ['join', 'Points', 'Scalars', 'Multi-sum'],
    'A multi-scalar multiplication call combines many weighted points in one operation. Separate calls support addition and pairing checks.',
    [196, 197, 1108],
  ),
  2718: describe(
    'A leading type byte tells clients how to decode a transaction’s payload.',
    ['flow', 'Type byte', 'Decoder', 'Tx fields'],
    'Typed transactions can introduce new payload formats without changing the decoding rules for legacy transactions.',
    [2930, 1559, 4844],
  ),
  2929: describe(
    'Reading a storage key for the first time in a transaction costs more than reading it again.',
    ['compare', 'Cold SLOAD', 2100, 'Warm SLOAD', 100, 'gas'],
    'Once the slot is warm, further reads can reuse that access. An access list can also warm it before execution.',
    [2930, 8038, 2200],
  ),
  2930: describe(
    'A transaction can declare addresses and storage keys it expects to touch.',
    ['flow', 'Access list', 'Upfront gas', 'Warm reads'],
    'The sender pays per listed address and key up front. Execution treats these locations as already accessed.',
    [2929, 7981, 7928],
  ),
  2935: describe(
    'A system contract keeps a rolling history of recent execution block hashes.',
    ['history', 'Oldest hash', '8,191 slots', 'Parent hash'],
    'Each new block writes its parent hash into a circular buffer. The BLOCKHASH opcode keeps its original lookup range.',
    [4788, 4444, 1186],
  ),
  3529: describe(
    'A smaller refund cap limits how much gas a transaction can reclaim.',
    ['compare', 'Previous cap', 50, 'New cap', 20, '%'],
    'Refunds are capped at one fifth of gas used. Clearing storage earns a smaller refund and SELFDESTRUCT earns none.',
    [2200, 7778, 6780],
  ),
  3540: describe(
    'The EVM Object Format separates executable instructions from contract data.',
    ['packet', 'EOF layout', 'Header', 'Code', 'Data'],
    'The header describes sections and their sizes. A client can locate code boundaries before running the contract.',
    [7480, 7620, 7698],
  ),
  3855: describe(
    'A single byte puts zero on the EVM stack.',
    ['opcode', 'No operand', 'PUSH0', '0x00'],
    'PUSH0 takes no immediate data. It replaces the two bytes needed for PUSH1 followed by a zero byte.',
    [7939, 8024, 3540],
  ),
  3860: describe(
    'Contract creation charges for initcode length and caps its size.',
    ['compare', 'Runtime cap', 24, 'Initcode cap', 48, 'KiB'],
    'Each started 32-byte word of initcode costs two extra gas. The 49,152-byte cap covers the initialization program.',
    [170, 7954, 7698],
  ),
  4444: describe(
    'Execution clients can limit how much old block history they store and serve.',
    ['history', 'Older data', 'Serve window', 'Chain head'],
    'Headers, block bodies and receipts beyond the retention window can come from archival sources. Recent history stays available through peers.',
    [2935, 7975, 8189],
  ),
  4788: describe(
    'Contracts can look up recent parent beacon block roots by timestamp.',
    ['history', 'Older roots', 'Root buffer', 'Parent root'],
    'Block processing stores a timestamp and its associated root. A contract can use the root to check a proof about consensus state.',
    [2935, 7843, 7688],
  ),
  4844: describe(
    'Blob transactions let rollups publish data with a fee market separate from execution gas.',
    ['blobs'],
    'The transaction carries versioned hashes. Blob bytes, commitments and proofs travel separately in sidecars.',
    [7594, 7516, 7691],
  ),
  4895: describe(
    'Consensus can credit withdrawn validator funds directly to an execution address.',
    ['flow', 'Beacon state', 'Withdrawal', 'ETH balance'],
    'Consensus selects withdrawals and includes them in the execution payload. Execution credits each destination automatically.',
    [7002, 7251, 6110],
  ),
  5656: describe(
    'MCOPY moves a range of bytes within EVM memory in one instruction.',
    ['opcode', 'Memory A', 'MCOPY', 'Memory B'],
    'The instruction takes a destination, source and length. Overlapping ranges behave as if the bytes passed through a temporary buffer.',
    [3855, 7480, 7939],
  ),
  6110: describe(
    'Execution blocks supply validator deposits directly to consensus.',
    ['flow', 'Deposit log', 'EL request', 'Beacon state'],
    'The execution client extracts deposit events in order and forwards their fields to the consensus client for processing.',
    [7685, 7002, 4895],
  ),
  6780: describe(
    'SELFDESTRUCT usually transfers the balance while keeping the account’s code and storage.',
    ['split', 'Created in tx?', 'Yes / delete', 'No / retain'],
    'Deletion remains possible when creation and destruction occur in the same transaction. Older contracts retain their code and storage.',
    [8246, 7610, 3529],
  ),
  7002: describe(
    'A withdrawal address can request a validator exit through the execution layer.',
    ['flow', 'EL address', 'Exit request', 'CL queue'],
    'A predeploy queues the request. Consensus checks the withdrawal credentials before applying the requested action.',
    [7685, 4895, 7251],
  ),
  7069: describe(
    'EOF call instructions let the EVM calculate the amount of gas to forward.',
    ['split', 'EXTCALL', 'Callee gas', 'Caller reserve'],
    'The caller leaves gas allocation to the instruction and receives a status distinguishing success, revert and failure.',
    [150, 3540, 7620],
  ),
  7212: describe(
    'Contracts can verify P-256 signatures from devices such as passkey authenticators.',
    ['join', 'Public key', 'Signed hash', 'P256VERIFY'],
    'A caller supplies the message hash, signature and key. Successful verification returns the value one.',
    [7932, 4337, 7702],
  ),
  7480: describe(
    'EOF instructions let contracts read bytes directly from a dedicated data section.',
    ['opcode', 'Data offset', 'DATALOAD', '32-byte word'],
    'DATALOAD reads a word at an offset. Related instructions report the data size and copy ranges into memory.',
    [3540, 5656, 7698],
  ),
  7516: describe(
    'Contracts can read the current price of one unit of blob gas.',
    ['opcode', 'Block context', 'BLOBBASEFEE', 'Wei per gas'],
    'The instruction pushes the block’s blob base fee onto the stack. A rollup can use it to account for data costs.',
    [4844, 7918, 1559],
  ),
  7620: describe(
    'An EOF contract can deploy another contract from a nested initialization container.',
    ['flow', 'EOFCREATE', 'Init code', 'Runtime EOF'],
    'The parent selects an embedded container. Initialization returns the runtime container to deploy at the new address.',
    [3540, 7698, 3860],
  ),
  7698: describe(
    'A creation transaction can carry an EOF initialization container and its input together.',
    ['join', 'Init container', 'Call data', 'Creation tx'],
    'With no destination address, the transaction supplies initialization code followed by the arguments consumed during deployment.',
    [7620, 3540, 7480],
  ),
  7825: describe(
    'A per-transaction gas cap limits the work any one transaction can demand.',
    ['split', 'Gas limit', 'Within cap', 'Above cap'],
    'A declared gas limit above 16,777,216 fails the cap check even if the block has room. Smaller transactions still face the block limit.',
    [7778, 7623, 1559],
  ),
  778: describe(
    'A signed node record lets a peer advertise its identity and connection details.',
    ['packet', 'Node record', 'Signature', 'Sequence', 'Fields'],
    'A higher sequence number identifies a newer record. Peers check the signature before trusting the advertised fields.',
    [1459, 2124, 'ethp2p-unification'],
  ),
  1186: describe(
    'An RPC caller can request proofs for an account and selected storage slots.',
    ['tree', 'Slot value', 'Proof nodes', 'State root'],
    'The storage proof links a slot to the account’s storage root. The account proof links that account to the block’s state root.',
    [7864, 2935, 4788],
  ),
  1459: describe(
    'Clients can discover peers through a signed tree of DNS records.',
    ['tree', 'Node record', 'DNS branch', 'Signed root'],
    'A client starts from a trusted root key, follows records down the tree and obtains signed node records for dialing.',
    [778, 2124, 'ethp2p-unification'],
  ),
  2124: describe(
    'Peers exchange compact fork identifiers to check network compatibility.',
    ['packet', 'Fork identifier inputs', 'Genesis', 'Past forks', 'Next fork'],
    'A checksum covers genesis and passed forks. The next known fork point helps peers detect incompatible schedules.',
    [778, 1459, 'ethp2p-unification'],
  ),
  4337: describe(
    'Smart accounts submit operations that a bundler packages into an Ethereum transaction.',
    ['flow', 'UserOps', 'Bundler', 'EntryPoint'],
    'The EntryPoint contract runs account validation and coordinates payment and execution for the bundled operations.',
    [7701, 7702, 8141],
  ),
  7688: describe(
    'Consensus data can adopt progressive SSZ types while keeping its serialized bytes unchanged.',
    ['split', 'CL object', 'Same bytes', 'New root'],
    'The change affects how clients build Merkle trees and prove individual fields. The wire encoding stays the same.',
    [7495, 7916, 7807],
  ),
  8045: describe(
    'Proposer selection skips validators that have been slashed.',
    ['split', 'Candidate', 'Slashed / skip', 'Eligible / test'],
    'A slashed candidate cannot win a proposal slot. Other candidates continue through the balance-weighted selection check.',
    [7251, 8061, 7549],
  ),
  8061: describe(
    'Separate churn limits control how much validator stake can move each epoch.',
    ['packet', 'Stake queues', 'Activation', 'Exit', 'Consolidate'],
    'The proposal keeps the activation cap while allowing more stake to exit or consolidate as the validator set grows.',
    [7251, 7002, 6110],
  ),
  8246: describe(
    'An account marked for deletion keeps any remaining ETH at transaction finalization.',
    ['split', 'Finalization', 'Clear code', 'Keep balance'],
    'Code, storage and nonce are cleared for a deleted account. ETH sent to that address before finalization survives.',
    [6780, 7708, 7610],
  ),
  8282: describe(
    'Builders can register, add stake and request an exit through execution contracts.',
    ['join', 'Deposit', 'Exit request', 'CL requests'],
    'Two request types carry builder actions to consensus. A builder’s execution address can initiate a full exit.',
    [7732, 7685, 7002],
  ),
  8189: describe(
    'Snap sync can use block access lists to repair state that changed during a download.',
    ['exchange', 'Sync node', 'Block hashes', 'Snap peer', 'Access lists'],
    'The lists identify changes made while a snapshot was in flight. The node uses them to bring stale state up to date.',
    [7928, 8159, 1186],
  ),
  8136: describe(
    'Peers can complete a partially known data column by transferring just the missing cells.',
    ['recover', 'Data column', 'Missing cells', 'Filled column'],
    'Cells already held locally stay in place. The peer supplies the difference so the receiver can reconstruct the full column.',
    [7594, 8070, 4844],
  ),
};

// Feature names are project roadmap labels, including exploratory work.
// These sketches explain the design goal without implying a finalized spec.
const features: Record<string, Mechanism> = {
  'fast-confirmation': describe(
    'A client can signal confidence in a block before protocol finality.',
    ['flow', 'Signed votes', 'Weight check', 'Confirmation'],
    'The client evaluates recent vote support. A fast confirmation and a finalized checkpoint carry different guarantees.',
    ['ssf', '1-round-finality'],
  ),
  'evm-asm-canonical-quest': describe(
    'A proof system checks the execution of a program against a defined machine.',
    ['flow', 'Program', 'Execution', 'Proof'],
    'A canonical Ethereum guest would also need to cover the full state transition. A proof of a smaller program covers only that program.',
    ['canonical-zkvm', 8025],
  ),
  'quick-slots': describe(
    'Shorter slots would bring block proposals and epoch boundaries closer together.',
    ['compare', 'One slot', 6, 'Four-slot epoch', 24, 'seconds'],
    'Four consecutive six-second slots make a 24-second epoch. Propagation and voting must fit the tighter schedule.',
    [7843, 'fast-payload-broadcast'],
  ),
  'pq-registrations': describe(
    'A registration associates a post-quantum verification key with an identity.',
    ['join', 'Identity', 'Public key', 'Registry'],
    'A verifier can look up a registered key and algorithm when it receives a signed message.',
    [7932, 'pqc-suite'],
  ),
  'fast-payload-broadcast': describe(
    'An execution payload can start crossing the network as soon as it is available.',
    ['split', 'Payload', 'Peer A', 'Peer B'],
    'Distributing the bytes early leaves more of a short slot for validation and voting.',
    [7898, 'quick-slots'],
  ),
  'transaction-assertions': describe(
    'A transaction can declare conditions that must hold when it runs.',
    ['join', 'Assertion', 'Live state', 'Condition test'],
    'The sender supplies a condition. A node evaluates it against the state encountered during execution.',
    [8141, 2930],
  ),
  'state-asm': describe(
    'This offchain work explores how to express state updates as small, checkable operations.',
    ['flow', 'Prior state', 'State writes', 'Updated root'],
    'A state transition starts with a known root and applies changes. A verifier needs to link the result back to that starting point.',
    [7864, 'evm-asm-canonical-quest'],
  ),
  'pureth-purges': describe(
    'Removing legacy behavior reduces the number of state rules clients must maintain.',
    ['history', 'Legacy rules', 'Upgrade', 'New rules'],
    'SELFDESTRUCT illustrates the approach. Restricting account deletion narrows the cases a client needs to handle.',
    [6780, 8246],
  ),
  'lean-sphincs-pq-transactions': describe(
    'A transaction can carry a hash-based signature for sender authorization.',
    ['join', 'Transaction', 'Signature', 'Sender check'],
    'The verifier needs the sender’s public key and the signed transaction data. Signature size affects how much data the network carries.',
    [7932, 8051, 'pq-registrations'],
  ),
  'decoupled-consensus': describe(
    'Consensus and execution can exchange commitments while payload data travels separately.',
    ['split', 'Beacon block', 'CL checks', 'EL checks'],
    'Consensus can process header information while execution retrieves and checks the matching payload.',
    [7742, 7898, 7732],
  ),
  'tapered-issuance-burn': describe(
    'This research considers how a burn tied to issuance could affect net ETH supply.',
    ['join', 'Issuance', 'Burn', 'Net change'],
    'New rewards increase supply and burned ETH reduces it. The balance between the two determines the net change.',
    [1559, 7251],
  ),
  'distributed-blob-reconstruction': describe(
    'Nodes can recover missing blob data using cells held by several peers.',
    ['recover', 'Peer cells', 'Recover', 'Recovered blob'],
    'Once enough distinct cells are available, the receiver can reconstruct the missing data and check the result.',
    [7594, 8136],
  ),
  'pqc-suite': describe(
    'A common signature interface lets the client support more than one post-quantum algorithm.',
    ['flow', 'Scheme ID', 'Key lookup', 'Verify'],
    'The scheme determines the key and signature formats. Implementation coverage varies by algorithm.',
    [7932, 8051],
  ),
  'leanxmss-pq-attestations': describe(
    'Validators could sign consensus votes with hash-based signatures.',
    ['join', 'Attestation', 'Signing key', 'Signed vote'],
    'The vote binds a validator to a particular chain view. Receivers check the signature against that validator’s registered key.',
    ['pq-registrations', 'return-1m-attesters'],
  ),
  'leanda-pq-sampling': describe(
    'Lightweight samples could support data checks with post-quantum commitments.',
    ['cells', 'Encoded data', 'Sample', 'Proof check'],
    'A node requests a small portion of the data with evidence connecting the sample to the published commitment.',
    [7594, 'pq-blobs'],
  ),
  'leanpcs-frames': describe(
    'Proof frames could let a transaction refer to a verified commitment claim.',
    ['flow', 'Proof frame', 'Claim check', 'Consumer'],
    'The proposed flow separates checking the proof from the call that consumes its claim. The interface is still under study.',
    [8141, 'leanvm-pq-proofs'],
  ),
  'payload-sampling': describe(
    'Sampling tests whether execution payload data is available across peers.',
    ['cells', 'Payload', 'Fetch pieces', 'Check data'],
    'A node checks selected pieces against a commitment. Availability and correct execution require separate checks.',
    ['payload-chunking', 7594],
  ),
  'validity-only-partial-state': describe(
    'A node can focus on the state needed for the current block.',
    ['join', 'Partial state', 'Witness', 'Block check'],
    'A witness links touched values to a trusted root so a verifier can check updates with a smaller local state.',
    [7864, 4762],
  ),
  'evmify-long-tail-precompiles': describe(
    'Rarely used native operations could move into EVM programs.',
    ['flow', 'Contract call', 'EVM code', 'Result'],
    'An equivalent program would need to preserve the expected inputs, outputs and failure behavior of the original operation.',
    [152, 196],
  ),
  'leancl-stf': describe(
    'A consensus state transition describes how a block updates beacon state.',
    ['join', 'Prior state', 'Beacon block', 'Next state'],
    'An explicit transition function provides a common target for clients and provers to check against the same inputs.',
    ['real-time-cl-asm-proofs', 'modernized-beacon-state'],
  ),
  'leanvm-pq-proofs': describe(
    'A virtual machine can produce a proof about a program’s execution.',
    ['flow', 'VM trace', 'Prover', 'Verifier'],
    'A verifier checks the proof against public inputs and outputs. The chosen proof backend determines the security assumptions.',
    ['canonical-zkvm', 'proof-aggregation'],
  ),
  'mandatory-proofs': describe(
    'A block would need a valid execution proof to pass the proposed acceptance rule.',
    ['join', 'Block', 'Required proof', 'Acceptance'],
    'With one required proof, a missing or invalid proof prevents acceptance even when block data is available.',
    [8025, 'proof-aggregation'],
  ),
  ssf: describe(
    'Shorter finality aims to settle a block within a slot or an epoch.',
    ['flow', 'Proposal', 'Votes', 'Finality'],
    'Validators need to receive the proposal and collect sufficient vote weight within the chosen window.',
    ['quick-slots', '1-round-finality'],
  ),
  'decentralized-state': describe(
    'Different nodes could store portions of Ethereum state and serve them on demand.',
    ['tree', 'Remote value', 'Proof path', 'State root'],
    'A requester can use a proof to check a remote value against the expected root. It still needs peers that can supply that value.',
    [7864, 'validity-only-partial-state'],
  ),
  'ethp2p-unification': describe(
    'A common networking layer could carry both consensus and execution traffic.',
    ['join', 'EL traffic', 'CL traffic', 'Peer network'],
    'Sharing peer connections could reduce duplicated networking work while preserving the message rules of each layer.',
    [778, 2124],
  ),
  '1-round-finality': describe(
    'One voting round would aim to settle a proposal with less communication.',
    ['join', 'Vote set A', 'Vote set B', 'Quorum'],
    'A decision requires sufficient combined voting weight on the same proposal. Timing and participation determine whether the round can finish.',
    ['ssf', 'endgame-finality'],
  ),
  'attester-proposer-separation': describe(
    'Validators can specialize in voting or proposing for an epoch.',
    ['split', 'Validators', 'Attesters', 'Proposers'],
    'Role assignment separates frequent votes from the work of publishing a block. Each group has a different bandwidth demand.',
    [7732, 'attester-stake-cap'],
  ),
  'tech-debt-reset': describe(
    'Protocol upgrades can migrate old state fields and retire obsolete rules.',
    ['flow', 'Old field', 'Migration', 'Replacement'],
    'A migration identifies the replacement field and the epoch when clients can safely stop using the old representation.',
    ['modernized-beacon-state', 'pureth-purges'],
  ),
  'real-time-cl-asm-proofs': describe(
    'A prover would produce evidence of a beacon state update within a slot.',
    ['flow', 'CL transition', 'Prove', 'Light client'],
    'The proof needs to reach a verifier while the updated state is still timely. Shorter slots leave less time for proving.',
    ['leancl-stf', 'quick-slots'],
  ),
  'remove-blob-transactions': describe(
    'Blob publication could move out of the dedicated blob transaction format.',
    ['split', 'Publication', 'Blob data', 'Commitment'],
    'A replacement still needs to link available data to a commitment and account for the resources used to publish it.',
    [4844, 'block-in-blobs'],
  ),
  'endgame-finality': describe(
    'The long-term goal is to turn a fresh proposal into a final decision in seconds.',
    ['history', 'Proposal', 'Vote window', 'Finalized'],
    'Fast propagation, signature checks and vote collection all compete for time before the finality deadline.',
    ['ssf', '1-round-finality'],
  ),
  'attester-stake-cap': describe(
    'A limit on attesting weight bounds how much stake one attester can represent.',
    ['join', 'Stake', 'Weight cap', 'Voting weight'],
    'Stake above the cap adds no further weight to that attester’s vote. The cap concerns voting power.',
    [7251, 'attester-proposer-separation'],
  ),
  '1-eth-includers': describe(
    'A smaller stake could let more participants submit inclusion lists.',
    ['flow', '1 ETH stake', 'Includer', 'List proposal'],
    'An includer names transactions for consideration. Building a complete block remains a separate duty.',
    [7805, 7547],
  ),
  'secret-proposers': describe(
    'A proposer could keep its upcoming role private until it publishes a block.',
    ['history', 'Selection', 'Private role', 'Reveal'],
    'At publication, validators need evidence that the sender was entitled to propose for that slot.',
    ['vdf-randomness', 'attester-proposer-separation'],
  ),
  'distributed-block-building': describe(
    'Multiple builders can contribute parts of an execution payload.',
    ['join', 'Partial A', 'Partial B', 'Full payload'],
    'The assembler needs a consistent transaction order and must resolve conflicting contributions before publishing the payload.',
    [7732, 7928],
  ),
  '51-attack-recovery': describe(
    'Recovery research studies how nodes could regain a common chain view after a majority attack.',
    ['flow', 'Chain views', 'Checkpoint', 'Resync'],
    'A recovery design needs an agreed checkpoint and rules for resuming validation. The choice of checkpoint is a trust decision.',
    ['ssf', 'endgame-finality'],
  ),
  'return-1m-attesters': describe(
    'Batch verification and vote aggregation aim to support a larger validator population.',
    ['join', 'Vote batch A', 'Vote batch B', 'Aggregate'],
    'Working in batches lets nodes check more votes within the same slot deadline.',
    [7549, 'ssf'],
  ),
  'cl-shielded-pool': describe(
    'A shielded pool could let participants transfer value without publishing the full payment trail.',
    ['join', 'Spend proof', 'Nullifier', 'Pool update'],
    'A proof authorizes a spend. A unique nullifier lets the pool reject a second spend of the same note.',
    ['wormholes', 'proof-aggregation'],
  ),
  'blob-streaming': describe(
    'A peer can start processing blob data while later pieces are still arriving.',
    ['history', 'First piece', 'Stream', 'Last piece'],
    'The receiver tracks which pieces have arrived and assembles them into the complete blob for verification.',
    [4844, 'payload-chunking'],
  ),
  'proofs-of-custody': describe(
    'A peer can demonstrate that it holds the data it was assigned.',
    ['exchange', 'Verifier', 'Data challenge', 'Custodian', 'Custody proof'],
    'The verifier selects a challenge and checks the peer’s response against a commitment to the assigned data.',
    [7594, 'distributed-blob-reconstruction'],
  ),
  'short-dated-blob-futures': describe(
    'A short-lived contract could lock in terms for future blob capacity.',
    ['history', 'Agreement', 'Delivery slot', 'Settlement'],
    'The parties specify a quantity, price and expiry. Settlement depends on the terms agreed for that delivery window.',
    ['gas-futures', 4844],
  ),
  'sharded-mempool': describe(
    'Nodes can share the work of storing pending transactions.',
    ['split', 'Pending txs', 'Shard A', 'Shard B'],
    'A routing rule assigns transactions to subsets of the pool. Builders need a way to retrieve the relevant subsets.',
    [8077, 'distributed-block-building'],
  ),
  'encrypted-mempool': describe(
    'Pending transactions can stay private until an agreed reveal point.',
    ['history', 'Submission', 'Sealed pool', 'Reveal'],
    'The pool relays encrypted data. Execution needs the revealed transaction and must still check its validity.',
    ['sharded-mempool', 'secret-proposers'],
  ),
  wormholes: describe(
    'A proof of burn could let a user reclaim ETH without publicly linking the two addresses.',
    ['flow', 'Burn ETH', 'Private proof', 'Mint ETH'],
    'The proposed proof establishes a qualifying burn. A nullifier prevents a second claim against the same value.',
    ['cl-shielded-pool', 'proof-aggregation'],
  ),
  'endgame-state': describe(
    'A client tracks pending state updates relative to its last finalized checkpoint.',
    ['history', 'Final root', 'Pending roots', 'New head'],
    'Once a newer checkpoint becomes final, the client can release old transition data that it no longer needs for reversion.',
    ['endgame-finality', 'decentralized-state'],
  ),
  'gigagas-l1': describe(
    'The roadmap targets one billion gas per second of L1 execution capacity.',
    ['join', 'Parallel work', 'State access', 'Throughput'],
    'Execution and state access must scale together. The target measures gas processed per second, independent of the transaction count.',
    [7928, 'canonical-zkvm'],
  ),
  'gas-futures': describe(
    'A gas futures contract can fix terms today for execution capacity in a later block.',
    ['history', 'Quote', 'Target block', 'Settlement'],
    'A delivery window, gas quantity and agreed price define the contract. Settlement rules determine the outcome at expiry.',
    [1559, 'short-dated-blob-futures'],
  ),
  'canonical-zkvm': describe(
    'A shared virtual machine could give Ethereum provers a common execution target.',
    ['flow', 'Guest code', 'VM execution', 'Proof'],
    'Verifiers need to agree on the guest program as well as the machine rules. Ethereum execution requires a guest covering the state transition.',
    ['evm-asm-canonical-quest', 8025],
  ),
  'proof-aggregation': describe(
    'A prover can combine several claims into one proof for a verifier.',
    ['join', 'Proof A', 'Proof B', 'Aggregate'],
    'The combined proof binds the individual claims to a shared result. A verifier checks that result against the expected inputs.',
    [8025, 'mandatory-proofs'],
  ),
  'block-in-blobs': describe(
    'Block data can be encoded into blobs for distribution through the data layer.',
    ['flow', 'Block bytes', 'Blob encoding', 'Distribution'],
    'A receiver needs the right blobs in order and a commitment that links their contents to the block.',
    [4844, 'payload-sampling'],
  ),
  'payload-chunking': describe(
    'Splitting a payload into pieces allows independent transfer and reassembly.',
    ['packet', 'Payload fragments', 'Chunk A', 'Chunk B', 'Chunk C'],
    'The receiver tracks fragment positions, requests missing pieces and reconstructs the original byte order.',
    ['fast-payload-broadcast', 'payload-sampling'],
  ),
  'teragas-l2': describe(
    'The roadmap targets one gigabyte of data per second for rollup publication.',
    ['cells', 'Rollup data', 'Peer samples', 'Availability'],
    'Data distribution and sampling let nodes check portions of a much larger stream. The target measures data capacity.',
    [7594, 'blob-streaming'],
  ),
  'pq-blobs': describe(
    'Blob commitments could use a post-quantum proof system.',
    ['join', 'Blob sample', 'Proof', 'Data check'],
    'A verifier checks that the sample agrees with the published commitment. The proof format depends on the selected scheme.',
    ['leanda-pq-sampling', 'leanpcs-frames'],
  ),
  'variable-size-blobs': describe(
    'Publishers could select a blob size closer to the data they actually need.',
    ['split', 'Data batch', 'Small blob', 'Large blob'],
    'A smaller batch would need less padding. Clients must know the selected size to validate the encoding and charge for capacity.',
    [4844, 7691],
  ),
  'vdf-randomness': describe(
    'A verifiable delay function can add a time delay to the production of randomness.',
    ['flow', 'Seed', 'Delay', 'Output + proof'],
    'The evaluator performs sequential work. Other nodes can check the resulting output with a proof.',
    ['secret-proposers', 8045],
  ),
  'modernized-beacon-state': describe(
    'A common beacon state representation can expose consistent access across upgrades.',
    ['join', 'Shared fields', 'Fork fields', 'Beacon state'],
    'A client needs a stable way to read common fields while applying the schema of the active fork.',
    [7688, 'tech-debt-reset'],
  ),
};

export function mechanismFor(entry: { id: string; number: number | null }): Mechanism {
  const model = entry.number === null ? features[entry.id.replace(/^feature-/, '')] : proposals[entry.number];
  if (!model) throw new Error('Missing overview for ' + entry.id);
  return model;
}
