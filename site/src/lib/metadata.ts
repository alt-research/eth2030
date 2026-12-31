import type { Metadata } from 'next';
import { isClientView, introductions, viewName, type Implementation } from '@/data/projects';
import { home, routePath } from './implementation';

export const sharedTitle = 'ETH2030 Go, ETH2030 Rattle, ETH2030 Blood and ETH2030 C++';

export function overviewMetadata(view: Implementation): Metadata {
  if (isClientView(view)) return metadataFor(view, home(view), viewName[view], introductions[view]);
  const title =
    viewName[view] +
    (view === 'go' ? ' — Ethereum execution client' : ' — Ethereum clients and virtual machines');
  return metadataFor(view, home(view), title, introductions[view]);
}

export function pageMetadata(
  view: Implementation,
  path: string,
  title: string,
  description: string,
): Metadata {
  return metadataFor(view, routePath(path, view), title + ' — ' + viewName[view], description);
}

function metadataFor(view: Implementation, url: string, title: string, description: string): Metadata {
  const image = '/og-' + view + '.png';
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
