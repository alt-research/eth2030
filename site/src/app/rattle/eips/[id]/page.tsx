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
import { rattleDescriptions } from '@/data/rattleDescriptions';
import { mechanismFor } from '@/lib/mechanisms';
import { pageMetadata } from '@/lib/metadata';

export function generateStaticParams() {
  return rattleEips.flatMap(({ id, legacyId }) => (legacyId ? [{ id }, { id: legacyId }] : [{ id }]));
}

async function resolveEntry({ params }: EntryParams) {
  const entry = rattleEntry((await params).id);
  if (!entry) notFound();
  // Reuse protocol diagrams only after resolving the ID in the Rattle catalogue.
  const shared = getEntry(entry.id);
  const model = shared && mechanismFor(shared);
  return { entry, shared, model, purpose: model?.purpose ?? rattleDescriptions[entry.number] };
}

export async function generateMetadata(props: EntryParams) {
  const { entry, purpose } = await resolveEntry(props);
  return pageMetadata('rattle', `/eips/${entry.id}/`, `EIP-${entry.number}: ${entry.title}`, purpose);
}

export default async function Page(props: EntryParams) {
  const { entry, shared, model, purpose } = await resolveEntry(props);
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
