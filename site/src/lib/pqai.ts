// PQAI tracker: typed view over src/data/pqai-tracker.json.
//
// The JSON is a dated snapshot of public sources (EIPs, forum posts, call
// notes, benchmarks) written for a general reader. Text fields may carry
// inline markup that Rich.tsx renders: [label](https://url), **bold** and
// {{id|text}}, which marks a word explained in `glossary`. Update the whole
// file together and bump `snapshot`; stage numbers are this tracker's own
// classification.
//
// The page root carries data-theme ("light" or "dark") once the reader picks
// one; until then the theme follows the system setting. THEME_KEY names the
// localStorage entry that remembers the choice.
import data from '@/data/pqai-tracker.json';
import { THEME_KEY } from '@/app/pqai/wire';

/** Status colour of one tracked part. */
export type Tone = 'ok' | 'mid' | 'warn';
/** Accent class from the page palette. */
export type Accent = 't-lilac' | 't-blue' | 't-mint' | 't-white';

export interface Link { label: string; url: string }

export interface Section { id: string; nav: string; title: string; line: string }

export interface Persona {
  id: string;
  label: string;
  points: { lead: string; text: string }[];
  /** Track cards to read next. */
  tracks: { id: string; name: string }[];
}

export interface Track {
  id: string;
  /** Short badge, usually the EIP number. */
  code: string;
  layer: string;
  name: string;
  /** Plain name for the hero's one-line rows. */
  short: string;
  /** 1-6 on the stage scale; 0 means continuous work with no fork stage. */
  stage: number;
  stageLabel: string;
  /** Filter group, one of `groups[].id`. */
  group: string;
  /** Plain-language summary and why the track matters. */
  plain: string;
  why: string;
  next: string;
  items: { label: string; status: string; tone: Tone }[];
  /** The technical record behind the card. */
  summary: string;
  what: string;
  latest: { date: string; text: string }[];
  open: string[];
  evidence: Link[];
  /** The directory group that lists everything about this track, and its size. */
  links: { group: string; count: number };
}

export interface Chart {
  max: number;
  /** Reference line, in the same unit as the bars. */
  ref?: number;
  refLabel?: string;
  rows: { name: string; note: string; low: number; high: number; label: string; tone: Accent; em: boolean }[];
}

export interface Prover {
  answer: string;
  roles: { role: string; text: string; note: string; tone: Accent }[];
  rows: { work: string; hardware: string; result: string; source: Link }[];
  stepChart: Chart;
  capChart: Chart;
  capacityLead: string;
  capacityRows: { tx: string; gas: string; at60: string; at200: string; proving: string }[];
  capacityNote: string;
  tenKLead: string;
  tenK: string[];
}

/** One entry of the link directory. `kind` is one of `Directory.kinds[].id`. */
export interface DirectoryLink { kind: string; title: string; url: string; host: string; date: string; note: string }

/** Every external link on the page, once each, grouped by workstream. */
export interface Directory {
  total: number;
  kinds: { id: string; tag: string; label: string; count: number }[];
  /** The sites to start with, with a line on why. */
  picks: (DirectoryLink & { why: string })[];
  groups: { id: string; title: string; line: string; items: DirectoryLink[] }[];
}

export interface Size { width: number; height: number }
export interface FigureMeta { alt: string; wide: Size; narrow?: Size }
export type FigureName = 'swap' | 'flow' | 'year' | 'target';

export interface PqaiTracker {
  snapshot: string;
  /** Date of the latest correction pass, when one followed the snapshot. */
  updated: string;
  /** What that pass changed, one item each; rendered as the corrections fold. */
  corrections: string[];
  /** Distinct external sources linked from the page. */
  linkCount: number;
  stages: string[];
  hero: { title: string; dek: string };
  sections: Section[];
  basics: { cards: { q: string; a: string }[]; source: string; personas: Persona[] };
  brief: { label: string; headline: string; text: string; tone: Accent }[];
  calendar: { date: string; title: string; text: string; url: string }[];
  statusWords: Record<Tone, string>;
  partTones: Record<Tone, number>;
  groups: { id: string; label: string; count: number }[];
  tracks: Track[];
  analysis: { title: string; text: string }[];
  prover: Prover;
  kinds: { id: string; letter: string; label: string; tone: Accent }[];
  history: { date: string; text: string; url: string; kind: string; highlight: boolean }[];
  directory: Directory;
  limits: string[];
  glossary: { id: string; title: string; text: string }[];
  links: { pqai27: string; eip8288: string; leanvm: string; simulation: string; ethrex: string; archive: string; efBlog: string; efSep: string; efX: string; devcon: string };
  figures: Record<FigureName, FigureMeta>;
}

export const tracker = data as PqaiTracker;

export const TONES: Tone[] = ['ok', 'mid', 'warn'];

export { THEME_KEY };
/** Runs before first paint, so a remembered theme does not flash the other one. It is passed as
 *  raw markup (see ThemeInit), because React warns about <script> elements it renders itself. */
export const THEME_INIT = `<script>try{var t=localStorage.getItem('${THEME_KEY}');if(t==='light'||t==='dark')document.currentScript.closest('[data-pq-root]').setAttribute('data-theme',t)}catch(e){}</script>`;

/** ETH2030's own tracker entry for a track, where one exists. */
export const siteEntry: Record<string, { label: string; href: string }> = {
  frames: { label: 'ETH2030 status: EIP-8141', href: '/eips/eip-8141/' },
};
