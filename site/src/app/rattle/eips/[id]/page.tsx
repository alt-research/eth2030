import { notFound } from 'next/navigation';
import { Context, EntryHeader, EntryNav, type EntryParams } from '@/app/eips/[id]/EntryPage';
import Overview from '@/app/eips/[id]/Overview';
import styles from '@/app/eips/[id]/entry.module.css';
import { EvidenceLabel, EntryEvidence } from '@/components/RattleEvidence';
import GlamsterdamEvidence from '@/components/GlamsterdamEvidence';
import { IzarTransition } from '@/components/IzarTransition';
import { ReportLink, ViewLink } from '@/components/Implementation';
import LinkArrow from '@/components/ui/LinkArrow';
import { getEntry } from '@/data/eips';
import { rattleEips, rattleEntry, rattleGroups } from '@/data/rattleCatalogue';
import { protocolDescriptions } from '@/data/protocolDescriptions';
import { mechanismFor } from '@/lib/mechanisms';
import { pageMetadata } from '@/lib/metadata';
import { retiredIds, trackerRedirect } from './legacy';

export function generateStaticParams() {
  const ids = rattleEips.flatMap(({ id, legacyId }) => (legacyId ? [id, legacyId] : [id]));
  return [...new Set([...ids, ...retiredIds])].map((id) => ({ id }));
}

async function resolveEntry({ params }: EntryParams) {
  const { id } = await params;
  const entry = rattleEntry(id);
  if (!entry && retiredIds.has(id)) return null;
  if (!entry) notFound();
  // Reuse protocol diagrams only after resolving the ID in the Rattle catalogue.
  const shared = getEntry(entry.id);
  const model = shared && mechanismFor(shared);
  return { entry, shared, model, purpose: model?.purpose ?? protocolDescriptions[entry.number] };
}

export async function generateMetadata(props: EntryParams) {
  const resolved = await resolveEntry(props);
  if (!resolved) {
    return {
      ...pageMetadata('rattle', '/eips/', 'EIP Tracker', 'Browse EIPs with Rattle implementation records.'),
      robots: { index: false },
    };
  }
  const { entry, purpose } = resolved;
  return pageMetadata('rattle', `/eips/${entry.id}/`, `EIP-${entry.number}: ${entry.title}`, purpose);
}

export default async function Page(props: EntryParams) {
  const resolved = await resolveEntry(props);
  if (!resolved) {
    return (
      <main className="wrap py-12">
        <script dangerouslySetInnerHTML={{ __html: trackerRedirect }} />
        <noscript>
          <meta httpEquiv="refresh" content="0; url=/rattle/eips/" />
        </noscript>
        <p>
          This entry has no Rattle detail page.{' '}
          <a className="underline" href="/rattle/eips/">Browse the Rattle EIP tracker</a>.
        </p>
      </main>
    );
  }
  const { entry, shared, model, purpose } = resolved;
  const group = rattleGroups.find((g) => g.fork.id === entry.group)!;
  return (
    <main className={`wrap ${styles.entry}`}>
      <EntryNav entry={entry} />
      <EntryHeader entry={entry} purpose={purpose} />
      {model && <Overview model={model} />}
      {entry.number === 8558 && (
        <section className={styles.context}>
          <h2 className="display mb-3">Izar transition</h2>
          <IzarTransition />
        </section>
      )}
      {entry.number === 7732 && (
        <section className={styles.context}>
          <h2 className="display mb-3">Glamsterdam schedule and evidence</h2>
          <GlamsterdamEvidence rattle />
        </section>
      )}
      <div className={styles.body}>
        <div className={styles.work}>
          <EntryEvidence id={entry.id} />
          {!!shared?.verification?.length && <ReportLink id="qualification" label="qualification" />}
          {!!shared?.gaps?.length && <ReportLink id="gaps" label="known gaps" />}
          {!!shared?.implemented?.length && <ReportLink id="implemented" label="implementation notes" />}
        </div>
        <div className={styles.sidebar}>
          {shared ? (
            <Context entry={shared} rattle />
          ) : (
            <section className={styles.context}>
              <header className={styles.subhead}>
                <h2 className="display">Implementation</h2>
              </header>
              <dl>
                <div>
                  <dt>Group</dt>
                  <dd>{group.fork.name}</dd>
                </div>
                <div>
                  <dt>Scope</dt>
                  <dd>{group.fork.description}</dd>
                </div>
                <div>
                  <dt>Project</dt>
                  <dd>{entry.projects.join(', ')}</dd>
                </div>
              </dl>
            </section>
          )}
        </div>
      </div>
      <section className={styles.related}>
        <header className={styles.subhead}>
          <h2 className="display">More in {group.fork.name}</h2>
          <ViewLink href={`/eips/#fork-${entry.group}`}>View group</ViewLink>
        </header>
        <div>
          {group.entries
            .filter((item) => item !== entry)
            .slice(0, 4)
            .map((item) => (
              <ViewLink key={item.id} href={`/eips/${item.id}/`}>
                <span className={styles.ref}>EIP-{item.number}</span>
                <EvidenceLabel id={item.id} compact />
                <strong>{item.title}</strong>
                <LinkArrow direction="right" className={styles.arrow} />
              </ViewLink>
            ))}
        </div>
      </section>
    </main>
  );
}
