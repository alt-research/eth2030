import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { source } from '../src/data/projects.ts';

// Use a pinned Git tree or a local archive of the reviewed revision.
export function reviewSources(roots, projects, records, evidence, samples) {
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

  for (const p of projects) {
    const readme = review(p, p.repo);
    assert.ok(readme.includes(p.commands.join('\n')), 'Build commands changed for ' + p.id);
    for (const link of [p.docs, p.build, p.capabilities, p.limitations, p.tests, p.license].filter(Boolean)) review(p, link);
    for (const r of records.filter(r => r.project === p.id)) {
      review(p, source(p.id, r.path));
      if (r.supporting) review(p, source(p.id, r.supporting));
    }
    for (const r of evidence.filter(r => r.project === p.id)) {
      review(p, r.source);
      for (const [, link] of r.more ?? []) review(p, link);
    }
    for (const s of samples.filter(s => s.run.project === p.id)) {
      review(p, s.run.source);
      review(p, source(p.id, s.runner, s.run.revision));
    }
  }

  return { checked, review };
}
