// Other chains: typed view over src/data/pqai-chains.json.
//
// One entry per chain, built by data/pq/tools/sync_chains.py from the per-chain working folders
// (data/pq/<id>pq/chain.json), which hold the research notes, archived sources and the output of the
// local tracking script. Stages use the tracker's six-step scale, scored separately for user accounts
// and for consensus (validator) signatures; 0 means nothing public yet.
import data from '@/data/pqai-chains.json';

/** How a source was read: opened directly, on X, only through press, or only as a search snippet. */
export type Grade = 'primary' | 'x' | 'press' | 'snippet';
export type Verdict = 'confirmed' | 'partly' | 'unverified' | 'false';

/** `stage` is null where the side does not exist on the chain (Bitcoin has no validator signatures). */
export interface Stage { stage: number | null; label: string; detail: string }
export interface Dated { date: string; text: string; url: string }

export interface Chain {
  id: string;
  name: string;
  kind: string;
  headline: string;
  overview?: string;
  accounts: Stage;
  consensus: Stage;
  x: { handle: string; found_via: string; read: string; posts: { date: string; url: string; summary: string; read: string }[] }[];
  latest: (Dated & { grade: Grade })[];
  next: (Dated & { set_by?: string })[];
  phases?: { name: string; status: string; date: string; detail: string; url: string }[];
  technical?: { topic: string; detail: string; url: string }[];
  people?: { name: string; role: string; url: string }[];
  open: string[];
  claims: { claim: string; verdict: Verdict; url: string; note?: string }[];
  feeds: { type: string; url: string; tested?: boolean; note?: string }[];
  /** Recent items the local tracking script found, newest first. */
  watch?: { date: string; title: string; url: string }[];
}

export interface ChainsData {
  /** Date the entries were last checked against their sources. */
  checked: string;
  /** Names for stages 1-6, shared with the Ethereum tracker. */
  stages: string[];
  chains: Chain[];
}

export const chainsData = data as ChainsData;

/** Chains sorted for the overview: furthest along first, by accounts then consensus, then by name. */
const rank = (s: Stage) => s.stage ?? -1;
export const rankedChains = [...chainsData.chains].sort((a, b) =>
  rank(b.accounts) - rank(a.accounts) || rank(b.consensus) - rank(a.consensus) || a.name.localeCompare(b.name));

export const GRADE_LABEL: Record<Grade, string> = { primary: 'Primary source', x: 'Read on X', press: 'Via press', snippet: 'Search snippet only' };
export const VERDICT_LABEL: Record<Verdict, string> = { confirmed: 'Confirmed', partly: 'Partly right', unverified: 'Unverified', false: 'False' };
