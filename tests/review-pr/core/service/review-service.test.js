'use strict';
const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { createReviewService } = require('../../../../skills/review-pr/scripts/core/service/review-service');
const { REVIEW } = require('../../review-samples');

// A small history: BASE ← MID ← HEAD is the PR; SIDE branches off BASE and is not in it.
const BASE = '1'.repeat(40);
const MID = '2'.repeat(40);
const HEAD = '3'.repeat(40);
const SIDE = '4'.repeat(40);
const PARENTS = { [BASE]: null, [MID]: BASE, [HEAD]: MID, [SIDE]: BASE };
const CHANGED = [{ path: 'store/payments/charge.js', added: 3, deleted: 1 }];

function pullRequestsWith({ heads = [HEAD] } = {}) {
  let reads = 0;
  const double = {
    comments: [],
    read(target) {
      const head = heads[Math.min(reads, heads.length - 1)];
      reads += 1;
      return {
        number: target.number, url: `https://github.com/acme/shop/pull/${target.number}`, head,
        baseRef: 'main', title: 'Charge minimum', body: 'Allow 100 cents.', owner: 'acme', repo: 'shop',
      };
    },
    comment(url, body) {
      double.comments.push({ url, body });
      return `${url}#issuecomment-1`;
    },
  };
  return double;
}

function repositoryWith({ parents = PARENTS, docs = [] } = {}) {
  const lineOf = (sha) => {
    const line = [];
    for (let commit = sha; commit; commit = parents[commit]) line.push(commit);
    return line;
  };
  return {
    exports: [],
    fetchPullRequest: () => ({ base: BASE }),
    resolveCommit(sha) {
      const matches = Object.keys(parents).filter((commit) => commit.startsWith(sha));
      return matches.length === 1 ? matches[0] : null;
    },
    isAncestor: (ancestor, descendant) => lineOf(descendant).includes(ancestor),
    mergeBase: (base, head) => lineOf(head).find((commit) => lineOf(base).includes(commit)),
    diff: ({ from, to }) => `diff ${from}..${to}`,
    log: ({ from, to }) => `log ${from}..${to}`,
    changedFiles: () => CHANGED,
    exportCommit(commit, dir) {
      this.exports.push({ commit, dir });
    },
    exportDocs(commit, dir) {
      this.exports.push({ commit, dir });
      return docs;
    },
  };
}

function workspaceWith({ docs = [] } = {}) {
  return {
    opened: false,
    removed: false,
    written: {},
    repoDir: '/work/repo',
    contextDir: '/work/context',
    baseDir: '/work/context/base',
    write(name, text) {
      this.written[name] = text;
    },
    hasFile: (file) => file === CHANGED[0].path,
    hasDoc: (file) => docs.includes(file),
    remove() {
      this.removed = true;
    },
  };
}

function reviewerWith({ review = REVIEW, error } = {}) {
  return {
    inputs: [],
    review(input) {
      this.inputs.push(input);
      if (error) throw error;
      return {
        review, costUsd: 0.42, durationMs: 61000,
        model: 'claude-opus-5-5', modelName: 'Opus 5.5', effort: 'high', contract: 'c0ffee000000',
      };
    },
  };
}

function rendererWith() {
  return {
    inputs: [],
    render(input) {
      this.inputs.push(input);
      return 'BODY';
    },
  };
}

function serviceWith({
  pullRequests = pullRequestsWith(), repository = repositoryWith(), workspace = workspaceWith(),
  reviewer = reviewerWith(), renderer = rendererWith(),
} = {}) {
  return createReviewService({
    pullRequests,
    repository,
    openWorkspace: () => {
      workspace.opened = true;
      return workspace;
    },
    reviewer,
    renderComment: (input) => renderer.render(input),
  });
}

function requestFor({ range = null, post = false } = {}) {
  return { target: { number: 7 }, range, post };
}

