import { bloodReport, consensusRun, executionRun } from './bloodRuns.ts';
import { source, type BloodProjectId } from './projects.ts';
import type { Evidence } from './evidence';

export const bloodReview = '2026-12-30';

// The report revision can differ from the software build or the day of the run.
type BloodReport = Extract<Evidence<BloodProjectId, string | null>, { kind: 'Tested' | 'Observed on a devnet' }> & {
  revision: string;
};

export const bloodEvidence: BloodReport[] = [
  {
    id: 'amsterdam-tests', kind: 'Tested', ...executionRun,
    property: 'Amsterdam execution tests', sample: executionRun.count, unit: 'cases',
    environment: `Official state, block, Engine API, sync and transaction fixtures on ${executionRun.date}.`,
    result: `All ${executionRun.count.toLocaleString('en-US')} Amsterdam cases passed in the EVM and client runs.`,
    limit: 'The disk run used a subset. The total spans the fork and its transitions.',
    more: [['Scope', source(executionRun.project, 'docs/AMSTERDAM.md#what-changes', executionRun.revision)]],
  },
  {
    id: 'consensus-tests', kind: 'Tested', ...consensusRun,
    property: 'Consensus and library tests', sample: consensusRun.count, unit: 'cases',
    environment: `On ${consensusRun.date} the project ran consensus-specs v1.7.3 vectors and separate library suites.`,
    result: `The project reports ${consensusRun.count.toLocaleString('en-US')} cases passed across the consensus and library suites.`,
    limit: 'The fixtures specify payload validity. They do not check payload execution with a live client.',
    more: [['Suite methods', source(consensusRun.project, 'docs/TESTS.md#how-some-suites-are-run', consensusRun.revision)]],
  },
  {
    id: 'private-izar', kind: 'Observed on a devnet',
    property: 'Validator restarts', version: 'Izar rehearsal', date: null,
    visibility: 'Private', network: 'Two-node Izar rehearsal',
    environment: 'The team stopped and restarted the validator client 12 times over three epochs.',
    result: 'Across 628 signatures in blocks, the team observed no reuse of a post-quantum key leaf.',
    limit: 'This was a private exercise. The report gives no public validator result.',
    ...bloodReport('eth-cl-blood', 'docs/TESTS.md#nodes-and-validators-in-networks'),
    more: [['Private network setup', source('eth-cl-blood', 'docs/PRIVATE_NET.md')]],
  },
  {
    id: 'execution-hoodi', kind: 'Observed on a devnet',
    property: 'Sync from an empty directory', version: 'Lighthouse 9.0.0', date: '2026-12-29',
    visibility: 'Public', network: 'Hoodi',
    environment: 'Three successive runs on one machine with Lighthouse 9.0.0 as the consensus client.',
    result: 'From Lighthouse startup, the node reached the head in 45, 47 and 44 minutes.',
    limit: 'These times describe that machine and those runs. The third run used a separate peer process.',
    ...bloodReport('eth-blood', 'docs/NET.md#hoodi'),
  },
  {
    id: 'consensus-hoodi', kind: 'Observed on a devnet',
    property: 'Beacon chain head', version: 'One-hour observation', date: '2026-12-29',
    visibility: 'Public', network: 'Hoodi',
    environment: 'One hour following the chain without validators or an execution client.',
    result: 'The beacon node matched a public reference node in all 305 head comparisons.',
    limit: 'This observation covered head selection only. No execution client checked payloads.',
    ...bloodReport('eth-cl-blood', 'docs/DESIGN.md#L468-L480'),
    more: [['Network setup', source('eth-cl-blood', 'docs/TESTS.md#nodes-and-validators-in-networks')]],
  },
  {
    id: 'consensus-orbit', kind: 'Observed on a devnet',
    property: 'Following Izar rules', version: '61-minute observation', date: '2026-12-28',
    visibility: 'Public', network: 'orb-devnet-1',
    environment: 'The beacon node used eth-rattle as its execution client and followed the head for 61 minutes.',
    result: 'The node matched the public reference head in all 307 comparisons, each 0.6 seconds before the slot ended.',
    limit: 'No validators ran in this observation. The result applies only to this client pairing.',
    ...bloodReport('eth-cl-blood', 'docs/DESIGN.md#with-an-execution-client-from-the-first-slot-on'),
  },
];
