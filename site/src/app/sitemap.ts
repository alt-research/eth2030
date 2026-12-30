import type { MetadataRoute } from 'next';
import { views } from '@/data/projects';
import { bloodCatalogue } from '@/data/bloodCatalogue';
import { rattleEips } from '@/data/rattleCatalogue';
import { EIPS } from '@/data/eips';
import { SITE_URL } from '@/lib/constants';
import { routePath } from '@/lib/implementation';

export const dynamic = 'force-static';

export default function sitemap(): MetadataRoute.Sitemap {
  const paths = ['/', '/roadmap/', '/eips/', '/pq-roadmap/', '/privacy/', '/terms/'];
  const catalogues = { go: EIPS, rattle: rattleEips, blood: bloodCatalogue.entries };
  return views.flatMap((view) =>
    [...paths, ...catalogues[view].map(({ id }) => `/eips/${id}/`)].map((path) => ({
      url: new URL(routePath(path, view), SITE_URL).href,
    })),
  );
}
