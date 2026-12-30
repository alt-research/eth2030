import { owner, source, type BloodProjectId, type ProjectId } from './projects.ts';

export const reviewed = '2026-12-28';
const consensusReport = 'a7f6f1d4e8159473aedf0be1b13d54f4222db1f8';
const consensus = (section: string) => source('eth-cl-rattle', 'docs/TESTS.md#' + section, consensusReport);

// Document dates are commit dates. A run time is recorded separately when reported.
export function reportDate(record: Evidence) {
  return record.source.includes(consensusReport) ? '2026-12-27' : owner(record.project).published;
}

type Claim<P> = {
  id: string;
  project: P;
  property: string;
  version: string;
  environment: string;
  result: string;
  limit: string;
  source: string;
  more?: [label: string, url: string][];
};

export type Evidence<P extends ProjectId | BloodProjectId = ProjectId> = Claim<P> &
  (
    | { kind: 'Proved'; assumptions: string }
    | { kind: 'Tested'; sample: number; unit: string }
    | ({ kind: 'Observed on a devnet'; visibility: 'Public' | 'Private'; network: string } &
        (P extends BloodProjectId ? { date?: string } : { date: string }))
    | { kind: 'Planned'; decision: string }
  );

const bazel = 'Bazel proof build with Rattle 3237c1496';
const trust = 'Assumes the checker and processor model are correct. Memory and stack can still run out.';
const model =
  'Assumes the project’s specification and proof checker. Agreement with Ethereum needs separate tests.';
const evm = 'evm-rattle 944cb5be';
const lean = 'leanVM protocol v18';

function fork(id: string, name: string, sample: number): Evidence {
  return {
    id,
    project: 'eth-cl-rattle',
    property: name + ' consensus tests',
    kind: 'Tested',
    version: 'consensus-specs v1.7.3',
    sample,
    unit: 'cases',
    environment: 'Conformance runner built with Rattle 3237c14 on x86-64 Linux.',
    result: `All ${sample.toLocaleString('en-US')} ${name} cases passed across the minimal, mainnet and compliance suites.`,
    limit: 'Counts cover the fork. The extra fork-choice replay skips cases that resend a forgotten block.',
    source: consensus('by-fork'),
    more: [['Replay exceptions', consensus('how-some-suites-are-run')]],
  };
}

