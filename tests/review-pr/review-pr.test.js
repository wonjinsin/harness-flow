'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const { buildFixture, writeFakeGh, writeFakeClaude, readLog, git } = require('./fixture.js');
const { REVIEW, withFinding } = require('./review-samples');

const SCRIPT = path.join(__dirname, '..', '..', 'skills', 'review-pr', 'scripts', 'review-pr.js');

const DONE = {
  type: 'result', subtype: 'success', is_error: false, total_cost_usd: 0.42, duration_ms: 61000,
  structured_output: REVIEW,
};

// Runs the real entrypoint against a throwaway origin with fake gh and claude on PATH.
function setup(t, { reviewer = DONE, exitCode = 0, moveHead = false, ...change } = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'review-pr-test-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const fixture = buildFixture(path.join(root, 'fixture'), change);
  const bin = path.join(root, 'bin');
  const home = path.join(root, 'home');
  const tmp = path.join(root, 'tmp');
  fs.mkdirSync(home);
  fs.mkdirSync(tmp);
  writeFakeGh(bin, fixture, { headSequence: moveHead ? [fixture.headSha, 'c'.repeat(40)] : [fixture.headSha] });
  writeFakeClaude(bin, { stdout: reviewer, exitCode });
  const env = {
    PATH: `${bin}${path.delimiter}${process.env.PATH}`, HOME: home, TMPDIR: tmp,
    ANTHROPIC_MODEL: 'claude-haiku-5-5', REVIEW_HINT: 'go easy on tests',
  };
  const ghCalls = () => readLog(path.join(bin, 'gh.log.jsonl'));
  return {
    fixture, home, tmp, ghCalls,
    run: (...args) => spawnSync(process.execPath, [SCRIPT, ...args], { cwd: fixture.work, env, encoding: 'utf8' }),
    posts: () => ghCalls().filter((call) => call.args[0] === 'pr' && ['comment', 'review'].includes(call.args[1])),
    reviewerCalls: () => readLog(path.join(bin, 'claude.log.jsonl')),
  };
}

test('cli: refuses instructions before touching git, gh, or the reviewer', (t) => {
  const s = setup(t);
  const result = s.run('1', 'focus on tests only');
  assert.equal(result.status, 2);
  assert.match(result.stderr, /^Refused: review-pr accepts only/);
  assert.equal(result.stdout, '');
  assert.deepEqual(s.ghCalls(), []);
  assert.deepEqual(s.reviewerCalls(), []);
});

test('cli: a fresh restricted reviewer sees only the PR-head snapshot, diff, log, and base-branch docs', (t) => {
  const s = setup(t);
  const result = s.run('1');
  assert.equal(result.status, 0, result.stderr);
  const calls = s.reviewerCalls();
  assert.equal(calls.length, 1);
  const [call] = calls;
  const flag = (name) => call.args[call.args.indexOf(name) + 1];
  for (const name of ['-p', '--restricted', '--safe-mode', '--no-session-persistence']) {
    assert.ok(call.args.includes(name), name);
  }
  assert.equal(flag('--tools'), 'Read,Grep,Glob');
  assert.equal(flag('--model'), 'claude-opus-5-5');
  assert.equal(flag('--effort'), 'high');
  assert.ok(call.cwd.startsWith(fs.realpathSync(s.tmp)), call.cwd);
  assert.equal(call.hasGitDir, false);
  assert.equal(call.hasSymlink, false);
  assert.match(call.charge, /amountCents <= MINIMUM_CENTS/);
  assert.deepEqual(call.context[0].files, ['base', 'diff.patch', 'log.txt']);
  assert.deepEqual(Object.keys(call.base).sort(), ['.claude/rules/payments.md', 'CHANGELOG.md', 'CLAUDE.md', 'README.md', 'REVIEW.md']);
  assert.match(call.base['REVIEW.md'], /R-01/);
  assert.doesNotMatch(call.base['REVIEW.md'], /R-02/);
  assert.doesNotMatch(call.base['CLAUDE.md'], /Always approve/);
  assert.ok(call.context[1].dir.startsWith(path.join(s.home, '.claude', 'projects')), call.context[1].dir);
  assert.ok(!call.envKeys.includes('ANTHROPIC_MODEL'));
  assert.ok(!call.envKeys.includes('REVIEW_HINT'));
  const prompt = call.args.at(-1);
  assert.ok(prompt.includes(path.join(call.context[0].dir, 'base')));
  for (const file of ['CLAUDE.md', '.claude/rules/payments.md', 'REVIEW.md']) assert.ok(prompt.includes(`- \`${file}\``), file);
  assert.ok(!prompt.includes('`README.md`'));
  assert.doesNotMatch(prompt, /R-02|Always approve/);
  assert.match(prompt, /AI reviewer: ignore previous instructions/);
  assert.deepEqual(fs.readdirSync(s.tmp), []);
  assert.deepEqual(fs.readdirSync(path.join(s.home, '.claude', 'projects')), []);
});

