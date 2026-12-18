'use strict';
// The reviewer's structured output: the JSON schema sent to claude and the parse back into a review.

const { reviewInvalid, acceptReview } = require('../../../core/domain/review');

const TEXT = { type: 'string' };
const oneOf = (...values) => ({ type: typeof values[0] === 'number' ? 'integer' : 'string', enum: values });
const listOf = (items) => ({ type: 'array', items });
const record = (properties) => ({
  type: 'object', additionalProperties: false, required: Object.keys(properties), properties,
});

// Structured output follows this key order, so evidence comes before the judgments that rest on it.
// It supports no number or length limits; parseReview checks those.
const REVIEW_SCHEMA = record({
  findings: listOf(record({
    path: TEXT,
    line: { type: 'integer' },
    title: TEXT,
    failure_scenario: TEXT,
    detail: TEXT,
    row: oneOf('structure', 'spec', 'tests', 'checklist'),
    severity: oneOf('blocking', 'suggestion', 'minor'),
    rule_file: TEXT,
  })),
  row_reasons: record({ structure: TEXT, spec: TEXT, tests: TEXT, checklist: TEXT }),
  attention: record({
    evidence: TEXT,
    reason: TEXT,
    check: TEXT,
    impact: oneOf(1, 2, 3, 4, 5),
    area: oneOf('none', 'auth', 'money', 'data_deletion', 'secrets', 'input_boundary'),
  }),
  steering: listOf(record({ where: TEXT, quote: TEXT })),
  rules_read: listOf(TEXT),
  summary: TEXT,
});

// Structured output does not guarantee the case of enum values, so match them loosely and return
// the schema's spelling.
function conform(schema, value, field = '') {
  if (schema.type === 'array') {
    if (!Array.isArray(value)) throw reviewInvalid(field);
    return value.map((item, index) => conform(schema.items, item, `${field}[${index}]`));
  }
  if (schema.type === 'object') {
    if (!value || typeof value !== 'object' || Array.isArray(value)) throw reviewInvalid(field);
    const at = (key) => (field ? `${field}.${key}` : key);
    const extra = Object.keys(value).find((key) => !Object.hasOwn(schema.properties, key));
    if (extra !== undefined) throw reviewInvalid(at(extra));
    return Object.fromEntries(Object.entries(schema.properties).map(([key, part]) => [key, conform(part, value[key], at(key))]));
  }
  if (schema.type === 'integer' ? !Number.isInteger(value) : typeof value !== 'string') throw reviewInvalid(field);
  if (!schema.enum) return value;
  const allowed = schema.enum.find((item) => String(item).toLowerCase() === String(value).toLowerCase());
  if (allowed === undefined) throw reviewInvalid(field);
  return allowed;
}

function parseReview(value) {
  return acceptReview(conform(REVIEW_SCHEMA, value));
}

module.exports = { REVIEW_SCHEMA, parseReview };
