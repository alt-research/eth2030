import { notFound } from 'next/navigation';
import { EntryHeader, EntryNav, type EntryParams } from '@/app/eips/[id]/EntryPage';
import Overview from '@/app/eips/[id]/Overview';
import styles from '@/app/eips/[id]/entry.module.css';
import s from '@/components/RattleEvidence.module.css';
import LinkArrow from '@/components/ui/LinkArrow';
import { ViewLink } from '@/components/Implementation';
import { bloodCatalogue } from '@/data/bloodCatalogue';
import { bloodReview } from '@/data/bloodEvidence';
import { getEntry } from '@/data/eips';
import { protocolDescriptions } from '@/data/protocolDescriptions';
import { owner, source } from '@/data/projects';
import { unknown } from '@/lib/evidence';
import { mechanismFor } from '@/lib/mechanisms';
import { pageMetadata } from '@/lib/metadata';

export function generateStaticParams() {
  return bloodCatalogue.entries.flatMap(({ id, legacyId }) => legacyId ? [{ id }, { id: legacyId }] : [{ id }]);
}

async function resolveEntry({ params }: EntryParams) {
  const entry = bloodCatalogue.find((await params).id);
  if (!entry) notFound();
  const shared = getEntry(entry.id);
  const model = shared && mechanismFor(shared);
  const purpose = model?.purpose ?? protocolDescriptions[entry.number];
  return { entry, model, purpose };
}

export async function generateMetadata(props: EntryParams) {
  const { entry, purpose } = await resolveEntry(props);
  return pageMetadata('blood', `/eips/${entry.id}/`, `EIP-${entry.number}: ${entry.title}`, purpose);
}

export default async function Page(props: EntryParams) {
  const { entry, model, purpose } = await resolveEntry(props);
  const untested = entry.projects.filter(id => !entry.samples.some(sample => sample.run.project === id));
  return (
    <main className={`wrap ${styles.entry}`}>
      <EntryNav entry={entry} />
      <EntryHeader entry={entry} purpose={purpose} />
      {model && <Overview model={model} />}
      <div className={styles.body}>
        <div className={styles.work}>
          <section className={s.detail}>
            <h2 className="display" id="blood-evidence">Blood evidence</h2>
            <p>Source review dated {bloodReview}. Each link covers the role described for that client.</p>
            {entry.records.map(record => {
              const project = owner(record.project);
              return (
                <div className={s.reference} key={record.project + '/' + record.path}>
                  <div className={s.meta}>
                    <span className="mono" data-kind="Source">Source</span>
                    <a href={project.href}>{project.repoName}</a>
                    <span>{project.layer === 'EL' ? 'Execution layer' : 'Consensus layer'}</span>
                  </div>
                  <div>
                    <p>{record.scope}</p>
                    <div className={s.links}>
                      <a href={source(record.project, record.path)}>
                        {record.path.split('#')[0]} at {project.revision.slice(0, 8)} <LinkArrow />
                      </a>
                    </div>
                  </div>
                </div>
              );
            })}
          </section>
        </div>
        <aside className={styles.sidebar}>
          <section className={styles.context}>
            <h2 className="display">Test scope</h2>
            <dl>
              {entry.samples.map(({ run, count, suite, runner }) => (
                <div key={run.project + '/' + runner}>
                  <dt>{run.project} {run.version} on {run.date}</dt>
                  <dd>{count} {suite} cases passed.</dd>
                  <dd>
                    <a href={run.source}>Test report <LinkArrow /></a>
                    <a href={source(run.project, runner, run.revision)}>Runner <LinkArrow /></a>
                  </dd>
                </div>
              ))}
              {untested.length > 0 && (
                <div>
                  <dt>Individual EIP test count{entry.samples.length > 0 && ' for ' + untested.join(' and ')}</dt>
                  <dd>{unknown}</dd>
                </div>
              )}
              <div><dt>Client and network results</dt><dd><a href="/blood/#evidence">Review broader tests <LinkArrow /></a></dd></div>
              <div><dt>Related proposals</dt><dd><ViewLink href={`/eips/#fork-${entry.group}`}>View group <LinkArrow /></ViewLink></dd></div>
            </dl>
          </section>
        </aside>
      </div>
    </main>
  );
}
