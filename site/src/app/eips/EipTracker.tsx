'use client';

import { useEffect, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { ViewLink as Link, useImplementation, urlChanged } from '@/components/Implementation';
import { rattleGroups, rattleProjects, filterRattleGroups, type RattleEntry } from '@/data/rattleCatalogue';
import { isClientView, clients, source, viewName } from '@/data/projects';
import { clientCatalogues, type ClientEntry, type ClientGroup } from '@/data/clientCatalogues';
import labels from '@/components/RattleEvidence.module.css';
import { EvidenceLabel } from '@/components/RattleEvidence';
import LinkArrow from '@/components/ui/LinkArrow';
import {
  EIPS,
  STATUS_META,
  entriesByFork,
  hegotaDecision,
  hegotaSources,
  pqOrbit,
  type EipEntry,
} from '@/data/eips';
import {
  allEntries,
  filterEntries,
  filterUrl,
  layers,
  matchContext,
  normalizeQuery,
  readFilters,
  statusTotals,
  type Filters,
} from '@/lib/filterEntries';
import { roadmapProgress, roadmapStages, roadmapStatuses, roadmapStatusNames } from '@/lib/roadmap';
import styles from './tracker.module.css';

const inventory = entriesByFork();
const core = roadmapProgress('glamsterdam');
const kinds = { all: 'All types', eip: 'EIPs', feature: 'Features' };
const layerNames = { CL: 'Consensus layer', EL: 'Execution layer', DL: 'Data layer', cross: 'Cross-layer' };

function highlight(text: string, query: string) {
  if (!query) return text;
  const start = text.toLowerCase().indexOf(query);
  if (start < 0) return text;
  const end = start + query.length;
  return (
    <>
      {text.slice(0, start)}
      <mark>{text.slice(start, end)}</mark>
      {text.slice(end)}
    </>
  );
}

function EntryRow({ entry, query }: { entry: EipEntry | RattleEntry | ClientEntry; query: string }) {
  if ('projects' in entry)
    return (
      <Link className={styles.row} href={`/eips/${entry.id}/`}>
        <span className={styles.id}>{highlight(`EIP-${entry.number}`, query)}</span>
        <div className={styles.name}>
          <strong>{highlight(entry.title, query)}</strong>
          {entry.moved && <div className={styles.tags}>Now ERC-{entry.number}</div>}
          {entry.view === 'cpp' && entry.number === 7805 && (
            <div className={styles.tags}>Engine checks only. Historical imports use empty lists.</div>
          )}
          {entry.view === 'cpp' && entry.group === 'hegota' && (
            <div className={styles.tags}>Hegotá devnet 1 rules</div>
          )}
          {entry.view === 'blood' && entry.number === 7805 && (
            <div className={styles.tags}>Engine API helper only. The default payload request omits inclusion lists.</div>
          )}
          {entry.view === 'rattle' && entry.number === 7805 && (
            <div className={styles.tags}>Execution checks only. Disabled on the reviewed devnets.</div>
          )}
        </div>
        <span className={styles.layer} title={layerNames[entry.layer]}>
          {entry.layer}
        </span>
        <div className={styles.reference}>
          {entry.view !== 'rattle' ? (
            <span className={labels.labels}>
              {entry.projects.map(id => (
                <span key={id}>
                  {id}<small>{entry.samples.some(s => s.run.project === id) ? 'Tested' : 'Source'}</small>
                </span>
              ))}
            </span>
          ) : <EvidenceLabel id={entry.id} />}
        </div>
        <LinkArrow className={styles.arrow} direction="right" />
      </Link>
    );
  const position = entry.strawmap;
  const decision = hegotaDecision(entry);
  const context = matchContext(entry, query);
  return (
    <Link className={styles.row} href={`/eips/${entry.id}/`}>
      <span className={styles.id}>
        {highlight(entry.number === null ? 'Feature' : `EIP-${entry.number}`, query)}
      </span>
      <div className={styles.name}>
        <strong>{highlight(entry.title, query)}</strong>
        <div className={styles.tags}>
          {context && context !== entry.placement && <span>{highlight(context, query)}</span>}
          {entry.placement && (
            <>
              <span>{highlight(entry.placement, query)}</span>
              <span>{entry.specStatus} spec</span>
            </>
          )}
          {decision && <span>{decision}</span>}
          {(position?.headliner || entry.id === pqOrbit.id) && (
            <span className={styles.headliner}>★ Headliner</span>
          )}
          {position?.tag && <span>{position.tag}</span>}
          {position?.crossLayer && <span>Cross-layer</span>}
          {position?.offchain && <span>Offchain</span>}
          {entry.completeness !== undefined && <span>Spec completeness {entry.completeness}%</span>}
          {entry.priority && <span className="text-eth-pink">Gap priority {entry.priority}</span>}
        </div>
      </div>
      <span className={styles.layer} title={layerNames[entry.layer]}>
        {entry.layer}
      </span>
      <div className={styles.status} style={{ color: STATUS_META[entry.status].color }}>
        <span>{roadmapStatusNames[entry.status]}</span>
      </div>
      <LinkArrow className={styles.arrow} direction="right" />
    </Link>
  );
}

type TrackerGroup = (typeof inventory)[number] | (typeof rattleGroups)[number] | ClientGroup;
const clientIds = {
  blood: clients.blood.map(p => p.id),
  cpp: clients.cpp.map(p => p.id),
};

function GroupIndex({ groups }: { groups: TrackerGroup[] }) {
  const { view } = useImplementation();
  const byProject = view !== 'go';
  const [active, setActive] = useState(`fork-${groups[0].fork.id}`);
  useEffect(() => {
    const sections = groups.map(({ fork }) => document.getElementById(`fork-${fork.id}`)!);
    function track() {
      const top =
        parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) +
        parseFloat(getComputedStyle(sections[0]).scrollMarginTop);
      let current = sections[0];
      for (const section of sections) {
        if (section.getBoundingClientRect().top > top + 4) break;
        current = section;
      }
      // Short groups near the footer may never reach the sticky toolbar.
      if (
        window.scrollY > 0 &&
        window.scrollY + window.innerHeight >= document.documentElement.scrollHeight - 1
      ) {
        current =
          sections.find(
            (section) => '#' + section.id === location.hash && section.getBoundingClientRect().top >= top - 1,
          ) ?? sections[sections.length - 1];
      }
      setActive(current.id);
    }
    track();
    window.addEventListener('scroll', track, { passive: true });
    window.addEventListener('resize', track);
    window.addEventListener('hashchange', track);
    return () => {
      window.removeEventListener('scroll', track);
      window.removeEventListener('resize', track);
      window.removeEventListener('hashchange', track);
    };
  }, [groups]);

  return (
    <nav aria-label="Jump to group" className={styles.index}>
      {groups.map(({ fork, entries }) => {
        const id = `fork-${fork.id}`;
        const { counts } = statusTotals(
          entries.filter((e): e is EipEntry => 'status' in e),
          allEntries,
        );
        const distribution = roadmapStatuses.filter((status) => counts.has(status));
        const description = distribution.map((s) => `${counts.get(s)} ${roadmapStatusNames[s]}`).join(', ');
        return (
          <a
            key={id}
            href={`#${id}`}
            aria-current={active === id ? 'location' : undefined}
            title={byProject ? undefined : description}
          >
            {fork.name}
            <span className={styles.meter} aria-hidden="true">
              {!byProject &&
                distribution.map((s) => (
                  <i key={s} style={{ flexGrow: counts.get(s), background: STATUS_META[s].color }} />
                ))}
            </span>
            <span className={styles.count}>{entries.length}</span>
            {!byProject && <span className="sr-only">{description}</span>}
          </a>
        );
      })}
    </nav>
  );
}

