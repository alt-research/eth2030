import Link from 'next/link';
import type { ReactNode } from 'react';
import LinkArrow from './ui/LinkArrow';

type PolicyProps = {
  title: string;
  updated: string;
  sections: { id: string; title: string; body: ReactNode }[];
  children: ReactNode;
};

export default function Policy({ title, updated, sections, children }: PolicyProps) {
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
        {sections.map((section, index) => (
          <section id={section.id} key={section.id}>
            <h2>
              <span>{index + 1}.</span> {section.title}
            </h2>
            {section.body}
          </section>
        ))}
        {children}
      </article>
    </main>
  );
}
