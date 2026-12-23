import assert from 'node:assert/strict';
import test from 'node:test';
import { EIPS } from '../src/data/eips.ts';
import { fileRole, sourceReference } from '../src/lib/entryFiles.ts';

test('implementation files link directly, directories and test patterns open their tree', () => {
  assert.equal(sourceReference('bal/types.go').destination, 'blob/master/pkg/bal/types.go');
  assert.equal(sourceReference('core/state/').destination, 'tree/master/pkg/core/state');
  assert.equal(sourceReference('core/state/').name, 'state/');
  const glob = sourceReference('bal/*_test.go');
  assert.equal(glob.destination, 'tree/master/pkg/bal');
  assert.equal(glob.name, '*_test.go');
  assert.equal(glob.path, 'pkg/bal/*_test.go');
});

test('all recorded paths remain copyable and have a concrete repository destination', () => {
  for (const entry of EIPS) {
    for (const file of [...entry.implementation, ...entry.tests]) {
      const ref = sourceReference(file);
      assert.equal(ref.directory + ref.name, `pkg/${file}`);
      assert.equal(ref.path, ref.directory + ref.name);
      assert.match(ref.destination, /^(blob|tree)\/master\/pkg\/.+/);
      assert.doesNotMatch(ref.destination, /\*/);
    }
  }
});

test('each source and test path has a purpose distinct within its list', () => {
  for (const entry of EIPS) {
    for (const files of [entry.implementation, entry.tests]) {
      const roles = files.map(fileRole);
      assert.ok(roles.every(Boolean), entry.id);
      assert.equal(new Set(roles).size, roles.length, entry.id);
    }
  }
  assert.equal(fileRole('bal/scheduler_pipeline.go'), 'Parallel transaction scheduling');
  assert.equal(fileRole('bal/*_test.go'), 'Block access lists');
  assert.equal(fileRole('core/gas/fee.go'), 'Base fee calculation');
});
