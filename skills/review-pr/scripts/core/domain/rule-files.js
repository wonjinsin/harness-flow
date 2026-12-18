'use strict';
// Which documents count as review rules: pure decisions on paths, no I/O.

const path = require('node:path');

const RULE_FILES = ['.claude/rules', 'REVIEW.md', 'CLAUDE.md', 'AGENTS.md'];

// Free text in the schema: with an enum, one full path like `.claude/rules/payments.md` makes the CLI
// reject the review, and the reviewer writes all of it again.
function ruleFileOf(text) {
  const named = /\.claude\/rules|(?<![\w.-])(?:REVIEW|CLAUDE|AGENTS)\.md/i.exec(text)?.[0].toLowerCase();
  return RULE_FILES.find((name) => name.toLowerCase() === named) ?? 'none';
}

const ROOT_RULE_FILES = new Set(['CLAUDE.md', '.claude/CLAUDE.md', 'AGENTS.md', 'REVIEW.md']);

function ruleFiles(docs, changedPaths) {
  const coversChange = (doc) => {
    const dir = path.posix.dirname(doc);
    return changedPaths.some((file) => file.startsWith(`${dir}/`));
  };
  return docs.filter((doc) => ROOT_RULE_FILES.has(doc) || doc.startsWith('.claude/rules/')
    || (['CLAUDE.md', 'AGENTS.md'].includes(path.posix.basename(doc)) && coversChange(doc))).sort();
}

module.exports = { ruleFileOf, ruleFiles };
