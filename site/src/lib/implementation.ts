import { isClientView, views, type Implementation } from '../data/projects.ts';
import { normalizeQuery, retainMatchingFilters } from './filterEntries.ts';
import type { TrackerRoutes } from './trackers';

const base = 'https://eth2030.com';
export const home = (view: Implementation) => (view === 'go' ? '/' : `/${view}/`);
const paired = /^\/(?:roadmap|pq-roadmap|privacy|terms|eips(?:\/[^/]+)?)\/?$/;
const prefix = new RegExp(`^/(${views.filter(v => v !== 'go').join('|')})(?:/|$)`);

export function currentView(url: URL): Implementation {
  return (url.pathname.match(prefix)?.[1] as Implementation | undefined) ?? 'go';
}

export function unprefixed(path: string) {
  return path.replace(prefix, '/');
}

export function routePath(path: string, view: Implementation) {
  return home(view) + unprefixed(path).slice(1);
}

function relative(url: URL) {
  if (url.searchParams.has('impl')) url.searchParams.delete('impl');
  return url.pathname + url.search + url.hash;
}

// A fallback contains the local page the reader came from. Only restore it
// when switching back to that implementation, even on a shared URL.
function returnHref(current: URL, view: Implementation) {
  const from = current.searchParams.get('from');
  if (!from?.startsWith('/') || from.startsWith('//') || /[\\\t\r\n]/.test(from)) return home(view);
  const previous = new URL(from, current);
  const path = unprefixed(previous.pathname);
  if (previous.origin !== current.origin || previous.pathname.startsWith('//') || currentView(previous) !== view)
    return home(view);
  return path === '/' || paired.test(path) ? relative(previous) : home(view);
}

// Go and Rattle retain their legacy report links. The two-client views
// map shared sections by role and send unrelated reports to the overview.
function clientSection(path: string, hash: string, view: Implementation) {
  if (!hash || hash === '#footer' || hash === '#top') return hash;
  if (path === '/') {
    if (hash === '#getting-started') return hash;
    if (view === 'go') return;
    const client = hash.match(/^#((?:build-)?eth(?:-cl)?)-(blood|rattle|cpp)$/);
    if (client?.[1].startsWith('build-') && !isClientView(view)) return;
    if (client) return '#' + client[1] + '-' + view;
    if (['#projects', '#repositories', '#evidence'].includes(hash)) return hash;
    return;
  }
  if (path === '/roadmap/')
    return /^#(fork-(glamsterdam|hegota|i|j|k|l|longer)|upgrades-heading)$/.test(hash) ? hash : undefined;
  if (path === '/eips/') return hash === '#filters' || hash.startsWith('#fork-') ? hash : undefined;
  if (path.startsWith('/eips/')) {
    if (hash === '#overview') return hash;
    if (/^#(blood|rattle|cpp)-evidence$/.test(hash) && view !== 'go') return '#' + view + '-evidence';
    return;
  }
  return hash;
}

export function switchHref(current: URL, view: Implementation, available = true) {
  const active = currentView(current);
  const path = unprefixed(current.pathname);
  const url = new URL(current);
  if (active === view) return relative(url);
  if (path === '/' && current.hash === '#no-equivalent') return returnHref(current, view);
  if (isClientView(active) || isClientView(view)) {
    const hash = clientSection(path, current.hash, view);
    if (!available || hash === undefined)
      return home(view) + '?from=' + encodeURIComponent(relative(url)) + '#no-equivalent';
    if (path === '/') return home(view) + hash;
    url.hash = hash;
    if (path.startsWith('/eips/') && active !== 'go' && view !== 'go') {
      const project = url.searchParams.get('project');
      if (project === 'eth-' + active || project === 'eth-cl-' + active)
        url.searchParams.set('project', project.replace(active, view));
    }
  }
  if (!available || !paired.test(path)) return home(view);
  url.pathname = routePath(url.pathname, view);
  return relative(url);
}

export function trackerRoute(routes: TrackerRoutes[Implementation], slug: string) {
  if (!slug) return;
  for (const filters of routes) {
    const group = Object.keys(filters.groups).find(key => filters.groups[key].includes(slug));
    if (group) return { group, filters };
  }
}

export function trackerSwitch(current: URL, view: Implementation, routes: TrackerRoutes) {
  const active = currentView(current);
  const path = unprefixed(current.pathname);
  if (view === active) return switchHref(current, view);
  const slug = path.split('/')[2];
  const term = normalizeQuery(current.searchParams.get('q') ?? '');
  const id = slug || (/^\d+$/.test(term) ? 'eip-' + term : term);
  const target = trackerRoute(routes[view], id);
  const source = trackerRoute(routes[active], id);
  // Keep partial numeric searches, but explain a missing exact proposal.
  if (!slug && source && !target && (active === 'cpp' || view === 'cpp') && /^eip-\d+$/.test(id))
    return switchHref(current, view, false);
  if (slug && !target) {
    if (!isClientView(active) && !isClientView(view)) return home(view) + 'eips/';
    return switchHref(current, view, false);
  }

  const group = !slug && current.hash.startsWith('#fork-') ? current.hash.slice(6) : undefined;
  if (source && target && (!group || source.group === group)) {
    // Map the project name first, then check it against the destination's
    // evidence. The same EIP may belong to another client, layer or group.
    const url = new URL(switchHref(current, view), current);
    if (url.hash === '#no-equivalent') return relative(url);
    if (group) url.hash = 'fork-' + target.group;
    retainMatchingFilters(url.searchParams, target.filters);
    return relative(url);
  }
  if (group && (isClientView(active) || isClientView(view)) &&
      !routes[view].some(route => Object.hasOwn(route.groups, group)))
    return switchHref(current, view, false);
  return switchHref(current, view);
}

export function viewHref(href: string, current: URL, view = currentView(current)) {
  if ((!href.startsWith('/') && !href.startsWith('#')) || href.startsWith('//')) return href;
  if (href === '/') return home(view);
  const url = new URL(href, current);
  if (url.origin !== current.origin || !paired.test(unprefixed(url.pathname))) return href;
  url.pathname = routePath(url.pathname, view);
  if (url.pathname === current.pathname && url.hash && !href.split('#')[0].includes('?')) {
    url.search = current.search;
  } else if (
    unprefixed(current.pathname).startsWith('/eips/') &&
    unprefixed(url.pathname).startsWith('/eips/')
  ) {
    for (const key of ['q', 'layer', 'type', 'status', 'project']) {
      if (!url.searchParams.has(key)) {
        for (const value of current.searchParams.getAll(key)) url.searchParams.append(key, value);
      }
    }
  }
  return relative(url);
}

export function siteUrl(path: string) {
  return new URL(path, base);
}

// GitHub Pages cannot route by query. Replace an old shared URL before the
// document paints, without loading React or adding a Back-button loop.
export function legacyRedirectScript(enabled: boolean, detailIds: string[]) {
  if (!enabled) return '';
  return `(function(){
    var url=new URL(location.href),values=url.searchParams.getAll('impl');
    if(values.length!==1||!${paired}.test(url.pathname))return;
    if(values[0]==='rattle'){
      var id=url.pathname.split('/')[2];
      if(url.pathname.startsWith('/eips/')&&id&&!${JSON.stringify(detailIds)}.includes(id)){
        url.pathname='/rattle/eips/';
        url.hash='';
      }else url.pathname='/rattle'+url.pathname;
    }
    else if(values[0]!=='go')return;
    url.searchParams.delete('impl');
    location.replace(url.href);
  })()`;
}
