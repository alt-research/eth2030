import officialScope from '@/data/official-glamsterdam.json';
import type { Metadata } from 'next';
import { GITHUB_URL } from '@/lib/constants';
import { developmentSnapshot } from '@/lib/data';
import Link from 'next/link';
import PageHeading from '@/components/ui/PageHeading';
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

function FileList({ files, empty }: { files: string[]; empty: string }) {
  if (files.length === 0) return <div className="text-sm text-eth-dim">{empty}</div>;
  return (
    <ul className="space-y-2">
      {files.map((f) => (
        <li key={f} className="font-mono text-sm text-eth-dim">
          pkg/{f}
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
  const name = e.number !== null ? `EIP-${e.number}` : 'Feature';
  const related = EIPS.filter(
    (x) => x.id !== e.id && x.fork === e.fork && (x.number !== null) === (e.number !== null),
  ).slice(0, 6);

  return (
    <main className={`wrap ${styles.entry}`}>
      <PageHeading
        title={
          <>
            {name}
            <span className="sr-only"> {e.title}</span>
          </>
        }
        label={<Link href="/eips/">← All EIPs</Link>}
      >
        <div className={styles.tags}>
          <span style={{ color: layerColor }}>{e.layer}</span>
          <span>
            {laterProof ? 'Later proof proposal · not officially scheduled' : `${fork.name} · ${fork.year}`}
          </span>
          <span style={{ color: meta.color }}>{meta.label}</span>
          {e.priority && <span className="text-eth-pink">GAP PRIORITY {e.priority}</span>}
        </div>
        <strong>{e.title}</strong>
        {e.summary && <p>{e.summary}</p>}
      </PageHeading>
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
                EIP-7773 ↗
              </a>
              ; implementation labels retain their reviewed project evidence.{' '}
              <Link
                className="text-eth-teal underline"
                href={laterProof ? '/roadmap/#later-proof-work' : '/roadmap/#fork-glamsterdam'}
              >
                View the current roadmap scope ↗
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
        <div className="flex flex-wrap gap-3 text-sm">
          {e.specUrl && (
            <a href={e.specUrl} target="_blank" rel="noopener noreferrer" className={styles.tag}>
              {e.specUrl.replace('https://eips.ethereum.org/', 'eips.ethereum.org/')} ↗
            </a>
          )}
          {e.specStatus && <span className={styles.tag}>upstream status: {e.specStatus}</span>}
          <span className={styles.tag}>category: {e.category}</span>
        </div>
      </Section>

      {/* Implemented (deep analysis) */}
      {e.implemented && e.implemented.length > 0 && (
        <Section title="Implemented" accent="text-eth-teal">
          <ul className="space-y-2">
            {e.implemented.map((g) => (
              <li key={g} className="text-sm text-eth-text">
                <span className="mr-2 text-eth-teal">✓</span>
                {g}
              </li>
            ))}
          </ul>
        </Section>
      )}

      {/* Gaps */}
      {e.gaps && e.gaps.length > 0 && (
        <Section title="Known Gaps vs. Spec" accent="text-eth-pink">
          <ul className="space-y-2">
            {e.gaps.map((g) => (
              <li key={g} className="text-sm text-eth-text">
                <span className="mr-2 text-eth-pink">✗</span>
                {g}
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
                  className="break-all text-eth-teal underline"
                  href={`${GITHUB_URL}/blob/${e.verificationRevision ?? developmentSnapshot.recordRevision}/${path}`}
                >
                  {path} ↗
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
              </Link>
            ))}
          </div>
        </Section>
      )}
    </main>
  );
}
