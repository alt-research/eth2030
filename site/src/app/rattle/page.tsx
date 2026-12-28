import LinkArrow from '@/components/ui/LinkArrow';
import { Report } from '@/components/RattleEvidence';
import { evidence } from '@/data/evidence';
import { projects, introductions, source } from '@/data/projects';
import { SITE_URL } from '@/lib/constants';
import { overviewMetadata } from '@/lib/metadata';
import s from './rattle.module.css';

export const metadata = overviewMetadata('rattle');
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

function Assembly() {
  return (
    <svg
      className={s.art}
      preserveAspectRatio="xMidYMid slice"
      viewBox="0 0 420 306"
      aria-hidden="true"
      fill="none"
    >
      <defs>
        <pattern id="rattle-grid" width="24" height="14" patternUnits="userSpaceOnUse">
          <path d="M0 0 24 14M0 14 24 0" stroke="#847e87" strokeWidth=".6" opacity=".38" />
        </pattern>
        <pattern id="rattle-hatch" width="6" height="6" patternUnits="userSpaceOnUse">
          <path d="M0 6 6 0" stroke="#54fff2" strokeWidth="1.5" />
        </pattern>
        <g id="rattle-slice" strokeLinejoin="round" stroke="currentColor" strokeWidth="1.5">
          <path d="M0-52 98 0 0 52-98 0Z" fill="#19181e" />
          <path d="M0-52 98 0 0 52-98 0Z" fill="currentColor" fillOpacity=".09" />
          <path d="M0 52v10L-98 10V0Z" fill="#19181e" />
          <path d="M0 52v10L98 10V0Z" fill="currentColor" />
          <path d="M-81 0 0 43 81 0 0-43Z" strokeDasharray="3 4" strokeWidth=".8" />
        </g>
      </defs>
      <path d="M0 0h420v306H0z" fill="url(#rattle-grid)" />
      <g stroke="#f5f3ef" opacity=".65" strokeDasharray="3 5">
        <path d="M210 0v306M112 18v270M308 18v270M0 153h420" />
      </g>
      <g stroke="#54fff2">
        <path d="M0 79h48l24 24h67M420 73h-55l-24 24h-58M0 245h61l32-32h47M420 228h-54l-43-43h-52" />
        {[29, 389].map((x) => (
          <path key={x} transform={`translate(${x} 30)`} d="M-6 0H6M0-6V6M-6 246H6M0 240v12" />
        ))}
        <path fill="#54fff2" d="M44 75h8v8h-8zM361 69h8v8h-8zM57 241h8v8h-8zM362 224h8v8h-8z" />
      </g>
      <g color="#54fff2">
        {[222, 192, 162, 132].map((y) => (
          <use key={y} href="#rattle-slice" x="210" y={y} />
        ))}
      </g>
      <g transform="translate(210 95)" stroke="#e9ff31" strokeWidth="1.5" strokeLinejoin="round">
        <path d="M0-76-53 11 0 42 53 11Z" fill="#19181e" />
        <path d="M0-76-53 11 0-12Z" fill="#e9ff31" />
        <path d="M-53 11 0-12 53 11 0 42Z" fill="url(#rattle-hatch)" />
        <path d="M0-76V42M-53 22 0 99 53 22 0 53Z" fill="#19181e" />
        <path d="M-53 22 0 99V53Z" fill="#e9ff31" />
      </g>
    </svg>
  );
}

function Directory() {
  return (
    <section id="projects" aria-label="Projects">
      {['Clients', 'Virtual machines'].map((group, index) => (
        <div className={s.group} key={group}>
          <h2 className="display">{group}</h2>
          <div className={s.grid}>
            {projects
              .filter((p) => (p.layer === 'VM') === Boolean(index))
              .map((p) => (
                <article key={p.id} id={p.id}>
                  <h3>
                    <a href={'#' + p.id}>{p.name}</a>
                  </h3>
                  <p>{p.summary}</p>
                  <nav aria-label={p.repoName}>
                    <a href={p.repo}>
                      {p.repoName} <LinkArrow />
                    </a>
                    {[
                      ['Build', p.build],
                      ['Proof scope', p.proof],
                      ['Tests', p.tests],
                    ].map(([label, href]) => (
                      <a key={label} href={href} aria-label={label + ' for ' + p.repoName}>
                        {label} <LinkArrow />
                      </a>
                    ))}
                  </nav>
                </article>
              ))}
          </div>
        </div>
      ))}
    </section>
  );
}

