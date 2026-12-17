'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const path = require('node:path');

const PLUGIN_ROOT = path.resolve(__dirname, '..', '..', '..');
const SCRIPT = path.join(PLUGIN_ROOT, 'hooks', 'session-start-caveman.js');

function additionalContext(cavemanOff) {
  const result = spawnSync('node', [SCRIPT], {
    // spawnSync drops undefined values, so a variable set in the developer's shell cannot leak in.
    env: { ...process.env, CLAUDE_PLUGIN_ROOT: PLUGIN_ROOT, HARNESS_FLOW_CAVEMAN_OFF: cavemanOff },
    encoding: 'utf-8',
  });
  assert.equal(result.status, 0, `stderr: ${result.stderr}`);
  const { hookSpecificOutput } = JSON.parse(result.stdout);
  assert.equal(hookSpecificOutput.hookEventName, 'SessionStart');
  return hookSpecificOutput.additionalContext;
}

test('session-start-caveman.js injects the caveman skill by default', () => {
  assert.match(additionalContext(undefined), /You have caveman mode pre-activated/);
});

test('HARNESS_FLOW_CAVEMAN_OFF=1 injects no caveman context', () => {
  assert.equal(additionalContext('1'), '');
});

test('HARNESS_FLOW_CAVEMAN_OFF values other than 1 keep caveman on', () => {
  assert.match(additionalContext('0'), /You have caveman mode pre-activated/);
});
