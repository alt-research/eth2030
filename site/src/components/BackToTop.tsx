'use client';

import { useSyncExternalStore } from 'react';
import { subscribeToScroll, showBackToTop } from '@/lib/backToTop';
import styles from './BackToTop.module.css';

export default function BackToTop() {
  const visible = useSyncExternalStore(subscribeToScroll, showBackToTop, () => false);

  return (
    <a href="#top" className={styles.top} data-visible={visible} aria-label="Back to top">
      <span>Back to top</span>
      <svg viewBox="-2 -2 28 28" fill="currentColor" aria-hidden="true">
        <path d="M2 11 12 1 22 11V15L13.5 6.5V17H10.5V6.5L2 15ZM10 19H14V23H10Z" />
      </svg>
    </a>
  );
}
