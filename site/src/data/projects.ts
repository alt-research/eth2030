export type Implementation = 'go' | 'rattle';
export type ProjectId = 'eth-rattle' | 'eth-cl-rattle' | 'leanvm-rattle' | 'evm-rattle';
export const viewName = { go: 'ETH2030 Go', rattle: 'ETH2030 Rattle' };
export const introductions = {
  go: 'An experimental Ethereum execution client written in Go. Explore Ethereum’s roadmap through running code, tests and devnet results.',
  rattle:
    'Two Ethereum clients and two virtual machines built with Rattle. Explore how we check the software, from individual EVM instructions to blocks proposed on a devnet.',
};
export const goProject = {
  id: 'eth2030',
  view: 'go',
  name: viewName.go,
  layer: 'EL',
  summary: introductions.go,
  aliases: ['Go', 'EL', 'execution', 'home'],
  repo: 'https://github.com/alt-research/eth2030',
} as const;

type Project = {
  id: ProjectId;
  name: string;
  layer: 'EL' | 'CL' | 'VM';
  aliases: string[];
  summary: string;
  repoName: string;
  proof: string;
  tests: string;
  build: string;
  revision: string;
  published: string;
};

function project(info: Project) {
  const repo = `https://github.com/alt-research/${info.repoName}`;
  return {
    ...info,
    view: 'rattle' as const,
    repo,
    build: repo + info.build,
    proof: repo + info.proof,
    tests: repo + info.tests,
    issues: repo + '/issues',
    license: repo + '/blob/main/LICENSE',
    href: `/rattle/#${info.id}`,
  };
}

const clientLinks = { build: '#quickstart', proof: '#formal-verification', tests: '/blob/main/docs/TESTS.md' };
export const projects = [
  project({
    id: 'eth-rattle',
    name: 'Ethereum execution client',
    layer: 'EL',
    repoName: 'eth-rattle',
    aliases: ['EL', 'execution', 'payload'],
    summary:
      'Runs transactions, builds execution payloads and checks blocks. Start here to compare how clients agree on state changes.',
    ...clientLinks,
    published: '2026-12-27',
    revision: '6d761d8d4531172ae90766532836ab499b0446ff',
  }),
  project({
    id: 'eth-cl-rattle',
    name: 'Ethereum consensus client',
    layer: 'CL',
    repoName: 'eth-cl-rattle',
    aliases: ['CL', 'consensus', 'beacon', 'validator'],
    summary: 'Follows the beacon chain and chooses the chain head. Validators use it to vote and propose blocks.',
    ...clientLinks,
    published: '2026-12-28',
    revision: '73c0591eb4f3be4b65a7d4bb8b6004fd266d7560',
  }),
  project({
    id: 'leanvm-rattle',
    name: 'leanVM',
    layer: 'VM',
    repoName: 'leanVM-rattle',
    aliases: ['leanVM', 'leanXMSS', 'post-quantum'],
    summary:
      'Generates and verifies proofs for batches of post-quantum signatures. Explore the Rattle port of leanVM.',
    build: '#quickstart',
    proof: '/blob/main/docs/SOUNDNESS.md',
    tests: '/blob/main/docs/TESTING.md',
    published: '2026-12-28',
    revision: 'e4d9b97da10d9114e7ccefc1eaee770137503a1b',
  }),
  project({
    id: 'evm-rattle',
    name: 'Ethereum Virtual Machine',
    layer: 'VM',
    repoName: 'evm-rattle',
    aliases: ['EVM', 'precompiles', 'smart contracts'],
    summary:
      'Executes smart contracts and checks instruction results, gas charges and state changes against a formal specification.',
    build: '#quick-start',
    proof: '#precompiled-contracts',
    tests: '#testing',
    published: '2026-12-28',
    revision: '944cb5be7ca492756cb4186a9cbb49e23db8e100',
  }),
];

export function owner(id: ProjectId) {
  const found = projects.find((p) => p.id === id);
  if (!found) throw new Error(`Unknown Rattle project ${id}`);
  return found;
}

export function source(id: ProjectId, path: string, revision = owner(id).revision) {
  return `${owner(id).repo}/blob/${revision}/${path.replace('.md#L', '.md?plain=1#L')}`;
}
