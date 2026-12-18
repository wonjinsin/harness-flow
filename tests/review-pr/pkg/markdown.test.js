'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { codeSpan } = require('../../../skills/review-pr/scripts/pkg/markdown');

describe('markdown', () => {
  it('code span: one line, with backticks that cannot close the span', () => {
    assert.equal(codeSpan('a\n  `b`\tc '), "`a 'b' c`");
  });

  it('code span: long text is cut at the limit with an ellipsis', () => {
    assert.equal(codeSpan('abcdef', 3), '`abc…`');
  });

  it('code span: empty or missing text still renders a span', () => {
    assert.equal(codeSpan(''), '` `');
    assert.equal(codeSpan(null), '` `');
  });
});
