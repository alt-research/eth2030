import { tracker, type DirectoryLink } from '@/lib/pqai';
import { Ext } from './Rich';
import { BlockHead, SectionHead } from './parts';
import { cx } from './cx';

const { directory } = tracker;
const TAGS = new Map(directory.kinds.map(kind => [kind.id, kind.tag]));

function Row({ link }: { link: DirectoryLink }) {
  return <li data-pq-link={link.kind}>
    <span className={cx('lk')}>{TAGS.get(link.kind)}</span>
    <div className={cx('lt')}><Ext href={link.url}>{link.title}</Ext>{link.note && <p>{link.note}</p>}</div>
    <span className={cx('lh')}>{[link.host, link.date].filter(Boolean).join(' · ')}</span>
  </li>;
}

/** Every external link on the page, once each. Interactions.tsx filters the list by kind and by a typed word. */
export default function Links() {
  const summary = `${directory.total} links in ${directory.groups.length} groups`;
  return <section id="links">
    <SectionHead id="links" title="Every site and source, [[in one place]]"
      sub={`${directory.total} links, each listed once and sorted by workstream. Start with the eight below, or filter the full list by kind or by a word.`} />
    <BlockHead title="Start here" note="eight worth bookmarking" />
    <ol className={cx('picks')}>
      {directory.picks.map((pick, i) => <li key={pick.url}>
        <span className={cx('pk-n')} aria-hidden="true">{String(i + 1).padStart(2, '0')}</span>
        <h4><Ext href={pick.url}>{pick.title}</Ext></h4>
        <p>{pick.why}</p>
        <small>{pick.host}</small>
      </li>)}
    </ol>
    <BlockHead title="The full list" note={summary} />
    <div className={cx('ldir')} data-pq-links="">
      <div className={cx('filters')} role="group" aria-label="Show links by kind">
        <button type="button" className={cx('fbtn')} data-pq-lkind="all" aria-pressed="true">All<span>{directory.total}</span></button>
        {directory.kinds.map(kind => <button type="button" className={cx('fbtn')} data-pq-lkind={kind.id} aria-pressed="false" key={kind.id}>{kind.label}<span>{kind.count}</span></button>)}
      </div>
      <div className={cx('search')}>
        <label><span>Find a link</span><input type="search" data-pq-lsearch="" placeholder="Type a word, such as leanVM" autoComplete="off" /></label>
        <span className={cx('found')} data-pq-lfound="" aria-live="polite">{summary}</span>
        <button type="button" className={cx('btn')} data-pq-lopen="" aria-pressed="false" hidden>Open all groups</button>
      </div>
      {directory.groups.map(group => <details className={cx('fold', 'lgroup')} id={`l-${group.id}`} data-pq-lgroup="" key={group.id}>
        <summary>
          <b>{group.title}</b><small>{group.line}</small>
          <span className={cx('lcount')} data-pq-lcount="">{group.items.length}</span><span className={cx('chev')} aria-hidden="true">▾</span>
        </summary>
        <ul className={cx('ll')}>{group.items.map(link => <Row link={link} key={link.url} />)}</ul>
      </details>)}
      <p className={cx('none')} data-pq-lnone="" hidden>No link matches. Clear the word or choose All.</p>
    </div>
  </section>;
}
