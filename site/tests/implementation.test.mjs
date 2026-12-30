import test from 'node:test';
import assert from 'node:assert/strict';
import { runInNewContext } from 'node:vm';
import { retiredIds, trackerRedirect } from '../src/app/rattle/eips/[id]/legacy.ts';
import {
  currentView,
  legacyRedirectScript,
  siteUrl,
  switchHref,
  viewHref,
} from '../src/lib/implementation.ts';
import { projects, owner } from '../src/data/projects.ts';
import { evidence, subjects, reportDate, reviewed } from '../src/data/evidence.ts';
import { consensusRows, executionRows, vmRows } from '../src/data/rattleEntries.ts';
import { filterRattleGroups, rattleEips, rattleEntry, rattleGroups, rattleKeywords } from '../src/data/rattleCatalogue.ts';
import { protocolDescriptions } from '../src/data/protocolDescriptions.ts';
import { EIPS } from '../src/data/eips.ts';
import { references, entrySummary, reportsFor, projectSample, unknown } from '../src/lib/evidence.ts';
import { destinations, searchResults } from '../src/lib/search.ts';

function redirect(path, enabled = true) {
  let target;
  const location = {
    href: siteUrl(path).href,
    replace(href) {
      assert.equal(target, undefined);
      target = href;
    },
  };
  runInNewContext(
    legacyRedirectScript(
      enabled,
      rattleEips.flatMap((e) => (e.legacyId ? [e.id, e.legacyId] : [e.id])),
    ),
    { URL, location },
  );
  return target;
}

test('only the pathname determines the implementation', () => {
  for (const path of [
    '/',
    '/eips/',
    '/eips/eip-7495/',
    '/roadmap/',
    '/pq-roadmap/',
    '/terms/',
    '/privacy/',
  ]) {
    assert.equal(currentView(siteUrl(path + '?impl=rattle')), 'go');
    assert.equal(currentView(siteUrl('/rattle' + path + '?impl=go')), 'rattle');
  }
  assert.equal(currentView(siteUrl('/rattle')), 'rattle');
  assert.equal(currentView(siteUrl('/rattles/')), 'go');
});

test('the optional redirect replaces legacy links once and keeps filters, repeated keys and fragments', () => {
  for (const [old, path] of [
    ['/eips/?q=8141&impl=rattle&x=1&x=2#fork-hegota', '/rattle/eips/?q=8141&x=1&x=2#fork-hegota'],
    ['/eips/feature-pq-registrations/?impl=rattle', '/rattle/eips/feature-pq-registrations/'],
    ['/eips/eip-7495/?impl=rattle#qualification', '/rattle/eips/'],
    ['/eips/eip-8141/?impl=rattle#rattle-evidence', '/rattle/eips/eip-8141/#rattle-evidence'],
    ['/eips/eip-7495/?impl=go#qualification', '/eips/eip-7495/#qualification'],
    ['/pq-roadmap/?impl=rattle#proofs', '/rattle/pq-roadmap/#proofs'],
    ['/roadmap/?impl=rattle', '/rattle/roadmap/'],
    ['/privacy/?impl=rattle', '/rattle/privacy/'],
    ['/terms/?impl=rattle', '/rattle/terms/'],
  ]) {
    assert.equal(redirect(old), siteUrl(path).href);
    assert.equal(redirect(path), undefined);
    assert.equal(redirect(old, false), undefined);
  }
  assert.equal(legacyRedirectScript(false, []), '');
});

test('explicit routes, invalid values and unrelated URLs never redirect', () => {
  for (const path of [
    '/?impl=rattle',
    '/rattle/?impl=go',
    '/rattle/eips/?impl=go',
    '/eips/?impl=unknown',
    '/eips/?impl=rattle&impl=rattle',
    '/privacy/?impl=rattle&impl=go',
    '/404/?impl=rattle',
  ])
    assert.equal(redirect(path), undefined);
});

test('retired Rattle details preserve tracker filters and discard the old fragment', () => {
  assert.equal(retiredIds.size, 96);
  for (const id of [
    'eip-7495',
    'feature-quick-slots',
    'feature-fast-payload-broadcast',
    'feature-transaction-assertions',
  ]) {
    assert.ok(retiredIds.has(id), id);
    const targets = [];
    const location = siteUrl(`/rattle/eips/${id}/?q=8141&impl=go&layer=EL&x=1&x=2#qualification`);
    location.replace = (url) => targets.push(url);
    runInNewContext(trackerRedirect, { URL, location });
    assert.deepEqual(targets, [siteUrl('/rattle/eips/?q=8141&layer=EL&x=1&x=2').href]);
  }
});

test('switches preserve arbitrary repeated keys, filters, fragments and legacy slugs', () => {
  const path = '/eips/?q=8141&layer=EL&type=eip&status=partial&x=1&x=2#fork-hegota';
  const rattle = switchHref(siteUrl(path), 'rattle');
  assert.equal(rattle, '/rattle' + path);
  assert.equal(switchHref(siteUrl(rattle), 'go'), path);
  assert.equal(switchHref(siteUrl('/rattle/#eth-cl-rattle'), 'go'), '/');
  assert.equal(switchHref(siteUrl('/eips/unknown/'), 'rattle', false), '/rattle/');
  for (const { legacyId } of EIPS.filter((e) => e.legacyId)) {
    const href = '/eips/' + legacyId + '/';
    assert.equal(switchHref(siteUrl(href), 'rattle'), '/rattle' + href);
  }
});

