import { source, type BloodProjectId } from './projects.ts';
import type { Evidence } from './evidence';

export const bloodReview = '2026-12-30';
export const consensusRun = {
  version: 'v0.1.0',
  date: '29 December 2026',
  report: source('eth-cl-blood', 'docs/TESTS.md#results'),
};

// The report revision can differ from the software build or the day of the run.
type BloodReport = Extract<Evidence<BloodProjectId>, { kind: 'Tested' | 'Observed on a devnet' }>;
export const bloodEvidence: BloodReport[] = [
  {
    id: 'amsterdam-tests', project: 'eth-blood', kind: 'Tested',
    property: 'Amsterdam execution tests', version: 'tests@v21.0.3', sample: 71135, unit: 'cases',
    environment: 'Official state, block, Engine API, sync and transaction fixtures on 29 December 2026.',
    result: 'All 71,135 Amsterdam cases passed in the EVM and client runs.',
    limit: 'The disk run used a subset. The total spans the fork and its transitions.',
    source: source('eth-blood', 'docs/TESTS.md#results'),
    more: [['Scope', source('eth-blood', 'docs/AMSTERDAM.md#what-changes')]],
  },
  {
    id: 'consensus-tests', project: 'eth-cl-blood', kind: 'Tested',
    property: 'Consensus and library tests', version: consensusRun.version, sample: 97952, unit: 'cases',
    environment: `On ${consensusRun.date} the project ran consensus-specs v1.7.3 vectors and separate library suites.`,
    result: 'The project reports 97,952 cases passed across the consensus and library suites.',
    limit: 'The fixtures specify payload validity. They do not check payload execution with a live client.',
    source: consensusRun.report,
    more: [['Suite methods', source('eth-cl-blood', 'docs/TESTS.md#how-some-suites-are-run')]],
  },
  {
    id: 'private-izar', project: 'eth-cl-blood', kind: 'Observed on a devnet',
    property: 'Validator restarts', version: 'Izar rehearsal',
    visibility: 'Private', network: 'Two-node Izar rehearsal',
    environment: 'The team stopped and restarted the validator client 12 times over three epochs.',
    result: 'Across 628 signatures in blocks, the team observed no reuse of a post-quantum key leaf.',
    limit: 'This was a private exercise. The report gives no public validator result.',
    source: source('eth-cl-blood', 'docs/TESTS.md#nodes-and-validators-in-networks'),
    more: [['Private network setup', source('eth-cl-blood', 'docs/PRIVATE_NET.md')]],
  },
  {
    id: 'execution-hoodi', project: 'eth-blood', kind: 'Observed on a devnet',
    property: 'Sync from an empty directory', version: 'Lighthouse 9.0.0', date: '2026-12-29',
    visibility: 'Public', network: 'Hoodi',
    environment: 'Three successive runs on one machine with Lighthouse 9.0.0 as the consensus client.',
    result: 'From Lighthouse startup, the node reached the head in 45, 47 and 44 minutes.',
    limit: 'These times describe that machine and those runs. The third run used a separate peer process.',
    source: source('eth-blood', 'docs/NET.md#hoodi'),
  },
  {
    id: 'consensus-hoodi', project: 'eth-cl-blood', kind: 'Observed on a devnet',
    property: 'Beacon chain head', version: 'One-hour observation', date: '2026-12-29',
    visibility: 'Public', network: 'Hoodi',
    environment: 'One hour following the chain without validators or an execution client.',
    result: 'The beacon node matched the network head in all 305 comparisons.',
    limit: 'This observation covered head selection only. No execution client checked payloads.',
    source: source('eth-cl-blood', 'docs/DESIGN.md#L468-L480'),
    more: [['Network setup', source('eth-cl-blood', 'docs/TESTS.md#nodes-and-validators-in-networks')]],
  },
  {
    id: 'consensus-orbit', project: 'eth-cl-blood', kind: 'Observed on a devnet',
    property: 'Following Izar rules', version: '61-minute observation', date: '2026-12-28',
    visibility: 'Public', network: 'orb-devnet-1',
    environment: 'The beacon node used eth-rattle as its execution client and followed the head for 61 minutes.',
    result: 'The node matched the public reference head in all 307 comparisons, each 0.6 seconds before the slot ended.',
    limit: 'No validators ran in this observation. The result applies only to this client pairing.',
    source: source('eth-cl-blood', 'docs/DESIGN.md#with-an-execution-client-from-the-first-slot-on'),
  },
];
