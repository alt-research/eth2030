import type { Metadata } from 'next';
import { introductions, viewName, type Implementation } from '@/data/projects';
import { home } from './implementation';

export const sharedTitle = 'ETH2030 Go and ETH2030 Rattle';

export function overviewMetadata(view: Implementation): Metadata {
  const title =
    viewName[view] + (view === 'go' ? ' — Ethereum execution client' : ' — Ethereum clients and virtual machines');
  const description = introductions[view];
  const image = '/og-' + view + '.png';
  const url = home(view);
  return {
    title,
    description,
    alternates: { canonical: url },
    openGraph: {
      title,
      description,
      siteName: 'ETH2030',
      type: 'website',
      url,
      images: [{ url: image, width: 1200, height: 630, alt: viewName[view] }],
    },
    twitter: { card: 'summary_large_image', title, description, images: [image] },
  };
}
