'use client';

import { useSyncExternalStore } from 'react';
import { subscribeToScroll, showBackToTop } from '@/lib/backToTop';
import LinkArrow from './ui/LinkArrow';
import styles from './BackToTop.module.css';

export default function BackToTop() {
  const visible = useSyncExternalStore(subscribeToScroll, showBackToTop, () => false);

  return (
    <a href="#top" className={styles.top} data-visible={visible} aria-label="Back to top">
      <span>Back to top</span>
      <LinkArrow direction="up" />
    </a>
  );
}
