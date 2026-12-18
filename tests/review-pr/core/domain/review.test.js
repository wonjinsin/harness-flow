'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const {
  acceptReview, applySeverity, verdictOf, attentionOf,
} = require('../../../../skills/review-pr/scripts/core/domain/review');
const { withFinding, withAttention } = require('../../review-samples');

describe('review', () => {
  it('verdict: says who moves next, and a high attention score outranks suggestions', () => {
    const verdict = (attention, ...severities) => verdictOf(severities.map((severity) => ({ severity })), attention);
    assert.equal(verdict(3), 'green');
    assert.equal(verdict(3, 'minor', 'minor'), 'green');
    assert.equal(verdict(3, 'minor', 'suggestion'), 'orange');
    assert.equal(verdict(4), 'human');
    assert.equal(verdict(4, 'suggestion'), 'human');
    assert.equal(verdict(5, 'suggestion', 'blocking'), 'red');
  });

  it('attention: a change over 400 lines or 20 files adds one point, up to five', () => {
    const file = (added, deleted = 0) => ({ path: 'a.js', added, deleted, binary: false });
    const files = (count) => Array.from({ length: count }, () => file(1));
    assert.deepEqual(attentionOf(3, [file(250, 150), file(0)]), { score: 3, files: 2, added: 250, deleted: 150 });
    assert.equal(attentionOf(3, [file(250, 151)]).score, 4);
    assert.equal(attentionOf(1, files(20)).score, 1);
    assert.equal(attentionOf(1, files(21)).score, 2);
    assert.equal(attentionOf(5, files(21)).score, 5);
  });

  it('reviewer output: rejects values that would leave a hole in the comment', () => {
    for (const [broken, field] of [
      [withFinding({ line: 0 }), 'findings[0].line'],
      [withAttention({ area: 'none' }), 'attention.area'],
      [withAttention({ evidence: '' }), 'attention.evidence'],
      [withAttention({ impact: 5, check: ' ' }), 'attention.check'],
    ]) {
      assert.throws(() => acceptReview(broken), {
        kind: 'internal', code: 'review_invalid', message: `Reviewer returned an invalid review: ${field}`,
      });
    }
    const calm = withAttention({ impact: 3, area: 'none', evidence: '', check: '' });
    assert.deepEqual(acceptReview(calm).attention, calm.attention);
  });

  it('accept: names each rule file by its kind and leaves the given review as it was', () => {
    const given = withFinding({ rule_file: '.claude/rules/payments.md' });
    assert.equal(acceptReview(given).findings[0].rule_file, '.claude/rules');
    assert.equal(given.findings[0].rule_file, '.claude/rules/payments.md');
  });

  it('severity: a failure scenario or a base-branch REVIEW.md rule is the only way to block', () => {
    const settle = (change, reviewMdOnBase = true) => {
      const [finding] = applySeverity(withFinding(change), { reviewMdOnBase }).findings;
      return [finding.row, finding.severity];
    };
    const noScenario = { failure_scenario: '' };
    assert.deepEqual(settle({ row: 'tests', severity: 'minor', rule_file: 'none' }), ['spec', 'blocking']);
    assert.deepEqual(settle({ ...noScenario, rule_file: 'none' }), ['spec', 'suggestion']);
    assert.deepEqual(settle({ ...noScenario, failure_scenario: ' \n', rule_file: 'none' }), ['spec', 'suggestion']);
    assert.deepEqual(settle({ ...noScenario, row: 'tests' }), ['tests', 'blocking']);
    assert.deepEqual(settle({ ...noScenario, row: 'structure' }, false), ['structure', 'suggestion']);
    assert.deepEqual(settle({ ...noScenario, row: 'checklist', rule_file: 'CLAUDE.md' }), ['checklist', 'suggestion']);
    assert.deepEqual(settle({ ...noScenario, row: 'structure', severity: 'minor' }), ['structure', 'minor']);
  });
});