test('only tracker navigation propagates its filters', () => {
  const url = siteUrl('/rattle/eips/?q=frame&layer=EL&x=2');
  assert.equal(viewHref('/eips/#fork-i', url), url.pathname + url.search + '#fork-i');
  assert.equal(viewHref('/eips/eip-8141/', url), '/rattle/eips/eip-8141/?q=frame&layer=EL');
  assert.equal(viewHref('/roadmap/#fork-hegota', url), '/rattle/roadmap/#fork-hegota');
  assert.equal(viewHref('/', url), '/rattle/');
  assert.equal(viewHref('https://example.org/', url), 'https://example.org/');
});

test('search promotes exact aliases, matches short tokens and labels cross-view navigation', () => {
  const items = [
    ...destinations,
    {
      kind: 'EIP',
      title: 'EIP-8141: Frame transactions',
      sub: 'Partial',
      summaries: { rattle: 'eth-rattle' },
      layer: 'EL',
      href: '/eips/eip-8141/',
    },
  ];
  const find = (term, path = '/') => searchResults(items, term, siteUrl(path));
  for (const p of projects) {
    assert.equal(find(p.repoName)[0].href, p.href);
    assert.equal(find(p.repoName)[0].opens, 'ETH2030 Rattle');
  }
  for (const word of ['CL', 'validator', 'beacon'])
    assert.equal(find(word)[0].href, '/rattle/#eth-cl-rattle');
  assert.equal(find('EL')[0].href, '/');
  assert.equal(find('EL', '/rattle/')[0].href, '/rattle/#eth-rattle');
  assert.equal(find('EVM')[0].href, '/rattle/#evm-rattle');
  assert.equal(find('leanVM')[0].href, '/rattle/#leanvm-rattle');
  assert.equal(find('rattle').length, 5);
  assert.equal(find('8141', '/rattle/roadmap/')[0].sub, 'eth-rattle');
  assert.equal(find('8141', '/rattle/roadmap/')[0].href, '/rattle/eips/eip-8141/');
  assert.equal(find('#8141')[0].href, '/eips/eip-8141/');
});

