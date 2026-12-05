import type { CSSProperties } from 'react';
import Link from 'next/link';
import { GITHUB_URL, DOCS_URL } from '@/lib/constants';
import { roadmapProgress, roadmapStages } from '@/lib/roadmap';
import styles from './HeroActions.module.css';

/** Name, one line on what the client is, three ways in, and the share of tracker entries labelled
 *  Complete in each upgrade as a meter list (the same counts as the roadmap cards below). */
export default function Hero() {
  const forks = roadmapStages.map((stage) => ({ stage, ...roadmapProgress(stage.id) }));
  const glamsterdam = forks[0];
  return (
    <section className="wrap" aria-label="ETH2030">
      <div className="hero">
        <div>
          <p className="kicker">
            <span className="sq" aria-hidden="true">
              <i className="on" />
              <i />
              <i />
            </span>
            Ethereum execution client
          </p>
          <h1>ETH2030</h1>
          <p className="dek">
            An experimental Ethereum execution client in Go, exploring the{' '}
            <a href="https://strawmap.org/" target="_blank" rel="noopener noreferrer">
              L1 Strawmap
            </a>{' '}
            through open code, tests and protocol research.
          </p>
          <div className={styles.actions}>
            <Link href="/roadmap/" className={styles.action} data-hero-action="roadmap">
              <span className={styles.label}>
                <strong>Roadmap</strong>
                <small>Explore our progress</small>
              </span>
              <span className={styles.arrow} aria-hidden="true">
                →
              </span>
            </Link>
            <a href={GITHUB_URL} target="_blank" rel="noopener noreferrer" className={styles.action} data-hero-action="github">
              <span className={styles.label}>
                <strong>GitHub</strong>
                <small>Browse the source</small>
              </span>
              <span className={styles.arrow} aria-hidden="true">
                ↗
              </span>
            </a>
            <a href={DOCS_URL} target="_blank" rel="noopener noreferrer" className={styles.action} data-hero-action="docs">
              <span className={styles.label}>
                <strong>Docs</strong>
                <small>Build and run</small>
              </span>
              <span className={styles.arrow} aria-hidden="true">
                ↗
              </span>
            </a>
          </div>
          <p className="hero-note">Experimental research software · not production-ready · Go 1.26.8+</p>
        </div>

        <figure className="hm" aria-labelledby="hm-cap">
          <div className="hm-hero">
            <b>
              {glamsterdam.counts.complete}/{glamsterdam.entries.length}
            </b>
            <span id="hm-cap">Glamsterdam core EIPs labelled Complete in ETH2030</span>
          </div>
          <ul className="hm-rows">
            {forks.map(({ stage, entries, completePercentage }) => (
              <li key={stage.id}>
                <Link href={`/roadmap/#fork-${stage.id}`}>
                  <span className="hm-name">{stage.name}</span>
                  <span className="hm-track" aria-hidden="true">
                    <i style={{ '--w': `${completePercentage ?? 0}%` } as CSSProperties} />
                  </span>
                  <span className="hm-fig">{completePercentage === null ? '—' : `${completePercentage}%`}</span>
                  <span className="sr">
                    {completePercentage === null
                      ? 'no mapped entries'
                      : `of ${entries.length} ${stage.id === 'glamsterdam' ? 'scheduled core EIPs' : 'mapped entries'} labelled Complete`}
                  </span>
                </Link>
              </li>
            ))}
          </ul>
          <figcaption className="hm-key">
            Share of each upgrade’s tracker entries labelled Complete. Glamsterdam counts the official
            EIP-7773 core list; later upgrades count project-planning entries.
          </figcaption>
        </figure>
      </div>
    </section>
  );
}
