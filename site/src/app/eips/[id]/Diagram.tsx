import type { Schematic } from '@/lib/mechanisms';
import { cyan, Drawing, gold, Route, violet } from './Drawing';
import styles from './overview.module.css';

const ink = 'var(--bg)';

function Block({ x, y, tone }: { x: number; y: number; tone: string }) {
  return (
    <g transform={`translate(${x} ${y})`} stroke={tone} strokeWidth="2" fill={ink}>
      <path d="M0 -28 32 -12V15L0 31 -32 15V-12Z" />
      <path fill={tone} d="M0 -28 32 -12 0 4 -32 -12Z" />
      <path d="M0 4V31M0 13 32 -3M0 22 32 6" />
      <path d="M0 4 -32 -12V15L0 31Z" fill={tone} fillOpacity=".32" />
    </g>
  );
}

function Branch({ labels, split }: { labels: string[]; split: boolean }) {
  const [top, bottom, single] = split ? [labels[1], labels[2], labels[0]] : labels;
  const x = split ? 405 : 115;
  const y = split ? 103 : 417;
  return (
    <>
      {[top, bottom].map((label, index) => {
        const tone = index ? violet : cyan;
        const row = index ? 138 : 46;
        const d = split ? `M140 92H224L270 ${row}H308` : `M211 ${row}H254L300 92H378`;
        return (
          <g key={label}>
            <Route d={d} tone={tone} />
            <rect
              x={x - 90}
              y={row - 25}
              width="180"
              height="50"
              fill={ink}
              stroke={tone}
              strokeWidth="1.5"
            />
            <rect x={x - 90} y={row - 25} width="7" height="50" fill={tone} />
            <text x={x + 3} y={row + 6}>
              {label}
            </text>
          </g>
        );
      })}
      <Block x={y} y={92} tone={gold} />
      <text x={y} y={150}>
        {single}
      </text>
    </>
  );
}

function Stages({ labels, opcode }: { labels: string[]; opcode: boolean }) {
  return (
    <>
      <Route d="M120 79H202" />
      <Route d="M318 79H401" tone={violet} />
      {labels.map((label, i) => {
        const x = 75 + i * 185;
        const tone = [cyan, gold, violet][i];
        return (
          <g key={i}>
            {i === 1 ? (
              <g transform="translate(260 79)" fill={tone} stroke={tone} strokeWidth="2">
                {[-26, -13, 0, 13, 26].map((n) => (
                  <path key={n} d={`M${n} -44v10M${n} 34v10M-44 ${n}h10M34 ${n}h10`} />
                ))}
                <rect x="-34" y="-34" width="68" height="68" fill={ink} />
                <path d="M-24 -24H24V24H-24Z" />
                <path d="M-14 -9 -5 0 -14 9M0 10H15" stroke={ink} strokeWidth="4" fill="none" />
              </g>
            ) : opcode ? (
              <g stroke={tone} strokeWidth="2">
                {[0, 1, 2].map((j) => (
                  <rect
                    key={j}
                    x={x - 34}
                    y={49 + j * 22}
                    width="68"
                    height="16"
                    fill={j === 0 ? tone : ink}
                  />
                ))}
              </g>
            ) : (
              <Block x={x} y={79} tone={tone} />
            )}
            <text x={x} y={155} className={opcode ? styles.mono : undefined}>
              {label}
            </text>
          </g>
        );
      })}
    </>
  );
}

