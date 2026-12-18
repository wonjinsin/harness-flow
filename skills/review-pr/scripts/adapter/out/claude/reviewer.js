'use strict';
// Runs the review in a fresh, restricted Claude Code session. The prompt, model, effort, and output
// schema are fixed here; the caller supplies only what to review.
const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { fail, wrap } = require('../../../pkg/app-error');
const { codeSpan } = require('../../../pkg/markdown');
const { REVIEW_SCHEMA, parseReview } = require('./review-schema');

const MODEL = 'claude-opus-5-5';
const MODEL_NAME = 'Opus 5.5';
const EFFORT = 'high';
const REVIEWER_TIMEOUT_MS = 60 * 60 * 1000;

// The caller's environment must not steer the reviewer (model, endpoint, effort):
// pass only system, auth, and proxy variables.
const ENV_KEEP = new Set([
  'PATH', 'HOME', 'USER', 'LOGNAME', 'SHELL', 'TMPDIR', 'LANG', 'LC_ALL', 'LC_CTYPE', 'TERM',
  'ANTHROPIC_API_KEY', 'ANTHROPIC_AUTH_TOKEN', 'CLAUDE_CODE_OAUTH_TOKEN', 'CLAUDE_CONFIG_DIR',
  'CLAUDE_CODE_USE_BEDROCK', 'CLAUDE_CODE_USE_VERTEX', 'ANTHROPIC_VERTEX_PROJECT_ID', 'CLOUD_ML_REGION',
  'GOOGLE_APPLICATION_CREDENTIALS', 'HTTPS_PROXY', 'HTTP_PROXY', 'NO_PROXY', 'https_proxy', 'http_proxy',
  'no_proxy', 'NODE_EXTRA_CA_CERTS',
]);

function reviewerEnv(env) {
  return Object.fromEntries(Object.entries(env).filter(([key]) => ENV_KEEP.has(key) || key.startsWith('AWS_')));
}

// One-pass substitution: inserted PR text is never re-scanned, and it cannot close its own tag.
function buildPrompt(template, { number, from, to, contextDir, title, body, ruleFiles }) {
  const fence = (text) => String(text ?? '').replace(/<\/(pr-title|pr-description)/gi, '<\\/$1');
  const values = {
    NUMBER: String(number),
    FROM: from,
    TO: to,
    CONTEXT_DIR: contextDir,
    TITLE: fence(title),
    BODY: fence(body),
    RULE_FILES: ruleFiles.length ? ruleFiles.map((file) => `- ${codeSpan(file)}`).join('\n') : '(none)',
  };
  return template.replace(/\{\{([A-Z_]+)\}\}/g, (match, key) => (Object.hasOwn(values, key) ? values[key] : match));
}

function readReviewerResult({ error, status, stdout, stderr }) {
  if (error) {
    if (error.code === 'ETIMEDOUT') throw wrap(error, 'unavailable', 'reviewer_timeout', 'the reviewer timed out');
    throw wrap(error, 'unavailable', 'reviewer_unavailable', `could not run claude: ${error.message}`);
  }
  let result = null;
  try {
    result = JSON.parse(stdout);
  } catch {
    // Reported below with the raw output.
  }
  if (status !== 0 || !result || result.is_error || result.subtype !== 'success') {
    const detail = result ? [result.subtype, result.is_error && result.result].filter(Boolean).join(': ') : (stderr || stdout).trim();
    throw fail('unavailable', 'reviewer_failed', `the reviewer did not finish (${String(detail || `exit ${status}`).slice(0, 300)})`);
  }
  if (!result.structured_output) throw fail('internal', 'reviewer_no_output', 'the reviewer returned no structured review');
  return { review: parseReview(result.structured_output), costUsd: result.total_cost_usd, durationMs: result.duration_ms };
}

function createReviewer({ promptPath, configDir, env }) {
  return {
    review({ pr, range, repoDir, contextDir, ruleFiles }) {
      const template = fs.readFileSync(promptPath, 'utf8');
      const contract = crypto.createHash('sha256')
        .update(JSON.stringify([template, REVIEW_SCHEMA, MODEL, EFFORT])).digest('hex').slice(0, 12);
      // Claude Code spills large tool results under the session's project directory;
      // the restricted reviewer may read only directories it is given.
      const spillDir = path.join(configDir, 'projects', repoDir.replace(/[^A-Za-z0-9]/g, '-'));
      const createdSpill = fs.mkdirSync(spillDir, { recursive: true }) !== undefined;
      try {
        const prompt = buildPrompt(template, {
          number: pr.number, ...range, contextDir, title: pr.title, body: pr.body, ruleFiles,
        });
        const run = readReviewerResult(spawnSync('claude', [
          '-p', '--restricted', '--safe-mode', '--model', MODEL, '--effort', EFFORT,
          '--settings', JSON.stringify({ advisorModel: '', outputStyle: 'default', language: 'Korean' }),
          '--output-format', 'json', '--no-session-persistence',
          '--tools', 'Read,Grep,Glob', '--allowedTools', 'Read', 'Grep', 'Glob', '--permission-mode', 'dontAsk',
          '--add-dir', contextDir, '--add-dir', spillDir, '--json-schema', JSON.stringify(REVIEW_SCHEMA),
          '--', prompt,
        ], {
          cwd: repoDir, env: reviewerEnv(env), encoding: 'utf8', maxBuffer: 64 * 1024 * 1024, timeout: REVIEWER_TIMEOUT_MS,
        }));
        return { ...run, model: MODEL, modelName: MODEL_NAME, effort: EFFORT, contract };
      } finally {
        if (createdSpill) fs.rmSync(spillDir, { recursive: true, force: true });
      }
    },
  };
}

module.exports = { createReviewer };
