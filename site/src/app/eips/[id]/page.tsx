import LinkArrow from '@/components/ui/LinkArrow';
import officialScope from '@/data/official-glamsterdam.json';
import type { Metadata } from 'next';
import { STRAWMAP_URL } from '@/lib/constants';
import { roadmapFork, roadmapStages, roadmapStatusNames } from '@/lib/roadmap';
import { Code, Qualification, Review, breakable } from './Evidence';
import { mechanismFor, type Mechanism } from '@/lib/mechanisms';
import Overview from './Overview';
import EntryArt from './EntryArt';
import Link from 'next/link';
import styles from './entry.module.css';
import { notFound } from 'next/navigation';
import {
  EIPS,
  STATUS_META,
  entriesByFork,
  forkByName,
  getEntry,
  STRAWMAP_REVISION,
  type EipEntry,
} from '@/data/eips';

export function generateStaticParams() {
  return EIPS.map((e) => ({ id: e.id }));
}

export async function generateMetadata({ params }: { params: Promise<{ id: string }> }): Promise<Metadata> {
  const { id } = await params;
  const e = getEntry(id);
  if (!e) return { title: 'EIP not found — ETH2030' };
  const title = e.number !== null ? `EIP-${e.number}: ${e.title}` : e.title;
  return {
    title: `${title} — ETH2030`,
    description: mechanismFor(e).purpose,
    alternates: { canonical: `/eips/${e.id}/` },
  };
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

function Arrow({ back = false }: { back?: boolean }) {
  return (
    <svg className={styles.arrow} viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
      <g transform={back ? 'rotate(180 8 8)' : undefined}>
        <rect x="1" y="6.5" width="3" height="3" />
        <path d="M5.5 7H12V9H5.5Z" />
        <path d="M9 2 15 8 9 14H6L12 8 6 2Z" />
      </g>
    </svg>
  );
}

function EntryNav({ entry }: { entry: EipEntry }) {
  const index = inventory.indexOf(entry);
  const previous = inventory[index - 1];
  const next = inventory[index + 1];
  return (
    <nav className={styles.nav} aria-label="Tracker entries">
      <Link href="/eips/">
        <Arrow back /> EIP tracker
      </Link>
      {previous && (
        <Link href={`/eips/${previous.id}/`} rel="prev" title={previous.title}>
          <Arrow back /> Previous
        </Link>
      )}
      {next && (
        <Link href={`/eips/${next.id}/`} rel="next" title={next.title}>
          Next <Arrow />
        </Link>
      )}
    </nav>
  );
}

function EntryHeader({ entry, purpose }: { entry: EipEntry; purpose: string }) {
  const { number, title, strawmap, layer, status, specUrl, specStatus } = entry;
  const later = officialScope.laterProofEntries.includes(entry.id);
  return (
    <header>
      <div className={styles.banner}>
        <div>
          <h1>
            <span className={styles.identifier}>
              {number === null ? 'Feature' : `EIP-${number}`}
              {strawmap?.headliner && <small>★ Headliner</small>}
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
        <div>
          <span>ETH2030 status</span>
          <b className={styles.status} style={{ color: STATUS_META[status].color }}>
            {roadmapStatusNames[status]}
          </b>
        </div>
        <div>
          <span>Layer</span>
          <b>
            {layers[layer]} {layer !== 'cross' && <small>{layer}</small>}
          </b>
        </div>
        <Link href={`/eips/#fork-${entry.fork}`}>
          <span>Tracker group</span>
          <b>{later ? 'Later proposals' : forkByName[entry.fork].name}</b>
          <Arrow />
        </Link>
        {specUrl && (
          <a href={specUrl} target="_blank" rel="noreferrer">
            <span>Upstream EIP</span>
            <b>{specStatus ?? 'View spec'}</b>
            <LinkArrow />
          </a>
        )}
      </div>
    </header>
  );
}

function Context({ entry, planned = false }: { entry: EipEntry; planned?: boolean }) {
  const { fork, strawmap, completeness } = entry;
  const scope = scopeLabel(entry);
  const later = officialScope.laterProofEntries.includes(entry.id);
  // Official scope takes precedence here. EIP-7916 belongs to the Hegotá tracker group
  // but is scheduled for Glamsterdam in EIP-7773.
  const stage = roadmapStages.find(({ id }) => roadmapFork(entry) === id);
  let roadmap = stage && strawmap ? `fork-${stage.id}` : null;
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
        {scope && (
          <div data-official-entry-scope={later ? 'later-proposal' : 'glamsterdam-reference'}>
            <dt>
              Scope{' '}
              <a href={officialScope.source} target="_blank" rel="noreferrer">
                EIP-7773 <LinkArrow />
              </a>
            </dt>
            <dd>{scope}</dd>
          </div>
        )}
        <div>
          <dt>{entry.era ? 'Upgrade period' : 'Category'}</dt>
          <dd>{entry.era ?? entry.category}</dd>
        </div>
        {fork !== 'glamsterdam' && !later && (
          <div>
            <dt>
              {fork === 'pre' || fork === 'infra' ? 'Group coverage' : 'Estimated window'}
              {scope && <small>{forkByName[fork].name}</small>}
            </dt>
            <dd>{forkByName[fork].year}</dd>
          </div>
        )}
        {strawmap && (
          <div>
            <dt>
              <a href={STRAWMAP_URL} target="_blank" rel="noreferrer">
                {later ? 'Historical Strawmap' : 'L1 Strawmap'} <LinkArrow />
              </a>
              <small>{STRAWMAP_REVISION}</small>
            </dt>
            <dd>
              {strawmap.item}
              {strawmap.tag && <small>{strawmap.tag}</small>}
              {strawmap.offchain && <small>Offchain</small>}
              {strawmap.crossLayer && <small>Cross-layer</small>}
            </dd>
          </div>
        )}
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
      </dl>
    </section>
  );
}

function Related({ entry, model }: { entry: EipEntry; model: Mechanism }) {
  const related = model.related.map(getEntry).filter((item): item is EipEntry => !!item);
  if (!related.length) return null;
  return (
    <section className={styles.related}>
      <header className={styles.subhead}>
        <h2 className="display">Related work</h2>
        <Link href={`/eips/#fork-${entry.fork}`}>
          View {forkByName[entry.fork].name} <Arrow />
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
            <Arrow />
          </Link>
        ))}
      </div>
    </section>
  );
}

export default async function EipPage({ params }: { params: Promise<{ id: string }> }) {
  const entry = getEntry((await params).id);
  if (!entry) notFound();
  const model = mechanismFor(entry);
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
      <div className={styles.body}>
        {plannedOnly ? (
          <Context entry={entry} planned />
        ) : (
          <>
            <div className={styles.work}>
              <Review entry={entry} />
              <Code entry={entry} />
            </div>
            <div className={styles.sidebar}>
              <Context entry={entry} />
              <Qualification entry={entry} />
            </div>
          </>
        )}
      </div>
      <Related entry={entry} model={model} />
    </main>
  );
}
