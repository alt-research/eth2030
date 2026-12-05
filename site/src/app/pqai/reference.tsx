import { tracker } from '@/lib/pqai';
import Rich, { Ext } from './Rich';
import { Figure, Fold, Pic, SectionHead } from './parts';
import { cx } from './cx';

/** The year's milestones; Interactions.tsx hides or shows each kind. */
export function Timeline() {
  const kinds = new Map(tracker.kinds.map(kind => [kind.id, kind]));
  return <section id="timeline">
    <SectionHead id="timeline" title="How 2026 [[got here]]" sub="From the first frame-transaction draft in January to an upgrade being cut down in December. Tap a kind to hide or show it." />
    <Figure kicker="The pace" title="Most of the year’s milestones came [[after August]]"
      dek="The milestones listed below, placed on the calendar. Ringed dots changed an upgrade’s scope or the target date."
      src="Source: the dated entries below. The list is this tracker’s selection, not a complete record.">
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
    <SectionHead id="library" title="What it [[adds up to]]" sub="Five conclusions drawn from the sources on this page, and how the stages and sources were handled." />
    <p className={cx('pnote')}>These are this tracker’s conclusions, not positions any team has stated.</p>
    <ol className={cx('an')}>
      {tracker.analysis.map((item, i) => <li key={item.title}>
        <span className={cx('an-n', 'hl')}>{String(i + 1).padStart(2, '0')}</span>
        <div><h3>{item.title}</h3><p><Rich text={item.text} /></p></div>
      </li>)}
    </ol>
    <Fold title="How this tracker was put together" note="The stage scale and the limits of the evidence" id="method">
      <div className={cx('tcols')}>
        <div>
          <h4>Stage scale</h4>
          <ol className={cx('stages')}>{tracker.stages.map((stage, i) => <li key={stage}><b className={cx(`s${i + 1}`)}>{i + 1}</b><span>{stage}</span></li>)}</ol>
        </div>
        <div><h4>Limits</h4><ul className={cx('open')}>{tracker.limits.map(text => <li key={text}>{text}</li>)}</ul></div>
      </div>
    </Fold>
    {tracker.corrections.length > 0 && <Fold title={`What changed on ${tracker.updated}`} note="Corrections after a check against primary sources" id="corrections">
      <ul className={cx('open')}>{tracker.corrections.map(text => <li key={text}><Rich text={text} /></li>)}</ul>
    </Fold>}
  </section>;
}

/** Every marked word on the page; Interactions.tsx reads the pop-up text from here. */
export function Glossary() {
  return <section id="glossary">
    <SectionHead id="glossary" title="The jargon, [[decoded]]" sub="Every dotted word on this page points here." />
    <dl className={cx('gloss')}>
      {tracker.glossary.map(term => <div id={`g-${term.id}`} key={term.id}><dt>{term.title}</dt><dd>{term.text}</dd></div>)}
    </dl>
  </section>;
}
