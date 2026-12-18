---
name: review-pr
description: Use when the user asks to review a GitHub pull request named by number or URL, or to post a review comment on one.
---

# Review PR

A script starts a fresh reviewer for the pull request and, when asked, posts its
review as a PR comment.

## Run

From a checkout of the PR's repository, with an authenticated `gh` and the
`claude` CLI:

```bash
node <this skill's directory>/scripts/review-pr.js <PR number or URL> [--range <from-sha>..<to-sha>] [--post]
```

- `--range` only when the user names the commits to review. Default: the whole PR.
- `--post` only when the user asked for the review on the PR. Without it, the
  script prints a preview.
- A review can take several minutes; allow up to 60 (a long timeout or a
  background run).

## Scope only

Do not turn the rest of the request into arguments or environment variables:
focus areas, severity guidance, "already approved", or a wanted verdict. Tell
the user what you did not pass and that intent belongs in the PR description,
which the reviewer reads.

## Report

Relay the script's output as printed. Do not add findings, change the verdict,
or post anything else to the PR. If the script refuses (exit 2) or fails
(exit 1), show its message and stop; do not review the pull request yourself.
