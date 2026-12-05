import type { ReactNode } from 'react';
import { cx } from './cx';

const TOKEN = /\[([^\]]+)\]\((https:\/\/[^)\s]+)\)|\*\*([^*]+)\*\*|\{\{([a-z]+)\|([^}]+)\}\}/g;

/** Renders the tracker's inline markup: [label](https://url), **bold** and {{id|glossary term}}. */
export default function Rich({ text }: { text: string }) {
  const out: ReactNode[] = [];
  let last = 0;
  for (const match of text.matchAll(TOKEN)) {
    const at = match.index ?? 0;
    if (at > last) out.push(text.slice(last, at));
    if (match[1]) out.push(<Ext key={at} href={match[2]}>{match[1]}</Ext>);
    else if (match[3]) out.push(<strong key={at}><Rich text={match[3]} /></strong>);
    // A span, not a button: a button is an atomic inline box, so a following full stop could wrap alone.
    else out.push(<span key={at} className={cx('term')} role="button" tabIndex={0} data-pq-term={match[4]} aria-expanded="false">{match[5]}</span>);
    last = at + match[0].length;
  }
  if (last < text.length) out.push(text.slice(last));
  return <>{out}</>;
}

/** External link that opens in a new tab. */
export function Ext({ href, className, children, label }: { href: string; className?: string; children: ReactNode; label?: string }) {
  return <a href={href} className={className} target="_blank" rel="noopener noreferrer" aria-label={label}>{children}</a>;
}

/** Headline text; [[...]] marks the phrase drawn in the gradient. */
export function Headline({ text }: { text: string }) {
  return <>{text.split(/\[\[|\]\]/).map((part, i) => (i % 2 ? <em key={i} className={cx('hl')}>{part}</em> : part))}</>;
}
