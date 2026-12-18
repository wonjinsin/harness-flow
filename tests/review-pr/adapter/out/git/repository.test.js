'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { buildFixture } = require('../../../fixture');
const { remoteFor, createGitRepository } = require('../../../../../skills/review-pr/scripts/adapter/out/git/repository');

function fixtureRepository(t) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'review-pr-test-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const fixture = buildFixture(path.join(root, 'fixture'));
  const pr = { number: 1, head: fixture.headSha, baseRef: 'main', owner: 'acme', repo: 'shop' };
  return { root, fixture, pr, repository: createGitRepository({ root: fixture.work }) };
}

describe('git repository', () => {
  it('remote: picks the remote that hosts the PR repository, else origin', () => {
    const listing = [
      'origin\tgit@github.com:me/shop.git (fetch)',
      'origin\tgit@github.com:me/shop.git (push)',
      'upstream\thttps://github.com/Acme/shop.git (fetch)',
      'upstream\thttps://github.com/Acme/shop.git (push)',
    ].join('\n');
    assert.equal(remoteFor(listing, 'acme', 'shop'), 'upstream');
    assert.equal(remoteFor(listing, 'me', 'shop'), 'origin');
    assert.equal(remoteFor('origin\t/tmp/origin.git (fetch)\n', 'acme', 'shop'), 'origin');
  });

  it('fetch: returns the base branch tip of the pull request', (t) => {
    const { fixture, pr, repository } = fixtureRepository(t);
    assert.deepEqual(repository.fetchPullRequest(pr), { base: fixture.baseSha });
  });

  it('fetch: a head the remote does not have is not found', (t) => {
    const { pr, repository } = fixtureRepository(t);
    assert.throws(() => repository.fetchPullRequest({ ...pr, head: 'd'.repeat(40) }), {
      kind: 'not_found', code: 'pr_head_missing',
      message: 'PR head ddddddd is not in remote "origin"; run from a checkout of acme/shop',
    });
  });

  it('commits: names unknown commits as null and answers ancestry', (t) => {
    const { fixture, repository } = fixtureRepository(t);
    assert.equal(repository.resolveCommit('d'.repeat(40)), null);
    assert.equal(repository.resolveCommit(fixture.headSha.slice(0, 12)), fixture.headSha);
    assert.equal(repository.isAncestor(fixture.baseSha, fixture.headSha), true);
    assert.equal(repository.isAncestor(fixture.headSha, fixture.baseSha), false);
    assert.equal(repository.mergeBase(fixture.baseSha, fixture.headSha), fixture.baseSha);
  });

  it('export: copies files without .git or links, and docs holds only Markdown', (t) => {
    const { root, fixture, repository } = fixtureRepository(t);
    const tree = path.join(root, 'tree');
    const docs = path.join(root, 'docs');
    repository.exportCommit(fixture.headSha, tree);
    const listed = repository.exportDocs(fixture.baseSha, docs);
    assert.equal(fs.existsSync(path.join(tree, '.git')), false);
    assert.equal(fs.existsSync(path.join(tree, 'store', 'link-out')), false);
    assert.ok(fs.existsSync(path.join(tree, 'store')));
    assert.ok(listed.length > 0 && listed.every((file) => file.endsWith('.md')));
    assert.ok(!listed.includes('escape.md'));
  });
});
