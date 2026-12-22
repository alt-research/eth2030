import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import RemainingDisclosure from '@/components/RemainingDisclosure';
import PageHeading from '@/components/ui/PageHeading';
import type { Metadata } from 'next';
import LaterProofWork from '@/components/LaterProofWork';
import officialScope from '@/data/official-glamsterdam.json';
import DevelopmentProgress from '@/components/DevelopmentProgress';
import HegotaProgress from '@/components/HegotaProgress';
import RemainingRoadmapWork from '@/components/RemainingRoadmapWork';
import { LAYER_COLORS, STATUS_META, type Layer } from '@/data/eips';
import {
  hegotaQualification,
  roadmapStages,
  roadmapStatuses,
  roadmapStatusNames,
  roadmapLayer,
  roadmapProgress,
  groupRoadmapNodes,
} from '@/lib/roadmap';
import styles from './roadmap.module.css';

export const metadata: Metadata = {
  title: 'Ethereum L1 Strawmap Implementation Roadmap — ETH2030',
  description:
    'Track implementation progress, verification evidence and remaining work across the Ethereum L1 Strawmap.',
  alternates: { canonical: '/roadmap/' },
};

const layerNames: Record<Layer, string> = {
  CL: 'Consensus layer',
  DL: 'Data layer',
  EL: 'Execution layer',
  cross: 'Cross-layer',
};
const source = 'https://strawmap.org/';

function PhaseCard({ phase, index }: { phase: (typeof roadmapStages)[number]; index: number }) {
  const { entries, counts, completePercentage } = roadmapProgress(phase.id);
  const placeholder = phase.name === phase.glyph;
  const groups = groupRoadmapNodes(entries).map((group) => ({
    name: group[0].strawmap?.item ?? group[0].title,
    layer: roadmapLayer(group[0]),
    entries: group,
  }));
  // Present an EF node even when the current project tracker has no mapping.
  if (phase.id === 'hegota')
    groups.push({ name: 'cryptography specs in Lean 4', layer: 'CL', entries: [] });
  return (
    <article
      data-scope={phase.id === 'glamsterdam' ? 'official-core' : 'project-planning'}
      id={`fork-${phase.id}`}
      className={styles.card}
    >
      <div className={styles.summary}>
        <div className={styles.cardHead}>
          <div className={styles.cardCode} aria-hidden="true">
            {phase.glyph}
          </div>
          <div className={styles.cardTitle}>
            <span className={styles.phaseIndex}>
              FORK 0{index + 1} <i />{' '}
              {phase.id === 'glamsterdam' ? 'OFFICIAL EIP-7773' : 'EF STRAWMAP · PLANNING'}
            </span>
            <h2>
              {placeholder ? (
                <>
                  <span className="sr-only">{phase.name} </span>
                  {phase.heading}
                </>
              ) : (
                phase.name
              )}
            </h2>
            {!placeholder && <p>{phase.heading}</p>}
          </div>
          <div className={styles.cardTotal}>
            <strong>{entries.length.toString().padStart(2, '0')}</strong>
            <span>
              tracked <br />
              entries
            </span>
          </div>
        </div>
        <p className={styles.cardDescription}>{phase.description}</p>
        <div className={styles.scoreRow}>
          <div
            role="img"
            aria-label={
              completePercentage === null
                ? 'No mapped tracker entries'
                : `${completePercentage}% of ${phase.id === 'glamsterdam' ? 'officially scheduled core EIPs' : 'mapped tracker entries'} are labelled complete`
            }
          >
            <div className={styles.scoreInner}>
              <strong>
                {completePercentage ?? '—'}
                {completePercentage !== null && <span>%</span>}
              </strong>
              <small>{phase.id === 'glamsterdam' ? 'IMPLEMENTATION LABELS' : 'TRACKER COMPLETE'}</small>
            </div>
          </div>
          <div className={styles.scoreCopy}>
            <span>{phase.id === 'glamsterdam' ? 'OFFICIAL SCHEDULED SCOPE' : 'PROJECT TRACKER'}</span>
            <strong>
              {counts.complete} <i>/</i> {entries.length}
            </strong>
            <small>entries labelled complete</small>
          </div>
        </div>
        <div className={styles.progressHeader}>
          <span>TRACKER LABEL DISTRIBUTION</span>
          <span>{entries.length} entries</span>
        </div>
        <div
          className={styles.progressBar}
          role="img"
          aria-label={roadmapStatuses
            .filter((s) => counts[s])
            .map((s) => `${counts[s]} ${roadmapStatusNames[s]}`)
            .join(', ')}
        >
          {roadmapStatuses
            .filter((status) => counts[status] > 0)
            .map((status) => (
              <span
                key={status}
                style={{ flexGrow: counts[status], background: STATUS_META[status].color }}
              />
            ))}
        </div>
        <div className={styles.counts}>
          {roadmapStatuses
            .filter((status) => counts[status] > 0)
            .map((status) => (
              <span key={status}>
                <i style={{ background: STATUS_META[status].color }} />
                {counts[status]} {roadmapStatusNames[status]}
              </span>
            ))}
        </div>
      </div>
      <div className={styles.nodes}>
        {(['CL', 'DL', 'EL', 'cross'] as Layer[]).map((layer) => {
          const items = groups.filter((group) => group.layer === layer);
          if (!items.length) return null;
          return (
            <div className={styles.layer} key={layer}>
              <div className={styles.layerHeading} style={{ color: LAYER_COLORS[layer] }}>
                <span>{layer}</span>
                <span>{layerNames[layer]}</span>
                <i />
              </div>
              {items.map((group) => {
                const entry = group.entries[0];
                return (
                  <div
                    className={`${styles.node} ${group.entries.length > 1 ? styles.nodeDense : ''}`}
                    key={`${group.layer}:${group.name}`}
                  >
                    <div className={styles.nodeHeading}>
                      <span>{group.name}</span>
                      {group.entries.length > 1 ? (
                        <span className={styles.nodeMeta}>{group.entries.length} entries</span>
                      ) : (
                        !entry?.number && (
                          <span className={styles.nodeMeta}>{entry ? 'Research' : 'Not mapped'}</span>
                        )
                      )}
                    </div>
                    <div className={styles.nodeEntries}>
                      {group.entries.length === 0 && (
                        <span className={styles.unmapped}>No tracker entry yet</span>
                      )}
                      {group.entries.map((item) => (
                        <Link
                          href={`/eips/${item.id}/`}
                          data-official-core-eip={
                            phase.id === 'glamsterdam' ? (item.number ?? undefined) : undefined
                          }
                          key={item.id}
                          className={styles.entry}
                          style={{ color: STATUS_META[item.status].color }}
                          title={`${item.title} — tracker: ${roadmapStatusNames[item.status]}; ${item.implementation.length ? 'code referenced' : 'no code listed'}; ${item.tests.length ? 'tests referenced' : 'no tests listed'}`}
                        >
                          <span className={styles.entryName}>
                            {item.number ? `EIP-${item.number}` : roadmapStatusNames[item.status]}
                          </span>
                          <span className={styles.entryStatus}>
                            {item.number
                              ? `${roadmapStatusNames[item.status]}${item.tests.length ? ' · tests' : ''}${item.id === 'eip-8077' ? ' · tentative map' : ''}`
                              : item.tests.length
                                ? 'tests referenced'
                                : 'no tests listed'}
                          </span>
                        </Link>
                      ))}
                    </div>
                  </div>
                );
              })}
            </div>
          );
        })}
      </div>
      <div className={styles.cardFooter}>
        <span>
          <i /> TRACKER SNAPSHOT
        </span>
        <span>CODE &amp; TEST REFERENCES</span>
      </div>
    </article>
  );
}

