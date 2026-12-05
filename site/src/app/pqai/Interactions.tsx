'use client';

import { useEffect } from 'react';
import { wire } from './wire';

export default function Interactions() {
  useEffect(() => {
    const root = document.querySelector<HTMLElement>('[data-pq-root]');
    if (!root) return;
    const stop = new AbortController();
    const disconnect = wire(root, stop.signal);
    return () => {
      stop.abort();
      disconnect();
    };
  }, []);
  return null;
}
