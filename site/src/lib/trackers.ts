// Build-time registry. Only route IDs need to be in every HTML document.
import { bloodCatalogue } from '../data/bloodCatalogue.ts';
import { EIPS } from '../data/eips.ts';
import { views, type Implementation } from '../data/projects.ts';
import { rattleEips } from '../data/rattleCatalogue.ts';

export const trackers = { go: EIPS, rattle: rattleEips, blood: bloodCatalogue.entries };

// Group IDs differ across catalogues. Keep aliases with their canonical entry.
function routes(view: Implementation) {
  const groups: Record<string, string[]> = {};
  for (const entry of trackers[view]) {
    const group = 'group' in entry ? entry.group : entry.fork;
    const slugs = (groups[group] ??= []);
    slugs.push(entry.id);
    if (entry.legacyId) slugs.push(entry.legacyId);
  }
  return groups;
}

export type TrackerRoutes = Record<Implementation, ReturnType<typeof routes>>;
export const trackerRoutes = Object.fromEntries(views.map(view => [view, routes(view)])) as TrackerRoutes;
