import { evidence, subjects } from '../data/evidence.ts';
import { owner, source, type ProjectId } from '../data/projects.ts';
import { executionRows, consensusRows, vmRows } from '../data/rattleEntries.ts';

export const unknown = 'No published evidence yet';
export function reportsFor(subject: string) {
  return evidence.filter((record) => subjects[subject]?.includes(record.id));
}

type Reference = {
  project: ProjectId;
  kind: 'Source' | 'Tested' | 'Proved' | 'Related' | 'Not applicable';
  description: string;
  limit: string;
  links: [string, string][];
};

const roles: Record<number, [string, string]> = {
  8483: [
    'Collect key registration requests in execution blocks.',
    'Process registrations in the consensus state.',
  ],
  8282: ['Collect builder requests in the execution layer.', 'Process builder requests in the consensus layer.'],
  7843: ['Read the slot number during execution.', 'Include the slot number when checking a payload.'],
};
const consensusRoles: Record<number, string> = {
  3675: 'Process execution payloads and check the transition to proof of stake.',
  7044: 'Accept signed voluntary exits across later forks.',
  7045: 'Extend the inclusion window for attestations.',
  7514: 'Limit the number of new validator activations in each epoch.',
  7892: 'Apply blob parameter changes when selecting the fork digest.',
  7917: 'Compute the proposer schedule in advance.',
  8560: 'Disable attester slashings for the configured interval before Izar.',
  8261: 'Look up the gas limit for a slot in the network schedule.',
  8148: 'Set a withdrawal threshold at deposit or key registration. Later threshold changes were removed in the reviewed draft.',
  8390: 'Apply the Izar transition without sync committees.',
  8530: 'Process the draft Izar signature and randomness rules.',
  8561: 'Apply the higher effective balance limit in the Izar draft.',
  2333: 'Derive validator keys according to the standard now maintained as ERC-2333.',
  2334: 'Use the validator account paths now maintained as ERC-2334.',
  2335: 'Read and write validator keystores using the format now maintained as ERC-2335.',
  3076: 'Import and export validator slashing protection records.',
  4881: 'Load and maintain deposit tree snapshots.',
  4895: 'Check execution withdrawals against the beacon state.',
  4788: 'Supply the parent beacon block root to the execution client.',
  4844: 'Track blob commitments on the consensus side.',
  6110: 'Read validator deposits from execution payloads.',
  7002: 'Process withdrawal requests that originate on the execution layer.',
  7251: 'Apply the higher maximum effective balance in Electra.',
  7549: 'Process attestations spanning multiple committees.',
  7685: 'Handle execution requests in the beacon state transition.',
  7691: 'Account for the higher blob limit in Electra.',
  7594: 'Track custody of data columns for sampling.',
  7688: 'The matrix links the extensible SSZ containers and lists together.',
  7916: 'The matrix links the extensible SSZ containers and lists together.',
  7732: 'Track builders and process execution payloads separately from beacon blocks.',
  8045: 'Exclude slashed validators from proposer selection.',
  8061: 'Update the churn rules for exits and consolidations.',
  8015: 'Remove legacy deposit data from Heze beacon blocks.',
  8365: 'Check withdrawal addresses for new validators.',
  8558: 'The Izar matrix links to the Orbit voting rules.',
  8070: 'Tell the execution client which columns the node keeps.',
};
const exceptions: Record<number, string> = {
  7805: 'The report lists FOCIL code. Its test networks leave inclusion lists disabled and the table gives no official tests.',
  4758: 'The SENDALL rule is specific to the hegota-devnet-1 implementation.',
  8565: 'The VOUCH instruction is specific to the hegota-devnet-1 implementation.',
  1283: 'The rule applies to Constantinople. Petersburg reversed this change.',
  8141: 'Devnet-1 changed the signature, pricing and execution rules. Relay checks only cover signatures up to 100,000 gas. The client relays everything its pool accepts.',
  8483: 'Devnet-1 changed the contracts and their access list allowances.',
  7851: 'Devnet-1 also allows SETSELFDELEGATE during contract creation.',
  8151: 'Devnet-1 changed the price and excluded transient storage.',
};

function codeLinks(project: ProjectId, paths: string[] = []): Reference['links'] {
  const p = owner(project);
  return paths.map((path) => {
    const file = /\.(rs|rt)$/.test(path);
    const parts = path.split('/');
    const label = parts.at(-2) === 'src' ? parts.at(-3) + '/' + parts.at(-1) : parts.slice(-2).join('/');
    return [label, `${p.repo}/${file ? 'blob' : 'tree'}/${p.revision}/${path}`];
  });
}

