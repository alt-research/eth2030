import type { Layer } from '@/data/eips';
import styles from './entry.module.css';

// Top to bottom, the plates represent consensus, data and execution.
const plates = ['EL', 'DL', 'CL'] as const;

export default function EntryArt({ layer }: { layer: Layer }) {
  return (
    <svg viewBox="0 0 420 240" fill="currentColor" className={styles.art} aria-hidden="true">
      <defs>
        <pattern id="plate-dots" width="8" height="8" patternUnits="userSpaceOnUse">
          <circle cx="4" cy="4" r="1" />
        </pattern>
        <pattern
          id="plate-lines"
          width="6"
          height="6"
          patternTransform="rotate(40)"
          patternUnits="userSpaceOnUse"
        >
          <rect width="1.5" height="6" />
        </pattern>
        <path id="plate" d="M0 -48 112 0 0 48 -112 0Z" />
        <path id="trace" d="M25 151H73L113 111M333 111L372 72H425" />
      </defs>
      <path d="M188 0H420V240H4L90 154H60L118 96H92Z" fill="url(#plate-dots)" opacity=".5" />
      <g fill="none" stroke="currentColor">
        <path
          d="M72 104H98L150 52H182M104 20H134L145 31H174M332 45H358L407 -4M336 122H395L424 93M318 176H352L390 214H424M38 204H114L150 240M80 238L122 196"
          strokeWidth="1.5"
        />
        <path
          d="M80 127H88L126 89M302 68L374 -4M342 151H424M72 180H92L112 160M320 201H350L394 245"
          strokeWidth="4"
        />
        <use href="#trace" strokeWidth="7" />
        <use href="#trace" strokeWidth="3" stroke="var(--yellow)" className={styles.pulse} />
        <path d="M126 82V195M224 0V238M322 82V195" strokeDasharray="3 5" />
      </g>
      <path d="M20 146H30V156H20ZM68 100H76V108H68ZM66 174H78V186H66ZM100 16H108V24H100ZM310 195H322V207H310ZM346 170H358V182H346Z" />
      {plates.map((key, index) => {
        const active = layer === key || layer === 'cross';
        return (
          <g key={key} transform={`translate(224 ${178 - index * 30})`} stroke="currentColor" strokeWidth="2">
            <path d="M-112 0V6L0 54 112 6V0" />
            <use href="#plate" fill="var(--yellow)" />
            <use href="#plate" fill={active ? 'currentColor' : 'url(#plate-lines)'} />
            <path d="M-87 0 0 37 87 0" stroke={active ? 'var(--yellow)' : 'currentColor'} fill="none" />
            <rect x="118" y="-4" width="8" height="8" fill={active ? 'currentColor' : 'var(--yellow)'} />
          </g>
        );
      })}
      <g transform="translate(164 9) scale(.47)">
        <path d="M128 -12 242 118V151L128 269 14 151V118Z" fill="var(--yellow)" />
        <path d="M128 0 24 120 50 134 128 44ZM128 66 63 141 89 155 128 110ZM128 132 102 162 128 176ZM24 144 128 200 128 256Z" />
        <path d="M128 0 232 120 128 76ZM128 200 232 144 128 256Z" fillOpacity=".82" />
        <path d="M128 76 232 120 128 176Z" fillOpacity=".6" />
      </g>
    </svg>
  );
}
