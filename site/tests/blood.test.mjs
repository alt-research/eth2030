import { clientCatalogues } from '../src/data/clientCatalogues.ts';
import assert from 'node:assert/strict';
import test from 'node:test';
import { bloodCatalogue, bloodRecords } from '../src/data/bloodCatalogue.ts';
import { bloodSamples, executionRun, consensusRun } from '../src/data/bloodRuns.ts';
import { trackerRoutes, trackers } from '../src/lib/trackers.ts';
import { bloodEvidence } from '../src/data/bloodEvidence.ts';
import { getEntry } from '../src/data/eips.ts';
import { filterRattleGroups } from '../src/data/rattleCatalogue.ts';
import { bloodProjects, owner, source, views } from '../src/data/projects.ts';
import { protocolDescriptions } from '../src/data/protocolDescriptions.ts';
import { allEntries, filterEntries, readFilters } from '../src/lib/filterEntries.ts';
import { currentView, home, routePath, siteUrl, switchHref, trackerSwitch, viewHref } from '../src/lib/implementation.ts';
import { destinations, searchResults } from '../src/lib/search.ts';

test('Blood has a separate route prefix and preserves equivalent links and filters', () => {
  assert.deepEqual(views, ['go', 'rattle', 'blood', 'cpp']);
  assert.equal(currentView(siteUrl('/bloodhound/')), 'go');
  for (const path of ['/#top', '/roadmap/#top', '/roadmap/#fork-i', '/pq-roadmap/#signatures', '/eips/?q=8282&layer=cross#fork-glamsterdam', '/eips/eip-8483/#overview', '/terms/', '/privacy/']) {
    for (const view of ['go', 'rattle']) {
      const start = routePath(path, view);
      const target = switchHref(siteUrl(start), 'blood');
      assert.equal(target, '/blood' + path);
      assert.equal(currentView(siteUrl(target)), 'blood');
      assert.equal(switchHref(siteUrl(target), view), start);
    }
  }
  const filtered = siteUrl('/blood/eips/?q=8282&project=eth-cl-blood');
  const other = siteUrl(switchHref(filtered, 'rattle'));
  assert.equal(other.searchParams.get('project'), 'eth-cl-rattle');
  assert.equal(switchHref(other, 'blood'), filtered.pathname + filtered.search);
  assert.equal(viewHref('/eips/eip-8282/', filtered), '/blood/eips/eip-8282/' + filtered.search);
  assert.equal(viewHref('/roadmap/#fork-i', filtered), '/blood/roadmap/#fork-i');
  assert.equal(viewHref('/', filtered), '/blood/');
  for (const anchor of ['eth', 'eth-cl']) {
    const blood = '/blood/#' + anchor + '-blood';
    const rattle = '/rattle/#' + anchor + '-rattle';
    assert.equal(switchHref(siteUrl(blood), 'rattle'), rattle);
    assert.equal(switchHref(siteUrl(rattle), 'blood'), blood);
  }
  assert.equal(switchHref(siteUrl('/rattle/eips/eip-8282/#rattle-evidence'), 'blood'),
    '/blood/eips/eip-8282/#blood-evidence');
});

test('unavailable sections explain the fallback and restore the original view only', () => {
  for (const [path, target, available] of [
    ['/eips/eip-7495/?q=7495&x=a%20b#overview', 'blood', false],
    ['/roadmap/#remaining-work', 'blood', true],
    ['/rattle/#evm-rattle', 'blood', true],
    ['/blood/#private-izar', 'go', true],
    ['/blood/eips/eip-3076/', 'go', false],
    ['/blood/eips/eip-8282/#blood-evidence', 'go', true],
  ]) {
    const from = siteUrl(path);
    const fallback = siteUrl(switchHref(from, target, available));
    assert.equal(fallback.pathname, home(target));
    assert.equal(fallback.hash, '#no-equivalent');
    assert.equal(switchHref(fallback, currentView(from)), path);
    const third = views.find(v => v !== target && v !== currentView(from));
    assert.equal(switchHref(fallback, third), home(third));
  }
  for (const from of ['//example.org', '/\\example.org', '/\n/host', '/unrelated/', 'https://example.org', '/..//example.org']) {
    assert.equal(switchHref(siteUrl('/blood/?from=' + encodeURIComponent(from) + '#no-equivalent'), 'go'), '/');
  }
});

test('both Blood clients are discoverable across views and exact names rank first', () => {
  for (const view of views) {
    const url = siteUrl(home(view));
    for (const p of bloodProjects) {
      assert.equal(searchResults(destinations, p.id, url)[0].href, p.href);
      for (const alias of p.aliases) {
        const hit = searchResults(destinations, alias, url).find(item => item.href === p.href);
        assert.ok(hit, alias);
        assert.equal(hit.opens, view === 'blood' ? undefined : 'ETH2030 Blood');
      }
    }
  }
});