describe('review service', () => {
  it('preview: reviews the whole PR from its merge base and posts nothing', () => {
    const pullRequests = pullRequestsWith();
    const reviewer = reviewerWith();
    const outcome = serviceWith({ pullRequests, reviewer }).reviewPullRequest(requestFor());
    assert.deepEqual(outcome, {
      posted: false, body: 'BODY',
      usage: { model: 'claude-opus-5-5', effort: 'high', costUsd: 0.42, durationMs: 61000 },
    });
    assert.deepEqual(reviewer.inputs[0].range, { from: BASE, to: HEAD });
    assert.deepEqual(pullRequests.comments, []);
  });

  it('post: comments once on the PR and returns the comment URL', () => {
    const pullRequests = pullRequestsWith();
    const outcome = serviceWith({ pullRequests }).reviewPullRequest(requestFor({ post: true }));
    const url = 'https://github.com/acme/shop/pull/7';
    assert.deepEqual(pullRequests.comments, [{ url, body: 'BODY' }]);
    assert.equal(outcome.posted, true);
    assert.equal(outcome.url, `${url}#issuecomment-1`);
  });

  it('post: a head that moved during the review is a conflict and posts nothing', () => {
    const pullRequests = pullRequestsWith({ heads: [HEAD, SIDE] });
    assert.throws(() => serviceWith({ pullRequests }).reviewPullRequest(requestFor({ post: true })), {
      kind: 'conflict', code: 'pr_head_moved',
      message: 'PR #7 head moved during the review; nothing posted. Run again.',
    });
    assert.deepEqual(pullRequests.comments, []);
  });

  it('whole PR: a head already in the base branch is a conflict and opens no workspace', () => {
    const workspace = workspaceWith();
    const service = serviceWith({ pullRequests: pullRequestsWith({ heads: [BASE] }), workspace });
    assert.throws(() => service.reviewPullRequest(requestFor()), {
      kind: 'conflict', code: 'pr_no_changes', message: 'PR #7 has no changes against its base branch',
    });
    assert.equal(workspace.opened, false);
  });

  it('range: short SHAs inside the PR resolve to full commits', () => {
    const reviewer = reviewerWith();
    serviceWith({ reviewer }).reviewPullRequest(requestFor({ range: { from: '1111111', to: '2222222' } }));
    assert.deepEqual(reviewer.inputs[0].range, { from: BASE, to: MID });
  });

  it('range: an unknown commit is refused as invalid', () => {
    const service = serviceWith({ repository: repositoryWith({ parents: { [HEAD]: null } }) });
    const range = { from: '1111111', to: HEAD };
    assert.throws(() => service.reviewPullRequest(requestFor({ range })), {
      kind: 'invalid', code: 'range_unknown_commit',
      message: 'Refused: --range names an unknown commit (1111111).',
    });
  });

  it('range: an end outside the PR is refused as invalid', () => {
    const range = { from: '1111111', to: '4444444' };
    assert.throws(() => serviceWith().reviewPullRequest(requestFor({ range })), {
      kind: 'invalid', code: 'range_outside_pr', message: 'Refused: --range ends outside PR #7 (4444444).',
    });
  });

  it('range: a start that is not an earlier commit of the same history is refused as invalid', () => {
    for (const [from, to] of [['2222222', '2222222'], ['3333333', '2222222'], ['4444444', '3333333']]) {
      assert.throws(() => serviceWith().reviewPullRequest(requestFor({ range: { from, to } })), {
        kind: 'invalid', code: 'range_not_ancestor',
        message: `Refused: --range must start at an earlier commit of the same history (${from}..${to}).`,
      }, `${from}..${to}`);
    }
  });

  it('context: the reviewer gets the head tree, the diff, the log, and the rule files that cover the change', () => {
    const repository = repositoryWith({ docs: ['CLAUDE.md', 'README.md', 'docs/AGENTS.md', 'store/CLAUDE.md'] });
    const workspace = workspaceWith();
    const reviewer = reviewerWith();
    serviceWith({ repository, workspace, reviewer }).reviewPullRequest(requestFor());
    assert.deepEqual(repository.exports, [
      { commit: HEAD, dir: '/work/repo' }, { commit: BASE, dir: '/work/context/base' },
    ]);
    assert.deepEqual(workspace.written, { 'diff.patch': `diff ${BASE}..${HEAD}`, 'log.txt': `log ${BASE}..${HEAD}` });
    const { pr, repoDir, contextDir, ruleFiles } = reviewer.inputs[0];
    assert.deepEqual({ number: pr.number, title: pr.title, body: pr.body, repoDir, contextDir, ruleFiles }, {
      number: 7, title: 'Charge minimum', body: 'Allow 100 cents.',
      repoDir: '/work/repo', contextDir: '/work/context', ruleFiles: ['CLAUDE.md', 'store/CLAUDE.md'],
    });
  });

  it('comment: renders the reviewed range with the reviewer that ran', () => {
    const renderer = rendererWith();
    serviceWith({ renderer }).reviewPullRequest(requestFor());
    const { pr, range, changed, model, effort, contract, pathExists } = renderer.inputs[0];
    assert.deepEqual({ pr, range, changed, model, effort, contract }, {
      pr: { number: 7, url: 'https://github.com/acme/shop/pull/7' }, range: { from: BASE, to: HEAD },
      changed: CHANGED, model: 'Opus 5.5', effort: 'high', contract: 'c0ffee000000',
    });
    assert.equal(pathExists(CHANGED[0].path), true);
  });

  it('severity: a rule finding blocks only when REVIEW.md is on the base branch', () => {
    const review = { ...REVIEW, findings: [{ ...REVIEW.findings[0], failure_scenario: '' }] };
    const severityWith = (docs) => {
      const renderer = rendererWith();
      serviceWith({ workspace: workspaceWith({ docs }), reviewer: reviewerWith({ review }), renderer })
        .reviewPullRequest(requestFor());
      return renderer.inputs[0].review.findings[0].severity;
    };
    assert.equal(severityWith(['REVIEW.md']), 'blocking');
    assert.equal(severityWith([]), 'suggestion');
  });

  it('cleanup: the workspace is removed after a preview, a post, and a failed review', () => {
    for (const post of [false, true]) {
      const workspace = workspaceWith();
      serviceWith({ workspace }).reviewPullRequest(requestFor({ post }));
      assert.equal(workspace.removed, true, `post: ${post}`);
    }
    const error = new Error('reviewer crashed');
    const workspace = workspaceWith();
    const service = serviceWith({ workspace, reviewer: reviewerWith({ error }) });
    assert.throws(() => service.reviewPullRequest(requestFor()), (thrown) => thrown === error);
    assert.equal(workspace.removed, true);
  });
});