test('all evidence has a distinct anchor, an owner, a pinned source and kind-specific scope', () => {
  const ids = [...projects, ...evidence].map(({ id }) => id);
  assert.equal(new Set(ids).size, ids.length);
  for (const r of evidence) {
    assert.ok(reportDate(r) <= reviewed);
    assert.ok(r.source.startsWith(owner(r.project).repo + '/blob/'));
    assert.match(r.source, /\/blob\/[a-f0-9]{40}\//);
    for (const field of ['property', 'version', 'environment', 'result', 'limit']) assert.ok(r[field].trim());
    if (r.kind === 'Proved') assert.ok(r.assumptions);
    if (r.kind === 'Tested') assert.ok(r.unit && r.sample > 0);
    if (r.kind === 'Observed on a devnet') assert.ok(r.visibility && r.date && r.network);
    if (r.kind === 'Planned') assert.ok(r.decision);
  }
  for (const [subject, records] of Object.entries(subjects)) {
    assert.ok(
      ['glamsterdam', 'hegota', 'i', 'signatures', 'proofs', 'registration'].includes(subject) ||
        EIPS.some((e) => e.id === subject),
      subject,
    );
    assert.equal(reportsFor(subject).length, records.length);
  }
});

test('each Rattle headline is one named test sample owned by the linked project', () => {
  for (const project of projects) {
    const { id, label, count } = projectSample(project.id);
    const source = evidence.find((r) => r.id === id);
    assert.equal(source.project, project.id);
    assert.equal(source.kind, 'Tested');
    assert.equal(count, source.sample);
    assert.ok(label.toLowerCase().endsWith(source.unit));
  }
});

test('matrix preserves reviewed cohorts and code-only references without duplicate attribution', () => {
  const numbers = new Set(rattleEips.map((e) => e.number));
  for (const [rows, expected] of [
    [executionRows, 98],
    [consensusRows, 39],
    [vmRows, 37],
  ]) {
    const list = rows.flatMap((r) => r.eips);
    assert.equal(list.length, expected);
    assert.equal(new Set(list).size, expected);
    assert.ok(list.every((n) => numbers.has(n)));
    for (const row of rows) {
      assert.ok(row.line > 0 || (rows === vmRows && row.paths?.length));
      assert.equal(Boolean(row.suite), Boolean(row.state || row.blockchain));
      if (rows !== executionRows) assert.ok(!row.suite);
    }
  }
  assert.equal(executionRows.filter((r) => r.suite && r.eips.length === 1).length, 52);
  assert.deepEqual(
    executionRows.filter((r) => r.suite && r.eips.length > 1).map((r) => r.eips),
    [[7976, 7981]],
  );
  assert.match(references('eip-7976')[0].limit, /share this sample/);
  assert.deepEqual(
    references('eip-8483').map((r) => r.kind),
    ['Tested', 'Source'],
  );
  assert.match(references('eip-8483')[0].description, /138 blockchain/);
  assert.deepEqual(
    references('eip-2537').map((r) => r.kind),
    ['Tested', 'Proved', 'Tested', 'Not applicable'],
  );
  assert.doesNotMatch(entrySummary('eip-8558'), /9,320|Tested/);
  assert.equal(entrySummary('feature-wormholes'), unknown);
  assert.equal(entrySummary('eip-7495'), unknown);
  assert.equal(entrySummary('eip-8288'), unknown);
});

test('code paths and scoped results resolve for the full tracker', () => {
  const rows = [...executionRows, ...consensusRows];
  for (const r of rows) {
    assert.equal(Boolean(r.code), Boolean(r.paths?.length));
    assert.ok(r.paths?.every((p) => !p.includes('..')) ?? true);
  }
  for (const entry of [...EIPS, ...rattleEips]) {
    for (const ref of references(entry.id)) {
      assert.ok(ref.description && ref.limit && owner(ref.project));
      if (ref.kind !== 'Related') assert.ok(ref.links.length);
      for (const [, url] of ref.links) assert.match(url, /\/(?:tree|blob)\/[a-f0-9]{40}\//);
    }
  }
  assert.match(references('eip-8025')[0].description, /26,804/);
  assert.match(references('feature-fast-confirmation')[0].description, /1,686/);
  assert.equal(references('feature-proof-aggregation')[0].kind, 'Related');
  assert.equal(EIPS.find((e) => e.number === 2537).era, 'Pectra');
});

test('Rattle includes every code-backed proposal once and excludes unsupported or indirect references', () => {
  const direct = new Set(
    [...executionRows, ...consensusRows, ...vmRows]
      .filter((row) => row.paths?.length)
      .flatMap((row) => row.eips),
  );
  assert.equal(EIPS.length, 159);
  assert.equal(rattleEips.length, 124);
  assert.equal(rattleEips.length, direct.size);
  assert.deepEqual(new Set(rattleEips.map((entry) => entry.number)), direct);
  assert.ok(rattleGroups.every((group) => group.entries.length > 0));
  assert.equal(rattleEntry('feature-pq-registrations').number, 8483);
  for (const id of ['eip-7495', 'eip-7997', 'eip-8163', 'eip-8025', 'feature-wormholes']) {
    assert.equal(rattleEntry(id), undefined, id);
  }
  for (const e of rattleEips) {
    assert.ok(rattleKeywords(e).includes(e.id));
    assert.equal(e.id, 'eip-' + e.number);
    assert.ok(e.title && e.specUrl && e.projects.length);
    assert.ok(
      references(e.id).some((ref) =>
        ref.links.some(([, url]) => /\/(crates|bin|tests|[^/]+\/src)\//.test(url)),
      ),
      e.id,
    );
    if (!EIPS.some((go) => go.id === e.id)) assert.ok(protocolDescriptions[e.number], e.id);
  }
  assert.deepEqual(rattleEntry('eip-7044').projects, ['eth-cl-rattle']);
  assert.deepEqual(rattleEntry('eip-3155').projects, ['evm-rattle']);
  assert.match(references('eip-3651')[0].description, /72 state and 72 blockchain/);
});

test('search and navigation respect the selected catalogue', () => {
  const items = [
    { kind: 'EIP', view: 'go', title: 'EIP-7495', sub: 'Go', href: '/eips/eip-7495/' },
    { kind: 'EIP', view: 'rattle', title: 'EIP-3651', sub: 'Rattle', href: '/eips/eip-3651/' },
  ];
  assert.deepEqual(searchResults(items, '7495', siteUrl('/rattle/eips/')), []);
  assert.deepEqual(searchResults(items, '3651', siteUrl('/eips/')), []);
  const url = siteUrl('/rattle/eips/?q=3651&project=eth-rattle');
  assert.equal(searchResults(items, '3651', url)[0].href, '/rattle/eips/eip-3651/?q=3651&project=eth-rattle');
});

test('Rattle filters use project and protocol fields independently of Go progress or entry type', () => {
  const find = (changes) => filterRattleGroups({
    layer: 'all', query: '', kind: 'feature', status: 'planned', ...changes,
  }).flatMap(group => group.entries.map(e => e.number));
  assert.equal(find({}).length, 124);
  assert.equal(find({project: 'eth-rattle'}).length, 98);
  assert.equal(find({project: 'eth-cl-rattle'}).length, 39);
  assert.equal(find({project: 'evm-rattle'}).length, 37);
  assert.deepEqual(find({query: '#7044', layer: 'CL'}), [7044]);
  assert.deepEqual(find({query: 'EIP-7044', project: 'eth-rattle'}), []);
  assert.deepEqual(find({query: 'EIP-7495'}), []);
});
