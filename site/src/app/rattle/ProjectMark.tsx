import type { ProjectId } from '@/data/projects';

const marks = {
  'eth-rattle': (
    <>
      {[44, 31, 18].map((y) => (
        <g key={y} transform={`translate(36 ${y})`}>
          <path d="M-30 0 0-15 30 0 0 15Z" fill="var(--bg)" />
          <path d="M-30 0 0 15 30 0v4L0 19l-30-15Z" fill="currentColor" fillOpacity=".4" />
        </g>
      ))}
      <path d="m18 18 18-9 18 9-18 9Z" fill="currentColor" />
    </>
  ),
  'eth-cl-rattle': (
    <>
      <path d="M10 44V20L36 6l26 14v24L36 58Z M10 20l52 24M10 44l52-24M36 6v52" />
      <path d="M10 20v24l26 14" strokeWidth="3" />
      {[[10, 20], [36, 6], [62, 20], [10, 44], [36, 58], [62, 44], [36, 32]].map(([cx, cy]) => (
        <circle key={cx + '-' + cy} cx={cx} cy={cy} r={cy === 32 ? 7 : 4} fill={cy === 32 ? 'currentColor' : 'var(--bg)'} />
      ))}
    </>
  ),
  'leanvm-rattle': (
    <>
      {Array.from({ length: 9 }, (_, i) => (
        <ellipse key={i} cx="36" cy="32" rx="29" ry="12" transform={`rotate(${20 * i} 36 32)`} />
      ))}
      <path d="M33 29h6v6h-6Z" fill="currentColor" />
    </>
  ),
  'evm-rattle': (
    <>
      <path d="M36 2 65 17v30L36 62 7 47V17ZM7 17l29 15 29-15M36 32v30" />
      {[1, 2, 3].map((i) => (
        <path key={i} d={`M${7 + 7.25 * i} ${17 - i * 3.75}l29 15v30 M${65 - 7.25 * i} ${17 - i * 3.75}l-29 15v30 M7 ${17 + i * 7.5}l29 15 29-15`} />
      ))}
      <path d="M36 2 65 17 36 32 7 17Z" fill="currentColor" fillOpacity=".4" />
    </>
  ),
};

export default function ProjectMark({ project }: { project: ProjectId }) {
  return (
    <svg viewBox="0 0 72 64" fill="none" stroke="currentColor" strokeWidth="1.4" aria-hidden="true">
      {marks[project]}
    </svg>
  );
}
