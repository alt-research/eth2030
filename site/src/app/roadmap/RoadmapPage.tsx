import { isClientView, viewLabel, type Implementation } from '@/data/projects';
import LinkArrow from '@/components/ui/LinkArrow';
import LaterProofWork from '@/components/LaterProofWork';
import DevelopmentProgress from '@/components/DevelopmentProgress';
import HegotaProgress from '@/components/HegotaProgress';
import RemainingRoadmapWork from '@/components/RemainingRoadmapWork';
import officialScope from '@/data/official-glamsterdam.json';
import { forkByName, STRAWMAP_REVISION } from '@/data/eips';
import { GITHUB_URL, STRAWMAP_URL } from '@/lib/constants';
import { pendingByPhase } from '@/lib/filterEntries';
import { hegotaQualification as q, roadmapStages, roadmapProgress } from '@/lib/roadmap';
import { ReportLink } from '@/components/Implementation';
import Upgrade, { LayerList } from './Upgrade';
import RouteArt from './RouteArt';
import styles from './roadmap.module.css';

const upgrades = roadmapStages.map((stage) => ({ stage, ...roadmapProgress(stage.id) }));
const research = roadmapProgress('longer').entries;
const inventory = pendingByPhase([...upgrades, { stage: forkByName.longer, entries: research }]);
const pendingResearch = inventory.phases.find((phase) => phase.id === 'longer')?.entries.length ?? 0;

export function RoadmapHeader({ view }: { view: Implementation }) {
  return (
    <header className={styles.header}>
      <div className={styles.banner}>
        <div>
          <p className="mono">Ethereum L1</p>
          <h1 className="display">Roadmap</h1>
        </div>
        <RouteArt />
      </div>
      <nav aria-label="Roadmap resources">
        <a href={STRAWMAP_URL} target="_blank" rel="noreferrer">
          <span>EF Strawmap</span> <small>{STRAWMAP_REVISION}</small> <LinkArrow className={styles.arrow} />
        </a>
        {isClientView(view) ? (
          <>
            <a href={`/${view}/eips/`}>{viewLabel[view]} EIPs <LinkArrow direction="right" className={styles.arrow} /></a>
            <a href={`/${view}/#evidence`}>Client reports <LinkArrow direction="right" className={styles.arrow} /></a>
          </>
        ) : view === 'rattle' ? (
          <>
            <a href="#fork-hegota">
              <span>Hegotá</span>
              <small>Devnets</small>
              <LinkArrow direction="down" className={styles.arrow} />
            </a>
            <a href="/rattle/#evidence">
              <span>Project reports</span>
              <LinkArrow direction="right" className={styles.arrow} />
            </a>
          </>
        ) : (
          <>
            <a href="#hegota-group-e">
              <span>
                Hegotá <span className="whitespace-nowrap">A–E update</span>
              </span>{' '}
              <small>{q.reviewed}</small>
              <LinkArrow direction="down" className={styles.arrow} />
            </a>
            <a href="#remaining-work">
              <span>Remaining work</span> <small>{inventory.total} entries</small>{' '}
              <LinkArrow direction="down" className={styles.arrow} />
            </a>
          </>
        )}
      </nav>
    </header>
  );
}

