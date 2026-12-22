import Link from 'next/link';
import { Fragment } from 'react';
import SectionHeading from '@/components/ui/SectionHeading';
import { STATUS_META } from '@/data/eips';
import { roadmapLayer, roadmapStatusNames } from '@/lib/roadmap';
import type { openWorkByUpgrade } from '@/lib/filterEntries';
import styles from './OpenWork.module.css';

export default function OpenWork({ phases, total }: ReturnType<typeof openWorkByUpgrade>) {
  if (!phases.length) return null;
  return (
    <section id="open-work" className={styles.work}>
      <header>
        <SectionHeading number="02" title="Open work" />
        <p>{total} tracker entries not marked Complete</p>
        <Link href="/roadmap/#remaining-work">
          <span>
            All <span className={styles.extra}>remaining </span>work
          </span>{' '}
          <span aria-hidden="true">↗</span>
        </Link>
      </header>
      <fieldset className={styles.phases} style={{ gridTemplateColumns: `repeat(${phases.length}, 1fr)` }}>
        <legend className="sr-only">Show open tracker entries by upgrade</legend>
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
              {entries.map((entry) => (
                <li key={entry.id}>
                  <Link href={`/eips/${entry.id}/`} data-status={entry.status}>
                    <span className={styles.layer}>{roadmapLayer(entry)}</span>
                    <span className={styles.name}>
                      {entry.number ? (entry.strawmap?.item ?? entry.title) : entry.title}
                    </span>
                    <span className={styles.status} style={{ color: STATUS_META[entry.status].color }}>
                      {roadmapStatusNames[entry.status]}
                    </span>
                    <span className={styles.arrow} aria-hidden="true">
                      ↗
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </Fragment>
        ))}
      </fieldset>
    </section>
  );
}
