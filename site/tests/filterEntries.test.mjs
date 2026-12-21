import assert from 'node:assert/strict';
import test from 'node:test';
import { EIPS } from '../src/data/eips.ts';
import { allEntries, filterEntries } from '../src/lib/filterEntries.ts';

test('empty filters preserve the complete tracker and its order', () => {
  assert.deepEqual(filterEntries(EIPS, allEntries), EIPS);
});

test('number variants, title and Strawmap label find the same EIP', () => {
  const bal = EIPS.find((entry) => entry.number === 7928);
  for (const query of ['7928', ' Eip 7928 ', 'EIP-7928', 'EIP#7928', bal.title, bal.strawmap.item]) {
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