function Pairing() {
  return (
    <section className={s.pair}>
      <h2 className="display">How these fit together</h2>
      <div className={s.diagram}>
        <a href="#eth-cl-rattle">eth-cl-rattle</a>
        <span aria-hidden="true" />
        <a href="https://github.com/ethereum/execution-apis/blob/a9e9095c453d7b3c95b89abfcf46afb2eff4e1b7/src/engine/common.md#message-ordering">
          Engine API
        </a>
        <span aria-hidden="true" />
        <a href="#eth-rattle">eth-rattle</a>
      </div>
      <div className={s.grid}>
        <p>
          A paired node needs one compatible client on each side. The{' '}
          <a href={source('eth-cl-rattle', 'README.md#what-is-in-the-core')}>consensus client</a> chooses a head
          and requests payloads. The execution client builds or validates them and returns the result.
        </p>
        <p>
          Explore either VM independently. <a href="#leanvm-rattle">leanVM</a> works with signature proofs.{' '}
          <a href="#evm-rattle">evm-rattle</a> models contract execution. The execution client has{' '}
          <a href={source('eth-rattle', 'README.md#design')}>its own interpreter</a>.
        </p>
      </div>
    </section>
  );
}

function Resources() {
  return (
    <div className={`${s.resources} ${s.grid}`}>
      <section id="getting-started">
        <h2 className="display">Build and run</h2>
        {projects.map((p) => (
          <div key={p.id}>
            <a href={p.build}>
              {p.name} <LinkArrow />
            </a>
          </div>
        ))}
        <p>
          Quickstarts may use Cargo. For a proof build, follow the project’s proof instructions and check the
          executable against its verdict.
        </p>
      </section>
      <section id="repositories">
        <h2 className="display">Source repositories</h2>
        {projects.map((p) => (
          <div key={p.id}>
            <a href={p.repo}>
              {p.repoName} <LinkArrow />
            </a>
            <a href={p.issues} aria-label={'Issues for ' + p.repoName}>
              Issues
            </a>
            <a href={p.license} aria-label={'License for ' + p.repoName}>
              License
            </a>
          </div>
        ))}
      </section>
    </div>
  );
}

export default function Rattle() {
  return (
    <main className={`wrap ${s.page}`}>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(collection) }} />
      <header className={s.hero}>
        <div className="stripes">
          <p className="mono">Clients and virtual machines</p>
          <h1 className="display">ETH2030 Rattle</h1>
          <p>{introductions.rattle}</p>
          <small>
            This experimental software is <strong>not production-ready</strong>.
          </small>
        </div>
        <Assembly />
        <nav aria-label="On this page">
          <a href="#projects">
            Explore the four projects <LinkArrow direction="down" />
          </a>
          <a href="#evidence">
            See what’s proved <LinkArrow direction="down" />
          </a>
        </nav>
      </header>
      <Directory />
      <Pairing />
      <section id="evidence">
        <h2 className="display">What’s proved and what’s tested</h2>
        <p className={s.intro}>
          Project reports reviewed on 28 December 2026. Each result covers the named build or experiment.{' '}
          <a className="underline" href="/eips/?impl=rattle">
            Browse EIP evidence
          </a>
        </p>
        <nav className={s.index} aria-label="Jump to evidence by project">
          {projects.map((p) => (
            <a key={p.id} href={'#reports-' + p.id}>
              {p.repoName} <LinkArrow direction="down" />
            </a>
          ))}
        </nav>
        {projects.map((p) => (
          <div id={'reports-' + p.id} key={p.id}>
            {evidence
              .filter((r) => r.project === p.id && (r.kind === 'Proved' || r.kind === 'Tested'))
              .map((r) => (
                <Report key={r.id} record={r} anchor />
              ))}
          </div>
        ))}
      </section>
      <section id="devnets">
        <h2 className="display">Devnet results and open work</h2>
        {evidence
          .filter((r) => r.kind === 'Observed on a devnet' || r.kind === 'Planned')
          .map((r) => (
            <Report key={r.id} record={r} anchor />
          ))}
      </section>
      <Resources />
    </main>
  );
}
