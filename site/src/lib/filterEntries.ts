import type { EipEntry, Layer, Status } from '../data/eips';

export type Filters = { layer: Layer | 'all'; status: Status | 'all'; query: string };

export const allEntries: Filters = { layer: 'all', status: 'all', query: '' };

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
