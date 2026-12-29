import Hero from '@/components/Hero';
import { ResearchDiagram } from '@/components/FeaturesGrid';
import timeline from '@/components/RoadmapTimeline.module.css';
import research from '@/components/FeaturesGrid.module.css';
import LinkArrow from '@/components/ui/LinkArrow';
import { ReportDisclosure } from '@/components/RattleEvidence';
import { evidence, reviewed, type Evidence } from '@/data/evidence';
import { projects, source, type ProjectId } from '@/data/projects';
import { SITE_URL } from '@/lib/constants';
import { overviewMetadata } from '@/lib/metadata';
import { projectSample } from '@/lib/evidence';
import ProjectMark from './ProjectMark';
import s from './rattle.module.css';

export const metadata = overviewMetadata('rattle');
const reviewDate = new Date(reviewed).toLocaleDateString('en-GB', { dateStyle: 'medium', timeZone: 'UTC' });
const collection = {
  '@context': 'https://schema.org',
  '@type': 'CollectionPage',
  name: 'ETH2030 Rattle',
  url: SITE_URL + 'rattle/',
  isPartOf: { '@id': SITE_URL + '#website' },
  hasPart: projects.map((p) => ({
    '@type': 'SoftwareSourceCode',
    name: p.repoName,
    url: new URL(p.href, SITE_URL).href,
    description: p.summary,
    codeRepository: p.repo,
    license: p.license,
  })),
};

const captions: Record<ProjectId, { name: string; scope: string }> = {
  'eth-rattle': { name: 'Execution client', scope: 'Binaries, blocks and witnesses' },
  'eth-cl-rattle': { name: 'Consensus client', scope: 'Binaries, forks and validators' },
  'leanvm-rattle': { name: 'leanVM', scope: 'Port safety and signature proofs' },
  'evm-rattle': { name: 'EVM', scope: 'Precompile prices and outputs' },
};

function Directory() {
  return (
    <section id="projects" className={s.directory}>
      <header className={`${timeline.overview} ${s.overview}`}>
        <h2 className="display">Projects</h2>
        <a className={timeline.map} href="/roadmap/?impl=rattle">
          Roadmap <LinkArrow />
        </a>
        <a className={timeline.tracker} href="/eips/?impl=rattle">
          <span><span className={s.long}>Browse </span>EIPs</span> <LinkArrow direction="right" />
        </a>
      </header>
      <div className={s.projects}>
        {projects.map((p) => {
          const sample = projectSample(p.id);
          return (
            <article key={p.id} id={p.id}>
              <h3>
                <a href={p.repo}>
                  <span>{captions[p.id].name}</span>
                  <code>{p.repoName}</code>
                  <LinkArrow />
                </a>
              </h3>
              <a className={s.sample} href={'#' + sample.id}>
                <strong>{sample.count.toLocaleString('en-US')}</strong>
                <ProjectMark project={p.id} />
                <span>{sample.label} <LinkArrow direction="down" /></span>
              </a>
              <nav aria-label={p.repoName}>
                {[
                  ['Build', p.build],
                  ['Proofs', p.proof],
                  ['Tests', p.tests],
                ].map(([label, href]) => (
                  <a key={label} href={href} aria-label={label + ' for ' + p.repoName}>
                    {label} <LinkArrow />
                  </a>
                ))}
              </nav>
            </article>
          );
        })}
      </div>
      <details className={`disclosure ${s.pair}`}>
        <summary>How the clients and VMs fit together</summary>
        <div className={s.diagram}>
          <a href="#eth-cl-rattle">eth-cl-rattle</a>
          <span aria-hidden="true" />
          <a href="https://github.com/ethereum/execution-apis/blob/a9e9095c453d7b3c95b89abfcf46afb2eff4e1b7/src/engine/common.md#message-ordering">
            Engine API
          </a>
          <span aria-hidden="true" />
          <a href="#eth-rattle">eth-rattle</a>
        </div>
        <div className="copy">
          <p>
            The <a href={source('eth-cl-rattle', 'README.md#what-is-in-the-core')}>consensus client</a> chooses
            the chain head and requests payloads. The execution client builds or checks them.
          </p>
          <p>
            <a href="#leanvm-rattle">leanVM</a> checks signature proofs. <a href="#evm-rattle">evm-rattle</a>{' '}
            models contract execution. The execution client has <a href={source('eth-rattle', 'README.md#design')}>its own interpreter</a>.
          </p>
        </div>
      </details>
    </section>
  );
}

function Reports({ id, label, title, records }: {
  id: string;
  label: string;
  title: string;
  records: Evidence[];
}) {
  return (
    <details className={`disclosure ${s.group}`}>
      <summary>
        <span className={research.spec}>{label}</span>
        <span>{title}</span>
      </summary>
      <div id={id} className={s.reports}>
        {records.map((record) => (
          <ReportDisclosure key={record.id} record={record} />
        ))}
      </div>
    </details>
  );
}

function EvidenceIndex() {
  return (
    <section id="evidence" className={research.research}>
      <header className={research.cover}>
        <div>
          <h2 className="display">Evidence</h2>
          <p className={s.reviewed}>
            Reviewed <time dateTime={reviewed}>{reviewDate}</time>
          </p>
        </div>
        <ResearchDiagram />
        <a href="#devnets">
          Devnet reports <LinkArrow direction="down" />
        </a>
      </header>
      <div className={research.studies}>
        {projects.map((p) => (
          <Reports
            key={p.id}
            id={'reports-' + p.id}
            label={p.repoName}
            title={captions[p.id].scope}
            records={evidence.filter((r) => r.project === p.id && (r.kind === 'Proved' || r.kind === 'Tested'))}
          />
        ))}
        <Reports
          id="devnets"
          label="Devnets"
          title="Public Hegotá and private Izar"
          records={evidence.filter((r) => r.kind === 'Observed on a devnet')}
        />
        <Reports
          id="planned"
          label="Planned"
          title="Upstream Rust build"
          records={evidence.filter((r) => r.kind === 'Planned')}
        />
      </div>
    </section>
  );
}

function Resources() {
  return (
    <section id="getting-started" className={s.resources}>
      <header className="stripes">
        <h2 className="display">Build and run</h2>
        <p>Quickstarts may use Cargo. For a proof build, check the executable against its verdict.</p>
      </header>
      <div id="repositories" role="group" aria-label="Source repositories">
        {projects.map((p) => (
          <div key={p.id}>
            <a href={p.repo}>
              {p.repoName} <LinkArrow />
            </a>
            {[
              ['Build', p.build],
              ['Issues', p.issues],
              ['License', p.license],
            ].map(([label, href]) => (
              <a key={label} href={href} aria-label={label + ' for ' + p.repoName}>
                {label} <LinkArrow />
              </a>
            ))}
          </div>
        ))}
      </div>
    </section>
  );
}

export default function Rattle() {
  return (
    <main className="wrap home">
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(collection) }} />
      <Hero view="rattle" />
      <Directory />
      <EvidenceIndex />
      <Resources />
    </main>
  );
}
