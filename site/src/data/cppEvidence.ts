import { consensusRun, cppReport, executionRun } from './cppRuns.ts';
import { source, type CppProjectId } from './projects.ts';

export const cppReview = '2026-12-31';
const el = (path: string) => source('eth-cpp', 'docs/' + path);
const cl = (path: string) => source('eth-cl-cpp', 'docs/' + path);
const format = (n: number) => n.toLocaleString('en-US');
const [release, devnet] = Object.values(executionRun.releases);

// A paired report lives in one repository. Its participants and the owner
// of the source link are separate so an EL-only replay stays EL-only.
type Report = ReturnType<typeof cppReport> & {
  id: string;
  partner?: CppProjectId;
  kind: string;
  title: string;
  context: string;
  result: string;
  environment: string;
  limit: string;
  more: [string, string][];
};

export const cppEvidence: Report[] = [
  {
    id: 'hegota-pair', ...cppReport('eth-cl-cpp', 'docs/HEGOTA-1.md'), partner: 'eth-cpp',
    kind: 'Paired replay', title: 'Hegotá devnet 1', context: '30 December 2026',
    result: 'The clients crossed the fork at slot 640 and reached slot 2,624 after 19 execution restarts. They checked 2,624 blocks, 167,296 data columns and 1,296,128 cell proofs.',
    environment: 'The public Beacon API supplied finalized targets. Eight consensus builds used one execution binary across the 19 ranges.',
    limit: 'The later check at slot 7,488 ran without the execution client.',
    more: [['Restart log', cl('results/hegota-1-paired.jsonl')], ['Final range', cl('results/hegota-1-2624-native.json')]],
  },
  {
    id: 'orb-pair', ...cppReport('eth-cl-cpp', 'docs/ORBIT.md#L357-L419'), partner: 'eth-cpp',
    kind: 'Paired replay', title: 'Orb devnet 1', context: '30 December 2026',
    result: 'Across seven ranges from slot 14,784 to 15,232 the clients checked 416 beacon blocks and 25,408 data columns. The execution database reopened at block 14,600.',
    environment: 'A public peer served the data over libp2p. The team checked the results against finalized headers and public execution RPC.',
    limit: 'The replay followed fixed targets. Live head selection remains open.',
    more: [['Final range', cl('results/orb-15232-native.json')]],
  },
  {
    id: 'orb-execution', ...cppReport('eth-cpp', 'docs/orbit.md#L1-L25'),
    kind: 'Execution replay', title: 'Orb execution history', context: '31 December 2026',
    result: 'Both execution backends matched the public chain through block 18,438, covering 5,576,936 transactions after genesis.',
    environment: 'Ethrex LEVM fetched the new blocks from peers. The native C++ backend replayed the same branch offline.',
    limit: 'Only the execution client ran here. The public beacon service later confirmed block 18,438 at slot 19,099.',
    more: [['Block totals', el('orbit-continuation-18438.json')], ['Finality check', el('orbit-finality-18438.json')]],
  },
  {
    id: 'execution-tests', ...executionRun,
    kind: 'Test suite', title: 'Execution fixtures', context: 'Linux x86-64 on ' + executionRun.date,
    result: `Each backend passed ${format(release + devnet)} case runs across v21.0.3 (${format(release)}) and Hegotá devnet 1 v1.0.0 (${format(devnet)}).`,
    environment: `The releases overlap and include two Engine encodings. The native and LEVM builds used ${executionRun.build.slice(0, 8)}.`,
    limit: 'In separate Besu comparisons, 4 of 81 responses still differed after matching payload IDs and the gas target.',
    more: [['Suite breakdown', el('conformance.md#L1-L36')]],
  },
  {
    id: 'consensus-tests', ...consensusRun,
    kind: 'Test suite', title: 'Consensus fixtures', context: consensusRun.version,
    result: `Both macOS ARM64 and Linux x86-64 passed ${format(consensusRun.release + consensusRun.supplemental)} cases each. Each run included ${format(consensusRun.release)} release fixtures and ${format(consensusRun.supplemental)} supplemental cases.`,
    environment: 'Fixtures cover Phase 0 through Izar. Some specify signature overrides or mock Engine responses.',
    limit: 'The separate client audit reuses some inputs and is excluded from this total.',
    more: [['Mac log', cl('results/conformance-arm64.txt')], ['Linux log', cl('results/conformance-x86_64.txt')]],
  },
  {
    id: 'mainnet-history', ...cppReport('eth-cpp', 'docs/mainnet-portable-3858431.json'),
    kind: 'Mainnet archive', title: 'Checkpoint recovery', context: '31 December 2026',
    result: 'The client reopened the archive checkpoint at block 3,858,431. A separate walk of the saved state reproduced its state root.',
    environment: 'This historical import used a local database.',
    limit: 'Public mainnet sync from genesis to the current head remains open.',
    more: [['Archive import', el('era1.md')]],
  },
  {
    id: 'mainnet-witnesses', ...cppReport('eth-cl-cpp', 'docs/MAINNET-ENGINE.md'), partner: 'eth-cpp',
    kind: 'Mainnet replay', title: 'Execution witnesses', context: '30 December 2026',
    result: 'The execution client replayed 125 blocks with 40,028 transactions at heights 26,744,570 through 26,744,694. The hashes matched the beacon commitments.',
    environment: 'An eth-rattle node supplied raw blocks and witnesses. The consensus client checked the signed checkpoints.',
    limit: 'This stateless comparison left the execution database unchanged.',
    more: [['Replay record', cl('results/mainnet-15985728-witness.json')]],
  },
];
