import { owner, source, type CppProjectId } from './projects.ts';

export function cppReport(project: CppProjectId, path: string, revision = owner(project).revision) {
  return { project, revision, source: source(project, path, revision) };
}

// These releases overlap. Engine and Engine X also encode the same tests differently.
export const executionRun = {
  ...cppReport('eth-cpp', 'docs/linux-2660671.json'),
  build: '26606715233e9e9c0d9497c75af6dd64bfbce355',
  date: '2026-12-31',
  releases: { 'tests@v21.0.3': 357032, 'tests-hegota-devnet@v1.0.0': 568959 },
};

export const consensusRun = {
  ...cppReport('eth-cl-cpp', 'docs/CONFORMANCE.md'),
  version: 'consensus-specs v1.7.3',
  release: 96365,
  supplemental: 1587,
};

// The targeted table has no separate binary pin or run date. Its other
// two rows combine proposals and cannot supply individual case counts.
const frames = {
  ...cppReport('eth-cpp', 'docs/frames.md#L126-L149'),
  version: 'Hegotá devnet 1 v1.0.0',
};

export const cppSamples = [
  {
    number: 8141, run: frames, count: 8456, suite: 'frame transaction',
    runner: 'docs/frames.md#L138-L149',
    detail: 'Per backend, including fork transitions and local Engine fixtures. This selection predates the SSZ tree hash revision.',
  },
  {
    number: 3076, run: consensusRun, count: 38, suite: 'slashing protection interchange v5.3.0',
    runner: 'tests/extra.cpp#L116-L122', detail: 'Supplemental cases on each host. The adapter keeps minimal history in memory.',
  },
  {
    number: 4881, run: consensusRun, count: 512, suite: 'deposit snapshot',
    runner: 'tests/extra.cpp#L123-L127', detail: 'Supplemental cases on each host. These check the tree only.',
  },
];