export default function EipTracker({ sources, children }: { sources: ReactNode; children: ReactNode }) {
  const { view } = useImplementation();
  const byProject = view !== 'go';
  const projects = isClientView(view) ? clientIds[view] : rattleProjects;
  const [filters, setFilters] = useState(allEntries);
  const reset = () => update(byProject ? { ...allEntries, project: '' } : allEntries);
  const input = useRef<HTMLInputElement>(null);
  const results = useRef<HTMLDivElement>(null);
  const { total, counts } = statusTotals(byProject ? [] : EIPS, filters);
  const query = normalizeQuery(filters.query);
  const groups = useMemo<TrackerGroup[]>(() => {
    if (isClientView(view)) return clientCatalogues[view].filter(filters);
    if (view === 'rattle') return filterRattleGroups(filters);
    return inventory
      .map(({ fork, entries }) => ({ fork, entries: filterEntries(entries, filters) }))
      .filter((group) => group.entries.length);
  }, [filters, view]);
  const found = groups.reduce((sum, group) => sum + group.entries.length, 0);
  const filtering =
    Boolean(filters.query || filters.project) ||
    filters.status !== 'all' ||
    filters.layer !== 'all' ||
    filters.kind !== 'all';

  useLayoutEffect(() => {
    function restore() {
      const params = new URLSearchParams(location.search);
      const next = readFilters(params, roadmapStatuses);
      if (byProject) {
        next.status = 'all';
        next.kind = 'all';
        next.project = projects.find((project) => params.get('project') === project) ?? '';
      }
      setFilters(next);
    }
    if (location.search) restore();
    window.addEventListener('popstate', restore);
    return () => window.removeEventListener('popstate', restore);
  }, [byProject, projects]);

  // Static HTML contains every group. Resolve a shared anchor again once
  // the URL filters have shortened the list and the headings have settled.
  useLayoutEffect(() => {
    if (!filtering || !location.hash.startsWith('#fork-')) return;
    const target = document.getElementById(location.hash.slice(1));
    const frame = requestAnimationFrame(() => target?.scrollIntoView({ behavior: 'instant' }));
    return () => cancelAnimationFrame(frame);
  }, [filters, filtering]);

  function update(changes: Partial<Filters>) {
    const next = { ...filters, ...changes };
    setFilters(next);
    history.replaceState(null, '', filterUrl(new URL(location.href), next));
    urlChanged();
    const toolbar = results.current?.firstElementChild;
    if (
      results.current &&
      toolbar &&
      results.current.getBoundingClientRect().top < toolbar.getBoundingClientRect().top
    ) {
      results.current.scrollIntoView({ behavior: 'instant' });
    }
  }

  return (
    <>
      {isClientView(view) ? (
        <div className={styles.intro} id="filters">
          <p>
            <strong>{viewName[view]}</strong> lists selected source paths reviewed in{' '}
            <a className="underline" href={clients[view][0].href}>{clients[view][0].id}</a> and{' '}
            <a className="underline" href={clients[view][1].href}>{clients[view][1].id}</a>.
            Layer labels describe the code reviewed for each client. A source link alone does not establish conformance.
          </p>
        </div>
      ) : view === 'rattle' ? (
        <div className={styles.intro} id="filters">
          <p>
            <strong>ETH2030 Rattle</strong> lists EIPs with code in the{' '}
            <a className="underline" href={source('eth-rattle', 'docs/EIPS.md')}>
              execution client
            </a>
            ,{' '}
            <a className="underline" href={source('eth-cl-rattle', 'docs/EIPS.md')}>
              consensus client
            </a>{' '}
            or{' '}
            <a className="underline" href={source('evm-rattle', 'README.md')}>
              EVM
            </a>
            . Open an EIP to check the source, test coverage and limitations.
          </p>
        </div>
      ) : (
        <>
          <div className={styles.stats} role="group" aria-label="Filter by status" id="filters">
            {(['all', ...roadmapStatuses] as const).map((status) => (
              <button
                key={status}
                aria-pressed={filters.status === status}
                onClick={() => update({ status: filters.status === status ? 'all' : status })}
              >
                <b style={{ color: status === 'all' ? undefined : STATUS_META[status].color }}>
                  {status === 'all' ? total : (counts.get(status) ?? 0)}
                </b>
                {status === 'all' ? 'All' : roadmapStatusNames[status]}
              </button>
            ))}
          </div>
          {sources}
        </>
      )}
      <div ref={results} className={styles.results}>
        <div
          className={styles.controls}
          data-projects={byProject || undefined}
          role="search"
          aria-label="Filter entries"
        >
          <label className={styles.search}>
            <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
              <circle cx="8" cy="8" r="6" />
              <path d="m12.5 12.5 6 6" />
            </svg>
            <input
              ref={input}
              type="search"
              aria-label="Filter by EIP number, title or category"
              placeholder="EIP number or title"
              value={filters.query}
              onChange={(event) => update({ query: event.target.value })}
              onKeyDown={(event) => {
                if (event.key === 'Enter' && !event.nativeEvent.isComposing) {
                  const first = results.current?.querySelector<HTMLAnchorElement>(`.${styles.row}`);
                  first?.focus({ preventScroll: true });
                  first?.scrollIntoView({ block: 'nearest' });
                }
              }}
            />
          </label>
          <div className={styles.layers} role="group" aria-label="Layer">
            {(['all', ...layers] as const).map((layer) => (
              <button
                key={layer}
                title={layer === 'all' ? 'All layers' : layerNames[layer]}
                aria-pressed={filters.layer === layer}
                onClick={() => update({ layer: filters.layer === layer ? 'all' : layer })}
              >
                {layer === 'all' ? 'All layers' : layer === 'cross' ? 'Cross' : layer}
              </button>
            ))}
          </div>
          <label className={`${styles.select} ${styles.mobileLayer}`}>
            <select
              aria-label="Layer"
              value={filters.layer}
              onChange={(event) => update({ layer: event.target.value as Filters['layer'] })}
            >
              <option value="all">All layers</option>
              {layers.map((layer) => (
                <option key={layer} value={layer}>
                  {layer === 'cross' ? 'Cross' : layer}
                </option>
              ))}
            </select>
          </label>
          {byProject ? (
            <label className={styles.select}>
              <select
                aria-label="Project"
                value={filters.project ?? ''}
                onChange={(event) => update({ project: event.target.value })}
              >
                <option value="">All projects</option>
                {projects.map((project) => (
                  <option key={project} value={project}>
                    {project}
                  </option>
                ))}
              </select>
            </label>
          ) : (
            <label className={styles.select}>
              <select
                aria-label="Entry type"
                value={filters.kind}
                onChange={(event) => update({ kind: event.target.value as Filters['kind'] })}
              >
                {Object.entries(kinds).map(([kind, label]) => (
                  <option key={kind} value={kind}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
          )}
          <label className={`${styles.select} ${styles.jump}`}>
            <select
              aria-label="Jump to group"
              value=""
              disabled={!found}
              onChange={(event) => {
                location.assign(`#fork-${event.target.value}`);
              }}
            >
              <option value="" disabled>
                Jump to
              </option>
              {groups.map(({ fork, entries }) => (
                <option key={fork.id} value={fork.id}>
                  {fork.name} ({entries.length})
                </option>
              ))}
            </select>
          </label>
          <div className={styles.feedback}>
            <output>
              {byProject || filters.status === 'all' ? (
                <>
                  {found} <span>{found === 1 ? 'entry' : 'entries'}</span>
                </>
              ) : (
                <a
                  href="#filters"
                  title="Change status filter"
                  style={{ color: STATUS_META[filters.status].color }}
                >
                  {found} <span>{roadmapStatusNames[filters.status]}</span>
                </a>
              )}
            </output>
            <button className={styles.reset} disabled={!filtering} onClick={reset}>
              <svg viewBox="0 0 18 18" stroke="currentColor" strokeWidth="1.8" fill="none" aria-hidden="true">
                <path d="M2 2v5h5M2.5 7A6.5 6.5 0 1 1 3 12" />
              </svg>
              <span>Reset</span>
            </button>
          </div>
        </div>
        {found ? (
          <div className={styles.catalogue}>
            <GroupIndex groups={groups} />
            <div className={styles.list}>
              {groups.map(({ fork, entries }) => (
                <section key={fork.id} id={`fork-${fork.id}`} className={styles.fork}>
                  <header>
                    <h2 className="display">
                      {fork.name}
                      {fork.name.endsWith('*') && (
                        <span> {roadmapStages.find((stage) => stage.id === fork.id)?.heading}</span>
                      )}
                    </h2>
                    <span>
                      {'description' in fork
                        ? fork.description
                        : fork.id === 'glamsterdam'
                          ? 'Includes project extensions'
                          : fork.id === 'i'
                            ? fork.year
                            : roadmapStages.some((stage) => stage.id === fork.id)
                              ? `Est. ${fork.year}`
                              : fork.year}
                    </span>
                    <span>
                      {entries.length} {entries.length === 1 ? 'entry' : 'entries'}
                    </span>
                  </header>
                  {!byProject && fork.id === 'i' && (
                    <p className={styles.official}>
                      <Link href="/roadmap/#fork-i">
                        Izar transition <LinkArrow />
                      </Link>
                      The status column tracks ETH2030 implementation.
                    </p>
                  )}
                  {!byProject && fork.id === 'hegota' && (
                    <p className={styles.official}>
                      <Link href="/roadmap/#fork-hegota">
                        Scope as of {hegotaSources.execution.date} <LinkArrow />
                      </Link>
                      Status labels track ETH2030 implementation.
                    </p>
                  )}
                  {'year' in fork && fork.id === 'glamsterdam' && (
                    <p className={styles.official}>
                      {/* Native fragment navigation reveals the report inside the homepage disclosures. */}
                      <a href="/#glamsterdam-scope">
                        {fork.year} <LinkArrow />
                      </a>
                      <Link href="/roadmap/#fork-glamsterdam">
                        {core.counts.complete}/{core.entries.length} core EIPs complete <LinkArrow />
                      </Link>
                    </p>
                  )}
                  {entries.map((entry) => (
                    <EntryRow key={entry.id} entry={entry} query={query} />
                  ))}
                </section>
              ))}
            </div>
          </div>
        ) : (
          <div className={styles.empty}>
            <h2 className="display">No matching entries</h2>
            <button
              onClick={() => {
                reset();
                input.current?.focus();
              }}
            >
              Clear all filters
            </button>
          </div>
        )}
      </div>
      {!filtering && children}
    </>
  );
}
