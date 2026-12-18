'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { runCommand, runChecked } = require('../../../../skills/review-pr/scripts/adapter/out/command');

describe('command', () => {
  it('a missing program is unavailable', () => {
    assert.throws(() => runCommand('review-pr-no-such-program', []), {
      kind: 'unavailable', code: 'command_unavailable', message: /^could not run review-pr-no-such-program: /,
    });
  });

  it('a failing program reports the last three stderr lines', () => {
    const script = 'console.error("one\\ntwo\\nthree\\nfour"); process.exit(3)';
    assert.throws(() => runChecked(process.execPath, ['-e', script]), {
      kind: 'internal', code: 'command_failed', message: `${process.execPath} -e failed: two three four`,
    });
  });

  it('a passing program returns its stdout', () => {
    assert.equal(runChecked(process.execPath, ['-e', 'process.stdout.write("ok")']), 'ok');
  });
});
