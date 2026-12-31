import { owner, source, type BloodProjectId } from './projects.ts';

// Derive the revision label and source URL together. Older reports can keep a
// different revision from the source paths in the client catalogue.
export function bloodReport<P extends BloodProjectId>(project: P, path: string, revision = owner(project).revision) {
  return { project, revision, source: source(project, path, revision) };
}

// The Amsterdam column of the execution report. Each fixture appears once,
// even when the client and the EVM both ran it.
const amsterdam = { state: 16907, blocks: 27040, payloads: 27085, syncing: 9, transactions: 94 };
export const executionRun = {
  ...bloodReport('eth-blood', 'docs/TESTS.md#results'),
  version: 'tests@v21.0.3',
  date: '29 December 2026',
  count: Object.values(amsterdam).reduce((sum, count) => sum + count, 0),
};

// The "Together" row covers the two presets. The next table covers five
// libraries. Only two of those have an individual EIP mapping in this review.
const consensus = { minimal: 84924, mainnet: 11420 };
const libraries = { ssz: 575, kzg: 344, bls: 139, slashing: 38, deposits: 512 };
export const consensusRun = {
  ...bloodReport('eth-cl-blood', 'docs/TESTS.md#results'),
  version: 'v0.1.0',
  date: '29 December 2026',
  count: Object.values({ ...consensus, ...libraries }).reduce((sum, count) => sum + count, 0),
};

export const bloodSamples = [
  {
    run: consensusRun,
    number: 3076,
    count: libraries.slashing,
    suite: 'slashing protection interchange v5.3.0',
    runner: 'apps/conformance/slashing.blood',
  },
  {
    run: consensusRun,
    number: 4881,
    count: libraries.deposits,
    suite: 'EIP-4881 deposit tree',
    runner: 'apps/conformance/networks.blood#L81',
  },
];
