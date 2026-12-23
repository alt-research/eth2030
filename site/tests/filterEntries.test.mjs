import assert from 'node:assert/strict';
import test from 'node:test';
import { EIPS, getEntry, hegotaDecision } from '../src/data/eips.ts';
import {
  allEntries,
  filterEntries,
  filterUrl,
  matchContext,
  normalizeQuery,
  readFilters,
  openWorkByUpgrade,
  pendingByPhase,
  statusTotals,
  upgradeHighlights,
} from '../src/lib/filterEntries.ts';

test('upgrade highlights prefer headliners without reordering the full tracker', () => {
  const other = { id: 'other' };
  const first = { id: 'first', strawmap: { headliner: true } };
  const second = { id: 'second', strawmap: { headliner: true } };
  const entries = Object.freeze([other, first, second]);
  assert.deepEqual(upgradeHighlights(entries), [first, second]);
  assert.deepEqual(upgradeHighlights([other, first]), [first, other]);
  assert.deepEqual(upgradeHighlights([other]), [other]);
  assert.deepEqual(upgradeHighlights([]), []);
});

test('highlights keep examples in scope, skip duplicates and cap the preview at four', () => {
  const entries = ['a', 'b', 'c', 'd', 'e'].map((id) => ({ id, strawmap: { headliner: id === 'd' } }));
  const ids = (examples) => upgradeHighlights(entries, { examples }).map((entry) => entry.id);
  assert.deepEqual(ids(['absent', 'd']), ['d', 'a']);
  assert.deepEqual(ids(['c', 'b', 'c']), ['d', 'c', 'b']);
  assert.deepEqual(ids(['b', 'a', 'e', 'c']), ['d', 'b', 'a', 'e']);
});

test('explicit Hegotá highlights never backfill from declined Strawmap proposals', () => {
  const entries = EIPS.filter((entry) => entry.fork === 'hegota');
  const highlightIds = ['eip-8141', 'eip-8483'];
  const preview = (items) => upgradeHighlights(items, { highlightIds }).map((entry) => entry.id);
  assert.deepEqual(preview(entries), highlightIds);
  assert.deepEqual(preview(entries.filter((entry) => entry.id !== 'eip-8141')), ['eip-8483']);
  assert.deepEqual(preview(entries.filter((entry) => !highlightIds.includes(entry.id))), []);
});

test('open work keeps the chart order and placement, excluding completed entries and empty upgrades', () => {
  const done = { id: 'done', status: 'complete' };
  const remapped = { id: 'sample', fork: 'j', status: 'functional' };
  const planned = { id: 'planned', status: 'planned' };
  const result = openWorkByUpgrade([
    { stage: { id: 'glamsterdam', name: 'Glamsterdam' }, entries: [done] },
    { stage: { id: 'i', name: 'Izar' }, entries: [remapped, done] },
    { stage: { id: 'j', name: 'J*' }, entries: [] },
    { stage: { id: 'k', name: 'K*' }, entries: [planned] },
  ]);
  assert.deepEqual(result, {
    total: 2,
    phases: [
      { id: 'i', name: 'Izar', entries: [remapped] },
      { id: 'k', name: 'K*', entries: [planned] },
    ],
  });
});

test('the roadmap includes zero-count upgrades and counts later proposals separately', () => {
  const done = { id: 'done', status: 'complete' };
  const entry = { id: 'entry', status: 'partial' };
  const proposal = { id: 'proposal', status: 'functional' };
  const { phases, total } = pendingByPhase([
    { stage: { id: 'glamsterdam', name: 'Glamsterdam' }, entries: [done] },
    { stage: { id: 'i', name: 'Izar' }, entries: [entry] },
    { stage: { id: 'longer', name: 'Later proof proposals' }, entries: [proposal] },
  ]);
  assert.equal(total, 2);
  assert.deepEqual(
    phases.map(({ id, entries }) => [id, entries]),
    [
      ['glamsterdam', []],
      ['i', [entry]],
      ['longer', [proposal]],
    ],
  );
});

test('empty filters preserve the complete tracker and its order', () => {
  assert.deepEqual(filterEntries(EIPS, allEntries), EIPS);
});

test('number variants, title and Strawmap label find the same EIP', () => {
  const bal = EIPS.find((entry) => entry.number === 7928);
  for (const query of ['7928', '#7928', ' Eip 7928 ', 'EIP-7928', 'EIP#7928', bal.title, bal.strawmap.item]) {
    assert.ok(filterEntries(EIPS, { ...allEntries, query }).includes(bal), query);
  }
});

test('layer, status and query intersect even when no entries remain', () => {
  const filters = { layer: 'EL', status: 'complete', query: 'EIP-7928' };
  assert.deepEqual(
    filterEntries(EIPS, filters).map((entry) => entry.number),
    [7928],
  );
  assert.deepEqual(filterEntries(EIPS, { ...filters, layer: 'CL' }), []);
  assert.deepEqual(filterEntries(EIPS, { ...filters, status: 'planned' }), []);
});

