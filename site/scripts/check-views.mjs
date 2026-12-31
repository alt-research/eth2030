// Run against the production export, served from site/out. Block third-party requests.
import assert from 'node:assert/strict';
import { mkdir } from 'node:fs/promises';
import { join } from 'node:path';
import { chromium } from 'playwright-core';
import { bloodProjects, bloodWarning, cppProjects, cppWarning, projects, viewLabel } from '../src/data/projects.ts';
import { currentView, home } from '../src/lib/implementation.ts';
import { bloodEvidence } from '../src/data/bloodEvidence.ts';
import { bloodCatalogue } from '../src/data/bloodCatalogue.ts';
import { evidence } from '../src/data/evidence.ts';
import { projectSample } from '../src/lib/evidence.ts';
import { rattleEips } from '../src/data/rattleCatalogue.ts';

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
    await tab.waitForURL((url) => currentView(url) === view);
    await tab.waitForSelector('.search-btn:enabled');
    assert.equal(currentView(new URL(tab.url())), view);
    await tab.evaluate(async () => {
      await document.fonts.ready;
      await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
    });
    assert.equal(await tab.locator('.implementation [aria-current]').innerText(), viewLabel[view]);
    assert.equal(await tab.locator('.mark').getAttribute('href'), home(view));
    assert.equal(await tab.locator('.menu-in a').first().getAttribute('href'), home(view));
    assert.doesNotMatch(await tab.title(), /Go and ETH2030 Rattle/);
    if (view !== 'go') {
      assert.equal(await tab.locator(`.menu-in a[href="${home(view)}#repositories"]`).count(), 1);
      assert.equal(await tab.locator(`footer a[href="${home(view)}#getting-started"]`).count(), 1);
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

  // The Rattle document is readable before the client scripts arrive.
  const cold = await context.newPage();
  let release;
  const barrier = new Promise((resolve) => {
    release = resolve;
  });
  await cold.route('**/_next/**/*.js*', async (route) => {
    await barrier;
    await route.continue();
  });
  await cold.goto(origin + '/rattle/eips/eip-3651/', { waitUntil: 'commit' });
  await cold.waitForSelector('#rattle-evidence', { timeout: 5000 });
  assert.equal(await cold.locator('main h1').isVisible(), true);
  assert.match(await cold.locator('main').innerText(), /72 state and 72 blockchain/);
  assert.doesNotMatch(await cold.locator('main').innerText(), /ETH2030 Go status|Spec completeness/);
  release();
  await ready('rattle', cold);
  assert.match(await cold.locator('main').innerText(), /72 state and 72 blockchain/);
  assert.equal(await cold.locator('#rattle-evidence').count(), 1);

  // GitHub Pages must serve a document at the old prefixed URL before any
  // redirect can run. Exercise both a former detail and a former alias.
  for (const path of ['/rattle/eips/eip-7495/', '/rattle/eips/feature-quick-slots/']) {
    const response = await context.request.get(origin + path, { maxRedirects: 0 });
    assert.equal(response.status(), 200, path);
    assert.match(await response.text(), /href="\/rattle\/eips\/">Browse the Rattle EIP tracker/);
  }

  // Old paths and query links redirect even if the application bundles never load.
  const legacy = await context.newPage();
  legacy.setDefaultTimeout(6000);
  await legacy.route('**/_next/**/*.js*', (route) => route.abort('connectionreset'));
  await legacy.goto(origin + '/');
  for (const [old, path] of [
    ['/rattle/eips/eip-7495/?q=8141&layer=EL#rattle-evidence', '/rattle/eips/?q=8141&layer=EL'],
    ['/rattle/eips/feature-quick-slots/', '/rattle/eips/'],
    ['/eips/?impl=rattle&q=8141&layer=EL&type=eip#fork-hegota', '/rattle/eips/?q=8141&layer=EL&type=eip#fork-hegota'],
    ['/eips/eip-7495/?impl=rattle#rattle-evidence', '/rattle/eips/'],
    ['/eips/eip-8141/?impl=rattle#rattle-evidence', '/rattle/eips/eip-8141/#rattle-evidence'],
    ['/roadmap/?impl=rattle', '/rattle/roadmap/'],
    ['/pq-roadmap/?impl=rattle', '/rattle/pq-roadmap/'],
    ['/terms/?impl=rattle', '/rattle/terms/'],
    ['/privacy/?impl=rattle', '/rattle/privacy/'],
    ['/eips/?impl=go', '/eips/'],
  ]) {
    await legacy.goto(origin + old, { waitUntil: 'commit' });
    await legacy.waitForURL(origin + path);
    assert.equal(await legacy.locator('main h1').isVisible(), true);
    await legacy.goBack();
    assert.equal(legacy.url(), origin + '/');
  }
  await legacy.close();

  // Follow the exported implementation and detail links with no scripts at all.
  const plain = await browser.newPage({ javaScriptEnabled: false });
  plain.setDefaultTimeout(6000);
  await plain.route('**/*', (route) =>
    new URL(route.request().url()).origin === origin ? route.continue() : route.abort(),
  );
  for (const [path, text] of [
    ['/roadmap/', /eth-cl-rattle/],
    ['/pq-roadmap/', /Rattle reports/],
    ['/terms/', /license of a Rattle project/],
    ['/privacy/', /Privacy Policy/i],
  ]) {
    await plain.goto(origin + '/rattle' + path);
    assert.equal(await plain.locator('main h1').isVisible(), true);
    const content = await plain.locator('main').innerText();
    assert.match(content, text);
    assert.doesNotMatch(content, /Prototype devnets passed|Go code snapshot|stub rather than/);
  }
  await plain.goto(origin + '/rattle/eips/eip-7495/', { waitUntil: 'commit' });
  await plain.waitForURL(origin + '/rattle/eips/');
  assert.equal(await plain.locator('main a[href^="/rattle/eips/"]:visible').count(), rattleEips.length);
  const detail = plain.locator('main a[href="/rattle/eips/eip-8141/"]');
  assert.match(await detail.innerText(), /eth-rattle/);
  assert.doesNotMatch(await plain.locator('main').innerText(), /ETH2030 Go|Spec completeness|Gap priority/);
  await detail.click();
  await plain.waitForURL(origin + '/rattle/eips/eip-8141/');
  assert.equal(await plain.locator('#rattle-evidence').isVisible(), true);
  await plain.locator('.implementation a[href="/eips/eip-8141/"]').click();
  await plain.waitForURL(origin + '/eips/eip-8141/');
  assert.match(await plain.locator('main').innerText(), /ETH2030 Go status/);
  await plain.goto(origin + '/rattle/#hegota-public');
  await plain.waitForSelector('#hegota-public', { state: 'visible', timeout: 5000 });
  assert.match(await plain.locator('#hegota-public').innerText(), /slot 74838/);
  await plain.goto(origin + '/rattle/eips/eip-8282/');
  await plain.locator('.implementation a[href="/blood/eips/eip-8282/"]').click();
  assert.equal(await plain.locator('#blood-evidence').isVisible(), true);
  await plain.locator('.implementation a[href="/cpp/eips/eip-8282/"]').click();
  assert.equal(await plain.locator('#cpp-evidence').isVisible(), true);
  await plain.goto(origin + '/eips/eip-7495/');
  await plain.getByRole('link', { name: 'Blood', exact: true }).click();
  assert.equal(await plain.locator('#no-equivalent').isVisible(), true);
  await plain.close();

  const filtered = '/eips/?q=8141&layer=EL&type=eip&status=partial&x=1&x=2#fork-hegota';
  await page.goto(origin + filtered.replace('?', '?impl=rattle&'), { waitUntil: 'commit' });
  await ready('rattle');
  assert.equal(page.url(), origin + '/rattle' + filtered);
  assert.equal(await page.locator('main input[type=search]').inputValue(), '8141');
  assert.equal(await page.locator('main a[href^="/rattle/eips/"]:visible').count(), 1);
  await aligned('fork-hegota', true);
  await visit(filtered, 'go');
  await link('Rattle').focus();
  await page.keyboard.press('Enter');
  await ready('rattle');
  assert.equal(page.url(), origin + '/rattle' + filtered);
  await aligned('fork-hegota', true);
  assert.doesNotMatch(await body(), /Go entries marked|No published evidence yet/);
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
  await page.locator('#fork-hegota a[href^="/rattle/eips/eip-8141/"]').click();
  await ready('rattle');
  assert.match(await body(), /1,794 state and 1,856 blockchain/);
  for (const selector of ['a[rel=prev]', 'a[rel=next]', 'nav[aria-label="Tracker entries"] a:first-child']) {
    const target = new URL(await page.locator(selector).getAttribute('href'), origin);
    assert.ok(target.pathname.startsWith('/rattle/eips/'));
    const params = target.searchParams;
    assert.deepEqual(Object.fromEntries(params), {
      q: '8141',
      type: 'eip',
      layer: 'EL',
      status: 'partial',
    });
  }
  await page.locator('nav[aria-label="Tracker entries"] a:first-child').click();
  await ready('rattle');
  await aligned('fork-hegota', true);
  await page.locator('main input[type=search]').fill('2537');
  assert.match(await link('Go').getAttribute('href'), /q=2537/);
  assert.equal(new URL(page.url()).searchParams.has('status'), false);
  assert.equal(new URL(page.url()).hash, '');

  for (const [path, id] of [
    ['roadmap', 'fork-i'],
    ['roadmap', 'fork-hegota'],
    ['pq-roadmap', 'proofs'],
    ['roadmap', 'hegota-group-e'],
    ['roadmap', 'remaining-work'],
    ['eips/eip-7928', 'qualification'],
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
  for (const e of rattleEips.filter((e) => e.legacyId)) {
    await visit('/rattle/eips/' + e.legacyId + '/');
    assert.equal(await link('Go').getAttribute('href'), '/eips/' + e.legacyId + '/');
    assert.match(await body(), new RegExp('EIP-' + e.number));
  }

  for (const [id, expected] of [
    ['2537', /Not applicable/i],
    ['8483', /138 blockchain/],
    ['8558', /9,320 Izar/],
    ['3651', /72 state and 72 blockchain/],
    ['7044', /Accept signed voluntary exits/],
    ['3155', /JSON trace/],
    ['7732', /Network schedule/],
  ]) {
    await visit('/rattle/eips/eip-' + id + '/');
    assert.match(await body(), expected);
    assert.equal(await page.locator('main a[href*="/eth2030/"]').count(), 0);
  }

  await visit('/eips/eip-7495/', 'go');
  assert.equal(await link('Rattle').getAttribute('href'), '/rattle/eips/');
  await link('Rattle').click();
  await ready('rattle');
  assert.equal(await page.locator('main a[href*="eip-7495"]').count(), 0);
  assert.equal(await page.locator('main a[href*="feature-"]').count(), 0);
  assert.equal(await page.locator('main select[aria-label="Entry type"]').count(), 0);
  await page.getByLabel('Project', {exact: true}).selectOption('eth-cl-rattle');
  assert.equal(await page.locator('main a[href^="/rattle/eips/"]:visible').count(), 39);
  await page.locator('main input[type=search]').fill('7044');
  await page.locator('main a[href^="/rattle/eips/eip-7044/"]').click();
  await ready('rattle');
  assert.equal(await link('Go').getAttribute('href'), '/eips/');
  assert.equal(new URL(page.url()).searchParams.get('project'), 'eth-cl-rattle');
  await page.locator('nav[aria-label="Tracker entries"] a:first-child').click();
  await ready('rattle');
  assert.equal(await page.getByLabel('Project', {exact: true}).inputValue(), 'eth-cl-rattle');
  await page.getByRole('button', { name: 'Reset', exact: true }).click();
  assert.equal(await page.locator('main a[href^="/rattle/eips/"]:visible').count(), rattleEips.length);
  await page.locator('.search-btn').click();
  const catalogueSearch = page.locator('dialog input');
  await catalogueSearch.fill('3651');
  assert.equal(await page.locator('#sr-0').getAttribute('href'), '/rattle/eips/eip-3651/');
  await catalogueSearch.fill('7495');
  assert.equal(await page.locator('dialog a[href*="eip-7495"]').count(), 0);
  await page.keyboard.press('Escape');

  for (const path of ['/terms/', '/privacy/']) {
    await visit('/rattle' + path);
    assert.ok((await page.locator('.policy-links a').last().getAttribute('href')).startsWith('/rattle/'));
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

  // The project cards, shared sections and evidence pages are round trips.
  await visit('/rattle/#eth-cl-rattle');
  await link('Blood').press('Enter');
  await ready('blood');
  assert.equal(page.url(), origin + '/blood/#eth-cl-blood');
  await aligned('eth-cl-blood');
  await page.reload();
  await ready('blood');
  await page.goBack();
  await ready('rattle');
  await page.goForward();
  await ready('blood');
  assert.equal(await link('Rattle').getAttribute('href'), '/rattle/#eth-cl-rattle');
  for (const project of bloodProjects) {
    await visit(project.href, 'blood');
    await aligned(project.id);
    await page.locator('#' + project.id + ' a[href^="#build-"]').click();
    await aligned('build-' + project.id);
    const build = page.locator('#build-' + project.id);
    const notice = page.locator('#getting-started > p:visible');
    assert.match(await notice.innerText(), /unaudited/);
    assert.ok((await notice.boundingBox()).y >= (await page.locator('.site-bar').boundingBox()).height);
    assert.equal(await build.locator('code').textContent(), project.commands.join('\n'));
  }
  for (const report of bloodEvidence) {
    const card = page.locator('#' + report.id);
    const content = await card.innerText();
    assert.ok(content.includes(report.project) && content.includes(report.result) && content.includes(report.limit), report.id);
    assert.equal(await card.locator('a[href="' + report.source + '"]').count(), 1);
  }

  for (const path of ['/roadmap/#fork-hegota', '/pq-roadmap/#signatures', '/eips/?q=8282#fork-glamsterdam']) {
    await visit(path, 'go');
    await link('Blood').click();
    await ready('blood');
    assert.equal(page.url(), origin + '/blood' + path);
    await aligned(path.split('#')[1], path.startsWith('/eips/'));
    assert.equal(await link('Go').getAttribute('href'), path);
  }
  assert.equal(await page.locator('main a[href^="/blood/eips/"]:visible').count(), 1);
  await page.locator('main a[href^="/blood/eips/"]:visible').click();
  await ready('blood');
  await page.locator('a[href="#blood-evidence"]').click();
  await link('Rattle').click();
  await ready('rattle');
  assert.equal(page.url(), origin + '/rattle/eips/eip-8282/?q=8282#rattle-evidence');
  await link('Blood').click();
  await ready('blood');
  await aligned('blood-evidence');
  assert.match(await body(), /No published evidence yet/);
  assert.doesNotMatch(await body(), /ETH2030 Go status|Spec completeness|evm-rattle/);
  await visit('/blood/eips/', 'blood');
  await page.getByLabel('Project', { exact: true }).selectOption('eth-cl-blood');
  await page.reload();
  await ready('blood');
  assert.equal(await page.locator('main a[href^="/blood/eips/"]:visible').count(),
    bloodCatalogue.entries.filter(e => e.projects.includes('eth-cl-blood')).length);

  await link('Rattle').click();
  await ready('rattle');
  assert.equal(await page.getByLabel('Project', { exact: true }).inputValue(), 'eth-cl-rattle');
  await link('Blood').click();
  await ready('blood');
  assert.equal(await page.getByLabel('Project', { exact: true }).inputValue(), 'eth-cl-blood');

  // The same proposal has execution evidence in Rattle and consensus evidence in Blood.
  const execution = '/rattle/eips/?q=7805&project=eth-rattle&layer=EL#fork-hegota';
  await visit(execution);
  await link('Blood').click();
  await ready('blood');
  assert.equal(page.url(), origin + '/blood/eips/?q=7805#fork-infra');
  await aligned('fork-infra', true);
  assert.equal(await page.locator('#fork-infra a[href^="/blood/eips/eip-7805/"]:visible').count(), 1);
  await page.goBack();
  await ready('rattle');
  assert.equal(page.url(), origin + execution);
  assert.equal(await page.locator('#fork-hegota a[href^="/rattle/eips/eip-7805/"]:visible').count(), 1);
  await visit('/blood/eips/?q=7805&layer=CL&project=eth-cl-blood', 'blood');
  await link('Rattle').click();
  await ready('rattle');
  assert.equal(page.url(), origin + '/rattle/eips/?q=7805');
  assert.equal(await page.locator('#fork-hegota a[href^="/rattle/eips/eip-7805/"]:visible').count(), 1);
  await visit('/rattle/eips/?q=8282&layer=cross&project=eth-rattle#fork-glamsterdam');
  await link('Blood').click();
  await ready('blood');
  assert.equal(page.url(), origin + '/blood/eips/?q=8282&layer=cross&project=eth-blood#fork-glamsterdam');
  assert.equal(await page.locator('#fork-glamsterdam a[href^="/blood/eips/eip-8282/"]:visible').count(), 1);

  for (const [path, view] of [
    ['/eips/eip-7495/?q=7495#overview', 'go'],
    ['/rattle/#leanvm-rattle', 'rattle'],
    ['/roadmap/#remaining-work', 'go'],
  ]) {
    await visit(path, view);
    await link('Blood').click();
    await ready('blood');
    assert.equal(await page.locator('#no-equivalent').isVisible(), true);
    await link(viewLabel[view]).click();
    await ready(view);
    assert.equal(page.url(), origin + path);
  }
  await page.keyboard.press('Control+k');
  for (const project of bloodProjects) {
    for (const term of [...project.aliases, project.id]) {
      await input.fill(term);
      assert.match(await page.locator('#search-results a[href="' + project.href + '"]').innerText(), /Opens ETH2030 Blood/);
    }
  }
  await input.fill('eth-cl-blood');
  await page.keyboard.press('Enter');
  await ready('blood');
  await aligned('eth-cl-blood');

  // The EIP index is local to the active view. Pages and projects must still
  // work during a failed index load, and reopening search retries once.
  const requests = [];
  await page.route('**/search/*.json', async route => {
    requests.push(new URL(route.request().url()).pathname);
    if (requests.length === 1) await route.abort();
    else await route.continue();
  });
  await visit('/blood/eips/?q=7805#fork-infra', 'blood');
  assert.deepEqual(requests, []);
  await page.locator('.search-btn').click();
  await page.waitForSelector('dialog [role=status]');
  await input.fill('eth-blood');
  assert.equal(await page.locator('#sr-0').getAttribute('href'), '/blood/#eth-blood');
  await page.keyboard.press('Escape');
  await page.locator('.search-btn').click();
  await input.fill('4881');
  assert.equal(await page.locator('#sr-0').getAttribute('href'), '/blood/eips/eip-4881/');
  await page.keyboard.press('Escape');
  await page.locator('.search-btn').click();
  await input.fill('8282');
  assert.match(await page.locator('#sr-0').innerText(), /eth-blood and eth-cl-blood/);
  assert.deepEqual(requests, ['/search/blood.json', '/search/blood.json']);
  await page.keyboard.press('Escape');
  await page.unroute('**/search/*.json');
  for (const [view, group] of [['go', 'longer'], ['rattle', 'hegota'], ['blood', 'infra'], ['cpp', 'infra']]) {
    await link(viewLabel[view]).click();
    await ready(view);
    assert.equal(page.url(), origin + home(view) + 'eips/?q=7805#fork-' + group);
    await aligned('fork-' + group, true);
  }

  await visit('/blood/#eth-cl-blood', 'blood');
  await link('C++').press('Enter');
  await ready('cpp');
  await aligned('eth-cl-cpp');
  await page.reload();
  await ready('cpp');
  await aligned('eth-cl-cpp');
  await page.goBack();
  await ready('blood');
  await aligned('eth-cl-blood');
  await page.keyboard.press('Control+k');
  for (const term of ['cpp', 'C++', 'eth-c++']) {
    await input.fill(term);
    assert.match(await page.locator('#search-results a[href="/cpp/#eth-cpp"]').innerText(), /Opens ETH2030 C\+\+/);
  }
  await input.fill('eth-cpp');
  await page.keyboard.press('Enter');
  await ready('cpp');
  await aligned('eth-cpp');
  await page.locator('.search-btn').click();
  await input.fill('8530');
  await page.locator('#sr-0[href="/cpp/eips/eip-8530/"]').click();
  await ready('cpp');
  await link('Go').click();
  await ready('go');
  await aligned('no-equivalent');
  await link('C++').click();
  await ready('cpp');
  assert.equal(page.url(), origin + '/cpp/eips/eip-8530/');
  await visit('/blood/eips/?q=8141&project=eth-cl-blood&layer=CL#fork-hegota', 'blood');
  await link('C++').click();
  await ready('cpp');
  assert.equal(page.url(), origin + '/cpp/eips/?q=8141#fork-hegota');
  await page.locator('#fork-hegota a[href="/cpp/eips/eip-8141/?q=8141"]:visible').click();
  assert.match(await page.locator('main aside').innerText(), /8,456/);

  // Both keys remain visible with motion disabled. The pause control also
  // stops the signal and both key highlights when motion is enabled.
  await visit('/cpp/', 'cpp');
  const figure = page.locator('[data-view="cpp"] svg[viewBox="0 0 576 380"]');
  const pause = page.getByLabel('Pause illustration');
  const motion = () => figure.evaluate(svg => svg.getAnimations({ subtree: true }).map(animation => ({
    href: animation.effect.target.getAttribute('href'),
    delay: animation.effect.getTiming().delay,
    state: animation.playState,
  })));
  assert.equal(await figure.locator('use[href="#cpp-plus"]:visible').count(), 2);
  assert.equal(await pause.isVisible(), false);
  assert.deepEqual(await motion(), []);
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  await pause.waitFor({ state: 'visible' });
  const running = await motion();
  assert.ok(running.some(a => a.href === '#cpp-bus'));
  const keys = running.filter(a => a.href === '#cpp-key');
  assert.equal(keys.length, 2);
  assert.ok(keys[0].delay < keys[1].delay);
  await pause.check();
  assert.deepEqual((await motion()).map(a => a.state), running.map(() => 'paused'));
  await pause.uncheck();
  assert.deepEqual((await motion()).map(a => a.state), running.map(() => 'running'));
  await page.emulateMedia({ reducedMotion: 'reduce' });

  // Keep the two columns aligned around tablet breakpoints and when the
  // requirements or client limitations wrap across a different number of lines.
  for (const width of [761, 810, 900, 961, 1024, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    for (const view of ['blood', 'cpp']) {
      await visit(home(view) + '#build-eth-cl-' + view, view);
      for (const selector of ['#projects p', '#projects dl > div:last-child', '#projects nav', '.terminal code']) {
        const [a, b] = await page.locator(selector).evaluateAll(nodes => nodes.map(n => n.getBoundingClientRect().y));
        assert.ok(Math.abs(a - b) <= 1, selector + ' misaligned at ' + width);
      }
      await visit(home(view) + 'roadmap/', view);
      assert.ok(await page.locator('#upgrades-heading').evaluate(el =>
        el.offsetHeight <= parseFloat(getComputedStyle(el).lineHeight) + 1), 'Wrapped heading at ' + width);
    }
  }

  // A project list can occupy one to three lines. Compare siblings on the same grid row.
  await visit('/rattle/roadmap/');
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
        ['/blood/', 'blood', 'blood'],
        ['/blood/#eth-cl-blood', 'blood', 'blood-consensus'],
        ['/blood/#build-eth-cl-blood', 'blood', 'blood-build'],
        ['/blood/roadmap/#fork-i', 'blood', 'blood-izar'],
        ['/blood/eips/#fork-hegota', 'blood', 'blood-tracker'],
        ['/blood/eips/eip-8282/#blood-evidence', 'blood', 'blood-evidence'],
        ['/blood/pq-roadmap/#signatures', 'blood', 'blood-signatures'],
        ['/cpp/', 'cpp', 'cpp'],
        ['/cpp/#hegota-pair', 'cpp', 'cpp-pair'],
        ['/cpp/#build-eth-cl-cpp', 'cpp', 'cpp-build'],
        ['/cpp/roadmap/#fork-i', 'cpp', 'cpp-izar'],
        ['/cpp/eips/#fork-hegota', 'cpp', 'cpp-tracker'],
        ['/cpp/eips/eip-8483/#cpp-evidence', 'cpp', 'cpp-evidence'],
        ['/cpp/pq-roadmap/#signatures', 'cpp', 'cpp-signatures'],
        ['/rattle/', 'rattle', 'rattle'],
        ['/rattle/roadmap/#fork-i', 'rattle', 'izar'],
        ['/rattle/eips/eip-2537/#rattle-evidence', 'rattle', '2537'],
        ['/rattle/eips/eip-7044/#rattle-evidence', 'rattle', 'exit'],
        ['/rattle/eips/#fork-hegota', 'rattle', 'tracker'],
        ['/rattle/pq-roadmap/#proofs', 'rattle', 'proofs'],
      ]) {
        await visit(path, view);
        assert.equal(await page.locator('html').getAttribute('data-theme'), theme);
        if (name === 'blood' || name === 'cpp') {
          const cards = await page.locator('#projects article').evaluateAll(items => items.map(item => item.offsetTop));
          assert.equal(cards.length, 2);
          assert.equal(cards[0] === cards[1], width > 760);
        }
        if (name === 'blood-build' || name === 'cpp-build') {
          const clients = view === 'blood' ? bloodProjects : cppProjects;
          const build = page.locator('#build-eth-cl-' + view);
          const warning = width > 760 ? page.locator('#getting-started > p') : build.getByText(view === 'blood' ? bloodWarning : cppWarning, { exact: true });
          assert.equal(await warning.isVisible(), true);
          assert.match(await warning.innerText(), /production validators/);
          assert.equal(await build.locator('code').innerText(), clients.find(p => p.layer === 'CL').commands.join('\n'));
        }
        if (name === 'rattle') {
          assert.equal(await page.locator('#evidence details[open]').count(), 0);
          const columns = await page.locator('#projects article').evaluateAll(
            (items) => new Set(items.map((item) => item.offsetLeft)).size,
          );
          assert.equal(columns, width > 960 ? 4 : 2);
        }
        if (path.includes('#')) await aligned(path.split('#')[1], name.endsWith('tracker'));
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
  await link('Blood').click();
  await ready('blood');
  await aligned('eth-cl-blood');
  await page.locator('.menu-btn').click();
  await page.locator('#site-menu a[href="/blood/#repositories"]').click();
  await ready('blood');
  await aligned('repositories');
  assert.deepEqual(errors, []);
  console.log('View, navigation, history, evidence, mobile and theme checks passed.');
} finally {
  await browser.close();
}
