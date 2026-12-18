'use strict';
// Runs local programs (git, gh) and turns a failed run into an AppError.
const { spawnSync } = require('node:child_process');
const { fail, wrap } = require('../../pkg/app-error');

function runCommand(name, args, options = {}) {
  const result = spawnSync(name, args, { encoding: 'utf8', maxBuffer: 256 * 1024 * 1024, ...options });
  if (result.error) {
    throw wrap(result.error, 'unavailable', 'command_unavailable', `could not run ${name}: ${result.error.message}`);
  }
  return result;
}

function runChecked(name, args, options) {
  const result = runCommand(name, args, options);
  if (result.status !== 0) {
    const tail = String(result.stderr).trim().split('\n').slice(-3).join(' ');
    throw fail('internal', 'command_failed', `${name} ${args[0]} failed: ${tail}`);
  }
  return result.stdout;
}

module.exports = { runCommand, runChecked };
