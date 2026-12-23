import type { HighlightOptions } from './filterEntries';
import qualification from '@/data/hegota-qualification.json';
import officialScope from '@/data/official-glamsterdam.json';
import { EIPS, forkByName, izarDecision, hegotaSources, pqOrbit, type EipEntry, type ForkId, type Status } from '@/data/eips';

export const hegotaQualification = qualification;

export const hegotaGroupE = {
  reviewed: qualification.reviewed,
  revision: qualification.mergedRevision,
  plan: 'docs/plans/hegota-e/PLAN.md',
  rows: [
    { id: 'HGT-040–042', title: 'Canonical Heze and Bogotá', status: 'Native implementation', detail: 'Tested EIP-7805/EIP-2718 profile with an 8 KiB limit on canonical transaction bytes, without block/SSZ framing or pooled witnesses. Pinned Heze SSZ/domain and Bogotá versions. Authenticated branch storage, timely/late/equivocation views, requests and failure-atomic ingress remain qualified. Execution validity stays separate from inclusion satisfaction. Local IL selection uses fresh entropy and fair sender queues while preserving nonce prefixes and exact bytes.' },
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
  scheduledOn?: string;
};

export const roadmapStages: RoadmapStage[] = [
  {
    id: 'glamsterdam', name: forkByName.glamsterdam.name, glyph: 'G*', heading: 'Scale the execution layer',
    description: 'Split block production roles and track state access.',
    examples: ['eip-7708', 'eip-7843'],
  },
  {
    id: 'hegota', name: forkByName.hegota.name, glyph: 'H*', heading: 'Frame transactions and key migration',
    description: 'Frame transactions, post-quantum account migration, and validator and builder key registration.',
    scheduledOn: hegotaSources.execution.date,
    highlightIds: ['eip-8141', 'eip-8483'],
  },
  {
    id: 'i', name: forkByName.i.name, glyph: 'I', heading: `${pqOrbit.title} (EIP-${pqOrbit.number})`,
    description: 'Switch validator consensus to post-quantum signatures with PQ Orbit.',
    scheduledOn: izarDecision.date,
    highlightIds: [pqOrbit.id],
  },
  {
    id: 'j', name: forkByName.j.name, glyph: 'J*', heading: 'Provisional research',
    description: 'Explore binary state trees, partial state and blob recovery.',
    examples: ['eip-8288', 'eip-7864', 'feature-distributed-blob-reconstruction'],
  },
  {
    id: 'k', name: forkByName.k.name, glyph: 'K*', heading: 'Proofs and state',
    description: 'Study execution proofs, distributed state and resource pricing.',
    examples: ['feature-mandatory-proofs', 'feature-decentralized-state', 'eip-7999'],
  },
  {
    id: 'l', name: forkByName.l.name, glyph: 'L*', heading: 'The longer horizon',
    description: 'Target one-round finality and support native rollups.',
    examples: ['feature-1-round-finality', 'eip-8079'],
  },
];

export const roadmapStatuses: Status[] = ['complete', 'substantial', 'functional', 'partial', 'referenced', 'planned'];
export const roadmapStatusNames: Record<Status, string> = { complete: 'Complete', substantial: 'Substantial', functional: 'Functional', partial: 'Partial', referenced: 'Referenced', planned: 'Planned' };

export function roadmapProgress(fork: ForkId) {
  const entries = EIPS.filter((entry) => {
    if (fork === 'glamsterdam') return entry.number !== null && officialScope.scheduledCore.includes(entry.number);
    if (entry.fork !== fork) return false;
    if (fork === 'i') return entry.placement === 'Scheduled for Inclusion';
    return fork === 'hegota' || fork === 'longer' || entry.placement || entry.strawmap;
  });
  const counts = Object.fromEntries(roadmapStatuses.map(status => [status, entries.filter(entry => entry.status === status).length])) as Record<Status, number>;
  const completePercentage = entries.length ? Math.round((counts.complete / entries.length) * 100) : null;
  return { entries, counts, completePercentage };
}

export function groupRoadmapNodes(entries: EipEntry[]) {
  const groups = new Map<string, EipEntry[]>();
  for (const entry of entries) {
    const key = `${entry.layer}:${entry.strawmap?.item ?? entry.id}`;
    groups.set(key, [...(groups.get(key) ?? []), entry]);
  }
  return [...groups.values()];
}

export const laterProofEntries = EIPS.filter(entry => officialScope.laterProofEntries.includes(entry.id));
