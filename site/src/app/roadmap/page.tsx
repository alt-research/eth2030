import type { Metadata } from 'next';
import LinkArrow from '@/components/ui/LinkArrow';
import LaterProofWork from '@/components/LaterProofWork';
import DevelopmentProgress from '@/components/DevelopmentProgress';
import HegotaProgress from '@/components/HegotaProgress';
import RemainingRoadmapWork from '@/components/RemainingRoadmapWork';
import officialScope from '@/data/official-glamsterdam.json';
import { STRAWMAP_REVISION } from '@/data/eips';
import { GITHUB_URL, STRAWMAP_URL } from '@/lib/constants';
import { pendingByPhase } from '@/lib/filterEntries';
import { hegotaQualification as q, laterProofEntries, roadmapStages, roadmapProgress } from '@/lib/roadmap';
import RoadmapAnchors from './RoadmapAnchors';
import Upgrade from './Upgrade';
import RouteArt from './RouteArt';
import styles from './roadmap.module.css';

export const metadata: Metadata = {
  title: 'Ethereum L1 Strawmap Implementation Roadmap — ETH2030',
  description:
    'Track implementation progress, verification evidence and remaining work across the Ethereum L1 Strawmap.',
  alternates: { canonical: '/roadmap/' },
};

const upgrades = roadmapStages.map((stage) => ({ stage, ...roadmapProgress(stage.id) }));
const inventory = pendingByPhase([
  ...upgrades,
  { stage: { id: 'longer', name: 'Later proof proposals' }, entries: laterProofEntries },
]);
const pendingProofs = inventory.phases.find((phase) => phase.id === 'longer')?.entries.length ?? 0;

function ResourceArrow({ direction }: { direction: 'up-right' | 'down' }) {
  const down = direction === 'down';
  return (
    <svg className={styles.arrow} viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
      <rect x={down ? 6.5 : 2} y={down ? 1 : 11} width="3" height="3" />
      {/* Both shafts start at local x=0 so the same extension works along either axis. */}
      <g transform={down ? 'translate(8 5.5) rotate(90)' : 'translate(6.25 9.75) rotate(-45)'}>
        <path className={styles.shaft} d="M0 -1H8V1H0Z" />
        <path
          className={styles.tip}
          d={down ? 'M.5 -6H3.5L9.5 0 3.5 6H.5L6.5 0Z' : 'M1.8 -6.4H4.6L11 0 4.6 6.4H1.8L7.2 1H6V-1H7.2Z'}
        />
      </g>
    </svg>
  );
}

function RoadmapHeader() {
  return (
    <header className={styles.header}>
      <div className={styles.banner}>
        <div>
          <p className="mono">Ethereum L1</p>
          <h1 className="display">Roadmap</h1>
        </div>
        <RouteArt />
      </div>
      <nav aria-label="Roadmap resources">
        <a href={STRAWMAP_URL} target="_blank" rel="noreferrer">
          <span>EF Strawmap</span> <small>{STRAWMAP_REVISION}</small> <ResourceArrow direction="up-right" />
        </a>
        <a href="#hegota-group-e">
          <span>
            Hegotá <span className="whitespace-nowrap">A–E update</span>
          </span>{' '}
          <small>{q.reviewed}</small>
          <ResourceArrow direction="down" />
        </a>
        <a href="#remaining-work">
          <span>Remaining work</span> <small>{inventory.total} entries</small>{' '}
          <ResourceArrow direction="down" />
        </a>
      </nav>
    </header>
  );
}

function UpgradeIndex() {
  return (
    <section className={styles.upgrades} aria-labelledby="upgrades-heading">
      <header className={styles.heading}>
        <h2 id="upgrades-heading" className="display">
          Upgrades
        </h2>
        <p>Progress tracks ETH2030 implementation. Mainnet readiness requires separate checks.</p>
      </header>
      {upgrades.map((upgrade) => (
        <Upgrade key={upgrade.stage.id} {...upgrade} />
      ))}
      <details className={styles.scope}>
        <summary>
          <span>Each block is one entry. Years are estimates.</span>
          <b>How to read the map</b>
        </summary>
        <dl className="copy">
          <div>
            <dt>Implementation labels</dt>
            <dd>
              Percentages show the share marked Complete. Conformance with the latest specs and readiness
              for public networks require separate checks.
            </dd>
          </div>
          <div>
            <dt>Glamsterdam</dt>
            <dd>
              <a href={officialScope.source}>EIP-7773</a> lists the {officialScope.scheduledCore.length}{' '}
              scheduled core EIPs. Networking and informational references are tracked separately.
            </dd>
          </div>
          <div>
            <dt>
              EF Strawmap <span>{STRAWMAP_REVISION}</span>
            </dt>
            <dd>
              Later stages count mapped entries only. I*–L* are placeholders. EIP-8025 and canonical guest
              research have no official fork assignment.
            </dd>
          </div>
        </dl>
      </details>
    </section>
  );
}

function Evidence() {
  return (
    <section className={styles.evidence} aria-labelledby="evidence-heading">
      <header className={styles.heading}>
        <h2 id="evidence-heading" className="display">
          Verification
        </h2>
        <a href={`${GITHUB_URL}/blob/master/STATUS.md`} target="_blank" rel="noreferrer">
          Project status <LinkArrow />
        </a>
      </header>
      <details className={styles.qualification}>
        <summary>
          <span className="display">Hegotá A–E</span>
          <span>
            <b>{q.profiles.length}/7</b> Private devnets passed
          </span>
          <span>
            <b>{q.checks.length}/23</b> Checks passed
          </span>
          <strong>Public release gates remain open</strong>
        </summary>
        <HegotaProgress />
      </details>
      <details className={styles.record}>
        <summary>
          Remaining work{' '}
          <small className={styles.totals}>
            <span>
              <b>{inventory.total - pendingProofs}</b> upgrade entries
            </span>
            <span>
              <b>{pendingProofs}</b> later proposals
            </span>
          </small>
        </summary>
        <RemainingRoadmapWork inventory={inventory} />
      </details>
      <details className={styles.record}>
        <summary>
          Later proof proposals <small>No official fork assignment</small>
        </summary>
        <LaterProofWork />
      </details>
      <details className={styles.record}>
        <summary>Merged development progress</summary>
        <DevelopmentProgress />
      </details>
    </section>
  );
}

export default function RoadmapPage() {
  return (
    <main className="wrap">
      <RoadmapAnchors />
      <RoadmapHeader />
      <UpgradeIndex />
      <Evidence />
    </main>
  );
}
