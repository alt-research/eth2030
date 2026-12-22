import type { ReactNode } from 'react';
import styles from './overview.module.css';

export const cyan = 'var(--result)';
export const violet = 'var(--lilac)';
export const gold = 'var(--accent)';

export function Drawing({ children, label }: { children: ReactNode; label: string }) {
  return (
    <div className={styles.drawing}>
      <svg viewBox="0 0 520 184" role="img" aria-label={label}>
        <Heads />
        {children}
      </svg>
    </div>
  );
}

export function Route({ d, tone = cyan }: { d: string; tone?: string }) {
  return (
    <g fill="none" stroke={tone} strokeWidth="2">
      <path d={d} markerEnd="url(#forward)" />
      <path className={styles.trace} d={d} />
    </g>
  );
}

function Heads() {
  return (
    <defs>
      <marker
        id="forward"
        markerWidth="7"
        markerHeight="10"
        refX="6"
        refY="5"
        orient="auto"
        markerUnits="userSpaceOnUse"
      >
        <path d="M0 0 7 5 0 10Z" fill="var(--fg)" />
      </marker>
    </defs>
  );
}
