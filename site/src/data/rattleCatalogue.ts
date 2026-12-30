import { catalogue, proposal } from '../lib/catalogue.ts';
import { consensusRows, executionRows, vmRows } from './rattleEntries.ts';

export const rattleProjects = ['eth-rattle', 'eth-cl-rattle', 'evm-rattle'] as const;
export type RattleProject = (typeof rattleProjects)[number];

function codeIds(rows: { eips: number[]; paths?: string[] }[]) {
  return new Set(rows.flatMap((row) => (row.paths?.length ? row.eips : [])));
}

const execution = codeIds(executionRows);
const consensus = codeIds(consensusRows);
const vm = codeIds(vmRows);
const all = new Set([...execution, ...consensus, ...vm]);

function entry(number: number) {
  const projects: RattleProject[] = [];
  if (execution.has(number)) projects.push('eth-rattle');
  if (consensus.has(number)) projects.push('eth-cl-rattle');
  if (vm.has(number)) projects.push('evm-rattle');
  return {
    ...proposal(number, execution.has(number), consensus.has(number)),
    view: 'rattle' as const,
    projects,
  };
}

export type RattleEntry = ReturnType<typeof entry>;
export const {
  groups: rattleGroups,
  entries: rattleEips,
  find: rattleEntry,
  keywords: rattleKeywords,
  filter: filterRattleGroups,
} = catalogue([...all].map(entry));
