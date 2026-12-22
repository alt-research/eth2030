import type { ReactNode } from 'react';

export default function PageHeading({
  title,
  label,
  children,
}: {
  title: ReactNode;
  label: ReactNode;
  children: ReactNode;
}) {
  return (
    <header className="page-heading">
      <div className="mast stripes">
        <div className="mono">{label}</div>
        <h1>{title}</h1>
      </div>
      <div className="lead copy">{children}</div>
    </header>
  );
}