export const evidence: Evidence[] = [
  {
    id: 'execution-build',
    project: 'eth-rattle',
    property: 'Execution binaries',
    kind: 'Proved',
    version: bazel,
    environment: 'The stateless, import, client and conformance executables.',
    result: 'The four executables have no undefined behavior for any input.',
    assumptions: trust,
    limit: 'The proof leaves panics and result correctness open. Cargo builds fall outside it.',
    source: source('eth-rattle', 'README.md#formal-verification'),
  },
  {
    id: 'generated-blocks',
    project: 'eth-rattle',
    property: 'Generated blocks',
    kind: 'Tested',
    version: '22 Dec 2026',
    environment:
      'First hegota-devnet-1 release rules. The generator used an earlier build without a consensus client.',
    sample: 200000,
    unit: 'blocks',
    result: 'Reth 4649ca0, ethrex 406c84b and Nethermind 822e1a8 each accepted the same 200,000 generated blocks.',
    limit:
      'These were input cases. The report gives no generator binary ID and makes no public proposal claim for this run.',
    source: source('eth-rattle', 'docs/TESTS.md#judged-by-other-clients'),
    more: [['Generator', source('eth-rattle', 'docs/NETWORKS.md#random-blocks-for-other-clients')]],
  },
  {
    id: 'guest-inputs',
    project: 'eth-rattle',
    property: 'EIP-8025 guest messages',
    kind: 'Tested',
    version: 'tests-zkevm v21.0.7',
    environment: 'The conformance runner used Amsterdam messages with execution witnesses.',
    sample: 26804,
    unit: 'cases',
    result: 'All 26,804 guest responses matched the expected bytes.',
    limit:
      'The report covers guest input and output. The team has yet to generate a zkVM proof with this program.',
    source: source('eth-rattle', 'docs/TESTS.md#blocks-as-a-proof-gets-them'),
    more: [['Program limits', source('eth-rattle', 'README.md#L174')]],
  },
  {
    id: 'witness-tests',
    project: 'eth-rattle',
    property: 'Execution witnesses',
    kind: 'Tested',
    version: 'tests-zkevm v21.0.7',
    environment: 'The conformance runner compared trie nodes, code and headers for 27,996 Amsterdam blocks.',
    sample: 24512,
    unit: 'tests',
    result: 'All 24,512 witness tests passed after fixes to trie handling and witness contents.',
    limit:
      'This checks witness construction on fixtures. It leaves partial-state operation on a live network open.',
    source: source('eth-rattle', 'docs/TESTS.md#blocks-as-a-proof-gets-them'),
  },
  {
    id: 'consensus-build',
    project: 'eth-cl-rattle',
    property: 'Consensus binaries',
    kind: 'Proved',
    version: bazel,
    environment: 'The beacon, validator, conformance and speed executables.',
    result: 'All four have no undefined behavior. The beacon and validator programs also have panic proofs.',
    assumptions: trust,
    limit: 'Consensus correctness and patched Cargo builds remain outside this claim.',
    source: source('eth-cl-rattle', 'README.md#formal-verification'),
  },
  fork('gloas-tests', 'Gloas', 13710),
  fork('heze-tests', 'Heze', 12528),
  fork('izar-tests', 'Izar', 9320),
  {
    id: 'fast-confirmation',
    project: 'eth-cl-rattle',
    property: 'Fast confirmation rule',
    kind: 'Tested',
    version: 'consensus-specs v1.7.3',
    environment: 'Conformance runner built with Rattle 3237c14 on x86-64 Linux.',
    sample: 1686,
    unit: 'cases',
    result: 'The minimal preset passed all 1,686 fast confirmation cases.',
    limit:
      'The archive lists no mainnet preset cases here. The suite does not measure confirmation time on a network.',
    source: consensus('by-suite'),
  },
  {
    id: 'validator-simulation',
    project: 'eth-cl-rattle',
    property: 'Validator key change',
    kind: 'Tested',
    version: 'Report a7f6f1d4',
    environment: 'One validator test with a simulated Heze to Izar chain. Binary ID unspecified.',
    sample: 74,
    unit: 'signature leaves',
    result:
      'The validator switched from BLS to its registered post-quantum key. The test checked signatures and saw no reuse across 74 leaves.',
    limit: 'This simulation did not exhaust a full key or involve another consensus client.',
    source: consensus('validators-in-izar'),
  },
  {
    id: 'port-build',
    project: 'leanvm-rattle',
    property: 'Port memory safety',
    kind: 'Proved',
    version: lean,
    environment: 'Eight port executables with a successful Rattle verdict in the default proof configuration.',
    result: 'The six known-answer programs, benchmark and timing program have no undefined behavior.',
    assumptions: 'Assumes the checker and the modeled x86-64-v3 CPU and Linux 6.18.',
    limit: 'This leaves protocol soundness and output correctness open.',
    source: source('leanvm-rattle', 'docs/SOUNDNESS.md#the-claim'),
  },
  {
    id: 'known-answers',
    project: 'leanvm-rattle',
    property: 'Port reference vectors',
    kind: 'Tested',
    version: lean,
    environment:
      'Six known-answer programs compared with leanVM d3cf25b5b, including runs of the proved binaries.',
    sample: 2267,
    unit: 'checks',
    result: 'All 2,267 checks passed, including 364 checks of leanPCS openings.',
    limit: 'The zkDSL compiler uses the older 9c35d8392 reference. These checks cover the port.',
    source: source('leanvm-rattle', 'docs/TESTING.md#known-answers'),
    more: [
      [
        'Earlier v17 report',
        source('leanvm-rattle', 'docs/TESTING.md', 'c934c6161da7fda69aa1c3a0b52e8e31a436db78'),
      ],
    ],
  },
  {
    id: 'lean-verifier',
    project: 'leanvm-rattle',
    property: 'Verifier agreement',
    kind: 'Tested',
    version: lean,
    environment: 'The rustc build of the port compared with the executable Lean specification.',
    sample: 13600,
    unit: 'comparisons',
    result: 'Both verifiers agreed on 13,600 cases. They accepted 68 proofs and rejected 13,532 damaged copies.',
    limit: 'Only these inputs were compared. This run has no executable safety verdict.',
    source: source('leanvm-rattle', 'docs/TESTING.md#the-lean-specification'),
  },
  {
    id: 'aggregation-tests',
    project: 'leanvm-rattle',
    property: 'Aggregation checks',
    kind: 'Tested',
    version: lean,
    environment: 'The rustc port and the Lean specification were each compared with upstream results.',
    sample: 33,
    unit: 'calls',
    result:
      'Results agreed on 33 calls. Ten produced proofs and 23 were refused. Two additional forged proofs were rejected.',
    limit: 'Lean generated one proof and checked the other nine. This does not establish consensus integration.',
    source: source('leanvm-rattle', 'docs/TESTING.md#the-lean-specification'),
  },
  {
    id: 'precompiles',
    project: 'evm-rattle',
    property: 'Precompile prices, sizes and outputs',
    kind: 'Proved',
    version: evm,
    environment: 'Precompiled contracts in the Rattle EVM proof build.',
    result: 'Proofs cover gas pricing and accepted input sizes for 18 precompiles, and outputs for 13.',
    assumptions: model,
    limit: 'The other five outputs have tests only.',
    source: source('evm-rattle', 'README.md#precompiled-contracts'),
  },
  {
    id: 'precompile-tests',
    project: 'evm-rattle',
    property: 'Precompile comparison',
    kind: 'Tested',
    version: evm,
    environment:
      'The contracts suite compared official and random inputs at several gas allowances with execution-specs.',
    sample: 30762,
    unit: 'cases',
    result: 'The suite found no differences in 30,762 cases.',
    limit: 'This sample spans the whole suite. The report does not break it down by precompile.',
    source: source('evm-rattle', 'README.md#L350'),
  },
  {
    id: 'hegota-public',
    project: 'eth-cl-rattle',
    property: 'A proposal on Hegotá',
    kind: 'Observed on a devnet',
    visibility: 'Public',
    network: 'hegota-devnet-0',
    date: '2026-12-24',
    version: '24 Dec 2026 at 20:47:36 UTC',
    environment:
      'The team reports 11 validators (4219–4229) using eth-cl-rattle with eth-rattle. This sample falls after PR 53 on the patched Cargo setup.',
    result: 'The chain includes a block proposed by validator 4221 at slot 74838.',
    limit:
      'The header confirms inclusion. It cannot establish the client binary, time of finality or the total at the report cutoff.',
    source: consensus('validators-on-a-public-devnet'),
    more: [
      ['Slot 74838', 'https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/beacon/headers/74838'],
      ['Build patches', source('eth-cl-rattle', 'docs/NETWORKS.md#public-networks', consensusReport)],
    ],
  },
  {
    id: 'izar-private',
    project: 'eth-cl-rattle',
    property: 'Izar rehearsal',
    kind: 'Observed on a devnet',
    visibility: 'Private',
    network: 'Izar',
    date: '2026-12-23',
    version: '23 Dec 2026',
    environment:
      'Four eth-cl-rattle nodes used eth-rattle twice, ethrex and Nethermind on the minimal preset. Binary IDs unspecified.',
    result:
      'After a storage fix, all four nodes crossed at slot 80 and agreed on 33 Izar blocks. The contract accepted all 126 submitted key registrations.',
    limit: 'The first attempt stalled at the fork. The repeat used small keys and one consensus implementation.',
    source: consensus('a-network-with-izar'),
  },
  {
    id: 'upstream-build',
    project: 'leanvm-rattle',
    property: 'Upstream Rust build',
    kind: 'Planned',
    version: 'Proposal at e4d9b97d',
    environment: 'A separate patch adds a safe build mode to upstream leanVM sources.',
    result: 'The team proposes adopting the patched build mode upstream.',
    decision: 'Upstream adoption remains open.',
    limit: 'The experiment gives no verdict for the default upstream build or consensus deployment.',
    source: source('leanvm-rattle', 'README.md#leanvms-own-source'),
  },
];

export const subjects: Record<string, string[]> = {
  glamsterdam: ['gloas-tests'],
  hegota: ['generated-blocks', 'heze-tests', 'hegota-public'],
  i: ['izar-tests', 'izar-private'],
  registration: ['izar-private'],
  signatures: ['validator-simulation', 'known-answers'],
  proofs: ['lean-verifier', 'port-build', 'upstream-build'],
  'eip-8141': ['generated-blocks'],
  'eip-8558': ['izar-tests', 'izar-private'],
  'eip-8483': ['izar-private'],
  'eip-2537': ['precompile-tests'],
  'feature-validity-only-partial-state': ['witness-tests'],
  'feature-proof-aggregation': ['aggregation-tests'],
  'feature-leanvm-pq-proofs': ['known-answers', 'lean-verifier', 'port-build', 'upstream-build'],
  'feature-leanxmss-pq-attestations': ['known-answers', 'validator-simulation'],
  'feature-leanda-pq-sampling': ['known-answers'],
  'feature-leanpcs-frames': ['known-answers'],
  'feature-lean-sphincs-pq-transactions': ['known-answers'],
};
