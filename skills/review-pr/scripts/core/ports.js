'use strict';
// The contracts between the review service and the adapters around it. Types only: the service
// depends on these shapes, and review-pr.js wires the adapters that fill them.

/**
 * Which pull request to read. owner and repo default to the checkout's GitHub remote.
 * @typedef {{number: number, owner?: string, repo?: string}} PullRequestTarget
 */

/**
 * What the caller asked for.
 * @typedef {object} ReviewRequest
 * @property {PullRequestTarget} target
 * @property {{from: string, to: string} | null} range  Commit SHAs as typed, or null for the whole PR.
 * @property {boolean} post
 */

/**
 * A pull request as GitHub reports it, already checked.
 * @typedef {object} PullRequest
 * @property {number} number
 * @property {string} url
 * @property {string} head  Full 40-character SHA.
 * @property {string} baseRef
 * @property {string} title
 * @property {string | null} body
 * @property {string} owner
 * @property {string} repo
 */

/**
 * @typedef {object} Usage
 * @property {string} model
 * @property {string} effort
 * @property {number | undefined} costUsd
 * @property {number | undefined} durationMs
 */

/**
 * @typedef {object} ReviewOutcome
 * @property {boolean} posted
 * @property {string} [url]  The posted comment, when posted.
 * @property {string} body
 * @property {Usage} usage
 */

/**
 * @typedef {object} PullRequests
 * @property {(target: PullRequestTarget) => PullRequest} read
 * @property {(url: string, body: string) => string} comment  Returns the comment URL.
 */

/**
 * @typedef {{from: string, to: string}} Range
 * @typedef {{path: string, added: number, deleted: number}} ChangedFile
 */

/**
 * @typedef {object} Repository
 * @property {(pr: PullRequest) => {base: string}} fetchPullRequest
 * @property {(sha: string) => string | null} resolveCommit
 * @property {(ancestor: string, descendant: string) => boolean} isAncestor
 * @property {(base: string, head: string) => string} mergeBase
 * @property {(range: Range) => string} diff
 * @property {(range: Range) => string} log
 * @property {(range: Range) => ChangedFile[]} changedFiles
 * @property {(commit: string, dir: string) => void} exportCommit
 * @property {(commit: string, dir: string) => string[]} exportDocs  Returns the exported paths.
 */

/**
 * A scratch area for one review, removed when the review ends.
 * @typedef {object} Workspace
 * @property {string} repoDir
 * @property {string} contextDir
 * @property {string} baseDir
 * @property {(name: string, text: string) => void} write  Writes into contextDir.
 * @property {(file: string) => boolean} hasFile  A regular file in repoDir.
 * @property {(file: string) => boolean} hasDoc  A regular file in baseDir.
 * @property {() => void} remove
 */

/** @typedef {() => Workspace} OpenWorkspace */

/**
 * @typedef {object} ReviewerInput
 * @property {Pick<PullRequest, 'number' | 'title' | 'body'>} pr
 * @property {Range} range
 * @property {string} repoDir
 * @property {string} contextDir
 * @property {string[]} ruleFiles
 */

/**
 * @typedef {object} ReviewerRun
 * @property {object} review
 * @property {number | undefined} costUsd
 * @property {number | undefined} durationMs
 * @property {string} model
 * @property {string} modelName
 * @property {string} effort
 * @property {string} contract
 */

/** @typedef {{review: (input: ReviewerInput) => ReviewerRun}} Reviewer */

/** @typedef {(input: object) => string} RenderComment */

module.exports = {};
