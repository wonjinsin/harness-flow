'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { writeFakeGh, readLog, PR } = require('../../../fixture');
const { createPullRequests } = require('../../../../../skills/review-pr/scripts/adapter/out/github/pull-requests');

const HEAD = 'a'.repeat(40);

// Puts a fake gh first on PATH for this test only.
function withFakeGh(t, pr = PR) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'review-pr-test-'));
  const bin = path.join(root, 'bin');
  const savedPath = process.env.PATH;
  t.after(() => {
    process.env.PATH = savedPath;
    fs.rmSync(root, { recursive: true, force: true });
  });
  writeFakeGh(bin, { pr, baseSha: 'b'.repeat(40), origin: root, headSha: HEAD });
  process.env.PATH = `${bin}${path.delimiter}${savedPath}`;
  return { pullRequests: createPullRequests({ root }), calls: () => readLog(path.join(bin, 'gh.log.jsonl')), bin };
}

describe('GitHub pull requests', () => {
  it('read: maps the pull request into the fields a review needs', (t) => {
    const { pullRequests, calls } = withFakeGh(t);
    assert.deepEqual(pullRequests.read({ number: 1, owner: 'acme', repo: 'shop' }), {
      number: 1, url: PR.url, head: HEAD, baseRef: 'main', title: PR.title, body: PR.body, owner: 'acme', repo: 'shop',
    });
    pullRequests.read({ number: 1 });
    assert.deepEqual(calls().map((call) => call.args), [
      ['api', 'repos/acme/shop/pulls/1'], ['api', 'repos/{owner}/{repo}/pulls/1'],
    ]);
  });

  it('read: a pull request without a GitHub URL is unexpected', (t) => {
    const { pullRequests } = withFakeGh(t, { ...PR, url: 'https://example.com/acme/shop/pull/1' });
    assert.throws(() => pullRequests.read({ number: 1 }), {
      kind: 'internal', code: 'pr_unexpected', message: 'GitHub returned an unexpected pull request',
    });
  });

  it('read: output that is not JSON is unexpected and keeps the parse error as cause', (t) => {
    const { pullRequests, bin } = withFakeGh(t);
    fs.writeFileSync(path.join(bin, 'gh'), "#!/bin/sh\necho '<html>rate limited</html>'\n");
    assert.throws(() => pullRequests.read({ number: 1 }), (error) =>
      error.kind === 'internal' && error.code === 'pr_unexpected'
      && error.message === 'GitHub returned an unexpected pull request' && error.cause instanceof SyntaxError);
  });

  it('comment: sends the body on stdin and returns the comment URL', (t) => {
    const { pullRequests, calls } = withFakeGh(t);
    assert.equal(pullRequests.comment(PR.url, '## review\n'), `${PR.url}#issuecomment-1`);
    const [call] = calls();
    assert.deepEqual(call.args, ['pr', 'comment', PR.url, '--body-file', '-']);
    assert.equal(call.body, '## review\n');
  });
});
