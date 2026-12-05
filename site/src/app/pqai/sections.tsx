import Link from 'next/link';
import { siteEntry, tracker, TONES, type Track } from '@/lib/pqai';
import Rich, { Ext } from './Rich';
import { BlockHead, Figure, Meter, Pic, SectionHead } from './parts';
import { cx } from './cx';

const STAGES = tracker.stages.length;
const TrackChip = ({ track, tone = '' }: { track: Track; tone?: string }) =>
  <a className={cx('chip', tone)} href={`#t-${track.id}`} title={track.name}>{track.code}</a>;

/** Every track placed on the six-stage scale. */
function Cover() {
  return <figure className={cx('cover')} aria-label="Where each track sits on the six-stage scale">
    <ol className={cx('lane')}>
      {tracker.stages.map((name, i) => {
        const stage = i + 1;
        const here = tracker.tracks.filter(track => track.stage === stage);
        return <li className={cx('stop', `s${stage}`, here.length ? '' : 'empty', stage === STAGES ? 'goal' : '')} key={name}>
          <div className={cx('chips')}>
            {here.map(track => <TrackChip track={track} key={track.id} />)}
            {!here.length && <span className={cx('chip', 'none')}>{stage === STAGES ? 'nothing yet' : 'none'}</span>}
          </div>
          <span className={cx('node')} aria-hidden="true" />
          <b>{stage}</b><span className={cx('sl')}>{name}</span>
        </li>;
      })}
    </ol>
    <p className={cx('cover-note')}>
      <span>Ongoing work with no upgrade stage</span>
      {tracker.tracks.filter(track => track.stage === 0).map(track => <TrackChip track={track} tone="s0" key={track.id} />)}
    </p>
    <figcaption className={cx('banner')}>
      <strong>Nothing post-quantum is live on mainnet.</strong>
      <span>One track is scheduled in an upgrade, three run on test networks with several clients, and the rest are prototypes or drafts.</span>
    </figcaption>
  </figure>;
}

export function Now() {
  return <section id="now">
    <SectionHead id="now" title="Nothing is live yet, and one track is scheduled" sub="Each track sits on a six-stage scale from research to mainnet. Select a label to jump to its card." />
    <Cover />
    <BlockHead title="In brief" note="the month before the snapshot" />
    <div className={cx('ledger')}>
      {tracker.brief.map(card => <article className={cx('lcard', card.tone)} key={card.label}>
        <div className={cx('llabel')}>{card.label}</div>
        <h3>{card.headline}</h3>
        <p><Rich text={card.text} /></p>
      </article>)}
    </div>
    <Figure kicker="Target dates" title="The Foundation now backs the end of 2027, and its 2029 deadline still stands" dek="Where each post-quantum date falls. Filled dots are the Foundation’s dates and ringed ones are proposals."
      src={`Sources: the [EF on X](${tracker.links.efX}) for the end-2027 goal, the EF blog of [7 Sep](${tracker.links.efSep}) and [23 Nov](${tracker.links.efBlog}) for the December 2029 deadline and its January review, [Cointelegraph](${tracker.links.devcon}) for Drake’s Devcon 8 remarks, and [pqai27](${tracker.links.pqai27}) for the 2027 proposal.`}>
      <Pic name="target" />
    </Figure>
    <BlockHead title="What to watch next" note="the 8 weeks after the snapshot" />
    <ol className={cx('rows')}>
      {tracker.calendar.map(item => <li key={item.title}>
        <time>{item.date}</time><span className={cx('kb', 'hollow')} aria-hidden="true" />
        <div><h4><Ext href={item.url}>{item.title}</Ext></h4><p><Rich text={item.text} /></p></div>
      </li>)}
    </ol>
  </section>;
}

