import test from 'node:test';
import assert from 'node:assert/strict';
import { runInNewContext } from 'node:vm';
import { currentView, siteUrl, switchHref, viewHref, VIEW_INIT } from '../src/lib/implementation.ts';
import { projects, owner } from '../src/data/projects.ts';
import { evidence, subjects, reportDate, reviewed } from '../src/data/evidence.ts';
import { consensusRows, executionRows, vmRows } from '../src/data/rattleEntries.ts';
import { EIPS } from '../src/data/eips.ts';
import { references, entrySummary, reportsFor, projectSample, unknown } from '../src/lib/evidence.ts';
import { destinations, searchResults } from '../src/lib/search.ts';

test('static view resolves clean overviews and the shared bootstrap agrees with the hydrated view', () => {
  for (const [path, expected] of [
    ['/?impl=rattle', 'go'],
    ['/rattle/?impl=go', 'rattle'],
    ['/rattle/', 'rattle'],
    ['/eips/?impl=rattle&impl=rattle', 'go'],
    ['/privacy/?impl=rattle&impl=go', 'go'],
    ['/roadmap/?impl=none', 'go'],
    ['/pq-roadmap/?impl=rattle#proofs', 'rattle'],
    ['/terms/?impl=rattle', 'rattle'],
    ['/eips/feature-pq-registrations/?impl=rattle', 'rattle'],
    ['/404/?impl=rattle', 'go'],
  ]) {
    const location = siteUrl(path);
    const dataset = {};
    runInNewContext(VIEW_INIT.slice(8, -9), { location, URL, document: { documentElement: { dataset } } });
    assert.equal(currentView(location), expected);
    assert.equal(dataset.resolving, expected === 'rattle' && !path.startsWith('/rattle/') ? 'rattle' : undefined);
  }
});

test('switches preserve arbitrary repeated keys, filters, fragments and legacy slugs', () => {
  const path = '/eips/?q=8141&layer=EL&type=eip&status=partial&x=1&x=2#fork-hegota';
  const rattle = switchHref(siteUrl(path), 'rattle');
  assert.equal(rattle, path.replace('#', '&impl=rattle#'));
  assert.equal(switchHref(siteUrl(rattle), 'go'), path);
  assert.equal(switchHref(siteUrl('/rattle/#eth-cl-rattle'), 'go'), '/');
  assert.equal(switchHref(siteUrl('/eips/unknown/'), 'rattle', false), '/rattle/');
  for (const { legacyId } of EIPS.filter((e) => e.legacyId)) {
    const href = '/eips/' + legacyId + '/';
    assert.equal(switchHref(siteUrl(href), 'rattle'), href + '?impl=rattle');
  }
});

test('only tracker navigation propagates its filters', () => {
  const url = siteUrl('/eips/?q=frame&layer=EL&impl=rattle&x=2');
  assert.equal(viewHref('/eips/#fork-i', url), url.pathname + url.search + '#fork-i');
  assert.equal(viewHref('/eips/eip-8141/', url), '/eips/eip-8141/?q=frame&layer=EL&impl=rattle');
  assert.equal(viewHref('/roadmap/#fork-hegota', url), '/roadmap/?impl=rattle#fork-hegota');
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
      rattleSub: 'eth-rattle',
      layer: 'EL',
      href: '/eips/eip-8141/',
    },
  ];
  const find = (term, path = '/') => searchResults(items, term, siteUrl(path));
  for (const p of projects) {
    assert.equal(find(p.repoName)[0].href, p.href);
    assert.equal(find(p.repoName)[0].opens, 'ETH2030 Rattle');
  }
  for (const word of ['CL', 'validator', 'beacon']) assert.equal(find(word)[0].href, '/rattle/#eth-cl-rattle');
  assert.equal(find('EL')[0].href, '/');
  assert.equal(find('EL', '/rattle/')[0].href, '/rattle/#eth-rattle');
  assert.equal(find('EVM')[0].href, '/rattle/#evm-rattle');
  assert.equal(find('leanVM')[0].href, '/rattle/#leanvm-rattle');
  assert.equal(find('rattle').length, 5);
  assert.equal(find('8141', '/roadmap/?impl=rattle')[0].sub, 'eth-rattle');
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
  const numbers = new Set(EIPS.map((e) => e.number));
  for (const [rows, expected] of [
    [executionRows, 55],
    [consensusRows, 22],
    [vmRows, 22],
  ]) {
    const list = rows.flatMap((r) => r.eips);
    assert.equal(list.length, expected);
    assert.equal(new Set(list).size, expected);
    assert.ok(list.every((n) => numbers.has(n)));
    for (const row of rows) {
      assert.ok(row.line > 0);
      assert.equal(Boolean(row.suite), Boolean(row.state || row.blockchain));
      if (rows !== executionRows) assert.ok(!row.suite);
    }
  }
  assert.equal(executionRows.filter((r) => r.suite && r.eips.length === 1).length, 44);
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
  for (const entry of EIPS) {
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
