'use strict';

// Reviews a GitHub pull request in a fresh, restricted Claude Code session and
// optionally posts the result. The caller supplies only the scope; the prompt,
// model, output schema, and verdict rules are fixed in the modules wired here.

const os = require('node:os');
const path = require('node:path');
const { runCli } = require('./adapter/in/cli/cli');
const { createReviewer } = require('./adapter/out/claude/reviewer');
const { openWorkspace } = require('./adapter/out/filesystem/workspace');
const { findRepositoryRoot, createGitRepository } = require('./adapter/out/git/repository');
const { renderComment } = require('./adapter/out/github/comment');
const { createPullRequests } = require('./adapter/out/github/pull-requests');
const { createReviewService } = require('./core/service/review-service');

// The only place that reads the environment and the current directory.
function compose() {
  const root = findRepositoryRoot();
  return createReviewService({
    pullRequests: createPullRequests({ root }),
    repository: createGitRepository({ root }),
    openWorkspace: () => openWorkspace(os.tmpdir()),
    reviewer: createReviewer({
      promptPath: path.join(__dirname, '..', 'reviewer-prompt.md'),
      configDir: process.env.CLAUDE_CONFIG_DIR || path.join(os.homedir(), '.claude'),
      env: process.env,
    }),
    renderComment,
  });
}

if (require.main === module) {
  process.exitCode = runCli(process.argv.slice(2), { compose, stdout: process.stdout, stderr: process.stderr });
}
