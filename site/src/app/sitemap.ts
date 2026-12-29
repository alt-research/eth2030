import type { MetadataRoute } from 'next';
import { EIPS } from '@/data/eips';
import { SITE_URL } from '@/lib/constants';

export const dynamic = 'force-static';

export default function sitemap(): MetadataRoute.Sitemap {
  const routes = ['/', '/rattle/', '/roadmap/', '/eips/', '/pq-roadmap/', '/privacy/', '/terms/'];
  return [...routes, ...EIPS.map(({ id }) => `/eips/${id}/`)].map((path) => ({
    url: new URL(path, SITE_URL).href,
  }));
}
