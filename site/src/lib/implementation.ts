import type { Implementation } from '../data/projects';

const base = 'https://eth2030.com';
export const home = (view: Implementation) => (view === 'rattle' ? '/rattle/' : '/');
const paired = /^\/(?:roadmap|pq-roadmap|privacy|terms|eips(?:\/[^/]+)?)\/?$/;
const prefix = /^\/rattle(?:\/|$)/;

export function currentView(url: URL): Implementation {
  return prefix.test(url.pathname) ? 'rattle' : 'go';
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

export function switchHref(current: URL, view: Implementation, available = true) {
  if (!available || !paired.test(unprefixed(current.pathname))) return home(view);
  const url = new URL(current);
  url.pathname = routePath(url.pathname, view);
  return relative(url);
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
