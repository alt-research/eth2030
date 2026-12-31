import { catalogue, proposal } from './catalogue.ts';
import type { ClientId, ClientView } from '../data/projects';

export type ClientRecord<V extends ClientView> = {
  number: number;
  project: ClientId<V>;
  path: string;
  supporting?: string;
  references?: [label: string, url: string][];
  scope: string;
};

export type ClientSample<V extends ClientView> = {
  number: number;
  run: { project: ClientId<V>; source: string; revision: string; version: string; date?: string };
  count: number;
  suite: string;
  runner: string;
  detail?: string;
};

export function clientCatalogue<V extends ClientView>(
  view: V, paths: ClientRecord<V>[], samples: ClientSample<V>[],
) {
  const numbers = [...new Set(paths.map(r => r.number))];
  return catalogue(numbers.map(number => {
    const records = paths.filter(r => r.number === number);
    const projects = [...new Set(records.map(r => r.project))];
    const info = proposal(number, projects.includes(`eth-${view}`), projects.includes(`eth-cl-${view}`));
    return {
      ...info,
      // Both reviews cover Engine interactions, without live committee enforcement.
      group: number === 7805 ? 'infra' as const : info.group,
      view, projects, records,
      samples: samples.filter(s => s.number === number),
    };
  }));
}
