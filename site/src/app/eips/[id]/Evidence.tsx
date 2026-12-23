import { Fragment, type ReactNode } from 'react';
import { GITHUB_URL } from '@/lib/constants';
import { developmentSnapshot } from '@/lib/data';
import { fileRole, sourceReference } from '@/lib/entryFiles';
import type { EipEntry } from '@/data/eips';
import LinkArrow from '@/components/ui/LinkArrow';
import CopyButton from '@/components/ui/CopyButton';
import styles from './entry.module.css';

// Prefer a line break at a separator without adding a space to a copied identifier.
export function breakable(value: string) {
  return value.split(/(?<=[/_])(?=\w)/).map((part, index) => (
    <Fragment key={index}>
      {index > 0 && <wbr />}
      {part}
    </Fragment>
  ));
}

function Preview({ items, limit, label }: { items: ReactNode[]; limit: number; label: string }) {
  // Never hide just one line behind a disclosure.
  if (items.length <= limit + 1) return <ul>{items}</ul>;
  return (
    <>
      <ul>{items.slice(0, limit)}</ul>
      <details className={styles.more}>
        <summary>
          <span>
            Show {items.length - limit} more {label}
          </span>
          <span>Show fewer {label}</span>
        </summary>
        <ul>{items.slice(limit)}</ul>
      </details>
    </>
  );
}

export function Review({ entry }: { entry: EipEntry }) {
  return (
    <>
      {(['gaps', 'implemented'] as const).map((key) => {
        const items = entry[key];
        if (!items?.length) return null;
        const gaps = key === 'gaps';
        return (
          <section className={styles[key]} key={key} aria-labelledby={key}>
            <header className={styles.subhead}>
              <h2 className="display" id={key}>
                {gaps ? 'Known gaps' : entry.hegotaSource ? 'Tested prototype' : 'Implemented'}
              </h2>
              <span>{items.length}</span>
              {gaps && entry.priority && <b>Priority {entry.priority}</b>}
            </header>
            <Preview
              limit={gaps ? 1 : 2}
              label={gaps ? 'gaps' : 'items'}
              items={items.map((item) => (
                <li key={item}>
                  <svg
                    viewBox="0 0 18 18"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    aria-hidden="true"
                  >
                    {gaps ? (
                      <path d="M9 1 17 9 9 17 1 9Z M9 5V10M9 11.5V13.5" />
                    ) : (
                      <path d="M1 9 6.5 14.5 17 4" />
                    )}
                  </svg>
                  <span>{/\S{25}/.test(item) ? breakable(item) : item}</span>
                </li>
              ))}
            />
          </section>
        );
      })}
    </>
  );
}

function FileRow({ file }: { file: string }) {
  const ref = sourceReference(file);
  return (
    <li className={styles.file}>
      <a
        href={`${GITHUB_URL}/${ref.destination}`}
        target="_blank"
        rel="noreferrer"
        title={ref.pattern ? 'Open the containing directory on GitHub' : 'Open on GitHub'}
      >
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
          {ref.folder || ref.pattern ? (
            <path d="M1 17V3H8L11 6H19V17ZM1 8H19" />
          ) : (
            <path d="M3 1H12L17 6V19H3ZM12 1V6H17M6 10H14M6 14H11" />
          )}
        </svg>
        <span className={styles.subject}>
          {fileRole(file)}
          <code>
            {breakable(ref.directory)}
            <b>{breakable(ref.name)}</b>
          </code>
        </span>
        {ref.pattern && <span className="sr-only">Open containing directory</span>}
        <LinkArrow />
      </a>
      <CopyButton compact text={ref.path} className={styles.copy} />
    </li>
  );
}

export function Code({ entry }: { entry: EipEntry }) {
  const { implementation, tests } = entry;
  const companion = entry.layer === 'CL' && !!entry.verification?.length;
  return (
    <section className={styles.code}>
      <header className={styles.subhead}>
        <h2 className="display">Code &amp; tests</h2>
        {!!(implementation.length || tests.length) && (
          <a href={`${GITHUB_URL}/tree/master/pkg`} target="_blank" rel="noreferrer">
            GitHub <LinkArrow />
          </a>
        )}
      </header>
      {!implementation.length && (
        <p>
          {companion ? (
            <>
              Implemented in the companion consensus-client fork.{' '}
              <a href="#qualification" className="underline">
                See evidence
              </a>
            </>
          ) : (
            'No implementation files recorded.'
          )}
        </p>
      )}
      {(['implementation', 'tests'] as const).map((key) => {
        const paths = entry[key];
        if (!paths.length) return null;
        return (
          <div key={key} className={styles.paths}>
            <h3>
              {key === 'implementation' ? 'Source paths' : 'Test paths'} <span>{paths.length}</span>
            </h3>
            <Preview
              limit={3}
              label="paths"
              items={paths.map((file) => (
                <FileRow key={file} file={file} />
              ))}
            />
          </div>
        );
      })}
      {!tests.length && (
        <p>No dedicated test files recorded.</p>
      )}
    </section>
  );
}

// Additional review links are documented in docs/PROGRESS.md and the
// EIP-8141 tracker note. Qualification folders supply the remaining PR IDs.
const reviews: Record<string, number[]> = {
  'eip-7928': [123, 124],
  'eip-7732': [127],
  'eip-8141': [61],
  'eip-8483': [186],
};

export function Qualification({ entry }: { entry: EipEntry }) {
  if (!entry.verification?.length) return null;
  const pulls = new Set(reviews[entry.id]);
  for (const path of entry.verification) {
    const match = path.match(/^docs\/reviews\/pr-(\d+)\//);
    if (match) pulls.add(Number(match[1]));
  }
  const revision = entry.verificationRevision ?? developmentSnapshot.recordRevision;
  return (
    <section className={styles.evidence} id="qualification">
      <header className={styles.subhead}>
        <h2 className="display">Qualification evidence</h2>
        <span>{entry.verification.length}</span>
      </header>
      {entry.verificationRevision && (
        <p>
          Evidence archived at{' '}
          <a className="underline" href={`${GITHUB_URL}/commit/${revision}`}>{revision.slice(0, 8)}</a>
        </p>
      )}
      {pulls.size > 0 && (
        <div className={styles.pulls}>
          <span>Pull requests</span>
          {[...pulls].map((number) => (
            <a href={`${GITHUB_URL}/pull/${number}`} key={number} target="_blank" rel="noreferrer">
              #{number} <LinkArrow />
            </a>
          ))}
        </div>
      )}
      {entry.verification.map((path) => {
        const [group, file] = path.split('/').slice(-2);
        const name = file.slice(0, file.lastIndexOf('.'));
        const extension = file.slice(file.lastIndexOf('.') + 1);
        return (
          <a
            href={`${GITHUB_URL}/blob/${revision}/${path}`}
            key={path}
            target="_blank"
            rel="noreferrer"
            title={path}
          >
            <span>
              <strong>{name.replaceAll('_', ' ').toLowerCase().replace(/^cl /, 'CL ')}</strong>
              <small>{group}</small>
            </span>
            <b>{extension.toUpperCase()}</b>
            <LinkArrow />
          </a>
        );
      })}
      <a
        className={styles.revision}
        href={`${GITHUB_URL}/commit/${revision}`}
        target="_blank"
        rel="noreferrer"
      >
        Review commit <code>{revision.slice(0, 8)}</code> <LinkArrow />
      </a>
    </section>
  );
}
