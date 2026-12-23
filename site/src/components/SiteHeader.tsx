'use client';

import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import { usePathname, useRouter } from 'next/navigation';
import { useEffect, useMemo, useRef, useState } from 'react';
import { SITE_MENU } from '@/lib/constants';
import { normalizeQuery } from '@/lib/filterEntries';
import type { Layer } from '@/data/eips';
import { ThemeButton } from './ThemeButton';

export interface SearchItem {
  kind: 'Page' | 'EIP';
  title: string;
  sub: string;
  layer?: Layer;
  group?: string;
  legacyHref?: string;
  href: string;
  /** Extra words that should find this item (numbers, aliases). */
  keys?: string;
}

export function SiteHeader({
  items,
  github,
  docs,
}: {
  items: SearchItem[];
  github: string;
  docs: string;
}) {
  const path = usePathname() ?? '/';
  const router = useRouter();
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
  }, [path]);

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

  const results = useMemo(() => {
    const term = normalizeQuery(q);
    if (!term) return items.filter((i) => i.kind === 'Page').slice(0, 14);
    const scored = items
      .map((i) => {
        const title = i.title.toLowerCase();
        const hay = [title, i.layer, i.group, i.sub, i.keys].filter(Boolean).join(' ').toLowerCase();
        const score = title.startsWith(term) ? 0 : title.includes(term) ? 1 : hay.includes(term) ? 2 : 9;
        return { i, score };
      })
      .filter((x) => x.score < 9)
      .sort((a, b) => a.score - b.score);
    return scored.slice(0, 20).map((x) => x.i);
  }, [q, items]);

  useEffect(() => {
    if (search)
      document.getElementById('sr-' + pick)?.scrollIntoView({ block: 'nearest', behavior: 'instant' });
  }, [pick, q, search]);

  const go = (href: string) => {
    setSearch(false);
    // Native fragment navigation also reveals targets inside closed details.
    if (href.startsWith(`${location.pathname}#`)) {
      location.assign(href);
      return;
    }
    router.push(href);
  };

  // GitHub Pages serves the same static 404 at any depth. Unknown URLs must
  // match the exported header, even when they start with a valid section.
  const key = path.split('/').filter(Boolean).join('/');
  const entry = key.startsWith('eips/') && items.some((item) =>
    item.kind === 'EIP' && (item.href === `/${key}/` || item.legacyHref === `/${key}/`),
  );

  return (
    <>
      <header className="bar site-bar">
        <div className="bar-in wrap">
          <Link className="mark" href="/">
            <i aria-hidden="true" />
            ETH2030
          </Link>
          <nav
            id="site-menu"
            className="menu"
            data-open={menu}
            onClick={() => setMenu(false)}
            aria-label="Site"
          >
            <div className="menu-in">
              <Link href="/" aria-current={path === '/' ? 'page' : undefined}>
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
              <a href={github} target="_blank" rel="noopener noreferrer">
                GitHub&nbsp;<LinkArrow />
              </a>
              <a href={docs} target="_blank" rel="noopener noreferrer">
                Docs&nbsp;<LinkArrow />
              </a>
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
      </header>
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
                placeholder="Search pages and EIPs"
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
                    go(results[pick].href);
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
                <li
                  key={`${r.kind}-${r.href}-${n}`}
                  id={`sr-${n}`}
                  role="option"
                  aria-selected={n === pick}
                  onMouseMove={() => setPick(n)}
                  onClick={() => go(r.href)}
                >
                  <span className="lk">{r.kind}</span>
                  <span className="res-t">
                    <b>{r.title}</b>
                    <small>
                      {r.layer && <span className="layer-label">{r.layer}</span>}
                      {r.group && <span>{r.group}</span>}
                      <span>{r.sub}</span>
                    </small>
                  </span>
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
