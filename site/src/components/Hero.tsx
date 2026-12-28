import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import { introductions } from '@/data/projects';
import { GITHUB_URL } from '@/lib/constants';
import ProtocolFigure from './ProtocolFigure';
import styles from './Hero.module.css';

const actions = [
  {
    key: 'roadmap',
    title: 'Explore the roadmap',
    href: '/roadmap/',
    icon: (
      <>
        <path d="M4 4h5v5H4zM15 15h5v5h-5z" />
        <path d="M6.5 9v8.5H15M14 4h6v6m0-6-8 8" fill="none" />
      </>
    ),
  },
  {
    key: 'docs',
    title: 'Build and run',
    href: '/#getting-started',
    icon: (
      <>
        <path d="M12 6Q8 3 2 4v15q6-1 10 2 4-3 10-2V4q-6-1-10 2Z" />
        <path d="M12 6v15" stroke="var(--result)" />
      </>
    ),
  },
  {
    key: 'github',
    title: 'GitHub',
    text: 'Browse the source',
    href: GITHUB_URL,
    icon: (
      <>
        <path d="M15 21v-4a3 3 0 0 0-1-2c4-.4 6-2 6-6a5 5 0 0 0-1.4-3.5c.4-1 .4-2 0-3-1 0-2.4.5-3.6 1.3a12 12 0 0 0-6 0A8 8 0 0 0 5.4 2.5c-.4 1-.4 2 0 3A5 5 0 0 0 4 9c0 4 2 5.6 6 6a3 3 0 0 0-1 2v4" />
        <path d="M9 18c-4 1-4-2-6-2" fill="none" />
      </>
    ),
  },
];

export default function Hero() {
  return (
    <section className={styles.hero} aria-label="ETH2030">
      <div className={`${styles.title} stripes`}>
        <p className="mono">Ethereum execution client</p>
        <h1>ETH2030 Go</h1>
        <p className={styles.dek}>{introductions.go}</p>
        <p className={styles.note}>
          This experimental software is <strong>not production-ready</strong>.
        </p>
      </div>
      <ProtocolFigure />
      {actions.map(({ key, title, text, href, icon }) => (
        <Link
          key={key}
          href={href}
          data-hero-action={key}
          className={styles.action}
          {...(key !== 'github' ? {} : { target: '_blank', rel: 'noopener noreferrer' })}
        >
          <svg
            width="22"
            height="22"
            viewBox="0 0 24 24"
            aria-hidden="true"
            fill="transparent"
            stroke="currentColor"
            strokeWidth="1.65"
            strokeLinejoin="round"
            strokeLinecap="round"
          >
            {icon}
          </svg>
          <strong>{title}</strong>
          {text && <small>{text}</small>}
          <LinkArrow direction={key === 'roadmap' ? 'right' : key === 'docs' ? 'down' : 'up-right'} />
        </Link>
      ))}
    </section>
  );
}
