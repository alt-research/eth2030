'use client';

import { usePathname } from 'next/navigation';
import {
  createContext,
  useContext,
  useLayoutEffect,
  useMemo,
  useSyncExternalStore,
  type ComponentProps,
  type ReactNode,
} from 'react';
import { currentView, siteUrl, switchHref, viewHref } from '@/lib/implementation';
import { viewName, type Implementation } from '@/data/projects';

const changes = ['pageshow', 'popstate', 'hashchange', 'eth2030:url'];
function subscribe(update: () => void) {
  changes.forEach((name) => window.addEventListener(name, update));
  return () => changes.forEach((name) => window.removeEventListener(name, update));
}
const snapshot = () => location.pathname + location.search + location.hash;
export const urlChanged = () => window.dispatchEvent(new Event('eth2030:url'));

function model(path: string) {
  const url = siteUrl(path);
  const view = currentView(url);
  return { url, view, rattle: view === 'rattle', link: (href: string) => viewHref(href, url, view) };
}
const Context = createContext(model('/'));
export const useImplementation = () => useContext(Context);

export function ImplementationProvider({ children }: { children: ReactNode }) {
  const path = usePathname();
  const locationKey = useSyncExternalStore(subscribe, snapshot, () => path);
  const value = useMemo(() => model(locationKey), [locationKey]);
  const { url, view } = value;

  useLayoutEffect(() => {
    const bar = document.querySelector<HTMLElement>('.site-bar');
    if (!bar) return;
    function measure() {
      if (!bar) return;
      const height = getComputedStyle(bar).position === 'sticky' ? bar.offsetHeight : 0;
      document.documentElement.style.setProperty('--header-height', height + 'px');
    }
    const observer = new ResizeObserver(measure);
    measure();
    observer.observe(bar);
    window.addEventListener('resize', measure);
    return () => {
      observer.disconnect();
      window.removeEventListener('resize', measure);
    };
  }, []);

  useLayoutEffect(() => {
    if (snapshot() !== locationKey) return;
    const root = document.documentElement;
    root.dataset.implementation = view;
    delete root.dataset.resolving;
    // Next may adopt the static head after the page hydrates or on history restoration.
    const syncTitle = () => {
      const active = document.title.replace(
        / — ETH2030 (?:Go and ETH2030 Rattle|Go|Rattle)$/,
        ' — ' + viewName[view],
      );
      if (active !== document.title) document.title = active;
    };
    syncTitle();
    const observer = new MutationObserver(syncTitle);
    observer.observe(document.head, { childList: true, subtree: true, characterData: true });
    const frame = requestAnimationFrame(() => {
      if (!url.hash) return;
      const target = document.getElementById(url.hash.slice(1));
      if (!target) return;
      const ancestors: HTMLDetailsElement[] = [];
      for (let el = target.closest('details'); el; el = el.parentElement?.closest('details') ?? null) {
        ancestors.unshift(el);
      }
      ancestors.forEach((el) => {
        el.open = true;
      });
      target.scrollIntoView({ behavior: 'instant' });
    });
    return () => {
      observer.disconnect();
      cancelAnimationFrame(frame);
    };
  }, [locationKey, url, view]);

  return (
    <Context.Provider value={value}>
      <div className="view-loading wrap">
        <h2 className="display">ETH2030</h2>
        <a className="underline" href="/rattle/">
          Open ETH2030 Rattle
        </a>
      </div>
      <span className="sr-only" role="status" aria-live="polite">
        {viewName[view]} selected
      </span>
      {children}
    </Context.Provider>
  );
}

export function ByView({ children, rattle = null }: { children?: ReactNode; rattle?: ReactNode }) {
  return useImplementation().rattle ? rattle : children;
}

export function ViewLink({
  href,
  rattleTitle,
  ...props
}: ComponentProps<'a'> & { href: string; rattleTitle?: string }) {
  const { link, rattle } = useImplementation();
  return <a href={link(href)} {...props} title={rattle ? (rattleTitle ?? props.title) : props.title} />;
}

export function SharedFallback() {
  return (
    <noscript>
      <p className="wrap">
        Static reports show ETH2030 Go. Enable JavaScript to switch reports or{' '}
        <a className="underline" href="/rattle/">
          open ETH2030 Rattle
        </a>
        .
      </p>
    </noscript>
  );
}

export function ReportLink({ id, label, view = 'go' }: { id: string; label: string; view?: Implementation }) {
  const { url } = useImplementation();
  if (url.hash !== '#' + id) return null;
  return (
    <p id={id} className="report-link">
      This report covers {viewName[view]}.{' '}
      <a className="underline" href={switchHref(url, view)}>
        Open {label}
      </a>
    </p>
  );
}
