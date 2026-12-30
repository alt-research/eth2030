import { normalizeQuery, type Filters } from '../lib/filterEntries.ts';
import type { Layer } from './eips';
import { consensusRows, executionRows, vmRows } from './rattleEntries.ts';

// Groups describe the client matrices, including experimental devnet rules.
// The Go roadmap has its own schedule and inventory.
const groups = [
  { id: 'hegota', name: 'Hegotá', description: 'Bogota and Heze' },
  { id: 'i', name: 'Izar', description: 'Draft consensus rules' },
  { id: 'glamsterdam', name: 'Glamsterdam', description: 'Amsterdam and Gloas' },
  { id: 'fusaka', name: 'Fusaka', description: 'Osaka and Fulu' },
  { id: 'pectra', name: 'Pectra', description: 'Prague and Electra' },
  { id: 'dencun', name: 'Dencun', description: 'Cancun and Deneb' },
  { id: 'shapella', name: 'Merge and Shapella', description: 'Paris to Capella' },
  { id: 'pre', name: 'Before the Merge', description: 'Homestead to Gray Glacier' },
  { id: 'infra', name: 'Client interfaces', description: 'Networking, validator tools and RPC' },
] as const;

type Group = (typeof groups)[number];
const metadata: Record<number, [Group['id'], string]> = {
  2: ['pre', 'Homestead execution rules'],
  7: ['pre', 'DELEGATECALL'],
  100: ['pre', 'Uncle-aware difficulty adjustment'],
  140: ['pre', 'REVERT instruction'],
  145: ['pre', 'Bitwise shifting instructions in EVM'],
  150: ['pre', 'Gas cost changes for IO-heavy operations'],
  152: ['pre', 'BLAKE2 compression precompile'],
  155: ['pre', 'Simple replay attack protection'],
  160: ['pre', 'EXP cost increase'],
  161: ['pre', 'State trie clearing'],
  170: ['pre', 'Contract code size limit'],
  196: ['pre', 'BN254 point addition and multiplication'],
  197: ['pre', 'BN254 pairing check'],
  198: ['pre', 'Big integer modular exponentiation'],
  211: ['pre', 'RETURNDATASIZE and RETURNDATACOPY'],
  214: ['pre', 'New opcode STATICCALL'],
  649: ['pre', 'Byzantium difficulty delay and block rewards'],
  658: ['pre', 'Embedding transaction status code in receipts'],
  778: ['infra', 'Ethereum Node Records (ENR)'],
  779: ['pre', 'DAO fork'],
  868: ['infra', 'Node Discovery v4 ENR Extension'],
  1014: ['pre', 'Skinny CREATE2'],
  1052: ['pre', 'EXTCODEHASH opcode'],
  1108: ['pre', 'Reduce alt_bn128 precompile gas costs'],
  1153: ['dencun', 'Transient storage opcodes'],
  1234: ['pre', 'Constantinople difficulty delay and block rewards'],
  1283: ['pre', 'Net gas metering for SSTORE without dirty maps'],
  1344: ['pre', 'ChainID opcode'],
  1459: ['infra', 'Node Discovery via DNS'],
  1559: ['pre', 'Base fee and transaction pricing'],
  1884: ['pre', 'Repricing for trie-size-dependent opcodes'],
  2028: ['pre', 'Transaction data gas cost reduction'],
  2124: ['infra', 'Fork identifier for chain compatibility checks'],
  2200: ['pre', 'Structured Definitions for Net Gas Metering'],
  2333: ['infra', 'BLS12-381 Key Generation'],
  2334: ['infra', 'BLS12-381 Deterministic Account Hierarchy'],
  2335: ['infra', 'BLS12-381 Keystore'],
  2384: ['pre', 'Muir Glacier Difficulty Bomb Delay'],
  2537: ['pectra', 'Precompile for BLS12-381 curve operations'],
  2565: ['pre', 'ModExp Gas Cost'],
  2718: ['pre', 'Typed Transaction Envelope'],
  2780: ['glamsterdam', 'Resource-Based Intrinsic Transaction Gas'],
  2929: ['pre', 'Gas cost increases for state access opcodes'],
  2930: ['pre', 'Optional access lists'],
  2935: ['pectra', 'Serve historical block hashes from state'],
  3076: ['infra', 'Slashing Protection Interchange Format'],
  3155: ['infra', 'EVM trace specification'],
  3198: ['pre', 'BASEFEE opcode'],
  3529: ['pre', 'Reduction in refunds'],
  3541: ['pre', 'Reject contract code starting with 0xEF'],
  3554: ['pre', 'Difficulty Bomb Delay to December 2021'],
  3651: ['shapella', 'Warm COINBASE'],
  3675: ['shapella', 'The Merge'],
  3855: ['shapella', 'PUSH0 instruction'],
  3860: ['shapella', 'Limit and meter initcode'],
  4345: ['pre', 'Difficulty Bomb Delay to June 2022'],
  4399: ['shapella', 'PREVRANDAO replaces DIFFICULTY'],
  4758: ['hegota', 'SENDALL replaces SELFDESTRUCT'],
  4788: ['dencun', 'Beacon block root in the EVM'],
  4844: ['dencun', 'Shard Blob Transactions'],
  4881: ['infra', 'Deposit Contract Snapshot Interface'],
  4895: ['shapella', 'Beacon chain withdrawals'],
  5133: ['pre', 'Delaying Difficulty Bomb to mid-September 2022'],
  5656: ['dencun', 'MCOPY memory instruction'],
  6110: ['pectra', 'Supply validator deposits on chain'],
  6122: ['infra', 'Forkid checks based on timestamps'],
  6780: ['dencun', 'SELFDESTRUCT only in same transaction'],
  7002: ['pectra', 'Execution layer triggerable withdrawals'],
  7044: ['dencun', 'Perpetually Valid Signed Voluntary Exits'],
  7045: ['dencun', 'Increase max attestation inclusion slot'],
  7251: ['pectra', 'Increase the MAX_EFFECTIVE_BALANCE'],
  7514: ['dencun', 'Add Max Epoch Churn Limit'],
  7516: ['dencun', 'BLOBBASEFEE instruction'],
  7549: ['pectra', 'Move committee index outside Attestation'],
  7594: ['fusaka', 'Peer data availability sampling (PeerDAS)'],
  7610: ['shapella', 'Revert creation in case of non-empty storage'],
  7623: ['pectra', 'Increase calldata cost'],
  7642: ['infra', 'History expiry and receipt format in eth/69'],
  7685: ['pectra', 'General purpose execution layer requests'],
  7688: ['glamsterdam', 'Forward Compatible Consensus Data Structures'],
  7691: ['pectra', 'Blob throughput increase'],
  7702: ['pectra', 'Set Code for EOAs'],
  7708: ['glamsterdam', 'ETH Transfers Emit a Log'],
  7732: ['glamsterdam', 'Enshrined Proposer-Builder Separation'],
  7778: ['glamsterdam', 'Block Gas Accounting without Refunds'],
  7805: ['hegota', 'Fork-choice enforced Inclusion Lists (FOCIL)'],
  7823: ['fusaka', 'Set upper bounds for MODEXP'],
  7825: ['fusaka', 'Transaction Gas Limit Cap'],
  7843: ['glamsterdam', 'SLOTNUM Opcode'],
  7851: ['hegota', 'Code-Controlled EOA Delegation'],
  7883: ['fusaka', 'ModExp Gas Cost Increase'],
  7892: ['fusaka', 'Blob Parameter Only Hardforks'],
  7910: ['infra', 'eth_config JSON-RPC Method'],
  7916: ['glamsterdam', 'SSZ ProgressiveList'],
  7917: ['fusaka', 'Deterministic proposer lookahead'],
  7918: ['fusaka', 'Blob base fee bounded by execution cost'],
  7928: ['glamsterdam', 'Block-Level Access Lists'],
  7934: ['fusaka', 'RLP Execution Block Size Limit'],
  7939: ['fusaka', 'Count leading zeros (CLZ) opcode'],
  7951: ['fusaka', 'Precompile for secp256r1 Curve Support'],
  7954: ['glamsterdam', 'Increase Maximum Contract Size'],
  7976: ['glamsterdam', 'Increase Calldata Floor Cost'],
  7981: ['glamsterdam', 'Increase Access List Cost'],
  8015: ['hegota', 'Remove deposit and eth1data fields'],
  8024: ['glamsterdam', 'Backward Compatible SWAPN, DUPN, EXCHANGE'],
  8037: ['glamsterdam', 'State Creation Gas Cost Increase'],
  8038: ['glamsterdam', 'State-Access Gas Cost Update'],
  8045: ['glamsterdam', 'Exclude Slashed Validators from Proposing'],
  8061: ['glamsterdam', 'Increase Exit and Consolidation Churn'],
  8070: ['infra', 'Sparse blob pool'],
  8141: ['hegota', 'Frame transactions'],
  8148: ['i', 'Custom sweep threshold for validators'],
  8151: ['hegota', 'Account Code Restricted ecRecover'],
  8246: ['glamsterdam', 'Remove SELFDESTRUCT Burn'],
  8261: ['glamsterdam', 'Gas Limit Schedule'],
  8282: ['glamsterdam', 'Builder Execution Requests'],
  8365: ['hegota', 'Disallow new 0x00 validators'],
  8390: ['i', 'Remove the Sync Committee'],
  8483: ['hegota', 'Post-quantum material registration'],
  8530: ['i', 'Post-Quantum Consensus Signatures'],
  8558: ['i', 'Post-Quantum Orbit Consensus'],
  8560: ['fusaka', 'Temporarily Disable Attester Slashings'],
  8561: ['i', 'Raise Maximum Effective Balance to 8192 ETH'],
  8565: ['hegota', 'VOUCH Instruction for ecRecover'],
};

