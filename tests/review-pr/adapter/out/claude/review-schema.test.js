'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { REVIEW_SCHEMA, parseReview } = require('../../../../../skills/review-pr/scripts/adapter/out/claude/review-schema');
const { REVIEW, withFinding, withAttention } = require('../../../review-samples');

describe('review schema', () => {
  it('reviewer output: accepts the review schema and normalizes the case of allowed values', () => {
    assert.deepEqual(parseReview(REVIEW), REVIEW);
    const shouted = {
      ...withFinding({ row: 'Spec', severity: 'BLOCKING', rule_file: 'review.md' }),
      attention: { ...REVIEW.attention, area: 'Money' },
    };
    const review = parseReview(shouted);
    assert.deepEqual(review.findings, REVIEW.findings);
    assert.equal(review.attention.area, 'money');
  });

  it('reviewer output: takes any spelling of a rule file, so one path cannot cost a second review', () => {
    assert.equal(REVIEW_SCHEMA.properties.findings.items.properties.rule_file.enum, undefined);
    for (const [written, shown] of [
      ['.claude/rules/payments.md', '.claude/rules'],
      ['.claude/rules/CLAUDE.md', '.claude/rules'],
      ['store/CLAUDE.md', 'CLAUDE.md'],
      ['.claude/CLAUDE.md', 'CLAUDE.md'],
      ['REVIEW.md R-01', 'REVIEW.md'],
      ['agents.md', 'AGENTS.md'],
      ['none', 'none'],
      ['', 'none'],
      ['README.md', 'none'],
      ['docs/PREVIEW.md', 'none'],
    ]) {
      assert.equal(parseReview(withFinding({ rule_file: written })).findings[0].rule_file, shown, written);
    }
  });

  it('reviewer output: names the field that breaks the schema', () => {
    const { summary, ...noSummary } = REVIEW;
    const { checklist, ...threeReasons } = REVIEW.row_reasons;
    for (const [broken, field] of [
      [null, 'review'],
      [[], 'review'],
      [noSummary, 'summary'],
      [{ ...REVIEW, verdict: 'green' }, 'verdict'],
      [{ ...REVIEW, findings: 'none' }, 'findings'],
      [{ ...REVIEW, row_reasons: threeReasons }, 'row_reasons.checklist'],
      [{ ...REVIEW, rules_read: [1] }, 'rules_read[0]'],
      [withFinding({ severity: 'approve' }), 'findings[0].severity'],
      [withFinding({ row: 'attention' }), 'findings[0].row'],
      [withFinding({ rule_file: 1 }), 'findings[0].rule_file'],
      [withFinding({ line: 1.5 }), 'findings[0].line'],
      [withAttention({ impact: 6 }), 'attention.impact'],
      [withAttention({ impact: '4' }), 'attention.impact'],
    ]) {
      assert.throws(() => parseReview(broken), {
        kind: 'internal', code: 'review_invalid', message: `Reviewer returned an invalid review: ${field}`,
      });
    }
  });
});
