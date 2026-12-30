'use client';

import { useImplementation, ViewLink as Link } from './Implementation';
import { searchResults, type SearchItem } from '@/lib/search';
import { views, viewLabel } from '@/data/projects';
import { home, switchHref, unprefixed } from '@/lib/implementation';
import LinkArrow from '@/components/ui/LinkArrow';
import { useEffect, useMemo, useRef, useState } from 'react';
import { SITE_MENU, resources } from '@/lib/constants';
import { ThemeButton } from './ThemeButton';

export function SiteHeader({ items }: { items: SearchItem[] }) {
  const { url, view } = useImplementation();
  const path = url.pathname;
  const [ready, setReady] = useState(false);
  const [menu, setMenu] = useState(false);
  const [search, setSearch] = useState(false);
  const [q, setQ] = useState('');
  const [pick, setPick] = useState(0);
  const dialog = useRef<HTMLDialogElement>(null);
  const menuButton = useRef<HTMLButtonElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const opener = useRef<HTMLElement | null>(null);

  // Close both panels on navigation.
  useEffect(() => {
    setMenu(false);
    setSearch(false);
  }, [url]);

  useEffect(() => {
    if (!menu) return;
    const panel = document.getElementById('site-menu');
    panel?.querySelector('a')?.focus();
    function dismiss(event: Event) {
      const target = event.target as Node;
      if (!panel?.contains(target) && !menuButton.current?.contains(target)) setMenu(false);
    }
    document.addEventListener('pointerdown', dismiss);
    document.addEventListener('focusin', dismiss);
    return () => {
      document.removeEventListener('pointerdown', dismiss);
      document.removeEventListener('focusin', dismiss);
    };
  }, [menu]);

  // Cmd/Ctrl-K or "/" opens search; Escape closes whatever is open.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const typing = (e.target as HTMLElement | null)?.closest('input, textarea, select');
      if ((e.key === 'k' && (e.metaKey || e.ctrlKey)) || (e.key === '/' && !typing)) {
        e.preventDefault();
        if (dialog.current?.open) return;
        opener.current =
          menuButton.current?.getAttribute('aria-expanded') === 'true'
            ? menuButton.current
            : (document.activeElement as HTMLElement | null);
        setMenu(false);
        setSearch(true);
      } else if (e.key === 'Escape') {
        setSearch(false);
        if (menuButton.current?.getAttribute('aria-expanded') === 'true') menuButton.current.focus();
        setMenu(false);
      }
    };
    document.addEventListener('keydown', onKey);
    setReady(true);
    return () => document.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    if (search) {
      setQ('');
      setPick(0);
      const panel = dialog.current;
      panel?.showModal();
      input.current?.focus();
      const overflow = document.body.style.overflow;
      document.body.style.overflow = 'hidden';
      return () => {
        panel?.close();
        document.body.style.overflow = overflow;
        opener.current?.focus();
      };
    }
  }, [search]);

  const results = useMemo(() => searchResults(items, q, url), [items, q, url]);

  useEffect(() => {
    if (search)
      document.getElementById('sr-' + pick)?.scrollIntoView({ block: 'nearest', behavior: 'instant' });
  }, [pick, q, search]);

  // GitHub Pages serves the same static 404 at any depth. Unknown URLs must
  // match the exported header, even when they start with a valid section.
  const key = unprefixed(path).split('/').filter(Boolean).join('/');
  const matching = key.startsWith('eips/')
    ? items.filter(
        (item) => item.kind === 'EIP' && (item.href === `/${key}/` || item.legacyHref === `/${key}/`),
      )
    : [];
  const entry = matching.some((item) => item.view === view);
  const shared = entry || ['eips', 'roadmap', 'pq-roadmap', 'privacy', 'terms'].includes(key);
  const missing = !shared && key !== '';
  function destination(choice: typeof view) {
    const unmatched = entry && !matching.some((item) => item.view === choice);
    if (unmatched && view !== 'blood' && choice !== 'blood') return home(choice) + 'eips/';
    const missingGroup = (choice === 'blood' || view === 'blood') && key === 'eips' && url.hash.startsWith('#fork-') &&
      !items.some((item) => item.view === choice && item.fork === url.hash.slice(6));
    return switchHref(url, choice, (shared || !key) && !unmatched && !missingGroup);
  }
  return (
    <>
      <header className="bar site-bar">
        <div className="bar-in wrap">
          <Link className="mark" href="/">
            <i aria-hidden="true" />
            ETH2030
          </Link>
          <nav className="implementation" aria-label="Implementation" aria-describedby="view-help">
            <span id="view-help" className="sr-only">
              Changes the website view only. Your node, wallet and network stay the same.
            </span>
            {views.map((choice) => (
              <a
                key={choice}
                aria-current={choice === view ? 'true' : undefined}
                href={destination(choice)}
              >
                {viewLabel[choice]}
              </a>
            ))}
          </nav>
          <nav
            id="site-menu"
            className="menu"
            data-open={menu}
            onClick={() => setMenu(false)}
            aria-label="Site"
          >
            <div className="menu-in">
              <Link href="/" aria-current={path === home(view) ? 'page' : undefined}>
                Home
              </Link>
              {SITE_MENU.map((m) => (
                <Link
                  key={m.href}
                  href={m.href}
                  aria-current={`/${key}/` === m.href || (entry && m.href === '/eips/') ? 'page' : undefined}
                >
                  {m.label}
                </Link>
              ))}
              {resources(view)
                .slice(0, 2)
                .map(({ label, href }) => (
                  <a
                    key={label}
                    href={href}
                    {...(view !== 'go' ? {} : { target: '_blank', rel: 'noopener noreferrer' })}
                  >
                    {label}&nbsp;
                    <LinkArrow direction={view !== 'go' ? 'right' : 'up-right'} />
                  </a>
                ))}
            </div>
          </nav>
          <button
            type="button"
            className="btn search-btn"
            disabled={!ready}
            onClick={(e) => {
              setMenu(false);
              opener.current = e.currentTarget;
              setSearch(true);
            }}
            aria-label="Search ⌘K"
            aria-keyshortcuts="Meta+k Control+k /"
          >
            <svg
              width="15"
              height="15"
              viewBox="0 0 20 20"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.7"
              aria-hidden="true"
            >
              <circle cx="8" cy="8" r="6" />
              <path d="m13 13 5 5" />
            </svg>
            <span>Search</span> <kbd>⌘K</kbd>
          </button>
          <ThemeButton disabled={!ready} />
          <button
            type="button"
            ref={menuButton}
            className="btn menu-btn"
            disabled={!ready}
            aria-expanded={menu}
            aria-controls="site-menu"
            onClick={() => setMenu((v) => !v)}
          >
            Menu
          </button>
        </div>
        {missing && (
          <p className="wrap view-fallback">
            This page has no matching view. Choose an implementation to open its overview.
          </p>
        )}
      </header>
      {!key && (
        <aside id="no-equivalent" className="wrap view-fallback" role="status">
          {viewLabel[view]} has no matching page or section. You’re on its overview.
          Choose the previous implementation to return.
        </aside>
      )}
      {search && (
        <dialog
          ref={dialog}
          className="search"
          aria-label="Search"
          onCancel={() => setSearch(false)}
          onClick={(event) => {
            if (event.target === event.currentTarget) setSearch(false);
          }}
        >
          <div className="search-panel">
            <div className="search-line">
              <input
                ref={input}
                className="field"
                type="search"
                value={q}
                placeholder="Search projects, EIPs and pages"
                role="combobox"
                aria-expanded="true"
                aria-label="Search"
                aria-controls="search-results"
                aria-activedescendant={results[pick] ? `sr-${pick}` : undefined}
                onChange={(e) => {
                  setQ(e.target.value);
                  setPick(0);
                }}
                onKeyDown={(e) => {
                  if (e.key === 'ArrowDown') {
                    e.preventDefault();
                    setPick((p) => Math.max(0, Math.min(p + 1, results.length - 1)));
                  } else if (e.key === 'ArrowUp') {
                    e.preventDefault();
                    setPick((p) => Math.max(p - 1, 0));
                  } else if (e.key === 'Enter' && results[pick]) {
                    e.preventDefault();
                    setSearch(false);
                    if (e.metaKey || e.ctrlKey) window.open(results[pick].href, '_blank', 'noopener');
                    else location.assign(results[pick].href);
                  }
                }}
              />
              <button
                type="button"
                className="btn"
                onClick={() => setSearch(false)}
                aria-label="Close search"
              >
                ×
              </button>
            </div>
            <ul id="search-results" className="results" role="listbox" aria-label="Results">
              {results.length === 0 && <li className="none">Nothing found.</li>}
              {results.map((r, n) => (
                <li key={r.href} role="presentation">
                  <a
                    href={r.href}
                    tabIndex={-1}
                    id={`sr-${n}`}
                    role="option"
                    aria-selected={n === pick}
                    onMouseMove={() => setPick(n)}
                    onClick={() => setSearch(false)}
                  >
                    <span className="lk">{r.kind}</span>
                    <span className="res-t">
                      <b>{r.title}</b>
                      <small>
                        {r.layer && <span className="layer-label">{r.layer}</span>}
                        {r.group && <span>{r.group}</span>}
                        <span>{r.sub}</span>
                        {r.opens && <strong>Opens {r.opens}</strong>}
                      </small>
                    </span>
                  </a>
                </li>
              ))}
            </ul>
            <p className="search-key">Arrow keys to move, Enter to open, Esc to close.</p>
          </div>
        </dialog>
      )}
    </>
  );
}
