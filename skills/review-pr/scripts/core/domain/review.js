'use strict';
// What a review means: which findings may block, who moves next, and whether a review is complete
// enough to render. Pure: no I/O, no schema, no rendering.

const { fail } = require('../../pkg/app-error');
const { ruleFileOf } = require('./rule-files');

function reviewInvalid(field) {
  return fail('internal', 'review_invalid', `Reviewer returned an invalid review: ${field || 'review'}`);
}

// Rejects values that would leave a hole in the comment; returns a new review with each rule file
// named by its kind.
function acceptReview(fields) {
  const findings = fields.findings.map((finding) => ({ ...finding, rule_file: ruleFileOf(finding.rule_file) }));
  findings.forEach((finding, index) => {
    if (finding.line < 1) throw reviewInvalid(`findings[${index}].line`);
  });
  const { attention } = fields;
  if (attention.impact >= 4) {
    if (attention.area === 'none') throw reviewInvalid('attention.area');
    for (const field of ['evidence', 'check']) if (!attention[field].trim()) throw reviewInvalid(`attention.${field}`);
  }
  return { ...fields, findings };
}

// Blocking takes a failure scenario or a rule in the base branch's REVIEW.md, whatever the reviewer chose.
function applySeverity(review, { reviewMdOnBase }) {
  const findings = review.findings.map((finding) => {
    if (finding.failure_scenario.trim()) return { ...finding, row: 'spec', severity: 'blocking' };
    const mayBlock = reviewMdOnBase && finding.rule_file === 'REVIEW.md';
    return finding.severity === 'blocking' && !mayBlock ? { ...finding, severity: 'suggestion' } : finding;
  });
  return { ...review, findings };
}

function verdictOf(findings, attentionScore) {
  if (findings.some((finding) => finding.severity === 'blocking')) return 'red';
  if (attentionScore >= 4) return 'human';
  if (findings.some((finding) => finding.severity === 'suggestion')) return 'orange';
  return 'green';
}

function attentionOf(impact, changed) {
  const sum = (key) => changed.reduce((total, file) => total + file[key], 0);
  const added = sum('added');
  const deleted = sum('deleted');
  const large = added + deleted > 400 || changed.length > 20;
  return { score: Math.min(5, impact + (large ? 1 : 0)), files: changed.length, added, deleted };
}

module.exports = { reviewInvalid, acceptReview, applySeverity, verdictOf, attentionOf };
