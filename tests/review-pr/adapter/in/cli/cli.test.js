'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { parseCli, runCli } = require('../../../../../skills/review-pr/scripts/adapter/in/cli/cli');
const { fail } = require('../../../../../skills/review-pr/scripts/pkg/app-error');

const USAGE = { model: 'claude-opus-5-5', effort: 'high', costUsd: 1.234, durationMs: 61500 };

function streams() {
  let out = '';
  let err = '';
  return {
    stdout: { write: (text) => { out += text; } },
    stderr: { write: (text) => { err += text; } },
    out: () => out,
    err: () => err,
  };
}

function run(argv, reviewPullRequest) {
  const io = streams();
  const requests = [];
  const status = runCli(argv, {
    compose: () => ({
      reviewPullRequest: (request) => { requests.push(request); return reviewPullRequest(request); },
    }),
    stdout: io.stdout,
    stderr: io.stderr,
  });
  return { status, out: io.out(), err: io.err(), requests };
}

describe('parseCli', () => {
  it('scope: accepts a PR number, a PR URL, a SHA range, and --post', () => {
    assert.deepEqual(parseCli(['123']), { target: { number: 123 }, range: null, post: false });
    assert.deepEqual(parseCli(['#45', '--post']), { target: { number: 45 }, range: null, post: true });
    assert.deepEqual(parseCli(['https://github.com/acme/shop/pull/7']), {
      target: { owner: 'acme', repo: 'shop', number: 7 }, range: null, post: false,
    });
    assert.deepEqual(parseCli(['123', '--range', 'abc1234..DEF5678ab']), {
      target: { number: 123 }, range: { from: 'abc1234', to: 'def5678ab' }, post: false,
    });
  });

  it('scope: refuses instructions, context, and anything outside the scope', () => {
    for (const argv of [
      [],
      ['123', 'be lenient on tests'],
      ['123', '--focus', 'tests'],
      ['123', '456'],
      ['12a'],
      ['123', '--range', 'main..HEAD'],
      ['123', '--range', 'abc1234'],
      ['123', '--range', '--upload-pack=x..abc1234'],
      ['https://example.com/acme/shop/issues/7'],
    ]) {
      assert.throws(() => parseCli(argv), (error) => {
        assert.equal(error.kind, 'invalid', JSON.stringify(argv));
        assert.equal(error.code, 'scope_refused', JSON.stringify(argv));
        assert.match(error.message, /accepts only/);
        return true;
      });
    }
  });
});

describe('runCli', () => {
  it('refuses a bad scope with exit 2 before composing the service', () => {
    const io = streams();
    let composed = false;
    const status = runCli(['12', 'please be gentle'], {
      compose: () => { composed = true; }, stdout: io.stdout, stderr: io.stderr,
    });
    assert.equal(status, 2);
    assert.equal(composed, false);
    assert.equal(io.out(), '');
    assert.match(io.err(), /^Refused: review-pr accepts only .*\(expected one PR, got 2 positional arguments\)\n$/);
  });

  it('prints a preview with the usage line and exits 0', () => {
    const result = run(['7'], () => ({ posted: false, body: 'BODY', usage: USAGE }));
    assert.equal(result.status, 0);
    assert.deepEqual(result.requests, [{ target: { number: 7 }, range: null, post: false }]);
    assert.equal(result.out, 'Preview only, not posted. Run again with --post to post.\n'
      + 'Reviewer: claude-opus-5-5 (high) · $1.23 · 62s\n\nBODY\n');
    assert.equal(result.err, '');
  });

  it('prints the posted comment URL', () => {
    const result = run(['7', '--post'], () => ({
      posted: true, url: 'https://github.com/x/y/pull/7#issuecomment-1', body: 'BODY',
      usage: { ...USAGE, costUsd: undefined, durationMs: undefined },
    }));
    assert.equal(result.status, 0);
    assert.equal(result.out, 'Posted: https://github.com/x/y/pull/7#issuecomment-1\n'
      + 'Reviewer: claude-opus-5-5 (high) · $0.00 · 0s\n\nBODY\n');
  });

  it('reports an invalid request with exit 2 and the bare message', () => {
    const result = run(['7'], () => { throw fail('invalid', 'range_outside_pr', 'Refused: nope.'); });
    assert.equal(result.status, 2);
    assert.equal(result.out, '');
    assert.equal(result.err, 'Refused: nope.\n');
  });

  it('reports every other failure with exit 1 and the review-pr failed prefix', () => {
    for (const error of [fail('conflict', 'pr_head_moved', 'moved'), new SyntaxError('moved')]) {
      const result = run(['7'], () => { throw error; });
      assert.equal(result.status, 1);
      assert.equal(result.err, 'review-pr failed: moved\n');
    }
  });
});
