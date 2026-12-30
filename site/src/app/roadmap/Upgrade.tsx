import { IzarTransition, TransactionAggregation } from '@/components/IzarTransition';
import GlamsterdamEvidence from '@/components/GlamsterdamEvidence';
import { rattleEntry } from '@/data/rattleCatalogue';
import { EvidenceLabel, SubjectReports } from '@/components/RattleEvidence';
import { entrySummary } from '@/lib/evidence';
import LinkArrow from '@/components/ui/LinkArrow';
import {
  decemberUpdate,
  STRAWMAP_REVISION,
  forkByName,
  hegotaSources,
  pqOrbit,
  LAYER_COLORS,
  STATUS_META,
  type EipEntry,
} from '@/data/eips';
import { upgradeHighlights } from '@/lib/filterEntries';
import {
  type roadmapStages,
  type roadmapProgress,
  roadmapStatuses,
  roadmapStatusNames,
  groupRoadmapNodes,
} from '@/lib/roadmap';
import styles from './upgrade.module.css';

type UpgradeProps = { rattle: boolean; stage: (typeof roadmapStages)[number] } & ReturnType<
  typeof roadmapProgress
>;

const layers = [
  ['CL', 'Consensus layer'],
  ['DL', 'Data layer'],
  ['EL', 'Execution layer'],
  ['cross', 'Cross-layer'],
] as const;

// Roadmap proposals can predate a client implementation. Their public spec
// or the Go research note remains available outside the Rattle tracker.
function destination(entry: EipEntry, rattle: boolean) {
  if (rattle && rattleEntry(entry.id)) return `/rattle/eips/${entry.id}/`;
  if (rattle && entry.specUrl) return entry.specUrl;
  return `/eips/${entry.id}/`;
}

function RattleReference({ entry, compact }: { entry: EipEntry; compact?: boolean }) {
  if (rattleEntry(entry.id)) return <EvidenceLabel id={entry.id} compact={compact} />;
  return <span>{entry.specUrl ? 'Read EIP' : 'Go research'}</span>;
}

function Entry({
  rattle,
  item,
  name,
  official,
}: {
  rattle: boolean;
  item: EipEntry;
  name: string;
  official: boolean;
}) {
  const companion = official && item.layer === 'CL' && item.verification?.length;
  const tests = item.tests.length ? 'Tests listed' : companion ? 'CL evidence' : 'No tests listed';
  const status = roadmapStatusNames[item.status];
  return (
    <a
      href={destination(item, rattle)}
      data-official-core-eip={official ? (item.number ?? undefined) : undefined}
      className={styles.entry}
      title={
        rattle
          ? item.title + '\n' + (rattleEntry(item.id) ? entrySummary(item.id) : item.specUrl ? 'Read EIP' : 'Go research')
          : [
              item.title,
              `ETH2030 marks this entry as ${status}.`,
              item.implementation.length ? 'Code referenced' : 'No code listed',
              tests,
            ].join('\n')
      }
    >
      <span className={styles.name}>
        {name}
        {item.placement && (
          <small className="block">
            {item.placement}. {item.specStatus} spec.
          </small>
        )}
      </span>
      <span className={styles.ref}>
        {item.number ? `EIP-${item.number}` : 'Research'}
        {item.informational && <small>Informational</small>}
      </span>
      {rattle ? (
        <span className={styles.references}>
          <RattleReference entry={item} />
        </span>
      ) : (
        <>
          <span className={styles.status} style={{ color: STATUS_META[item.status].color }}>
            {status}
          </span>
          <span className={styles.tests}>{tests}</span>
        </>
      )}
      <LinkArrow />
    </a>
  );
}

export function LayerList({
  rattle,
  entries,
  official = false,
}: {
  rattle: boolean;
  entries: EipEntry[];
  official?: boolean;
}) {
  const groups = groupRoadmapNodes(entries).map((group) => ({
    name: group.length > 1 && group[0].strawmap ? group[0].strawmap.item : group[0].title,
    layer: group[0].layer,
    entries: group,
  }));
  return layers.map(([layer, label]) => {
    const items = groups.filter((group) => group.layer === layer);
    if (!items.length) return null;
    return (
      <section key={layer} className={styles.layer}>
        <h3 style={{ color: LAYER_COLORS[layer] }}>{label}</h3>
        <div>
          {items.map((group) => {
            const first = group.entries[0];
            if (group.entries.length === 1) {
              return (
                <Entry rattle={rattle} key={first.id} name={group.name} item={first} official={official} />
              );
            }
            return (
              <details className={styles.group} key={group.name}>
                <summary>
                  {group.name} <small>{group.entries.length} entries</small>
                </summary>
                {group.entries.map((item) => (
                  <Entry rattle={rattle} key={item.id} name={item.title} item={item} official={official} />
                ))}
              </details>
            );
          })}
        </div>
      </section>
    );
  });
}

