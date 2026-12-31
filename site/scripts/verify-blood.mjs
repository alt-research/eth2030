// Optional source review. Pass two upstream checkouts or unpacked archives.
// The normal site build and export tests remain offline.
import assert from 'node:assert/strict';
import { reviewSources } from './verify-client-sources.mjs';
import { bloodProjects } from '../src/data/projects.ts';
import { bloodRecords } from '../src/data/bloodCatalogue.ts';
import { bloodEvidence } from '../src/data/bloodEvidence.ts';
import { bloodSamples, executionRun, consensusRun } from '../src/data/bloodRuns.ts';

const [, , el, cl] = process.argv;
assert.ok(el && cl, 'Pass the eth-blood and eth-cl-blood source directories, in that order.');
const roots = { 'eth-blood': el, 'eth-cl-blood': cl };
const { checked, review } = reviewSources(roots, bloodProjects, bloodRecords, bloodEvidence, bloodSamples);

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
