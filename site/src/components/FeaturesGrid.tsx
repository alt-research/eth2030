import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import { evidence, developmentSnapshot } from '@/lib/data';
import { GITHUB_URL } from '@/lib/constants';
import styles from './FeaturesGrid.module.css';

const revision = developmentSnapshot.revision;

export function ResearchDiagram() {
  return (
    <svg
      className={styles.diagram}
      viewBox="0 0 320 172"
      fill="none"
      stroke="currentColor"
      aria-hidden="true"
    >
      <defs>
        <g id="research-plane">
          <path d="M160 8 270 52 160 96 50 52Z" fill="var(--cyan)" strokeWidth="1.5" />
          {Array.from({ length: 9 }, (_, i) => (
            <path
              key={i}
              d={`M${61 + i * 11} ${48 - i * 4}l110 44 M${259 - i * 11} ${48 - i * 4}l-110 44`}
              strokeOpacity=".44"
              strokeWidth=".7"
            />
          ))}
        </g>
      </defs>
      <path
        d="M160 0v172M50 29v110m220 0V29M6 52h308M6 120h308"
        strokeDasharray="2 4"
        strokeOpacity=".65"
      />
      {[68, 34, 0].map((offset) => (
        <g key={offset} transform={`translate(0 ${offset})`}>
          <use href="#research-plane" />
          <path d="M50 52v5l110 44 110-44v-5L160 96Z" fill="currentColor" />
        </g>
      ))}
      <path d="m160 30 55 22-55 22-55-22Z" fill="currentColor" />
      <path d="m160 40 30 12-30 12-30-12Z" stroke="var(--cyan)" strokeWidth="2" />
      <path d="M18 15h51l92 37m142 101h-61l-55-22" strokeWidth="1.6" />
      <path d="M14 11h8v8h-8zm285 138h8v8h-8z" fill="currentColor" />
    </svg>
  );
}

export default function FeaturesGrid() {
  return (
    <section id="features" className={styles.research}>
      <header className={styles.cover}>
        <h2 className="display">Protocol research</h2>
        <ResearchDiagram />
        <Link href="/pq-roadmap/">
          Post-quantum research notes <LinkArrow />
        </Link>
      </header>
      <div className={styles.studies}>
        {evidence.map((item) => (
          <details key={item.eip} className="disclosure">
            <summary>
              <span className={styles.spec}>{item.spec}</span>
              <span>{item.title}</span>
            </summary>
            <div className={styles.paper}>
              <strong>{item.qualification}</strong>
              <p>{item.summary}</p>
              <p>{item.limit}</p>
              {item.revision && (
                <small>
                  Review source-specific evidence at commit{' '}
                  <a className="underline" href={`${GITHUB_URL}/commit/${item.revision}`}>
                    {item.revision.slice(0, 8)}
                  </a>
                </small>
              )}
              <div className={`copy ${styles.links}`}>
                <a href={`https://eips.ethereum.org/EIPS/eip-${item.eip}`}>
                  Specification <LinkArrow />
                </a>
                <a
                  href={`${GITHUB_URL}/${item.code.endsWith('.go') ? 'blob' : 'tree'}/${item.revision ?? revision}/${item.code}`}
                >
                  Source <LinkArrow />
                </a>
                <a href={`${GITHUB_URL}/blob/${item.revision ?? revision}/${item.test}`}>
                  Tests <LinkArrow />
                </a>
              </div>
            </div>
          </details>
        ))}
        <details className={`disclosure ${styles.notes}`}>
          <summary>Review sources and node sync</summary>
          <div className={`copy ${styles.paper}`}>
            <p>
              Sources use the listed review revision or the merged revision{' '}
              <a href={`${GITHUB_URL}/commit/${revision}`}>{revision.slice(0, 7)}</a>. The{' '}
              {developmentSnapshot.date} review covers the merged Glamsterdam development target. Unit tests
              alone cannot establish protocol conformance, security or cross-client interoperability.
            </p>
            <p>
              Independent Geth full/snap late join, authenticated moving-pivot recovery, original-datadir
              restart and historical state/BAL readback have retained qualification evidence.
              Longer-duration operation, storage growth and production-scale interoperability remain open.
              The opt-in 3SF/PQ observer does not replace the external consensus client.
            </p>
            <div className={styles.links}>
              <a href={`${GITHUB_URL}/blob/${revision}/docs/track3-node.md`}>
                Node sync details <LinkArrow />
              </a>
              <a href={`${GITHUB_URL}/blob/${revision}/docs/track3-remaining-acceptance.md`}>
                Remaining acceptance tests <LinkArrow />
              </a>
            </div>
          </div>
        </details>
      </div>
    </section>
  );
}