function UpgradeIndex({ rattle }: { rattle: boolean }) {
  return (
    <section className={styles.upgrades} aria-labelledby="upgrades-heading">
      <header className={styles.heading}>
        <h2 id="upgrades-heading" className="display">
          Upgrades
        </h2>
        {rattle ? (
          <p>ETH2030 Rattle shows project reports by layer. Fork tests cover the named suite only.</p>
        ) : (
          <p>
            Counts show ETH2030 Go implementation tracker labels. Mainnet readiness requires separate checks.
          </p>
        )}
      </header>
      {upgrades.map((upgrade) => (
        <Upgrade rattle={rattle} key={upgrade.stage.id} {...upgrade} />
      ))}
      <details className="disclosure">
        <summary>
          <span>{forkByName.longer.name}</span>
          <small>{forkByName.longer.year}</small>
        </summary>
        <div id="fork-longer" className="pb-4">
          <p className="mb-4 text-sm text-eth-dim">
            {rattle ? (
              <>
                These research topics have no confirmed fork here. The {STRAWMAP_REVISION} draft places leanVM
                proofs and leanSPHINCS Frame validation at H*.
              </>
            ) : (
              <>
                This group includes FOCIL and older project prototypes. The {STRAWMAP_REVISION} draft places
                leanVM proofs and leanSPHINCS Frame validation at H*. The local experiments cover different
                interfaces and fall outside the Hegotá count.
              </>
            )}
          </p>
          <LayerList rattle={rattle} entries={research} />
        </div>
      </details>
      <details className={styles.scope}>
        <summary>
          <span>{!rattle && 'Each block is one entry. '}Years are estimates.</span>
          <b>How to read the map</b>
        </summary>
        <dl className="copy">
          {rattle ? (
            <div>
              <dt>Project references</dt>
              <dd>
                Open an entry for its sources and evidence. A source link alone gives no test result. Missing
                reports leave support unknown.
              </dd>
            </div>
          ) : (
            <div>
              <dt>Implementation labels</dt>
              <dd>
                Percentages show the share marked Complete. Conformance with the latest specs and readiness
                for public networks require separate checks.
              </dd>
            </div>
          )}
          <div>
            <dt>Glamsterdam</dt>
            <dd>
              <a href={officialScope.source}>EIP-7773</a> lists the {officialScope.scheduledCore.length}{' '}
              scheduled core EIPs. Networking and informational references are tracked separately.
            </dd>
          </div>
          <div>
            <dt>
              EF Strawmap <span>{STRAWMAP_REVISION}</span>
            </dt>
            <dd>
              Later stages count mapped entries only. J*–L* are placeholders. EIP-8025 and canonical guest
              research have no official fork assignment.
            </dd>
          </div>
        </dl>
      </details>
    </section>
  );
}

function Evidence() {
  return (
    <section className={styles.evidence} aria-labelledby="evidence-heading">
      <header className={styles.heading}>
        <h2 id="evidence-heading" className="display">
          Verification
        </h2>
        <a href={`${GITHUB_URL}/blob/master/STATUS.md`} target="_blank" rel="noreferrer">
          Project status <LinkArrow />
        </a>
      </header>
      <details className={styles.qualification}>
        <summary>
          <span className="display">Hegotá A–E</span>
          <span>
            <b>{q.profiles.length}/7</b> Prototype devnets passed
          </span>
          <span>
            <b>{q.checks.length}/23</b> Checks passed
          </span>
          <strong>Public release gates remain open</strong>
        </summary>
        <HegotaProgress />
      </details>
      <details className={styles.record}>
        <summary>
          Remaining work{' '}
          <small className={styles.totals}>
            <span>
              <b>{inventory.total - pendingResearch}</b> upgrade entries
            </span>
            <span>
              <b>{pendingResearch}</b> research entries
            </span>
          </small>
        </summary>
        <RemainingRoadmapWork inventory={inventory} />
      </details>
      <details className={styles.record}>
        <summary>
          Later proof proposals <small>No official fork assignment</small>
        </summary>
        <LaterProofWork />
      </details>
      <details className={styles.record}>
        <summary>Merged development progress</summary>
        <DevelopmentProgress />
      </details>
    </section>
  );
}

export default function RoadmapPage({ rattle }: { rattle: boolean }) {
  return (
    <main className="wrap">
      <RoadmapHeader view={rattle ? 'rattle' : 'go'} />
      <UpgradeIndex rattle={rattle} />
      {rattle ? (
        <>
          <ReportLink id="hegota-group-e" label="Hegotá A–E" />
          <ReportLink id="remaining-work" label="remaining work" />
          <ReportLink id="later-proof-work" label="later proof work" />
        </>
      ) : (
        <Evidence />
      )}
    </main>
  );
}
