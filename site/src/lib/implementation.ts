import type { Implementation } from '../data/projects';

const base = 'https://eth2030.com';
const relative = (url: URL) => url.pathname + url.search + url.hash;
export const home = (view: Implementation) => (view === 'rattle' ? '/rattle/' : '/');
const shared = /^\/(?:roadmap|pq-roadmap|privacy|terms|eips(?:\/[^/]+)?)\/?$/;

export function currentView(url: URL): Implementation {
  if (/^\/rattle\/?$/.test(url.pathname)) return 'rattle';
  const values = url.searchParams.getAll('impl');
  return shared.test(url.pathname) && values.length === 1 && values[0] === 'rattle' ? 'rattle' : 'go';
}

// Mirror the shared-page condition before React loads. Browsers without JS keep
// the labelled static Go report and a direct route to the Rattle directory.
export const VIEW_INIT = `<script>(function(){var p=new URL(location.href),v=p.searchParams.getAll('impl');if(${shared}.test(p.pathname)&&v.length===1&&v[0]==='rattle')document.documentElement.dataset.resolving='rattle'})()</script>`;

function select(url: URL, view: Implementation) {
  if (view === 'rattle') url.searchParams.set('impl', view);
  else url.searchParams.delete('impl');
  return relative(url);
}

export function switchHref(current: URL, view: Implementation, available = true) {
  return available && shared.test(current.pathname) ? select(new URL(current), view) : home(view);
}

export function viewHref(href: string, current: URL, view = currentView(current)) {
  if ((!href.startsWith('/') && !href.startsWith('#')) || href.startsWith('//')) return href;
  if (href === '/') return home(view);
  const url = new URL(href, current);
  if (url.origin !== current.origin || !shared.test(url.pathname)) return href;
  if (url.pathname === current.pathname && url.hash && !href.split('#')[0].includes('?')) {
    url.search = current.search;
  } else if (current.pathname.startsWith('/eips/') && url.pathname.startsWith('/eips/')) {
    for (const key of ['q', 'layer', 'type', 'status']) {
      if (!url.searchParams.has(key)) {
        for (const value of current.searchParams.getAll(key)) url.searchParams.append(key, value);
      }
    }
  }
  return select(url, view);
}

export function siteUrl(path: string) {
  return new URL(path, base);
}
