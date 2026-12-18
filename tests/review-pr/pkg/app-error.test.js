'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { AppError, fail, wrap } = require('../../../skills/review-pr/scripts/pkg/app-error');

describe('app error', () => {
  it('carries kind, code and message', () => {
    const error = fail('conflict', 'pr_head_moved', 'PR #7 head moved');
    assert.ok(error instanceof AppError);
    assert.ok(error instanceof Error);
    assert.equal(error.kind, 'conflict');
    assert.equal(error.code, 'pr_head_moved');
    assert.equal(error.message, 'PR #7 head moved');
    assert.equal(error.cause, undefined);
  });

  it('keeps the cause out of the message', () => {
    const cause = new Error('spawn gh ENOENT');
    const error = wrap(cause, 'unavailable', 'command_unavailable', 'could not run gh');
    assert.equal(error.cause, cause);
    assert.equal(error.message, 'could not run gh');
  });

  it('rejects an unknown kind', () => {
    assert.throws(() => fail('teapot', 'x', 'y'), TypeError);
  });
});
