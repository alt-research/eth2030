import styles from './pqai.module.css';

/** Joins CSS-module class names, including hyphenated ones. */
export const cx = (...names: string[]): string =>
  names.map(name => styles[name]).filter(Boolean).join(' ');
