'use strict';
// GitHub through the gh CLI: reads a pull request and posts the review comment.
const { fail, wrap } = require('../../../pkg/app-error');
const { runChecked } = require('../command');

const UNEXPECTED = 'GitHub returned an unexpected pull request';

function parsePullRequest(stdout) {
  try {
    return JSON.parse(stdout);
  } catch (error) {
    throw wrap(error, 'internal', 'pr_unexpected', UNEXPECTED);
  }
}

function toPullRequest(raw) {
  const head = String(raw.head?.sha);
  const slug = /^https:\/\/github\.com\/([^/]+)\/([^/]+)\/pull\/\d+$/.exec(raw.html_url || '');
  if (!/^[0-9a-f]{40}$/.test(head) || !slug || typeof raw.base?.ref !== 'string') {
    throw fail('internal', 'pr_unexpected', UNEXPECTED);
  }
  return {
    number: raw.number, url: raw.html_url, head, baseRef: raw.base.ref, title: raw.title, body: raw.body,
    owner: slug[1], repo: slug[2],
  };
}

function createPullRequests({ root }) {
  return {
    read(target) {
      const apiPath = target.owner
        ? `repos/${target.owner}/${target.repo}/pulls/${target.number}`
        : `repos/{owner}/{repo}/pulls/${target.number}`;
      return toPullRequest(parsePullRequest(runChecked('gh', ['api', apiPath], { cwd: root })));
    },

    comment(url, body) {
      return runChecked('gh', ['pr', 'comment', url, '--body-file', '-'], { cwd: root, input: body }).trim();
    },
  };
}

module.exports = { createPullRequests };
