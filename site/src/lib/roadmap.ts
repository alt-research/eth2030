import type { HighlightOptions } from './filterEntries';
import qualification from '@/data/hegota-qualification.json';
import officialScope from '@/data/official-glamsterdam.json';
import { EIPS, type EipEntry, type ForkId, type Layer, type Status } from '@/data/eips';

export const hegotaQualification = qualification;

export const hegotaGroupE = {
  reviewed: qualification.reviewed,
  revision: qualification.mergedRevision,
  plan: 'docs/plans/hegota-e/PLAN.md',
  rows: [
    { id: 'HGT-040–042', title: 'Canonical Heze and Bogotá', status: 'Native implementation', detail: 'Latest EIP-7805/EIP-2718 rules: an 8 KiB limit on canonical transaction bytes, without block/SSZ framing or pooled witnesses. Pinned Heze SSZ/domain and Bogotá versions. Authenticated branch storage, timely/late/equivocation views, requests and failure-atomic ingress remain qualified. Execution validity stays separate from inclusion satisfaction. Local IL selection uses fresh entropy and fair sender queues while preserving nonce prefixes and exact bytes.' },
    { id: 'HGT-043–045', title: 'Builder and native node', status: 'Local qualification', detail: 'Builders execute transactions and enforce EIP-7934 RLP limits. Publication requires a satisfied own IL view; failed IDs remain retryable. Omission checks use transaction-end preconditions and independent gas reservations, ignore type 3 and never run the candidate. Version-3 caches reevaluate older views; the unmerged byte-budget exemption remains disabled. Changed retained IL views produce local diagnostics without changing last-submitted-view behavior.' },
    { id: 'HGT-046', title: 'AA-VOPS / Profile 2', status: 'Specification gate', detail: 'Informational EIP-8369 reference predicates require an explicit frozen research model, with production callers rejected by an AST regression. Consensus activation stays disabled pending a Standards Track claims, state-diff, replay and ePBS specification.' },
    { id: 'HGT-047', title: 'Gossip to fork choice', status: 'Schema-2 independent control passed', detail: 'PR #173 qualifies two pinned Lighthouse/native-EL pairs with exact finalized bids, real VALID/false omission, CL fork choice, raw independent admission and retained restart views. Malformed, nonce and actual full-capacity exemptions passed. Exhaustive reqresp / BeaconBlocksByHead fork contexts and mixed-client release coverage remain HGT-070/080 work.' },
    { id: 'HGT-048', title: 'Post-quantum IL resources', status: 'Bounded network measurements', detail: 'Real verification and local SSZ/BLS checks are joined by 64 matched signed network samples at the PR #173 tested source: 8,183 transaction bytes per IL, within the unchanged 8 KiB limit. Docker-host carriage does not qualify PQ validity/replay. Omitted witness transport and public network tails remain unqualified.' },
  ],
};

type RoadmapStage = HighlightOptions & {
  id: ForkId;
  name: string;
  glyph: string;
  heading: string;
  description: string;
};

export const roadmapStages: RoadmapStage[] = [
  {
    id: 'glamsterdam', name: 'Glamsterdam', glyph: 'G*', heading: 'Scale the execution layer',
    description: 'Split block production roles and track state access.',
    examples: ['eip-7708', 'eip-7843'],
  },
  {
    id: 'hegota', name: 'Hegotá', glyph: 'H*', heading: 'Open the protocol',
    description: 'Support Frame transactions and post-quantum key registration for validators and builders.',
    // EIP-8081 (2026-12-11) supersedes the November Strawmap headliners.
    highlightIds: ['eip-8141', 'feature-pq-registrations'],
  },
  {
    id: 'i', name: 'I*', glyph: 'I*', heading: 'The next foundations',
    description: 'Decouple consensus and adopt binary state trees.',
    examples: ['eip-7864', 'eip-7999'],
  },
  {
    id: 'j', name: 'J*', glyph: 'J*', heading: 'Towards post-quantum',
    description: 'Test post-quantum attestations and data sampling.',
  },
  {
    id: 'k', name: 'K*', glyph: 'K*', heading: 'Proofs and state',
    description: 'Require execution proofs and decentralize storage.',
  },
  {
    id: 'l', name: 'L*', glyph: 'L*', heading: 'The longer horizon',
    description: 'Target one-round finality and support native rollups.',
    examples: ['feature-1-round-finality'],
  },
];

export const roadmapStatuses: Status[] = ['complete', 'substantial', 'functional', 'partial', 'referenced', 'planned'];
export const roadmapStatusNames: Record<Status, string> = { complete: 'Complete', substantial: 'Substantial', functional: 'Functional', partial: 'Partial', referenced: 'Referenced', planned: 'Planned' };

// These positions follow the EF drawing where the older tracker differs.
export function roadmapFork(entry: EipEntry): ForkId {
  if (entry.id === 'feature-leanvm-pq-proofs') return 'i';
  if (entry.id === 'feature-ethp2p-unification') return 'l';
  return entry.fork;
}

export function roadmapLayer(entry: EipEntry): Layer {
  // EIP-8483 requests originate on the EL and are recorded on the CL.
  if (entry.id === 'feature-pq-registrations') return 'cross';
  if (['feature-fast-payload-broadcast', 'feature-ethp2p-unification', 'eip-8077'].includes(entry.id)) return 'EL';
  return entry.layer;
}

export function roadmapProgress(fork: ForkId) {
  const entries = fork === 'glamsterdam'
    ? EIPS.filter(entry => entry.number !== null && officialScope.scheduledCore.includes(entry.number))
    : EIPS.filter(entry => roadmapFork(entry) === fork && entry.strawmap);
  const counts = Object.fromEntries(roadmapStatuses.map(status => [status, entries.filter(entry => entry.status === status).length])) as Record<Status, number>;
  const completePercentage = entries.length ? Math.round((counts.complete / entries.length) * 100) : null;
  return { entries, counts, completePercentage };
}

export function groupRoadmapNodes(entries: EipEntry[]) {
  const groups = new Map<string, EipEntry[]>();
  for (const entry of entries) {
    const key = `${roadmapLayer(entry)}:${entry.strawmap?.item ?? entry.id}`;
    groups.set(key, [...(groups.get(key) ?? []), entry]);
  }
  return [...groups.values()];
}

export const laterProofEntries = EIPS.filter(entry => officialScope.laterProofEntries.includes(entry.id));