test('status counts respect query and layer while previewing other statuses', () => {
  const filters = { query: 'EIP 7928', layer: 'EL', status: 'planned' };
  const { total, counts } = statusTotals(EIPS, filters);
  assert.equal(total, 1);
  assert.equal(counts.get('complete'), 1);
  assert.equal(statusTotals(EIPS, { ...filters, layer: 'CL' }).total, 0);
  assert.equal(filters.status, 'planned');
});

test('status counts match each button’s results for the full index and filtered subsets', () => {
  for (const layer of ['all', 'CL', 'DL', 'EL', 'cross']) {
    const filters = { ...allEntries, layer };
    const { total, counts } = statusTotals(EIPS, filters);
    assert.equal(total, filterEntries(EIPS, filters).length);
    for (const status of new Set(EIPS.map((entry) => entry.status))) {
      assert.equal(counts.get(status) ?? 0, filterEntries(EIPS, { ...filters, status }).length);
    }
  }
});

test('entry types split the inventory by number and narrow the status totals', () => {
  const proposals = filterEntries(EIPS, { ...allEntries, kind: 'eip' });
  const features = filterEntries(EIPS, { ...allEntries, kind: 'feature' });
  assert.deepEqual(
    proposals,
    EIPS.filter((e) => e.number !== null),
  );
  assert.deepEqual(
    features,
    EIPS.filter((e) => e.number === null),
  );
  for (const [kind, subset] of [
    ['feature', features],
    ['eip', proposals],
  ]) {
    const filters = { ...allEntries, layer: 'CL', status: 'functional' };
    assert.deepEqual(statusTotals(EIPS, { ...filters, kind }), statusTotals(subset, filters));
    assert.deepEqual(filterEntries(EIPS, { ...filters, kind }), filterEntries(subset, filters));
  }
});

test('tracker URLs restore valid filters and clear stale group anchors without dropping other params', () => {
  const start = new URL('https://example.org/eips/?ref=map#fork-i');
  const filters = { kind: 'eip', status: 'functional', layer: 'EL', query: '#7928 & BALs' };
  const url = filterUrl(start, filters);
  assert.equal(url.hash, '');
  assert.deepEqual(readFilters(url.searchParams, ['functional']), filters);
  assert.equal(filterUrl(url, allEntries).href, 'https://example.org/eips/?ref=map');
  assert.deepEqual(readFilters(new URLSearchParams('layer=na&status=other&type=invalid'), []), allEntries);
  assert.equal(readFilters(filterUrl(start, { ...allEntries, query: 'all' }).searchParams, []).query, 'all');
});

test('search exposes the reason for category and alias matches without repeating visible fields', () => {
  const entry = EIPS.find((e) => e.number === 7928);
  assert.equal(matchContext(entry, normalizeQuery('EIP #7928')), undefined);
  assert.equal(matchContext(entry, normalizeQuery('Block-Level access')), undefined);
  assert.equal(matchContext(entry, normalizeQuery('Block access')), 'Block access lists');
  assert.equal(matchContext(entry, normalizeQuery(entry.category)), entry.category);
  const alias = { ...entry, strawmap: { item: 'Alternate name' } };
  assert.equal(matchContext(alias, 'alternate'), alias.strawmap.item);
});

test('historical entries are discoverable by tracker group and upgrade period', () => {
  const historical = EIPS.filter((entry) => entry.fork === 'pre');
  assert.deepEqual(filterEntries(EIPS, { ...allEntries, query: 'Pre-Glamsterdam' }), historical);
  const query = 'constantinople';
  const matches = filterEntries(EIPS, { ...allEntries, query });
  assert.ok(matches.some((entry) => entry.number === 150));
  assert.equal(matchContext(matches.find((entry) => entry.number === 150), query), 'Frontier–Constantinople');
});

test('fork searches and pending work match the December Hegotá snapshot', () => {
  const search = (query) => filterEntries(EIPS, { ...allEntries, query });
  const scheduled = EIPS.filter((entry) => entry.fork === 'hegota');
  assert.deepEqual(search('Hegota'), scheduled);
  assert.deepEqual(search('Hegotá'), scheduled);
  assert.deepEqual(search('Izar'), EIPS.filter((entry) => entry.fork === 'i'));
  assert.deepEqual(scheduled.map((e) => e.number).sort(), [7851, 8015, 8141, 8151, 8163, 8365, 8483]);
  assert.deepEqual(scheduled.filter((e) => e.informational).map((e) => e.number), [8163]);
  assert.equal(getEntry('eip-8483').layer, 'cross');
  assert.equal(getEntry('eip-8163').specStatus, 'Review');
  for (const entry of scheduled) assert.match(hegotaDecision(entry), /^Scheduled for Hegotá/);
  const { phases } = pendingByPhase([{ stage: { id: 'hegota', name: 'Hegotá' }, entries: scheduled }]);
  assert.deepEqual(phases[0].entries, scheduled);
  for (const number of [7805, 7807, 7906, 8077, 8198, 8250, 8272, 8411]) {
    const entry = getEntry('eip-' + number);
    assert.equal(entry.fork, 'longer');
    assert.equal(hegotaDecision(entry), 'Declined for Hegotá');
    assert.equal(entry.strawmap, undefined);
    assert.equal(entry.specStatus, 'Draft');
  }
  assert.equal(getEntry('eip-7916').fork, 'glamsterdam');
  assert.equal(getEntry('eip-7916').specStatus, 'Last Call');
  assert.equal(getEntry('eip-7691').era, 'Pectra');
  assert.equal(getEntry('eip-7898').specStatus, 'Stagnant');
});

