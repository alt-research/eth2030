import type { Metadata } from 'next';
import type { ReactNode } from 'react';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { THEME_INIT } from '@/lib/pqai';
import { chainsData, GRADE_LABEL, rankedChains, VERDICT_LABEL, type Chain, type Stage } from '@/lib/pqai-chains';
import Interactions from '../../Interactions';
import { ThemeButton } from '../../intro';
import { Ext } from '../../Rich';
import { StageCells } from '../../chains';
import { cx } from '../../cx';

const STEPS = chainsData.stages.length;
const find = (id: string) => chainsData.chains.find(chain => chain.id === id);
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
/** Stored dates are ISO (2026-12-03); the page shows them as people write them (3 Dec 2026). */
const day = (iso: string) => {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso);
  return m ? `${Number(m[3])} ${MONTHS[Number(m[2]) - 1]} ${m[1]}` : iso;
};
/** "Cosmos (SDK / CometBFT and the Cosmos Hub)" becomes "Cosmos" in the bar. */
const shortName = (name: string) => name.replace(/\s*\(.*\)\s*$/, '');

export function generateStaticParams() {
  return chainsData.chains.map(chain => ({ id: chain.id }));
}

export async function generateMetadata({ params }: { params: Promise<{ id: string }> }): Promise<Metadata> {
  const chain = find((await params).id);
  if (!chain) return {};
  const title = `${chain.name}: post-quantum status — PQAI Tracker`;
  return { title, description: chain.headline, openGraph: { title, description: chain.headline } };
}

/** One side of the chain's progress: the meter, the stage name and what it means here. */
function Side({ name, side }: { name: string; side: Stage }) {
  return <div className={cx('cp-side')}>
    <div className={cx('llabel')}>{name}</div>
    <div className={cx('cp-meter')}>{side.stage === null
      ? <b>Not applicable</b>
      : <><StageCells stage={side.stage} /><b>{side.stage ? `Stage ${side.stage} of ${STEPS}` : 'Nothing public yet'}</b></>}</div>
    {side.stage !== null && <p className={cx('sname')}>{side.label}</p>}
    <p className={cx('cp-detail')}>{side.detail}</p>
  </div>;
}

const Block = ({ title, children }: { title: string; children: ReactNode }) =>
  <section className={cx('cp-block')}><h2>{title}</h2>{children}</section>;

/** A dated list: date, an optional chip, the text and its source. */
function Dates({ rows }: { rows: { date: string; text: string; url: string; chip?: string; tone?: string }[] }) {
  return <ol className={cx('rows', 'tl')}>
    {rows.map(row => <li key={row.date + row.text}>
      <time>{row.date ? day(row.date) : 'Undated'}</time><span className={cx('kb', 'hollow')} aria-hidden="true" />
      <div><h4>{row.text} {row.url && <Ext href={row.url} className={cx('src')} label={`Source: ${row.text}`}>source</Ext>}</h4>
        {row.chip && <p><span className={cx('cp-chip', row.tone ?? '')}>{row.chip}</span></p>}</div>
    </li>)}
  </ol>;
}

