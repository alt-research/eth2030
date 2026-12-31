import { IzarTransition, TransactionAggregation } from '@/components/IzarTransition';
import GlamsterdamEvidence from '@/components/GlamsterdamEvidence';
import LinkArrow from '@/components/ui/LinkArrow';
import officialScope from '@/data/official-glamsterdam.json';
import type { Implementation } from '@/data/projects';
import { pageMetadata } from '@/lib/metadata';
import { STRAWMAP_URL } from '@/lib/constants';
import { roadmapProgress, roadmapStages, roadmapStatusNames } from '@/lib/roadmap';
import { Code, Qualification, Review, breakable } from './Evidence';
import { mechanismFor } from '@/lib/mechanisms';
import Overview from './Overview';
import EntryArt from './EntryArt';
import { ReportLink, ViewLink as Link } from '@/components/Implementation';
import { clientCatalogues, type ClientEntry } from '@/data/clientCatalogues';
import { viewLabel } from '@/data/projects';
import { rattleEntry, rattleGroups, rattleEips, type RattleEntry } from '@/data/rattleCatalogue';
import { EvidenceLabel } from '@/components/RattleEvidence';
import styles from './entry.module.css';
import { notFound } from 'next/navigation';
import {
  EIPS,
  STATUS_META,
  entriesByFork,
  forkByName,
  getEntry,
  hegotaDecision,
  hegotaSources,
  izarDecision,
  pqOrbit,
  reviewedSpecs,
  STRAWMAP_REVISION,
  type EipEntry,
} from '@/data/eips';

export function generateStaticParams() {
  return EIPS.flatMap(({ id, legacyId }) => (legacyId ? [{ id }, { id: legacyId }] : [{ id }]));
}

export type EntryParams = { params: Promise<{ id: string }> };

export async function entryMetadata({ params }: EntryParams, view: Implementation) {
  const e = getEntry((await params).id);
  if (!e) notFound();
  const title = e.number !== null ? `EIP-${e.number}: ${e.title}` : e.title;
  return pageMetadata(view, `/eips/${e.id}/`, title, mechanismFor(e).purpose);
}

const inventory = entriesByFork().flatMap(({ entries }) => entries);
const layers = { CL: 'Consensus', DL: 'Data', EL: 'Execution', cross: 'Cross-layer' };

function scopeLabel(entry: EipEntry) {
  if (officialScope.laterProofEntries.includes(entry.id))
    return 'Later proof proposal, not officially scheduled';
  if (entry.number !== null && officialScope.scheduledCore.includes(entry.number))
    return 'Official Glamsterdam scheduled core';
  if (entry.number !== null && officialScope.networking.includes(entry.number))
    return 'Glamsterdam networking reference outside the official core count';
  if (officialScope.informational.some((item) => item.number === entry.number))
    return 'Glamsterdam informational reference outside the official core count';
  if (entry.fork === 'glamsterdam') return 'Historical project extension outside the official scheduled core';
}

export function EntryNav({ entry }: { entry: EipEntry | RattleEntry | ClientEntry }) {
  const all = 'group' in entry ? (entry.view === 'rattle' ? rattleEips : clientCatalogues[entry.view].entries) : inventory;
  const group = 'group' in entry ? entry.group : entry.fork;
  const index = all.findIndex((item) => item.id === entry.id);
  const previous = all[index - 1];
  const next = all[index + 1];
  return (
    <nav className={styles.nav} aria-label="Tracker entries">
      <Link href={`/eips/#fork-${group}`}>
        <LinkArrow direction="left" className={styles.arrow} /> EIP tracker
      </Link>
      {previous && (
        <Link href={`/eips/${previous.id}/`} rel="prev" title={previous.title}>
          <LinkArrow direction="left" className={styles.arrow} /> Previous
        </Link>
      )}
      {next && (
        <Link href={`/eips/${next.id}/`} rel="next" title={next.title}>
          Next <LinkArrow direction="right" className={styles.arrow} />
        </Link>
      )}
    </nav>
  );
}

