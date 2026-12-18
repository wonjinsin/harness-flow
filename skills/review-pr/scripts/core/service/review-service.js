'use strict';
// One use case: review a pull request and, when asked, post the review as a PR comment.

const { fail } = require('../../pkg/app-error');
const { applySeverity } = require('../domain/review');
const { ruleFiles } = require('../domain/rule-files');

/** @returns {import('../ports').Range} */
function resolveRange(repository, range, { base, head, number }) {
  if (!range) {
    const from = repository.mergeBase(base, head);
    if (from === head) throw fail('conflict', 'pr_no_changes', `PR #${number} has no changes against its base branch`);
    return { from, to: head };
  }
  const commit = (sha) => {
    const found = repository.resolveCommit(sha);
    if (!found) throw fail('invalid', 'range_unknown_commit', `Refused: --range names an unknown commit (${sha}).`);
    return found;
  };
  const from = commit(range.from);
  const to = commit(range.to);
  if (!repository.isAncestor(to, head)) {
    throw fail('invalid', 'range_outside_pr', `Refused: --range ends outside PR #${number} (${range.to}).`);
  }
  if (from === to || !repository.isAncestor(from, to)) {
    throw fail('invalid', 'range_not_ancestor',
      `Refused: --range must start at an earlier commit of the same history (${range.from}..${range.to}).`);
  }
  return { from, to };
}

/**
 * @param {object} ports
 * @param {import('../ports').PullRequests} ports.pullRequests
 * @param {import('../ports').Repository} ports.repository
 * @param {import('../ports').OpenWorkspace} ports.openWorkspace
 * @param {import('../ports').Reviewer} ports.reviewer
 * @param {import('../ports').RenderComment} ports.renderComment
 */
function createReviewService({ pullRequests, repository, openWorkspace, reviewer, renderComment }) {
  /**
   * @param {import('../ports').ReviewRequest} request
   * @returns {import('../ports').ReviewOutcome}
   */
  function reviewPullRequest(request) {
    const pr = pullRequests.read(request.target);
    const { base } = repository.fetchPullRequest(pr);
    const range = resolveRange(repository, request.range, { base, head: pr.head, number: pr.number });
    const workspace = openWorkspace();
    try {
      repository.exportCommit(range.to, workspace.repoDir);
      workspace.write('diff.patch', repository.diff(range));
      workspace.write('log.txt', repository.log(range));
      const changed = repository.changedFiles(range);
      const rules = ruleFiles(repository.exportDocs(base, workspace.baseDir), changed.map((file) => file.path));
      const run = reviewer.review({
        pr, range, repoDir: workspace.repoDir, contextDir: workspace.contextDir, ruleFiles: rules,
      });
      const body = renderComment({
        pr: { number: pr.number, url: pr.url },
        range,
        changed,
        review: applySeverity(run.review, { reviewMdOnBase: workspace.hasDoc('REVIEW.md') }),
        model: run.modelName,
        effort: run.effort,
        contract: run.contract,
        pathExists: workspace.hasFile,
        ruleFiles: rules,
        docExists: workspace.hasDoc,
      });
      const usage = { model: run.model, effort: run.effort, costUsd: run.costUsd, durationMs: run.durationMs };
      if (!request.post) return { posted: false, body, usage };
      if (pullRequests.read(request.target).head !== pr.head) {
        throw fail('conflict', 'pr_head_moved', `PR #${pr.number} head moved during the review; nothing posted. Run again.`);
      }
      return { posted: true, url: pullRequests.comment(pr.url, body), body, usage };
    } finally {
      workspace.remove();
    }
  }

  return { reviewPullRequest };
}

module.exports = { createReviewService };
