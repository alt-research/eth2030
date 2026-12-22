import assert from 'node:assert/strict';
import test from 'node:test';
import { EIPS } from '../src/data/eips.ts';
import { mechanismFor } from '../src/lib/mechanisms.ts';
import { feeCap, feeSplit, tipCap } from '../src/lib/feeExample.ts';

test('each tracked proposal and feature has a concise, distinct mechanism and real related entries', () => {
  const ids = new Set(EIPS.map((entry) => entry.id));
  const purposes = new Set();
  for (const entry of EIPS) {
    const { purpose, diagram, note, related } = mechanismFor(entry);
    assert.ok(purpose.length && purpose.length <= 155, entry.id);
    assert.ok(note.length && note.length <= 210, entry.id);
    assert.ok(!purposes.has(purpose), entry.id);
    purposes.add(purpose);
    assert.ok(related.length >= 2 && related.length <= 3, entry.id);
    assert.equal(new Set(related).size, related.length, entry.id);
    for (const id of related) {
      assert.ok(ids.has(id), id);
      assert.notEqual(id, entry.id);
    }
    if (diagram[0] === 'compare') {
      assert.ok(diagram[2] > 0 && diagram[4] > 0, entry.id);
    }
  }
  assert.throws(() => mechanismFor({ number: null, id: 'feature-missing' }), /Missing overview/);
});

test('interactive and static illustrations match the proposal mechanism', () => {
  for (const [number, kind] of [
    [1559, 'fees'],
    [7928, 'schedule'],
    [7732, 'auction'],
    [7805, 'inclusion'],
    [8159, 'exchange'],
    [7594, 'cells'],
    [8136, 'recover'],
    [8141, 'frames'],
    [4844, 'blobs'],
    [3540, 'packet'],
    [7864, 'tree'],
    [3855, 'opcode'],
    [2935, 'history'],
    [7251, 'compare'],
  ]) {
    const entry = EIPS.find((e) => e.number === number);
    assert.equal(mechanismFor(entry).diagram[0], kind);
  }
});

test('per-gas fee split caps the tip and never bills the unused allowance', () => {
  for (let base = 1; base <= feeCap; base++) {
    const { tip, paid, unused } = feeSplit(base);
    assert.equal(paid + unused, feeCap);
    assert.equal(base + tip, paid);
    assert.ok(unused >= 0 && tip >= 0 && tip <= tipCap);
  }
  assert.deepEqual(feeSplit(18), { tip: 3, paid: 21, unused: 9 });
  assert.deepEqual(feeSplit(29), { tip: 1, paid: 30, unused: 0 });
  assert.deepEqual(feeSplit(30), { tip: 0, paid: 30, unused: 0 });
});