function UpgradeDetails({ rattle, stage, entries, counts, completePercentage }: UpgradeProps) {
  const official = stage.id === 'glamsterdam';
  const scheduled = !!stage.scheduledOn;
  const scope = official
    ? 'Official EIP-7773 scope'
    : scheduled
      ? `${entries.length} scheduled`
      : `Est. ${forkByName[stage.id].year.replace('-', '–')}`;
  const statuses = roadmapStatuses.filter((status) => counts[status] > 0);
  const label =
    completePercentage === null
      ? 'No mapped tracker entries'
      : `${completePercentage}% of ${official ? 'officially scheduled core EIPs' : scheduled ? 'scheduled items' : 'mapped tracker entries'} are labelled complete`;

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
        <span className={styles.goal}>
          {stage.id === 'i' && <strong className="block">{stage.heading}</strong>}
          {stage.description}
        </span>
        {rattle ? (
          <span className={styles.result}>
            {stage.id === 'glamsterdam'
              ? 'eth-cl-rattle (CL) tested Gloas. See execution and EVM results by EIP.'
              : stage.id === 'hegota'
                ? 'eth-rattle (EL) block comparison and eth-cl-rattle (CL) devnet results'
                : stage.id === 'i'
                  ? 'eth-cl-rattle (CL) fork tests and private rehearsal'
                  : 'No published evidence yet for this upgrade'}
          </span>
        ) : (
          <>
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
              <span className={counts.complete || scheduled ? undefined : 'sr-only'}>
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
          </>
        )}
      </summary>
      <article
        id={`fork-${stage.id}`}
        data-scope={official ? 'official-core' : scheduled ? 'scheduled' : 'project-planning'}
        aria-label={`${stage.name} entries`}
      >
        <header className={styles.context}>
          <h3>
            {official
              ? 'Scheduled core EIPs'
              : scheduled
                ? `Scheduled as of ${stage.scheduledOn}`
                : `Draft research placement on ${STRAWMAP_REVISION}`}
          </h3>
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
        {rattle && <SubjectReports id={stage.id} />}
        {official && (
          <div className={styles.sources}>
            <GlamsterdamEvidence rattle={rattle} />
          </div>
        )}
        {stage.id === 'hegota' && (
          <p className={styles.sources}>
            <a href={hegotaSources.meta.url}>EIP-8081</a> lists four items.{' '}
            <a href={hegotaSources.execution.url}>ACDE #251</a> added two account migration proposals and the
            informational opcode reservation.{!rattle && ' Status labels describe ETH2030 Go work.'}
          </p>
        )}
        {stage.id === 'j' && (
          <div className={styles.sources}>
            <TransactionAggregation />
          </div>
        )}
        <LayerList rattle={rattle} entries={entries} official={official} />
        {stage.id === 'i' && (
          <div className={styles.sources}>
            <IzarTransition />
          </div>
        )}
        {stage.id === 'hegota' && (
          <p className={styles.sources}>
            On <a href={decemberUpdate}>22 December</a>, core developers also scheduled{' '}
            <a href="https://eips.ethereum.org/EIPS/eip-4758">EIP-4758</a> and set the EIP-8483 registration
            fee to zero. The counts above reflect the 17 December snapshot.
          </p>
        )}
      </article>
    </details>
  );
}

// Short labels for the preview only. Detail links retain their full EIP titles.
const previewNames: Record<string, string> = {
  'eip-7732': 'ePBS',
  'eip-7928': 'BALs',
  'eip-7708': 'ETH transfer logs',
  'eip-7843': 'SLOTNUM',
  'eip-8288': 'EIP-8288 transaction aggregation',
  'eip-7864': 'Unified binary tree',
  'eip-7999': 'Multidimensional fees',
  'eip-8079': 'Native rollups',
};

export default function Upgrade(props: UpgradeProps) {
  const { rattle } = props;
  const highlights = upgradeHighlights(props.entries, props.stage);
  const byLayer = layers.flatMap(([layer]) => highlights.filter((entry) => entry.layer === layer));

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
              <a
                href={destination(entry, rattle)}
                title={entry.number ? entry.title : (previewNames[entry.id] ?? entry.title)}
              >
                <span className={styles.code}>{entry.layer}</span>
                <strong>
                  {entry.id === pqOrbit.id
                    ? props.stage.heading
                    : (previewNames[entry.id] ?? entry.strawmap?.item ?? entry.title)}
                  {entry.placement && (
                    <small className="block">
                      {entry.placement}
                      {entry.placement === 'J* candidate' && ' pending leanVM readiness'}. {entry.specStatus}{' '}
                      spec.
                    </small>
                  )}
                </strong>
                {entry.number && !entry.placement && (
                  <span className={styles.number}>EIP-{entry.number}</span>
                )}
                {rattle ? (
                  <span className={styles.state}>
                    <RattleReference entry={entry} compact />
                  </span>
                ) : (
                  <span className={styles.state}>
                    <i style={{ background: STATUS_META[entry.status].color }} />
                    {roadmapStatusNames[entry.status]}
                  </span>
                )}
                <LinkArrow />
              </a>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
