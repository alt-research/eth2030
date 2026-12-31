import type { EipEntry, ForkInfo, Layer, Status } from '../data/eips';

export type Filters = {
  project?: string;
  layer: Layer | 'all';
  status: Status | 'all';
  kind?: 'all' | 'eip' | 'feature';
  query: string;
};

export const allEntries: Filters = { layer: 'all', status: 'all', kind: 'all', query: '' };

export type EntryFilters = {
  layer?: Layer;
  projects?: readonly string[];
  status?: Status;
  kind?: 'eip' | 'feature';
};

// A selected entry takes precedence over conflicting filters. Keep parameters
// that the destination ignores so a round trip can restore the original view.
export function retainMatchingFilters(params: URLSearchParams, entry: EntryFilters) {
  const fields = { layer: entry.layer, status: entry.status, type: entry.kind };
  for (const [key, value] of Object.entries(fields)) {
    const selected = params.get(key);
    if (value && selected && selected !== value) params.delete(key);
  }
  const project = params.get('project');
  if (entry.projects && project && !entry.projects.includes(project)) params.delete('project');
}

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

export function normalizeQuery(value: string) {
  return value
    .trim()
    .toLowerCase()
    .replace(/^hegota/, 'hegotá')
    .replace(/^#(?=\d)/, 'eip-')
    .replace(/^eip\s*[-#]?\s*(?=\d)/, 'eip-');
}

export function searchAliases(entry: EipEntry) {
  return [
    entry.strawmap?.item,
    entry.category,
    entry.placement,
    entry.era,
    entry.era === 'Pectra' ? 'Prague and Electra' : entry.era === 'Dencun' ? 'Cancun and Deneb'
      : entry.era === 'Fusaka' ? 'Osaka and Fulu' : undefined,
    entry.id,
    entry.legacyId,
    ...(entry.searchTerms ?? []),
    ...(entry.relatedEips ?? []).map((n) => `EIP-${n}`),
  ];
}

// Surface the matching alias or category only when the visible title and ID don't explain the hit.
export function matchContext(entry: EipEntry, query: string) {
  const visibleId = entry.number === null ? 'feature' : entry.id;
  if (!query || visibleId.includes(query) || entry.title.toLowerCase().includes(query)) return;
  return searchAliases(entry).find((value) =>
    value?.toLowerCase().includes(query),
  );
}

export function filterEntries(entries: EipEntry[], filters: Filters) {
  const query = normalizeQuery(filters.query);
  const { kind = 'all' } = filters;
  return entries.filter(
    (entry) =>
      (kind === 'all' || kind === (entry.number === null ? 'feature' : 'eip')) &&
      (filters.layer === 'all' || filters.layer === entry.layer) &&
      (filters.status === 'all' || filters.status === entry.status) &&
      (!query ||
        [entry.title, ...searchAliases(entry)].some((value) =>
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

export const layers = ['CL', 'EL', 'DL', 'cross'] as const;

export function readFilters(params: URLSearchParams, statuses: Status[]): Filters {
  const kind = params.get('type');
  return {
    query: params.get('q') ?? '',
    kind: kind === 'eip' || kind === 'feature' ? kind : 'all',
    layer: layers.find((layer) => layer === params.get('layer')) ?? 'all',
    status: statuses.find((status) => status === params.get('status')) ?? 'all',
  };
}

export function filterUrl(url: URL, filters: Filters) {
  const next = new URL(url);
  // A filter change starts at the first match, even after jumping to a later group.
  next.hash = '';
  if (filters.project !== undefined) {
    if (filters.project) next.searchParams.set('project', filters.project);
    else next.searchParams.delete('project');
  }
  const { query, kind = 'all', layer, status } = filters;
  for (const [key, value] of Object.entries({ q: query, type: kind, layer, status })) {
    if (key === 'q' ? value === '' : value === 'all') next.searchParams.delete(key);
    else next.searchParams.set(key, value);
  }
  return next;
}
