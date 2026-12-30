import type { MetadataRoute } from 'next';
import { views } from '@/data/projects';
import { trackers } from '@/lib/trackers';
import { SITE_URL } from '@/lib/constants';
import { routePath } from '@/lib/implementation';

export const dynamic = 'force-static';

export default function sitemap(): MetadataRoute.Sitemap {
  const paths = ['/', '/roadmap/', '/eips/', '/pq-roadmap/', '/privacy/', '/terms/'];
  return views.flatMap((view) =>
    [...paths, ...trackers[view].map(({ id }) => `/eips/${id}/`)].map((path) => ({
      url: new URL(routePath(path, view), SITE_URL).href,
    })),
  );
}
