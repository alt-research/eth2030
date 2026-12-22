// A saved theme overrides the default dark palette before hydration.
export const THEME_KEY = 'eth2030-theme';

/** Runs before first paint so a remembered theme does not flash the other one. It goes in as raw
 *  markup inside a hidden element, because React warns about <script> elements it renders itself. */
export const THEME_INIT = `<script>try{var t=localStorage.getItem('${THEME_KEY}');if(t==='light'||t==='dark')document.documentElement.setAttribute('data-theme',t)}catch(e){}</script>`;
