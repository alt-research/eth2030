// These notes describe the reviewed snapshot. Changing the revision requires
// checking all six destinations and the limitations beside them together.
export const revision = '81951e52373bebb01405c9cefadc39ff3b6304d3';

export const directions = [
  {
    id: 'registration',
    title: 'PQ key registration',
    evidence: [
      ['Registry source', 'blob', 'crypto/pqc/pubkey_registry.go'],
      ['Unit tests', 'blob', 'crypto/pqc/pubkey_registry_test.go'],
    ],
  },
  {
    id: 'signatures',
    title: 'Signatures and attestations',
    evidence: [
      ['Cryptography code', 'tree', 'crypto/pqc'],
      ['Attestation code and tests', 'tree', 'consensus/pq'],
    ],
  },
  {
    id: 'proofs',
    title: 'Proofs and data availability',
    evidence: [
      ['Proof code', 'tree', 'proofs'],
      ['Data availability code', 'tree', 'das'],
    ],
  },
] as const;

export type Direction = (typeof directions)[number]['id'];

export function evidencePath(kind: 'blob' | 'tree', path: string) {
  return `${kind}/${revision}/pkg/${path}`;
}