export const rattleProjects = ['eth-rattle', 'eth-cl-rattle', 'evm-rattle'] as const;
export type RattleProject = (typeof rattleProjects)[number];

function codeIds(rows: { eips: number[]; paths?: string[] }[]) {
  return new Set(rows.flatMap((row) => (row.paths?.length ? row.eips : [])));
}

const execution = codeIds(executionRows);
const consensus = codeIds(consensusRows);
const vm = codeIds(vmRows);
const all = new Set([...execution, ...consensus, ...vm]);
const dataLayer = new Set([4844, 7594, 7691, 7892, 7918, 8070]);

function entry(number: number) {
  const [group, title] = metadata[number];
  const projects: RattleProject[] = [];
  if (execution.has(number)) projects.push('eth-rattle');
  if (consensus.has(number)) projects.push('eth-cl-rattle');
  if (vm.has(number)) projects.push('evm-rattle');
  const layer: Layer = dataLayer.has(number)
    ? 'DL'
    : consensus.has(number)
      ? execution.has(number)
        ? 'cross'
        : 'CL'
      : 'EL';
  const moved = [2333, 2334, 2335].includes(number);
  return {
    id: 'eip-' + number,
    number,
    title,
    group,
    projects,
    layer,
    legacyId: number === 8483 ? 'feature-pq-registrations' : undefined,
    specUrl: moved
      ? 'https://ercs.ethereum.org/ERCS/erc-' + number
      : 'https://eips.ethereum.org/EIPS/eip-' + number,
    moved,
  };
}

export type RattleEntry = ReturnType<typeof entry>;
const entries = [...all].sort((a, b) => a - b).map(entry);
export const rattleGroups = groups.map((fork) => ({
  fork,
  entries: entries.filter((e) => e.group === fork.id),
}));
export const rattleEips = rattleGroups.flatMap((group) => group.entries);
export function rattleEntry(id: string) {
  return rattleEips.find((e) => e.id === id || e.legacyId === id);
}

export function rattleKeywords(entry: RattleEntry) {
  const fork = groups.find((fork) => fork.id === entry.group)!;
  return [entry.id, entry.title, fork.name, fork.description, entry.legacyId, ...entry.projects].join(' ');
}

export function filterRattleGroups(filters: Filters) {
  const query = normalizeQuery(filters.query);
  return rattleGroups
    .map(({ fork, entries }) => ({
      fork,
      entries: entries.filter(
        entry =>
          (filters.layer === 'all' || entry.layer === filters.layer) &&
          (!filters.project || entry.projects.some(project => project === filters.project)) &&
          (!query || rattleKeywords(entry).toLowerCase().includes(query)),
      ),
    }))
    .filter(group => group.entries.length);
}
