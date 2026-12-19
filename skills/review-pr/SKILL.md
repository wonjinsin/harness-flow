---
name: review-pr
description: Use when the user asks to review a GitHub pull request named by number or URL, or to post a review comment on one.
---

# Review PR

Two fresh reviewers read the pull request in parallel. You are the lead: you pin
the change, judge what they report, and write one comment. Stay lean. The
reviewers read the diff and their role files; you do not.

## 1. Pin the change

From a checkout of the PR's repository, with an authenticated `gh`:

```bash
gh pr view <PR> --json number,title,body,url,baseRefName,headRefOid
git fetch --no-tags <remote> <baseRefName> refs/pull/<number>/head
git merge-base <remote>/<baseRefName> <headRefOid>
git diff --numstat <FROM>..<TO>
```

- `<remote>` is the one whose URL is the PR's repository.
- `TO` is `headRefOid`, `FROM` is the merge base, and `BASE` is
  `<remote>/<baseRefName>`. When the user names the commits to review, use those
  and refuse a range that is not part of the PR.
- When the description links an issue, read it with its comments:
  `gh issue view <n> --json title,body,comments`.
- Never check out the pull request or run its code.
- When the PR cannot be read or the diff is empty, say why and stop.

## 2. Start both reviewers

Use the harness's native sub-agent mechanism to start both in parallel before
waiting for either result, each in a fresh context. Their role files are
`agents/spec-review.md` and `agents/structure-review.md`. Send each this prompt,
filled in:

```text
Read <this skill's directory>/<role file>, then review this pull request as it says.
PR #<number> <url>
FROM=<sha> TO=<sha> BASE=<ref>
<pr-title>...</pr-title>
<pr-description>...</pr-description>
<linked-issue>title, body, and comments, oldest first</linked-issue>
```

Pass the scope only. Leave out focus areas, severity guidance, "already
approved", and a wanted verdict. Tell the user what you left out and that intent
belongs in the PR description, which the reviewers read.

If a reviewer fails, start it once more. If it fails again, report that and
stop; do not do its review yourself.

## 3. Judge the findings

Open the code at `TO` for each blocking finding and each one you doubt, all in one
command. Do not open the rest. Merge two findings only when they name the same
defect. Drop a finding when:

- it is hypothetical: "What if someone passes null here?" is only a finding if the
  caller can actually pass null. Trace the call site.
- it asks for an abstraction, and the code does not need to change in a second way
- it amounts to "I prefer a different approach" without a concrete problem with
  the current approach
- it is about code the author didn't write or modify, or a pattern that is
  consistent with the rest of the codebase
- it only says the change differs from an older ticket after the decision changed

Don't dismiss findings just because they're uncomfortable. Be especially careful
about dismissing security findings and correctness bugs. Add no findings of your
own, and never drop one to shorten the comment.

## 4. Write the comment

Follow [templates/comment-format.md](templates/comment-format.md) exactly. The
comment is a document for GitHub: chat style modes and their list limits do not
apply to it.

## 5. Report

Show the whole comment in your reply. Below it, under `걸러낸 지적`, give each
dropped finding one line with the reason; leave the heading out when there is none.

Post only when the user asked for the review on the PR. Read `headRefOid` again
first; if it moved, post nothing and say so. Then post the comment once with
`gh pr comment <url> --body-file -` and give the URL. Post nothing else.
