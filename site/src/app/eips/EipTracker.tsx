'use client';

import { useState } from 'react';
import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import OfficialGlamsterdamScope from '@/components/OfficialGlamsterdamScope';
import {
  EIPS,
  NORTH_STARS,
  STATUS_META,
  LAYER_COLORS,
  STRAWMAP_REVISION,
  entriesByFork,
  type EipEntry,
  type Status,
} from '@/data/eips';
import { allEntries, filterEntries, statusTotals } from '@/lib/filterEntries';
import { roadmapProgress } from '@/lib/roadmap';
import styles from './tracker.module.css';

const layers = ['all', 'CL', 'DL', 'EL', 'cross'] as const;
const statuses = Object.keys(STATUS_META) as Status[];
const inventory = entriesByFork();
const eipCount = EIPS.filter((e) => e.number !== null).length;
const core = roadmapProgress('glamsterdam');

function EntryRow({ entry: e }: { entry: EipEntry }) {
  const meta = STATUS_META[e.status];
  const position = e.strawmap;
  return (
    <Link className={styles.row} href={`/eips/${e.id}/`}>
      <span className={styles.id}>{e.number !== null ? `EIP-${e.number}` : 'feature'}</span>
      <span className={styles.layer} style={{ color: LAYER_COLORS[e.layer] }}>
        {e.layer}
      </span>
      <div className={styles.name}>
        <strong>{e.title}</strong>
        <div className={styles.tags}>
          {position?.headliner && <span className={styles.headliner}>★ HEADLINER</span>}
          {position?.tag && <span>{position.tag}</span>}
          {position?.crossLayer && <span>cross-layer</span>}
          {position?.offchain && <span>offchain</span>}
          {e.priority && <span className="text-eth-pink">GAP PRIORITY: {e.priority}</span>}
        </div>
      </div>
      <div className={styles.status} style={{ color: meta.color }}>
        {meta.label}
        {e.completeness !== undefined && (
          <>
            <small>spec completeness {e.completeness}%</small>
            <div className={styles.meter}>
              <i style={{ width: `${e.completeness}%` }} />
            </div>
          </>
        )}
      </div>
      <LinkArrow className={styles.arrow} direction="right" />
    </Link>
  );
}

export default function EipTracker() {
  const [filters, setFilters] = useState(allEntries);
  const { total, counts } = statusTotals(EIPS, filters);
  const groups = inventory
    .map(({ fork, entries }) => ({ fork, entries: filterEntries(entries, filters) }))
    .filter((group) => group.entries.length);
  const found = groups.reduce((sum, group) => sum + group.entries.length, 0);
  return (
    <main className="wrap">
      <header className={styles.heading}>
        <div className={`${styles.title} stripes`}>
          <Link className="mono" href="/">
            <LinkArrow direction="left" /> ETH2030
          </Link>
          <h1 className="display">EIP Progress Tracker</h1>
        </div>
        <div className={styles.inventory}>
          <div>
            <b>{eipCount}</b>EIPs tracked
          </div>
          <div>
            <b>{EIPS.length - eipCount}</b>roadmap features
          </div>
          <a href="#filters" className="mono">
            Filter entries&nbsp;<LinkArrow direction="down" />
          </a>
        </div>
      </header>
      <p className={styles.context}>
        Entries and percentages are historical estimates, not proof of current specification conformance.
      </p>
      <div className={styles.notes}>
        <details className="disclosure">
          <summary>
            Official Glamsterdam scope · {core.counts.complete}/{core.entries.length} core EIPs
          </summary>
          <OfficialGlamsterdamScope />
          <p className={styles.context}>
            The inventory below retains historical project groupings and extensions. Use the official scope
            above for the Glamsterdam completion denominator; later proof proposals are not assigned an
            official fork date.
          </p>
        </details>
        <details className="disclosure">
          <summary>Status sources and north stars</summary>
          <p className={styles.context}>
            Per-EIP implementation progress in ETH2030, organized by the L1 Strawmap fork timeline
            (strawmap.org, revision {STRAWMAP_REVISION}). Status sources: repo traceability matrix,
            historical gap analyses, and the <code>pkg/</code> tree. <code>scripts/verify-eips.ts</code>{' '}
            checks references and paths, not implementation correctness.
          </p>
          <div className={styles.stars}>
            <span>North stars:</span>
            {NORTH_STARS.map((s) => (
              <span key={s.name}>
                <b>★ {s.name}</b> — {s.desc}
              </span>
            ))}
          </div>
        </details>
      </div>
      <section id="filters" className={styles.filters} aria-label="Filter entries">
        <div className={styles.controls}>
          <input
            type="search"
            aria-label="Filter by number or title"
            placeholder="Find an EIP or feature"
            value={filters.query}
            onChange={(event) => setFilters({ ...filters, query: event.target.value })}
          />
          <div role="group" aria-label="Layer">
            <span>Layer</span>
            {layers.map((layer) => (
              <button
                key={layer}
                aria-pressed={filters.layer === layer}
                onClick={() => setFilters({ ...filters, layer })}
              >
                {layer === 'all' ? 'ALL' : layer}
              </button>
            ))}
          </div>
          <output>
            {found} / {EIPS.length} items
          </output>
          <button
            disabled={!filters.query && filters.status === 'all' && filters.layer === 'all'}
            onClick={() => setFilters(allEntries)}
          >
            Reset
          </button>
        </div>
        <div className={styles.stats} role="group" aria-label="Status">
          <span className="sr-only">Status</span>
          <button
            aria-pressed={filters.status === 'all'}
            onClick={() => setFilters({ ...filters, status: 'all' })}
          >
            <b>{total}</b> ALL
          </button>
          {statuses.map((status) => (
            <button
              key={status}
              aria-pressed={filters.status === status}
              onClick={() => setFilters({ ...filters, status })}
            >
              <b style={{ color: STATUS_META[status].color }}>{counts.get(status) ?? 0}</b>{' '}
              {STATUS_META[status].label}
            </button>
          ))}
        </div>
      </section>
      <nav className="fork-links" aria-label="Jump to fork">
        {groups.map(({ fork }) => (
          <a key={fork.id} href={`#fork-${fork.id}`}>
            {fork.name}&nbsp;<LinkArrow direction="down" />
          </a>
        ))}
      </nav>
      {groups.map(({ fork, entries }) => (
        <section key={fork.id} id={`fork-${fork.id}`} className={styles.fork}>
          <header>
            <h2 className="display">{fork.name}</h2>
            <span>{fork.year}</span>
            <span>{entries.length} items</span>
            {fork.headliners.map((h) => (
              <span key={h.item} style={{ color: LAYER_COLORS[h.layer] }}>
                ★ {h.layer} headliner: {h.item}
              </span>
            ))}
            <a href="#filters">
              Filters&nbsp;<LinkArrow direction="up" />
            </a>
          </header>
          {entries.map((e) => (
            <EntryRow key={e.id} entry={e} />
          ))}
        </section>
      ))}
      {!groups.length && <p className="py-8">No entries match the filters.</p>}
    </main>
  );
}
