export const views = ['go', 'rattle', 'blood'] as const;
export type Implementation = (typeof views)[number];
export const viewLabel = { go: 'Go', rattle: 'Rattle', blood: 'Blood' };
export type BloodProjectId = 'eth-blood' | 'eth-cl-blood';
export type ProjectId = 'eth-rattle' | 'eth-cl-rattle' | 'leanvm-rattle' | 'evm-rattle';
export const viewName = { go: 'ETH2030 Go', rattle: 'ETH2030 Rattle', blood: 'ETH2030 Blood' };
export const introductions = {
  go: 'An experimental Ethereum execution client written in Go. Explore Ethereum’s roadmap through running code, tests and devnet results.',
  blood: 'Two experimental Ethereum clients written in Blood. The execution client processes transactions and maintains state. The consensus client follows the beacon chain and supports validator duties.',
  rattle: 'Two Ethereum clients and two virtual machines built with Rattle.',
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

type ProjectProfile = {
  name: string;
  aliases: string[];
  summary: string;
  build: string;
  revision: string;
  published: string;
};

type RattleProject = ProjectProfile & {
  id: ProjectId;
  layer: 'EL' | 'CL' | 'VM';
  repoName: string;
  proof: string;
  tests: string;
};

function links(view: Exclude<Implementation, 'go'>, id: string, repoName: string) {
  const repo = `https://github.com/alt-research/${repoName}`;
  return {
    repo,
    issues: repo + '/issues',
    license: repo + '/blob/main/LICENSE',
    href: `/${view}/#${id}`,
  };
}

function project(info: RattleProject) {
  const urls = links('rattle', info.id, info.repoName);
  const { repo } = urls;
  return {
    ...info,
    view: 'rattle' as const,
    ...urls,
    build: repo + info.build,
    proof: repo + info.proof,
    tests: repo + info.tests,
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

export const bloodWarning =
  'Both clients are experimental and unaudited. Blood is pre-alpha. Do not use either client with real funds or production validators.';

function bloodClient(info: ProjectProfile & {
  id: BloodProjectId;
  layer: 'EL' | 'CL';
  capabilities: string;
  limitations: string;
  docs: string;
  requirements: string;
  commands: string[];
  unsupported: string;
  untested: string;
}) {
  const urls = links('blood', info.id, info.id);
  return {
    ...info,
    ...urls,
    view: 'blood' as const,
    repoName: info.id,
    build: urls.repo + info.build,
    capabilities: urls.repo + info.capabilities,
    limitations: urls.repo + info.limitations,
    docs: urls.repo + info.docs,
    tests: urls.repo + '/blob/main/docs/TESTS.md',
  };
}

const nativeLibraries = ['tools/get_blst.sh', 'tools/get_ckzg.sh', 'tools/get_secp256k1.sh'];
const libraryPath = 'export LIBRARY_PATH="$PWD/.native/ckzg:$PWD/.native/blst:$PWD/.native/secp256k1"';

export const bloodProjects = [
  bloodClient({
    id: 'eth-blood',
    layer: 'EL',
    name: 'Ethereum execution client',
    aliases: ['Blood', 'EL', 'execution', 'execution client', 'payload'],
    summary: 'Builds and checks blocks, stores Ethereum state on disk and serves JSON-RPC over HTTP and WebSocket.',
    unsupported: 'No archive of past states. Blocks before Osaka can be served but are not checked.',
    untested: 'Mainnet and multi-week operation.',
    build: '#building',
    capabilities: '#what-works',
    limitations: '/blob/main/docs/STATUS.md',
    docs: '/blob/main/docs/RPC.md',
    requirements: 'Blood 0.0.25, a C compiler and Git. Full link-time optimization needs ld.lld on Linux.',
    commands: [...nativeLibraries, libraryPath, 'blood build ethblood.main --lto full -o ethblood'],
    published: '2026-12-30',
    revision: 'e591be1cc1382cdd69697b49030e66b8e9eebccd',
  }),
  bloodClient({
    id: 'eth-cl-blood',
    layer: 'CL',
    name: 'Ethereum consensus client',
    aliases: ['Blood', 'CL', 'consensus', 'consensus client', 'beacon', 'validator'],
    summary: 'The beacon node follows the chain and serves the Beacon API. The validator client manages keys, votes and proposes blocks.',
    unsupported: 'No builder support from Izar onward. Binaries are available only for x86-64 Linux.',
    untested: 'Mainnet, public validator duties and multi-day runs.',
    build: '#build-it',
    capabilities: '#what-it-does',
    limitations: '#what-isnt-there',
    docs: '#documents',
    requirements: 'x86-64 Linux with Blood 0.0.25, Clang, Git, curl, make and Perl.',
    commands: [...nativeLibraries, 'tools/get_quic.sh', libraryPath, 'blood test',
      'blood build beacon.main --release -o beacon', 'blood build validator.main --release -o validator'],
    published: '2026-12-29',
    revision: 'b070fb3ce1a4274a7df8f72129d38812179e74ad',
  }),
];

export const clientProjects = [...projects, ...bloodProjects];
export function owner(id: ProjectId | BloodProjectId) {
  const found = clientProjects.find((p) => p.id === id);
  if (!found) throw new Error(`Unknown project ${id}`);
  return found;
}

export function source(id: ProjectId | BloodProjectId, path: string, revision = owner(id).revision) {
  return `${owner(id).repo}/blob/${revision}/${path.replace('.md#L', '.md?plain=1#L')}`;
}
