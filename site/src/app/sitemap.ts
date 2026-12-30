import type { MetadataRoute } from 'next';
import { rattleEips } from '@/data/rattleCatalogue';
import { EIPS } from '@/data/eips';
import { SITE_URL } from '@/lib/constants';
import { routePath } from '@/lib/implementation';

export const dynamic = 'force-static';

export default function sitemap(): MetadataRoute.Sitemap {
  const paths = ['/', '/roadmap/', '/eips/', '/pq-roadmap/', '/privacy/', '/terms/'];
  return (['go', 'rattle'] as const).flatMap((view) =>
    [...paths, ...(view === 'go' ? EIPS : rattleEips).map(({ id }) => `/eips/${id}/`)].map((path) => ({
      url: new URL(routePath(path, view), SITE_URL).href,
    })),
  );
}
