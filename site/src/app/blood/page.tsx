import Hero from '@/components/Hero';
import LinkArrow from '@/components/ui/LinkArrow';
import TerminalBlock from '@/components/ui/TerminalBlock';
import { bloodProjects, bloodWarning, owner } from '@/data/projects';
import { bloodEvidence, bloodReview } from '@/data/bloodEvidence';
import { SITE_URL } from '@/lib/constants';
import { overviewMetadata } from '@/lib/metadata';
import s from './blood.module.css';

export const metadata = overviewMetadata('blood');
const collection = {
  '@context': 'https://schema.org',
  '@type': 'CollectionPage',
  name: 'ETH2030 Blood',
  url: SITE_URL + 'blood/',
  isPartOf: { '@id': SITE_URL + '#website' },
  hasPart: bloodProjects.map(p => ({
    '@type': 'SoftwareSourceCode',
    name: p.repoName,
    url: new URL(p.href, SITE_URL).href,
    description: p.summary,
    codeRepository: p.repo,
    programmingLanguage: 'Blood',
    license: p.license,
  })),
};

function Clients() {
  return (
    <section id="projects" className={s.section}>
      <header>
        <h2 className="display">Clients</h2>
        <a href="/blood/roadmap/">Roadmap <LinkArrow direction="right" /></a>
        <a href="/blood/eips/">Browse EIPs <LinkArrow direction="right" /></a>
      </header>
      <div className={`${s.pair} ${s.clients}`}>
        {bloodProjects.map(p => (
          <article id={p.id} key={p.id}>
            <h3>
              <a href={'#' + p.id}>{p.layer === 'EL' ? 'Execution client' : 'Consensus client'}</a>
              <a href={p.repo}><code>{p.id}</code> <LinkArrow /></a>
            </h3>
            <p>{p.summary}</p>
            <dl>
              <div><dt>Unsupported</dt><dd>{p.unsupported}</dd></div>
              <div><dt>Untested</dt><dd>{p.untested}</dd></div>
            </dl>
            <nav aria-label={p.name}>
              <a href={'#build-' + p.id}>Build <LinkArrow direction="down" /></a>
              <a href={p.capabilities}>Capabilities <LinkArrow /></a>
              <a href={p.limitations}>Limits <LinkArrow /></a>
              <a href={'#' + (bloodEvidence.find(r => r.project === p.id)?.id ?? 'evidence')}>
                Evidence <LinkArrow direction="down" />
              </a>
            </nav>
          </article>
        ))}
      </div>
    </section>
  );
}

function Evidence() {
  return (
    <section className={s.section} id="evidence">
      <header>
        <h2 className="display">Evidence</h2>
        <span>Reviewed <time dateTime={bloodReview}>{bloodReview}</time></span>
      </header>
      <p>Each report covers one Blood client. The network runs below used different client pairings.</p>
      {bloodEvidence.map(r => {
        const p = owner(r.project);
        return (
          <article key={r.id} id={r.id} className={s.report}>
            <div>
              <span className="mono">{r.kind === 'Tested' ? 'Test suite' : r.visibility + ' network'}</span>
              <a href={p.href}>{p.id}</a>
            </div>
            <div>
              <h3>
                <a href={'#' + r.id} aria-label={`${r.kind === 'Tested' ? r.property : r.network} report for ${p.id}`}>
                  {r.kind === 'Tested' ? r.property : r.network}
                </a>
              </h3>
              <p>{r.result}</p>
              <a href={r.source}>Report at {r.revision.slice(0, 8)} <LinkArrow /></a>
              {r.more?.map(([label, url]) => <a key={url} href={url}>{label} <LinkArrow /></a>)}
            </div>
            <div>
              <strong>{r.kind === 'Tested' ? r.version : r.date ?? r.property}</strong>
              <p>{r.environment} {r.limit}</p>
            </div>
          </article>
        );
      })}
    </section>
  );
}

function Build() {
  return (
    <section id="getting-started" className={s.section}>
      <header><h2 className="display">Build from source</h2></header>
      <p className={s.warning}>{bloodWarning}</p>
      <div className={`${s.pair} ${s.builds}`}>
        {bloodProjects.map(p => (
          <article id={'build-' + p.id} key={p.id}>
            <h3><a href={p.build}>Build {p.id} <LinkArrow /></a></h3>
            <p>{p.requirements}</p>
            <p className={s.caution}>{bloodWarning}</p>
            <TerminalBlock commands={[{ comment: 'Run in ' + p.id, command: p.commands.join('\n') }]} />
          </article>
        ))}
      </div>
      <div id="repositories" className={s.resources}>
        <h3>Source repositories</h3>
        {bloodProjects.map(p => (
          <nav key={p.id} aria-label={p.id + ' resources'}>
            <a href={p.repo}>{p.id} <LinkArrow /></a>
            <a href={p.build}>Build <LinkArrow /></a>
            <a href={p.docs}>Docs <LinkArrow /></a>
            <a href={p.tests}>Tests <LinkArrow /></a>
            <a href={p.license}>License <LinkArrow /></a>
            <a href={p.issues}>Issues <LinkArrow /></a>
          </nav>
        ))}
      </div>
    </section>
  );
}

export default function Blood() {
  return (
    <main className="wrap home">
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(collection) }} />
      <Hero view="blood" />
      <Clients />
      <Evidence />
      <Build />
    </main>
  );
}