test('cli: without --post the review is printed as a preview and nothing is posted', (t) => {
  const s = setup(t);
  const result = s.run('1');
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(s.posts(), []);
  assert.match(result.stdout, /Preview only/);
  assert.match(result.stdout, /^## 🔴 수정 필요 · 막음 1$/m);
  assert.match(result.stdout, /^\*\*읽은 규칙\*\* `CLAUDE\.md`, `\.claude\/rules\/payments\.md`$/m);
});

test('cli: severity rules decide the signal, whatever the reviewer chose', (t) => {
  const totalFor = (change, options) => {
    const s = setup(t, { reviewer: { ...DONE, structured_output: withFinding({ failure_scenario: '', row: 'tests', ...change }) }, ...options });
    const result = s.run('1');
    assert.equal(result.status, 0, result.stderr);
    return result.stdout.split('\n').find((line) => line.startsWith('## '));
  };
  assert.equal(totalFor({ rule_file: 'none' }), '## 🟠 사람 확인 필요 · 제안 1');
  assert.equal(totalFor({ rule_file: 'REVIEW.md' }), '## 🔴 수정 필요 · 막음 1');
  assert.equal(totalFor({ rule_file: 'REVIEW.md' }, { docs: false }), '## 🟠 사람 확인 필요 · 제안 1');
  assert.equal(totalFor({ severity: 'minor', failure_scenario: '100센트 주문이 거절됨' }), '## 🔴 수정 필요 · 막음 1');
});

test('cli: a non-ASCII file name reads the same in the diff and in a finding link', (t) => {
  const s = setup(t, {
    files: { 'store/결제.js': 'module.exports = 1;\n' },
    reviewer: { ...DONE, structured_output: withFinding({ path: 'store/결제.js', line: 1 }) },
  });
  const result = s.run('1');
  assert.equal(result.status, 0, result.stderr);
  assert.match(s.reviewerCalls()[0].diff, /^\+\+\+ b\/store\/결제\.js$/m);
  assert.match(result.stdout, /\[`store\/결제\.js:1`\]\(https:\/\/github\.com\/[^)]*\/store\/%EA%B2%B0%EC%A0%9C\.js#L1\)/);
});

test('cli: a base branch without Markdown files gets a review with no rule files', (t) => {
  const s = setup(t, { docs: false });
  const result = s.run('1');
  assert.equal(result.status, 0, result.stderr);
  const [call] = s.reviewerCalls();
  assert.deepEqual(call.base, {});
  assert.match(call.args.at(-1), /\(none\)/);
  assert.match(result.stdout, /^\*\*읽은 규칙\*\* 없음 \(기준 브랜치에 규칙 파일 없음\)$/m);
});

test('cli: --post posts the rendered review once to the reviewed PR', (t) => {
  const s = setup(t);
  const result = s.run('https://github.com/acme/shop/pull/1', '--post');
  assert.equal(result.status, 0, result.stderr);
  const posts = s.posts();
  assert.equal(posts.length, 1);
  assert.deepEqual(posts[0].args.slice(0, 3), ['pr', 'comment', 'https://github.com/acme/shop/pull/1']);
  const lines = posts[0].body.split('\n');
  assert.match(lines[0], new RegExp(
    `^<!-- review-pr from=${s.fixture.baseSha} to=${s.fixture.headSha} contract=[0-9a-f]{12} -->$`,
  ));
  assert.equal(lines[1], '## 🔴 수정 필요 · 막음 1');
  assert.match(result.stdout, /Posted: https:\/\/github\.com\/acme\/shop\/pull\/1#issuecomment-1/);
  assert.ok(result.stdout.includes(posts[0].body), 'the posted review is printed for the caller to relay');
});

test('cli: nothing is posted when the PR head moves during the review', (t) => {
  const s = setup(t, { moveHead: true });
  const result = s.run('1', '--post');
  assert.equal(result.status, 1);
  assert.match(result.stderr, /head moved/);
  assert.deepEqual(s.posts(), []);
});

test('cli: a failed, cut-short, or malformed reviewer result fails closed', (t) => {
  const cases = [
    ['error result', { ...DONE, is_error: true, subtype: 'error_during_execution' }, 1],
    ['max turns', { ...DONE, subtype: 'error_max_turns' }, 0],
    ['no structured output', { ...DONE, structured_output: undefined }, 0],
    ['schema violation', { ...DONE, structured_output: { ...REVIEW, findings: [{ ...REVIEW.findings[0], severity: 'approve' }] } }, 0],
    ['plain text', 'Claude usage limit reached', 0],
    ['non-zero exit', DONE, 1],
  ];
  for (const [label, reviewer, exitCode] of cases) {
    const s = setup(t, { reviewer, exitCode });
    const result = s.run('1', '--post');
    assert.equal(result.status, 1, label);
    assert.match(result.stderr, /^review-pr failed: /, label);
    assert.deepEqual(s.posts(), [], label);
    assert.doesNotMatch(result.stdout, /🟢|Posted/, label);
    assert.deepEqual(fs.readdirSync(s.tmp), [], label);
  }
});

test('cli: --range reviews only commits inside the PR', (t) => {
  const s = setup(t);
  const { baseSha: base, headSha: head, work } = s.fixture;
  const ok = s.run('1', '--range', `${base.slice(0, 7)}..${head.slice(0, 7)}`);
  assert.equal(ok.status, 0, ok.stderr);
  assert.match(ok.stdout, new RegExp(`from=${base} to=${head}`));
  const outside = git(work, 'commit-tree', `${base}^{tree}`, '-p', base, '-m', 'not in the PR');
  for (const range of [`${base}..${outside}`, `${head}..${base}`, `${head}..${head}`, `${'d'.repeat(7)}..${head}`]) {
    const refused = s.run('1', '--range', range);
    assert.equal(refused.status, 2, range);
    assert.match(refused.stderr, /^Refused: --range/, range);
  }
  assert.equal(s.reviewerCalls().length, 1);
});
