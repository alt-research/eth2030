import { createHash } from 'node:crypto';
import { readFileSync, existsSync, readdirSync } from 'node:fs';
import { strict as assert } from 'node:assert';
import { trackers } from '../src/lib/trackers.ts';
import { bloodCatalogue } from '../src/data/bloodCatalogue.ts';
import { cppCatalogue } from '../src/data/cppCatalogue.ts';
import { cppEvidence } from '../src/data/cppEvidence.ts';
import { bloodEvidence } from '../src/data/bloodEvidence.ts';
import { currentView, home as overview } from '../src/lib/implementation.ts';
import { cppProjects, cppWarning, bloodProjects, bloodWarning, viewLabel, views, source, projects, introductions } from '../src/data/projects.ts';
import { evidence } from '../src/data/evidence.ts';
import { rattleEips, rattleEntry } from '../src/data/rattleCatalogue.ts';
import { retiredIds, trackerRedirect } from '../src/app/rattle/eips/[id]/legacy.ts';
import { reportsFor } from '../src/lib/evidence.ts';
import { mechanismFor } from '../src/lib/mechanisms.ts';
import { fileRole, sourceReference } from '../src/lib/entryFiles.ts';
import { GITHUB_URL, SITE_HOST, SITE_URL } from '../src/lib/constants.ts';
import { directions as pqDirections, evidencePath, revision as pqRevision } from '../src/app/pq-roadmap/evidence.ts';

const home = readFileSync(new URL('../out/index.html', import.meta.url), 'utf8');
const pq = readFileSync(new URL('../out/pq-roadmap/index.html', import.meta.url), 'utf8');
const tracker = readFileSync(new URL('../out/eips/index.html', import.meta.url), 'utf8');
const roadmap = readFileSync(new URL('../out/roadmap/index.html', import.meta.url), 'utf8');
// GitHub Pages serves 404.html at the original URL, so recovery links must be root-relative.
const missingPage = readFileSync(new URL('../out/404.html', import.meta.url), 'utf8');
const missingMain = missingPage.match(/<main\b[^>]*>(.*?)<\/main>/s)?.[1];
assert.ok(missingMain, 'Missing 404 page content');
assert.match(missingMain, /<h1\b[^>]*>.*?404.*?Page not found<\/h1>/s);
assert.match(missingMain, /href="\/"/);
assert.match(missingMain, /href="\/eips\/"/);

// Published measurements are checked against retained source-specific inputs.
const recordPath = 'docs/reviews/glamsterdam-postmerge-20261121/RESULTS.json';
const readRecord = path => JSON.parse(readFileSync(new URL(`../../${path}`, import.meta.url), 'utf8'));
const record = readRecord(recordPath);
const tasks = readRecord('docs/reviews/glamsterdam-final-campaign/TASK_RECONCILIATION.json');
const recovery = readRecord('docs/reviews/glamsterdam-postmerge-20261121/RECOVERY.json');
const reproduced = readRecord('docs/reviews/glamsterdam-postmerge-20261121/PUBLIC_REPRODUCTION.json');
const merged = readRecord('docs/audits/merged-glamsterdam-20261122/MERGED_EVIDENCE.json');
const current = readRecord('docs/reviews/remaining-20261123/CURRENT_STATE.json');
const accounting = readRecord('docs/reviews/development-scope-20261124/CURRENT_STATE.json');
const remaining = readRecord('site/src/data/remaining-work.json');
const officialScope = readRecord('site/src/data/official-glamsterdam.json');
const { EIPS, forkByName, entriesByFork } = await import('../src/data/eips.ts');

const crawlerRules = readFileSync(new URL('../out/robots.txt', import.meta.url), 'utf8');
assert.match(crawlerRules, /^User-Agent: \*\r?\nAllow: \/$/im);
assert.ok(crawlerRules.includes(`Sitemap: ${SITE_URL}sitemap.xml`));

const sitemap = readFileSync(new URL('../out/sitemap.xml', import.meta.url), 'utf8');
const indexedUrls = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map(([, url]) => url);
const indexablePaths = [
  '/', '/roadmap/', '/eips/', '/pq-roadmap/', '/terms/', '/privacy/',
].flatMap(path => views.map(view => overview(view) + path.slice(1)));
indexablePaths.push(...EIPS.map(({id}) => `/eips/${id}/`), ...rattleEips.map(({id}) => `/rattle/eips/${id}/`));
for (const view of ['blood', 'cpp']) {
  indexablePaths.push(...trackers[view].map(e => overview(view) + 'eips/' + e.id + '/'));
}
assert.deepEqual(indexedUrls.toSorted(), indexablePaths.map(path => new URL(path, SITE_URL).href).toSorted());
for (const path of indexablePaths) {
  const html = readFileSync(new URL(`../out${path}index.html`, import.meta.url), 'utf8');
  const name = viewLabel[currentView(new URL(path, SITE_URL))];
  const selector = html.match(/<nav class="implementation".*?<\/nav>/s)?.[0];
  assert.equal(selector?.match(/aria-current="true"/g)?.length, 1, path);
  for (const view of views) assert.ok(selector.includes('>' + viewLabel[view] + '</a>'), path);
  assert.ok(html.includes(`aria-current="true" href="${path}">${name}`), `Implementation link on ${path}`);
  assert.ok(html.match(/<title>(.*?)<\/title>/s)?.[1].includes('ETH2030 ' + name), `Title on ${path}`);
  const canonicalLinks = [...html.matchAll(/<link rel="canonical" href="([^"]+)"/g)];
  assert.deepEqual(canonicalLinks.map(([, url]) => url), [new URL(path, SITE_URL).href], `Canonical URL for ${path}`);
}

const agentIndex = readFileSync(new URL('../out/llms.txt', import.meta.url), 'utf8');
assert.match(agentIndex, /^# ETH2030\n/);
assert.match(home, /<link rel="describedby" href="\/llms\.txt"/);
const agentLinks = [...agentIndex.matchAll(/\]\((https:\/\/[^)]+)\)/g)].map(([, url]) => url);
for (const path of ['/', '/roadmap/', '/eips/', '/pq-roadmap/'].flatMap(path => views.map(view => overview(view) + path.slice(1)))) {
  assert.ok(agentLinks.includes(new URL(path, SITE_URL).href), `Missing ${path} in llms.txt`);
}
assert.ok(agentLinks.includes(GITHUB_URL));

const encodedSchema = home.match(/<script type="application\/ld\+json">([^<]+)<\/script>/)?.[1];
assert.ok(encodedSchema, 'Missing project structured data');
const { '@context': schemaContext, '@graph': graph } = JSON.parse(encodedSchema);
assert.equal(schemaContext, 'https://schema.org');
const website = graph.find(item => item['@type'] === 'WebSite');
const project = graph.find(item => item['@type'] === 'SoftwareSourceCode');
assert.equal(website.url, SITE_URL);
assert.equal(website.about['@id'], project['@id']);
assert.equal(project.codeRepository, GITHUB_URL);
console.log('Crawler discovery, canonical page URLs, agent index and project structured data verified.');

