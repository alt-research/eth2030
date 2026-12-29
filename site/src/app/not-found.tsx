import { ViewLink as Link } from '@/components/Implementation';
import LinkArrow from '@/components/ui/LinkArrow';
import styles from './not-found.module.css';

function ErrorGraphic() {
  return (
    <svg className={styles.graphic} viewBox="0 0 800 340" fill="none" aria-hidden="true">
      <defs>
        <path id="error-four" d="M76 0h66L62 154h50v-53h55v53h25v48h-25v48h-55v-48H0v-47Z" />
        <clipPath id="error-slices">
          <path d="M0 100h800v7H0zM0 222h800v13H0zM0 242h800v2H0z" />
        </clipPath>
        <g id="error-digits">
          <use href="#error-four" x="34" y="45" />
          <use href="#error-four" x="574" y="45" />
        </g>
        <pattern id="error-wire" width="12" height="20" patternUnits="userSpaceOnUse">
          <path d="M0 0l12 20M12 0 0 20M0 10h12" stroke="currentColor" strokeWidth=".65" />
        </pattern>
        <g id="error-trace">
          <path d="M0 170h69M33 135h96M62 209h58M174 193h99M199 85h40" stroke="currentColor" />
          <path
            d="M12 160h24v3H12zM44 140h8v6h-8zM204 185h34v5h-34zM251 185h7v5h-7zM84 244h33v3H84z"
            fill="currentColor"
          />
        </g>
      </defs>

      <use href="#error-digits" fill="var(--digit)" />
      <g clipPath="url(#error-slices)">
        <use href="#error-digits" fill="var(--bg)" />
        <g className={styles.shift}>
          <use href="#error-digits" x="-11" fill="currentColor" />
          <use href="#error-digits" x="6" fill="var(--digit)" />
        </g>
      </g>
      <use href="#error-trace" />
      <use href="#error-trace" transform="rotate(180 400 170)" />

      <g transform="translate(400 170)" stroke="currentColor">
        <circle r="145" opacity=".28" />
        <circle r="135" strokeWidth="11" strokeDasharray="1 4" opacity=".65" />
        <circle
          className={styles.dial}
          r="145"
          pathLength="360"
          strokeWidth="3"
          strokeDasharray="52 8 2 2 2 93 18 3"
        />
        <circle r="118" strokeDasharray="4 5" opacity=".45" />
        <path d="M-164 0h66M98 0h66M0-164v42M0 122v42" />
        <path
          d="M-92-92l-20-20M92 92l20 20M-92 92l-20 20M92-92l20-20"
          stroke="var(--digit)"
          strokeWidth="3"
        />
        <g className={styles.crystal} strokeWidth="1.5" strokeLinejoin="round">
          <path d="M0-98-62 5 0-23Z" fill="currentColor" fillOpacity=".8" />
          <path d="M0-98 62 5 0-23Z" fill="currentColor" fillOpacity=".13" />
          <path d="M-62 5 0-23 62 5 0 40Z" fill="currentColor" fillOpacity=".28" />
          <path d="M-62 17 0 53V102Z" fill="currentColor" fillOpacity=".85" />
          <path d="M62 17 0 53V102Z" fill="currentColor" fillOpacity=".12" />
          <path d="M0-98-62 5 0 40 62 5ZM-62 17 0 53 62 17 0 102Z" fill="url(#error-wire)" />
          <path d="M0-98V40" />
        </g>
      </g>
    </svg>
  );
}

export default function NotFound() {
  return (
    <main className={`wrap ${styles.page}`}>
      <ErrorGraphic />
      <h1 className="display">
        <span className="sr-only">Error 404. </span>Page not found
      </h1>
      <div className={styles.actions}>
        <Link href="/">
          <LinkArrow direction="left" /> Back to ETH2030
        </Link>
        <Link href="/eips/">
          Browse EIPs <LinkArrow direction="right" />
        </Link>
      </div>
    </main>
  );
}
