'use client';

import { useEffect, useState } from 'react';
import { THEME_KEY } from '@/lib/theme';

/** Follows the system setting until the reader picks a theme; the choice is remembered. The PQAI
 *  tracker keeps its own theme switch, so both write <html> and the tracker root, and this one
 *  watches <html> to keep its label right when the other is used. */
export function ThemeButton() {
  const [next, setNext] = useState<'light' | 'dark' | null>(null);

  useEffect(() => {
    const system = window.matchMedia('(prefers-color-scheme: light)');
    const sync = () => {
      const current = document.documentElement.dataset.theme ?? (system.matches ? 'light' : 'dark');
      setNext(current === 'light' ? 'dark' : 'light');
    };
    sync();
    system.addEventListener('change', sync);
    const watch = new MutationObserver(sync);
    watch.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    return () => {
      system.removeEventListener('change', sync);
      watch.disconnect();
    };
  }, []);

  // Without script the button would do nothing, so it only appears once mounted.
  if (!next) return null;
  return (
    <button
      type="button"
      className="btn ghost theme"
      aria-label={`Switch to the ${next} theme`}
      onClick={() => {
        document.documentElement.dataset.theme = next;
        document.querySelectorAll<HTMLElement>('[data-pq-root]').forEach((root) => {
          root.dataset.theme = next;
        });
        try {
          localStorage.setItem(THEME_KEY, next);
        } catch {
          // Storage can be unavailable; the switch still works for this visit.
        }
      }}
    >
      <i aria-hidden="true" />
      {next === 'light' ? 'Light' : 'Dark'}
    </button>
  );
}
