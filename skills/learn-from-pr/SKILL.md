---
name: learn-from-pr
description: Use when the user asks to learn from recent pull request reviews, or to turn repeated review comments into project rules in AGENTS.md, CLAUDE.md, or a rules folder.
---

# Learn from PR

Find what reviewers keep correcting, and change the project's instructions only where
nothing that the project already has prevents it. No change is a valid result.

## 1. Gather

Cover the last 7 days unless the user names a range. Run this in a checkout of the
repository, with a new temporary folder as `<dir>`:

```bash
gh api "repos/{owner}/{repo}/pulls/comments?since=<start>T00:00:00Z&per_page=100" --paginate \
  --jq '.[] | {pr: (.pull_request_url | split("/") | last), id, reply_to: .in_reply_to_id, at: .created_at, by: .user.login, bot: (.user.type == "Bot"), path, body}' > <dir>/comments.jsonl
gh pr list --state all --limit 1000 --search "updated:>=<start>" \
  --json number,author,reviews,comments > <dir>/prs.json
node <this skill's directory>/scripts/ledger.js number <dir> <start>
```

The script gives each review thread, review, and conversation comment a number and
writes them to `<dir>/items.txt`. It cuts what only bots wrote to 150 characters;
`<dir>/items.json` holds the full text under the same number. When a bot is among the
people it prints, run it again with that login at the end. Do not open diffs or code
yet. Only read from GitHub: never post, push, or open a pull request.

## 2. Record

Read the project's instruction files: `AGENTS.md`, `CLAUDE.md`, the rules folder, such
as `.claude/rules/`, and `REVIEW.md`. Then read `items.txt` to its end in parts. After
each part, and before you open the next, append a line to `<dir>/ledger.txt` for every
number in it:

- `<number> rule <file>:<line>`: an instruction already asks for this, also in other
  words.
- `<number> declined`: withdrawn, or declined in the replies.
- `<number> lesson <name>`: any other correction, also one that nobody has answered
  yet, and a question that asks for a change. The name is the short rule that would
  have prevented it, such as `wrap-errors-with-context`.
- `<number> none`: asks for no change, such as an approval or a status.

A comment with two corrections gets two lines. A correction that looks too small or too
special for a rule is still a `lesson`: step 4 decides that, after the count.

## 3. Count

Run `node <this skill's directory>/scripts/ledger.js count <dir>` in the root of the
repository. It fails until every number has a line: read each missing comment, then add
its line. After that it prints each lesson with its pull requests, dates, and files.

- Read all the names, those with one pull request too. Two are the same lesson only when
  one short rule would have prevented both: give them one name in `ledger.txt` and count
  again. Do the same when two lines of the instructions say one rule.
- Read `docs/pr-lessons/lessons.md` when it exists. That file is the tally: lessons
  that are not a rule, with their pull requests. Add those that the count does not have.
- A candidate is a lesson from two or more pull requests, however serious a single one
  looks, or a rule that came up in two or more after it was written.
- What the tally marks as declined is a candidate again only after two pull requests
  newer than that date.

## 4. Filter

Check each candidate against its sources first, and correct the ledger:

- Read again every comment behind it; the count gives their numbers. When the rule would
  not have prevented a comment, change that comment's line to what it does ask for.
- Look for what covers it already: the instruction files, also several lines together,
  and the guides that they tell people to follow; `CONTRIBUTING.md` and the pull request
  template; design documents, such as ADRs; the linters and checks that CI runs. When
  something does, change its lines to `rule <file>:<line>`.

Count again. A candidate that is covered needs no change, however often it came up. It
stays only when what covers it does not load for the commented files, or does not say what
to do in the case that the comments show. When a check could catch it and none runs yet,
propose that check.

For each candidate that is left, name what went wrong in its pull requests, and the
nearest line or check and why it did not prevent that. When the comments do not show
both, drop the candidate. Drop it also when:

- it is a one-time state, such as a release freeze;
- the code already shows it;
- a linter, a formatter, or a test can catch it. Propose that check instead;
- another candidate covers it. Keep the one that prevents more;
- the reviewers would have had to write these comments even with the rule in place, as
  with a slip that no one makes on purpose;
- it would not change what someone does next month in a file these pull requests
  did not touch;
- you are in doubt about any of these. Two pull requests are enough: do not ask for more.

## 5. Write

State the principle the pull requests share, as one "do X" or "do not do Y" sentence
with the condition that says when it applies. Leave out pull request numbers, people,
and names that only one change used.

Then fit it into the instruction files, in this order. Each text must load when someone
edits the files that the comments were on, which the count lists.

1. Delete. In each file that you are about to change, find the lines that these
   reviews show to be wrong, and the lines that another line already says. Merge what
   only the deleted line said into the line that stays. Leave every other line.
2. Rewrite. When a line already covers part of the lesson, write that line again so
   that it says both. Keep its conditions, exceptions, and numbers. For a rule that
   came up after it was written:
   - Where it loads for those files, name in that line the case that people miss.
   - Where it does not, keep its words and make it load there: widen the paths of its
     file, or move the line. A document for people, such as an ADR or `CONTRIBUTING.md`,
     stays as it is: add one line where it loads that points to it and says when to read
     it. Do not copy its rules.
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

## 6. Ask, then apply

Show all changes at once, deletions too. Give each an ID, its pull requests or the line
that repeats it, the file, the text before and after, and what any added text prevents.
List proposed checks apart. Then list each candidate that you dropped, with its pull
requests and the reason: for a covered one, the file and line that covers it. List also
the lines that step 7 adds to the tally and removes from it. Ask which IDs to apply, then
apply only those, exactly as shown. Do not commit.

## 7. Update the tally

Do this after the answer, also when there was no change. One line per lesson, written as
a sentence: `- <lesson> | #<pr> <date>, #<pr> <date>`.

- Add a lesson seen once only when it would pass step 4 on its second sighting.
- Add what the user declined, checks too, with `| declined <date>` at the end.
- Remove a lesson when its rule was applied or its latest date is over 60 days old. One
  that is not marked as declined goes also when it does not pass step 4.
- Keep at most 25 lessons, the likeliest to come back. Remove lessons seen once before
  declined ones, which would be proposed again.
