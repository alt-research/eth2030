'use client';

import { useEffect, useRef, type ReactNode } from 'react';
import { usePathname } from 'next/navigation';

/** Direct links to #remaining-work should land on the inventory with its summary expanded. */
export default function RemainingDisclosure({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLDetailsElement>(null);
  const path = usePathname();
  useEffect(() => {
    const reveal = () => {
      if (ref.current && location.hash === '#remaining-work') ref.current.open = true;
    };
    reveal();
    window.addEventListener('hashchange', reveal);
    return () => window.removeEventListener('hashchange', reveal);
  }, [path]);
  return (
    <details ref={ref} id="remaining-work" className="disclosure">
      <summary>Remaining work</summary>
      {children}
    </details>
  );
}
