import Link from 'next/link';
import { Fragment, type CSSProperties } from 'react';
import SectionHeading from '@/components/ui/SectionHeading';
import { workBranch } from '@/lib/workDiagram';
import { roadmapLayer, roadmapStatusNames } from '@/lib/roadmap';
import type { openWorkByUpgrade } from '@/lib/filterEntries';
import styles from './OpenWork.module.css';

// Keep terms like “4-slot” together when balancing two lines.
function workTitle(title: string) {
  return title.split(/(\S+-\S+)/g).map((part, index) =>
    part.includes('-') ? <span key={index}>{part}</span> : part,
  );
}

export default function OpenWork({ phases, total }: ReturnType<typeof openWorkByUpgrade>) {
  if (!phases.length) return null;
  const tabs = phases.map(({ name }) => (name.length > 2 ? '2fr' : '1fr')).join(' ');
  return (
    <section id="open-work" className={styles.work}>
      <fieldset className={styles.phases} style={{ '--tabs': tabs } as CSSProperties}>
        <legend className="sr-only">Show open tracker entries by upgrade</legend>
        <header>
          <div className={styles.title}>
            <SectionHeading number="02" title="Open work" />
            <span className={styles.total}>
              {total}
              <span className="sr-only"> tracker entries not marked Complete</span>
            </span>
          </div>
          <Link href="/roadmap/#remaining-work">
            <span>
              All <span className={styles.extra}>remaining </span>work
            </span>
            <span aria-hidden="true">↗</span>
          </Link>
        </header>
        {phases.map(({ id, name, entries }, index) => (
          <Fragment key={id}>
            <input
              type="radio"
              name="open-upgrade"
              id={`show-${id}`}
              aria-controls={`work-${id}`}
              defaultChecked={index === 0}
              className="sr-only"
            />
            <label htmlFor={`show-${id}`}>
              {name}{' '}
              <span>
                {entries.length}
                <span className="sr-only"> entries</span>
              </span>
            </label>
            <ul id={`work-${id}`} aria-label={`${name} open entries`}>
              {entries.map((entry, index) => {
                const { left, span, path } = workBranch(index, entries.length);
                return (
                  <li
                    key={entry.id}
                    className={left ? styles.left : styles.right}
                    style={{ gridRowEnd: `span ${span}` }}
                  >
                    <Link href={`/eips/${entry.id}/`} data-status={entry.status}>
                      <span className={styles.name}>
                        {workTitle(entry.number ? (entry.strawmap?.item ?? entry.title) : entry.title)}
                      </span>
                      <span className={styles.meta}>
                        <span className={styles.layer}>{roadmapLayer(entry)}</span>
                        {roadmapStatusNames[entry.status]}
                        <span className={styles.arrow} aria-hidden="true">↗</span>
                      </span>
                      <svg aria-hidden="true" viewBox="0 -135 180 270" preserveAspectRatio="none">
                        <path vectorEffect="non-scaling-stroke" d={path} />
                      </svg>
                    </Link>
                  </li>
                );
              })}
            </ul>
          </Fragment>
        ))}
      </fieldset>
    </section>
  );
}