export function EntryHeader({ entry, purpose }: { entry: EipEntry | RattleEntry | ClientEntry; purpose: string }) {
  const { number, title, layer, specUrl } = entry;
  const byProject = 'group' in entry;
  const strawmap = byProject ? undefined : entry.strawmap;
  const group = byProject ? entry.group : entry.fork;
  const later = officialScope.laterProofEntries.includes(entry.id);
  const groupName = byProject
    ? (entry.view === 'rattle' ? rattleGroups : clientCatalogues[entry.view].groups).find((g) => g.fork.id === group)!.fork.name
    : later
      ? 'Later proposals'
      : forkByName[entry.fork].name;
  return (
    <header>
      <div className={styles.banner}>
        <div>
          <h1>
            <span className={styles.identifier}>
              {number === null ? 'Feature' : `EIP-${number}`}
              {(strawmap?.headliner || entry.id === pqOrbit.id) && <small>★ Headliner</small>}
            </span>
            <span className={styles.title} data-long={title.length > 35}>
              {breakable(title)}
            </span>
          </h1>
          <p>{purpose}</p>
        </div>
        <EntryArt layer={layer} />
      </div>
      <div className={styles.facts}>
        {byProject ? (
          <a href={`#${entry.view}-evidence`}>
            <span>{viewLabel[entry.view]} evidence</span>
            <b>
              {entry.view !== 'rattle' ? 'View source' : <EvidenceLabel id={entry.id} compact />}
            </b>
            <LinkArrow direction="down" className={styles.arrow} />
          </a>
        ) : (
          <div>
            <span>ETH2030 Go status</span>
            <b className={styles.status} style={{ color: STATUS_META[entry.status].color }}>
              {roadmapStatusNames[entry.status]}
            </b>
          </div>
        )}
        <div>
          <span>{byProject && entry.view !== 'rattle' ? 'Reviewed layer' : 'Layer'}</span>
          <b>
            {layers[layer]} {layer !== 'cross' && <small>{layer}</small>}
          </b>
        </div>
        <Link href={`/eips/#fork-${group}`}>
          <span>Tracker group</span>
          <b>{groupName}</b>
          <LinkArrow direction="right" className={styles.arrow} />
        </Link>
        {specUrl && (
          <a href={specUrl} target="_blank" rel="noreferrer">
            <span>{byProject && entry.moved ? 'Moved to ERC' : 'Upstream EIP'}</span>
            <b>{byProject ? 'View spec' : (entry.specStatus ?? 'View spec')}</b>
            <LinkArrow />
          </a>
        )}
      </div>
    </header>
  );
}

export function Context({
  rattle,
  entry,
  planned = false,
}: {
  rattle: boolean;
  entry: EipEntry;
  planned?: boolean;
}) {
  const { fork, strawmap, completeness } = entry;
  const scope = scopeLabel(entry);
  const later = officialScope.laterProofEntries.includes(entry.id);
  const core = entry.number !== null && officialScope.scheduledCore.includes(entry.number);
  const research = !!strawmap && !scope && fork !== 'hegota' && fork !== 'longer';
  const sourceLabel = later
    ? 'Historical Strawmap'
    : research
      ? 'Draft placement'
      : fork === 'longer'
        ? 'Draft reference'
        : 'L1 Strawmap';
  const decision =
    entry.id === pqOrbit.id ? izarDecision : entry.hegotaSource && hegotaSources[entry.hegotaSource];
  const stage = roadmapStages.find(({ id }) => fork === id);
  let roadmap = stage && (strawmap || decision || entry.placement) ? `fork-${stage.id}` : null;
  if (fork === 'longer') roadmap = 'fork-longer';
  if (scope) roadmap = later ? 'later-proof-work' : 'fork-glamsterdam';
  return (
    <section className={styles.context}>
      <header className={styles.subhead}>
        <h2 className="display">{planned ? 'Planned work' : 'Context'}</h2>
        {roadmap && (
          <Link href={`/roadmap/#${roadmap}`}>
            Roadmap <LinkArrow />
          </Link>
        )}
      </header>
      <dl>
        {planned && (
          <div>
            <dt>Implementation</dt>
            <dd>No source or test files recorded yet.</dd>
          </div>
        )}
        {decision && (
          <div>
            <dt>
              Fork decision
              <a href={decision.url}>
                {decision.label} <LinkArrow />
              </a>
            </dt>
            <dd>
              {entry.placement ?? hegotaDecision(entry)} on {decision.date}
            </dd>
          </div>
        )}
        {entry.number && entry.hegotaSource && (
          <div>
            <dt>Reviewed specification</dt>
            <dd>
              <a href={`${reviewedSpecs}/eip-${entry.number}.md`}>
                21 December 2026 <LinkArrow />
              </a>
              {entry.specSummary}
            </dd>
          </div>
        )}
        {entry.number && (core || research || entry.placement) && (
          <div>
            <dt>Specification header</dt>
            <dd>
              <a
                href={`https://github.com/ethereum/EIPs/blob/${officialScope.sourceRevision}/EIPS/eip-${entry.number}.md`}
              >
                {entry.specStatus} on {officialScope.reviewed} <LinkArrow />
              </a>
            </dd>
          </div>
        )}
        {entry.relatedEips && (
          <div>
            <dt>Related specifications</dt>
            <dd>
              {entry.relatedEips.map((n) => (
                <a key={n} href={`https://eips.ethereum.org/EIPS/eip-${n}`}>
                  EIP-{n} <LinkArrow />
                </a>
              ))}
            </dd>
          </div>
        )}
        {scope && (
          <div data-official-entry-scope={later ? 'later-proposal' : 'glamsterdam-reference'}>
            <dt>
              Scope{' '}
              <a href={officialScope.source} target="_blank" rel="noreferrer">
                EIP-7773 <LinkArrow />
              </a>
            </dt>
            <dd>{scope}</dd>
            {!rattle && core && (
              <dd>Complete covers the pinned ETH2030 review. Current conformance requires separate tests.</dd>
            )}
          </div>
        )}
        <div>
          <dt>{entry.era ? 'Tracker period' : 'Category'}</dt>
          <dd>{entry.era ?? entry.category}</dd>
        </div>
        {entry.placement === 'J* candidate' && (
          <div>
            <dt>Draft planning window</dt>
            <dd>
              <TransactionAggregation />
            </dd>
          </div>
        )}
        {fork !== 'glamsterdam' && fork !== 'hegota' && !later && !entry.placement && (
          <div>
            <dt>
              {fork === 'longer'
                ? 'Fork assignment'
                : fork === 'pre' || fork === 'infra'
                  ? 'Group coverage'
                  : 'Estimated window'}
              {scope && <small>{forkByName[fork].name}</small>}
            </dt>
            <dd>{forkByName[fork].year}</dd>
          </div>
        )}
        {strawmap && (
          <div>
            <dt>
              <a href={STRAWMAP_URL} target="_blank" rel="noreferrer">
                {sourceLabel} <LinkArrow />
              </a>
              <small>{STRAWMAP_REVISION}</small>
            </dt>
            <dd>
              {research ? `${forkByName[fork].name} research only. No fork commitment.` : strawmap.item}
              {strawmap.tag && <small>{strawmap.tag}</small>}
              {strawmap.offchain && <small>Offchain</small>}
              {strawmap.crossLayer && <small>Cross-layer</small>}
            </dd>
          </div>
        )}
        {!rattle && (
          <>
            {entry.summary && !entry.implemented?.includes(entry.summary) && (
              <div>
                <dt>Project note</dt>
                <dd>{entry.summary}</dd>
              </div>
            )}
            {completeness !== undefined && (
              <div>
                <dt>Spec completeness estimate</dt>
                <dd className={styles.completeness}>
                  <span>
                    <i style={{ width: `${completeness}%` }} />
                  </span>
                  {completeness}%
                </dd>
              </div>
            )}
          </>
        )}
      </dl>
    </section>
  );
}

