'use strict';
// The only inbound adapter: parses the scope, runs one review, writes stdout and stderr, and maps
// errors to exit statuses.

const { parseArgs } = require('node:util');
const { AppError, fail } = require('../../../pkg/app-error');

const REFUSAL = 'Refused: review-pr accepts only the PR (number or URL), --range <from-sha>..<to-sha>, and --post. '
  + 'Instructions and context are not accepted; put intent in the PR description, which the reviewer reads.';
const SHA = /^[0-9a-f]{7,40}$/i;

function refuse(detail) {
  return fail('invalid', 'scope_refused', `${REFUSAL} (${detail})`);
}

function parseTarget(value) {
  const number = /^#?(\d+)$/.exec(value);
  if (number) return { number: Number(number[1]) };
  const url = /^https:\/\/github\.com\/([\w.-]+)\/([\w.-]+)\/pull\/(\d+)\/?$/.exec(value);
  if (url) return { owner: url[1], repo: url[2], number: Number(url[3]) };
  throw refuse('the PR must be a number or a github.com pull request URL');
}

/** @returns {import('../../../core/ports').ReviewRequest} */
function parseCli(argv) {
  let parsed;
  try {
    parsed = parseArgs({
      args: argv,
      options: { range: { type: 'string' }, post: { type: 'boolean' } },
      allowPositionals: true,
      strict: true,
    });
  } catch (error) {
    throw refuse(error.message);
  }
  const { positionals, values } = parsed;
  if (positionals.length !== 1) throw refuse(`expected one PR, got ${positionals.length} positional arguments`);
  let range = null;
  if (values.range !== undefined) {
    const [from, to, extra] = values.range.split('..');
    if (extra !== undefined || !SHA.test(from || '') || !SHA.test(to || '')) {
      throw refuse('--range takes two commit SHAs as <from>..<to>');
    }
    range = { from: from.toLowerCase(), to: to.toLowerCase() };
  }
  return { target: parseTarget(positionals[0]), range, post: values.post === true };
}

function formatResult({ posted, url, body, usage }) {
  const { model, effort, costUsd, durationMs } = usage;
  const line = `Reviewer: ${model} (${effort}) · $${(costUsd ?? 0).toFixed(2)} · ${Math.round((durationMs ?? 0) / 1000)}s`;
  const head = posted ? `Posted: ${url}` : 'Preview only, not posted. Run again with --post to post.';
  return `${head}\n${line}\n\n${body}\n`;
}

function exitFor(error) {
  return error instanceof AppError && error.kind === 'invalid'
    ? { status: 2, text: `${error.message}\n` }
    : { status: 1, text: `review-pr failed: ${error.message}\n` };
}

function runCli(argv, { compose, stdout, stderr }) {
  try {
    const request = parseCli(argv);
    stdout.write(formatResult(compose().reviewPullRequest(request)));
    return 0;
  } catch (error) {
    const { status, text } = exitFor(error);
    stderr.write(text);
    return status;
  }
}

module.exports = { parseCli, runCli };
