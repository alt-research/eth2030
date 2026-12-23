import styles from './tracker.module.css';

// Offset the same clipped sheet to build the proposal index in perspective.
export default function IndexArt() {
  return (
    <svg className={styles.art} viewBox="0 0 640 180" fill="currentColor" aria-hidden="true">
      <defs>
        <pattern id="index-dots" width="8" height="8" patternUnits="userSpaceOnUse">
          <circle cx="2" cy="2" r="1" />
        </pattern>
        <pattern
          id="index-hatch"
          patternUnits="userSpaceOnUse"
          width="8"
          height="8"
          patternTransform="rotate(34)"
        >
          <rect width="3" height="8" />
        </pattern>
        <path id="index-page" d="M0 0H110L146 36V186H0Z" />
        <g id="index-file">
          <use href="#index-page" fill="var(--yellow)" stroke="currentColor" strokeWidth="2.5" />
          <path
            d="M110 0V36H146M12 14H38M12 23H28M12 72H134M12 82H134M12 92H94"
            fill="none"
            stroke="currentColor"
            strokeWidth="3"
          />
          <path d="M12 134H134V174H12Z" fill="url(#index-hatch)" />
        </g>
      </defs>
      <path fill="url(#index-dots)" d="M92 0H640V180H0Z" opacity=".5" />
      <g transform="translate(198 46) skewX(-24)">
        {[0, 30, 60, 90, 120, 150].map((x) => (
          <use key={x} href="#index-file" x={x} y={-x / 4} />
        ))}
        <g transform="translate(180 -45)">
          <use href="#index-page" />
          <path d="M112 -2V34H150" stroke="var(--yellow)" strokeWidth="4" fill="none" />
          <path
            fill="var(--yellow)"
            d="M12 14H35V18H12ZM12 23H23V27H12ZM12 157H99V161H12ZM12 166H64V170H12ZM124 157H134V167H124Z"
          />
          <g transform="translate(17 38) scale(.43)" fill="var(--yellow)">
            <path d="M128 0 24 120 50 134 128 44ZM128 66 63 141 89 155 128 110ZM128 132 102 162 128 176ZM24 144 128 200 128 256Z" />
            <path d="M128 0 232 120 128 76ZM128 200 232 144 128 256Z" fillOpacity=".82" />
            <path d="M128 76 232 120 128 176Z" fillOpacity=".6" />
          </g>
        </g>
      </g>
      <g className={styles.scan}>
        <path d="M72 128H192V132H72ZM102 119H192V122H102ZM54 126H62V134H54ZM102 70H168V72H102ZM454 76H686V80H454ZM484 85H666V87H484ZM426 131H542V133H426ZM552 128H560V136H552Z" />
      </g>
      <path fill="url(#index-hatch)" d="M550 0H640V44H520ZM568 147H640V180H546Z" />
    </svg>
  );
}
