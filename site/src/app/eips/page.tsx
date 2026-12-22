import type { Metadata } from 'next';
import OfficialGlamsterdamScope from '@/components/OfficialGlamsterdamScope';
import { EIPS, NORTH_STARS, STRAWMAP_REVISION } from '@/data/eips';
import EipTracker from './EipTracker';
import IndexArt from './IndexArt';
import styles from './tracker.module.css';

export const metadata: Metadata = {
  title: 'Ethereum Improvement Proposal Tracker — ETH2030',
  description:
    'Browse Ethereum Improvement Proposals and Strawmap features tracked by ETH2030, with implementation status, source code and test evidence.',
  alternates: { canonical: '/eips/' },
};

const eipCount = EIPS.filter((entry) => entry.number !== null).length;

function Scope() {
  return (
    <details className={styles.scope}>
      <summary>
        <span>
          Historical estimates. <span>Current spec conformance requires a separate review.</span>
        </span>
        <b>Scope &amp; sources</b>
      </summary>
      <div className={styles.guidance}>
        <div>
          <h2 className="display">Reading the tracker</h2>
          <p className="mono">L1 Strawmap · {STRAWMAP_REVISION}</p>
        </div>
        <div>
          <h3>Project groups</h3>
          <p>
            The inventory includes historical extensions. Only scheduled core EIPs count towards official
            Glamsterdam progress. Later proof proposals have no official fork date.
          </p>
        </div>
        <div>
          <h3>Status sources</h3>
          <p>
            Labels come from the traceability matrix, gap analyses and <code>pkg/</code>. The{' '}
            <code>scripts/verify-eips.ts</code> check covers references and paths only.
          </p>
        </div>
      </div>
      <div className={styles.stars}>
        <h3>North stars</h3>
        {NORTH_STARS.map(({ name, desc }) => (
          <div key={name}>
            <b>{name}</b>
            <span>{desc}</span>
          </div>
        ))}
      </div>
      <OfficialGlamsterdamScope />
    </details>
  );
}

export default function EipsPage() {
  return (
    <main className={`wrap ${styles.tracker}`}>
      <header className={styles.banner}>
        <div>
          <p className="mono">
            {eipCount} EIPs <span>/</span>{' '}
            <b>
              {EIPS.length - eipCount} <span className={styles.long}>roadmap </span>features
            </b>
          </p>
          <h1 className="display">EIP Tracker</h1>
        </div>
        <IndexArt />
      </header>
      <EipTracker>
        <Scope />
      </EipTracker>
    </main>
  );
}