const rattle = readFileSync(new URL('../out/rattle/index.html', import.meta.url), 'utf8');
const cpp = readFileSync(new URL('../out/cpp/index.html', import.meta.url), 'utf8');
const blood = readFileSync(new URL('../out/blood/index.html', import.meta.url), 'utf8');
const directory = rattle.match(/<main\b[^>]*>(.*?)<\/main>/s)?.[1];
assert.ok(directory);
for (const [view, html, name] of [['go', home, 'Go'], ['rattle', rattle, 'Rattle'], ['blood', blood, 'Blood'], ['cpp', cpp, 'C++']]) {
  const full = 'ETH2030 ' + name;
  const figure = html.match(/<svg [^>]*viewBox="0 0 576 380"[^>]*>(.*?)<\/svg>/s)?.[1];
  assert.ok(figure, view);
  assert.equal(figure.includes('id="cpp-board"'), view === 'cpp', view);
  assert.equal(figure.match(/href="#cpp-plus"/g)?.length ?? 0, view === 'cpp' ? 2 : 0, view);
  assert.equal(figure.match(/href="#chip"/g)?.length ?? 0, { go: 3, rattle: 0, blood: 2, cpp: 0 }[view], view);
  assert.ok(html.includes('>' + full + '</h1>') && html.includes(introductions[view]));
  if (view === 'blood' || view === 'cpp') assert.ok(html.includes(view === 'cpp' ? cppWarning : bloodWarning));
  else assert.match(html, /not production-ready/);
  assert.ok(html.includes('aria-current="true" href="' + overview(view) + '">' + name));
  for (const attr of ['property="og:', 'name="twitter:']) {
    assert.ok(html.includes(attr + 'title" content="' + full));
    assert.ok(html.includes(attr + 'image" content="' + SITE_URL + 'og-' + view + '.png"'));
  }
  const bytes = readFileSync(new URL(`../out/og-${view}.png`, import.meta.url));
  assert.equal(bytes.readUInt32BE(16), 1200);
  assert.equal(bytes.readUInt32BE(20), 630);
}
assert.match(home, /Explore the roadmap/);
assert.match(home, /href="\/#getting-started"/);
assert.match(directory, /Explore the four projects/);
assert.match(directory, /See what’s proved/);
assert.doesNotMatch(directory, /github\.com\/alt-research\/eth2030\b|15 proposed blocks/);
const schema = JSON.parse(directory.match(/<script type="application\/ld\+json">([^<]+)<\/script>/)[1]);
assert.equal(schema.isPartOf['@id'], website['@id']);
assert.deepEqual(schema.hasPart.map(p => p.codeRepository), projects.map(p => p.repo));
for (const p of projects) {
  const section = directory.split(`id="${p.id}"`)[1].split('</article>')[0];
  for (const link of [p.repo, p.build, p.proof, p.tests]) assert.ok(section.includes(`href="${link}"`), link);
  for (const link of [p.license, p.issues]) assert.ok(directory.includes(`href="${link}"`), link);
}
for (const report of evidence) {
  assert.ok(directory.includes(`id="${report.id}"`));
  assert.ok(directory.includes(`href="${report.source}"`));
}
for (const [view, html, clients, warning, catalogue, reports] of [
  ['blood', blood, bloodProjects, bloodWarning, bloodCatalogue, bloodEvidence],
  ['cpp', cpp, cppProjects, cppWarning, cppCatalogue, cppEvidence],
]) {
  const clientMain = html.match(/<main\b[^>]*>(.*?)<\/main>/s)[1];
  const clientSchema = JSON.parse(clientMain.match(/<script type="application\/ld\+json">([^<]+)<\/script>/)[1]);
  assert.deepEqual(clientSchema.hasPart.map(p => p.codeRepository), clients.map(p => p.repo));
  assert.deepEqual(clientSchema.hasPart.map(p => p.license), clients.map(p => p.license));
  assert.ok(clientSchema.hasPart.every(p => p.programmingLanguage === viewLabel[view]));
  assert.ok(clientMain.split('id="getting-started"')[1].includes(warning));
  for (const p of clients) {
    assert.ok(clientMain.includes(`id="${p.id}"`));
    for (const url of [p.repo, p.build, p.capabilities, p.limitations, p.docs, p.tests, p.license, p.issues].filter(Boolean))
      assert.ok(clientMain.includes(`href="${url}"`), url);
  }
  for (const r of reports) {
    const report = clientMain.split(`id="${r.id}"`)[1].split('</article>')[0];
    if (r.partner) assert.ok(report.includes(r.partner), r.id);
    for (const [, url] of r.more ?? []) assert.ok(report.includes(url), url);
    assert.ok(report.includes(r.source) && report.includes(r.result) && report.includes(r.limit), r.id);
  }
  for (const [index, entry] of catalogue.entries.entries()) {
    for (const id of [entry.id, entry.legacyId].filter(Boolean)) {
      const detail = readFileSync(new URL(`../out/${view}/eips/${id}/index.html`, import.meta.url), 'utf8');
      assert.ok(detail.includes(`rel="canonical" href="${SITE_URL}${view}/eips/${entry.id}/"`), id);
      const main = detail.match(/<main\b[^>]*>(.*?)<\/main>/s)[1].replaceAll('<!-- -->', '');
      assert.ok(main.includes(`id="${view}-evidence"`) && main.includes(entry.specUrl), id);
      for (const ref of entry.records) {
        for (const [, url] of ref.references ?? []) assert.ok(main.includes(url), url);
        for (const path of [ref.path, ref.supporting].filter(Boolean)) assert.ok(main.includes(source(ref.project, path)), path);
      }
      const missing = entry.projects.some(project => !entry.samples.some(s => s.run.project === project));
      assert.equal(main.includes('No published evidence yet'), missing, id);
      for (const { run, count, suite, runner } of entry.samples) {
        assert.ok(main.includes(run.project + ' ' + run.version + (run.date ? ' on ' + run.date : '')), id);
        assert.ok(main.includes(count.toLocaleString('en-US') + ' ' + suite + ' cases passed.'), id);
        assert.ok(main.includes(run.source) && main.includes(source(run.project, runner, run.revision)), id);
      }
      for (const [rel, neighbor] of [['prev', catalogue.entries[index - 1]], ['next', catalogue.entries[index + 1]]]) {
        const link = main.match(new RegExp(`<a [^>]*rel="${rel}"[^>]*>`))?.[0];
        assert.equal(link?.match(/href="([^"]+)"/)?.[1], neighbor && `/${view}/eips/${neighbor.id}/`, id);
      }
    }
  }
}
// Validate static links across the whole export, including legacy detail pages.
const output = new URL('../out/', import.meta.url);
const anchors = new Map();
const internalLinks = [];
for (const file of readdirSync(output, { recursive: true })) {
  if (!file.endsWith('index.html')) continue;
  const path = '/' + file.slice(0, -'index.html'.length);
  const markup = readFileSync(new URL(file, output), 'utf8').replace(/<script\b[^>]*>.*?<\/script>/gs, '');
  const ids = [...markup.matchAll(/\sid="([^"]+)"/g)].map(m => m[1]);
  assert.equal(ids.length, new Set(ids).size, 'Duplicate IDs on ' + path);
  anchors.set(path, new Set(ids));
  const view = currentView(new URL(path, SITE_URL));
  if (view === 'blood' || view === 'cpp') {
    const main = markup.match(/<main\b[^>]*>(.*?)<\/main>/s)[1];
    assert.doesNotMatch(main, /ETH2030 Go status|Spec completeness|Rattle evidence|evm-rattle|leanVM-rattle|Go code snapshot|id="rattle-evidence"/, path);
    if (view === 'cpp') assert.doesNotMatch(main, /eth-(?:cl-)?blood|eth-cpp\/blob\/main\/LICENSE|Blood evidence/, path);
    if (path === overview(view) + 'eips/') {
      const rows = [...main.matchAll(/href="(\/(?:blood|cpp)\/eips\/[^/"]+\/)"/g)].map(m => m[1]);
      assert.deepEqual(rows, trackers[view].map(e => path + e.id + '/'));
    }
  }
  if (path === '/eips/' || path === '/rattle/eips/') {
    const main = markup.match(/<main\b[^>]*>(.*?)<\/main>/s)[1];
    const rows = [...main.matchAll(/href="((?:\/rattle)?\/eips\/[^/"]+\/)"/g)].map(m => m[1]);
    if (path === '/rattle/eips/') {
      assert.deepEqual(rows, rattleEips.map(e => path + e.id + '/'));
      assert.ok(!/No published evidence yet|Go entries marked|roadmap features/.test(main), path);
    } else assert.deepEqual(rows.toSorted(), EIPS.map(e => path + e.id + '/').toSorted());
  }
  for (const [, href] of markup.matchAll(/<a\b[^>]*\shref="([/#][^"]*)"/g)) {
    assert.doesNotMatch(href, /(?:\?|&(?:amp;)?)impl=/, `Old implementation link on ${path}`);
    internalLinks.push([path, href]);
  }
}
for (const [path, href] of internalLinks) {
  const url = new URL(href, new URL(path, SITE_URL));
  const targets = anchors.get(url.pathname);
  assert.ok(targets && (!url.hash || targets.has(url.hash.slice(1))), `Broken internal link ${href} on ${path}`);
}
console.log('All four overviews, social cards, directory links, evidence and anchors verified.');

