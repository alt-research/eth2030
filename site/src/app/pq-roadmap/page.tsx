import type { Metadata } from 'next';
import Link from 'next/link';
import { GITHUB_URL, STRAWMAP_URL } from '@/lib/constants';
import { directions, evidencePath, revision } from './evidence';
import { DirectionArt, SignalArt } from './Artwork';
import styles from './notes.module.css';

export const metadata: Metadata = {
  title: 'Post-Quantum Ethereum Research Notes — ETH2030',
  description:
    'Read ETH2030 research notes on post-quantum Ethereum, with source code, tests and the scope of each experiment.',
  alternates: { canonical: '/pq-roadmap/' },
};

const findings = {
  registration: (
    <>
      The validator key registry uses a <strong>stub rather than a real signature check</strong>. Its unit
      tests do not establish security.
    </>
  ),
  signatures: (
    <>
      The hash signature and PQ attestation experiments <strong>do not establish conformance</strong> to
      leanSPHINCS or leanXMSS.
    </>
  ),
  proofs: (
    <>
      The code still needs comparison with leanVM and leanDA, plus{' '}
      <strong>independent security and interoperability tests</strong>.
    </>
  ),
};

const sources = [
  { type: 'EF Strawmap', title: 'Architecture and current drawing', href: STRAWMAP_URL },
  {
    type: 'EF Protocol',
    title: 'Current and Emerging Priorities',
    href: 'https://blog.ethereum.org/2026/09/07/protocol-priorities',
    date: 'Sep 2026',
  },
  { type: 'EIP-8141', title: 'Frame Transaction', href: 'https://eips.ethereum.org/EIPS/eip-8141' },
];

function Arrow({ back = false }: { back?: boolean }) {
  return (
    <svg aria-hidden="true" className={styles.arrow} viewBox="0 0 16 16" fill="currentColor">
      <g transform={back ? 'translate(15 8) rotate(180)' : 'translate(3.5 12.5) rotate(-45)'}>
        <rect x="-1.5" y="-1.5" width="3" height="3" />
        <path className={styles.shaft} d="M3 -1H12V1H3Z" />
        <path className={styles.tip} d="M6 -6H9L15 0 9 6H6L12 0Z" />
      </g>
    </svg>
  );
}

function ResearchHeader() {
  return (
    <header>
      <div className={styles.meta}>
        <Link href="/">
          <Arrow back /> Back to ETH2030
        </Link>
        <time dateTime="2026-11-12">November 12, 2026</time>
      </div>
      <div className={styles.banner}>
        <div>
          <p className="mono">Research notes</p>
          <h1 className="display">
            Post-quantum <span>Ethereum</span>
          </h1>
        </div>
        <SignalArt />
      </div>
      <details className={styles.scope}>
        <summary>
          <strong>
            <svg viewBox="0 0 20 20" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.8">
              <path d="M10 2 19 18H1ZM10 7V12M10 13.5V15.5" />
            </svg>
            Experimental code
          </strong>
          <span>No claim of quantum resistance, audited cryptography or production readiness.</span>
          <b>Research scope</b>
        </summary>
        <dl>
          <div>
            <dt>
              EF Strawmap <time dateTime="2026-11-02">Nov 2, 2026</time>
            </dt>
            <dd>
              The draft explores a hash-based L1 across consensus, data availability and execution. These notes
              make no claim of compatibility, security review or integration with a production consensus client.
            </dd>
          </div>
          <div>
            <dt>
              Protocol priorities <time dateTime="2026-09">Sep 2026</time>
            </dt>
            <dd>
              The Ethereum Foundation’s September post describes minimum viable post-quantum security at that
              time. Check the{' '}
              <a href={STRAWMAP_URL} className="underline" target="_blank" rel="noreferrer">
                current Strawmap
              </a>{' '}
              for milestone placement.
            </dd>
          </div>
        </dl>
      </details>
    </header>
  );
}

function ResearchDirections() {
  return (
    <section aria-labelledby="directions">
      <header className={styles.heading}>
        <h2 className="display" id="directions">
          Research directions
        </h2>
        <a href={`${GITHUB_URL}/commit/${revision}`} target="_blank" rel="noreferrer">
          Code snapshot <code>{revision.slice(0, 8)}</code>
          <Arrow />
        </a>
      </header>
      <div className={styles.directions}>
        {directions.map(({ id, title, evidence }) => (
          <article key={id} id={id} aria-labelledby={id + '-title'}>
            <DirectionArt direction={id} />
            <h3 id={id + '-title'}>{title}</h3>
            <p>{findings[id]}</p>
            <div className={styles.links}>
              {evidence.map(([label, kind, path]) => (
                <a
                  key={path}
                  href={`${GITHUB_URL}/${evidencePath(kind, path)}`}
                  target="_blank"
                  rel="noreferrer"
                >
                  <svg
                    className={styles.file}
                    viewBox="0 0 20 20"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.7"
                    aria-hidden="true"
                  >
                    {kind === 'tree' ? (
                      <path d="M1.5 16.5V3.5H8L11 6H18.5V16.5ZM2 8.5H18" />
                    ) : (
                      <path d="M3 1.5H12L17 6.5V18.5H3ZM11.5 2V7H17M6.5 10.5H13.5M6.5 14H11" />
                    )}
                  </svg>
                  {label}
                  <Arrow />
                </a>
              ))}
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}

function References() {
  return (
    <section className={styles.references} aria-labelledby="sources">
      <div>
        <h2 className="display" id="sources">
          Primary sources
        </h2>
        <ul>
          {sources.map(({ type, title, href, date }) => (
            <li key={href}>
              <a href={href} target="_blank" rel="noreferrer">
                <span>{type}</span> <strong>{title}</strong>
                {date && <time dateTime="2026-09">{date}</time>}
                <Arrow />
              </a>
            </li>
          ))}
        </ul>
      </div>
      <a href="https://pqtracker.xyz/" className={styles.tracker} target="_blank" rel="noreferrer">
        <strong className="display">PQ Tracker</strong>
        <Arrow />
        <span>Compare post-quantum work across Ethereum and other chains.</span>
      </a>
    </section>
  );
}

export default function PQRoadmapPage() {
  return (
    <main className={`wrap ${styles.page}`}>
      <ResearchHeader />
      <ResearchDirections />
      <References />
    </main>
  );
}
