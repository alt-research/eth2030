import styles from './ProtocolFigure.module.css';

// The open circuit and two raised keys spell C++ in the plane of the board.
export default function CppProcessor() {
  return (
    <g transform="translate(248 238)" strokeLinejoin="round">
      <defs>
        <linearGradient id="cpp-wall">
          <stop stopColor="#236669" />
          <stop offset=".34" stopColor="#102e35" />
          <stop offset=".64" stopColor="#0b1b24" />
          <stop offset="1" stopColor="#1c484c" />
        </linearGradient>
        <path id="cpp-board" d="M124-65A170 95 0 1 0 124 65L73 38A100 55 0 1 1 73-38Z" />
        <path id="cpp-bus" pathLength="100" d="M113-62.5A159 89 0 1 0 113 62.5" />
        <linearGradient id="cpp-cap" x2=".25" y2="1">
          <stop stopColor="#f4ff98" />
          <stop offset=".48" stopColor="#dfef30" />
          <stop offset="1" stopColor="#acbf19" />
        </linearGradient>
        <path id="cpp-key" d="M-11-21H11V-7H34V7H11V21H-11V7H-34V-7H-11Z" />
        <g id="cpp-plus" stroke="#edff64">
          <path d="M-34 7H-11V21H11V7H34V20H11V34H-11V20H-34Z" fill="#515a1b" />
          <path d="M-34 7H-11V20H-34ZM11 7H34V20H11Z" fill="#273419" />
          <use href="#cpp-key" fill="url(#cpp-cap)" />
          <path d="M-34-7H-11V-21H11M-11 7V21H11" stroke="#faffc7" strokeWidth="1.6" />
          <path d="M-30 14H-15M15 14H30M-7 28H7" strokeWidth="2" strokeDasharray="1 3" />
        </g>
      </defs>

      <g stroke="#56f7eb">
        <use href="#cpp-board" y="18" fill="#112c33" />
        <path d="M-170 0a170 95 0 0 0 294 65v18A170 95 0 0 1-170 18Z" fill="url(#cpp-wall)" />
        <path d="M-170 12a170 95 0 0 0 294 65" strokeOpacity=".65" />
        <path d="M-168 21a170 95 0 0 0 292 50" strokeDasharray="2 5" strokeWidth="5" strokeOpacity=".78" />
        <path d="M-100 0A100 55 0 0 1 73-38l51-27v18L73-20A100 55 0 0 0-100 18Z" fill="#104449" />
        <path d="M73-38v18l51-27v-18Z" fill="#217276" />
        <use href="#cpp-board" fill="#0d333b" />
        <use href="#cpp-board" fill="url(#mesh)" strokeWidth="1.5" />
        <path d="M82-44A115 63 0 1 0 82 44" strokeWidth="5" strokeDasharray="2 6" strokeOpacity=".7" />
        <path d="M93-51A131 73 0 1 0 93 51" strokeDasharray="34 3 5 3" />
        <use href="#cpp-bus" strokeWidth="5" stroke="#062128" />
        <use href="#cpp-bus" />
        <use href="#cpp-bus" strokeWidth="3" stroke="#edff50" className={styles.signal} />
      </g>
      <g transform="translate(119 -1)">
        <use href="#cpp-plus" />
        <use href="#cpp-key" fill="#fcffce" className={styles.flash} />
      </g>
      <g transform="translate(204 -1)">
        <use href="#cpp-plus" />
        <use href="#cpp-key" fill="#fcffce" className={styles.flash} style={{ animationDelay: '.35s' }} />
      </g>
    </g>
  );
}
