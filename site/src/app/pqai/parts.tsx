import type { CSSProperties, ReactNode } from 'react';
import { tracker, type Chart, type FigureName } from '@/lib/pqai';
import Rich, { Headline } from './Rich';
import { cx } from './cx';

const STAGES = tracker.stages.length;

/** Numbered section heading: a row of squares marks which of the sections this is. */
export function SectionHead({ id, title, sub }: { id: string; title: string; sub?: string }) {
  const at = tracker.sections.findIndex(section => section.id === id);
  return <div className={cx('sh')}>
    <div className={cx('kicker')}>
      <span className={cx('sq')} aria-hidden="true">{tracker.sections.map((section, i) => <i key={section.id} className={cx(i === at ? 'on' : '')} />)}</span>
      {String(at + 1).padStart(2, '0')} · {tracker.sections[at].title}
    </div>
    <h2><Headline text={title} /></h2>
    {sub && <p className={cx('sub')}>{sub}</p>}
  </div>;
}

/** Small heading with a right-aligned note. */
export function BlockHead({ title, note }: { title: string; note: string }) {
  return <div className={cx('bh')}><span>{title}</span><span>{note}</span></div>;
}

/** Six segments, lit up to the track's stage. */
export function Meter({ stage }: { stage: number }) {
  return <span className={cx('meter')} aria-hidden="true">
    {Array.from({ length: STAGES }, (_, i) => <i key={i} className={cx(i < stage ? 'on' : '', i < stage ? `s${i + 1}` : '')} />)}
  </span>;
}

export function Figure({ kicker, title, dek, src, children }: { kicker: string; title: string; dek: string; src: string; children: ReactNode }) {
  return <figure className={cx('fig')}>
    <div className={cx('kicker')}>{kicker}</div>
    <h3><Headline text={title} /></h3>
    <p className={cx('fdek')}>{dek}</p>
    {children}
    <figcaption className={cx('fsrc')}><Rich text={src} /></figcaption>
  </figure>;
}

/** A drawn figure from public/pqai, with its phone layout where one exists. */
export function Pic({ name, eager }: { name: FigureName; eager?: boolean }) {
  const { alt, wide, narrow } = tracker.figures[name];
  const loading = eager ? 'eager' : 'lazy';
  return <div className={cx('pic')}>
    <img className={cx(narrow ? 'pw' : '')} src={`/pqai/${name}.svg`} alt={alt} width={wide.width} height={wide.height} loading={loading} decoding="async" />
    {narrow && <img className={cx('pn')} src={`/pqai/${name}-narrow.svg`} alt={alt} width={narrow.width} height={narrow.height} loading="lazy" decoding="async" />}
  </div>;
}

/** Horizontal bars; a ranged bar fades from its low to its high value. */
export function Bars({ chart }: { chart: Chart }) {
  const scale = (value: number) => (value / chart.max).toFixed(4);
  const style = chart.ref === undefined ? undefined : { '--ref': scale(chart.ref) } as CSSProperties;
  return <div className={cx('bars', chart.ref === undefined ? '' : 'ref')} data-pq-anim="" style={style}>
    {chart.rows.map((row, i) => {
      const ranged = row.low !== row.high;
      const fill = { '--w': scale(row.high), ...(ranged ? { '--lo': `${(row.low / row.high * 100).toFixed(1)}%` } : {}) } as CSSProperties;
      return <div className={cx('brow', row.tone, row.em ? 'em' : '')} key={row.name}>
        <div className={cx('bl')}><b>{row.name}</b><span>{row.note}</span></div>
        <div className={cx('bt')}>
          {i === 0 && chart.refLabel && <span className={cx('reflabel')}>{chart.refLabel}</span>}
          <span className={cx('bfill', ranged ? 'range' : '')} style={fill} />
          <span className={cx('bv')}>{row.label}</span>
        </div>
      </div>;
    })}
  </div>;
}

export interface TabItem { id: string; label: string }

/** Tab buttons; Interactions.tsx switches panels. The first tab starts selected. */
export function Tabs({ label, prefix, items }: { label: string; prefix: string; items: TabItem[] }) {
  return <div className={cx('tabs')} role="tablist" aria-label={label}>
    {items.map((item, i) => <button type="button" role="tab" className={cx('tab')} key={item.id} id={`${prefix}-tab-${item.id}`}
      data-pq-tab={item.id} aria-controls={`${prefix}-${item.id}`} aria-selected={i === 0} tabIndex={i === 0 ? 0 : -1}>
      {item.label}
    </button>)}
  </div>;
}

export function Panel({ prefix, id, first, className, children }: { prefix: string; id: string; first?: boolean; className: string; children: ReactNode }) {
  return <div className={cx(className)} role="tabpanel" id={`${prefix}-${id}`} data-pq-panel={id} aria-labelledby={`${prefix}-tab-${id}`} hidden={!first}>{children}</div>;
}

/** A section that opens on demand. */
export function Fold({ title, note, id, open, children }: { title: string; note: string; id?: string; open?: boolean; children: ReactNode }) {
  return <details className={cx('fold')} id={id} open={open}>
    <summary><b>{title}</b><small>{note}</small><span className={cx('chev')} aria-hidden="true">▾</span></summary>
    <div className={cx('fold-in')}>{children}</div>
  </details>;
}
