import assert from 'node:assert/strict';
import test from 'node:test';
import qualification from '../src/data/hegota-qualification.json' with { type: 'json' };
import { devnetJob } from '../src/lib/devnetProfiles.ts';

test('every verified profile links to a distinct job in the recorded network run', () => {
  const { profiles, checks, networkRun } = qualification;
  const jobs = profiles.map(({ id }) => devnetJob(checks, networkRun, id));
  assert.ok(jobs.every((link) => link?.includes(`/actions/runs/${networkRun}/job/`)));
  assert.equal(new Set(jobs).size, profiles.length);
});

test('unverified or similarly named jobs do not stand in for a passing profile', () => {
  const check = {
    name: 'Test (base)',
    link: 'https://github.com/org/project/actions/runs/12/job/3',
    state: 'SUCCESS',
  };
  assert.equal(devnetJob([check], 1, 'base'), undefined);
  assert.equal(devnetJob([check], 12, 'ase'), undefined);
  assert.equal(devnetJob([{ ...check, state: 'FAILURE' }], 12, 'base'), undefined);
  assert.equal(devnetJob([check], 12, 'base'), check.link);
});
