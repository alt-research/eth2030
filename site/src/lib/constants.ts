export const COLORS = {
  bg: '#0a0a1e',
  surface: '#12122a',
  purple: '#8c8dfc',
  blue: '#627eea',
  teal: '#2de2e6',
  pink: '#ff6b9d',
  deep: '#3a1c71',
  text: '#e0e0ff',
  dim: '#9090b8',
} as const;

export const SITE_HOST = 'eth2030.com';
export const SITE_URL = `https://${SITE_HOST}/`;
export const GITHUB_URL = 'https://github.com/alt-research/eth2030';
export const DOCS_URL = `${GITHUB_URL}/tree/master/docs`;
export const STRAWMAP_URL = 'https://strawmap.org/';

export const SITE_MENU = [
  { href: '/roadmap/', label: 'Roadmap' },
  { href: '/eips/', label: 'EIPs' },
  { href: '/pq-roadmap/', label: 'PQ notes' },
] as const;
