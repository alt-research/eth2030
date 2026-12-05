// The tracker's interactions, as plain DOM code with no React, so the single-file copy of the page
// (built from the static export) can run exactly the same logic. Every state it sets lives in an
// attribute (hidden, aria-*, data-pq-*, data-theme), never in a class name, because class names are
// rewritten by the CSS-module build.

// Shared with the rest of the site (src/lib/theme.ts), so one choice covers every page.
export const THEME_KEY = 'eth2030-theme';

const all = (selector: string, within: ParentNode): HTMLElement[] => Array.from(within.querySelectorAll<HTMLElement>(selector));

/**
 * Wires up the tracker's controls. The server-rendered page is complete without this; every state it sets
 * lives in an attribute (hidden, aria-*, data-pq-*) that pqai.module.css styles, never in a class name.
 */
export function wire(root: HTMLElement, signal: AbortSignal): () => void {
  const calm = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const on = { signal };

  // Tabs: the reader picker.
  const selectTab = (box: Element, name: string | undefined, focus = false) => {
    all('[data-pq-tab]', box).forEach(tab => {
      const selected = tab.dataset.pqTab === name;
      tab.setAttribute('aria-selected', String(selected));
      tab.tabIndex = selected ? 0 : -1;
      if (selected && focus) tab.focus();
    });
    all('[data-pq-panel]', box).forEach(panel => { panel.hidden = panel.dataset.pqPanel !== name; });
  };
  all('[data-pq-tabs]', root).forEach(box => {
    const tabs = all('[data-pq-tab]', box);
    tabs.forEach((tab, i) => {
      tab.addEventListener('click', () => selectTab(box, tab.dataset.pqTab), on);
      tab.addEventListener('keydown', event => {
        const step = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0;
        if (!step) return;
        event.preventDefault();
        selectTab(box, tabs[(i + step + tabs.length) % tabs.length].dataset.pqTab, true);
      }, on);
    });
  });

  // Theme: follows the system until the reader picks one; the choice is remembered. There can be more
  // than one switch (the single-file copy has one per view), so they all toggle the same root.
  const themeButtons = all('[data-pq-theme-toggle]', root);
  if (themeButtons.length) {
    const system = window.matchMedia('(prefers-color-scheme: light)');
    // A theme picked elsewhere on the site sits on <html>; after a client-side visit the init script
    // has not run, so take it from there.
    const html = document.documentElement;
    if (!root.dataset.theme && html.dataset.theme) root.dataset.theme = html.dataset.theme;
    const current = () => root.dataset.theme ?? (system.matches ? 'light' : 'dark');
    const sync = () => {
      const next = current() === 'light' ? 'dark' : 'light';
      themeButtons.forEach(button => {
        const label = button.querySelector('[data-pq-theme-label]');
        if (label) label.textContent = next === 'light' ? 'Light' : 'Dark';
        button.setAttribute('aria-label', `Switch to the ${next} theme`);
      });
    };
    themeButtons.forEach(button => {
      button.addEventListener('click', () => {
        root.dataset.theme = current() === 'light' ? 'dark' : 'light';
        html.dataset.theme = root.dataset.theme;
        try { localStorage.setItem(THEME_KEY, root.dataset.theme); } catch { /* storage can be unavailable; the switch still works */ }
        sync();
      }, on);
      button.hidden = false;
    });
    system.addEventListener('change', sync, on);
    sync();
  }

  // Track cards: stage filter and open-all.
  const cards = all('[data-pq-track]', root);
  const filters = all('[data-pq-filter]', root);
  const none = root.querySelector<HTMLElement>('[data-pq-none]');
  const filter = (group: string | undefined) => {
    let shown = 0;
    cards.forEach(card => {
      card.hidden = group !== 'all' && card.dataset.pqGroup !== group;
      if (!card.hidden) shown += 1;
    });
    filters.forEach(button => button.setAttribute('aria-pressed', String(button.dataset.pqFilter === group)));
    if (none) none.hidden = shown > 0;
  };
  filters.forEach(button => button.addEventListener('click', () => filter(button.dataset.pqFilter), on));

  const records = Array.from(root.querySelectorAll<HTMLDetailsElement>('details[data-pq-record]'));
  const toggle = root.querySelector<HTMLElement>('[data-pq-toggle-all]');
  const syncToggle = () => {
    if (!toggle) return;
    const closed = records.some(record => !record.open);
    toggle.textContent = closed ? 'Open all records' : 'Close all records';
    toggle.setAttribute('aria-pressed', String(!closed));
  };
  if (toggle) {
    toggle.hidden = false;
    toggle.addEventListener('click', () => {
      const open = records.some(record => !record.open);
      records.forEach(record => { record.open = open; });
      syncToggle();
    }, on);
  }
  records.forEach(record => record.addEventListener('toggle', syncToggle, on));
  syncToggle();

  // Timeline: show or hide a kind of milestone.
  const kinds = all('[data-pq-kind]', root);
  const rows = all('[data-pq-row]', root);
  kinds.forEach(button => button.addEventListener('click', () => {
    button.setAttribute('aria-pressed', String(button.getAttribute('aria-pressed') !== 'true'));
    const shown = kinds.filter(kind => kind.getAttribute('aria-pressed') === 'true').map(kind => kind.dataset.pqKind);
    rows.forEach(row => { row.hidden = !shown.includes(row.dataset.pqRow); });
  }, on));

  // Link directory: one kind at a time plus a typed word. Groups with a match open, the others hide.
  let resetLinks = () => {};
  const directory = root.querySelector<HTMLElement>('[data-pq-links]');
  const word = directory?.querySelector<HTMLInputElement>('[data-pq-lsearch]');
  const opener = directory?.querySelector<HTMLElement>('[data-pq-lopen]');
  if (directory && word && opener) {
    const links = all('[data-pq-link]', directory);
    const groups = Array.from(directory.querySelectorAll<HTMLDetailsElement>('details[data-pq-lgroup]'));
    const linkKinds = all('[data-pq-lkind]', directory);
    const found = directory.querySelector('[data-pq-lfound]');
    const empty = directory.querySelector<HTMLElement>('[data-pq-lnone]');
    let kind: string | undefined = 'all';
    const syncOpener = () => {
      const closed = groups.some(group => !group.hidden && !group.open);
      opener.textContent = closed ? 'Open all groups' : 'Close all groups';
      opener.setAttribute('aria-pressed', String(!closed));
    };
    const run = () => {
      const query = word.value.trim().toLowerCase();
      const narrowed = !!query || kind !== 'all';
      links.forEach(link => {
        link.hidden = (kind !== 'all' && link.dataset.pqLink !== kind) || (!!query && !(link.textContent ?? '').toLowerCase().includes(query));
      });
      groups.forEach(group => {
        const mine = all('[data-pq-link]', group);
        const left = mine.filter(link => !link.hidden).length;
        group.hidden = !left;
        group.open = narrowed && left > 0;
        const count = group.querySelector('[data-pq-lcount]');
        if (count) count.textContent = narrowed ? `${left} of ${mine.length}` : String(mine.length);
      });
      const shown = links.filter(link => !link.hidden).length;
      linkKinds.forEach(button => button.setAttribute('aria-pressed', String(button.dataset.pqLkind === kind)));
      if (found) found.textContent = narrowed ? `${shown} of ${links.length} links shown` : `${links.length} links in ${groups.length} groups`;
      if (empty) empty.hidden = shown > 0;
      opener.hidden = !shown;
      syncOpener();
    };
    linkKinds.forEach(button => button.addEventListener('click', () => { kind = button.dataset.pqLkind; run(); }, on));
    word.addEventListener('input', run, on);
    opener.hidden = false;
    opener.addEventListener('click', () => {
      const open = groups.some(group => !group.hidden && !group.open);
      groups.forEach(group => { if (!group.hidden) group.open = open; });
      syncOpener();
    }, on);
    groups.forEach(group => group.addEventListener('toggle', syncOpener, on));
    resetLinks = () => { kind = 'all'; word.value = ''; run(); };
  }

  // Glossary terms: a short explanation next to the word, read from the glossary itself.
  const tip = root.querySelector<HTMLElement>('[data-pq-tip]');
  let current: HTMLElement | null = null;
  const closeTip = () => {
    current?.setAttribute('aria-expanded', 'false');
    current = null;
    if (tip) tip.hidden = true;
  };
  const openTip = (term: HTMLElement) => {
    const id = `g-${term.dataset.pqTerm}`;
    const entry = document.getElementById(id);
    const title = tip?.querySelector('[data-pq-tip-title]');
    const text = tip?.querySelector('[data-pq-tip-text]');
    if (!tip || !entry || !title || !text) return;
    closeTip();
    current = term;
    term.setAttribute('aria-expanded', 'true');
    title.textContent = entry.querySelector('dt')?.textContent ?? '';
    text.textContent = entry.querySelector('dd')?.textContent ?? '';
    tip.querySelector('[data-pq-tip-link]')?.setAttribute('href', `#${id}`);
    tip.hidden = false;
    const host = (tip.offsetParent ?? root).getBoundingClientRect();
    const at = term.getBoundingClientRect();
    tip.style.left = `${Math.max(0, Math.min(at.left - host.left, host.width - tip.offsetWidth))}px`;
    tip.style.top = `${at.bottom - host.top + 8}px`;
  };
  const toggleTip = (term: HTMLElement) => (current === term ? closeTip() : openTip(term));

  // In-page links: open whatever hides the target, then scroll to it.
  const go = (id: string): boolean => {
    const target = id ? document.getElementById(id) : null;
    if (!target || !root.contains(target)) return false;
    const panel = target.closest<HTMLElement>('[data-pq-panel]');
    const box = panel?.closest('[data-pq-tabs]');
    if (panel?.hidden && box) selectTab(box, panel.dataset.pqPanel);
    if (target.closest<HTMLElement>('[data-pq-track]')?.hidden) filter('all');
    if (target.closest<HTMLElement>('[data-pq-lgroup]')?.hidden) resetLinks();
    for (let node: Element | null = target; node; node = node.parentElement) if (node instanceof HTMLDetailsElement) node.open = true;
    // 'instant', not 'auto': the site's global smooth scrolling would otherwise still animate for calm readers.
    target.scrollIntoView({ behavior: calm ? 'instant' : 'smooth', block: 'start' });
    return true;
  };
  document.addEventListener('click', event => {
    if (!(event.target instanceof Element)) return;
    const term = event.target.closest<HTMLElement>('[data-pq-term]');
    if (term) {
      event.preventDefault();
      toggleTip(term);
      return;
    }
    const link = event.target.closest<HTMLAnchorElement>('a[href^="#"]');
    if (tip && !tip.hidden && (link || !event.target.closest('[data-pq-tip]'))) closeTip();
    const id = link?.getAttribute('href')?.slice(1);
    if (!id || !go(id)) return;
    event.preventDefault();
    history.replaceState(null, '', `#${id}`);
  }, on);
  document.addEventListener('keydown', event => {
    const term = event.target instanceof Element ? event.target.closest<HTMLElement>('[data-pq-term]') : null;
    if (term && (event.key === 'Enter' || event.key === ' ')) {
      event.preventDefault();
      toggleTip(term);
    } else if (event.key === 'Escape' && current) {
      const opener = current;
      closeTip();
      opener.focus();
    }
  }, on);
  window.addEventListener('resize', closeTip, on);
  if (location.hash) go(location.hash.slice(1));

  // Motion on first view, and the current-section marker in the bar.
  const seen = new IntersectionObserver(entries => entries.forEach(entry => {
    if (!entry.isIntersecting) return;
    entry.target.setAttribute('data-pq-play', '');
    seen.unobserve(entry.target);
  }), { threshold: 0.25 });
  if (!calm) all('[data-pq-anim]', root).forEach(element => seen.observe(element));

  const nav = new Map(all('[data-pq-nav] a', root).map(link => [link.getAttribute('href')?.slice(1), link]));
  const strip = root.querySelector<HTMLElement>('[data-pq-nav]');
  const spy = new IntersectionObserver(entries => entries.forEach(entry => {
    if (!entry.isIntersecting) return;
    const link = nav.get(entry.target.id); // none for the page top, which clears the marker
    nav.forEach(other => (other === link ? other.setAttribute('aria-current', 'true') : other.removeAttribute('aria-current')));
    if (strip) strip.scrollLeft = link ? link.offsetLeft - strip.offsetLeft - (strip.clientWidth - link.offsetWidth) / 2 : 0;
  }), { rootMargin: '-45% 0px -50% 0px' });
  all('main > section[id], [data-pq-top]', root).forEach(section => spy.observe(section));

  return () => {
    seen.disconnect();
    spy.disconnect();
  };
}
