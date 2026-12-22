import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import { forkByName, LAYER_COLORS, STATUS_META, type EipEntry } from '@/data/eips';
import { upgradeHighlights } from '@/lib/filterEntries';
import {
  type roadmapStages,
  type roadmapProgress,
  roadmapStatuses,
  roadmapStatusNames,
  roadmapLayer,
  groupRoadmapNodes,
} from '@/lib/roadmap';
import styles from './upgrade.module.css';

type UpgradeProps = { stage: (typeof roadmapStages)[number] } & ReturnType<typeof roadmapProgress>;

const layers = [
  ['CL', 'Consensus layer'],
  ['DL', 'Data layer'],
  ['EL', 'Execution layer'],
  ['cross', 'Cross-layer'],
] as const;

function Entry({ item, name, official }: { item: EipEntry; name: string; official: boolean }) {
  const tests = item.tests.length ? 'Tests listed' : 'No tests listed';
  const status = roadmapStatusNames[item.status];
  return (
    <Link
      href={`/eips/${item.id}/`}
      data-official-core-eip={official ? (item.number ?? undefined) : undefined}
      className={styles.entry}
      title={[
        item.title,
        `ETH2030 marks this entry as ${status}.`,
        item.implementation.length ? 'Code referenced' : 'No code listed',
        tests,
      ].join('\n')}
    >
      <span className={styles.name}>{name}</span>
      <span className={styles.ref}>
        {item.number ? `EIP-${item.number}` : 'Research'}
        {item.id === 'eip-8077' && <small>Tentative map</small>}
      </span>
      <span className={styles.status} style={{ color: STATUS_META[item.status].color }}>
        {status}
      </span>
      <span className={styles.tests}>{tests}</span>
      <LinkArrow />
    </Link>
  );
}

function LayerList({ entries, stage }: Pick<UpgradeProps, 'entries' | 'stage'>) {
  const groups = groupRoadmapNodes(entries).map((group) => ({
    name: group[0].strawmap?.item ?? group[0].title,
    layer: roadmapLayer(group[0]),
    entries: group,
  }));
  // Keep the unmapped EF node visible and out of tracker totals.
  if (stage.id === 'hegota') {
    groups.push({ name: 'cryptography specs in Lean 4', layer: 'CL', entries: [] });
  }
  return layers.map(([layer, label]) => {
    const items = groups.filter((group) => group.layer === layer);
    if (!items.length) return null;
    return (
      <section key={layer} className={styles.layer}>
        <h3 style={{ color: LAYER_COLORS[layer] }}>{label}</h3>
        <div>
          {items.map((group) => {
            const first = group.entries[0];
            if (!first)
              return (
                <div className={styles.unmapped} key={group.name}>
                  {group.name} <span>No tracker entry yet</span>
                </div>
              );
            if (group.entries.length === 1)
              return (
                <Entry key={first.id} name={group.name} item={first} official={stage.id === 'glamsterdam'} />
              );
            return (
              <details className={styles.group} key={group.name}>
                <summary>
                  {group.name} <small>{group.entries.length} entries</small>
                </summary>
                {group.entries.map((item) => (
                  <Entry key={item.id} name={item.title} item={item} official={stage.id === 'glamsterdam'} />
                ))}
              </details>
            );
          })}
        </div>
      </section>
    );
  });
}

