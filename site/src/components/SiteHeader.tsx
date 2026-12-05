'use client';

import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useEffect, useMemo, useRef, useState } from 'react';
import { ThemeButton } from './ThemeButton';

export interface SearchItem {
  kind: 'Page' | 'EIP' | 'Chain';
  title: string;
  sub: string;
  href: string;
  /** Extra words that should find this item (numbers, aliases). */
  keys?: string;
}

export const MENU = [
  { href: '/roadmap/', label: 'Roadmap' },
  { href: '/eips/', label: 'EIPs' },
  { href: '/pq-roadmap/', label: 'PQ notes' },
  { href: '/pqai/', label: 'PQAI tracker' },
] as const;

/** Page name for the crumb next to the logo, from the path and the names of EIPs and chains. */
function crumb(path: string, names: Record<string, string>): { label: string; href?: string }[] {
  const parts = path.split('/').filter(Boolean);
  if (!parts.length) return [];
  const section = MENU.find((m) => m.href === `/${parts[0]}/`);
  const first = { label: section?.label ?? names[parts[0]] ?? parts[0], href: `/${parts[0]}/` };
  if (parts.length === 1) return [{ label: first.label }];
  const key = parts.join('/');
  return [first, { label: names[key] ?? parts[parts.length - 1] }];
}

export function SiteHeader({
  items,
  names,
  github,
  docs,
}: {
  items: SearchItem[];
  names: Record<string, string>;
  github: string;
  docs: string;
}) {
  const path = usePathname() ?? '/';
  const router = useRouter();
  const [menu, setMenu] = useState(false);
  const [search, setSearch] = useState(false);
  const [q, setQ] = useState('');
  const [pick, setPick] = useState(0);
  const input = useRef<HTMLInputElement>(null);
  const opener = useRef<HTMLElement | null>(null);

  // Close both panels on navigation.
  useEffect(() => {
    setMenu(false);
    setSearch(false);
  }, [path]);

  // Cmd/Ctrl-K or "/" opens search; Escape closes whatever is open.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const typing = (e.target as HTMLElement | null)?.closest('input, textarea, select');
      if ((e.key === 'k' && (e.metaKey || e.ctrlKey)) || (e.key === '/' && !typing)) {
        e.preventDefault();
        opener.current = document.activeElement as HTMLElement | null;
        setSearch(true);
      } else if (e.key === 'Escape') {
        setSearch(false);
        setMenu(false);
      }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    if (search) {
      setQ('');
      setPick(0);
      input.current?.focus();
      const overflow = document.body.style.overflow;
      document.body.style.overflow = 'hidden';
      return () => {
        document.body.style.overflow = overflow;
        opener.current?.focus();
      };
    }
  }, [search]);

  const results = useMemo(() => {
    const term = q.trim().toLowerCase();
    if (!term) return items.filter((i) => i.kind === 'Page').slice(0, 14);
    const scored = items
      .map((i) => {
        const title = i.title.toLowerCase();
        const hay = `${title} ${i.sub} ${i.keys ?? ''}`.toLowerCase();
        const score = title.startsWith(term) ? 0 : title.includes(term) ? 1 : hay.includes(term) ? 2 : 9;
        return { i, score };
      })
      .filter((x) => x.score < 9)
      .sort((a, b) => a.score - b.score);
    return scored.slice(0, 20).map((x) => x.i);
  }, [q, items]);

  const go = (href: string) => {
    setSearch(false);
    router.push(href);
  };

  const trail = crumb(path, names);

  return (
    <>
      <header className="bar site-bar">
        <div className="bar-in">
          <Link className="mark" href="/">
            <i aria-hidden="true" />
            ETH2030
          </Link>
          <span className="crumb" aria-label="You are here">
            {trail.map((t) => (
              <span key={t.label}>{t.href ? <Link href={t.href}>{t.label}</Link> : t.label}</span>
            ))}
          </span>
          <button
            type="button"
            className="btn ghost search-btn"
            onClick={(e) => {
              opener.current = e.currentTarget;
              setSearch(true);
            }}
            aria-label="Search (Ctrl K)"
          >
            Search <kbd>⌘K</kbd>
          </button>
          <ThemeButton />
          <button
            type="button"
            className="btn ghost"
            aria-expanded={menu}
            aria-controls="site-menu"
            onClick={() => setMenu((v) => !v)}
          >
            Menu
          </button>
        </div>
        <nav id="site-menu" className="menu" hidden={!menu} aria-label="Site">
          <div className="menu-in">
            <Link href="/" aria-current={path === '/' ? 'page' : undefined}>
              Home
            </Link>
            {MENU.map((m) => (
              <Link key={m.href} href={m.href} aria-current={path.startsWith(m.href) ? 'page' : undefined}>
                {m.label}
              </Link>
            ))}
            <a href={github} target="_blank" rel="noopener noreferrer">
              GitHub ↗
            </a>
            <a href={docs} target="_blank" rel="noopener noreferrer">
              Docs ↗
            </a>
          </div>
        </nav>
      </header>

      {search && (
        <div className="dlg search" onClick={() => setSearch(false)}>
          <div
            className="search-panel"
            role="dialog"
            aria-modal="true"
            aria-label="Search"
            onClick={(e) => e.stopPropagation()}
          >
            <input
              ref={input}
              className="field"
              type="search"
              value={q}
              placeholder="Search pages, EIPs and chains"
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
                  setPick((p) => Math.min(p + 1, results.length - 1));
                } else if (e.key === 'ArrowUp') {
                  e.preventDefault();
                  setPick((p) => Math.max(p - 1, 0));
                } else if (e.key === 'Enter' && results[pick]) {
                  e.preventDefault();
                  go(results[pick].href);
                }
              }}
            />
            <ul id="search-results" className="results" role="listbox" aria-label="Results">
              {results.length === 0 && <li className="none">Nothing found.</li>}
              {results.map((r, n) => (
                <li
                  key={`${r.kind}-${r.href}-${n}`}
                  id={`sr-${n}`}
                  role="option"
                  aria-selected={n === pick}
                  onMouseEnter={() => setPick(n)}
                  onClick={() => go(r.href)}
                >
                  <span className="lk">{r.kind}</span>
                  <span className="res-t">
                    <b>{r.title}</b>
                    <small>{r.sub}</small>
                  </span>
                </li>
              ))}
            </ul>
            <p className="search-key">Arrow keys to move, Enter to open, Esc to close.</p>
          </div>
        </div>
      )}
    </>
  );
}
