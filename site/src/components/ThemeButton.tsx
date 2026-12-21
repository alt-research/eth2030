'use client';

import { THEME_KEY } from '@/lib/theme';

/** Match PQ Tracker's dark default and honor the reader's stored choice before paint. */
export function ThemeButton({ disabled }: { disabled: boolean }) {
  return (
    <button
      type="button"
      className="btn theme"
      disabled={disabled}
      onClick={() => {
        const root = document.documentElement;
        const next = root.dataset.theme === 'light' ? 'dark' : 'light';
        root.dataset.theme = next;
        try {
          localStorage.setItem(THEME_KEY, next);
        } catch {
          // Private browsing may prevent storage. The current page still switches.
        }
      }}
    >
      <i aria-hidden="true" />
      <span className="to-light">
        <span className="sr-only">Switch to </span>Light
      </span>
      <span className="to-dark">
        <span className="sr-only">Switch to </span>Dark
      </span>
    </button>
  );
}