const bounded = readRecord('docs/reviews/diagnostic-threshold-20261123/COMPLETED_RUN.json');
const stopped = readRecord('docs/reviews/diagnostic-threshold-20261123/STOPPED_EXECUTION_BINDING.json');
assert.deepEqual(current.bounded_run, bounded, 'Current snapshot changed retained duration/BLS evidence');
assert.deepEqual(current.stopped_binding, stopped, 'Current snapshot changed stopped endpoint evidence');
assert.equal(current.selected_scope.task_ids_complete, tasks.tasks.length);
assert.equal(current.selected_scope.whole_public_fork_readiness, false);
assert.equal(current.original_fault_resolved, false);
assert.equal(current.actual48h_passed, false);
assert.equal(bounded.actual48h_passed, false);
assert.equal(bounded.original_fault_resolved, false);
const progress = html => html.match(/<aside aria-label="Verified development progress"[^>]*>(.*?)<\/aside>/s)?.[1];
assert.ok(progress(home), 'Missing homepage development progress');
assert.equal(progress(home), progress(roadmap), 'Homepage/detail development snapshots diverged');
assert.equal(tasks.tasks.length, 33);
assert.equal(tasks.remaining_engineering_campaign.length, 0);
assert.ok(tasks.tasks.every(task => task.engineering_status === 'complete for frozen development target'));
assert.equal(record.qualified_source, merged.qualified_composition);
assert.equal(merged.package_and_code_ci_tree_equal, true);
assert.equal(Object.keys(merged.merged_prs).length, 3);
assert.equal(merged.upstream_lodestar.merged, false);
assert.equal(recovery.passed, true);
assert.equal(Object.keys(recovery.roles).length, 4);
assert.ok(Object.values(recovery.roles).every(role => role.accepted_elapsed_from_container_start_seconds < 300));
const steady = record.operating['steady-reviewed-02'];
const pressure = record.operating['pressure-reviewed-02'];
for (const [phase, slots] of [[steady, 400], [pressure, 60]]) {
  assert.equal(phase.latency.latency_passed, true);
  assert.equal(phase.finality.passed, true);
  assert.equal(phase.offline.passed, true);
  assert.equal(phase.finality.beacon_window.slots, slots);
  assert.equal(phase.finality.beacon_window.missing_fraction, 0);
}
assert.equal(record.blob.cell_proofs, 544);
assert.equal(record.blob.finality.passed, true);
assert.equal(record.blob.finality_offline.passed, true);
assert.equal(reproduced.passed, true);
assert.equal(reproduced.complete_manifest_files_verified, 245);
assert.equal(reproduced.checks.length, 11);
assert.ok(reproduced.checks.every(check => check.passed));
for (const milestone of [`${tasks.tasks.length}/33 task IDs`, '4 roles under 300s', `${steady.finality.beacon_window.slots}/400 + ${pressure.finality.beacon_window.slots}/60 slots`, `${record.blob.cell_proofs} KZG cell proofs`]) {
  assert.ok(progress(home).includes(milestone), `Missing qualified milestone: ${milestone}`);
}
assert.match(progress(home), /Adopted Glamsterdam node development complete/);
assert.ok(progress(home).includes(accounting.review_date));
const duration = Math.floor(bounded.runtime_seconds);
const durationLabel = `${Math.floor(duration / 3600)}h${Math.floor(duration % 3600 / 60)}m${String(duration % 60).padStart(2, '0')}s`;
for (const fact of [durationLabel, `${bounded.post_5_5h_samples} healthy samples`, `${bounded.post_5_5h_full_stack_captures} full stacks`, `${bounded.bls_windows_freshly_replayed} BLS windows`, `${bounded.bls_observed_through - bounded.bls_observed_first + 1} observed slots`, `${bounded.bls_missing_slots.length} early missing slots`, `slot ${stopped.stopped_cl_slot}`, `${stopped.extra_stopped_slots} slots beyond the last health sample`, `${bounded.sdk_live_independent_proofs} live + 2 stopped account proofs`]) {
  assert.ok(progress(home).includes(fact), `Missing current retained fact: ${fact}`);
}
assert.equal(current.integrated_ci.gate, 'closed');
assert.equal(current.integrated_ci.conclusion, 'success');
assert.ok(current.integrated_ci.jobs.length >= 26);
assert.ok(current.integrated_ci.jobs.every(job => job.conclusion === 'success'));
assert.equal(current.local_testnet.conclusion, 'success');
const localSkipped = current.local_testnet.jobs.filter(job => job.conclusion === 'skipped');
assert.equal(localSkipped.length, 1);
assert.ok(localSkipped.every(job => job.name.startsWith('checkpoint-sync-test-')));
assert.ok(current.local_testnet.jobs.filter(job => job.conclusion !== 'skipped').every(job => job.conclusion === 'success'));
const campaign = readRecord('docs/reviews/remaining-20261123/CURRENT_TUPLE.json');
assert.equal(campaign.operating_passed, true);
assert.equal(campaign.bls_passed, true);
assert.equal(campaign.actual_stopped_binding_passed, true);
assert.equal(campaign.actual48h_passed, false);
assert.equal(campaign.original_fault_resolved, false);
assert.equal(campaign.startup_through_stopped_bls.passed, true);
assert.equal(campaign.startup_through_stopped_bls.ws_checkpoint_root_agreed, true);
assert.equal(campaign.startup_through_stopped_bls.window.slots, 1012);
assert.equal(campaign.bls.signature_participants, 512);
assert.equal(campaign.live_account_proofs, 14);
assert.equal(campaign.stopped.account_proofs, 2);
assert.ok(campaign.ready_observed_seconds >= 1800);
assert.ok(Math.abs(campaign.ready_observed_seconds - (Date.parse(campaign.last_observed_at) - Date.parse(campaign.first_observed_at)) / 1000) < 0.002);
assert.equal(campaign.stopped.stopped_cl_slot - campaign.observed_through_slot, campaign.stopped.extra_stopped_slots);
assert.ok(progress(home).includes(`${campaign.observed_slots} observed slots`));
assert.ok(progress(home).includes(`slot ${campaign.stopped.stopped_cl_slot}`));
assert.ok(progress(home).includes('5547 passed, 9 skipped'));
const upstream = readRecord('docs/reviews/remaining-20261123/UPSTREAM_HOSTED_GATES.json');
assert.ok(upstream.prs.every(pr => pr.merged === false && pr.runs.some(run => run.conclusion === 'action_required')));
const scale = readRecord('docs/reviews/remaining-20261123/CAPACITY_RESULTS.json');
assert.equal(scale.results.length, 8);
assert.ok(scale.results.every(result => result.passed && result.budget_passed));
const repaired = readRecord('docs/reviews/remaining-20261123/POST_REPAIR_RECOVERY.json');
assert.equal(repaired.operating_passed, true);
assert.equal(repaired.bls_passed, true);
assert.equal(repaired.actual_stopped_binding_passed, true);
assert.equal(repaired.actual48h_passed, false);
assert.equal(repaired.original_fault_resolved, false);
assert.ok(repaired.ready_observed_seconds >= 300);
assert.ok(repaired.native_rpc_startup_seconds <= 300);
assert.ok(repaired.catchup_seconds <= 900);
assert.equal(repaired.full_snapshot_values_verified, 2707772);
assert.equal(repaired.metrics_gauge_passed, true);
assert.ok(repaired.metrics_observations > 0);
assert.equal(repaired.initial_300s_catchup_passed, false);
assert.equal(repaired.runtime_source, current.cumulative_runtime_source);
assert.ok(progress(home).includes('/pull/146'));
const elReviews = readRecord('docs/reviews/remaining-20261123/FINAL_EL_PR_STATUS.json');
assert.equal(elReviews.all_current_code_heads_ci_passed, true);
assert.equal(elReviews.prs.length, 5);
assert.ok(elReviews.prs.every(pr => pr.base === 'master' && pr.draft === false && pr.ci_conclusion === 'success'));
const mergeAudit = readRecord('docs/reviews/remaining-20261123/FINAL_LAYOUT_PR_MERGE_AUDIT.json');
assert.equal(mergeAudit.all_clean, true);
assert.equal(mergeAudit.subset_extensions_checked, 80);
assert.equal(mergeAudit.current_package_equal_to_measured_runtime, true);
for (const pr of elReviews.prs) assert.equal(mergeAudit.heads[pr.number], pr.head);
assert.equal(mergeAudit.pkg_tree, repaired.runtime_pkg_tree);
const failedJobs = current.prior_integrated_ci.jobs.filter(job => job.conclusion === 'failure');
for (const name of ['check-code', 'http-api-tests', 'beacon-chain-tests', 'basic-simulator-ubuntu']) {
  assert.ok(failedJobs.some(job => job.name === name), `Missing actual failing job ${name}`);
}
assert.deepEqual(accounting.original_tasks, { complete: 33, total: tasks.tasks.length });
assert.deepEqual(accounting.implementation_followups, { complete: 5, total: 5, prs: [142, 143, 144, 145, 146] });
assert.equal(accounting.merged_prs.length, 6);
assert.ok(accounting.merged_prs.every(pr => pr.merged === true && pr.base === 'master' && pr.merge_commit && pr.merged_at));
for (const number of [...accounting.implementation_followups.prs, accounting.documentation_pr]) {
  assert.ok(accounting.merged_prs.some(pr => pr.number === number), `Missing merged development PR ${number}`);
}
assert.equal(accounting.package_equal_to_qualified_runtime, true);
assert.equal(accounting.pkg_tree, repaired.runtime_pkg_tree);
assert.equal(accounting.qualified_runtime_source, repaired.runtime_source);
assert.deepEqual(accounting.active_development_todos, []);
assert.equal(accounting.development_complete, true);
assert.equal(accounting.known_implementation_defects_remain_counted, true);
assert.equal(accounting.whole_public_fork_readiness, false);
assert.equal(accounting.actual48h_passed, false);
assert.equal(accounting.original_fault_resolved, false);
assert.equal(accounting.historical_investigation.status, 'unconfirmed');
assert.equal(accounting.historical_investigation.counted_as_unimplemented_feature, false);
assert.deepEqual(accounting.excluded_acceptance.map(item => item.id), ['G-03', 'G-04']);
assert.ok(accounting.excluded_acceptance.every(item => item.counted_in_development_progress === false && item.status === 'deferred_by_user'));
assert.equal(accounting.excluded_acceptance[0].passed, false);
assert.equal(accounting.excluded_acceptance[1].upstream_merged, false);
assert.equal(accounting.public_rollout.counted_in_development_progress, false);
assert.equal(accounting.public_rollout.status, 'separate_network_rollout_decision');
assert.equal(accounting.public_rollout.chosen_public_network, null);
assert.equal(accounting.public_rollout.activation_parameters_changed, false);
assert.equal(accounting.public_rollout.mainnet_amsterdam_time_configured, false);
assert.equal(accounting.public_rollout.mainnet_private_glamsterdan_time_configured, false);
assert.equal(accounting.conditional_expansion.counted_in_current_denominator, false);
assert.equal(accounting.conditional_expansion.status, 'not_adopted');
assert.match(progress(home), /data-development-complete="true"/);
assert.match(progress(home), /data-active-development-todos="0"/);
assert.match(progress(home), /33\/33 original task IDs and 5\/5 implementation follow-ups are merged/);
for (const id of ['G-01', 'G-07']) {
  assert.ok(progress(home).includes(`data-gate="${id}" data-state="closed"`), `Missing completed development check ${id}`);
}
for (const id of ['G-02', 'G-03', 'G-04', 'G-05', 'G-06']) {
  assert.ok(!progress(home).includes(`data-gate="${id}"`), `Out-of-scope item counted as development gate ${id}`);
}
for (const id of ['G-03', 'G-04']) {
  assert.ok(progress(home).includes(`data-deferred="${id}" data-counted-in-progress="false"`), `Missing explicit acceptance exclusion ${id}`);
}
assert.match(progress(home), /data-rollout-counted-in-progress="false"/);
assert.doesNotMatch(progress(home), /Open EL PR/);
assert.ok(progress(home).includes(current.integrated_ci.url));
assert.match(progress(home), /original 3s failure/);
assert.match(progress(home), /repaired baseline completed 27 hosted jobs/);
assert.match(progress(home), /Rounds 03\/04 remain failed/);
assert.match(progress(home), /exact holder and physical I\/O cause remain unconfirmed/);
assert.match(progress(home), /not a 48-hour pass/);
assert.match(progress(home), /whole-public-fork or production readiness/i);
assert.match(progress(home), /research features retain separate acceptance gates/);
assert.doesNotMatch(progress(home), /48-hour (?:passed|complete)|original fault (?:resolved|fixed)|all (?:hosted )?CI (?:passes|green)/i);
for (const number of [135, 138, 139, 140]) assert.ok(progress(home).includes(`/pull/${number}`));
assert.ok(progress(home).includes(`/pull/${remaining.mergedProgressPr}`));
assert.ok(progress(home).includes(`/commit/${current.merged_cl.revision}`));
assert.ok(progress(home).includes(`/blob/b4b88ed0e410e5b735a9c6bf0f033180c89dc8c0/docs/reviews/diagnostic-threshold-20261123/COMPLETED_RUN.json`));
assert.ok(progress(home).includes(`/blob/${merged.merged_master}/${recordPath}`), 'Missing pinned earlier verification record');
for (const path of ['docs/reviews/development-scope-20261124/CURRENT_STATE.json', 'docs/plans/glamsterdam/NEXT_STEPS_20261124.md']) {
  assert.ok(progress(home).includes(`/blob/1eca90d7b9f4dfdd4354156b7f660dab910520c2/${path}`), `Missing pinned current evidence/plan ${path}`);
}
// The explicit remaining-work view must cover the complete non-complete inventory,
// without treating old labels or deferred acceptance as new implementation defects.
assert.equal(remaining.adoptedDevelopmentTodos, accounting.active_development_todos.length);
assert.deepEqual(remaining.excludedAcceptance, ['G-03', 'G-04']);
assert.equal(remaining.mergedProgressPr, 148);
assert.equal(remaining.items.length, 7);
assert.deepEqual(remaining.specificationRepairs.map(item => item.target), ['master', 'master', 'eth2030']);
assert.deepEqual(remaining.specificationRepairs.map(item => item.url), [
  'https://github.com/alt-research/eth2030/pull/155',
  'https://github.com/alt-research/eth2030/pull/156',
  'https://github.com/jiayaoqijia/lighthouse/pull/17',
]);
for (const item of remaining.specificationRepairs) {
  assert.ok(roadmap.includes(`data-spec-repair="${item.id}" data-target="${item.target}"`));
  assert.ok(roadmap.includes(item.url));
}
assert.equal(remaining.specificationAuditUrl, 'https://github.com/alt-research/eth2030/pull/152');
assert.ok(roadmap.includes(remaining.specificationAuditUrl));
assert.match(roadmap, /These repairs and proof extensions are merged/);

// The retained implementation score must not conceal newly found audit defects
// or present pending review delivery as a merged/current conformance result.
assert.ok(home.includes(remaining.currentConformanceReview.summary));
assert.ok(home.includes('Current correction reviews'));
assert.equal(remaining.currentConformanceReview.originalFaultStatus, 'unconfirmed');
assert.equal(remaining.currentConformanceReview.reviews.length, 11);
for (const review of remaining.currentConformanceReview.reviews) {
  assert.ok(roadmap.includes(review.url));
  assert.ok(roadmap.includes(`data-conformance-review="${review.id}" data-state="${review.state}"`));
  assert.equal(review.target, review.url.includes('/lighthouse/') ? 'eth2030' : 'master');
}