test('Blood reports identify the client, scope and immutable source for each observation', () => {
  assert.deepEqual(bloodProjects.map(p => p.layer), ['EL', 'CL']);
  assert.equal(new Set(bloodEvidence.map(r => r.id)).size, bloodEvidence.length);
  for (const p of bloodProjects) {
    assert.match(p.revision, /^[0-9a-f]{40}$/);
    assert.ok(p.commands.length && p.requirements && p.unsupported && p.untested);
    for (const link of [p.build, p.docs, p.tests, p.limitations, p.capabilities, p.license]) {
      assert.ok(link.startsWith(p.repo), link);
    }
    assert.ok(bloodEvidence.some(r => r.project === p.id && r.kind === 'Tested'));
  }
  for (const r of bloodEvidence) {
    assert.equal(owner(r.project).view, 'blood');
    for (const link of [r.source, ...(r.more ?? []).map(([, href]) => href)]) {
      assert.ok(link.startsWith(source(r.project, 'docs/')), link);
    }
    assert.ok(r.version && r.environment && r.result && r.limit);
    if (r.kind === 'Tested') assert.ok(r.sample > 0 && r.unit);
    else assert.ok(r.network && ['Public', 'Private'].includes(r.visibility));
  }
  assert.match(bloodEvidence.find(r => r.id === 'consensus-orbit').environment, /eth-rattle/);
  assert.match(bloodEvidence.find(r => r.id === 'execution-hoodi').environment, /Lighthouse/);
});

