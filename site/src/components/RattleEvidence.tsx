import { type Evidence, reviewed, reportDate } from '@/data/evidence';
import { owner } from '@/data/projects';
import { projectLabels, references, reportsFor, unknown } from '@/lib/evidence';
import LinkArrow from './ui/LinkArrow';
import s from './RattleEvidence.module.css';

export function EvidenceLabel({ id, compact = false }: { id: string; compact?: boolean }) {
  const labels = projectLabels(id);
  if (!labels.length) return <span className={s.empty}>{unknown}</span>;
  return (
    <span className={s.labels}>
      {labels.map(({ name, kinds }) => (
        <span key={name}>
          {name}
          {!compact && <small>{kinds}</small>}
        </span>
      ))}
    </span>
  );
}

function Links({ links }: { links: [string, string][] }) {
  return (
    <div className={s.links}>
      {links.map(([label, href]) => (
        <a href={href} key={href} target="_blank" rel="noreferrer">
          {label} <LinkArrow />
        </a>
      ))}
    </div>
  );
}

function ReportBody({ record: r, showTitle = true }: { record: Evidence; showTitle?: boolean }) {
  const revision = r.source.split('/blob/')[1].slice(0, 8);
  return (
    <>
      <div>
        {showTitle && (
          <h3>
            <a href={'/rattle/#' + r.id}>{r.property}</a>
          </h3>
        )}
        <small>
          {r.kind === 'Observed on a devnet' && (
            <b>
              {r.visibility} {r.network}{' '}
            </b>
          )}
          {r.version}
        </small>
        <p>{r.result}</p>
        <Links links={[[`Report ${revision}`, r.source], ...(r.more ?? [])]} />
        <time className={s.date} dateTime={reportDate(r)}>
          Source dated {reportDate(r)}
        </time>
      </div>
      <div className={s.scope}>
        <p>
          {r.environment} {r.kind === 'Proved' && r.assumptions}
        </p>
        <p>
          {r.kind === 'Planned' && r.decision} {r.limit}
        </p>
      </div>
    </>
  );
}

function Report({ record: r }: { record: Evidence }) {
  const p = owner(r.project);
  return (
    <div className={s.report}>
      <div className={s.meta}>
        <span className="mono" data-kind={r.kind}>
          {r.kind}
        </span>
        <a href={p.href}>{p.repoName}</a>
        <span>
          {p.layer === 'EL' ? 'Execution layer' : p.layer === 'CL' ? 'Consensus layer' : 'Virtual machine'}
        </span>
      </div>
      <ReportBody record={r} />
    </div>
  );
}

export function ReportDisclosure({ record: r }: { record: Evidence }) {
  const p = owner(r.project);
  return (
    <details className={`disclosure ${s.entry}`}>
      <summary>
        <span className="mono" data-kind={r.kind}>
          {r.kind === 'Observed on a devnet' ? r.visibility + ' devnet' : r.kind}
        </span>
        <span>{r.property}</span>
      </summary>
      <div id={r.id} className={s.record}>
        <div className={s.permalink}>
          <a href={p.href}>{p.repoName} <LinkArrow direction="up" /></a>
          <a href={'#' + r.id}>Permalink</a>
        </div>
        <ReportBody record={r} showTitle={false} />
      </div>
    </details>
  );
}

export function SubjectReports({ id }: { id: string }) {
  const records = reportsFor(id);
  if (!records.length)
    return <p className={s.unknown}>{unknown} for this upgrade. See individual entries for project references.</p>;
  return (
    <div className={s.reports}>
      {records.map((r) => (
        <Report key={r.id} record={r} />
      ))}
    </div>
  );
}

export function EntryEvidence({ id }: { id: string }) {
  const refs = references(id);
  const related = reportsFor(id);
  return (
    <section className={s.detail}>
      <h2 className="display" id="rattle-evidence">
        Rattle evidence
      </h2>
      <p>
        Catalogue reviewed <time dateTime={reviewed}>28 December 2026</time>
      </p>
      {!refs.length && (
        <>
          <h3>{unknown}</h3>
          <p>We have no reviewed Rattle result for this entry. Support remains unknown.</p>
        </>
      )}
      {refs.map(({ project, kind, description, limit, links }) => (
        <div key={project + kind} className={s.reference}>
          <div className={s.meta}>
            <span className="mono" data-kind={kind}>
              {kind}
            </span>
            <a href={owner(project).href}>{owner(project).repoName}</a>
            <span>{owner(project).layer}</span>
          </div>
          <div>
            <p>{description}</p>
            <p>{limit}</p>
            <Links links={links} />
          </div>
        </div>
      ))}
      {!!related.length && (
        <>
          <h3>Related experiments</h3>
          <p>These results have a wider scope than this entry.</p>
          <SubjectReports id={id} />
        </>
      )}
      <a className="underline" href="/rattle/#projects">
        Explore the four projects <LinkArrow direction="right" />
      </a>
    </section>
  );
}
