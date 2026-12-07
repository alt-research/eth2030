import { tracker } from '@/lib/pqai';
import Rich, { Ext } from './Rich';
import { Figure, Fold, Pic, SectionHead } from './parts';
import { cx } from './cx';

/** The year's milestones; Interactions.tsx hides or shows each kind. */
export function Timeline() {
  const kinds = new Map(tracker.kinds.map(kind => [kind.id, kind]));
  return <section id="timeline">
    <SectionHead id="timeline" title="Timeline for 2026" sub="From the first frame-transaction draft in January to the cuts to Hegotá’s scope in December. Use the buttons to show or hide each kind." />
    <Figure kicker="Pace" title="Most milestones came after August"
      dek="The milestones below, on a calendar. A ring marks one that changed an upgrade’s scope or the target date."
      src="Source: the dated entries below. We picked these, so the list is not complete.">
      <Pic name="year" />
    </Figure>
    <div className={cx('filters')} role="group" aria-label="Show milestones by kind">
      {tracker.kinds.map(kind => <button type="button" className={cx('fbtn', kind.tone)} data-pq-kind={kind.id} aria-pressed="true" key={kind.id}>
        <b className={cx('kb')} aria-hidden="true">{kind.letter}</b>{kind.label}
      </button>)}
      <span className={cx('lnote')}>Shaded rows changed an upgrade’s scope or the target date</span>
    </div>
    <ol className={cx('rows', 'tl')}>
      {tracker.history.map(entry => {
        const kind = kinds.get(entry.kind);
        return <li className={cx(entry.highlight ? 'hi' : '')} data-pq-row={entry.kind} key={entry.date + entry.text}>
          <time>{entry.date}</time><b className={cx('kb', kind?.tone ?? '')} title={kind?.label}>{kind?.letter}</b>
          <div><h4>{entry.text} <Ext href={entry.url} className={cx('src')} label={`Source: ${entry.text}`}>source</Ext></h4></div>
        </li>;
      })}
    </ol>
  </section>;
}

/** The tracker's own reading of the evidence, with the method behind a fold. */
export function Library() {
  return <section id="library">
    <SectionHead id="library" title="Our reading of the evidence" sub="Five conclusions from the sources on this page, then how we assigned stages and handled sources." />
    <p className={cx('pnote')}>These are this tracker’s conclusions, not positions any team has stated.</p>
    <ol className={cx('an')}>
      {tracker.analysis.map((item, i) => <li key={item.title}>
        <span className={cx('an-n', 'hl')}>{String(i + 1).padStart(2, '0')}</span>
        <div><h3>{item.title}</h3><p><Rich text={item.text} /></p></div>
      </li>)}
    </ol>
    <Fold title="How we built this tracker" note="Stage scale and limits of the evidence" id="method">
      <div className={cx('tcols')}>
        <div>
          <h4>Stage scale</h4>
          <ol className={cx('stages')}>{tracker.stages.map((stage, i) => <li key={stage}><b className={cx(`s${i + 1}`)}>{i + 1}</b><span>{stage}</span></li>)}</ol>
        </div>
        <div><h4>Limits</h4><ul className={cx('open')}>{tracker.limits.map(text => <li key={text}>{text}</li>)}</ul></div>
      </div>
    </Fold>
    {tracker.corrections.length > 0 && <Fold title={`What changed after the ${tracker.snapshot} snapshot`} note={`Corrections and additions from primary sources, to ${tracker.updated}`} id="corrections">
      <ul className={cx('open')}>{tracker.corrections.map(text => <li key={text}><Rich text={text} /></li>)}</ul>
    </Fold>}
  </section>;
}

/** Every marked word on the page; Interactions.tsx reads the pop-up text from here. */
export function Glossary() {
  return <section id="glossary">
    <SectionHead id="glossary" title="Glossary" sub="Definitions for every underlined term on this page." />
    <dl className={cx('gloss')}>
      {tracker.glossary.map(term => <div id={`g-${term.id}`} key={term.id}><dt>{term.title}</dt><dd>{term.text}</dd></div>)}
    </dl>
  </section>;
}
