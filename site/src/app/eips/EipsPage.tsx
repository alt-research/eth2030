import { isClientView, viewLabel, type Implementation } from '@/data/projects';
import { rattleEips } from '@/data/rattleCatalogue';
import LinkArrow from '@/components/ui/LinkArrow';
import { GITHUB_URL, STRAWMAP_URL } from '@/lib/constants';
import { EIPS, NORTH_STARS, STRAWMAP_REVISION } from '@/data/eips';
import EipTracker from './EipTracker';
import IndexArt from './IndexArt';
import styles from './tracker.module.css';

const eipCount = EIPS.filter((entry) => entry.number !== null).length;

const sources = [
  { label: 'EF Strawmap', href: STRAWMAP_URL, date: STRAWMAP_REVISION },
  { label: 'EIP matrix', href: `${GITHUB_URL}/blob/master/docs/EIP_SPEC_IMPL.md` },
  { label: 'Gap analysis', href: `${GITHUB_URL}/blob/master/docs/GAP_ANALYSIS.md` },
  { label: 'Client code', href: `${GITHUB_URL}/tree/master/pkg` },
  { label: 'Path checks', href: `${GITHUB_URL}/blob/master/site/scripts/verify-eips.ts` },
];

function Sources() {
  return (
    <div className={styles.scope}>
      <p>
        Historical estimates for ETH2030 Go. <span>Current spec conformance requires a separate review.</span>
      </p>
      <button type="button" popoverTarget="tracker-sources">
        Sources
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
          <path d="m2 5 6 6 6-6" />
        </svg>
      </button>
      <nav id="tracker-sources" popover="auto" aria-label="Tracker sources" className={styles.sources}>
        {sources.map(({ label, href, date }) => (
          <a key={href} href={href} target="_blank" rel="noreferrer">
            {label}
            {date && <small>{date}</small>}
            <LinkArrow />
          </a>
        ))}
      </nav>
    </div>
  );
}

export default function EipsPage({ view }: { view: Implementation }) {
  return (
    <main className={`wrap ${styles.tracker}`}>
      <header className={styles.banner}>
        <div>
          <p className="mono">
            {isClientView(view) ? (
              <>{viewLabel[view]} source review</>
            ) : view === 'rattle' ? (
              <>{rattleEips.length} EIPs</>
            ) : (
              <>
                {eipCount} EIPs <span>/</span>{' '}
                <b>
                  {EIPS.length - eipCount} <span className={styles.long}>roadmap </span>features
                </b>
              </>
            )}
          </p>
          <h1 className="display">EIP Tracker</h1>
        </div>
        <IndexArt />
      </header>
      <EipTracker sources={view !== 'go' ? null : <Sources />}>
        {view === 'go' && (
          <section className={styles.stars}>
            <h2>North stars</h2>
            {NORTH_STARS.map(({ name, desc }) => (
              <div key={name}>
                <b>{name}</b>
                <span>{desc}</span>
              </div>
            ))}
          </section>
        )}
      </EipTracker>
    </main>
  );
}
