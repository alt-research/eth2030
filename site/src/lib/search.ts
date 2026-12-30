import type { Layer, Status } from '../data/eips';
import { goProject, clientProjects, viewName, type Implementation } from '../data/projects.ts';
import { normalizeQuery } from './filterEntries.ts';
import { currentView, viewHref } from './implementation.ts';

export interface SearchItem {
  kind: 'Page' | 'EIP' | 'Project';
  title: string;
  sub: string;
  layer?: Layer;
  group?: string;
  projects?: readonly string[];
  status?: Status;
  href: string;
  view?: Implementation;
  keys?: string;
  aliases?: readonly string[];
  summaries?: Partial<Record<Implementation, string>>;
}

export const destinations: SearchItem[] = [
  {
    kind: 'Page',
    title: goProject.name,
    view: 'go',
    sub: 'Ethereum execution client in Go',
    aliases: goProject.aliases,
    href: '/',
  },
  {
    kind: 'Page',
    title: viewName.rattle,
    view: 'rattle',
    sub: 'Two clients and two virtual machines',
    aliases: ['Rattle', 'home'],
    href: '/rattle/',
  },
  {
    kind: 'Page',
    title: viewName.blood,
    view: 'blood',
    sub: 'Execution and consensus clients written in Blood',
    aliases: ['Blood', 'home'],
    href: '/blood/',
  },
  ...clientProjects.map(
    (p): SearchItem => ({
      kind: 'Project',
      title: p.repoName,
      view: p.view,
      sub: p.name,
      aliases: [...p.aliases, p.name],
      keys: p.summary,
      href: p.href,
    }),
  ),
];

// A global search can select an EIP outside the filtered list. Keep compatible
// filters so the link back to the tracker can still reveal the chosen entry.
function resultHref(item: SearchItem, url: URL, view: Implementation) {
  const href = viewHref(item.href, url, view);
  if (item.kind !== 'EIP' || !href.includes('?')) return href;
  const target = new URL(href, url);
  const params = target.searchParams;
  const query = normalizeQuery(params.get('q') ?? '');
  if (query && ![item.title, item.keys].some(s => s?.toLowerCase().includes(query))) params.delete('q');
  if (item.layer && params.get('layer') !== item.layer) params.delete('layer');
  if (item.projects && !item.projects.includes(params.get('project') ?? '')) params.delete('project');
  if (item.status) {
    if (params.get('status') !== item.status) params.delete('status');
    const kind = item.href.startsWith('/eips/eip-') ? 'eip' : 'feature';
    if (params.get('type') !== kind) params.delete('type');
  }
  return target.pathname + target.search + target.hash;
}

export function searchResults(items: SearchItem[], query: string, url: URL) {
  const active = currentView(url);
  const term = normalizeQuery(query);
  const results = [];
  for (const item of items) {
    if (item.kind === 'EIP' && (!term || (item.view && item.view !== active))) continue;
    const view = item.view ?? active;
    const sub = item.summaries?.[view] ?? item.sub;
    const title = item.title.toLowerCase();
    const aliases = item.aliases?.map((s) => s.toLowerCase()) ?? [];
    const body = [item.layer, item.group, sub, item.keys, ...aliases].filter(Boolean).join(' ').toLowerCase();
    let rank = 0;
    if (term) {
      if (
        title === term ||
        aliases.includes(term) ||
        title.startsWith(term + ':') ||
        (item.kind === 'EIP' && /^\d+$/.test(term) && title.startsWith('eip-' + term + ':'))
      )
        rank = 0;
      else if (title.startsWith(term) || aliases.some((a) => a.startsWith(term))) rank = 1;
      else if (term === 'el' || term === 'cl') {
        if (item.layer?.toLowerCase() !== term) continue;
        rank = 3;
      } else if (title.includes(term)) rank = 2;
      else if (body.includes(term)) rank = 3;
      else continue;
    }
    const cross = view !== active;
    results.push({
      ...item,
      sub,
      href: resultHref(item, url, view),
      opens: cross ? viewName[view] : undefined,
      score: rank * 2 + Number(cross),
    });
  }
  return results.sort((a, b) => a.score - b.score).slice(0, term ? 20 : 14);
}
