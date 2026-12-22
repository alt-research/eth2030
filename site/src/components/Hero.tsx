import Link from 'next/link';
import { GITHUB_URL, DOCS_URL, STRAWMAP_URL } from '@/lib/constants';
import { roadmapProgress, roadmapStages } from '@/lib/roadmap';
import ProtocolFigure from './ProtocolFigure';
import styles from './Hero.module.css';

const actions = [
  {
    key: 'roadmap',
    title: 'Roadmap',
    text: 'Explore our progress',
    href: '/roadmap/',
    icon: <path d="M4 4h5v5H4zM15 15h5v5h-5zM6.5 9v8.5H15M14 4h6v6m0-6-8 8" />,
  },
  {
    key: 'github',
    title: 'GitHub',
    text: 'Browse the source',
    href: GITHUB_URL,
    icon: (
      <path d="M9 21v-3c-4 1-4-2-6-2m12 5v-4a3 3 0 0 0-1-2c4-.4 6-2 6-6a5 5 0 0 0-1.4-3.5c.4-1 .4-2 0-3-1 0-2.4.5-3.6 1.3a12 12 0 0 0-6 0A8 8 0 0 0 5.4 2.5c-.4 1-.4 2 0 3A5 5 0 0 0 4 9c0 4 2 5.6 6 6a3 3 0 0 0-1 2v2" />
    ),
  },
  {
    key: 'docs',
    title: 'Docs',
    text: 'Build and run',
    href: DOCS_URL,
    icon: <path d="M12 6Q8 3 2 4v15q6-1 10 2 4-3 10-2V4q-6-1-10 2v15" />,
  },
];

export default function Hero() {
  const forks = roadmapStages.map((stage) => ({ stage, ...roadmapProgress(stage.id) }));
  const glamsterdam = forks[0];
  return (
    <>
      <section className={styles.hero} aria-label="ETH2030">
        <div className={`${styles.title} stripes`}>
          <p className="mono">Ethereum execution client</p>
          <h1>ETH2030</h1>
          <p className={styles.dek}>
            An experimental Ethereum execution client in Go, exploring the{' '}
            <a href={STRAWMAP_URL} target="_blank" rel="noopener noreferrer">
              L1 Strawmap
            </a>{' '}
            through open code, tests and protocol research.
          </p>
          <p className={styles.note}>Experimental research software · not production-ready · Go 1.26.8+</p>
        </div>
        <ProtocolFigure />
        {actions.map(({ key, title, text, href, icon }) => (
          <Link
            key={key}
            href={href}
            data-hero-action={key}
            className={styles.action}
            {...(key === 'roadmap' ? {} : { target: '_blank', rel: 'noopener noreferrer' })}
          >
            <svg
              width="22"
              height="22"
              viewBox="0 0 24 24"
              aria-hidden="true"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.65"
              strokeLinejoin="round"
              strokeLinecap="round"
            >
              {icon}
            </svg>
            <strong>{title}</strong>
            <small>{text}</small>
            <span aria-hidden="true">{key === 'roadmap' ? '→' : '↗'}</span>
          </Link>
        ))}
      </section>
      <section className={styles.progress} aria-labelledby="upgrade-title">
        <div className={styles.overview}>
          <h2 id="upgrade-title" className="display">
            Upgrade progress
          </h2>
          <strong>
            {glamsterdam.counts.complete}
            <span>/</span>
            {glamsterdam.entries.length}
          </strong>
          <p>Glamsterdam core EIPs labelled Complete in ETH2030</p>
          <p className={styles.key}>
            Share of each upgrade’s tracker entries labelled Complete. Glamsterdam counts the official
            EIP-7773 core list; later upgrades count project-planning entries.
          </p>
        </div>
        <ul className={styles.forks}>
          {forks.map(({ stage, entries, completePercentage }, index) => (
            <li key={stage.id}>
              <Link href={`/roadmap/#fork-${stage.id}`}>
                <span className={styles.index}>0{index + 1}</span>
                <b>{stage.name}</b>
                <span className={styles.track} aria-hidden="true">
                  <i style={{ width: `${completePercentage ?? 0}%` }} />
                </span>
                <strong>{completePercentage === null ? '—' : `${completePercentage}%`}</strong>
                <span className="sr-only">
                  {completePercentage === null
                    ? 'no mapped entries'
                    : `of ${entries.length} ${stage.id === 'glamsterdam' ? 'scheduled core EIPs' : 'mapped entries'} labelled Complete`}
                </span>
                <span aria-hidden="true">↗</span>
              </Link>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}
