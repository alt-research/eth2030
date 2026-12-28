// Run against the production export, served from site/out. Block third-party requests.
import assert from 'node:assert/strict';
import { mkdir } from 'node:fs/promises';
import { join } from 'node:path';
import { chromium } from 'playwright-core';
import { projects } from '../src/data/projects.ts';
import { evidence } from '../src/data/evidence.ts';
import { projectSample } from '../src/lib/evidence.ts';
import { EIPS } from '../src/data/eips.ts';

const origin = new URL(process.argv[2] ?? 'http://127.0.0.1:43821').origin;
const previews = process.env.PREVIEW_DIR;
if (previews) await mkdir(previews, { recursive: true });
const browser = await chromium.launch({ channel: 'chrome' });
const errors = [];
try {
  const context = await browser.newContext({ reducedMotion: 'reduce' });
  await context.route('**/*', (route) =>
    new URL(route.request().url()).origin === origin ? route.continue() : route.abort(),
  );
  const page = await context.newPage();
  page.setDefaultTimeout(5500);
  page.on('pageerror', (error) => errors.push(error.message));
  page.on('console', (msg) => {
    if (/hydration|Minified React error/i.test(msg.text())) errors.push(msg.text());
  });
  const nav = page.locator('.implementation');
  const body = () => page.locator('main').innerText();
  const link = (text) => nav.getByRole('link', { name: text, exact: true });
  async function ready(view, tab = page) {
    await tab.waitForSelector('.search-btn:enabled');
    await tab.waitForFunction(
      (view) =>
        document.documentElement.dataset.implementation === view && !document.documentElement.dataset.resolving,
      view,
    );
    await tab.evaluate(async () => {
      await document.fonts.ready;
      await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
    });
    assert.equal(await tab.locator('.implementation [aria-current]').innerText(), view === 'go' ? 'Go' : 'Rattle');
    assert.equal(await tab.locator('.mark').getAttribute('href'), view === 'go' ? '/' : '/rattle/');
    assert.equal(await tab.locator('.menu-in a').first().getAttribute('href'), view === 'go' ? '/' : '/rattle/');
    assert.doesNotMatch(await tab.title(), /Go and ETH2030 Rattle/);
    if (view === 'rattle') {
      assert.equal(await tab.locator('.menu-in a[href="/rattle/#repositories"]').count(), 1);
      assert.equal(await tab.locator('footer a[href="/rattle/#getting-started"]').count(), 1);
    }
  }
  async function visit(path, view = 'rattle') {
    await page.goto(origin + path);
    await ready(view);
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, path);
  }
  async function aligned(id, toolbar = false) {
    const [top, bottom] = await page.evaluate(
      ({ id, toolbar }) => {
        const el = document.getElementById(id);
        const bar = document.querySelector(toolbar ? '[role=search]' : '.site-bar');
        return [el?.getBoundingClientRect().top, bar.getBoundingClientRect().bottom];
      },
      { id, toolbar },
    );
    assert.ok(top >= bottom - 1 && top < (await page.viewportSize()).height, `${id} at ${top} behind ${bottom}`);
  }
  async function save(name, fullPage = false) {
    if (previews) await page.screenshot({ path: join(previews, name + '.png'), fullPage });
  }

  // Delay the client scripts, leaving the synchronous view resolver and CSS intact.
  const cold = await context.newPage();
  let release;
  const barrier = new Promise((resolve) => {
    release = resolve;
  });
  await cold.route('**/_next/**/*.js*', async (route) => {
    await barrier;
    await route.continue();
  });
  await cold.goto(origin + '/eips/eip-7495/?impl=rattle', { waitUntil: 'commit' });
  await cold.waitForSelector('.view-loading', { timeout: 5000 });
  assert.equal(await cold.locator('main').isVisible(), false);
  release();
  await ready('rattle', cold);
  assert.match(await cold.locator('main').innerText(), /No published evidence yet/);
  const plain = await browser.newPage({ javaScriptEnabled: false });
  await plain.route('**/*', (route) =>
    new URL(route.request().url()).origin === origin ? route.continue() : route.abort(),
  );
  await plain.goto(origin + '/eips/?impl=rattle');
  assert.match(await plain.locator('main').innerText(), /Static reports show ETH2030 Go/);
  await plain.goto(origin + '/rattle/#hegota-public');
  await plain.waitForSelector('#hegota-public', { state: 'visible', timeout: 5000 });
  assert.match(await plain.locator('#hegota-public').innerText(), /slot 74838/);
  await plain.close();

  const filtered = '/eips/?q=8141&layer=EL&type=eip&status=partial&x=1&x=2#fork-hegota';
  await visit(filtered, 'go');
  await link('Rattle').focus();
  await page.keyboard.press('Enter');
  await ready('rattle');
  assert.ok(await link('Rattle').evaluate((el) => el === document.activeElement && el.matches(':focus-visible')));
  assert.equal(page.url(), origin + filtered.replace('#', '&impl=rattle#'));
  await aligned('fork-hegota', true);
  assert.match(await body(), /Go entries marked Partial/);
  assert.equal(await page.locator('[aria-label="Filter by status"]').count(), 0);
  await link('Go').click();
  await ready('go');
  assert.equal(page.url(), origin + filtered);
  assert.equal(await cold.locator('.mark').getAttribute('href'), '/rattle/');
  await cold.close();
  await page.goBack();
  await ready('rattle');
  await page.goForward();
  await ready('go');
  await link('Rattle').click();
  await ready('rattle');
  await page.reload();
  await ready('rattle');
  await page.locator('#fork-hegota a[href^="/eips/eip-8141/"]').click();
  await ready('rattle');
  assert.match(await body(), /1,794 state and 1,856 blockchain/);
  for (const selector of ['a[rel=prev]', 'a[rel=next]', 'nav[aria-label="Tracker entries"] a:first-child']) {
    const params = new URL(await page.locator(selector).getAttribute('href'), origin).searchParams;
    assert.deepEqual(Object.fromEntries(params), {
      q: '8141',
      type: 'eip',
      layer: 'EL',
      status: 'partial',
      impl: 'rattle',
    });
  }
  await page.locator('nav[aria-label="Tracker entries"] a:first-child').click();
  await ready('rattle');
  await aligned('fork-hegota', true);
  await page.getByRole('button', { name: /Go entries marked/ }).click();
  assert.equal(new URL(page.url()).searchParams.has('status'), false);
  await page.locator('main input[type=search]').fill('2537');
  assert.match(await link('Go').getAttribute('href'), /q=2537/);
  assert.equal(new URL(page.url()).hash, '');

  for (const [path, id] of [
    ['roadmap', 'fork-i'],
    ['roadmap', 'fork-hegota'],
    ['pq-roadmap', 'proofs'],
    ['roadmap', 'hegota-group-e'],
    ['roadmap', 'remaining-work'],
    ['eips/eip-7495', 'qualification'],
  ]) {
    const url = `/${path}/?extra=1#${id}`;
    await visit(url, 'go');
    await aligned(id);
    await link('Rattle').click();
    await ready('rattle');
    await aligned(id);
    assert.doesNotMatch(
      await body(),
      /Prototype devnets passed|Complete covers|Gap priority|stub rather than|Spec completeness/,
    );
    await link('Go').click();
    await ready('go');
    assert.equal(page.url(), origin + url);
    await aligned(id);
  }
  for (const e of EIPS.filter((e) => e.legacyId)) {
    await visit('/eips/' + e.legacyId + '/?impl=rattle');
    assert.equal(await link('Go').getAttribute('href'), '/eips/' + e.legacyId + '/');
    assert.match(await body(), new RegExp('EIP-' + e.number));
  }

  for (const [id, expected] of [
    ['2537', /Not applicable/i],
    ['8483', /138 blockchain/],
    ['8558', /9,320 Izar/],
    ['8025', /26,804 guest responses/],
    ['7495', /No published evidence yet/],
    ['7732', /Network schedule/],
  ]) {
    await visit('/eips/eip-' + id + '/?impl=rattle');
    assert.match(await body(), expected);
    assert.equal(await page.locator('main a[href*="/eth2030/"]').count(), 0);
  }

  for (const path of ['/terms/', '/privacy/']) {
    await visit(path + '?impl=rattle');
    assert.ok((await page.locator('.policy-links a').last().getAttribute('href')).endsWith('?impl=rattle'));
  }
  for (const path of ['/?impl=rattle', '/eips/?impl=unknown', '/roadmap/?impl=rattle&impl=rattle']) {
    await visit(path, 'go');
  }

  // At twice the scale a 1280 by 900 display offers a 640 by 450 CSS viewport.
  const zoom = await browser.newPage({ viewport: { width: 640, height: 450 }, deviceScaleFactor: 2 });
  await zoom.route('**/*', (route) =>
    new URL(route.request().url()).origin === origin ? route.continue() : route.abort(),
  );
  await zoom.goto(origin + '/rattle/');
  await ready('rattle', zoom);
  assert.equal(
    await zoom.evaluate(
      () =>
        document.documentElement.scrollWidth === innerWidth &&
        getComputedStyle(document.querySelector('.bar')).position !== 'sticky',
    ),
    true,
  );
  await zoom.close();

  for (const project of projects) {
    await visit(project.href);
    await aligned(project.id);
    assert.equal(await link('Go').getAttribute('href'), '/');
    assert.equal(await page.locator('#' + project.id + ' a[href^="https://"]').count(), 4);
    const { id, count } = projectSample(project.id);
    const sample = page.locator('#' + project.id + ' a[href="#' + id + '"]');
    assert.ok((await sample.innerText()).includes(count.toLocaleString('en-US')));
    await sample.click();
    await ready('rattle');
    await aligned(id);
    assert.equal(await page.locator('#' + id).isVisible(), true);
  }
  // Reusing the current hash should also reveal the report after it was closed.
  const lastSample = projectSample(projects.at(-1).id).id;
  await page.locator('details:has(> #' + lastSample + ') > summary').press('Enter');
  assert.equal(await page.locator('#' + lastSample).isVisible(), false);
  await page.locator('#projects a[href="#' + lastSample + '"]').press('Enter');
  await page.waitForSelector('#' + lastSample);
  for (const report of evidence) {
    await visit('/rattle/#' + report.id);
    await aligned(report.id);
    const record = page.locator('#' + report.id);
    assert.equal(await record.isVisible(), true);
    const content = await record.innerText();
    assert.ok(content.includes(report.result) && content.includes(report.limit), report.id);
    assert.equal(await record.locator('a[href="' + report.source + '"]').isVisible(), true);
  }
  await visit('/', 'go');
  await page.keyboard.press('Control+k');
  const input = page.locator('dialog input');
  for (const [query, id] of [
    ['validator', 'eth-cl-rattle'],
    ['CL', 'eth-cl-rattle'],
    ['leanVM', 'leanvm-rattle'],
    ['EVM', 'evm-rattle'],
    ...projects.map((p) => [p.repoName, p.id]),
  ]) {
    await input.fill(query);
    assert.equal(await page.locator('#sr-0').getAttribute('href'), '/rattle/#' + id);
    assert.match(await page.locator('#sr-0').innerText(), /Opens ETH2030 Rattle/);
  }
  await input.fill('CL');
  await page.keyboard.press('Enter');
  await ready('rattle');
  await aligned('eth-cl-rattle');
  await page.locator('.search-btn').click();
  await input.fill('EL');
  assert.equal(await page.locator('#sr-0').getAttribute('href'), '/rattle/#eth-rattle');
  await page.keyboard.press('Escape');
  await page.waitForFunction(() => document.activeElement.matches('.search-btn'));

  // A project list can occupy one to three lines. Compare siblings on the same grid row.
  await visit('/roadmap/?impl=rattle');
  for (const width of [320, 390, 600, 601, 768, 901, 1079, 1080, 1131, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    const errors = await page.locator('[data-highlights]').evaluateAll((groups) => {
      const issues = [];
      for (const group of groups) {
        const rows = new Map();
        for (const card of group.querySelectorAll('li > a')) {
          const top = card.getBoundingClientRect().top;
          const title = card.querySelector('strong');
          const arrow = card.querySelector('.link-arrow');
          const fields = [...card.children].filter((el) => el !== title && el !== arrow);
          const y = (el) => el.getBoundingClientRect().top;
          const line = [y(title), y(arrow), y(fields[0])];
          const previous = rows.get(top) ?? line;
          if (line.some((value, i) => Math.abs(value - previous[i]) > 1)) issues.push(card.pathname);
          if (fields.some((field) => !field.offsetWidth || Math.abs(y(field) - line[2]) > 1)) issues.push(card.pathname);
          if (card.scrollWidth > card.clientWidth) issues.push(card.pathname);
          rows.set(top, line);
        }
      }
      return issues;
    });
    assert.deepEqual(errors, [], 'Misaligned roadmap highlights at ' + width + 'px');
  }

  for (const [width, height] of [
    [1280, 1050],
    [1024, 800],
    [768, 900],
    [640, 450],
    [390, 844],
    [320, 690],
  ]) {
    await page.setViewportSize({ width, height });
    for (const theme of ['dark', 'light']) {
      await page.evaluate((theme) => localStorage.setItem('eth2030-theme', theme), theme);
      for (const [path, view, name] of [
        ['/', 'go', 'go'],
        ['/rattle/', 'rattle', 'rattle'],
        ['/roadmap/?impl=rattle#fork-i', 'rattle', 'izar'],
        ['/eips/eip-2537/?impl=rattle#rattle-evidence', 'rattle', '2537'],
        ['/eips/feature-wormholes/?impl=rattle#rattle-evidence', 'rattle', 'gap'],
        ['/eips/?impl=rattle#fork-hegota', 'rattle', 'tracker'],
        ['/pq-roadmap/?impl=rattle#proofs', 'rattle', 'proofs'],
      ]) {
        await visit(path, view);
        assert.equal(await page.locator('html').getAttribute('data-theme'), theme);
        if (name === 'rattle') {
          assert.equal(await page.locator('#evidence details[open]').count(), 0);
          const columns = await page.locator('#projects article').evaluateAll(
            (items) => new Set(items.map((item) => item.offsetLeft)).size,
          );
          assert.equal(columns, width > 960 ? 4 : 2);
        }
        if (path.includes('#')) await aligned(path.split('#')[1], name === 'tracker');
        if (width === 1280 || width === 390) await save(`${name}-${width}-${theme}`, name === 'rattle');
      }
    }
  }
  await page.locator('.menu-btn').click();
  await page.locator('#site-menu a[href="/rattle/#repositories"]').click();
  await ready('rattle');
  await aligned('repositories');
  await page.locator('.search-btn').click();
  await input.fill('beacon');
  await page.locator('#sr-0').click();
  await aligned('eth-cl-rattle');
  assert.deepEqual(errors, []);
  console.log('View, navigation, history, evidence, mobile and theme checks passed.');
} finally {
  await browser.close();
}
