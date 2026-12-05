import type { Metadata } from 'next';
import Link from 'next/link';
import Script from 'next/script';
import { SiteHeader, type SearchItem } from '@/components/SiteHeader';
import { EIPS } from '@/data/eips';
import pqaiChains from '@/data/pqai-chains.json';
import { DOCS_URL, GITHUB_URL, SITE_URL } from '@/lib/constants';
import { roadmapStatusNames } from '@/lib/roadmap';
import { THEME_INIT } from '@/lib/theme';
import './globals.css';

export const metadata: Metadata = {
  title: 'ETH2030 — Ethereum Client for the L1 Strawmap',
  description:
    'Experimental Ethereum execution client exploring the L1 Strawmap through open code, tests and protocol research.',
  keywords: [
    'Ethereum', 'ETH2030', 'execution client', 'EVM', 'zkVM',
    'PeerDAS', '3SF', 'post-quantum', 'ePBS', 'native rollups',
  ],
  authors: [{ name: 'ETH2030' }],
  icons: {
    icon: '/favicon.ico',
    apple: '/apple-touch-icon.png',
  },
  openGraph: {
    title: 'ETH2030 — Ethereum Client for the L1 Strawmap',
    description:
      'Experimental Ethereum execution client exploring the L1 Strawmap through open code and protocol research.',
    siteName: 'ETH2030',
    images: [{ url: '/og-image.png', width: 1200, height: 630, alt: 'ETH2030' }],
    locale: 'en_US',
    type: 'website',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'ETH2030 — Ethereum Client for the L1 Strawmap',
    description: 'Experimental Ethereum execution client exploring the L1 Strawmap.',
    images: ['/og-image.png'],
  },
  robots: { index: true, follow: true },
  metadataBase: new URL(SITE_URL),
};

/** Everything the header search can find, built at build time from the site's data. */
function searchIndex(): { items: SearchItem[]; names: Record<string, string> } {
  const items: SearchItem[] = [
    { kind: 'Page', title: 'Home', sub: 'The client, its evidence and the roadmap', href: '/' },
    { kind: 'Page', title: 'Roadmap', sub: 'Six upgrades on the L1 Strawmap, with tracker labels', href: '/roadmap/' },
    { kind: 'Page', title: 'Remaining work', sub: 'What still needs work, by phase', href: '/roadmap/#remaining-work' },
    { kind: 'Page', title: 'EIP tracker', sub: `${EIPS.length} EIPs and features, with code and tests`, href: '/eips/' },
    { kind: 'Page', title: 'PQ notes', sub: 'Post-quantum research notes for ETH2030', href: '/pq-roadmap/' },
    { kind: 'Page', title: 'PQAI tracker', sub: 'Ethereum’s move to quantum-safe cryptography', href: '/pqai/' },
    { kind: 'Page', title: 'Terms of Service', sub: 'Legal', href: '/terms/' },
    { kind: 'Page', title: 'Privacy Policy', sub: 'Legal', href: '/privacy/' },
    ...EIPS.map((e) => ({
      kind: 'EIP' as const,
      title: e.number ? `EIP-${e.number}: ${e.title}` : e.title,
      sub: `${e.layer} · ${roadmapStatusNames[e.status]}`,
      href: `/eips/${e.id}/`,
      keys: `${e.id} ${e.number ?? ''} ${e.category}`,
    })),
    ...pqaiChains.chains.map((c) => ({
      kind: 'Chain' as const,
      title: c.name,
      sub: 'Post-quantum progress on another chain',
      href: `/pqai/chains/${c.id}/`,
      keys: c.id,
    })),
  ];
  const names: Record<string, string> = { privacy: 'Privacy', terms: 'Terms' };
  for (const e of EIPS) names[`eips/${e.id}`] = e.number ? `EIP-${e.number}` : e.title;
  for (const c of pqaiChains.chains) names[`pqai/chains/${c.id}`] = c.name;
  return { items, names };
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  const { items, names } = searchIndex();
  return (
    // The theme script sets data-theme on <html> before React loads, so the attribute can differ.
    <html lang="en" suppressHydrationWarning>
      <head>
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
      <body>
        <div hidden dangerouslySetInnerHTML={{ __html: THEME_INIT }} />
        <SiteHeader items={items} names={names} github={GITHUB_URL} docs={DOCS_URL} />
        {children}
        <div className="wrap site-foot">
          <footer className="foot">
            <span>ETH2030 is experimental research software. Not production-ready. Use at your own risk. LGPL-3.0 / GPL-3.0.</span>
            <nav aria-label="Elsewhere">
              <Link href="/roadmap/">Roadmap</Link>
              <Link href="/eips/">EIPs</Link>
              <Link href="/pqai/">PQAI tracker</Link>
              <a href={GITHUB_URL} target="_blank" rel="noopener noreferrer">GitHub</a>
              <a href={DOCS_URL} target="_blank" rel="noopener noreferrer">Docs</a>
              <a href={`${GITHUB_URL}/issues`} target="_blank" rel="noopener noreferrer">Issues</a>
              <Link href="/terms">Terms</Link>
              <Link href="/privacy">Privacy</Link>
            </nav>
          </footer>
        </div>
      </body>
    </html>
  );
}
