import Link from 'next/link';
import { tracker } from '@/lib/pqai';
import Rich, { Headline } from './Rich';
import { Panel, Pic, SectionHead, Tabs } from './parts';
import { cx } from './cx';

const number = (i: number) => String(i + 1).padStart(2, '0');
const stageOf = (id: string) => tracker.tracks.find(track => track.id === id)?.stage ?? 0;

/** Sticky bar: numbered sections, with the one in view marked by Interactions.tsx. */
export function Bar() {
  return <div className={cx('bar')}><div className={cx('bar-in')}>
    <a className={cx('mark')} href="#top"><i /><b>PQAI Tracker</b></a>
    <nav className={cx('bar-nav')} aria-label="Sections" data-pq-nav="">
      {tracker.sections.map((section, i) => <a className={cx('btn')} href={`#${section.id}`} key={section.id}><small>{number(i)}</small>{section.nav}</a>)}
    </nav>
  </div></div>;
}

export function Hero() {
  return <>
    <p className={cx('back')}>
      <Link href="/">← ETH2030</Link><Link href="/pq-roadmap/">PQ notes</Link><Link href="/roadmap/">Roadmap</Link>
    </p>
    <header className={cx('hero')} data-pq-top="">
      <div className={cx('hero-text')}>
        <p className={cx('kicker')}>Ethereum · post-quantum + post-AI</p>
        <h1><Headline text={tracker.hero.title} /></h1>
        <p className={cx('dek')}><Rich text={tracker.hero.dek} /></p>
      </div>
      <div className={cx('hero-pic')}><Pic name="dial" eager /></div>
      <ol className={cx('index')} aria-label="On this page">
        {tracker.sections.map((section, i) => <li key={section.id}>
          <a href={`#${section.id}`}><b>{number(i)}</b><strong>{section.title}</strong><span>{section.line}</span></a>
        </li>)}
      </ol>
      <div className={cx('meta')}>
        <span>Snapshot {tracker.snapshot}</span><span>{tracker.tracks.length} tracks</span>
        <span>{tracker.linkCount} sources linked</span><span>Unofficial, compiled from public sources</span>
      </div>
    </header>
  </>;
}

/** Four plain questions, then what the change means for each kind of reader. */
export function Basics() {
  const { cards, source, personas } = tracker.basics;
  return <section id="basics">
    <SectionHead id="basics" title="The basics, [[in plain words]]" sub="Four questions, answered without jargon. Words with a dotted underline open a short explanation." />
    <div className={cx('qa')}>
      {cards.map((card, i) => <article className={cx('qcard')} key={card.q}>
        <span className={cx('qn')} aria-hidden="true">{i + 1}</span>
        <h3>{card.q}</h3>
        <p><Rich text={card.a} /></p>
      </article>)}
    </div>
    <p className={cx('fsrc')}><Rich text={source} /></p>
    <div className={cx('who')} data-pq-tabs="">
      <div className={cx('who-h')}><h3>What does it mean <em className={cx('hl')}>for me?</em></h3><p>Pick the line that fits you.</p></div>
      <Tabs label="Who you are" prefix="who" items={personas.map(({ id, label }) => ({ id, label }))} />
      {personas.map((persona, i) => <Panel prefix="who" id={persona.id} first={i === 0} className="who-panel" key={persona.id}>
        <ol className={cx('steps')}>
          {persona.points.map(point => <li key={point.lead}><b>{point.lead}</b><p><Rich text={point.text} /></p></li>)}
        </ol>
        <p className={cx('next')}>
          <span>Read next</span>
          {persona.tracks.map(track => <a className={cx('chip', `s${stageOf(track.id)}`)} href={`#t-${track.id}`} key={track.id}>{track.name}</a>)}
        </p>
      </Panel>)}
    </div>
  </section>;
}
