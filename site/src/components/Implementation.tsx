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
  // The pathname is available during static export. Only filters and fragments
  // need to be read from the browser after the document loads.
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
    if (!url.hash) return;
    const frame = requestAnimationFrame(() => {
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
    return () => cancelAnimationFrame(frame);
  }, [url]);

  return (
    <Context.Provider value={value}>
      <span className="sr-only" role="status" aria-live="polite">
        {viewName[view]} selected
      </span>
      {children}
    </Context.Provider>
  );
}

export function ViewLink({ href, ...props }: ComponentProps<'a'> & { href: string }) {
  const { link } = useImplementation();
  return <a href={link(href)} {...props} />;
}

export function ReportLink({ id, label, view = 'go' }: { id: string; label: string; view?: Implementation }) {
  const { url } = useImplementation();
  return (
    <p id={id} className="report-link">
      This report covers {viewName[view]}.{' '}
      <a className="underline" href={switchHref(url, view).split('#')[0] + '#' + id}>
        Open {label}
      </a>
    </p>
  );
}
