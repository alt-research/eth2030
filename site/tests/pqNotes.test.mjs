import assert from 'node:assert/strict';
import test from 'node:test';
import { directions, evidencePath, revision } from '../src/app/pq-roadmap/evidence.ts';

test('PQ research directions keep both evidence links on the reviewed revision', () => {
  assert.equal(revision, '81951e52373bebb01405c9cefadc39ff3b6304d3');
  const destinations = Object.fromEntries(
    directions.map(({ id, evidence }) => [id, evidence.map(([, kind, path]) => evidencePath(kind, path))]),
  );
  assert.deepEqual(destinations, {
    registration: [
      `blob/${revision}/pkg/crypto/pqc/pubkey_registry.go`,
      `blob/${revision}/pkg/crypto/pqc/pubkey_registry_test.go`,
    ],
    signatures: [`tree/${revision}/pkg/crypto/pqc`, `tree/${revision}/pkg/consensus/pq`],
    proofs: [`tree/${revision}/pkg/proofs`, `tree/${revision}/pkg/das`],
  });
});
