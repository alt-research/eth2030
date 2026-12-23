import LinkArrow from '@/components/ui/LinkArrow';
import officialScope from '@/data/official-glamsterdam.json';
import type { Metadata } from 'next';
import { Fragment } from 'react';
import { GITHUB_URL } from '@/lib/constants';
import { developmentSnapshot } from '@/lib/data';
import Link from 'next/link';
import styles from './entry.module.css';
import { notFound } from 'next/navigation';
import { EIPS, STATUS_META, LAYER_COLORS, forkByName, getEntry, STRAWMAP_REVISION } from '@/data/eips';

export function generateStaticParams() {
  return EIPS.map((e) => ({ id: e.id }));
}

export async function generateMetadata({ params }: { params: Promise<{ id: string }> }): Promise<Metadata> {
  const { id } = await params;
  const e = getEntry(id);
  if (!e) return { title: 'EIP not found — ETH2030' };
  const title = e.number !== null ? `EIP-${e.number}: ${e.title}` : e.title;
  return {
    title: `${title} — ETH2030`,
    description: e.summary ?? `Implementation progress for ${title} in ETH2030.`,
    alternates: { canonical: `/eips/${e.id}/` },
  };
}

function Section({
  title,
  accent = 'text-eth-text',
  children,
}: {
  title: string;
  accent?: string;
  children: React.ReactNode;
}) {
  return (
    <section className={styles.section}>
      <h2 className={accent}>{title}</h2>
      <div>{children}</div>
    </section>
  );
}

// Prefer path and constant separators on narrow screens without inserting copyable spaces.
function breakable(text: string) {
  return text.split(/(?<=[/_])(?=\w)/).map((part, index) => (
    <Fragment key={index}>
      {index > 0 && <wbr />}
      {part}
    </Fragment>
  ));
}

function FileList({ files, empty }: { files: string[]; empty: string }) {
  if (files.length === 0) return <div className="text-sm text-eth-dim">{empty}</div>;
  return (
    <ul className={styles.files}>
      {files.map((f) => (
        <li key={f} className="font-mono text-eth-dim">
          {breakable(`pkg/${f}`)}
        </li>
      ))}
    </ul>
  );
}

