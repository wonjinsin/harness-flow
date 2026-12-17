'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const path = require('node:path');

const PLUGIN_ROOT = path.resolve(__dirname, '..', '..', '..');
const SCRIPT = path.join(PLUGIN_ROOT, 'hooks', 'session-start-adhd.js');

function additionalContext(adhdOff) {
  const result = spawnSync('node', [SCRIPT], {
    // spawnSync drops undefined values, so a variable set in the developer's shell cannot leak in.
    env: { ...process.env, CLAUDE_PLUGIN_ROOT: PLUGIN_ROOT, HARNESS_FLOW_ADHD_OFF: adhdOff },
    encoding: 'utf-8',
  });
  assert.equal(result.status, 0, `stderr: ${result.stderr}`);
  const { hookSpecificOutput } = JSON.parse(result.stdout);
  assert.equal(hookSpecificOutput.hookEventName, 'SessionStart');
  return hookSpecificOutput.additionalContext;
}

test('session-start-adhd.js injects the i-have-adhd skill by default', () => {
  const context = additionalContext(undefined);
  assert.match(context, /You have ADHD mode pre-activated/);
  assert.match(context, /^# i-have-adhd$/m);
});

test('HARNESS_FLOW_ADHD_OFF=1 injects no ADHD context', () => {
  assert.equal(additionalContext('1'), '');
});

test('HARNESS_FLOW_ADHD_OFF values other than 1 keep ADHD mode on', () => {
  assert.match(additionalContext('0'), /You have ADHD mode pre-activated/);
});
