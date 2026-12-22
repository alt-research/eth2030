'use client';

import { useEffect } from 'react';
import { usePathname } from 'next/navigation';

// Fragment navigation opens native details on a document load. Next's client
// transitions can skip this step when arriving from a homepage or EIP link.
export default function RoadmapAnchors() {
  const path = usePathname();
  useEffect(() => {
    function reveal() {
      const target = document.getElementById(location.hash.slice(1));
      const disclosure = target?.closest('details');
      if (disclosure && !disclosure.open) {
        disclosure.open = true;
        disclosure.scrollIntoView({ behavior: 'instant' });
      }
    }
    reveal();
    window.addEventListener('hashchange', reveal);
    return () => window.removeEventListener('hashchange', reveal);
  }, [path]);
  return null;
}
