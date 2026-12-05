import type { ReactNode } from 'react';

interface SectionHeadingProps {
  title: string;
  subtitle?: ReactNode;
}

/** Left-aligned section head, as on the trackers. */
export default function SectionHeading({ title, subtitle }: SectionHeadingProps) {
  return (
    <div className="sh">
      <h2>{title}</h2>
      {subtitle && <p>{subtitle}</p>}
    </div>
  );
}
