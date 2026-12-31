// Optional source review. Pass two upstream checkouts or unpacked archives.
// The normal site build and export tests remain offline.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { bloodProjects, source } from '../src/data/projects.ts';
import { bloodRecords } from '../src/data/bloodCatalogue.ts';
import { bloodEvidence } from '../src/data/bloodEvidence.ts';
import { bloodSamples, executionRun, consensusRun } from '../src/data/bloodRuns.ts';

const [, , el, cl] = process.argv;
assert.ok(el && cl, 'Pass the eth-blood and eth-cl-blood source directories, in that order.');
const roots = { 'eth-blood': el, 'eth-cl-blood': cl };
const checked = new Set();

function review(project, url) {
  const { id, repo, revision } = project;
  assert.ok(url === repo || url.startsWith(repo + '#') || url.startsWith(repo + '/blob/'), url);
  const { pathname, hash } = new URL(url);
  const [, ref, file] = pathname.match(/\/blob\/([^/]+)\/(.+)$/) ?? [null, 'main', 'README.md'];
  const pin = ref === 'main' ? revision : ref;
  const root = roots[id];
  let text;
  if (existsSync(join(root, '.git'))) {
    text = execFileSync('git', ['-C', root, 'show', pin + ':' + file], { encoding: 'utf8' });
  } else {
    assert.equal(pin, revision, 'Use a Git checkout for reports at different revisions.');
    text = readFileSync(join(root, file), 'utf8');
  }
  if (hash.startsWith('#L')) {
    const [, first, last = first] = hash.match(/^#L(\d+)(?:-L(\d+))?$/) ?? [];
    const lines = text.trimEnd().split('\n');
    assert.ok(+first > 0 && +first <= +last && +last <= lines.length, url);
    assert.ok(lines.slice(first - 1, last).join('').trim(), url);
  } else if (hash) {
    const headings = [...text.matchAll(/^#+ (.+)$/gm)].map(([, title]) =>
      '#' + title.toLowerCase().replace(/[^a-z0-9 -]/g, '').replaceAll(' ', '-'));
    assert.ok(headings.includes(hash), url);
  }
  checked.add(url);
  return text;
}

for (const p of bloodProjects) {
  const readme = review(p, p.repo);
  assert.ok(readme.includes(p.commands.join('\n')), 'Build commands changed for ' + p.id);
  for (const link of [p.docs, p.build, p.capabilities, p.limitations, p.tests, p.license]) review(p, link);
  for (const r of bloodRecords.filter(r => r.project === p.id)) review(p, source(p.id, r.path));
  for (const r of bloodEvidence.filter(r => r.project === p.id)) {
    review(p, r.source);
    for (const [, link] of r.more ?? []) review(p, link);
  }
  for (const s of bloodSamples.filter(s => s.run.project === p.id)) {
    review(p, source(p.id, s.runner, s.run.revision));
  }
}

function results(run) {
  const text = review(bloodProjects.find(p => p.id === run.project), run.source);
  const section = text.split('## Results\n')[1].split('\n## ')[0];
  assert.ok(section.includes(run.version));
  return section;
}
const number = cell => Number(cell.replaceAll(',', ''));
const amsterdam = results(executionRun).split('| Form | Before | Amsterdam |')[1].split('\n\n')[0];
const cases = [...amsterdam.matchAll(/\| ([\d,]+) \|$/gm)].map(m => number(m[1]));
assert.equal(cases.length, 5);
assert.equal(cases.reduce((sum, n) => sum + n, 0), executionRun.count);

const report = results(consensusRun);
const presets = report.split('| **Together**')[0];
const suites = [...presets.matchAll(/^[|][^|]+\| ([\d,]+) \| ([\d,]+) \|/gm)];
const vectors = suites.reduce((sum, [, minimal, mainnet]) => sum + number(minimal) + number(mainnet), 0);
const libraries = report.split('| Library | Passed |')[1].split('\n\n')[0];
const counts = [...libraries.matchAll(/^\| (.+?) \| ([\d,]+) \|$/gm)];
assert.equal(vectors + counts.reduce((sum, [, , n]) => sum + number(n), 0), consensusRun.count);
for (const [id, name] of [[3076, 'Slashing protection'], [4881, 'Deposit tree']]) {
  const row = counts.find(([, label]) => label === name);
  assert.equal(number(row[2]), bloodSamples.find(s => s.number === id && s.run === consensusRun).count);
}
console.log(`Verified ${checked.size} source links, build commands, both suite totals and individual EIP counts.`);
