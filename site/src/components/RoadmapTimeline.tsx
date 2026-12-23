import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import OfficialGlamsterdamScope from '@/components/OfficialGlamsterdamScope';
import LaterProofWork from '@/components/LaterProofWork';
import DevelopmentProgress from '@/components/DevelopmentProgress';
import HegotaProgress from '@/components/HegotaProgress';
import type { roadmapStages, roadmapProgress } from '@/lib/roadmap';
import { hegotaSources, STRAWMAP_REVISION } from '@/data/eips';
import { STRAWMAP_URL } from '@/lib/constants';
import styles from './RoadmapTimeline.module.css';

type Upgrade = { stage: (typeof roadmapStages)[number] } & ReturnType<typeof roadmapProgress>;

export default function RoadmapTimeline({ upgrades }: { upgrades: Upgrade[] }) {
  return (
    <section id="roadmap">
      <header className={styles.overview}>
        <h2 className="display">Upgrade progress</h2>
        <Link className={styles.map} href="/roadmap/">
          Full roadmap <LinkArrow />
        </Link>
        <Link href="/eips/" className={styles.tracker}>
          EIP Progress Tracker <LinkArrow direction="right" />
        </Link>
      </header>
      <ol className={styles.forks} aria-label="ETH2030 entries labelled Complete by upgrade">
        {upgrades.map(({ stage, counts, entries, completePercentage }) => (
          <li key={stage.id}>
            <Link
              href={`/roadmap/#fork-${stage.id}`}
              data-scope={stage.id === 'glamsterdam' ? 'official-core' : stage.scheduledOn ? 'scheduled' : 'project-planning'}
              data-phase={stage.id}
            >
              <b>
                {stage.name} <LinkArrow />
              </b>
              <span className={styles.description}>{stage.heading}</span>
              <span className={styles.stat}>
                <strong>
                  {counts.complete}
                  <span>/{entries.length}</span>
                </strong>
                <span
                  className={styles.percentage}
                  role="img"
                  aria-label={
                    completePercentage === null
                      ? 'No mapped tracker entries'
                      : `${completePercentage}% of ${stage.id === 'glamsterdam' ? 'officially scheduled core EIPs' : stage.scheduledOn ? 'scheduled items' : 'mapped tracker entries'} labelled complete`
                  }
                >
                  {completePercentage === null ? '—' : `${completePercentage}%`}
                </span>
              </span>
              <span className={styles.track} aria-hidden="true">
                <i style={{ width: `${completePercentage ?? 0}%` }} />
              </span>
            </Link>
          </li>
        ))}
      </ol>
      <p className={styles.key}>
        Complete counts ETH2030 implementation tracker labels. Glamsterdam follows EIP-7773. Hegotá counts items scheduled by {hegotaSources.execution.date}.
        Izar counts the scheduled PQ Orbit proposal. J*–L* show research estimates.
      </p>
      <details className={`disclosure ${styles.reports}`}>
        <summary>
          <span>Scope and verification</span>
          <small>Public release gates remain open</small>
        </summary>
        <div className={styles.references}>
          <p className="copy">
            Progress counts reviewed implementation labels. J*–L* use the {STRAWMAP_REVISION} EF
            Strawmap and the draft post-quantum plan. These stages are placeholders.{' '}
            <a href={STRAWMAP_URL} target="_blank" rel="noreferrer">
              EF Strawmap&nbsp;<LinkArrow />
            </a>
          </p>
        </div>
        <details className="disclosure">
          <summary>Glamsterdam core EIPs and references</summary>
          <OfficialGlamsterdamScope />
        </details>
        <details className="disclosure">
          <summary>Historical Hegotá prototypes and release gates</summary>
          <HegotaProgress />
        </details>
        <details className="disclosure">
          <summary>Later proof proposals</summary>
          <LaterProofWork />
        </details>
        <details className="disclosure">
          <summary>Merged development progress</summary>
          <DevelopmentProgress />
        </details>
      </details>
    </section>
  );
}
