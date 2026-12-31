// Build-time registry for the implementation selector.
import { clientCatalogues } from '../data/clientCatalogues.ts';
import { EIPS } from '../data/eips.ts';
import { views, type Implementation } from '../data/projects.ts';
import { rattleEips } from '../data/rattleCatalogue.ts';
import type { EntryFilters } from './filterEntries';

export const trackers = {
  go: EIPS, rattle: rattleEips,
  blood: clientCatalogues.blood.entries, cpp: clientCatalogues.cpp.entries,
};

// Store each combination of filters once in the shared header. Aliases share
// the canonical entry's group and filters without shipping the search indexes.
function routes(view: Implementation) {
  const profiles = new Map<string, EntryFilters & { groups: Record<string, string[]> }>();
  for (const entry of trackers[view]) {
    const filters: EntryFilters = 'projects' in entry
      ? { layer: entry.layer, projects: entry.projects }
      : { layer: entry.layer, status: entry.status, kind: entry.number === null ? 'feature' : 'eip' };
    const key = JSON.stringify(filters);
    if (!profiles.has(key)) profiles.set(key, { ...filters, groups: {} });
    const group = 'group' in entry ? entry.group : entry.fork;
    const slugs = (profiles.get(key)!.groups[group] ??= []);
    slugs.push(entry.id);
    if (entry.legacyId) slugs.push(entry.legacyId);
  }
  return [...profiles.values()];
}

export type TrackerRoutes = Record<Implementation, ReturnType<typeof routes>>;
export const trackerRoutes = Object.fromEntries(views.map(view => [view, routes(view)])) as TrackerRoutes;
