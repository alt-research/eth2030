import Link from 'next/link';
import LinkArrow from '@/components/ui/LinkArrow';
import { bloodWarning, cppWarning, introductions, viewName, type Implementation } from '@/data/projects';
import { GITHUB_URL } from '@/lib/constants';
import ProtocolFigure from './ProtocolFigure';
import styles from './Hero.module.css';

type HeroAction = {
  key: string;
  title: string;
  compact?: string;
  text?: string;
  href: string;
  icon: React.ReactNode;
};

const build = {
  key: 'docs',
  title: 'Build and run',
  icon: (
    <>
      <path d="M12 6Q8 3 2 4v15q6-1 10 2 4-3 10-2V4q-6-1-10 2Z" />
      <path d="M12 6v15" stroke="var(--result)" />
    </>
  ),
};

const goActions: HeroAction[] = [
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
  { ...build, href: '/#getting-started' },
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

const rattleActions: HeroAction[] = [
  {
    key: 'projects',
    title: 'Explore the four projects',
    compact: 'Projects',
    href: '#projects',
    icon: <path d="M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z" />,
  },
  {
    key: 'evidence',
    title: 'See what’s proved',
    compact: 'Evidence',
    href: '#evidence',
    icon: (
      <>
        <path d="M4 2.5h11l5 5v14H4z" />
        <path d="M15 3v5h5M8 13l3 3 5-5" fill="none" />
      </>
    ),
  },
  { ...build, href: '#getting-started', compact: 'Build' },
];

const clientActions: HeroAction[] = [
  { ...rattleActions[0], title: 'Explore both clients', compact: 'Clients' },
  { ...rattleActions[1], title: 'Review test results' },
  { ...build, title: 'Build from source', compact: 'Build', href: '#getting-started' },
];

export default function Hero({ view = 'go' }: { view?: Implementation }) {
  const actions = { go: goActions, rattle: rattleActions, blood: clientActions, cpp: clientActions }[view];
  return (
    <section className={styles.hero} aria-label="ETH2030" data-view={view}>
      <div className={`${styles.title} stripes`}>
        <p className="mono">{view === 'go' ? 'Ethereum execution client' : 'Protocol research'}</p>
        <h1>{viewName[view]}</h1>
        <p className={styles.dek}>{introductions[view]}</p>
        <p className={styles.note}>
          {view === 'blood' ? bloodWarning : view === 'cpp' ? cppWarning : <>This experimental software is <strong>not production-ready</strong>.</>}
        </p>
      </div>
      <ProtocolFigure view={view} />
      {actions.map(({ key, title, compact, text, href, icon }) => (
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
          {compact && <strong className={styles.compact}>{compact}</strong>}
          {text && <small>{text}</small>}
          <LinkArrow direction={key === 'roadmap' ? 'right' : key === 'github' ? 'up-right' : 'down'} />
        </Link>
      ))}
    </section>
  );
}
