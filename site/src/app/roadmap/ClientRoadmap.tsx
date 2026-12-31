import { RoadmapHeader } from '@/app/roadmap/RoadmapPage';
import styles from '@/app/roadmap/roadmap.module.css';
import u from '@/app/roadmap/upgrade.module.css';
import LinkArrow from '@/components/ui/LinkArrow';
import { clientCatalogues } from '@/data/clientCatalogues';
import { viewLabel, type ClientView } from '@/data/projects';
import { forkByName, STRAWMAP_REVISION } from '@/data/eips';
import { unknown } from '@/lib/evidence';
import { roadmapStages } from '@/lib/roadmap';
import s from '@/components/ClientOverview.module.css';

export type StageReports = Partial<Record<(typeof roadmapStages)[number]['id'], [string, string]>>;

export default function ClientRoadmap({ view, reports }: { view: ClientView; reports: StageReports }) {
  return (
    <main className="wrap">
      <RoadmapHeader view={view} />
      <section className={styles.upgrades} aria-labelledby="upgrades-heading">
        <header className={styles.heading}>
          <h2 id="upgrades-heading" className="display">Upgrades</h2>
          <p>{viewLabel[view]} client evidence by upgrade. The schedule follows the {STRAWMAP_REVISION} Strawmap and later fork decisions.</p>
        </header>
        {roadmapStages.map(stage => {
          const group = clientCatalogues[view].groups.find(g => g.fork.id === stage.id);
          const report = reports[stage.id];
          return (
            <div key={stage.id} className={u.stage}>
              <details className={u.upgrade}>
                <summary>
                  <span className={u.route}><b>{stage.glyph}</b></span>
                  <span className={u.title}>
                    <strong>{stage.name !== stage.glyph ? stage.name : stage.heading}</strong>
                    <small>{stage.scheduledOn ? `Scheduled as of ${stage.scheduledOn}` : forkByName[stage.id].year}</small>
                  </span>
                  <span className={u.goal}>{stage.description}</span>
                  <span className={u.result}>{report?.[0] ?? unknown}</span>
                </summary>
                <article id={'fork-' + stage.id} aria-label={stage.name + ' entries'}>
                  {report && <a className="underline" href={report[1]}>Review the evidence <LinkArrow direction="right" /></a>}
                  {group ? (
                    <div className={s.proposals}>
                      {group.entries.map(e => (
                        <a key={e.id} href={`/${view}/eips/${e.id}/`}>
                          <span>EIP-{e.number}</span><strong>{e.title}</strong><code>{e.projects.join(' and ')}</code>
                          <LinkArrow direction="right" />
                        </a>
                      ))}
                    </div>
                  ) : <p>No published evidence yet. This research stage has no reviewed {viewLabel[view]} source records.</p>}
                </article>
              </details>
            </div>
          );
        })}
        <details className="disclosure">
          <summary>{forkByName.longer.name}<small>{forkByName.longer.year}</small></summary>
          <p className="pb-4" id="fork-longer">{unknown}</p>
        </details>
      </section>
    </main>
  );
}
