import { bloodCatalogue } from '@/data/bloodCatalogue';
import { forkByName } from '@/data/eips';
import { views } from '@/data/projects';
import { rattleGroups, rattleKeywords } from '@/data/rattleCatalogue';
import { entrySummary } from '@/lib/evidence';
import { searchAliases } from '@/lib/filterEntries';
import { roadmapStatusNames } from '@/lib/roadmap';
import type { SearchItem } from '@/lib/search';
import { trackers } from '@/lib/trackers';

export const dynamic = 'force-static';
export const dynamicParams = false;
export function generateStaticParams() {
  return views.map(view => ({ index: view + '.json' }));
}

export async function GET(_request: Request, { params }: { params: Promise<{ index: string }> }) {
  const { index } = await params;
  const view = views.find(v => index === v + '.json');
  if (!view) return new Response(null, { status: 404 });

  const items = trackers[view].map((entry): SearchItem => {
    const item = {
      kind: 'EIP' as const,
      view,
      title: entry.number ? `EIP-${entry.number}: ${entry.title}` : entry.title,
      layer: entry.layer,
      href: `/eips/${entry.id}/`,
    };
    if ('status' in entry) {
      const status = roadmapStatusNames[entry.status] + ' in ETH2030 Go';
      return {
        ...item,
        status: entry.status,
        group: entry.era ?? forkByName[entry.fork].name,
        sub: entry.placement ? `${entry.placement}. ${entry.specStatus} spec. ${status}.` : status,
        keys: [entry.number, ...searchAliases(entry)].filter(Boolean).join(' '),
      };
    }
    const groups = entry.view === 'blood' ? bloodCatalogue.groups : rattleGroups;
    return {
      ...item,
      projects: entry.projects,
      group: groups.find(g => g.fork.id === entry.group)?.fork.name,
      sub: entry.view === 'blood' ? entry.projects.join(' and ') : entrySummary(entry.id),
      keys: entry.view === 'blood' ? bloodCatalogue.keywords(entry) : rattleKeywords(entry),
    };
  });
  return Response.json(items);
}