export default function RoadmapPage() {
  return (
    <main className="wrap">
      <PageHeading title="The road ahead" label="EF Architecture Strawmap / Nov 02, 2026">
        <p>
          Ethereum&apos;s roadmap. <strong>ETH2030&apos;s work on it.</strong>
        </p>
        <p>
          Official Glamsterdam inclusion scope, followed by proposed future stages and later proof research.
        </p>
        <div className={styles.legend}>
          {(['CL', 'DL', 'EL', 'cross'] as const).map((layer) => (
            <span key={layer}>
              <i style={{ background: LAYER_COLORS[layer] }} />
              {layerNames[layer].replace(' layer', '')}
            </span>
          ))}
        </div>
      </PageHeading>
      <div className={styles.bigPicture}>
        <span className="mono">THE BIG PICTURE</span>
        <strong>G* → L*</strong>
        <p>Six upgrades. One evolving map.</p>
        <a className="underline" href={source} target="_blank" rel="noreferrer">
          View the original EF drawing&nbsp;<LinkArrow />
        </a>
      </div>
      <div className={styles.intro}>
        <div>
          <span>01 / PROTOCOL ROADMAP</span>
          <h2>Six upgrades. One view.</h2>
          <p>
            Glamsterdam follows the official scheduled core list; later cards retain project planning
            labels.
          </p>
        </div>
        <a className={styles.snapshot} href="#hegota-group-e">
          <i /> HEGOTÁ A–E UPDATE <b>{hegotaQualification.reviewed}</b>
        </a>
      </div>
      <nav className={`fork-links ${styles.stages}`} aria-label="Jump to upgrade">
        {roadmapStages.map((phase) => {
          const { completePercentage } = roadmapProgress(phase.id);
          return (
            <a key={phase.id} href={`#fork-${phase.id}`}>
              <span>{phase.name} ↓</span>
              <strong>{completePercentage === null ? '—' : `${completePercentage}%`}</strong>
              <span className="sr-only">labelled complete</span>
              <span className={styles.meter} aria-hidden="true">
                <i style={{ width: `${completePercentage ?? 0}%` }} />
              </span>
            </a>
          );
        })}
        <a href="#remaining-work">Remaining work ↓</a>
      </nav>
      <section aria-label="Ethereum roadmap upgrades">
        {roadmapStages.map((phase, index) => (
          <PhaseCard key={phase.id} phase={phase} index={index} />
        ))}
      </section>
      <HegotaProgress />
      <LaterProofWork />
      <aside className={styles.caveat}>
        <span>READING THE SIGNAL</span>
        <p>
          Glamsterdam counts ETH2030 entries labelled <strong>Complete</strong> against the twenty core EIPs
          scheduled in <a href={officialScope.source}>EIP-7773</a>. Networking and informational references
          are listed separately. Other cards retain mapped project-planning denominators. These labels do
          not establish new latest-spec conformance or public-network readiness. EIP-8025 and canonical
          guest research are shown in later rounds without an official fork assignment. EF&apos;s roadmap
          evolves, and I*–L* remain placeholders.
        </p>
        <a
          href="https://github.com/alt-research/eth2030/blob/master/STATUS.md"
          target="_blank"
          rel="noreferrer"
        >
          Read project status&nbsp;<LinkArrow />
        </a>
      </aside>
      <RemainingDisclosure>
        <RemainingRoadmapWork />
      </RemainingDisclosure>
      <details className="disclosure">
        <summary>Merged development progress</summary>
        <DevelopmentProgress />
      </details>
    </main>
  );
}
