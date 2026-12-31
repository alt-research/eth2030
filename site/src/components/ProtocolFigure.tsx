import type { Implementation } from '@/data/projects';
import CppProcessor from './CppProcessor';
import styles from './ProtocolFigure.module.css';

/** Draw a triangular mesh by interpolating along pairs of edges in each facet. */
type Point = [number, number];

function Facet({
  points,
  fill,
  steps = 11,
}: {
  points: [Point, Point, Point];
  fill: string;
  steps?: number;
}) {
  const lines = points
    .map(([x, y], n) => {
      const [a, b] = points[(n + 1) % 3];
      const [c, d] = points[(n + 2) % 3];
      return Array.from({ length: steps - 1 }, (_, i) => {
        const t = (i + 1) / steps;
        return `M${(x + (a - x) * t).toFixed(1)} ${(y + (b - y) * t).toFixed(1)}L${(x + (c - x) * t).toFixed(1)} ${(y + (d - y) * t).toFixed(1)}`;
      }).join('');
    })
    .join('');
  return (
    <g>
      <polygon points={points.join(' ')} fill={fill} />
      <path d={lines} fill="none" strokeWidth=".55" strokeOpacity=".58" />
    </g>
  );
}

function Crystal() {
  const tip: Point = [288, 20],
    left: Point = [218, 136],
    right: Point = [358, 136];
  const back: Point = [288, 104],
    front: Point = [288, 175];
  const split: Point = [288, 189],
    base: Point = [288, 241];
  return (
    <g className={styles.crystal} stroke="#95fff7" strokeLinejoin="round">
      <Facet points={[tip, left, back]} fill="url(#face)" />
      <Facet points={[tip, back, right]} fill="#113c43" />
      <Facet points={[left, front, back]} fill="#125658" steps={7} />
      <Facet points={[right, back, front]} fill="#0a242d" steps={7} />
      <Facet points={[[218, 150], split, base]} fill="url(#face)" steps={8} />
      <Facet points={[[358, 150], split, base]} fill="#0e444b" steps={8} />
      <path
        d="M288 20V175M218 136l70 39 70-39M218 150l70 39 70-39"
        stroke="#edffff"
        fill="none"
        strokeWidth="1.6"
      />
    </g>
  );
}

const circuits = [
  'M-10 100 76 143 108 127 210 178',
  'M-10 260 78 216 122 238 180 209',
  'M96 380 196 330 196 288 240 266',
  'M240 380 336 332 374 351 492 292 590 341',
  'M592 146 501 192 471 177 362 231',
  'M592 257 492 207 412 247 376 229',
  'M382 173 446 141 446 111 505 81 576 116',
  'M52 41 144 87 164 77 209 100',
];

// Project the four Rattle projects onto the same isometric plane as the Go stack.
function RattlePlane() {
  return (
    <g strokeLinejoin="round">
      <defs>
        <g id="tile" stroke="currentColor">
          <path d="M-84 0 0 42 84 0v12L0 54l-84-42Z" fill="#102426" />
          <path d="M-84 0 0 42 84 0v6L0 48l-84-42Z" fill="currentColor" fillOpacity=".55" />
          <path d="M-84 0 0-42 84 0 0 42Z" fill="#132c31" />
          <path d="M-84 0 0-42 84 0 0 42Z" fill="url(#mesh)" />
          <path d="M-72 0 0-36 72 0 0 36Z" strokeDasharray="2 4" />
          <path d="M-84 0 0 42 84 0" strokeWidth="2" className={styles.trace} />
        </g>
      </defs>
      <g color="#54fff2">
        <use href="#tile" x="288" y="198" />
        <use href="#tile" x="182" y="251" />
        <use href="#tile" x="394" y="251" />
        <use href="#tile" x="288" y="304" color="#e9ff31" />
      </g>
      <g stroke="#e9ff31">
        <path d="m100 215 106-53m164 0 106 53M100 298l106 53m164 0 106-53" strokeDasharray="2 4" />
        <path d="M92 211h8v8h-8zm384 0h8v8h-8zM92 294h8v8h-8zm384 0h8v8h-8z" fill="#e9ff31" />
      </g>
    </g>
  );
}

