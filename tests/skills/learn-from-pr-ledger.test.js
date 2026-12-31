'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const LEDGER = path.join(__dirname, '..', '..', 'skills/learn-from-pr/scripts/ledger.js');

function tempDir(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ledger-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

function run(cwd, ...args) {
  const { status, stdout, stderr } = spawnSync(process.execPath, [LEDGER, ...args], { cwd, encoding: 'utf8' });
  return { status, stdout, stderr };
}

const comment = (id, pr, at, body, more = {}) => ({
  pr: String(pr), id, reply_to: null, at: `${at}T10:00:00Z`, by: 'ana', bot: false, path: 'src/a.go', body, ...more,
});
const pull = (number, more = {}) => ({
  number, title: `change ${number}`, author: { login: 'dev', is_bot: false }, state: 'MERGED', reviews: [], comments: [], ...more,
});
const review = (body, at, login = 'ana') => ({ author: { login }, body, submittedAt: `${at}T11:00:00Z`, state: 'COMMENTED' });
const talk = (body, at, login = 'ana') => ({ author: { login }, body, createdAt: `${at}T12:00:00Z` });

function gather(t, comments, pulls) {
  const dir = tempDir(t);
  fs.writeFileSync(path.join(dir, 'comments.jsonl'), comments.map((c) => JSON.stringify(c) + '\n').join(''));
  fs.writeFileSync(path.join(dir, 'prs.json'), JSON.stringify(pulls));
  return dir;
}
const read = (dir, name) => fs.readFileSync(path.join(dir, name), 'utf8');
const items = (dir) => JSON.parse(read(dir, 'items.json'));

test('number gives one number to each thread, review, and conversation comment', (t) => {
  const dir = gather(t, [
    comment(1, 7, '2026-01-02', 'wrap this error'),
    comment(2, 7, '2026-01-03', 'done', { reply_to: 1, by: 'dev' }),
    comment(3, 5, '2026-01-04', 'name the unit'),
  ], [
    pull(5),
    pull(7, { reviews: [review('needs a test', '2026-01-05'), review('', '2026-01-05')], comments: [talk('how is this rolled back?', '2026-01-06')] }),
  ]);
  const result = run(dir, 'number', dir, '2026-01-01');
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(Object.entries(items(dir)).map(([n, i]) => [n, i.pr, i.date, i.path, i.messages.length]), [
    ['1', 5, '2026-01-04', 'src/a.go', 1],
    ['2', 7, '2026-01-02', 'src/a.go', 2],
    ['3', 7, '2026-01-05', null, 1],
    ['4', 7, '2026-01-06', null, 1],
  ]);
  assert.match(read(dir, 'items.txt'), /^\[2\] #7 2026-01-02 src\/a\.go\nana: wrap this error\ndev: done$/m);
  assert.match(read(dir, 'items.txt'), /^\[3\] #7 2026-01-05 \(no file\)$/m);
  assert.match(result.stdout, /4 comments to record from 2 pull requests/);
});

test('number leaves out what was written before the range, and keeps a thread answered in it', (t) => {
  const dir = gather(t, [
    comment(1, 7, '2025-12-01', 'old and only edited since'),
    comment(3, 7, '2026-01-03', 'still wrong here', { reply_to: 99 }),
  ], [pull(7, { reviews: [review('old review', '2025-12-30')], comments: [talk('old talk', '2025-12-30')] })]);
  assert.equal(run(dir, 'number', dir, '2026-01-01').status, 0);
  assert.equal(Object.keys(items(dir)).length, 1);
  assert.match(read(dir, 'items.txt'), /still wrong here/);
  assert.match(read(dir, 'items.txt'), /first comment 99 is older than the range/);
});

test('number cuts what only bots wrote, but not a bot thread that a person answered', (t) => {
  const long = 'x'.repeat(400);
  const dir = gather(t, [
    comment(1, 7, '2026-01-02', `a${long}`, { by: 'lintly[bot]', bot: true }),
    comment(2, 7, '2026-01-02', `b${long}`, { by: 'lintly[bot]', bot: true }),
    comment(3, 7, '2026-01-03', 'agreed', { reply_to: 2 }),
  ], [pull(7, {
    reviews: [review(`c${long}`, '2026-01-04', 'lintly'), review(`d${long}`, '2026-01-04', 'previewer')],
    comments: [talk(`e${long}`, '2026-01-04')],
  })]);
  const before = run(dir, 'number', dir, '2026-01-01');
  assert.match(before.stdout, /ana 407, previewer 401/);
  const lengthOf = (letter) => read(dir, 'items.txt').match(new RegExp(`${letter}x+`))[0].length;
  assert.deepEqual(['a', 'b', 'c', 'd', 'e'].map(lengthOf), [150, 401, 150, 401, 401]);
  run(dir, 'number', dir, '2026-01-01', 'previewer');
  assert.deepEqual(['a', 'b', 'c', 'd', 'e'].map(lengthOf), [150, 401, 150, 150, 401]);
  assert.equal(items(dir)[1].messages[0].body.length, 401);
});

test('number skips the pull requests of dependency bots and says how many', (t) => {
  const dir = gather(t, [comment(1, 8, '2026-01-02', 'bump looks fine')], [
    pull(7, { comments: [talk('hello', '2026-01-02')] }),
    pull(8, { author: { login: 'app/renovate', is_bot: true } }),
  ]);
  const result = run(dir, 'number', dir, '2026-01-01');
  assert.deepEqual(Object.values(items(dir)).map((i) => i.pr), [7]);
  assert.match(result.stdout, /Left out 1 pull request of dependency bots/);
});

test('number refuses a pull request list that GitHub cut, and joins lists of parts of the range', (t) => {
  const many = Array.from({ length: 1000 }, (_, i) => pull(i + 1));
  const dir = gather(t, [], many);
  const cut = run(dir, 'number', dir, '2026-01-01');
  assert.equal(cut.status, 1);
  assert.match(cut.stderr, /prs\.json holds 1000 pull requests/);
  assert.equal(fs.existsSync(path.join(dir, 'items.json')), false);

  fs.rmSync(path.join(dir, 'prs.json'));
  const none = run(dir, 'number', dir, '2026-01-01');
  assert.equal(none.status, 1);
  assert.match(none.stderr, /no prs\.json/);

  const shared = pull(3, { comments: [talk('hello', '2026-01-02')] });
  fs.writeFileSync(path.join(dir, 'prs-1.json'), JSON.stringify([shared]));
  fs.writeFileSync(path.join(dir, 'prs-2.json'), JSON.stringify([shared, pull(4, { comments: [talk('hi', '2026-01-03')] })]));
  assert.equal(run(dir, 'number', dir, '2026-01-01').status, 0);
  assert.deepEqual(Object.values(items(dir)).map((i) => i.pr), [3, 4]);
});

function git(cwd, date, ...args) {
  const { status, stderr } = spawnSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', '-c', 'commit.gpgsign=false', '-c', 'core.hooksPath=/dev/null', ...args], {
    cwd, encoding: 'utf8', env: { ...process.env, GIT_AUTHOR_DATE: `${date}T00:00:00Z`, GIT_COMMITTER_DATE: `${date}T00:00:00Z` },
  });
  assert.equal(status, 0, stderr);
}

function numbered(t, comments, ledger) {
  const dir = gather(t, comments, [...new Set(comments.map((c) => Number(c.pr)))].map((n) => pull(n)));
  assert.equal(run(dir, 'number', dir, '2026-01-01').status, 0);
  fs.writeFileSync(path.join(dir, 'ledger.txt'), ledger);
  return dir;
}

test('count fails without counting when a comment has no line or a line is not valid', (t) => {
  const dir = numbered(t, [1, 2, 3, 4, 5].map((n) => comment(n, n, '2026-01-02', 'text')), [
    '1 none', '2 lesson', '3 maybe wrap-errors', '9 none', '4 rule AGENTS.md', '',
  ].join('\n'));
  const result = run(dir, 'count', dir);
  assert.equal(result.status, 1);
  assert.equal(result.stdout, '');
  assert.match(result.stderr, /No line for: 5$/m);
  assert.match(result.stderr, /line 2: .*lesson/);
  assert.match(result.stderr, /line 3: .*maybe/);
  assert.match(result.stderr, /line 4: .*no comment 9/);
  assert.match(result.stderr, /line 5: .*rule AGENTS\.md/);
});

test('count lists each lesson with its pull requests, dates, and files, most pull requests first', (t) => {
  const dir = numbered(t, [
    comment(1, 11, '2026-01-02', 'a', { path: 'src/a.go' }),
    comment(2, 11, '2026-01-03', 'b', { path: 'src/b.go' }),
    comment(3, 12, '2026-01-04', 'c', { path: 'src/a.go' }),
    comment(4, 13, '2026-01-05', 'd', { path: null }),
    comment(5, 14, '2026-01-06', 'e'),
  ], '1 lesson wrap-errors\n2 lesson wrap-errors\n2 lesson name-the-unit\n3 lesson wrap-errors\n4 declined\n5 none\n');
  const result = run(dir, 'count', dir);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /5 of 5 comments recorded: 1 declined, 1 none/);
  assert.match(result.stdout, /^wrap-errors \| #11 2026-01-02 \[1 2\] src\/a\.go src\/b\.go, #12 2026-01-04 \[3\] src\/a\.go$/m);
  assert.match(result.stdout, /^name-the-unit \| #11 2026-01-03 \[2\] src\/b\.go$/m);
  assert.ok(result.stdout.indexOf('wrap-errors') < result.stdout.indexOf('name-the-unit'));
});

test('count tells apart the pull requests from before and after a rule was written', (t) => {
  const repo = tempDir(t);
  fs.writeFileSync(path.join(repo, 'AGENTS.md'), '# Rules\n');
  git(repo, '2026-01-01', 'init', '-q');
  git(repo, '2026-01-01', 'add', '.');
  git(repo, '2026-01-01', 'commit', '-qm', 'first');
  fs.appendFileSync(path.join(repo, 'AGENTS.md'), 'Keep queries efficient.\n');
  git(repo, '2026-01-10', 'commit', '-qam', 'rule');

  const dir = numbered(t, [
    comment(1, 21, '2026-01-05', 'a'), comment(2, 22, '2026-01-12', 'b'), comment(3, 23, '2026-01-14', 'c', { path: null }),
    comment(4, 24, '2026-01-15', 'd'),
  ], '1 rule AGENTS.md:2\n2 rule AGENTS.md:2\n3 rule AGENTS.md:2\n4 rule AGENTS.md:1\n');
  const result = run(repo, 'count', dir);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /^AGENTS\.md:2 \(since 2026-01-10\) \| #22 2026-01-12 \[2\] src\/a\.go, #23 2026-01-14 \[3\] \(no file\)$/m);
  assert.ok(result.stdout.indexOf('Other rules') < result.stdout.indexOf('AGENTS.md:1 | #24 2026-01-15 [4] src/a.go'));
});

test('count keeps a rule from a file that git does not track, and says that its date is unknown', (t) => {
  const repo = tempDir(t);
  git(repo, '2026-01-01', 'init', '-q');
  fs.writeFileSync(path.join(repo, 'CLAUDE.md'), '# Rules\nKeep queries efficient.\n');
  const comments = [comment(1, 21, '2026-01-05', 'a'), comment(2, 22, '2026-01-12', 'b')];

  const dir = numbered(t, comments, '1 rule CLAUDE.md:2\n2 rule CLAUDE.md:2\n');
  const result = run(repo, 'count', dir);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /^CLAUDE\.md:2 \(date unknown\) \| #21 2026-01-05 \[1\] src\/a\.go, #22 2026-01-12 \[2\] src\/a\.go$/m);
  assert.ok(result.stdout.indexOf('CLAUDE.md:2') < result.stdout.indexOf('Other rules'));
});

test('count fails when a rule names a file or a line that does not exist', (t) => {
  const dir = numbered(t, [comment(1, 21, '2026-01-05', 'a'), comment(2, 22, '2026-01-12', 'b')], '1 rule gone.md:4\n2 rule short.md:4\n');
  fs.writeFileSync(path.join(dir, 'short.md'), 'one\n');
  const result = run(dir, 'count', dir);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /line 1: gone\.md:4 does not exist/);
  assert.match(result.stderr, /line 2: short\.md:4 does not exist/);
});
