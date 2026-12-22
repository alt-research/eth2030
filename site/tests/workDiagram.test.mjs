import assert from 'node:assert/strict';
import test from 'node:test';
import { workBranch } from '../src/lib/workDiagram.ts';

test('a single remaining entry occupies one row', () => {
  assert.equal(workBranch(0, 1).span, 1);
});

test('work links follow tracker order down each side and match their branch centers', () => {
  for (const total of [2, 3, 4, 5, 6, 7, 8]) {
    const branches = Array.from({ length: total }, (_, i) => workBranch(i, total));
    const left = branches.filter(branch => branch.left);
    const right = branches.filter(branch => !branch.left);
    assert.deepEqual([...left, ...right], branches);
    assert.equal(left.length, Math.floor(total / 2));
    const rows = left.length * right.length;
    for (const side of [left, right]) {
      let offset = 0;
      for (const { span, path } of side) {
        const y = Number(path.split(' ')[1]);
        assert.equal(y, 270 * ((offset + span / 2) / rows - 0.5));
        offset += span;
      }
      assert.equal(offset, rows);
    }
  }
});