export default function ProtocolFigure({ view }: { view: Implementation }) {
  const cpp = view === 'cpp';
  const center = cpp ? 248 : 288;
  return (
    <div className={styles.figure}>
      <input
        className={styles.pause}
        type="checkbox"
        aria-label="Pause illustration"
        title="Pause illustration"
      />
      <svg aria-hidden="true" viewBox="0 0 576 380" fill="none">
        <defs>
          <linearGradient id="face" x2=".9" y2=".3">
            <stop stopColor="#bffff6" />
            <stop offset="1" stopColor="#178e91" />
          </linearGradient>
          <radialGradient id="light">
            <stop stopColor="#36ffe4" stopOpacity=".34" />
            <stop offset="1" stopColor="#36ffe4" stopOpacity="0" />
          </radialGradient>
          <pattern id="grid" width="64" height="32" patternUnits="userSpaceOnUse">
            <path d="M0 0 64 32M64 0 0 32" stroke="#69888f" strokeOpacity=".24" strokeWidth=".7" />
            <circle cx="32" cy="16" r="1.1" fill="#79969b" fillOpacity=".45" />
          </pattern>
          <pattern id="mesh" width="24" height="12" patternUnits="userSpaceOnUse">
            <path d="M0 0 24 12M24 0 0 12" stroke="#70fff6" strokeOpacity=".42" strokeWidth=".65" />
          </pattern>
          <g id="chip">
            <path d="M-144 0 0 66 144 0V7L0 73 -144 7Z" fill="#102426" stroke="currentColor" />
            <path d="M-144 0 0-66 144 0 0 66Z" fill="#0f242a" fillOpacity=".88" stroke="currentColor" />
            <path d="M-136 0 0-62 136 0 0 62Z" fill="url(#mesh)" stroke="currentColor" strokeOpacity=".42" />
            <path d="M-144 0 0 66 144 0" stroke="currentColor" strokeWidth="2" className={styles.trace} />
          </g>
          <g id="node" stroke="currentColor">
            <path d="M-10-5 0-10 10-5V6L0 11 -10 6Z" fill="#112329" />
            <path d="M-10-5 0 0 10-5 0-10Z" fill="currentColor" fillOpacity=".7" />
            <path d="M0 0V11" />
          </g>
        </defs>
        <path fill="url(#grid)" d="M0 0h576v380H0z" />
        <circle cx={center} cy="175" r="176" fill="url(#light)" opacity=".45" />
        <path d={`M${center} 0V380M0 142H576`} stroke="#94faf0" strokeOpacity=".35" strokeDasharray="2 6" />
        <g stroke="#54fff2">
          {circuits.map((d, i) => (
            <g key={d}>
              <path d={d} strokeOpacity=".38" strokeWidth=".8" />
              <path
                d={d}
                className={styles.trace}
                style={{ animationDelay: `-${i * 1.3}s` }}
                stroke={i % 3 ? '#54fff2' : '#e9ff31'}
                strokeWidth="2"
              />
            </g>
          ))}
        </g>
        <g color="#54fff2">
          <use href="#node" x="108" y="127" />
          <use href="#node" x="492" y="292" />
          <use href="#node" transform="translate(196 330) scale(.5)" />
          <use href="#node" x="446" y="111" />
          <use href="#node" x="122" y="238" color="#e9ff31" />
          <use href="#node" x="501" y="192" color="#e9ff31" />
          {cpp ? (
            <CppProcessor />
          ) : view === 'blood' ? (
            <g>
              <use href="#chip" transform="translate(189 268) scale(.65)" />
              <use href="#chip" transform="translate(387 268) scale(.65)" color="#e9ff31" />
            </g>
          ) : view === 'rattle' ? (
            <RattlePlane />
          ) : (
            <>
              <use href="#chip" x="288" y="290" opacity=".56" />
              <use href="#chip" x="288" y="271" color="#e9ff31" />
              <use href="#chip" x="288" y="252" />
            </>
          )}
        </g>
        <g transform={cpp ? 'translate(248 238) scale(.92) translate(-288 -250)' : undefined}>
          <ellipse cx="288" cy="250" rx="124" ry="54" fill="url(#light)" />
          <g stroke="#74fff1">
            <ellipse cx="288" cy="250" rx="77" ry="32" strokeDasharray="1 4" />
            <ellipse cx="288" cy="250" rx="66" ry="27" opacity=".55" />
            <ellipse cx="288" cy="250" rx="54" ry="22" className={styles.orbit} />
          </g>
          <Crystal />
        </g>
      </svg>
    </div>
  );
}
