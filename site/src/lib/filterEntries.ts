import type { EipEntry, ForkInfo, Layer, Status } from '../data/eips';

export type Filters = { layer: Layer | 'all'; status: Status | 'all'; query: string };

export const allEntries: Filters = { layer: 'all', status: 'all', query: '' };

export type HighlightOptions = {
  examples?: string[];
  highlightIds?: string[];
};

export function upgradeHighlights(entries: EipEntry[], { examples = [], highlightIds }: HighlightOptions = {}) {
  // Explicit previews must never backfill from an older Strawmap snapshot.
  if (highlightIds) return entries.filter((entry) => highlightIds.includes(entry.id)).slice(0, 4);

  // Otherwise prefer headliners, then examples, then fill up to two links.
  const selected = new Set(entries.filter((entry) => entry.strawmap?.headliner));
  for (const id of examples) {
    const entry = entries.find((item) => item.id === id);
    if (entry) selected.add(entry);
  }
  for (const entry of entries) {
    if (selected.size >= 2) break;
    selected.add(entry);
  }
  return [...selected].slice(0, 4);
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
