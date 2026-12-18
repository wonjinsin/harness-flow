'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { ruleFiles } = require('../../../../skills/review-pr/scripts/core/domain/rule-files');

describe('rule files', () => {
  it('rule files: root rule docs, every .claude/rules file, and CLAUDE.md or AGENTS.md above a changed file', () => {
    const docs = [
      'AGENTS.md', 'CLAUDE.md', 'README.md', 'REVIEW.md', '.claude/CLAUDE.md', '.claude/rules/go/style.md',
      'docs/guide.md', 'pkg/CLAUDE.md', 'pkg/api/AGENTS.md', 'pkg/api/CLAUDE.md', 'pkg/web/CLAUDE.md',
    ];
    assert.deepEqual(ruleFiles(docs, ['pkg/api/handler.go', 'README.md']), [
      '.claude/CLAUDE.md', '.claude/rules/go/style.md', 'AGENTS.md', 'CLAUDE.md', 'REVIEW.md',
      'pkg/CLAUDE.md', 'pkg/api/AGENTS.md', 'pkg/api/CLAUDE.md',
    ]);
    assert.deepEqual(ruleFiles(['README.md', 'docs/CONTRIBUTING.md'], ['a.js']), []);
  });
});
