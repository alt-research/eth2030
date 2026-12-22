import Image from 'next/image';
import Link from 'next/link';
import { DOCS_URL, GITHUB_URL, SITE_MENU } from '@/lib/constants';
import LinkArrow from './ui/LinkArrow';
import styles from './SiteFooter.module.css';

const resources = [
  { label: 'GitHub', href: GITHUB_URL },
  { label: 'Docs', href: DOCS_URL },
  { label: 'Issues', href: `${GITHUB_URL}/issues` },
];

function FooterRule() {
  const trace = (
    <svg viewBox="0 0 288 21" fill="none">
      <path d="M78 10.5L86 2.5H177L185 10.5" stroke="var(--line-2)" />
      <path d="M0 10.5H96L102.5 17H236" stroke="currentColor" strokeWidth="1.5" />
      <path d="M233 14H239V20H233Z" fill="currentColor" />
    </svg>
  );
  return <div className={styles.rule} aria-hidden="true">{trace}{trace}</div>;
}

export default function SiteFooter() {
  return (
    <footer id="footer" className={`wrap site-foot ${styles.footer}`}>
      <FooterRule />
      <div className={styles.main}>
        <div className={styles.project}>
          <Link href="/" className={styles.brand}>
            <i aria-hidden="true" />
            ETH2030
          </Link>
          <p>
            ETH2030 is experimental research software. <span>Not production-ready.</span> Use at your own risk.
          </p>
        </div>
        <nav className={styles.navigation} aria-label="Footer">
          <div>
            <h2>Explore</h2>
            {SITE_MENU.map(({ href, label }) => (
              <Link key={href} href={href}>{label}</Link>
            ))}
          </div>
          <div>
            <h2>Develop</h2>
            {resources.map(({ href, label }) => (
              <a key={href} href={href} target="_blank" rel="noopener noreferrer">
                {label} <LinkArrow />
              </a>
            ))}
          </div>
        </nav>
        <a className={styles.altLayer} href="https://altlayer.io/" target="_blank" rel="noopener noreferrer">
          <Image src="/altlayer.svg" width={122} height={24} alt="AltLayer" />
          <span>altlayer.io <LinkArrow /></span>
        </a>
      </div>
      <div className={styles.bottom}>
        <span className={styles.license}>LGPL-3.0 / GPL-3.0</span>
        <Link href="/terms/">Terms</Link>
        <Link href="/privacy/">Privacy</Link>
        <a href="#top" className={styles.top}>
          <span>Back to top</span>
          <svg viewBox="-2 -2 28 28" fill="currentColor" aria-hidden="true">
            <path d="M2 11 12 1 22 11V15L13.5 6.5V17H10.5V6.5L2 15ZM10 19H14V23H10Z" />
          </svg>
        </a>
      </div>
    </footer>
  );
}
