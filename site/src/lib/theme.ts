// Theme: <html> carries data-theme ("light" or "dark") once the reader picks one. Until then the
// site follows the system setting. The PQAI tracker reads the same key for its own root, so one
// choice covers every page. Kept out of the client components so the server layout can import
// the init script as a plain string.
export const THEME_KEY = 'eth2030-theme';

/** Runs before first paint so a remembered theme does not flash the other one. It goes in as raw
 *  markup inside a hidden element, because React warns about <script> elements it renders itself. */
export const THEME_INIT = `<script>try{var t=localStorage.getItem('${THEME_KEY}');if(t==='light'||t==='dark')document.documentElement.setAttribute('data-theme',t)}catch(e){}</script>`;
