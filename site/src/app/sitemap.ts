import type { MetadataRoute } from 'next';
import { EIPS } from '@/data/eips';
import { SITE_URL } from '@/lib/constants';
import { routePath } from '@/lib/implementation';

export const dynamic = 'force-static';

export default function sitemap(): MetadataRoute.Sitemap {
  const paths = [
    '/',
    '/roadmap/',
    '/eips/',
    '/pq-roadmap/',
    '/privacy/',
    '/terms/',
    ...EIPS.map(({ id }) => `/eips/${id}/`),
  ];
  return (['go', 'rattle'] as const).flatMap((view) =>
    paths.map((path) => ({ url: new URL(routePath(path, view), SITE_URL).href })),
  );
}