/** One workstream: the plain summary up front, the dated record behind a fold. */
function TrackCard({ track, n }: { track: Track; n: string }) {
  const own = siteEntry[track.id];
  return <article className={cx('tk', `s${track.stage}`)} id={`t-${track.id}`} data-pq-track="" data-pq-group={track.group} data-pq-anim="">
    <header className={cx('tk-top')}>
      <span className={cx('tk-n')} aria-hidden="true">{n}</span>
      <div className={cx('tk-title')}>
        <div className={cx('llabel')}>{track.layer}<span className={cx('code')}>{track.code}</span></div>
        <h3>{track.name}</h3>
      </div>
      <div className={cx('tk-stage')}>
        <Meter stage={track.stage} />
        <div className={cx('sname')}>{track.stage ? <>Stage {track.stage} of {STAGES} <span>· {track.stageLabel}</span></> : track.stageLabel}</div>
      </div>
    </header>
    <p className={cx('tk-plain')}><Rich text={track.plain} /></p>
    <div className={cx('tk-cols')}>
      <div>
        <h4>Its parts</h4>
        <ol className={cx('parts')}>
          {track.items.map((item, k) => <li key={item.label}>
            <span className={cx('pnum')}>{n}.{k + 1}</span><span className={cx('pt')}>{item.label}</span><span className={cx('st', item.tone)}>{item.status}</span>
          </li>)}
        </ol>
      </div>
      <div>
        <h4>Why it matters</h4><p><Rich text={track.why} /></p>
        <h4>What comes next</h4><p>{track.next}</p>
        <h4>Where to follow it</h4><p><a href={`#l-${track.links.group}`}>All {track.links.count} links for this track</a></p>
      </div>
    </div>
    <details className={cx('more')} data-pq-record="">
      <summary><span className={cx('btn')}>
        <span className={cx('when-closed')}>See the full record</span><span className={cx('when-open')}>Hide the full record</span>
        <span className={cx('chev')} aria-hidden="true">▾</span>
      </span></summary>
      <div className={cx('tcols')}>
        <div>
          <h4>In technical terms</h4>
          <p><Rich text={track.summary} /></p>
          <p><Rich text={track.what} /></p>
          <h4>Open questions</h4>
          <ul className={cx('open')}>{track.open.map(text => <li key={text}><Rich text={text} /></li>)}</ul>
        </div>
        <div>
          <h4>Latest</h4>
          <ol className={cx('log')}>{track.latest.map(entry => <li key={entry.date + entry.text}><time>{entry.date}</time><p><Rich text={entry.text} /></p></li>)}</ol>
        </div>
      </div>
      <div className={cx('evi')}>
        <span className={cx('llabel')}>Evidence</span>
        {track.evidence.map(link => <Ext href={link.url} className={cx('ev')} key={link.url}>{link.label}</Ext>)}
        {own && <Link href={own.href} className={cx('sitechip')}>{own.label}</Link>}
      </div>
    </details>
  </article>;
}

export function Tracks() {
  const { partTones, statusWords, groups, tracks } = tracker;
  const total = TONES.reduce((sum, tone) => sum + partTones[tone], 0);
  return <section id="tracks">
    <SectionHead id="tracks" title="The eight tracks" sub="Each card says what the work is, how far it has got and what comes next. Open the full record for technical detail and dated sources." />
    <Figure kicker="What changes" title="What gets replaced at each layer"
      dek="Each layer swaps a scheme a quantum computer could break for a hash-based one. The squares show how far each replacement has got."
      src="Source: the track records below. KZG is the commitment scheme blobs use at the snapshot.">
      <Pic name="swap" />
    </Figure>
    <div className={cx('overall')}>
      <div className={cx('ov-h')}><b>{total} parts tracked</b> across the eight workstreams, three per card</div>
      <div className={cx('pills')} aria-hidden="true">
        {TONES.flatMap(tone => Array.from({ length: partTones[tone] }, (_, i) => <i className={cx(tone)} key={tone + i} />))}
      </div>
      <ul className={cx('plegend')}>{TONES.map(tone => <li className={cx(tone)} key={tone}><i />{statusWords[tone]} ({partTones[tone]})</li>)}</ul>
    </div>
    <div className={cx('filters')} role="group" aria-label="Show tracks by stage">
      <button type="button" className={cx('fbtn')} data-pq-filter="all" aria-pressed="true">All<span>{tracks.length}</span></button>
      {groups.map(group => <button type="button" className={cx('fbtn')} data-pq-filter={group.id} aria-pressed="false" key={group.id}>{group.label}<span>{group.count}</span></button>)}
      <button type="button" className={cx('btn')} data-pq-toggle-all="" aria-pressed="false" hidden>Open all records</button>
    </div>
    {tracks.map((track, i) => <TrackCard track={track} n={String(i + 1).padStart(2, '0')} key={track.id} />)}
    <p className={cx('none')} data-pq-none="" hidden>No track in this group.</p>
  </section>;
}
