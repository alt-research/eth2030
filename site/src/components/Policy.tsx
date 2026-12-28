import { ViewLink as Link } from '@/components/Implementation';
import type { ReactNode } from 'react';
import LinkArrow from './ui/LinkArrow';

type PolicyProps = {
  title: string;
  updated: string;
  notice?: ReactNode;
  sections: { id: string; title: string; body: ReactNode }[];
  related: { href: string; title: string };
};

export default function Policy({ title, updated, notice, sections, related }: PolicyProps) {
  const contents = (
    <nav aria-label={`${title} contents`}>
      {sections.map((section, index) => (
        <a key={section.id} href={`#${section.id}`}>
          <span>{String(index + 1).padStart(2, '0')}</span>
          {section.title}
        </a>
      ))}
    </nav>
  );
  return (
    <main className="wrap policy">
      <div className="policy-index">
        <header className="mast stripes">
          <Link href="/" className="mono">
            <LinkArrow direction="left" /> Back to ETH2030
          </Link>
          <h1>{title}</h1>
        </header>
        <p>Last updated: {updated}</p>
        {contents}
        <details className="disclosure">
          <summary>Contents</summary>
          {contents}
        </details>
      </div>
      <article className="copy">
        {notice}
        {sections.map((section, index) => (
          <section id={section.id} key={section.id}>
            <h2>
              <span>{index + 1}.</span> {section.title}
            </h2>
            {section.body}
          </section>
        ))}
        <nav className="policy-links" aria-label="Related pages">
          <Link href="/">ETH2030</Link>
          <Link href={related.href}>
            {related.title} <LinkArrow direction="right" />
          </Link>
        </nav>
      </article>
    </main>
  );
}
