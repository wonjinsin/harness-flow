'use strict';

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const SEARCH_LIMIT = 1000;
const EXCERPT = 150;

function fail(message) {
  console.error(message);
  process.exit(1);
}

const plural = (count, noun) => `${count} ${noun}${count === 1 ? '' : 's'}`;

// The two GitHub APIs name one bot differently: `x[bot]`, `app/x`, and `x`.
const plainLogin = (login) => (login || 'ghost').replace(/^app\//, '').replace(/\[bot\]$/, '');

function readPulls(dir) {
  const pulls = new Map();
  const names = fs.readdirSync(dir).filter((file) => /^prs.*\.json$/.test(file));
  if (!names.length) fail(`There is no prs.json in ${dir}`);
  for (const name of names) {
    const list = JSON.parse(fs.readFileSync(path.join(dir, name), 'utf8'));
    if (list.length >= SEARCH_LIMIT) {
      fail(`${name} holds ${list.length} pull requests, and GitHub leaves out the rest without a word. ` +
        'Fetch the range in parts, such as "updated:2026-01-01..2026-01-15", into prs-1.json, prs-2.json, and so on, and remove this file.');
    }
    for (const pull of list) pulls.set(pull.number, pull);
  }
  return pulls;
}

function readThreads(dir) {
  const threads = new Map();
  const lines = fs.readFileSync(path.join(dir, 'comments.jsonl'), 'utf8').split('\n').filter(Boolean);
  for (const comment of lines.map((line) => JSON.parse(line)).sort((a, b) => a.at.localeCompare(b.at))) {
    const first = comment.reply_to || comment.id;
    if (!threads.has(first)) threads.set(first, { pr: Number(comment.pr), path: comment.path, first, missingFirst: true, messages: [] });
    const thread = threads.get(first);
    if (comment.id === first) thread.missingFirst = false;
    thread.messages.push({ by: plainLogin(comment.by), at: comment.at, body: comment.body, bot: comment.bot });
  }
  return [...threads.values()];
}

function number(dir, start, botLogins) {
  const pulls = readPulls(dir);
  const threads = readThreads(dir);
  const bots = new Set(botLogins.map(plainLogin));
  for (const { messages } of threads) for (const { by, bot } of messages) if (bot) bots.add(by);
  for (const { author } of pulls.values()) if (author.is_bot) bots.add(plainLogin(author.login));

  const single = (pr, { author, body }, at) => ({ pr, path: null, messages: [{ by: plainLogin(author?.login), at, body }] });
  const found = [
    ...threads,
    ...[...pulls.values()].flatMap((pull) => [
      ...pull.reviews.filter(({ body }) => body).map((review) => single(pull.number, review, review.submittedAt)),
      ...pull.comments.map((comment) => single(pull.number, comment, comment.createdAt)),
    ]),
  ].filter(({ messages }) => messages.some(({ at }) => at >= start));

  const ofDependencyBot = (pr) => /^(app\/)?(dependabot|renovate)/.test(pulls.get(pr)?.author.login || '');
  const kept = found.filter(({ pr }) => !ofDependencyBot(pr))
    .sort((a, b) => a.pr - b.pr || a.messages[0].at.localeCompare(b.messages[0].at));

  const items = {};
  const people = {};
  const text = kept.map(({ pr, path: file, first, missingFirst, messages }, index) => {
    const date = messages[0].at.slice(0, 10);
    items[index + 1] = { pr, date, path: file, messages: messages.map(({ by, at, body }) => ({ by, at, body })) };
    const onlyBots = messages.every(({ by }) => bots.has(by));
    for (const { by, body } of messages) if (!bots.has(by)) people[by] = (people[by] || 0) + body.length;
    return [
      `[${index + 1}] #${pr} ${date} ${file || '(no file)'}`,
      ...(missingFirst ? [`(first comment ${first} is older than the range)`] : []),
      ...messages.map(({ by, body }) => `${by}: ${onlyBots && body.length > EXCERPT ? `${body.slice(0, EXCERPT)} [cut]` : body}`),
    ].join('\n');
  });
  fs.writeFileSync(path.join(dir, 'items.json'), JSON.stringify(items, null, 1));
  fs.writeFileSync(path.join(dir, 'items.txt'), text.map((item) => `${item}\n`).join('\n'));

  const skipped = [...pulls.keys()].filter(ofDependencyBot).length;
  console.log(`${plural(kept.length, 'comment')} to record from ${plural(new Set(kept.map(({ pr }) => pr)).size, 'pull request')}, in ${path.join(dir, 'items.txt')}`);
  if (skipped) console.log(`Left out ${plural(skipped, 'pull request')} of dependency bots`);
  console.log(`Cut as bots: ${[...bots].sort().join(', ') || 'none'}`);
  const mostText = Object.entries(people).sort((a, b) => b[1] - a[1]).slice(0, 10);
  console.log(`Kept in full as people, most characters first: ${mostText.map((entry) => entry.join(' ')).join(', ') || 'none'}`);
}

function splitReference(reference) {
  const [, file, line] = reference.match(/^(.+):(\d+)$/);
  return { file, line: Number(line) };
}

function lineExists(reference) {
  const { file, line } = splitReference(reference);
  return line > 0 && fs.existsSync(file) && fs.readFileSync(file, 'utf8').trimEnd().split('\n').length >= line;
}

function readLedger(dir, items) {
  const entries = [];
  const errors = [];
  const lines = fs.readFileSync(path.join(dir, 'ledger.txt'), 'utf8').split('\n');
  for (const [index, line] of lines.entries()) {
    if (!line.trim()) continue;
    const [, n, kind, detail = ''] = line.trim().match(/^(\d+) (none|declined|lesson|rule)(?: (.*))?$/) || [];
    const complete = { lesson: /^[^\s|]+$/, rule: /^.+:\d+$/ }[kind]?.test(detail) ?? Boolean(kind);
    if (!complete) errors.push(`line ${index + 1}: cannot read "${line}"`);
    else if (!items[n]) errors.push(`line ${index + 1}: there is no comment ${n}`);
    else if (kind === 'rule' && !lineExists(detail)) errors.push(`line ${index + 1}: ${detail} does not exist`);
    else entries.push({ n: Number(n), kind, detail });
  }
  if (errors.length) errors.push('A line is "<number> none", "<number> declined", "<number> lesson <name-without-spaces>", or "<number> rule <file>:<line>".');
  const recorded = new Set(lines.map((line) => line.trim().split(' ')[0]));
  const missing = Object.keys(items).filter((n) => !recorded.has(n));
  if (missing.length) errors.push(`No line for: ${missing.join(', ')}`);
  if (errors.length) fail(errors.join('\n'));
  return entries;
}

// Null when git does not track the file, as with an instruction file that is ignored.
function lineDate(reference) {
  const { file, line } = splitReference(reference);
  const { status, stdout } = spawnSync('git', ['blame', '--porcelain', `-L${line},${line}`, '--', file], { encoding: 'utf8' });
  return status === 0 ? new Date(stdout.match(/^committer-time (\d+)$/m)[1] * 1000).toISOString() : null;
}

function byPull(numbers, items) {
  const pulls = new Map();
  for (const n of numbers) {
    const { pr, date, path: file } = items[n];
    if (!pulls.has(pr)) pulls.set(pr, { date, numbers: [], files: new Set() });
    const pull = pulls.get(pr);
    if (date < pull.date) pull.date = date;
    pull.numbers.push(n);
    pull.files.add(file || '(no file)');
  }
  return pulls;
}

const describe = (pulls) => [...pulls]
  .map(([pr, { date, numbers, files }]) => `#${pr} ${date} [${numbers.join(' ')}] ${[...files].join(' ')}`).join(', ');

function count(dir) {
  const items = JSON.parse(fs.readFileSync(path.join(dir, 'items.json'), 'utf8'));
  const entries = readLedger(dir, items);
  const group = (wanted) => {
    const groups = new Map();
    for (const { n, kind, detail } of entries) if (kind === wanted) groups.set(detail, (groups.get(detail) || new Set()).add(n));
    return [...groups].map(([name, numbers]) => ({ name, numbers: [...numbers], pulls: byPull(numbers, items) }))
      .sort((a, b) => b.pulls.size - a.pulls.size);
  };

  const missed = [];
  const others = [];
  for (const rule of group('rule')) {
    if (rule.pulls.size > 1) {
      const since = lineDate(rule.name);
      const later = byPull(rule.numbers.filter((n) => !since || items[n].messages[0].at > since), items);
      if (later.size > 1) {
        missed.push(`${rule.name} (${since ? `since ${since.slice(0, 10)}` : 'date unknown'}) | ${describe(later)}`);
        continue;
      }
    }
    others.push(`${rule.name} | ${describe(rule.pulls)}`);
  }

  const total = Object.keys(items).length;
  const amount = (wanted) => new Set(entries.filter(({ kind }) => kind === wanted).map(({ n }) => n)).size;
  console.log(`${total} of ${total} comments recorded: ${amount('declined')} declined, ${amount('none')} none`);
  const section = (title, lines) => console.log(`\n${title}\n${lines.join('\n') || 'none'}`);
  section('Lessons, most pull requests first:', group('lesson').map(({ name, pulls }) => `${name} | ${describe(pulls)}`));
  section('Rules that came up in two or more pull requests after they were written:', missed);
  section('Other rules that came up:', others);
}

const [command, dir, ...rest] = process.argv.slice(2);
if (command === 'number' && rest.length) number(dir, rest[0], rest.slice(1));
else if (command === 'count' && dir) count(dir);
else fail('Usage: ledger.js number <dir> <start> [bot login ...] | ledger.js count <dir>');