function Related({ entry, related, title }: { entry: EipEntry; related: EipEntry[]; title: string }) {
  if (!related.length) return null;
  return (
    <section className={styles.related}>
      <header className={styles.subhead}>
        <h2 className="display">{title}</h2>
        <Link href={`/eips/#fork-${entry.fork}`}>
          View {forkByName[entry.fork].name} <LinkArrow direction="right" className={styles.arrow} />
        </Link>
      </header>
      <div>
        {related.map((item) => (
          <Link key={item.id} href={`/eips/${item.id}/`}>
            <span className={styles.ref}>
              {item.number !== null
                ? `EIP-${item.number}`
                : item.layer === 'cross'
                  ? layers.cross
                  : item.layer}
            </span>
            <span className={styles.status} style={{ color: STATUS_META[item.status].color }}>
              {roadmapStatusNames[item.status]}
            </span>
            <strong>{item.title}</strong>
            <LinkArrow direction="right" className={styles.arrow} />
          </Link>
        ))}
      </div>
    </section>
  );
}

export default async function EntryPage({ params }: EntryParams) {
  const entry = getEntry((await params).id);
  if (!entry) notFound();
  const model = mechanismFor(entry);
  const group = roadmapStages.some(({ id }) => id === entry.fork) ? roadmapProgress(entry.fork).entries : [];
  const sameFork = group.includes(entry) ? group.filter((item) => item !== entry) : [];
  const related = model.related
    .map(getEntry)
    .filter((item): item is EipEntry => !!item && !sameFork.includes(item));
  const plannedOnly =
    entry.status === 'planned' &&
    !entry.implementation.length &&
    !entry.tests.length &&
    !entry.verification?.length &&
    !entry.gaps?.length &&
    !entry.implemented?.length;

  return (
    <main className={`wrap ${styles.entry}`}>
      <EntryNav entry={entry} />
      <EntryHeader entry={entry} purpose={model.purpose} />
      <Overview model={model} />
      {entry.id === pqOrbit.id && (
        <section className={styles.context}>
          <h2 className="display mb-3">Izar transition</h2>
          <IzarTransition />
        </section>
      )}
      {entry.number === 7732 && (
        <section className={styles.context}>
          <h2 className="display mb-3">Glamsterdam schedule and evidence</h2>
          <GlamsterdamEvidence />
        </section>
      )}
      <div className={styles.body}>
        {rattleEntry(entry.id) && <ReportLink id="rattle-evidence" label="Rattle evidence" view="rattle" />}
        {plannedOnly ? (
          <Context rattle={false} entry={entry} planned />
        ) : (
          <>
            <div className={styles.work}>
              <Review entry={entry} />
              <Code entry={entry} />
            </div>
            <div className={styles.sidebar}>
              <Context rattle={false} entry={entry} />
              <Qualification entry={entry} />
            </div>
          </>
        )}
      </div>
      {entry.fork === 'glamsterdam' && sameFork.length > 0 ? (
        <details className="disclosure">
          <summary>More in {forkByName[entry.fork].name}</summary>
          <Related entry={entry} related={sameFork} title="Other scheduled core EIPs" />
        </details>
      ) : (
        <Related entry={entry} related={sameFork} title={`More in ${forkByName[entry.fork].name}`} />
      )}
      <Related entry={entry} related={related} title="Related work" />
    </main>
  );
}
