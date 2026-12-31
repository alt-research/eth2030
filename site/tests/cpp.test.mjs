import assert from 'node:assert/strict';
import test from 'node:test';
import { cppProjects, cppWarning, owner, source, views } from '../src/data/projects.ts';
import { cppCatalogue, cppRecords } from '../src/data/cppCatalogue.ts';
import { cppEvidence } from '../src/data/cppEvidence.ts';
import { cppSamples, executionRun, consensusRun } from '../src/data/cppRuns.ts';
import { allEntries } from '../src/lib/filterEntries.ts';
import { currentView, home, siteUrl, switchHref, trackerSwitch } from '../src/lib/implementation.ts';
import { trackerRoutes } from '../src/lib/trackers.ts';
import { destinations, searchResults } from '../src/lib/search.ts';
import { getEntry } from '../src/data/eips.ts';
import { protocolDescriptions } from '../src/data/protocolDescriptions.ts';

test('C++ has two clients and a distinct search destination under every implementation', () => {
  assert.equal(currentView(siteUrl('/cpp/')), 'cpp');
  assert.equal(currentView(siteUrl('/cppx/')), 'go');
  assert.deepEqual(cppProjects.map(p => p.layer), ['EL', 'CL']);
  assert.equal(owner('eth-cpp').license, undefined);
  assert.ok(owner('eth-cl-cpp').license.endsWith('/LICENSE'));
  assert.match(cppWarning, /production validators/);
  for (const view of views) {
    const url = siteUrl(home(view));
    for (const term of ['C++', 'cpp']) {
      const urls = searchResults(destinations, term, url).map(item => item.href);
      for (const target of ['/cpp/', '/cpp/#eth-cpp', '/cpp/#eth-cl-cpp']) assert.ok(urls.includes(target));
    }
    for (const p of cppProjects) {
      assert.equal(searchResults(destinations, p.id, url)[0].href, p.href);
      for (const term of p.aliases) assert.ok(searchResults(destinations, term, url).some(i => i.href === p.href), term);
    }
  }
});

test('switches map equivalent client and build anchors and restore a missing section', () => {
  for (const view of views) for (const other of views) {
    if (view === other) continue;
    for (const path of ['', 'terms/', 'privacy/', 'eips/', 'roadmap/#fork-i', 'pq-roadmap/#registration']) {
      assert.equal(switchHref(siteUrl(home(view) + path), other), home(other) + path);
    }
  }
  for (const role of ['eth', 'eth-cl']) {
    assert.equal(switchHref(siteUrl('/rattle/#' + role + '-rattle'), 'cpp'), '/cpp/#' + role + '-cpp');
    assert.equal(switchHref(siteUrl('/cpp/#build-' + role + '-cpp'), 'blood'), '/blood/#build-' + role + '-blood');
  }
  for (const [from, target] of [['/cpp/#orb-pair', 'blood'], ['/cpp/eips/eip-8530/', 'go'],
    ['/rattle/eips/?q=3651#fork-shapella', 'cpp'], ['/cpp/eips/?q=8565', 'blood']]) {
    const fallback = siteUrl(trackerSwitch(siteUrl(from), target, trackerRoutes));
    assert.equal(fallback.pathname + fallback.hash, home(target) + '#no-equivalent');
    assert.equal(switchHref(fallback, currentView(siteUrl(from))), from);
  }
  const toCpp = path => trackerSwitch(siteUrl(path), 'cpp', trackerRoutes);
  assert.equal(toCpp('/blood/eips/?q=8141&project=eth-cl-blood&layer=CL#fork-hegota'), '/cpp/eips/?q=8141#fork-hegota');
  assert.equal(toCpp('/rattle/eips/eip-8141/?project=eth-rattle#rattle-evidence'), '/cpp/eips/eip-8141/?project=eth-cpp#cpp-evidence');
});

test('C++ source records cover both roles without inheriting fixture counts or fork claims', () => {
  const { entries, find, filter } = cppCatalogue;
  assert.equal(entries.length, 16);
  assert.equal(cppRecords.length, 20);
  assert.equal(find('feature-pq-registrations'), find('eip-8483'));
  assert.deepEqual(entries.filter(e => e.projects.length === 2).map(e => e.number).sort(), [7594, 7805, 8282, 8483]);
  assert.equal(find('eip-7805').group, 'infra');
  assert.equal(find('eip-8141').layer, 'EL');
  assert.equal(find('eip-7594').layer, 'DL');
  for (const [project, count] of [['eth-cpp', 11], ['eth-cl-cpp', 9], ['eth-blood', 0]]) {
    assert.equal(filter({ ...allEntries, project }).flatMap(g => g.entries).length, count);
  }
  for (const entry of entries) {
    assert.ok(getEntry(entry.id) || protocolDescriptions[entry.number], entry.id);
    assert.equal(entry.records.length, entry.projects.length);
    for (const record of entry.records) {
      assert.equal(owner(record.project).view, 'cpp');
      assert.match(record.path, /\.(cpp|hpp|inc)#L\d+-L\d+$/);
      assert.ok(record.scope);
    }
    for (const sample of entry.samples) {
      assert.ok(entry.projects.includes(sample.run.project));
      assert.equal(sample.number, entry.number);
    }
  }
  assert.deepEqual(cppSamples.map(s => [s.number, s.count]), [[8141, 8456], [3076, 38], [4881, 512]]);
  assert.ok(find('eip-8141').records[0].scope.includes('SSZ'));
  assert.ok(find('eip-8483').records[0].scope.includes('devnet 1'));
});

test('C++ reports keep paired runs, backend comparisons and archive snapshots distinct', () => {
  assert.equal(new Set(cppEvidence.map(r => r.id)).size, cppEvidence.length);
  for (const r of cppEvidence) {
    assert.equal(owner(r.project).view, 'cpp');
    assert.match(r.revision, /^[0-9a-f]{40}$/);
    for (const url of [r.source, ...r.more.map(([, url]) => url)]) {
      assert.ok(url.startsWith(source(r.project, 'docs/', r.revision)), url);
    }
    assert.ok(r.context && r.result && r.environment && r.limit);
  }
  const report = id => cppEvidence.find(r => r.id === id);
  assert.equal(report('hegota-pair').partner, 'eth-cpp');
  assert.match(report('orb-pair').result, /15,232/);
  assert.equal(report('orb-execution').partner, undefined);
  assert.match(report('orb-execution').result, /18,438/);
  assert.match(report('mainnet-witnesses').limit, /stateless/);
  assert.equal(Object.values(executionRun.releases).reduce((a, b) => a + b), 925991);
  assert.equal(consensusRun.release + consensusRun.supplemental, 97952);
});