export default async function EipPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const e = getEntry(id);
  if (!e) notFound();

  const fork = forkByName[e.fork];
  const laterProof = officialScope.laterProofEntries.includes(e.id);
  const scopeLabel = laterProof
    ? 'Later proof proposal · no official fork assignment'
    : e.number !== null && officialScope.scheduledCore.includes(e.number)
      ? 'Official Glamsterdam scheduled core'
      : e.number !== null && officialScope.networking.includes(e.number)
        ? 'Official Glamsterdam networking reference · outside core denominator'
        : officialScope.informational.some((item) => item.number === e.number)
          ? 'Official Glamsterdam informational reference · outside core denominator'
          : e.fork === 'glamsterdam'
            ? 'Historical project extension · outside official scheduled core'
            : null;
  const meta = STATUS_META[e.status];
  const layerColor = LAYER_COLORS[e.layer];
  const isFeature = e.number === null;
  const related = EIPS.filter(
    (x) => x.id !== e.id && x.fork === e.fork && (x.number !== null) === (e.number !== null),
  ).slice(0, 6);

  return (
    <main className={`wrap ${styles.entry}`}>
      <header className={`${styles.heading} ${isFeature ? styles.feature : ''}`}>
        <div className={`${styles.title} stripes`}>
          <div className="mono">
            <Link href="/eips/">
              <LinkArrow direction="left" /> All EIPs
            </Link>
            {isFeature && <span> / Feature</span>}
          </div>
          <h1>
            {isFeature ? (
              e.title.split(/(\S+-\S+)/).map((part, index) =>
                part.includes('-') ? (
                  <span className="inline-block max-w-full" key={index}>
                    {part}
                  </span>
                ) : (
                  part
                ),
              )
            ) : (
              <>
                EIP-{e.number}
                <span className="sr-only"> {e.title}</span>
              </>
            )}
          </h1>
        </div>
        <div className={styles.lead}>
          <div className={styles.tags}>
            <span style={{ color: layerColor }}>{e.layer}</span>
            <span className={styles.status} style={{ color: meta.color }}>
              {meta.label}
            </span>
            {e.priority && <span className="text-eth-pink">GAP PRIORITY {e.priority}</span>}
            <span className={styles.fork}>
              {laterProof
                ? 'Later proof proposal · not officially scheduled'
                : `${fork.name} · ${fork.year}`}
            </span>
          </div>
          {!isFeature && <strong>{breakable(e.title)}</strong>}
          {e.summary && <p>{e.summary}</p>}
        </div>
      </header>
      <div className={styles.context}>
        {scopeLabel && (
          <div
            data-official-entry-scope={laterProof ? 'later-proposal' : 'glamsterdam-reference'}
            className="copy"
          >
            <p className="font-bold text-eth-teal">{scopeLabel}</p>
            <p>
              Scope follows{' '}
              <a className="text-eth-teal underline" href={officialScope.source}>
                EIP-7773&nbsp;<LinkArrow />
              </a>
              ; implementation labels retain their reviewed project evidence.{' '}
              <Link
                className="text-eth-teal underline"
                href={laterProof ? '/roadmap/#later-proof-work' : '/roadmap/#fork-glamsterdam'}
              >
                View the current roadmap scope&nbsp;<LinkArrow />
              </Link>
            </p>
          </div>
        )}

        {/* Strawmap placement */}
        {e.strawmap && (
          <div>
            <div className="text-sm text-eth-dim">
              {laterProof ? 'Historical Strawmap label' : 'L1 Strawmap placement'} (revision{' '}
              {STRAWMAP_REVISION})
            </div>
            <div className="mt-2 flex flex-wrap items-center gap-2 text-sm">
              <span className="text-eth-text">“{e.strawmap.item}”</span>
              {e.strawmap.tag && <span className={styles.tag}>{e.strawmap.tag}</span>}
              {e.strawmap.headliner && <span className={styles.tag}>★ HEADLINER</span>}
              {e.strawmap.offchain && <span className={styles.tag}>offchain upgrade</span>}
              {e.strawmap.crossLayer && <span className={styles.tag}>cross-layer</span>}
            </div>
          </div>
        )}

        {/* Completeness bar */}
        {e.completeness !== undefined && (
          <div>
            <div className="flex items-center justify-between text-sm">
              <span className="text-eth-dim">Spec implementation completeness</span>
              <span className="font-bold" style={{ color: meta.color }}>
                {e.completeness}%
              </span>
            </div>
            <div className={styles.track}>
              <div className="h-full" style={{ width: `${e.completeness}%`, background: meta.color }} />
            </div>
          </div>
        )}
      </div>
      {/* Spec links */}
      <Section title="Specification">
        <div className={styles.spec}>
          {e.specUrl && (
            <a href={e.specUrl} target="_blank" rel="noopener noreferrer" className={styles.tag}>
              {e.specUrl.replace('https://eips.ethereum.org/', 'eips.ethereum.org/')}&nbsp;<LinkArrow />
            </a>
          )}
          {e.specStatus && <span className={styles.tag}>upstream status: {e.specStatus}</span>}
          <span className={styles.tag}>category: {e.category}</span>
        </div>
      </Section>

      {/* Implemented (deep analysis) */}
      {e.implemented && e.implemented.length > 0 && (
        <Section title="Implemented" accent="text-eth-teal">
          <ul className={styles.checks}>
            {e.implemented.map((g) => (
              <li key={g} className="text-sm text-eth-text">
                <span className="mr-2 text-eth-teal">✓</span>
                <span>{/\S{25}/.test(g) ? breakable(g) : g}</span>
              </li>
            ))}
          </ul>
        </Section>
      )}

      {/* Gaps */}
      {e.gaps && e.gaps.length > 0 && (
        <Section title="Known Gaps vs. Spec" accent="text-eth-pink">
          <ul className={styles.checks}>
            {e.gaps.map((g) => (
              <li key={g} className="text-sm text-eth-text">
                <span className="mr-2 text-eth-pink">✗</span>
                <span>{/\S{25}/.test(g) ? breakable(g) : g}</span>
              </li>
            ))}
          </ul>
        </Section>
      )}

      {e.verification && (
        <Section title="Qualification evidence" accent="text-eth-teal">
          <ul className="space-y-2 text-sm">
            {e.verification.map((path) => (
              <li key={path}>
                <a
                  className="text-eth-teal underline"
                  href={`${GITHUB_URL}/blob/${e.verificationRevision ?? developmentSnapshot.recordRevision}/${path}`}
                >
                  {breakable(path)}&nbsp;<LinkArrow />
                </a>
              </li>
            ))}
          </ul>
        </Section>
      )}

      {/* Code pointers */}
      <Section title="Implementation Files">
        <FileList
          files={e.implementation}
          empty={
            e.verification && e.layer === 'CL'
              ? 'Implemented in the companion consensus-client fork; see qualification evidence.'
              : 'No implementation yet (planned).'
          }
        />
      </Section>
      <Section title="Tests">
        <FileList files={e.tests} empty="No dedicated test files recorded (covered indirectly)." />
      </Section>

      {/* Related in same fork */}
      {related.length > 0 && (
        <Section title={`More in ${fork.name}`}>
          <div className={styles.related}>
            {related.map((r) => (
              <Link key={r.id} href={`/eips/${r.id}/`} className={styles.tag}>
                {r.number !== null ? `EIP-${r.number}` : '◆'} {r.title}
                <LinkArrow direction="right" />
              </Link>
            ))}
          </div>
        </Section>
      )}
    </main>
  );
}
