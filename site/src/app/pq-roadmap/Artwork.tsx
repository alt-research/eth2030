import type { Direction } from './evidence';
import styles from './notes.module.css';

export function SignalArt() {
  return (
    <svg className={styles.signal} viewBox="0 0 600 260" fill="none" aria-hidden="true">
      <defs>
        <pattern
          id="pq-hatch"
          width="5"
          height="5"
          patternUnits="userSpaceOnUse"
          patternTransform="rotate(35)"
        >
          <rect width="2.2" height="5" fill="currentColor" />
        </pattern>
        <pattern id="pq-screen" width="7" height="7" patternUnits="userSpaceOnUse">
          <rect width="2.4" height="2.4" fill="currentColor" />
        </pattern>
        <path id="pq-ring" d="M-235 0a235 62 0 1 0 470 0a235 62 0 1 0 -470 0" />
      </defs>
      <rect x="91" y="17" width="490" height="230" fill="url(#pq-screen)" opacity=".16" />
      <g stroke="currentColor">
        <path d="M310 0V260M33 130H600" strokeDasharray="3 5" opacity=".65" />
        <path
          d="M38 43H54M46 35V51M564 43H580M572 35V51M564 217H580M572 209V225M38 217H54M46 209V225"
          strokeWidth="2"
        />
        <g transform="translate(310 130)" className={styles.rings}>
          {Array.from({ length: 13 }, (_, i) => (
            <use
              key={i}
              href="#pq-ring"
              transform={`rotate(${(i - 6) * 4})`}
              strokeWidth={i % 6 === 0 ? 1.8 : 0.75}
            />
          ))}
        </g>
      </g>
      <g fill="currentColor" transform="translate(310 130)">
        <g transform="rotate(-24)">
          <rect x="-242" y="-7" width="14" height="14" />
          <rect x="228" y="-7" width="14" height="14" />
        </g>
        <g transform="rotate(24)">
          <rect x="-240" y="-5" width="10" height="10" />
          <rect x="230" y="-5" width="10" height="10" />
        </g>
        <g stroke="currentColor" fill="none" strokeWidth="6" className={styles.orbit}>
          <use href="#pq-ring" transform="rotate(15)" />
          <use href="#pq-ring" transform="rotate(-15)" />
        </g>
        <g className={styles.diamond}>
          <path fill="var(--yellow)" stroke="var(--yellow)" strokeWidth="15" d="M0 -106 86 5 0 106 -86 5Z" />
          <path d="M0 -106 -86 -5 -64 7 0 -68ZM0 -51 -54 12 -32 24 0 -13ZM0 4 -21 29 0 40ZM-86 15 0 61 0 106Z" />
          <path d="M0 -106 86 -5 0 -43Z" />
          <path d="M0 -43 86 -5 0 40Z" fill="url(#pq-hatch)" stroke="currentColor" strokeWidth="1.5" />
          <path d="M0 61 86 15 0 106Z" fill="url(#pq-screen)" stroke="currentColor" strokeWidth="2.5" />
        </g>
      </g>
    </svg>
  );
}

function Key() {
  return (
    <g transform="translate(0 -1)">
      <path
        d="M28 35V51L57 68 64 64 76 71V77L87 83V76L104 86V92L116 99 134 89V73L87 46V35L57 18Z"
        fill="var(--panel)"
        strokeWidth="2.5"
      />
      <path
        d="M28 35 57 18 87 35 78 40 134 73 116 83 60 50 57 52Z M44 35 57 42 69 35 57 28Z"
        fillRule="evenodd"
        fill="currentColor"
      />
      <path d="M116 83V99M57 52V68M35 44V52M41 47V55M47 51V59" />
      <path d="M77 46 120 71" stroke="var(--panel)" strokeWidth="2.5" />
    </g>
  );
}

function Attestation() {
  return (
    <>
      <path d="M21 67 66 94 137 54M21 77 66 104 137 64" strokeWidth="2.6" />
      <g className={styles.lift}>
        <path d="M21 56 93 14 138 40V45L66 87 21 61Z" fill="var(--panel)" />
        <path d="M21 56 93 14 138 40 66 82Z" fill="currentColor" />
        <path
          d="M85 30 101 39M76 35 102 50M67 40 93 55M46 55Q57 52 64 62Q66 70 55 64Q49 58 66 59L74 60 70 55 82 58"
          stroke="var(--panel)"
          strokeWidth="2.8"
        />
        <path d="M105 71 122 61 139 71V89L122 99 105 89Z" fill="var(--panel)" strokeWidth="2.6" />
        <path d="M113 80 120 87 132 73" strokeWidth="3.5" />
      </g>
    </>
  );
}

function Matrix() {
  return (
    <g transform="translate(80 19)" strokeWidth="1.8">
      <path d="M-53 29V57L0 86 53 57V29M0 58V86M-35 39V66M-18 49V76M18 49V76M35 39V66M-53 43 0 72 53 43" />
      {Array.from({ length: 9 }, (_, i) => {
        const col = i % 3,
          row = Math.floor(i / 3);
        return (
          <g key={i} transform={`translate(${(col - row) * 17.65} ${(col + row) * 9.65})`}>
            <path d="M0 0 17.65 9.65 0 19.3 -17.65 9.65Z" />
          </g>
        );
      })}
      <path d="M-17 49 0 58V72L-17 63ZM18 62 35 53V67L18 76Z" fill="currentColor" />
      <g className={styles.lift}>
        <path d="M0 -11 18 -1V12L0 22 -18 12V-1Z" fill="var(--panel)" strokeWidth="2.4" />
        <path d="M0 -11 18 -1 0 9 -18 -1Z" fill="currentColor" />
        <path d="M0 9V22" />
      </g>
    </g>
  );
}

const illustrations = { registration: Key, signatures: Attestation, proofs: Matrix };

export function DirectionArt({ direction }: { direction: Direction }) {
  const Illustration = illustrations[direction];
  return (
    <div className={styles.illustration} aria-hidden="true">
      <svg viewBox="0 0 160 116" fill="none" stroke="currentColor" strokeWidth="2">
        <Illustration />
      </svg>
    </div>
  );
}
