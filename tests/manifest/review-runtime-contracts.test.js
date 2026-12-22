'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const ROOT = path.join(__dirname, '..', '..');
const read = (relativePath) => fs.readFileSync(path.join(ROOT, relativePath), 'utf8');

test('local code review skill is removed from every active surface', () => {
  assert.equal(fs.existsSync(path.join(ROOT, 'skills/requesting-code-review')), false);

  const skills = fs.readdirSync(path.join(ROOT, 'skills'))
    .map((name) => `skills/${name}/SKILL.md`);
  for (const surface of [...skills, 'AGENTS.md', 'README.md']) {
    assert.doesNotMatch(read(surface), /requesting-code-review/, surface);
  }
});

test('explicit review requests go to the built-in review or review-pr', () => {
  const entry = read('skills/using-harness-flow/SKILL.md').replace(/\s+/g, ' ');

  assert.match(entry, /Explicit code review request → [^.]*pull request[^.]*`review-pr`[^.]*built-in code review/);
  assert.match(entry, /before opening a pull request/);
  assert.match(entry, /commits since the default branch plus uncommitted and new files/);
  assert.match(entry, /does not check requirements[^.]*compare the change yourself[^.]*docs\/harness-flow\/plans\/[^.]*docs\/harness-flow\/specs\//);
});