function UpgradeDetails({ stage, entries, counts, completePercentage }: UpgradeProps) {
  const official = stage.id === 'glamsterdam';
  const scope = official ? 'Official EIP-7773 scope' : `Est. ${forkByName[stage.id].year.replace('-', '–')}`;
  const statuses = roadmapStatuses.filter((status) => counts[status] > 0);
  const label =
    completePercentage === null
      ? 'No mapped tracker entries'
      : `${completePercentage}% of ${official ? 'officially scheduled core EIPs' : 'mapped tracker entries'} are labelled complete`;

  return (
    <details className={styles.upgrade}>
      <summary>
        <span className={styles.route}>
          <b>{stage.glyph}</b>
        </span>
        <span className={styles.title}>
          <strong>{stage.name !== stage.glyph ? stage.name : stage.heading}</strong>
          <small>{scope}</small>
        </span>
        <span className={styles.goal}>{stage.description}</span>
        <span className={styles.chart} aria-hidden="true">
          {statuses.map((status) => (
            <span
              key={status}
              title={`${counts[status]} ${roadmapStatusNames[status]}`}
              style={{
                flexGrow: counts[status],
                backgroundColor: STATUS_META[status].color,
                backgroundSize: `${100 / counts[status]}% 100%`,
              }}
            />
          ))}
        </span>
        <span className={styles.counts}>
          <span className={counts.complete ? undefined : 'sr-only'}>
            <i style={{ background: STATUS_META.complete.color }} />
            <b>
              {counts.complete}/{entries.length}
            </b>{' '}
            Complete
          </span>
          {statuses
            .filter((status) => status !== 'complete')
            .map((status) => (
              <span key={status}>
                <i style={{ background: STATUS_META[status].color }} />
                <b>{counts[status]}</b> {roadmapStatusNames[status]}
              </span>
            ))}
        </span>
        <span className={styles.percent} role="img" aria-label={label}>
          {completePercentage === null ? '—' : `${completePercentage}%`}
        </span>
        <span className={styles.open}>{entries.length - counts.complete} open</span>
      </summary>
      <article
        id={`fork-${stage.id}`}
        data-scope={official ? 'official-core' : 'project-planning'}
        aria-label={`${stage.name} entries`}
      >
        <header className={styles.context}>
          <h3>{official ? 'Scheduled core EIPs' : 'EF Strawmap estimates'}</h3>
          <a href={`#fork-${stage.id}`} aria-label={`Link to ${stage.name}`}>
            <svg
              viewBox="0 0 24 24"
              width="20"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              aria-hidden="true"
            >
              <path d="m10 8 5-5h4l2 2v4l-5 5m-8-4-5 5v4l2 2h4l5-5m-6 0 8-8" />
            </svg>
          </a>
        </header>
        <LayerList entries={entries} stage={stage} />
      </article>
    </details>
  );
}

// Short labels for the preview only. Detail links retain their full EIP titles.
const previewNames: Record<string, string> = {
  'eip-7708': 'ETH transfer logs',
  'eip-7843': 'SLOTNUM',
  'feature-pq-registrations': 'Post-quantum key registration',
  'eip-8141': 'Frame transactions',
  'eip-7864': 'Partitioned binary tree',
  'eip-7999': 'Multidimensional pricing',
  'eip-8079': 'Native rollups',
};

export default function Upgrade(props: UpgradeProps) {
  const highlights = upgradeHighlights(props.entries, props.stage);
  const byLayer = layers.flatMap(([layer]) => highlights.filter((entry) => roadmapLayer(entry) === layer));

  return (
    <div className={styles.stage}>
      <UpgradeDetails {...props} />
      {highlights.length > 0 && (
        <ul
          className={styles.highlights}
          aria-label={`${props.stage.name} highlights`}
          data-highlights={props.stage.id}
          data-size={highlights.length}
        >
          {byLayer.map((entry) => (
            <li key={entry.id}>
              <Link href={`/eips/${entry.id}/`} title={entry.number ? entry.title : previewNames[entry.id] ?? entry.title}>
                <span className={styles.code}>{roadmapLayer(entry)}</span>
                <strong>
                  {previewNames[entry.id] ?? (entry.number ? entry.strawmap?.item : null) ?? entry.title}
                </strong>
                {entry.number && <span className={styles.number}>EIP-{entry.number}</span>}
                <span className={styles.state}>
                  <i style={{ background: STATUS_META[entry.status].color }} />
                  {roadmapStatusNames[entry.status]}
                </span>
                <LinkArrow />
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
