import { RoadmapHeader } from '@/app/roadmap/RoadmapPage';
import styles from '@/app/roadmap/roadmap.module.css';
import u from '@/app/roadmap/upgrade.module.css';
import LinkArrow from '@/components/ui/LinkArrow';
import { bloodCatalogue } from '@/data/bloodCatalogue';
import { forkByName, STRAWMAP_REVISION } from '@/data/eips';
import { unknown } from '@/lib/evidence';
import { pageMetadata } from '@/lib/metadata';
import { roadmapStages } from '@/lib/roadmap';
import s from '../blood.module.css';

export const metadata = pageMetadata('blood', '/roadmap/', 'Ethereum L1 Strawmap Implementation Roadmap',
  'Review evidence from the Blood execution and consensus clients alongside Ethereum upgrades.');

const reports: Partial<Record<(typeof roadmapStages)[number]['id'], [string, string]>> = {
  glamsterdam: ['eth-blood tested Amsterdam execution rules. See the consensus changes by EIP.', '/blood/#amsterdam-tests'],
  hegota: ['eth-cl-blood handles key registration requests and reads frame transaction blob references.', '/blood/eips/eip-8483/#blood-evidence'],
  i: ['eth-cl-blood ran a private validator rehearsal and followed the public orb-devnet-1 chain.', '/blood/pq-roadmap/#signatures'],
};

export default function BloodRoadmap() {
  return (
    <main className="wrap">
      <RoadmapHeader view="blood" />
      <section className={styles.upgrades} aria-labelledby="upgrades-heading">
        <header className={styles.heading}>
          <h2 id="upgrades-heading" className="display">Upgrades</h2>
          <p>Blood client evidence by upgrade. The schedule follows the {STRAWMAP_REVISION} Strawmap and later fork decisions.</p>
        </header>
        {roadmapStages.map(stage => {
          const group = bloodCatalogue.groups.find(g => g.fork.id === stage.id);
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
                        <a key={e.id} href={`/blood/eips/${e.id}/`}>
                          <span>EIP-{e.number}</span><strong>{e.title}</strong><code>{e.projects.join(' and ')}</code>
                          <LinkArrow direction="right" />
                        </a>
                      ))}
                    </div>
                  ) : <p>No published evidence yet. This research stage has no reviewed Blood source records.</p>}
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
