---
name: implement
description: Use when code changes are ready to execute because requirements and acceptance criteria are settled.
---

# Implement

Implement settled work in the current checkout.

## Before you start

Accept one settled implementation input. It contains the desired change, scope and constraints,
acceptance criteria, optional ordered tasks, and optional reproducer plus confirmed
root-cause evidence.

If a missing detail would materially change the implementation, ask one or two
settling questions. Otherwise proceed without reopening settled decisions or
routine check-ins. Preserve unrelated existing work and stay inside scope.

## Work

Before the first test, find the code that already does this job, or a wider or
narrower form of it. Settle how that code looks when the new case is one of its
normal inputs, as if the requirement had been there from the start, and change
it to that. Add a function only for a job that nothing does yet; do not leave a
second path for one task.

Order work as small units that each end in a state you can check, and do not
advance until the current one is green. An ordered task is one unit.
Without ordered tasks, split the change into units yourself.

For each unit:

1. Load `harness-flow:test-driven-development` and implement each behavior Red → Green → Refactor.
   For a confirmed bug, turn the reproducer into the first failing test.
2. Make the smallest change that reaches that shape and satisfies the settled
   requirements. Run focused tests and applicable formatting throughout.
3. Before every commit, load `harness-flow:deslop` again, even if it is already
   loaded, and apply it to the unit's uncommitted changes, new files included,
   instead of the diff against main.
4. Create a Conventional Commit for the unit, then start the next one.

After the last unit, treat everything since the commit before the first unit as
one range. It is already committed, so name the range when you load a skill on it:

1. Load the harness's built-in `simplify` skill on the whole range. Keep behavior
   unchanged, rerun the focused tests, and commit its edits separately.
2. Then load the harness's built-in `code-review` skill on the same range, once.
   Fix the confirmed defects this change introduced, each with a failing test first,
   then deslop and commit the fixes separately.
3. Run typechecking, build checks, and the relevant full test suite once.
4. Check the result against every acceptance criterion and inspect changed files
   for unintended work. Deslop and commit any resulting fix separately.

When the harness has no such built-in skill, do that pass yourself over the same
range and say so in the report.

Do not claim completion while relevant checks fail. Fix failures caused by the
change. If a requirement conflict, unrelated existing failure, environment
problem, user-owned change collision, or invalidated root-cause hypothesis blocks
confident completion, stop and report the exact evidence. Return an invalidated
root-cause hypothesis to `harness-flow:systematic-debugging` instead of layering
on a speculative fix.

## Finish

Report what changed, the review findings you fixed and the ones you left,
verification commands and results, and any remaining limits.
