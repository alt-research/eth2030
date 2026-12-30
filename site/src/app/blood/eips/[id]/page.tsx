import { notFound } from 'next/navigation';
import { EntryHeader, EntryNav, type EntryParams } from '@/app/eips/[id]/EntryPage';
import Overview from '@/app/eips/[id]/Overview';
import styles from '@/app/eips/[id]/entry.module.css';
import s from '@/components/RattleEvidence.module.css';
import LinkArrow from '@/components/ui/LinkArrow';
import { ViewLink } from '@/components/Implementation';
import { bloodCatalogue } from '@/data/bloodCatalogue';
import { bloodReview, consensusRun } from '@/data/bloodEvidence';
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
  const sample = entry.sample;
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
                <div className={s.reference} key={record.project}>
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
              {sample ? (
                <div>
                  <dt>eth-cl-blood {consensusRun.version} on {consensusRun.date}</dt>
                  <dd>{sample.count} {sample.suite} cases passed.</dd>
                  <dd>
                    <a href={consensusRun.report}>Test report</a>
                    <a href={source('eth-cl-blood', 'apps/conformance/' + sample.runner)}>Runner</a>
                  </dd>
                </div>
              ) : <div><dt>Individual EIP test count</dt><dd>{unknown}</dd></div>}
              <div><dt>Client and network results</dt><dd><a href="/blood/#evidence">Review broader tests <LinkArrow /></a></dd></div>
              <div><dt>Related proposals</dt><dd><ViewLink href={`/eips/#fork-${entry.group}`}>View group <LinkArrow /></ViewLink></dd></div>
            </dl>
          </section>
        </aside>
      </div>
    </main>
  );
}
