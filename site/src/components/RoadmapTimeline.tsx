import Link from 'next/link';
import SectionHeading from '@/components/ui/SectionHeading';
import OfficialGlamsterdamScope from '@/components/OfficialGlamsterdamScope';
import LaterProofWork from '@/components/LaterProofWork';
import DevelopmentProgress from '@/components/DevelopmentProgress';
import HegotaProgress from '@/components/HegotaProgress';
import { roadmapStages, roadmapProgress } from '@/lib/roadmap';
import { STRAWMAP_URL } from '@/lib/constants';
import styles from './RoadmapTimeline.module.css';

const upgrades = roadmapStages.map((stage) => ({ stage, ...roadmapProgress(stage.id) }));
const glamsterdam = upgrades[0];

export default function RoadmapTimeline() {
  return (
    <section id="roadmap" className={styles.roadmap}>
      <div className={styles.overview}>
        <SectionHeading number="01" title="Upgrade progress" />
        <div>
          <strong className={styles.total}>
            {glamsterdam.counts.complete}
            <span>/</span>
            {glamsterdam.entries.length}
          </strong>
          <p>Glamsterdam core EIPs labelled Complete in ETH2030</p>
        </div>
        <Link href="/eips/" className={styles.tracker}>
          EIP Progress Tracker <span aria-hidden="true">→</span>
        </Link>
      </div>
      <ul className={styles.forks} aria-label="Share of entries labelled complete by upgrade">
        {upgrades.map(({ stage, completePercentage }) => (
          <li key={stage.id}>
            <Link
              href={`/roadmap/#fork-${stage.id}`}
              data-scope={stage.id === 'glamsterdam' ? 'official-core' : 'project-planning'}
              data-phase={stage.id}
            >
              <b>{stage.name}</b>
              <span className={styles.description}>{stage.heading}</span>
              <span className={styles.track} aria-hidden="true">
                <i style={{ width: `${completePercentage ?? 0}%` }} />
              </span>
              <strong
                role="img"
                aria-label={
                  completePercentage === null
                    ? 'No mapped tracker entries'
                    : `${completePercentage}% of ${stage.id === 'glamsterdam' ? 'officially scheduled core EIPs' : 'mapped tracker entries'} labelled complete`
                }
              >
                {completePercentage === null ? '—' : `${completePercentage}%`}
              </strong>
              <span className={styles.arrow} aria-hidden="true">
                ↗
              </span>
            </Link>
          </li>
        ))}
      </ul>
      <div className={styles.key}>
        <span>Glamsterdam follows EIP-7773. Later upgrades are project estimates.</span>
        <Link href="/roadmap/">
          Full roadmap <span aria-hidden="true">→</span>
        </Link>
      </div>
      <details className={`disclosure ${styles.reports}`}>
        <summary>
          <span>Scope and verification</span>
          <small>Public release gates remain open</small>
        </summary>
        <div className={styles.references}>
          <p className="copy">
            Progress counts reviewed implementation labels. Later stages use the November 2, 2026 EF
            Strawmap and exclude unmapped nodes. I*–L* are placeholders.{' '}
            <a href={STRAWMAP_URL} target="_blank" rel="noreferrer">
              EF Strawmap ↗
            </a>
          </p>
          <Link className="underline" href="/roadmap/#remaining-work">
            Remaining work →
          </Link>
        </div>
        <details className="disclosure">
          <summary>Glamsterdam core EIPs and references</summary>
          <OfficialGlamsterdamScope />
        </details>
        <details className="disclosure">
          <summary>Hegotá private devnets and release gates</summary>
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
