// Run with both upstream checkouts or archives. This script never fetches data.
import assert from 'node:assert/strict';
import { reviewSources } from './verify-client-sources.mjs';
import { cppProjects, owner, source } from '../src/data/projects.ts';
import { cppRecords } from '../src/data/cppCatalogue.ts';
import { cppEvidence } from '../src/data/cppEvidence.ts';
import { cppSamples, executionRun, consensusRun } from '../src/data/cppRuns.ts';

const [, , el, cl] = process.argv;
assert.ok(el && cl, 'Pass the eth-cpp and eth-cl-cpp source directories, in that order.');
const roots = { 'eth-cpp': el, 'eth-cl-cpp': cl };
const { checked, review } = reviewSources(roots, cppProjects, cppRecords, cppEvidence, cppSamples);
const report = id => cppEvidence.find(r => r.id === id);
const read = run => review(owner(run.project), run.source);
const doc = (run, file) => review(owner(run.project), source(run.project, 'docs/' + file, run.revision));
const sample = number => cppSamples.find(s => s.number === number);
const sum = values => values.reduce((a, b) => a + b, 0);
const number = cell => Number(cell.replaceAll(',', ''));
function checkNumbers(run, values) {
  const text = [run.result, run.environment, run.limit].join(' ');
  const numbers = [...text.matchAll(/[\d,]*\d+/g)].map(([n]) => number(n));
  for (const value of values) assert.ok(numbers.includes(value), run.id + ' missing ' + value);
}

// Cross-check the release breakdown against both builds. The separate
// Engine reruns overlap these rows and cannot be added to the total.
const linux = JSON.parse(read(executionRun));
assert.equal(linux.source, executionRun.build);
assert.equal(linux.dateUTC, executionRun.date);
const table = doc(executionRun, 'conformance.md').split('| Fixture format |')[1].split('| **Passed**')[0];
const rows = [...table.matchAll(/^\| [^|]+ \| ([\d,]+) \| ([\d,]+) \|$/gm)];
assert.equal(rows.length, 7);
const counts = [1, 2].map(column => sum(rows.map(row => number(row[column]))));
assert.deepEqual(counts, Object.values(executionRun.releases));
for (const build of [linux.builds.native, linux.builds.levm]) {
  assert.deepEqual(build.executionPassed, executionRun.releases);
  assert.equal(build.executionAndStrictFailed + build.executionAndStrictSkipped, 0);
  const { failed, passed } = build.besuJWT.target;
  checkNumbers(report('execution-tests'), [...counts, sum(counts), failed, failed + passed]);
}
const frames = sample(8141);
const cells = read(frames.run).match(/^\| 8141 \| (.+) \|$/m)[1].split(' | ').map(number);
assert.equal(cells.pop(), frames.count);
assert.equal(sum(cells), frames.count);

// Hosts are independent runs of the same fixtures. Ignore the separate audit.
assert.ok(read(consensusRun).includes('v1.7.3'));
for (const arch of ['arm64', 'x86_64']) {
  const log = doc(consensusRun, 'results/conformance-' + arch + '.txt');
  const totals = [...log.matchAll(/^(\d+) passed, 0 failed$/gm)].map(m => +m[1]);
  const { release, supplemental } = consensusRun;
  assert.equal(sum(totals.slice(0, 4)), release);
  assert.deepEqual(totals.slice(4, 7), [release, supplemental, release + supplemental]);
  const extra = [...log.matchAll(/^(.+) (\d+) of (\d+)$/gm)];
  for (const [, , passed, total] of extra) assert.equal(passed, total);
  assert.equal(sum(extra.map(m => +m[2])), supplemental);
  for (const [id, name] of [[3076, 'Slashing interchange'], [4881, 'Deposit snapshots']]) {
    assert.equal(+extra.find(m => m[1] === name)[2], sample(id).count);
  }
}

const hegota = report('hegota-pair');
const ranges = doc(hegota, 'results/hegota-1-paired.jsonl').trim().split('\n').map(line => JSON.parse(line));
let end = 0;
for (const row of ranges) {
  assert.equal(row.start, end);
  assert.ok(row.end > end);
  end = row.end;
}
assert.equal(new Set(ranges.map(r => r.el)).size, 1);
assert.equal(new Set(ranges.map(r => r.cl)).size, 8);
checkNumbers(hegota, [ranges.length, end, ...['blocks', 'columns', 'cell_proofs'].map(k => sum(ranges.map(r => r[k])))]);

const orb = report('orb-pair');
const paired = [14816, 14822, 14848, 14880, 14912, 14976, 15232].map(slot =>
  JSON.parse(doc(orb, 'results/orb-' + slot + '-native.json')));
end = 14784;
for (const row of paired) {
  assert.equal(row.anchor, end);
  assert.ok(row.public_execution_match && row.execution_checked && row.public_header_match);
  end = row.end;
}
checkNumbers(orb, [paired[0].anchor, end, +paired.at(-1).labels_after_restart.latest[0],
  ...['blocks', 'verified_columns'].map(k => sum(paired.map(r => +r.result[k][0])))]);

const execution = report('orb-execution');
const continuation = JSON.parse(doc(execution, 'orbit-continuation-18438.json'));
const finality = JSON.parse(doc(execution, 'orbit-finality-18438.json'));
assert.deepEqual(finality.head, continuation.latest);
assert.ok(finality.beaconFinalized && !finality.executionOptimistic);
checkNumbers(execution, [continuation.blocksAfterGenesis, continuation.transactions, finality.slot]);

const archive = report('mainnet-history');
const { checkpoint, reopened, reopenedStateAudit } = JSON.parse(read(archive));
assert.equal(checkpoint.number, reopened.number);
assert.equal(checkpoint.stateRoot, reopenedStateAudit.stateRoot);
checkNumbers(archive, [checkpoint.number]);
const witnesses = report('mainnet-witnesses');
const record = JSON.parse(doc(witnesses, 'results/mainnet-15985728-witness.json'));
assert.equal(record.engine_synced, false);
assert.equal(record.witness_replayed, true);
checkNumbers(witnesses, [record.blocks, record.transactions, record.first, record.last]);
console.log(`Verified ${checked.size} C++ links, build commands, both suites, EIP counts and replay totals.`);
