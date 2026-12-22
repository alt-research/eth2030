import type { EipEntry, ForkInfo, Layer, Status } from '../data/eips';

export type Filters = { layer: Layer | 'all'; status: Status | 'all'; query: string };

export const allEntries: Filters = { layer: 'all', status: 'all', query: '' };

// Prefer the Strawmap headliners and fill any free slot in tracker order.
export function upgradeHighlights(entries: EipEntry[]) {
  const headliners = entries.filter((entry) => entry.strawmap?.headliner);
  const others = entries.filter((entry) => !entry.strawmap?.headliner);
  return [...headliners, ...others].slice(0, 2);
}

type Phase = { stage: Pick<ForkInfo, 'id' | 'name'>; entries: EipEntry[] };

// The full roadmap retains phases with zero pending labels to show their scope.
export function pendingByPhase(upgrades: Phase[]) {
  const phases = upgrades.map(({ stage, entries }) => ({
    id: stage.id,
    name: stage.name,
    entries: entries.filter((entry) => entry.status !== 'complete'),
  }));
  return { phases, total: phases.reduce((sum, phase) => sum + phase.entries.length, 0) };
}

export function openWorkByUpgrade(upgrades: Phase[]) {
  const { phases, total } = pendingByPhase(upgrades);
  return { phases: phases.filter((phase) => phase.entries.length > 0), total };
}

export function filterEntries(entries: EipEntry[], filters: Filters) {
  const query = filters.query
    .trim()
    .toLowerCase()
    .replace(/^eip\s*[-#]?\s*(?=\d)/, 'eip-');
  return entries.filter(
    (entry) =>
      (filters.layer === 'all' || filters.layer === entry.layer) &&
      (filters.status === 'all' || filters.status === entry.status) &&
      (!query ||
        [entry.id, entry.title, entry.category, entry.strawmap?.item].some((value) =>
          value?.toLowerCase().includes(query),
        )),
  );
}

// Each status button previews the results of switching to it without clearing the other filters.
export function statusTotals(entries: EipEntry[], filters: Filters) {
  const matches = filterEntries(entries, { ...filters, status: 'all' });
  const counts = new Map<Status, number>();
  for (const { status } of matches) counts.set(status, (counts.get(status) ?? 0) + 1);
  return { total: matches.length, counts };
}
