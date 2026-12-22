import assert from 'node:assert/strict';
import test from 'node:test';
import { copyCommand } from '../src/lib/copyCommand.ts';

test('copy reports success only after the exact command reaches the clipboard', async (t) => {
  const write = Promise.withResolvers();
  const writeText = t.mock.fn(() => write.promise);
  t.mock.getter(globalThis, 'navigator', () => ({ clipboard: { writeText } }));
  const command = 'cd eth2030/pkg && go build ./... && go test ./...';
  const result = copyCommand(command);
  assert.deepEqual(writeText.mock.calls[0].arguments, [command]);
  assert.equal(await Promise.race([result, 'pending']), 'pending');
  write.resolve();
  assert.equal(await result, true);
});

test('denied clipboard access keeps the manual copy fallback', async (t) => {
  const writeText = async () => { throw new Error('Permission denied'); };
  t.mock.getter(globalThis, 'navigator', () => ({ clipboard: { writeText } }));
  assert.equal(await copyCommand('go build ./...'), false);
});

test('an unavailable clipboard keeps the manual copy fallback', async (t) => {
  t.mock.getter(globalThis, 'navigator', () => ({}));
  assert.equal(await copyCommand('go build ./...'), false);
});