function Chart({ diagram: d }: { diagram: Schematic }) {
  const [, a, b, c] = d;
  switch (d[0]) {
    case 'flow':
    case 'opcode':
      return <Stages labels={d.slice(1)} opcode={d[0] === 'opcode'} />;
    case 'join':
    case 'split':
      return <Branch labels={d.slice(1)} split={d[0] === 'split'} />;
    case 'packet':
      return (
        <>
          <path d="M26 71V52H494V71M260 52V42" fill="none" stroke="var(--fg-3)" strokeWidth="1.5" />
          <text x="260" y="29">
            {a}
          </text>
          {[d[2], d[3], d[4]].map((label, i) => (
            <g key={label} transform={`translate(${24 + i * 159} 80)`} fill={[cyan, violet, gold][i]}>
              <rect width="153" height="54" />
              <text className={styles.inverse} x="76" y="34">
                {label}
              </text>
              {Array.from({ length: 17 }, (_, n) => (
                <rect key={n} x={n * 9.4} y="60" width="2" height={n % 4 === 0 ? 14 : 6} />
              ))}
            </g>
          ))}
        </>
      );
    case 'compare':
      return (
        <>
          {[
            [d[1], d[2]],
            [d[3], d[4]],
          ].map(([label, value], i) => (
            <g key={i} transform={`translate(28 ${i * 80 + 35})`} fill={i ? cyan : violet}>
              <text textAnchor="start">{label}</text>
              <text x="464" textAnchor="end" className={styles.mono} fill="inherit">
                {Number(value).toLocaleString('en-US')}
                {d[5] === '%' ? '' : ' '}
                {d[5]}
              </text>
              <rect y="14" width="464" height="24" fill="var(--tint)" />
              <rect y="14" width={(464 * Number(value)) / Math.max(d[2], d[4])} height="24" />
            </g>
          ))}
        </>
      );
    case 'exchange':
      return (
        <>
          {[a, c].map((actor, i) => (
            <g key={actor} transform={`translate(${i ? 440 : 80} 0)`}>
              <text y="30">{actor}</text>
              <path d="M0 44V166" stroke="var(--line-2)" strokeDasharray="5 4" strokeWidth="2" />
              <rect x="-6" y="85" width="12" height="12" fill={cyan} />
              <rect x="-6" y="147" width="12" height="12" fill={violet} />
            </g>
          ))}
          <text x="260" y="76" fill={cyan}>
            {b}
          </text>
          <Route d="M87 91H426" />
          <text x="260" y="138" fill={violet}>
            {d[4]}
          </text>
          <Route d="M433 153H94" tone={violet} />
        </>
      );
    case 'tree':
      return (
        <>
          <g fill="none" strokeWidth="2">
            <path
              d="M82 97 153 44H260M260 44 325 18H438M260 44 325 67H438M260 120 331 97H438"
              stroke="var(--line-2)"
            />
            <path d="M82 97 153 120H260L331 153H438" stroke={cyan} strokeWidth="3" />
            <path className={styles.trace} d="M438 153H331L260 120H153L82 97" />
          </g>
          {[18, 67, 97].map((y) => (
            <rect key={y} x="432" y={y - 6} width="12" height="12" fill="var(--line-2)" />
          ))}
          <rect x="252" y="36" width="16" height="16" transform="rotate(45 260 44)" fill="var(--line-2)" />
          {[c, b, a].map((label, i) => (
            <g key={i} transform={`translate(${82 + i * 178} ${[97, 120, 153][i]})`}>
              <rect
                width="22"
                height="22"
                x="-11"
                y="-11"
                transform="rotate(45)"
                fill={[gold, cyan, violet][i]}
              />
              <text y={i === 0 ? 51 : -25}>{label}</text>
            </g>
          ))}
        </>
      );
    case 'cells':
    case 'recover':
      return (
        <>
          <Route d="M135 76H190" />
          <Route d="M330 76H385" tone={violet} />
          {[a, b, c].map((label, i) => (
            <g key={i} transform={`translate(${78 + i * 182} 0)`}>
              {Array.from({ length: 30 }, (_, n) => {
                const sample = n % 6 === 1 || n % 6 === 4;
                const fill =
                  d[0] === 'recover'
                    ? [sample ? 'none' : violet, sample ? cyan : 'none', sample ? cyan : violet][i]
                    : [sample ? cyan : 'var(--line-2)', sample ? cyan : 'none', 'var(--line)'][i];
                return (
                  <rect
                    key={n}
                    x={(n % 6) * 17 - 49}
                    y={35 + Math.floor(n / 6) * 17}
                    width="13"
                    height="13"
                    fill={fill}
                    stroke={fill === 'none' ? 'var(--line-2)' : 'none'}
                  />
                );
              })}
              {d[0] === 'cells' && i === 2 && (
                <g transform="translate(0 76)">
                  <path d="M0 -37 37 0 0 37 -37 0Z" fill={ink} stroke={cyan} strokeWidth="2" />
                  <path d="M-15 0 -5 10 15 -10" fill="none" stroke={cyan} strokeWidth="5" />
                </g>
              )}
              <text y="155">{label}</text>
            </g>
          ))}
        </>
      );
    case 'history':
      return (
        <>
          <Route d="M30 107H495" />
          {Array.from({ length: 15 }, (_, n) => (
            <rect
              key={n}
              x={36 + n * 30}
              y={53}
              width="25"
              height="35"
              fill={n === 14 ? gold : cyan}
              fillOpacity={0.15 + n * 0.06}
            />
          ))}
          <text x="28" y="145" textAnchor="start">
            {a}
          </text>
          <text x="260" y="145">
            {b}
          </text>
          <text x="492" y="145" textAnchor="end">
            {c}
          </text>
        </>
      );
  }
}

export function StaticDiagram({ diagram }: { diagram: Schematic }) {
  const [kind, ...terms] = diagram;
  const [a, b, c] = terms;
  let label = terms.join(' then ');
  if (kind === 'join') label = a + ' and ' + b + ' lead to ' + c;
  if (kind === 'split') label = a + ' branches to ' + b + ' and ' + c;
  if (kind === 'tree') label = a + ' connects through ' + b + ' to ' + c;
  if (kind === 'packet') label = terms.join(', ');
  if (kind === 'compare') label = a + ' ' + b + ' ' + terms[4] + ', ' + c + ' ' + terms[3] + ' ' + terms[4];
  if (kind === 'exchange') label = a + ' sends ' + b + ' to ' + c + ' and receives ' + terms[3];
  return (
    <Drawing label={label}>
      <Chart diagram={diagram} />
    </Drawing>
  );
}
