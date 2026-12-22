import assert from 'node:assert/strict';
import test from 'node:test';
import { showBackToTop, subscribeToScroll } from '../src/lib/backToTop.ts';

test('the return link follows the restored scroll position and hides again near the top', (t) => {
  const viewport = Object.assign(new EventTarget(), { scrollY: 800 });
  globalThis.window = viewport;
  t.after(() => { delete globalThis.window; });

  const states = [showBackToTop()];
  const unsubscribe = subscribeToScroll(() => states.push(showBackToTop()));
  for (const y of [0, 240, 241, 0]) {
    viewport.scrollY = y;
    viewport.dispatchEvent(new Event('scroll'));
  }
  assert.deepEqual(states, [true, false, false, true, false]);

  unsubscribe();
  viewport.dispatchEvent(new Event('scroll'));
  assert.equal(states.length, 5);
});
