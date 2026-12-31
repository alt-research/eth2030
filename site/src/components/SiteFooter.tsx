'use client';

import Image from 'next/image';
import { useImplementation, ViewLink as Link } from './Implementation';
import { resources, SITE_MENU } from '@/lib/constants';
import LinkArrow from './ui/LinkArrow';
import styles from './SiteFooter.module.css';

function FooterRule() {
  const trace = (
    <svg viewBox="0 0 288 21" fill="none">
      <path d="M78 10.5L86 2.5H177L185 10.5" stroke="var(--line-2)" />
      <path d="M0 10.5H96L102.5 17H236" stroke="currentColor" strokeWidth="1.5" />
      <path d="M233 14H239V20H233Z" fill="currentColor" />
    </svg>
  );
  return (
    <div className={styles.rule} aria-hidden="true">
      {trace}
      {trace}
    </div>
  );
}

export default function SiteFooter() {
  const { view } = useImplementation();
  return (
    <footer id="footer" className={`wrap site-foot ${styles.footer}`}>
      <FooterRule />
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
            <Link key={href} href={href}>
              {label}
            </Link>
          ))}
        </div>
        <div>
          <h2>Develop</h2>
          {resources(view).map(({ href, label }) => (
            <a key={href} href={href} {...(view !== 'go' ? {} : { target: '_blank', rel: 'noopener noreferrer' })}>
              {label} <LinkArrow direction={view !== 'go' ? 'right' : 'up-right'} />
            </a>
          ))}
        </div>
      </nav>
      <a className={styles.altLayer} href="https://altlayer.io/" target="_blank" rel="noopener noreferrer">
        <Image src="/altlayer.svg" width={122} height={24} alt="AltLayer" />
        <span>
          altlayer.io <LinkArrow />
        </span>
      </a>
      <div className={styles.bottom}>
        <span className={styles.license}>
          {view !== 'go' ? (
            <a href={`/${view}/#repositories`}>{view === 'cpp' ? 'Repositories and issues' : 'Project licenses and issues'}</a>
          ) : (
            'Go licenses LGPL-3.0 / GPL-3.0'
          )}
        </span>
        <Link href="/terms/">Terms</Link>
        <Link href="/privacy/">Privacy</Link>
      </div>
    </footer>
  );
}
