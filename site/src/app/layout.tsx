import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import type { Metadata } from 'next';
import Script from 'next/script';
import BackToTop from '@/components/BackToTop';
import SiteFooter from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';
import { forkByName } from '@/data/eips';
import { trackers, trackerRoutes } from '@/lib/trackers';
import { destinations, type SearchItem } from '@/lib/search';
import { legacyRedirectScript } from '@/lib/implementation';
import { ImplementationProvider } from '@/components/Implementation';
import { SITE_URL } from '@/lib/constants';
import { roadmapProgress, roadmapStages } from '@/lib/roadmap';
import { sharedTitle } from '@/lib/metadata';
import { THEME_INIT } from '@/lib/theme';
import './globals.css';

// Give browsers a new icon URL only when the exported artwork changes.
function iconUrl(file: string) {
  const bytes = readFileSync(`public/${file}`);
  const version = createHash('sha256').update(bytes).digest('hex').slice(0, 12);
  return `/${file}?v=${version}`;
}

export const metadata: Metadata = {
  title: sharedTitle,
  description:
    'Ethereum roadmap, EIPs and research results from ETH2030 Go, ETH2030 Rattle, ETH2030 Blood and ETH2030 C++.',
  keywords: [
    'Ethereum', 'ETH2030', 'execution client', 'EVM', 'zkVM',
    'PeerDAS', '3SF', 'post-quantum', 'ePBS', 'native rollups',
  ],
  authors: [{ name: 'ETH2030' }],
  icons: {
    icon: [
      { url: iconUrl('favicon.ico'), sizes: '16x16 32x32 48x48', type: 'image/x-icon' },
      { url: iconUrl('logo.svg'), sizes: 'any', type: 'image/svg+xml' },
    ],
    apple: iconUrl('apple-touch-icon.png'),
  },
  openGraph: {
    title: sharedTitle,
    description:
      'Explore Ethereum protocol changes and compare project evidence.',
    siteName: 'ETH2030',
    images: [{ url: '/og-image.png', width: 1200, height: 630, alt: 'ETH2030' }],
    locale: 'en_US',
    type: 'website',
  },
  twitter: {
    card: 'summary_large_image',
    title: sharedTitle,
    description: 'Explore Ethereum protocol changes and compare project evidence.',
    images: ['/og-image.png'],
  },
  robots: { index: true, follow: true },
  metadataBase: new URL(SITE_URL),
};

// Pages and projects are available immediately, even if the EIP index fails to load.
function pageSearch(): SearchItem[] {
  const items: SearchItem[] = [
    ...destinations,
    { kind: 'Page', title: 'Roadmap', sub: 'Six upgrades on the L1 Strawmap', href: '/roadmap/' },
    { kind: 'Page', view: 'go', title: 'Remaining work', sub: 'What still needs work, by phase', href: '/roadmap/#remaining-work' },
    {
      kind: 'Page',
      title: 'EIP tracker',
      summaries: {
        rattle: `${trackers.rattle.length} EIPs with Rattle code`,
        cpp: `${trackers.cpp.length} EIPs with reviewed C++ source paths`,
        blood: 'Reviewed execution and consensus code in the Blood repositories',
      },
      sub: `${trackers.go.length} EIPs and features, with code and tests`,
      href: '/eips/',
    },
    { kind: 'Page', title: 'PQ notes', sub: 'Post-quantum research notes for ETH2030', href: '/pq-roadmap/' },
    { kind: 'Page', title: 'Terms of Service', sub: 'Legal', href: '/terms/' },
    { kind: 'Page', title: 'Privacy Policy', sub: 'Legal', href: '/privacy/' },
    ...roadmapStages.map((stage) => ({
      kind: 'Page' as const,
      title: stage.name,
      summaries: { blood: stage.description, cpp: stage.description },
      sub: stage.scheduledOn
        ? `${roadmapProgress(stage.id).entries.length} scheduled as of ${stage.scheduledOn}`
        : stage.description,
      href: `/roadmap/#fork-${stage.id}`,
    })),
    { kind: 'Page', title: forkByName.longer.name, sub: forkByName.longer.year, href: '/roadmap/#fork-longer' },
  ];
  return items;
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  const redirect = legacyRedirectScript(
    process.env.ETH2030_LEGACY_IMPL_REDIRECTS !== 'false',
    trackerRoutes.rattle.flatMap(({ groups }) => Object.values(groups).flat()),
  );
  return (
    // The theme script sets data-theme on <html> before React loads, so the attribute can differ.
    <html lang="en" suppressHydrationWarning>
      <head>
        {redirect && <script dangerouslySetInnerHTML={{ __html: redirect }} />}
        <link rel="describedby" href="/llms.txt" />
        <Script
          src="https://www.googletagmanager.com/gtag/js?id=G-X7E4QDFTLB"
          strategy="afterInteractive"
        />
        <Script id="gtag-init" strategy="afterInteractive">
          {`
            window.dataLayer = window.dataLayer || [];
            function gtag(){dataLayer.push(arguments);}
            gtag('js', new Date());
            gtag('config', 'G-X7E4QDFTLB');
          `}
        </Script>
      </head>
      <body id="top">
        <div hidden dangerouslySetInnerHTML={{ __html: THEME_INIT }} />
        <ImplementationProvider>
          <SiteHeader items={pageSearch()} routes={trackerRoutes} />
          {children}
          <SiteFooter />
          <nav aria-label="Page shortcuts"><BackToTop /></nav>
        </ImplementationProvider>
      </body>
    </html>
  );
}