assert.equal(new Set(remaining.items.map(item => item.id)).size, remaining.items.length);
assert.match(roadmap, /id="remaining-work"/);
assert.match(roadmap, /data-remaining-adopted-todos="0"/);
assert.match(home, /href="\/roadmap\/#remaining-work"/);
assert.doesNotMatch(home + roadmap, /integrated CI and operational acceptance remain open/);
for (const item of remaining.items) {
  assert.ok(['Qualification', 'Integration', 'Research'].includes(item.kind));
  assert.ok(item.current && item.remaining && item.doneWhen && item.entries.length && item.evidence.length, `Incomplete work criteria ${item.id}`);
  assert.ok(roadmap.includes(`data-remaining-work="${item.id}"`));
  assert.ok(roadmap.includes(item.title) && roadmap.includes(item.doneWhen));
  for (const id of item.entries) assert.ok(EIPS.some(entry => entry.id === id), `Unknown work item ${id}`);
  for (const path of item.evidence) {
    assert.ok(existsSync(new URL(`../../${path}`, import.meta.url)), `Missing remaining-work source ${path}`);
    assert.ok(roadmap.includes(`/blob/${remaining.reviewedMaster}/${path}`), `Unpinned remaining-work source ${path}`);
  }
}
const stages = ['glamsterdam', 'hegota', 'i', 'j', 'k', 'l', 'longer'];
const hegotaNumbers = [7851, 8015, 8141, 8151, 8163, 8365, 8483];
const inDisplayedScope = entry => {
  if (entry.fork === 'glamsterdam') return officialScope.scheduledCore.includes(entry.number);
  if (entry.fork === 'hegota' || entry.fork === 'longer') return true;
  if (entry.fork === 'i') return entry.number === 8558;
  if (entry.number === 8288) return entry.fork === 'j';
  return stages.includes(entry.fork) && entry.strawmap;
};
const pending = EIPS.filter(entry => inDisplayedScope(entry) && entry.status !== 'complete');
const glamsterdamMapped = EIPS.filter(entry => entry.number !== null && officialScope.scheduledCore.includes(entry.number));
// The December review retained the exact November core, networking and informational lists.
const sourceSnapshot = readFileSync(new URL('../../docs/reviews/official-roadmap-scope-20261124/EIP_7773_SOURCE.md', import.meta.url), 'utf8');
const sourceIds = section => [...section.matchAll(/^\* \[EIP-(\d+)\]/gm)].map(match => Number(match[1]));
const officialCore = sourceIds(sourceSnapshot.split('### EIPs Scheduled for Inclusion')[1].split('### Other EIPs')[0]);
const officialNetwork = sourceIds(sourceSnapshot.split('#### Networking EIPs')[1].split('#### Informational EIP')[0]);
const officialInfo = sourceIds(sourceSnapshot.split('#### Informational EIP')[1].split('### Mascot')[0]);
assert.deepEqual(officialScope.scheduledCore, officialCore, 'Official core scope differs from the pinned EIP-7773 source');
assert.deepEqual(officialScope.networking, officialNetwork);
assert.deepEqual(officialScope.informational.map(item => item.number), officialInfo);
assert.equal(officialScope.officialStatus, 'Last Call');
assert.equal(officialScope.sourceRevision, '255a0b123e449404e1fa8c732cd14a5afda3ca2b');
assert.equal(officialScope.scheduledCore.length, 20);
assert.equal(new Set(officialScope.scheduledCore).size, 20);
assert.equal(glamsterdamMapped.length, 20);
assert.equal(glamsterdamMapped.filter(entry => entry.status === 'complete').length, 20);
assert.deepEqual(glamsterdamMapped.filter(entry => entry.status !== 'complete').map(entry => entry.id), []);
assert.deepEqual(officialScope.networking, [7975, 8070, 8136, 8159, 8189]);
assert.deepEqual(officialScope.informational.map(entry => entry.number), [7904, 8261]);
assert.ok(!officialScope.scheduledCore.includes(8025) && !officialScope.scheduledCore.includes(7904));
// The scope explanation is retained on the homepage; roadmap shows the charts directly.
assert.match(home, /data-official-complete="20" data-official-total="20"/);
assert.match(home, /20\/20 scheduled core EIPs labelled Complete/);
assert.match(home, /Networking references/);
assert.match(home, /Informational references/);
assert.ok(home.includes(officialScope.sourceSnapshot));
for (const number of officialScope.networking) assert.ok(home.includes(`data-official-network-eip="${number}"`));
for (const item of officialScope.informational) assert.ok(home.includes(`data-official-info-eip="${item.number}"`));
// The tracker links to the full homepage report without embedding it above the filters.
assert.match(home, /id="glamsterdam-scope"[^>]*data-official-glamsterdam="true"/);
assert.match(tracker, /href="\/#glamsterdam-scope"/);
assert.doesNotMatch(tracker, /data-official-glamsterdam="true"/);
assert.match(tracker, /popovertarget="tracker-sources"/i);
const trackerSources = tracker.match(/<nav[^>]*id="tracker-sources"[^>]*>(.*?)<\/nav>/s)?.[1];
assert.ok(trackerSources?.includes('docs/EIP_SPEC_IMPL.md') && trackerSources.includes('docs/GAP_ANALYSIS.md'));
assert.doesNotMatch(roadmap, /data-official-glamsterdam="true"|Official upgrade scope/);
for (const html of [home, roadmap]) {
  assert.match(html, /Later rounds/);
  for (const id of officialScope.laterProofEntries) assert.ok(html.includes(`data-later-proof="${id}"`));
  assert.doesNotMatch(html, /16\/17 mapped entries complete|canonical Ethereum STF execution is the remaining Glamsterdam/i);
}
const officialCard = roadmap.match(/<article[^>]*id="fork-glamsterdam"[^>]*>(.*?)<\/article>/s)?.[1];
assert.ok(officialCard);
assert.deepEqual([...officialCard.matchAll(/data-official-core-eip="(\d+)"/g)].map(match => Number(match[1])).sort((a,b) => a-b), [...officialScope.scheduledCore].sort((a,b) => a-b));
assert.doesNotMatch(officialCard, /EIP-8025|canonical quest|fast confirmation|Precompile Gas Repricing/);
for (const id of officialScope.laterProofEntries) {
  assert.equal(EIPS.find(entry => entry.id === id).fork, 'longer');
  const page = readFileSync(new URL(`../out/eips/${id}/index.html`, import.meta.url), 'utf8');
  assert.match(page, /Later proof proposal.*not officially scheduled/);
  assert.match(page, /href="\/roadmap\/#later-proof-work"/);
}
const renderedPending = [...roadmap.matchAll(/data-pending-entry="([^"]+)"/g)].map(match => match[1]);
assert.deepEqual(renderedPending.sort(), pending.map(entry => entry.id).sort(), 'Remaining view omits or duplicates historical non-complete entries');
for (const phase of stages) {
  const count = pending.filter(entry => phase === 'glamsterdam' ? entry.number !== null && officialScope.scheduledCore.includes(entry.number) : entry.fork === phase).length;
  assert.ok(roadmap.includes(`data-pending-phase="${phase}" data-pending-count="${count}"`));
  assert.match(roadmap, new RegExp(`<button[^>]*popovertarget="pending-${phase}"`, 'i'));
  assert.match(roadmap, new RegExp(`id="pending-${phase}" popover="auto"`));
}
const planned = pending.filter(entry => entry.status === 'planned');
const plannedLinks = [...roadmap.matchAll(/data-planned-work="([^"]+)"/g)].map(match => match[1]);
assert.deepEqual(plannedLinks.sort(), planned.map(entry => entry.id).sort());
assert.ok(planned.every(entry => entry.implementation.length === 0 && entry.tests.length === 0), 'Planned-only explanation needs a fresh source review');
assert.match(roadmap, /canonical Ethereum STF guest/);
assert.match(roadmap, /real RV32IM program-execution receipts/);
assert.match(roadmap, /Native rollup transition\/withdrawal helpers use simulated hash conditions/);
function sectionById(html, id) {
  const start = html.indexOf(`<section id="${id}"`);
  assert.ok(start >= 0, `Missing section ${id}`);
  const tags = /<\/?section\b[^>]*>/g;
  tags.lastIndex = start;
  let depth = 0, tag;
  while ((tag = tags.exec(html))) {
    depth += tag[0].startsWith('</') ? -1 : 1;
    if (depth === 0) return html.slice(start, tags.lastIndex);
  }
  throw new Error(`Unclosed section ${id}`);
}
const homepageRoadmap = sectionById(home, 'roadmap');
const homepageWork = sectionById(home, 'open-work');
const homepageStudies = sectionById(home, 'features');
const homepageSetup = sectionById(home, 'getting-started');
const homeSections = [homepageRoadmap, homepageWork, homepageStudies, homepageSetup];
const sectionPositions = homeSections.map(section => home.indexOf(section));
assert.deepEqual(sectionPositions, sectionPositions.toSorted((a,b) => a-b), 'Check homepage reading order');
assert.match(homepageWork, /href="\/roadmap\/#remaining-work"/);
assert.equal([...homepageWork.matchAll(/<input[^>]*\schecked\b/g)].length, 1, 'One upgrade must be selected');
assert.doesNotMatch(homepageRoadmap + homepageStudies, /<details\b[^>]*\sopen\b/, 'Secondary information should start collapsed');
assert.match(homepageRoadmap, /<summary>.*?Scope and verification.*?Public release gates remain open.*?<\/summary>/);
const studies = [...homepageStudies.matchAll(/<details\b[^>]*>(.*?)<\/details>/gs)].map(match => match[1]);
for (const number of [7928, 7732, 7805, 8141, 8079]) {
  const study = studies.find(html => html.split('</summary>')[0].includes(`EIP-${number}`));
  assert.ok(study, `Missing expandable EIP-${number} research summary`);
  assert.ok(study.includes(`href="https://eips.ethereum.org/EIPS/eip-${number}"`));
  assert.match(study, /<a [^>]*href="[^"]+">Source\s*<span\b[^>]*data-direction="up-right"/);
  assert.match(study, /<a [^>]*href="[^"]+">Tests\s*<span\b[^>]*data-direction="up-right"/);
}
assert.match(home, /14 December 2026/);
assert.match(home, /Signed Gloas route qualified/);
assert.match(home, /PR 127 retires unsupported legacy Builder Engine extensions/);
assert.match(home, /source-specific evidence/);
assert.doesNotMatch(home, /Review source[^<]*awaiting merge/);
assert.match(home, /not production-ready/i);
assert.match(home, /github\.com\/alt-research\/eth2030/);
assert.match(home, /Go 1\.26\.8\+/);
assert.match(home, /Independent Geth full\/snap late join/);
const homepageHero = home.split('<section')[1]?.split('</section>')[0];
assert.ok(homepageHero, 'Homepage hero is missing');
function checkArrow(link, direction, label) {
  const arrow = link?.match(/<span\b[^>]*class="link-arrow\b[^"]*"[^>]*>.*?<\/span>/s)?.[0];
  assert.ok(arrow?.includes(`data-direction="${direction}"`), `Missing ${direction} arrow for ${label}`);
  assert.match(arrow, /aria-hidden="true"/);
  assert.match(arrow, /<rect\b.*?<g\b.*?class="arrow-shaft".*?class="arrow-tip"/s, `Check fixed dot, shaft and tip for ${label}`);
}
for (const [action, direction] of Object.entries({ roadmap: 'right', github: 'up-right', docs: 'down' })) {
  const link = homepageHero.split(`data-hero-action="${action}"`)[1]?.split('</a>')[0];
  checkArrow(link, direction, action);
}
for (const [label, direction] of [['Full roadmap', 'up-right'], ['EIP Progress Tracker', 'right']]) {
  checkArrow(homepageRoadmap.split(label)[1]?.split('</a>')[0], direction, label);
}
checkArrow(missingMain.split('</a>')[0], 'left', '404 home link');
const rattleRoadmap = readFileSync(new URL('../out/rattle/roadmap/index.html', import.meta.url), 'utf8');
for (const [html, links] of [
  [roadmap, ['https://strawmap.org/', '#hegota-group-e', '#remaining-work']],
  [rattleRoadmap, ['https://strawmap.org/', '#fork-hegota', '/rattle/#evidence']],
]) {
  const resources = html.match(/<nav aria-label="Roadmap resources">(.*?)<\/nav>/s)?.[1] ?? '';
  const resourceLinks = [...resources.matchAll(/<a href="([^"]+)"[^>]*>(.*?)<\/a>/gs)];
  assert.deepEqual(resourceLinks.map(([, href]) => href), links);
  for (const [, href, link] of resourceLinks) {
    checkArrow(link, href.startsWith('#') ? 'down' : href.startsWith('/') ? 'right' : 'up-right', href);
  }
}
assert.match(homepageHero, /href="\/roadmap\/"/);
// The research directions and limitations must be readable in the static HTML.
const notes = pq.match(/<main\b[^>]*>(.*?)<\/main>/s)?.[1];
assert.ok(notes, 'Missing PQ Notes content');
assert.doesNotMatch(notes, /Back to ETH2030/);
assert.match(notes, /Research notes\s*<time dateTime="2026-11-12"/i);
assert.match(notes, /<time dateTime="2026-12-14"/i);
assert.match(notes, /<time dateTime="2026-09"/i);
assert.match(notes, /<summary>.*No claim of quantum resistance, audited cryptography or production readiness.*<\/summary>/s);
assert.doesNotMatch(notes, /[·•]/);
const rattlePQ = readFileSync(new URL('../out/rattle/pq-roadmap/index.html', import.meta.url), 'utf8');
const getArticles = html => [...html.matchAll(/<article\b[^>]*id="([^"]+)"[^>]*>(.*?)<\/article>/gs)];
const articles = getArticles(notes);
for (const [group, isRattle] of [[articles, false], [getArticles(rattlePQ), true]]) {
  assert.deepEqual(group.map(match => match[1]), pqDirections.map(direction => direction.id));
  for (const [index, { id, evidence }] of pqDirections.entries()) {
    const body = group[index][2];
    assert.doesNotMatch(body, /<details/);
    const destinations = [...body.matchAll(/<a href="([^"]+)"/g)].map(match => match[1]);
    const expected = isRattle
      ? reportsFor(id).map(report => '/rattle/#' + report.id)
      : evidence.map(([, kind, path]) => `${GITHUB_URL}/${evidencePath(kind, path)}`);
    assert.deepEqual(destinations, expected);
  }
}
for (const url of [
  `${GITHUB_URL}/commit/${pqRevision}`,
  'https://strawmap.org/',
  'https://blog.ethereum.org/2026/09/07/protocol-priorities',
  'https://eips.ethereum.org/EIPS/eip-8141',
]) assert.ok(notes.includes(`href="${url}"`), `Missing PQ source ${url}`);
assert.match(articles[0][2], /stub rather than a real signature check/);
assert.match(articles[1][2], /leanSPHINCS.*leanXMSS/s);
assert.match(articles[2][2], /leanVM.*leanDA.*independent security and interoperability tests/s);
assert.doesNotMatch(home + pq, /65\/65|26\/26 gaps|100% EF State Tests|Live on Sepolia &amp; Mainnet/);
// The PQAI tracker moved to pqtracker.xyz: the PQ notes link there and old /pqai/ links redirect.
assert.match(pq, /href="https:\/\/pqtracker\.xyz\/"/, 'PQ notes must link to the PQ Tracker');
const pqaiMoved = readFileSync(new URL('../out/pqai/index.html', import.meta.url), 'utf8');
assert.match(pqaiMoved, /http-equiv="refresh" content="0; url=https:\/\/pqtracker\.xyz\//, '/pqai/ must redirect to pqtracker.xyz');
assert.match(home, /href="\/eips\/"[^>]*>EIP Progress Tracker/);
assert.match(homepageRoadmap, /href="\/roadmap\/"/);
assert.doesNotMatch(homepageWork, /data-status="complete"/, 'Homepage work list contains a complete entry');
for (const fork of ['glamsterdam', 'hegota', 'i', 'j', 'k', 'l']) {
  assert.equal(home.split(`href="/roadmap/#fork-${fork}"`).length - 1, 1, `Expected one homepage link for ${fork}`);
  assert.ok(homepageRoadmap.includes(`data-phase="${fork}"`), `Missing homepage card for ${fork}`);
  assert.ok(roadmap.includes(`id="fork-${fork}"`), `Missing roadmap detail card for ${fork}`);
  assert.ok(tracker.includes(`id="fork-${fork}"`), `Missing tracker section for ${fork}`);
  const homeCard = homepageRoadmap.match(new RegExp(`<a[^>]*data-phase="${fork}"[^>]*>(.*?)</a>`, 's'))?.[1];
  const detailCard = roadmap.match(new RegExp(`<article[^>]*id="fork-${fork}"[^>]*>(.*?)</article>`, 's'))?.[1];
  assert.ok(homeCard && detailCard, `Missing rendered cards for ${fork}`);
  const entries = fork === 'glamsterdam' ? glamsterdamMapped : EIPS.filter(e => e.fork === fork && inDisplayedScope(e));
  const disclosure = roadmap.match(new RegExp(`<details([^>]*)><summary>((?:(?!</summary>).)*)</summary><article id="fork-${fork}"`, 's'));
  assert.ok(disclosure, `Missing disclosure for ${fork}`);
  assert.doesNotMatch(disclosure[1], /\bopen\b/, `${fork} should start collapsed`);
  const detailSummary = disclosure[2];
  assert.ok(detailCard.includes(`href="#fork-${fork}"`), `Missing direct link for ${fork}`);
  const detailLinks = [...detailCard.matchAll(/href="\/eips\/([^"]+)\/"/g)].map(m => m[1]);
  assert.deepEqual(detailLinks.sort(), entries.map(entry => entry.id).sort(), `Roadmap entry links differ from tracker for ${fork}`);
  const highlights = roadmap.match(new RegExp(`<ul[^>]*data-highlights="${fork}"[^>]*>(.*?)</ul>`, 's'))?.[1] ?? '';
  const previews = [...highlights.matchAll(/href="\/eips\/([^"]+)\/"/g)].map(m => m[1]);
  assert.ok(previews.length >= Math.min(entries.length, 2) && previews.length <= 4, `Unexpected highlight count for ${fork}`);
  assert.equal(new Set(previews).size, previews.length, `Repeated upgrade highlight for ${fork}`);
  assert.ok(previews.every(id => detailLinks.includes(id)), `Highlight outside the scope of ${fork}`);
  if (fork === 'i') {
    assert.deepEqual(detailLinks, ['eip-8558']);
    assert.deepEqual(previews, detailLinks);
    for (const card of [homeCard, detailSummary, highlights]) {
      assert.ok(card.includes('Post-Quantum Orbit Consensus (EIP-8558)'));
    }
    assert.match(detailSummary, /Switch validator consensus to post-quantum signatures with PQ Orbit/);
    assert.match(detailSummary.replace(/<[^>]+>/g, ''), /0\/1 Complete/);
    assert.match(detailSummary, /0% of scheduled items/);
    assert.match(detailCard, /Consensus layer/);
    assert.doesNotMatch(detailCard, /Execution layer|Data layer/);
    for (const block of [highlights, detailCard]) {
      assert.match(block, /Scheduled for Inclusion/);
      assert.match(block, /Draft/);
      assert.match(block, /Planned/);
    }
    const orbit = readFileSync(new URL('../out/eips/eip-8558/index.html', import.meta.url), 'utf8').split('</main>')[0];
    assert.ok(orbit.includes('href="/roadmap/#fork-i"'));
    assert.match(orbit, /Scheduled for Inclusion/);
    assert.match(orbit, /Upstream EIP<\/span><b>Draft/);
    assert.match(orbit, /no recorded PQ Orbit implementation or tests/);
    for (const block of [detailCard, orbit]) {
      for (const term of ['ACDC #194', 'EIPS/eip-8558', 'pull/6044', 'mainnet activation epoch', 'TBD',
        'leanXMSS', 'Heze', '1,000 epochs', '8,192 ETH', '0x00', 'pull/6039', 'GossipSub', 'voluntary exits', 'sweep threshold']) {
        assert.ok(block.includes(term), `Missing Izar transition evidence for ${term}`);
      }
    }
  }
  if (fork === 'j') {
    assert.ok(previews.includes('eip-8288'));
    assert.match(highlights, /EIP-8288 transaction aggregation/);
    assert.match(highlights.replaceAll('<!-- -->', ''), /J\* candidate pending leanVM readiness/);
    assert.match(detailCard, /J\* candidate pending leanVM readiness/);
    assert.match(detailCard, /August 2027 is a planning estimate/);
    assert.doesNotMatch(detailCard, /Scheduled for Inclusion/);
  }
  if (fork === 'hegota') {
    assert.deepEqual(previews, ['eip-8141', 'eip-8483']);
    assert.deepEqual(detailLinks, hegotaNumbers.map(n => `eip-${n}`));
    assert.doesNotMatch(detailCard, /FOCIL|quick slots|Lean 4|Tentative map/i);
    assert.match(detailCard, /17 December 2026/);
    assert.match(detailCard, /Informational/);
    const remainingGroup = roadmap.split('id="pending-hegota"')[1].split('</ul>')[0];
    const remainingIds = [...remainingGroup.matchAll(/data-pending-entry="([^"]+)"/g)].map(m => m[1]);
    assert.deepEqual(remainingIds.sort(), detailLinks);
    const research = roadmap.split('id="fork-longer"')[1].split('</details>')[0];
    assert.ok(research.includes('href="/eips/eip-7805/"'));
    assert.match(detailSummary, /Frame transactions, post-quantum account migration, and validator and builder key registration/);
    assert.doesNotMatch(detailSummary, /FOCIL|inclusion lists|quick slots|six-second|6-sec/i);
    assert.match(highlights, />Frame transactions<\/strong>/);
    assert.match(highlights, />cross<\/span><strong>Post-quantum key registration<\/strong>/);
  } else {
    for (const headliner of entries.filter(entry => entry.strawmap?.headliner).slice(0, 4)) {
      assert.ok(previews.includes(headliner.id), `Missing ${headliner.id} in ${fork} highlights`);
    }
  }
  const open = entries.filter(e => e.status !== 'complete');
  const fraction = `${entries.length - open.length}/${entries.length}`;
  assert.ok(homeCard.replace(/<[^>]+>/g, '').includes(fraction), `Missing completed/total count for ${fork}`);
  const summaryText = detailSummary.replace(/<[^>]+>/g, '');
  const scope = fork === 'glamsterdam' ? 'Official EIP-7773 scope' : ['hegota', 'i'].includes(fork) ? `${entries.length} scheduled` : `Est. ${forkByName[fork].year.replace('-', '–')}`;
  assert.ok(summaryText.includes(scope), `Missing upgrade scope or estimated year for ${fork}`);
  assert.ok(summaryText.includes(`${fraction} Complete`), `Missing roadmap completed/total count for ${fork}`);
  assert.ok(summaryText.includes(`${open.length} open`), `Incorrect open count for ${fork}`);
  for (const status of new Set(open.map(entry => entry.status))) {
    const count = open.filter(entry => entry.status === status).length;
    const name = status[0].toUpperCase() + status.slice(1);
    assert.ok(summaryText.includes(`${count} ${name}`), `Missing ${status} count for ${fork}`);
  }
  const workList = homepageWork.match(new RegExp(`<ul id="work-${fork}"[^>]*>(.*?)</ul>`, 's'))?.[1];
  assert.equal(homepageWork.includes(`aria-controls="work-${fork}"`), open.length > 0, `Incorrect upgrade filter for ${fork}`);
  const links = [...(workList ?? '').matchAll(/href="\/eips\/([^"]+)\/"/g)].map(m => m[1]);
  assert.deepEqual(links, open.map(entry => entry.id), `Homepage open work differs from tracker for ${fork}`);
  const percentage = html => html.match(/aria-label="(\d+)% of (?:mapped tracker entries|scheduled items|officially scheduled core EIPs) (?:are )?labelled complete"/)?.[1] ?? null;
  assert.notEqual(percentage(homeCard), null, `Missing tracker percentage for ${fork}`);
  assert.equal(percentage(homeCard), percentage(detailSummary), `Homepage/detail percentage mismatch for ${fork}`);
}
assert.ok(tracker.includes('id="fork-longer"'), 'Missing longer-term tracker section');
// Check the exported markup, including paths hidden in collapsed lists.
const trackerRows = new Map(
  [...tracker.matchAll(/<a\b[^>]*href="\/eips\/([^"/?#]+)\/"[^>]*>(.*?)<\/a>/gs)]
    .map(([, id, body]) => [id, body]),
);
const izarRow = trackerRows.get('eip-8558');
for (const label of ['Post-Quantum Orbit Consensus', 'Headliner', 'Scheduled for Inclusion', 'Draft', 'Planned']) {
  assert.ok(izarRow.includes(label), `Missing Izar tracker label ${label}`);
}
const auditedResearch = EIPS.filter((entry) =>
  (['j', 'k', 'l'].includes(entry.fork) && entry.strawmap) ||
  ['feature-lean-sphincs-pq-transactions', 'feature-leanvm-pq-proofs', 'feature-leanxmss-pq-attestations',
    'feature-leanda-pq-sampling', 'feature-leanpcs-frames'].includes(entry.id),
);
assert.equal(glamsterdamMapped.length + auditedResearch.length, 44);
// No current page links to these old URLs. Check their files directly, as a
// static host would for a bookmark, independently of the sitemap and link walk.
for (const id of retiredIds) {
  if (rattleEntry(id)) continue;
  const path = `/rattle/eips/${id}/`;
  const html = readFileSync(new URL(`../out${path}index.html`, import.meta.url), 'utf8');
  assert.ok(html.includes(`rel="canonical" href="${SITE_URL}rattle/eips/"`), path);
  assert.match(html, /name="robots" content="noindex/, path);
  assert.match(html, /<meta http-equiv="refresh" content="0; url=\/rattle\/eips\/"/, path);
  const main = html.match(/<main\b[^>]*>(.*?)<\/main>/s)?.[1];
  assert.ok(main?.includes(`<script>${trackerRedirect}</script>`), path);
  assert.ok(main?.includes('href="/rattle/eips/"') && !main.includes('id="rattle-evidence"'), path);
}

const detailOrder = entriesByFork().flatMap(group => group.entries);
for (const [index, entry] of rattleEips.entries()) {
  const html = readFileSync(new URL(`../out/rattle/eips/${entry.id}/index.html`, import.meta.url), 'utf8');
  const main = html.match(/<main\b[^>]*>(.*?)<\/main>/s)?.[1];
  assert.ok(main?.includes('id="rattle-evidence"') && !main.includes('No published evidence yet'), entry.id);
  assert.ok(main.includes(`href="/rattle/eips/#fork-${entry.group}"`), entry.id);
  assert.ok(main.includes(`href="${entry.specUrl}"`), entry.id);
  for (const [rel, neighbor] of [['prev', rattleEips[index - 1]], ['next', rattleEips[index + 1]]]) {
    const link = main.match(new RegExp(`<a [^>]*rel="${rel}"[^>]*>`, 's'))?.[0];
    assert.equal(link?.match(/href="([^"]+)"/)?.[1], neighbor && `/rattle/eips/${neighbor.id}/`, `${entry.id} ${rel}`);
  }
}

for (const [index, entry] of detailOrder.entries()) {
  checkArrow(trackerRows.get(entry.id), 'right', entry.id);
  const page = readFileSync(new URL(`../out/eips/${entry.id}/index.html`, import.meta.url), 'utf8');
  const main = page.match(/<main\b[^>]*>(.*?)<\/main>/s)?.[1];
  assert.ok(main, `Missing detail content for ${entry.id}`);
  for (const [rel, neighbor] of [['prev', detailOrder[index - 1]], ['next', detailOrder[index + 1]]]) {
    const link = main.match(new RegExp(`<a [^>]*rel="${rel}"[^>]*>.*?</a>`, 's'))?.[0];
    assert.equal(link?.match(/href="([^"]+)"/)?.[1], neighbor && `/eips/${neighbor.id}/`, `${entry.id} ${rel}`);
    if (neighbor) checkArrow(link, rel === 'prev' ? 'left' : 'right', `${entry.id} ${rel}`);
  }
  const links = new Set([...main.matchAll(/href="([^"]+)"/g)].map(match => match[1]));
  assert.ok(links.has(`/eips/#fork-${entry.fork}`));
  const overview = main.match(/<section[^>]*aria-labelledby="overview"[^>]*>(.*?)<\/section>/s)?.[1];
  assert.ok(overview, `Missing Overview for ${entry.id}`);
  assert.match(overview, /<svg[^>]*role="img"[^>]*aria-label="[^"]+"/);
  const model = mechanismFor(entry);
  assert.ok(overview.includes(model.note), `Missing diagram explanation for ${entry.id}`);
  for (const id of model.related) assert.ok(links.has(`/eips/${id}/`), `Missing ${id} on ${entry.id}`);
  for (const file of entry.verification ?? []) {
    const pr = file.match(/^docs\/reviews\/pr-(\d+)\//)?.[1];
    if (pr) assert.ok(links.has(`${GITHUB_URL}/pull/${pr}`), `Missing review #${pr} on ${entry.id}`);
  }
  if (entry.specUrl) assert.ok(links.has(entry.specUrl));
  if (entry.legacyId) {
    for (const [base, other] of [['eips/', 'rattle/eips/'], ['rattle/eips/', 'eips/']]) {
      if (base === 'rattle/eips/' && !rattleEntry(entry.legacyId)) continue;
      const read = id => readFileSync(new URL(`../out/${base}${id}/index.html`, import.meta.url), 'utf8');
      const legacy = read(entry.legacyId);
      assert.ok(legacy.includes(`rel="canonical" href="${SITE_URL}${base}${entry.id}/"`));
      // Links to reports in the other implementation preserve the requested slug.
      const content = html => html.match(/<main\b[^>]*>(.*?)<\/main>/s)[1];
      const expected = content(read(entry.id)).replaceAll(
        `href="/${other}${entry.id}/#`, `href="/${other}${entry.legacyId}/#`,
      );
      assert.equal(content(legacy), expected, base + entry.legacyId);
    }
  }
  if (entry.fork === 'hegota') {
    assert.ok(links.has('/roadmap/#fork-hegota'));
    assert.match(main, /Scheduled for Hegotá/);
    const more = main.split('More in Hegotá')[1].split('</section>')[0];
    const related = [...more.matchAll(/href="\/eips\/eip-(\d+)\/"/g)].map(m => Number(m[1]));
    assert.deepEqual(related.sort(), hegotaNumbers.filter(n => n !== entry.number));
  }
  if (entry.number === 7805) {
    assert.ok(links.has('/roadmap/#fork-longer'));
    assert.match(main.replaceAll('<!-- -->', ''), /Declined for Hegotá on 10 December 2026/);
    assert.doesNotMatch(main, /Headliner|Scheduled for Hegotá|Hegotá Core/);
  }
  if (entry.number === 8288) {
    assert.ok(links.has('/roadmap/#fork-j'));
    assert.match(main, /J\* candidate pending leanVM readiness/);
    assert.doesNotMatch(main, /Scheduled for Inclusion/);
  }
  if (glamsterdamMapped.includes(entry) || auditedResearch.includes(entry) || entry.number === 8288) {
    const core = glamsterdamMapped.includes(entry);
    const content = main.replaceAll('<!-- -->', '');
    assert.ok(links.has(`/roadmap/#fork-${entry.fork}`), entry.id);
    if (entry.number) {
      const status = core ? 'Last Call' : 'Draft';
      assert.ok(links.has(`https://eips.ethereum.org/EIPS/eip-${entry.number}`), entry.id);
      assert.ok(links.has(`https://github.com/ethereum/EIPs/blob/${officialScope.sourceRevision}/EIPS/eip-${entry.number}.md`));
      assert.ok(content.includes(`${status} on ${officialScope.reviewed}`), entry.id);
      assert.match(content, new RegExp(`Upstream EIP</span><b>${status}</b>`));
    }
    if (!core) {
      if (entry.number !== 8288) assert.ok(content.includes('14 December 2026'), entry.id);
      assert.ok(content.includes(entry.summary), entry.id);
      for (const n of entry.relatedEips ?? []) assert.ok(links.has(`https://eips.ethereum.org/EIPS/eip-${n}`));
      assert.doesNotMatch(content, /Headliner|ahead of the strawmap slot|Spec completeness estimate/i);
    }
    if (entry.fork !== 'longer') {
      const group = core ? glamsterdamMapped : EIPS.filter((e) => e.fork === entry.fork && inDisplayedScope(e));
      const more = content.split(`More in ${forkByName[entry.fork].name}`)[1]?.split('</section>')[0];
      assert.ok(more, entry.id);
      const ids = [...more.matchAll(/href="\/eips\/([^"]+)\/"/g)].map(m => m[1]);
      assert.deepEqual(ids.sort(), group.filter((e) => e !== entry).map((e) => e.id).sort(), entry.id);
    }
  }
  for (const file of [...entry.implementation, ...entry.tests]) {
    assert.ok(main.includes(fileRole(file)), `Missing role for ${file} on ${entry.id}`);
    assert.ok(links.has(`${GITHUB_URL}/${sourceReference(file).destination}`), `Missing ${file} on ${entry.id}`);
  }
}

for (const [id, expected, obsolete] of [
  ['eip-7928', 'BAL header commitment encoded', 'block_access_list_hash header field not yet added'],
  ['eip-7805', 'Inclusion-list gossip validation', 'CL P2P gossip validation rules for ILs'],
  ['eip-8141', 'exact APPROVE scopes and atomic rollback', 'Payer gas-approval logic'],
  ['eip-7495', 'ssz/progressive_reference_test.go', 'No tests'],
]) {
  const page = readFileSync(new URL(`../out/eips/${id}/index.html`, import.meta.url), 'utf8');
  assert.ok(page.includes(expected), `Missing current evidence on ${id}`);
  assert.ok(!page.includes(obsolete), `Obsolete claim on ${id}`);
}

for (const number of [2780, 7688, 7708, 7732, 7778, 7843, 7928, 7954, 7976, 7981, 7997, 8024, 8037, 8038, 8045, 8061, 8246, 8282, 7975, 8159, 8070, 8189, 8136]) {
  const page = readFileSync(new URL(`../out/eips/eip-${number}/index.html`, import.meta.url), 'utf8');
  assert.match(page, /Qualification evidence/);
  assert.ok(page.includes(`/blob/${number === 7732 ? current.historical_el.revision : merged.merged_master}/docs/reviews/glamsterdam-postmerge-20261121/STATUS.md`));
}
for (const number of [7688, 8045, 8061, 8136]) {
  const page = readFileSync(new URL(`../out/eips/eip-${number}/index.html`, import.meta.url), 'utf8');
  assert.match(page, /Implemented in the companion consensus-client fork/);
  assert.doesNotMatch(page, /No implementation yet/);
}
const refundPage = readFileSync(new URL('../out/eips/eip-7778/index.html', import.meta.url), 'utf8');
assert.match(refundPage, /Block Gas Accounting without Refunds/);
assert.match(refundPage, /User refunds remain applied/);
assert.doesNotMatch(refundPage, /Remove SSTORE Gas Refunds/);
const builderPage = readFileSync(new URL('../out/eips/eip-7732/index.html', import.meta.url), 'utf8');
assert.match(home, /20\/20 scheduled core EIPs labelled Complete/);
for (const html of [home, officialCard, builderPage]) {
  assert.match(html, /ETH2030 implementation tracker labels/);
  assert.ok(html.includes(`/commit/${record.qualified_source}`));
  assert.ok(html.includes(`/commit/${current.merged_cl.revision}`));
  assert.match(html, /Sepolia activated on 6 October 2026/);
  assert.match(html, /Hoodi was configured for 15 December 2026 at 19:12:24 UTC/);
  assert.match(html, /epoch 505,600 for 26 January 2027 at 14:40:23 UTC/);
  const gas = html.split('Block gas target</strong>')[1]?.split('Separate Gloas decision')[0];
  assert.ok(gas, 'Missing Glamsterdam block gas target');
  const text = gas.replace(/<[^>]+>/g, '');
  assert.match(text, /Sepolia and Hoodi use a target of 200 million gas per block \(200M\)/);
  assert.match(text, /Lodestar, Prysm and Teku set the same default target at Gloas/);
  assert.match(text, /Operators can override it/);
  assert.match(text, /live mainnet limit rises gradually as proposers adopt the target/);
  assert.match(text, /EIP-8261.*informational and falls outside the 20 scheduled core EIPs/);
  assert.match(text, /EIP-8037 prices each byte of new state/);
  assert.match(text, /EIP-8038 updates the charges for state access and writes/);
  assert.match(html, /ACDC #194/);
  assert.match(html, /EIP-8560/);
}
assert.match(builderPage, /legacy EL bid-hash\/registry\/header extensions retired in PR127/);
assert.ok(builderPage.includes(`/blob/${current.historical_el.revision}/docs/reviews/builder-authority/STATUS.md`));
assert.doesNotMatch(builderPage, /Legacy EL builder extensions accept unsigned registrations/);
assert.match(builderPage, /passes all 27 test-suite jobs and local-testnet/);
assert.ok(builderPage.includes(`/blob/${current.historical_el.revision}/docs/reviews/diagnostic-threshold-20261123/STOPPED_EXECUTION_BINDING.json`));
for (const [id, claim] of [
  ['feature-fast-confirmation', 'standard Engine safeBlockHash'],
  ['feature-evm-asm-canonical-quest', 'executable canonical Ethereum STF guest remains unimplemented'],
]) {
  const page = readFileSync(new URL(`../out/eips/${id}/index.html`, import.meta.url), 'utf8');
  assert.ok(page.includes(claim), `Missing fresh research limitation on ${id}`);
}
const authPage = readFileSync(new URL('../out/eips/eip-7702/index.html', import.meta.url), 'utf8');
assert.doesNotMatch(authPage, /auth.chain_id validation|s ≤ secp256k1n/);

for (const html of [home, roadmap, tracker]) {
  assert.match(html, /Izar/);
  assert.doesNotMatch(html, /I\*|The next foundations/);
}
const framePage = readFileSync(new URL('../out/eips/eip-8141/index.html', import.meta.url), 'utf8');
for (const claim of ['SHAKE256', '6,772-byte', 'HASCLAIM', '19ca3abf', 'scalar nonce', 'DEPLOY / VERIFY / SENDER', 'cross-frame refills', 'delayed withdrawals', 'synchronized EL', 'Dora production epoch/receipt']) {
  assert.ok(framePage.includes(claim), `Missing scoped Frame evidence: ${claim}`);
}
assert.doesNotMatch(framePage, /2D nonces|TXPARAMLOAD \/ TXPARAMSIZE \/ TXPARAMCOPY|core\/eips\/frame_execution/);
for (const path of ['pkg/bal/spec_test.go', 'pkg/epbs/validation_test.go', 'pkg/focil/heze/heze_test.go', 'pkg/node/frame_8141_integration_test.go', 'pkg/core/execution/frame_8141.go', recordPath, 'pkg/rollup/execute_test.go', 'pkg/crypto/pqc/pubkey_registry.go']) {
  assert.ok(existsSync(new URL(`../../${path}`, import.meta.url)), `Missing evidence: ${path}`);
}
function checkFooter(html, page) {
  const footer = html.match(/<footer\b[^>]*>(.*?)<\/footer>/s)?.[1];
  assert.ok(footer, 'Missing footer on ' + page);
  const altLayer = footer.match(/<a\b[^>]*href="https:\/\/altlayer\.io\/"[^>]*>(.*?)<\/a>/s)?.[1];
  assert.ok(altLayer?.includes('src="/altlayer.svg"') && altLayer.includes('alt="AltLayer"'),
    'The AltLayer logo must link to the official site on ' + page);
  for (const href of ['/terms/', '/privacy/'].map(path => overview(currentView(new URL(page.split('/out/')[1], SITE_URL))) + path.slice(1))) {
    assert.ok(footer.includes('href="' + href + '"'), 'Missing footer link ' + href + ' on ' + page);
  }
  assert.ok(!footer.includes('href="#top"'), 'Back to top must be outside the footer on ' + page);
  const top = html.match(/<a\b[^>]*href="#top"[^>]*aria-label="Back to top"[^>]*>(.*?)<\/a>/s)?.[1];
  checkArrow(top, 'up', 'Back to top on ' + page);
  assert.ok(html.includes('id="top"'), 'Missing top target on ' + page);
}

assert.ok(existsSync(new URL('../out/altlayer.svg', import.meta.url)), 'Missing AltLayer logo');
// Include search data, accessible labels and CSS content that a page text scan misses.
const dotSeparator = /[\u00b7\u2022\u2027\u2219\u22c5\u25cf\u25e6\u30fb]|&(?:middot|bull|bullet|sdot|centerdot|#0*(?:183|8226|8231|8729|8901)|#x0*(?:b7|2022|2027|2219|22c5));|\\(?:u|x)?0*(?:b7|2022|2027|2219|22c5)\b/i;
function checkSeparators(text, file) {
  const match = dotSeparator.exec(text);
  if (match) {
    const sample = text.slice(Math.max(0, match.index - 35), match.index + 36);
    assert.fail(`Dot separator in ${file} near "${sample}". See Site UI copy in AGENTS.md.`);
  }
}

// Each search index contains only live canonical entries of its own view.
for (const view of views) {
  const file = new URL(`../out/search/${view}.json`, import.meta.url);
  const data = readFileSync(file, 'utf8');
  checkSeparators(data, file.pathname);
  const rows = JSON.parse(data);
  assert.deepEqual(rows.map(row => row.href), trackers[view].map(e => '/eips/' + e.id + '/'));
  for (const row of rows) {
    assert.equal(row.view, view);
    assert.ok(row.kind === 'EIP' && row.title && row.group && row.keys && row.sub, row.href);
    if (view === 'blood' || view === 'cpp') assert.doesNotMatch(row.sub, /Rattle|ETH2030 Go|Proved/i);
  }
}

for (const [view, catalogue] of [['blood', bloodCatalogue], ['cpp', cppCatalogue]]) {
  const clientRoadmap = readFileSync(new URL(`../out/${view}/roadmap/index.html`, import.meta.url), 'utf8')
    .match(/<main\b[^>]*>(.*?)<\/main>/s)[1];
  assert.doesNotMatch(clientRoadmap, /eip-7805|inclusion lists/i);
  for (const { fork, entries } of catalogue.groups) {
    if (['infra', 'fusaka'].includes(fork.id)) continue;
    const content = clientRoadmap.split(`id="fork-${fork.id}"`)[1].split('</article>')[0];
    const links = [...content.matchAll(/href="(\/(?:blood|cpp)\/eips\/[^/"]+\/)"/g)].map(m => m[1]);
    assert.deepEqual([...new Set(links)].sort(), entries.map(e => overview(view) + 'eips/' + e.id + '/').sort(), fork.id);
  }
}

// Client-only UI such as the search dialog may be absent from the initial HTML.
const uiSource = new URL('../src/', import.meta.url);
for (const file of readdirSync(uiSource, { recursive: true })) {
  if (file.endsWith('.tsx')) checkSeparators(readFileSync(new URL(file, uiSource), 'utf8'), file);
}

function checkPages(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = new URL(`${entry.name}${entry.isDirectory() ? '/' : ''}`, dir);
    if (entry.isDirectory()) checkPages(path);
    else if (entry.name.endsWith('.css')) {
      checkSeparators(readFileSync(path, 'utf8'), path.pathname);
    } else if (entry.name.endsWith('.html')) {
      const html = readFileSync(path, 'utf8');
      checkSeparators(html, path.pathname);
      if (!path.pathname.includes('/out/pqai/')) checkFooter(html, path.pathname);
      for (const [link] of html.matchAll(/<a\b[^>]*>.*?<\/a>/gs)) {
        assert.doesNotMatch(link, /[←↑→↓↗]/, `Use LinkArrow for navigation in ${path.pathname}`);
      }
      assert.doesNotMatch(html, /github\.com\/jiayaoqijia\/eth2030/, `Outdated repository link in ${path.pathname}`);
    }
  }
}
checkPages(new URL('../out/', import.meta.url));
for (const [rel, file] of [['icon', 'logo.svg'], ['icon', 'favicon.ico'], ['apple-touch-icon', 'apple-touch-icon.png']]) {
  const bytes = readFileSync(new URL(`../out/${file}`, import.meta.url));
  const version = createHash('sha256').update(bytes).digest('hex').slice(0, 12);
  const link = `rel="${rel}" href="/${file}?v=${version}"`;
  for (const html of [home, roadmap, tracker, missingPage]) {
    assert.ok(html.includes(link), `Missing or stale site icon link for ${file}`);
  }
}
const shareImage = new URL('og-go.png', SITE_URL).href;
assert.ok(home.includes(`property="og:image" content="${shareImage}"`), 'Open Graph image must use the public site URL');
assert.ok(home.includes(`name="twitter:image" content="${shareImage}"`), 'Social card image must use the public site URL');
for (const route of ['privacy', 'terms']) {
  const html = readFileSync(new URL(`../out/${route}/index.html`, import.meta.url), 'utf8');
  assert.ok(html.includes(`href="${SITE_URL}"`), `The ${route} page must link to the public site URL`);
  const chapters = [...html.matchAll(/<section id="([^"]+)"/g)].map(match => match[1]);
  assert.ok(chapters.length, `The ${route} page must have sections`);
  assert.equal(new Set(chapters).size, chapters.length, `Duplicate ${route} section id`);
  const links = [...html.matchAll(/<a href="#([^"]+)"/g)].map(match => match[1]).filter(id => id !== 'top');
  assert.deepEqual([...new Set(links)], chapters, `Check the ${route} contents against the section order`);
}
const siteWorkflow = readFileSync(new URL('../../.github/workflows/site-check.yml', import.meta.url), 'utf8');
for (const input of ['docs/reviews/roadmap-remaining-*/**', 'docs/plans/ROADMAP_REMAINING_*.md', 'docs/reviews/development-scope-*/**', 'docs/reviews/remaining-*/**', 'docs/reviews/progress-*/**', 'docs/reviews/diagnostic-threshold-*/**', 'docs/plans/glamsterdam/**']) {
  assert.ok(siteWorkflow.includes(`'${input}'`), `Site CI omits new evidence input ${input}`);
}
const pagesWorkflow = readFileSync(new URL('../../.github/workflows/deploy-pages.yml', import.meta.url), 'utf8');
for (const workflow of [siteWorkflow, pagesWorkflow]) {
  assert.match(workflow, /node-version: ['"]?22/);
  assert.match(workflow, /node --experimental-strip-types scripts\/check-export\.mjs/);
}
assert.ok(pagesWorkflow.includes(`echo '${SITE_HOST}' > out/CNAME`), 'The deployment CNAME must match the public site host');
console.log('Export claims, retained milestones, shared progress, evidence paths and tracker links verified.');

const eip7495Result = readRecord('docs/reviews/pr-159/RESULTS.json');
assert.equal(eip7495Result.passed, true);
assert.equal(eip7495Result.container_cases, 29);
assert.equal(eip7495Result.container_proofs, 1016);
assert.equal(eip7495Result.list_proofs, 487);
assert.equal(eip7495Result.mutation_controls_rejected, 7);
assert.equal(eip7495Result.captured_cl_state.fields, 46);
const containerPage = readFileSync(new URL('../out/eips/eip-7495/index.html', import.meta.url), 'utf8');
assert.ok(containerPage.includes('/blob/36b3e62d9f2b3f8f71db25980930ce9d37a5d6ba/docs/reviews/pr-159/RESULTS.json'));
assert.match(containerPage, /Immutable active-field layouts/);
assert.match(home, /All scheduled core entries have reviewed implementation evidence/);

// The native Group E review is identical on home and full roadmap. Activation
// gates remain visible rather than being folded into the historical percentage.
for (const [name,html] of [['home',home],['roadmap',roadmap]]) {
  assert.equal((html.match(/data-hegota-group-e="native-review"/g) ?? []).length,1, `${name}: duplicate/missing Group E progress`);
  for (const term of ['HGT-040–042','HGT-043–045','HGT-046','HGT-047','HGT-048','Specification gate','Informational EIP-8369','HGT-070/080','Omitted witness transport','53 required native consumers','capped uncompensated grant','LOCAL_POLICY_FIXES.md','last-submitted-view','frozen research model']) {
    assert.ok(html.includes(term), `${name}: missing Group E implementation/gate: ${term}`);
  }
}

// PR #173 facts remain tied to its tested merge and preserve public-release gates.
const hegota = readRecord('site/src/data/hegota-qualification.json');
const nativeQualification = readRecord(hegota.localRecord);
assert.equal(hegota.mergedPr, 173);
assert.equal(hegota.schemaVersion, 2);
assert.equal(hegota.publicComplete, false);
assert.equal(hegota.mergedTreeMatchesTestedTree, true);
for (const revision of [hegota.mergedRevision, hegota.qualifiedHead, hegota.testedRevision, hegota.qualifiedTree]) assert.match(revision, /^[a-f0-9]{40}$/);
assert.equal(new Set(hegota.checks.map(check => check.name)).size, 23);
assert.ok(hegota.checks.every(check => check.state === 'SUCCESS'));
assert.equal(hegota.native.namedPasses, nativeQualification.full_suite.named.pass);
assert.equal(hegota.native.optionalSkips, nativeQualification.full_suite.named.skip);
assert.equal(hegota.native.completedPackages, nativeQualification.full_suite.completed_packages);
assert.equal(hegota.native.requiredRacePasses, nativeQualification.required_race.named.pass);
assert.equal(hegota.native.requiredRaceSkips, 0);
assert.deepEqual(hegota.groups.map(group => group.id), ['A', 'B', 'C', 'D', 'E']);
for (const group of hegota.groups) assert.equal(group.consumers, nativeQualification.groups[group.id.toLowerCase()].required_consumers);
assert.deepEqual(hegota.profiles.map(profile => profile.id).sort(), ['heze', 'base', 'extensions', 'keyed', 'local-v1', 'pr12041', 'history'].sort());
assert.ok(hegota.profiles.every(profile => profile.result === 'pass'));
assert.equal(hegota.profiles.reduce((sum, profile) => sum + (profile.positive_cases ?? 0), 0), 58);
assert.equal(hegota.profiles.reduce((sum, profile) => sum + (profile.negative_cases ?? 0), 0), 51);
assert.equal(hegota.actualArtifactMutationsRejected, 88);
assert.equal(hegota.pqMeasurements.samples, hegota.pqMeasurements.directions.reduce((a,b) => a+b, 0));
assert.ok(hegota.pqMeasurements.directions.every(count => count >= 8));
assert.ok(hegota.pqMeasurements.transactionBytes <= 8192);
assert.equal(hegota.pqMeasurements.publicNetworkTailQualified, false);
assert.equal(hegota.history.envelopes, 2);
assert.ok(hegota.history.originalSlots.every(slot => slot < hegota.history.observerJoinSlot));
assert.equal(hegota.history.liveCatchupQualified, false);
assert.equal(hegota.proofs.requiredCases, 11);
assert.equal(hegota.proofs.requiredSkips, 0);
for (const [artifacts, profiles] of [[hegota.networkArtifacts, hegota.profiles.map(profile => profile.id)], [hegota.proofArtifacts, ['executor', 'stf', 'bridge-backend', 'native-vectors']]]) {
  assert.deepEqual(artifacts.map(artifact => artifact.profile).sort(), [...profiles].sort());
  assert.equal(new Set(artifacts.map(artifact => artifact.id)).size, profiles.length);
  for (const artifact of artifacts) assert.match(artifact.sha256, /^[a-f0-9]{64}$/);
}
const qualificationSection = html => html.match(/<aside[^>]*data-hegota-qualification="schema-2"[^>]*>(.*?)<\/aside>/s)?.[1];
assert.ok(qualificationSection(home));
assert.equal(qualificationSection(home), qualificationSection(roadmap), 'Home/roadmap Hegota facts diverged');
for (const html of [home, roadmap]) {
  const section = qualificationSection(html).replaceAll('<!-- -->', '');
  assert.equal((section.match(/data-hegota-group="/g) ?? []).length, hegota.groups.length);
  assert.equal((section.match(/data-hegota-profile="/g) ?? []).length, hegota.profiles.length);
  assert.equal((section.match(/data-hegota-gate="/g) ?? []).length, hegota.gates.length);
  for (const group of hegota.groups) {
    const summary = section.match(new RegExp(`<details data-hegota-group="${group.id}"[^>]*><summary>(.*?)</summary>`, 's'))?.[1];
    assert.ok(summary?.includes(group.title), `Missing group ${group.id} disclosure`);
    assert.ok(summary.includes(`<strong>${group.consumers}<`), `Wrong consumer count for ${group.id}`);
    assert.ok(section.includes(group.detail), `Missing group ${group.id} coverage`);
  }
  for (const profile of hegota.profiles) {
    const job = hegota.checks.find(check => check.name.endsWith(`(${profile.id})`) && check.link.includes(`/runs/${hegota.networkRun}/job/`));
    assert.ok(job && section.includes(`data-hegota-profile="${profile.id}"><a href="${job.link}"`), `Missing ${profile.id} job`);
  }
  for (const gate of hegota.gates) {
    assert.ok(section.includes(`<details data-hegota-gate="${gate.id}"`));
    assert.ok(section.includes(gate.title) && section.includes(gate.detail), `Missing ${gate.id} release boundary`);
  }
  assert.equal((section.match(/<details\b[^>]*\sopen\b/g) ?? []).length, 0, 'Hegota details should be opt-in');
  assert.equal((section.match(/<details data-hegota-task=/g) ?? []).length, 5);
  assert.match(section, /<details data-hegota-group="E"[^>]*><summary>.*?<\/summary>.*?<h4>Group E implementation detail<\/h4>/s);
  assert.match(section, /<details[^>]*data-hegota-evidence[^>]*><summary>.*?Test evidence.*?<\/summary>/s);
  for (const claim of ['7/7', '58 / 51', '88', '23/23', '24,380', '124 inventoried optional skips', '11 required producer/consumer cases', 'Public release gates remain open', 'Earlier schema-1 results', 'BeaconBlocksByHead']) assert.ok(section.includes(claim), `Missing source-qualified Hegota disclosure: ${claim}`);
  assert.ok(section.includes('data-hegota-release="blocked"'));
  for (const path of [hegota.localRecord, hegota.auditRecord, hegota.sourceRecord, hegota.testingGuide]) {
    assert.ok(existsSync(new URL(`../../${path}`, import.meta.url)));
    assert.ok(section.includes(`/blob/${hegota.mergedRevision}/${path}`));
  }
  for (const run of [hegota.networkRun, hegota.proofRun]) assert.ok(section.includes(`/actions/runs/${run}`));
}
for (const id of ['eip-7805', 'eip-8141']) {
  const entry = EIPS.find(entry => entry.id === id);
  assert.equal(entry.verificationRevision, hegota.mergedRevision);
  const page = readFileSync(new URL(`../out/eips/${id}/index.html`, import.meta.url), 'utf8');
  assert.ok(page.includes(`/blob/${hegota.mergedRevision}/${hegota.auditRecord}`));
  assert.match(page, /Merged PR #173/);
}
assert.doesNotMatch(framePage, /Keyed nonces in newer Geth experiments are a separate protocol variant/);
console.log('Merged Hegota A-E profiles, source identities, artifact inventory and open gates verified.');
const updateLink = roadmap.match(/<a href="#hegota-group-e"[^>]*>(.*?)<\/a>/s)?.[1];
assert.ok(updateLink?.replace(/<[^>]+>/g, '').includes('Hegotá A–E update'), 'Missing Hegotá A–E link');
assert.ok(roadmap.includes(hegota.reviewed));
