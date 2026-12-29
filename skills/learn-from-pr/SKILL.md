---
name: learn-from-pr
description: Use when the user asks to learn from recent pull request reviews, or to turn repeated review comments into project rules in AGENTS.md, CLAUDE.md, or a rules folder.
---

# Learn from PR

Find what reviewers keep correcting, and change the project's instructions only
there. Five lessons in a run is a limit, not a target, and no change is a valid
result.

## 1. Gather

Cover the last 7 days unless the user names a range. In a checkout of the repository,
fetch the comments in two calls and keep the output in temporary files:

```bash
gh api "repos/{owner}/{repo}/pulls/comments?since=<start>T00:00:00Z&per_page=100" --paginate \
  --jq '.[] | {pr: (.pull_request_url | split("/") | last), id, reply_to: .in_reply_to_id, at: .created_at, by: .user.login, path, body}'
gh pr list --state all --limit 1000 --search "updated:>=<start>" \
  --json number,title,author,state,reviews,comments
```

Read what people wrote in full, and each review thread that a person answered. Of the
other comments by review bots, print only the first 150 characters each, and open one
in full only when it may belong to a candidate below. Skip pull requests from
dependency bots, and do not open diffs or code yet. Only read from GitHub: never
post, push, or open a pull request.

## 2. Count

Read the project's instruction files: `AGENTS.md`, `CLAUDE.md`, the rules folder, such
as `.claude/rules/`, and `REVIEW.md`. Read `docs/pr-lessons/lessons.md` too when it
exists. That file is the tally: lessons that are not a rule, with their pull requests.

- Two comments are the same lesson only when one short rule would have prevented
  both.
- Count pull requests, not comments, and none that the tally already has.
- Only a lesson from two or more pull requests, the tally included, is a candidate,
  however serious a single one looks.
- What the tally marks as declined is a candidate again only after two pull requests
  newer than that date.

## 3. Filter

Drop a candidate when:

- its comments were withdrawn or declined in the replies. A comment that nobody has
  answered yet still counts;
- it is a one-time state, such as a release freeze;
- the code already shows it, or an instruction already says it in other words;
- a linter, a formatter, or a test can catch it. Propose that check instead;
- it would not change what someone does next month in a file these pull requests
  did not touch.

If more than five remain, keep the five seen in the most pull requests.

## 4. Write

State the principle the pull requests share, as one "do X" or "do not do Y" sentence
with the condition that says when it applies. Leave out pull request numbers, people,
and names that only one change used.

Then fit it into the instruction files, in this order:

1. Delete. In each file that you are about to change, find the lines that these
   reviews show to be wrong, and the lines that another line already says. Merge what
   only the deleted line said into the line that stays. Leave every other line.
   Deletions do not count toward the five.
2. Rewrite. When a line already covers part of the lesson, write that line again so
   that it says both. Keep its conditions, exceptions, and numbers.
3. Add. Only when no line covers any of it, add one line to an existing section:
   - A lesson for some paths only: the rules file that covers those paths. When the
     rules folder has none, propose a new file there with the paths in its frontmatter.
   - Any other lesson for writing code, or when there is no rules folder: `CLAUDE.md`,
     or `AGENTS.md` when `CLAUDE.md` only imports it or does not exist.
   - A lesson on how to review, such as what not to report: `REVIEW.md`, which loads
     only in reviews. Without one, do not create it: list the line with the proposed
     checks.

For each change that makes the text longer, say in one sentence what the added text
prevents. If you cannot, drop the change. Then cut each added word without which a
reader would still do the same.

## 5. Ask, then apply

Show all changes at once, deletions too. Give each an ID, its pull requests or the line
that repeats it, the file, the text before and after, and what any added text prevents.
List proposed checks apart. Ask which IDs to apply, then apply only those, exactly as
shown. Do not commit.

## 6. Update the tally

Do this after the answer, also when there was no change. One line per lesson:
`- <lesson> | #<pr> <date>, #<pr> <date>`.

- Add the candidates that step 3 left over, and a lesson seen once only when it would
  pass step 3 on its second sighting.
- Add what the user declined, checks too, with `| declined <date>` at the end.
- Remove a lesson when its rule was applied or its latest date is over 60 days old.
- Keep at most 25 lessons, the likeliest to come back.