export function references(id: string): Reference[] {
  const n = Number(id.replace(/^eip-/, ''));
  const refs: Reference[] = [];
  const el = executionRows.find((r) => r.eips.includes(n));
  if (el) {
    const matrix = (line: number) => source('eth-rattle', 'docs/EIPS.md#L' + line);
    const links: Reference['links'] = [[el.suite ? 'Fixture counts' : 'EL reference', matrix(el.line)]];
    const counts = [
      el.state && el.state.toLocaleString('en-US') + ' state',
      el.blockchain && el.blockchain.toLocaleString('en-US') + ' blockchain',
    ]
      .filter(Boolean)
      .join(' and ');
    const suite =
      el.suite === 'develop' ? 'execution-spec-tests v5.4.0 develop' : 'tests-hegota-devnet v0.1.0 for devnet-0';
    if (el.code && el.code !== el.line) links.push(['Code index', matrix(el.code)]);
    if (el.suite) links.push(['Suite and build', matrix(el.suite === 'develop' ? 8 : 79)]);
    if (el.update) links.push(['Rule changes', matrix(el.update)]);
    if (n === 8141) links.push(['Relay scope', matrix(136)]);
    refs.push({
      project: 'eth-rattle',
      kind: el.suite ? 'Tested' : 'Source',
      description: [
        roles[n]?.[0],
        counts
          ? `The proof build passed ${counts} cases in ${suite}.`
          : 'The execution client implements this rule in the linked source files.',
      ]
        .filter(Boolean)
        .join(' '),
      limit:
        el.eips.length > 1
          ? 'EIP-7976 and EIP-7981 share this sample. Neither has an individual count here.'
          : (exceptions[n] ??
            (el.suite ? 'Counts cover the listed fixture folders only.' : 'No separate test count in this row.')),
      links: [...links, ...codeLinks('eth-rattle', el.paths)],
    });
  }
  const cl = consensusRows.find((r) => r.eips.includes(n));
  if (cl)
    refs.push({
      project: 'eth-cl-rattle',
      kind: 'Source',
      description: roles[n]?.[1] ?? consensusRoles[n],
      limit: 'The reference carries no per-EIP test count.',
      links: [
        ['CL code index', source('eth-cl-rattle', 'docs/EIPS.md#L' + cl.line)],
        ...codeLinks('eth-cl-rattle', cl.paths),
      ],
    });
  const vm = vmRows.find((r) => r.eips.includes(n));
  if (vm) {
    const links = codeLinks('evm-rattle', vm.paths);
    if (vm.line) {
      links.unshift([
        n === 3155 ? 'Trace format' : 'EVM specification',
        source('evm-rattle', 'README.md#L' + vm.line),
      ]);
    }
    const proved: Record<number, string> = {
      2537: 'The model covers prices and accepted input sizes at all seven addresses. Output proofs cover 0x0b–0x0e.',
      7928: 'The encoded bytes of the block access list agree with the project specification.',
      6110: 'The model checks deposit extraction and rejects malformed deposit logs.',
      7685: 'The model checks the request hash against the block header.',
    };
    refs.push({
      project: 'evm-rattle',
      kind: proved[n] ? 'Proved' : 'Source',
      description: proved[n] ?? ({
        3155: 'The state test runner emits a JSON trace for each instruction.',
        7892: 'The EVM receives the active blob limit as an input. The execution client applies the fork schedule.',
      } as Record<number, string>)[n] ?? 'The linked EVM source covers this rule.',
      limit: proved[n]
        ? 'The proof relies on the project model and checker. Ethereum conformance needs separate testing.'
        : 'This reference alone establishes no individual EIP result.',
      links,
    });
  }
  if (n === 2537) {
    refs.push(
      {
        project: 'evm-rattle',
        kind: 'Tested',
        description: 'Outputs at 0x0f–0x11 have tests only.',
        limit: 'The suite reports no separate sample size for these three addresses.',
        links: [['Precompile table', source('evm-rattle', 'README.md#L204')]],
      },
      {
        project: 'eth-cl-rattle',
        kind: 'Not applicable',
        description: 'Execution of EVM precompiles belongs to the execution layer.',
        limit: 'This distinction concerns only the precompile operation.',
        links: [
          [
            'EIP-2537',
            'https://github.com/ethereum/EIPs/blob/ade9e9cab7e148bba4cd293f916a4a189cd7a8aa/EIPS/eip-2537.md#constants',
          ],
        ],
      },
    );
  }
  const direct =
    id === 'eip-8025' ? 'guest-inputs' : id === 'feature-fast-confirmation' ? 'fast-confirmation' : null;
  if (direct) {
    const r = evidence.find((record) => record.id === direct)!;
    refs.push({
      project: r.project,
      kind: 'Tested',
      description: `${r.version}. ${r.environment} ${r.result}`,
      limit: r.limit,
      links: [['Test report', r.source], ...(r.more ?? [])],
    });
  }
  if (id.startsWith('feature-')) {
    for (const project of new Set(reportsFor(id).map((r) => r.project))) {
      refs.push({
        project,
        kind: 'Related',
        description: 'The project reports related experiments below.',
        limit: 'These results do not establish integration of this roadmap feature.',
        links: [],
      });
    }
  }
  return refs;
}

export function projectLabels(id: string) {
  const labels = new Map<ProjectId, Set<string>>();
  for (const { project, kind } of references(id)) {
    if (kind === 'Not applicable') continue;
    if (!labels.has(project)) labels.set(project, new Set());
    labels.get(project)!.add(kind);
  }
  return [...labels].map(([project, kinds]) => ({
    name: owner(project).repoName,
    kinds: [...kinds].join(' and '),
  }));
}

export function entrySummary(id: string) {
  return (
    projectLabels(id)
      .map(({ name, kinds }) => `${name} (${kinds})`)
      .join(', ') || unknown
  );
}

// Show one named test per project. The suites have different units and overlapping scopes.
const samples: Record<ProjectId, [id: string, label: string]> = {
  'eth-rattle': ['generated-blocks', 'Generated blocks'],
  'eth-cl-rattle': ['izar-tests', 'Izar test cases'],
  'leanvm-rattle': ['known-answers', 'Reference checks'],
  'evm-rattle': ['precompile-tests', 'Precompile cases'],
};

export function projectSample(project: ProjectId) {
  const [id, label] = samples[project];
  const report = evidence.find((r) => r.id === id && r.project === project);
  if (report?.kind !== 'Tested') throw new Error(`Missing test sample for ${project}`);
  return { id, label, count: report.sample };
}
