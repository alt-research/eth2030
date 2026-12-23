'use client';

import { useEffect, useRef, type ReactNode } from 'react';

export default function PendingStageGrid({ children }: { children: ReactNode }) {
  const grid = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!grid.current || !('popover' in HTMLElement.prototype)) return;

    // A top-layer panel must not follow its trigger behind the sticky header.
    const observer = new IntersectionObserver((changes) => {
      for (const { target, isIntersecting } of changes) {
        if (!isIntersecting) target.querySelector<HTMLElement>(':popover-open')?.hidePopover();
      }
    }, { rootMargin: '-56px 0px 0px' });
    for (const stage of grid.current.children) observer.observe(stage);
    return () => observer.disconnect();
  }, []);

  return (
    <div
      ref={grid}
      className="mt-4 grid items-start gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4"
      onBlur={({ target, relatedTarget }) => {
        // Tab can otherwise land on a button hidden under the open list.
        const stage = target.closest('[data-pending-phase]');
        if (stage && relatedTarget && !stage.contains(relatedTarget)) {
          stage.querySelector<HTMLElement>('[popover]')?.hidePopover?.();
        }
      }}
    >
      {children}
    </div>
  );
}
