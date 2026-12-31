import Hero from '@/components/Hero';
import LinkArrow from '@/components/ui/LinkArrow';
import TerminalBlock from '@/components/ui/TerminalBlock';
import { clients, owner, viewLabel, viewName, type ClientId, type ClientView } from '@/data/projects';
import { SITE_URL } from '@/lib/constants';
import s from './ClientOverview.module.css';

type Report = {
  id: string;
  project: ClientId;
  partner?: ClientId;
  kind: string;
  title: string;
  context: string;
  result: string;
  environment: string;
  limit: string;
  revision: string;
  source: string;
  more?: [string, string][];
};

type OverviewProps = {
  view: ClientView;
  warning: string;
  review: string;
  intro: string;
  reports: Report[];
};

function Clients({ view, reports }: OverviewProps) {
  return (
    <section id="projects" className={s.section}>
      <header>
        <h2 className="display">Clients</h2>
        <a href={`/${view}/roadmap/`}>Roadmap <LinkArrow direction="right" /></a>
        <a href={`/${view}/eips/`}>Browse EIPs <LinkArrow direction="right" /></a>
      </header>
      <div className={`${s.pair} ${s.clients}`}>
        {clients[view].map(p => (
          <article id={p.id} key={p.id}>
            <h3>
              <a href={'#' + p.id}>{p.layer === 'EL' ? 'Execution client' : 'Consensus client'}</a>
              <a href={p.repo}><code>{p.id}</code> <LinkArrow /></a>
            </h3>
            <p>{p.summary}</p>
            <dl>
              <div><dt>{view === 'cpp' ? 'Dependency' : 'Unsupported'}</dt><dd>{p.unsupported}</dd></div>
              <div><dt>{view === 'cpp' ? 'Open work' : 'Untested'}</dt><dd>{p.untested}</dd></div>
            </dl>
            <nav aria-label={p.name}>
              <a href={'#build-' + p.id}>Build <LinkArrow direction="down" /></a>
              <a href={p.capabilities}>Capabilities <LinkArrow /></a>
              <a href={p.limitations}>Limits <LinkArrow /></a>
              <a href={'#' + (reports.find(r => r.project === p.id || r.partner === p.id)?.id ?? 'evidence')}>
                Evidence <LinkArrow direction="down" />
              </a>
            </nav>
          </article>
        ))}
      </div>
    </section>
  );
}

function Evidence({ review, intro, reports }: OverviewProps) {
  return (
    <section className={s.section} id="evidence">
      <header>
        <h2 className="display">Evidence</h2>
        <span>Reviewed <time dateTime={review}>{review}</time></span>
      </header>
      <p>{intro}</p>
      {reports.map(r => {
        const p = owner(r.project);
        return (
          <article key={r.id} id={r.id} className={s.report}>
            <div>
              <span className="mono">{r.kind}</span>
              <a href={p.href}>{p.id}</a>
              {r.partner && <a href={owner(r.partner).href}>{r.partner}</a>}
            </div>
            <div>
              <h3>
                <a href={'#' + r.id} aria-label={`${r.title} report for ${p.id}${r.partner ? ' and ' + r.partner : ''}`}>
                  {r.title}
                </a>
              </h3>
              <p>{r.result}</p>
              <a href={r.source}>Report at {r.revision.slice(0, 8)} <LinkArrow /></a>
              {r.more?.map(([label, url]) => <a key={url} href={url}>{label} <LinkArrow /></a>)}
            </div>
            <div>
              <strong>{r.context}</strong>
              <p>{r.environment} {r.limit}</p>
            </div>
          </article>
        );
      })}
    </section>
  );
}

function Build({ view, warning }: OverviewProps) {
  return (
    <section id="getting-started" className={s.section}>
      <header><h2 className="display">Build from source</h2></header>
      <p className={s.warning}>{warning}</p>
      <div className={`${s.pair} ${s.builds}`}>
        {clients[view].map(p => (
          <article id={'build-' + p.id} key={p.id}>
            <h3><a href={p.build}>Build {p.id} <LinkArrow /></a></h3>
            <p>{p.requirements}</p>
            <p className={s.caution}>{warning}</p>
            <TerminalBlock commands={[{ comment: 'Run in ' + p.id, command: p.commands.join('\n') }]} />
          </article>
        ))}
      </div>
      <div id="repositories" className={s.resources}>
        <h3>Source repositories</h3>
        {clients[view].map(p => (
          <nav key={p.id} aria-label={p.id + ' resources'}>
            <a href={p.repo}>{p.id} <LinkArrow /></a>
            <a href={p.build}>Build <LinkArrow /></a>
            <a href={p.docs}>Docs <LinkArrow /></a>
            <a href={p.tests}>Tests <LinkArrow /></a>
            {p.license && <a href={p.license}>License <LinkArrow /></a>}
            <a href={p.issues}>Issues <LinkArrow /></a>
          </nav>
        ))}
      </div>
    </section>
  );
}

export default function ClientOverview(props: OverviewProps) {
  const { view } = props;
  const collection = {
    '@context': 'https://schema.org',
    '@type': 'CollectionPage',
    name: viewName[view],
    url: SITE_URL + view + '/',
    isPartOf: { '@id': SITE_URL + '#website' },
    hasPart: clients[view].map(p => ({
      '@type': 'SoftwareSourceCode',
      name: p.repoName,
      url: new URL(p.href, SITE_URL).href,
      description: p.summary,
      codeRepository: p.repo,
      programmingLanguage: viewLabel[view],
      license: p.license,
    })),
  };
  return (
    <main className="wrap home">
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(collection) }} />
      <Hero view={view} />
      <Clients {...props} />
      <Evidence {...props} />
      <Build {...props} />
    </main>
  );
}