test('feature links resolve to one numbered tracker record and nonce proposals stay distinct', () => {
  for (const [slug, number] of [['pq-registrations', 8483], ['quick-slots', 8198],
    ['transaction-assertions', 7906], ['fast-payload-broadcast', 8411]]) {
    const entry = getEntry('feature-' + slug);
    assert.equal(entry, getEntry('eip-' + number));
    assert.deepEqual(EIPS.filter((e) => e.number === number), [entry]);
    assert.deepEqual(filterEntries(EIPS, { ...allEntries, query: '#' + number }), [entry]);
  }
  for (const [query, number] of [['keyed nonces', 8250], ['recent roots', 8272], ['eth/XX', 8077]]) {
    assert.deepEqual(filterEntries(EIPS, { ...allEntries, query }).map((e) => e.number), [number]);
  }
});

test('roadmap research follows the 14 December drawing without expanding scheduled Hegotá', () => {
  const groups = {
    i: [],
    j: [7864, 'pureth-purges', 'decoupled-consensus', 'distributed-blob-reconstruction', 'validity-only-partial-state'],
    k: [7999, 'tapered-issuance-burn', 'payload-sampling', 'evmify-long-tail-precompiles', 'leancl-stf',
      'mandatory-proofs', 'decentralized-state', 'remove-blob-transactions'],
    l: [8079, 'ethp2p-unification', '1-round-finality', 'attester-proposer-separation', 'tech-debt-reset',
      'real-time-cl-asm-proofs'],
    longer: ['lean-sphincs-pq-transactions', 'leanvm-pq-proofs', 'leanxmss-pq-attestations', 'leanda-pq-sampling', 'leanpcs-frames'],
  };
  for (const [fork, ids] of Object.entries(groups)) {
    const expected = ids.map((id) => typeof id === 'number' ? 'eip-' + id : 'feature-' + id);
    const entries = EIPS.filter((e) => e.fork === fork && e.strawmap && (fork !== 'longer' || expected.includes(e.id)));
    assert.deepEqual(entries.map((e) => e.id).sort(), expected.sort(), fork);
    for (const entry of entries) {
      assert.ok(entry.summary && !entry.strawmap.headliner, entry.id);
      if (entry.number) assert.equal(entry.specStatus, 'Draft');
    }
  }
  assert.equal(getEntry('eip-8079').completeness, undefined);
});

test('research aliases and supporting drafts find the prototype without creating numbered rows', () => {
  for (const [query, id] of [['#8371', 'distributed-blob-reconstruction'], ['RowDAS', 'distributed-blob-reconstruction'],
    ['#8363', 'tapered-issuance-burn'], ['leanCL STF', 'leancl-stf'], ['PQ Gasper', 'leanxmss-pq-attestations']]) {
    const matches = filterEntries(EIPS, { ...allEntries, query });
    assert.deepEqual(matches.map((entry) => entry.id), ['feature-' + id]);
    assert.ok(matchContext(matches[0], normalizeQuery(query)));
  }
});

test('Izar tracks the scheduled Orbit headliner independently of specification and code status', () => {
  const orbit = getEntry('eip-8558');
  assert.deepEqual(EIPS.filter((entry) => entry.fork === 'i'), [orbit]);
  assert.equal(orbit.layer, 'CL');
  assert.equal(orbit.placement, 'Scheduled for Inclusion');
  assert.equal(orbit.specStatus, 'Draft');
  assert.equal(orbit.status, 'planned');
  assert.deepEqual([...orbit.implementation, ...orbit.tests], []);
  for (const query of ['Izar', 'PQ Orbit', '#8558', 'EIP 8558', 'Scheduled for Inclusion', orbit.title]) {
    assert.deepEqual(filterEntries(EIPS, { ...allEntries, query }), [orbit], query);
  }
  assert.deepEqual(pendingByPhase([{ stage: { id: 'i', name: 'Izar' }, entries: [orbit] }]).phases[0].entries, [orbit]);
  for (const number of [7251, 7549]) assert.equal(getEntry('eip-' + number).era, 'Pectra');
});

test('the aggregation candidate stays separate from Frame transactions and consensus', () => {
  const candidate = getEntry('eip-8288');
  assert.equal(candidate.fork, 'j');
  assert.equal(candidate.placement, 'J* candidate');
  assert.equal(candidate.specStatus, 'Draft');
  assert.equal(candidate.status, 'partial');
  assert.equal(getEntry('eip-8141').fork, 'hegota');
  assert.deepEqual(filterEntries(EIPS, { ...allEntries, query: 'transaction aggregation' }), [candidate]);
});