test('Blood entries stay scoped to reviewed paths and directly attributable test suites', () => {
  const { entries, find, filter } = bloodCatalogue;
  assert.equal(new Set(entries.map(e => e.number)).size, 22);
  assert.equal(bloodRecords.length, 23);
  assert.deepEqual(find('eip-8282').projects, ['eth-blood', 'eth-cl-blood']);
  assert.equal(find('eip-8282').layer, 'cross');
  assert.equal(find('eip-8141').layer, 'CL');
  assert.equal(find('eip-8141').title, 'Frame Transaction');
  assert.equal(find('eip-8483').title, 'Post-Quantum Material Registration');
  assert.equal(find('feature-pq-registrations').number, 8483);
  assert.equal(find('eip-7997'), undefined);
  assert.deepEqual(entries.flatMap(e => e.samples.map(s => [e.number, s.count])), [[3076, 38], [4881, 512]]);
  for (const e of entries) {
    assert.ok(getEntry(e.id) || protocolDescriptions[e.number], e.id);
    for (const r of e.records) {
      assert.equal(owner(r.project).view, 'blood');
      assert.match(r.path, /\.blood(#L\d+(-L\d+)?)?$/);
      assert.ok(r.scope && e.projects.includes(r.project));
    }
    for (const sample of e.samples) {
      assert.ok(e.projects.includes(sample.run.project));
      assert.equal(sample.number, e.number);
    }
  }
  const rows = options => filter({ ...allEntries, ...options }).flatMap(g => g.entries);
  assert.equal(rows({ project: 'eth-blood' }).length, 13);
  assert.equal(rows({ project: 'eth-cl-blood' }).length, 10);
  assert.deepEqual(rows({ query: 'frame transactions' }), [find('eip-8141')]);
  assert.deepEqual(rows({ query: '#8282' }), [find('eip-8282')]);
  assert.deepEqual(rows({ project: 'eth-rattle' }), []);
});

test('filters follow exact proposal numbers across different implementation groups', () => {
  const groups = { go: 'longer', rattle: 'hegota', blood: 'infra', cpp: 'infra' };
  for (const [from, group] of Object.entries(groups)) {
    for (const [to, target] of Object.entries(groups)) {
      const start = siteUrl(home(from) + 'eips/?q=EIP-7805#fork-' + group);
      assert.equal(trackerSwitch(start, to, trackerRoutes), home(to) + 'eips/?q=EIP-7805#fork-' + target);
    }
    const ids = trackerRoutes[from].flatMap(({ groups }) => Object.values(groups).flat());
    assert.equal(ids.length, new Set(ids).size);
    for (const e of trackers[from]) {
      assert.ok(ids.includes(e.id));
      if (e.legacyId) assert.ok(ids.includes(e.legacyId));
    }
  }
  const { find } = bloodCatalogue;
  assert.match(find('eip-7805').records[0].scope, /V5 without lists by default/);
  const hegota = trackerRoutes.blood.flatMap(({ groups }) => groups.hegota ?? []);
  assert.deepEqual(hegota.filter(id => id.startsWith('eip-')), ['eip-8141', 'eip-8483']);
  const missing = trackerSwitch(siteUrl('/eips/#fork-j'), 'blood', trackerRoutes);
  assert.equal(siteUrl(missing).hash, '#no-equivalent');
});

test('exact EIP switches discard only filters that would hide the destination entry', () => {
  const to = (path, view) => trackerSwitch(siteUrl(path), view, trackerRoutes);
  const rattle = '/rattle/eips/?q=7805&project=eth-rattle&layer=EL#fork-hegota';
  assert.equal(to(rattle, 'blood'), '/blood/eips/?q=7805#fork-infra');
  assert.equal(to(rattle, 'rattle'), rattle);
  assert.equal(to('/rattle/eips/eip-7805/?q=7805&project=eth-rattle&layer=EL#rattle-evidence', 'blood'),
    '/blood/eips/eip-7805/?q=7805#blood-evidence');
  assert.equal(to('/blood/eips/?q=%237805&project=eth-cl-blood&layer=CL#fork-infra', 'rattle'),
    '/rattle/eips/?q=%237805#fork-hegota');
  assert.equal(to('/rattle/eips/?q=8141&layer=EL&project=eth-rattle&x=1&x=2', 'blood'),
    '/blood/eips/?q=8141&x=1&x=2');
  assert.equal(to('/rattle/eips/?q=8483&layer=cross&project=eth-cl-rattle#fork-hegota', 'blood'),
    '/blood/eips/?q=8483&project=eth-cl-blood#fork-hegota');
  assert.equal(to('/rattle/eips/?q=8282&project=evm-rattle&layer=cross#fork-glamsterdam', 'blood'),
    '/blood/eips/?q=8282&layer=cross#fork-glamsterdam');
  assert.equal(to('/rattle/eips/?q=8282&layer=cross&project=eth-rattle#fork-glamsterdam', 'blood'),
    '/blood/eips/?q=8282&layer=cross&project=eth-blood#fork-glamsterdam');
  assert.equal(to('/rattle/eips/?q=7805&layer=EL&status=partial&type=feature#fork-hegota', 'go'),
    '/eips/?q=7805#fork-longer');
  assert.equal(to('/rattle/eips/?q=78&project=eth-rattle&layer=EL', 'blood'),
    '/blood/eips/?q=78&project=eth-blood&layer=EL');
});

test('every shared EIP survives the destination tracker filters with and without a group anchor', () => {
  const statuses = [...new Set(trackers.go.map(e => e.status))];
  for (const from of views) for (const to of views) {
    if (from === to) continue;
    for (const entry of trackers[from]) {
      const target = trackers[to].find(e => e.id === entry.id);
      if (!entry.number || !target) continue;
      for (const project of entry.projects ?? ['']) for (const anchored of [true, false]) {
        const start = siteUrl(home(from) + 'eips/?q=' + entry.number + '&layer=' + entry.layer);
        if (project) start.searchParams.set('project', project);
        if (entry.status) {
          start.searchParams.set('status', entry.status);
          start.searchParams.set('type', 'eip');
        }
        if (anchored) start.hash = 'fork-' + (entry.group ?? entry.fork);
        const url = siteUrl(trackerSwitch(start, to, trackerRoutes));
        const filters = readFilters(url.searchParams, statuses);
        filters.project = url.searchParams.get('project') ?? '';
        const filterGroups = to === 'blood' || to === 'cpp' ? clientCatalogues[to].filter : filterRattleGroups;
        const rows = to === 'go' ? filterEntries(trackers.go, filters) : filterGroups(filters).flatMap(g => g.entries);
        assert.equal(url.hash, anchored ? '#fork-' + (target.group ?? target.fork) : '');
        assert.ok(rows.includes(target), start.href + ' -> ' + url.href);
      }
    }
  }
});

test('published totals count fixtures once and include only the reported suites', () => {
  for (const [run, expected] of [[executionRun, 71135], [consensusRun, 97952]]) {
    const report = bloodEvidence.find(r => r.kind === 'Tested' && r.project === run.project);
    assert.equal(report.sample, expected);
    assert.equal(report.source, run.source);
    assert.ok(report.result.includes(expected.toLocaleString('en-US')));
    assert.ok(report.environment.includes(run.date));
    assert.equal(report.version, run.version);
  }
  assert.equal(bloodSamples.length, bloodCatalogue.entries.flatMap(e => e.samples).length);
  for (const record of bloodEvidence) {
    assert.ok(record.source.startsWith(owner(record.project).repo + '/blob/' + record.revision + '/'));
    if (record.visibility === 'Public') assert.match(record.date, /^\d{4}-\d{2}-\d{2}$/);
  }
  const hoodi = bloodEvidence.find(r => r.id === 'consensus-hoodi');
  assert.match(hoodi.environment, /without validators or an execution client/);
  assert.match(hoodi.source, /DESIGN.md\?plain=1#L468-L480$/);
  const orbit = bloodEvidence.find(r => r.id === 'consensus-orbit');
  assert.match(orbit.source, /#with-an-execution-client-from-the-first-slot-on$/);
  assert.equal(orbit.date, '2026-12-28');
});

test('global EIP search keeps applicable tracker filters and drops conflicting ones', () => {
  const items = [{
    kind: 'EIP', title: 'EIP-4881: Deposit Contract Snapshot Interface', view: 'blood',
    layer: 'CL', projects: ['eth-cl-blood'], sub: 'eth-cl-blood', href: '/eips/eip-4881/',
  }];
  const hit = params => searchResults(items, '4881', siteUrl('/blood/eips/?' + params))[0].href;
  assert.equal(hit('q=7805&layer=EL&project=eth-blood'), '/blood/eips/eip-4881/');
  assert.equal(hit('q=4881&layer=CL&project=eth-cl-blood'), '/blood/eips/eip-4881/?q=4881&layer=CL&project=eth-cl-blood');
});
