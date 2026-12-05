import type { Metadata } from 'next';
import Link from 'next/link';
import { tracker } from '@/lib/pqai';
import Interactions from './Interactions';
import { Bar, Basics, Hero } from './intro';
import Links from './links';
import Prover from './prover';
import { Glossary, Library, Timeline } from './reference';
import { Now, Tracks } from './sections';
import { cx } from './cx';

const description = 'A plain-language tracker of Ethereum’s move to quantum-safe cryptography: eight workstreams, from frame transactions to post-quantum consensus, staged from research to mainnet with dated sources.';

export const metadata: Metadata = {
  title: 'PQAI Tracker — ETH2030',
  description,
  openGraph: { title: 'PQAI Tracker — ETH2030', description },
};

export default function PqaiPage() {
  return <div className={cx('page')} data-pq-root="" data-pqai-snapshot={tracker.snapshot}>
    <Bar />
    <div className={cx('wrap')} id="top">
      <Hero />
      <main>
        <Basics />
        <Now />
        <Tracks />
        <Timeline />
        <Prover />
        <Library />
        <Links />
        <Glossary />
      </main>
      <footer className={cx('foot')}>
        <p>PQAI Tracker · snapshot {tracker.snapshot} · independent and unofficial. Compiled from public sources; not an Ethereum Foundation or Ethlabs roadmap. ETH2030’s own post-quantum code is described in the <Link href="/pq-roadmap/">PQ notes</Link>.</p>
      </footer>
      {/* Filled in by Interactions.tsx from the glossary entry of the word that was tapped. */}
      <div className={cx('tip')} id="pq-tip" data-pq-tip="" role="note" hidden>
        <b data-pq-tip-title="" /><p data-pq-tip-text="" /><a href="#glossary" data-pq-tip-link="">See it in the glossary</a>
      </div>
    </div>
    <Interactions />
  </div>;
}