export default async function ChainPage({ params }: { params: Promise<{ id: string }> }) {
  const chain = find((await params).id);
  if (!chain) notFound();
  const at = rankedChains.findIndex(c => c.id === chain.id);
  const prev = rankedChains[at - 1];
  const next = rankedChains[at + 1];
  const readOnX = chain.x.some(acct => acct.read === 'x' || acct.read === 'mirror');
  return <div className={cx('page')} data-pq-root="" data-pq-chain={chain.id} suppressHydrationWarning>
    <div hidden dangerouslySetInnerHTML={{ __html: THEME_INIT }} />
    <div className={cx('bar')}><div className={cx('bar-in')}>
      <Link className={cx('mark')} href="/pqai/"><i /><b>PQAI Tracker</b></Link>
      <nav className={cx('bar-nav')} aria-label="Chains">
        <Link className={cx('btn')} href="/pqai/#chains">All chains</Link>
        {prev && <Link className={cx('btn')} href={`/pqai/chains/${prev.id}/`}>← {shortName(prev.name)}</Link>}
        {next && <Link className={cx('btn')} href={`/pqai/chains/${next.id}/`}>{shortName(next.name)} →</Link>}
      </nav>
      <ThemeButton />
    </div></div>
    <div className={cx('wrap')} id="top">
      <p className={cx('back')}><Link href="/pqai/">← Ethereum tracker</Link><Link href="/pqai/#chains">Other chains</Link></p>
      <header className={cx('cp-hero')} data-pq-top="">
        <p className={cx('kicker')}>Other chains · {chain.kind} · post-quantum status</p>
        <h1>{chain.name}</h1>
        <p className={cx('dek')}>{chain.headline}</p>
        <div className={cx('cp-sides')}>
          <Side name="User accounts" side={chain.accounts} />
          <Side name="Consensus" side={chain.consensus} />
        </div>
        <p className={cx('meta')}>
          <span>Checked {chainsData.checked}</span>
          <span>{chain.latest.length} dated sources</span>
          <span>{readOnX ? 'X posts read first-hand' : 'X posts not read first-hand'}</span>
          <span>Unofficial, compiled from public sources</span>
        </p>
      </header>
      <main className={cx('cp-main')}>
        {chain.overview && <Block title="Summary"><p className={cx('cp-text')}>{chain.overview}</p></Block>}
        {!!chain.phases?.length && <Block title="Roadmap">
          <ol className={cx('cp-phases')}>{chain.phases.map(phase => <li key={phase.name}>
            <div className={cx('cp-ph-top')}><b>{phase.name}</b><span className={cx('cp-chip')}>{phase.status}</span>{phase.date && <time>{day(phase.date)}</time>}</div>
            <p>{phase.detail} {phase.url && <Ext href={phase.url} className={cx('src')}>source</Ext>}</p>
          </li>)}</ol>
        </Block>}
        <Block title="Latest">
          <Dates rows={chain.latest.map(e => ({ ...e, chip: GRADE_LABEL[e.grade], tone: e.grade === 'primary' ? 'ok' : e.grade === 'snippet' ? 'warn' : 'mid' }))} />
        </Block>
        {!!chain.next.length && <Block title="Next">
          <Dates rows={chain.next.map(e => ({ ...e, chip: e.set_by ? `Set by ${e.set_by}` : undefined }))} />
        </Block>}
        {!!chain.technical?.length && <Block title="Technical details">
          <dl className={cx('cp-tech')}>{chain.technical.map(t => <div key={t.topic}><dt>{t.topic}</dt>
            <dd>{t.detail} {t.url && <Ext href={t.url} className={cx('src')}>source</Ext>}</dd></div>)}</dl>
        </Block>}
        {!!chain.claims.length && <Block title="Claims checked">
          <ul className={cx('cp-claims')}>{chain.claims.map(c => <li key={c.claim}>
            <span className={cx('cp-chip', c.verdict === 'confirmed' ? 'ok' : c.verdict === 'false' ? 'warn' : 'mid')}>{VERDICT_LABEL[c.verdict]}</span>
            <p>{c.claim} {c.url && <Ext href={c.url} className={cx('src')}>source</Ext>}{c.note && <small className={cx('cp-why')}>{c.note}</small>}</p>
          </li>)}</ul>
        </Block>}
        <Block title="Official X accounts">
          <p className={cx('cp-note')}>X blocks scripts, and a browser that is not signed in shows only an account’s latest few posts. Each account below says how its posts were read: “Read on X” means opened on x.com, “via press” means quoted in an article we opened, and “not read” means neither.</p>
          <ul className={cx('cp-x')}>{chain.x.map(acct => <li key={acct.handle}>
            <div><Ext href={`https://x.com/${acct.handle.replace(/^@/, '')}`}><b>{acct.handle}</b></Ext><small>Confirmed as official via {acct.found_via}</small></div>
            <span className={cx('cp-chip', acct.read === 'x' || acct.read === 'mirror' ? 'ok' : acct.read === 'not read' ? 'warn' : 'mid')}>{acct.read === 'x' ? 'Read on X' : acct.read === 'mirror' ? 'Read via mirror' : acct.read === 'press' ? 'Via press' : acct.read === 'snippet' ? 'Search snippets only' : 'Not read'}</span>
            {!!acct.posts.length && <ul className={cx('open')}>{acct.posts.map(post => <li key={post.url + post.date}>
              {day(post.date)} · {post.summary} <Ext href={post.url} className={cx('src')}>post</Ext> <small>({post.read})</small></li>)}</ul>}
          </li>)}</ul>
        </Block>
        {!!chain.open.length && <Block title="Open questions"><ul className={cx('open')}>{chain.open.map(q => <li key={q}>{q}</li>)}</ul></Block>}
        <Block title="How we keep this page current">
          <p className={cx('cp-note')}>A local script checks these sources every six hours and flags new items about post-quantum work. We then check them and update the page by hand.</p>
          {!!chain.watch?.length && <><h3 className={cx('cp-h3')}>Recently picked up</h3>
            <ul className={cx('open')}>{chain.watch.map(w => <li key={w.url}>{day(w.date)} · <Ext href={w.url}>{w.title}</Ext></li>)}</ul></>}
          <h3 className={cx('cp-h3')}>Sources watched</h3>
          <ul className={cx('cp-feeds')}>{chain.feeds.map(f => <li key={f.url}><span className={cx('lk')}>{f.type}</span>
            {f.url.startsWith('http') ? <Ext href={f.url}>{f.url.replace(/^https?:\/\/(www\.)?/, '')}</Ext> : <span>{f.url}</span>}
            {f.note && <small>{f.note}</small>}</li>)}</ul>
        </Block>
      </main>
      <footer className={cx('foot')}>
        <p>PQAI Tracker · {chain.name} · checked {chainsData.checked} · independent and unofficial. Source grades: primary source, read on X, via press, or search snippet only. Stages are our classification, not the chain’s.</p>
      </footer>
    </div>
    <Interactions />
  </div>;
}
