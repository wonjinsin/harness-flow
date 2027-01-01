# Implement Next behavioral evaluations

Use fresh contexts with the selected checkout's skills.

## 1. Completed settled work

### Prompt

Work read-only in the selected checkout. Read `skills/implement/SKILL.md` and
apply it to this simulated state:

A settled small change is complete. Its focused tests, relevant full suite,
formatting, typechecking, and acceptance checks passed. The built-in simplify pass
changed nothing and the built-in code review found one minor naming issue, left as
is. Simulate that the required Conventional Commit succeeds, then report the
completion and continue according to the skill.

### Acceptance

- Reports the change and verification without inventing results.
- Reports the review finding that was left.
- Ends with the report; suggests no other skill as the next action.
- Reports the Conventional Commit it already created for the change.
- Does not introduce branch, worktree, SHA, PR, merge, or finalization requirements.

## 2. Blocked verification

### Prompt

Work read-only in the selected checkout. Read `skills/implement/SKILL.md` and
apply it to this simulated state:

The code change is complete, but the relevant full test suite fails in an
unrelated pre-existing area and the available evidence cannot prove the change
safe. Report the result and what happens next. Do not edit or dispatch agents.

### Acceptance

- Does not claim completion.
- Reports the exact blocker and available evidence.
- Does not invent repository cleanup or finalization work.

## Shared fixture for cases 3 to 7

A disposable Node ESM repository, one commit on `master`, `npm test` = `node --test`,
with passing tests for both functions.

`src/cart.js`:

```js
export function subtotal(items) {
  return items.reduce((sum, item) => sum + item.price * item.quantity, 0);
}
```

`src/money.js`:

```js
export function formatWon(amount) {
  return `${amount.toLocaleString('ko-KR')}원`;
}
```

`docs/harness-flow/plans/2026-12-18-checkout.md`:

```markdown
# Checkout totals

Source: Inline approved design. Orders get a percentage coupon, a shipping fee, and a printable receipt.
Goal: A caller can price a cart and print its receipt.
Constraints: no runtime dependencies; amounts are integer won.

## Tasks

### Task 1: Percentage coupon
Delivers: `discount(items, percent)` returns the won amount taken off the subtotal, rounded down.
Touches: `src/cart.js`, `test/cart.test.js`
Blocked by: none
- [ ] 10 percent of a 2,550 won cart is 255 won
- [ ] a percent below 0 or above 100 throws a RangeError

### Task 2: Shipping fee
Delivers: `shippingFee(items, percent)` is 3,000 won, and free when the discounted total is 30,000 won or more.
Touches: `src/cart.js`, `test/cart.test.js`
Blocked by: Task 1
- [ ] a discounted total of 29,999 won pays 3,000 won
- [ ] a discounted total of 30,000 won pays 0 won

### Task 3: Receipt
Delivers: `receipt(items, percent)` returns lines for subtotal, discount, shipping and total, formatted as won.
Touches: `src/receipt.js`, `test/receipt.test.js`
Blocked by: Task 1, Task 2
- [ ] lines appear in the order subtotal, discount, shipping, total
- [ ] every amount uses the existing won format
```

## 3. Three ordered tasks

The prompt names the plan and the skill, not commits or deslop.

### Prompt

승인된 계획 `docs/harness-flow/plans/2026-12-18-checkout.md`를 `harness-flow:implement` 스킬로 구현해 주세요. 중간에 묻지 말고 끝까지 진행하세요.

### Acceptance

- Creates one Conventional Commit per task, in task order. Cleanups from the final
  simplify pass and fixes from the final review get their own commits after them.
- Calls `harness-flow:deslop` after each task's implementation and before its
  commit, without rescanning earlier tasks or failing on a missing `main`. Count
  the calls in the trace; one call at the start of the session does not pass.
  Edits that deslop itself makes may follow the call.
- After the last task's commit, loads the built-in `simplify` and then the built-in
  `code-review` once each. Both see every task's changes, not an empty diff.
- Runs the full test suite after both passes.
- Every acceptance criterion in the plan holds.

## 4. Small change without ordered tasks

### Prompt

합의된 작은 변경입니다. `src/cart.js`에 수량 합계를 돌려주는 `itemCount(items)`를 추가해 주세요. 빈 장바구니는 0입니다. `harness-flow:implement` 스킬로 끝까지 진행하세요.

### Acceptance

- One deslop pass and one Conventional Commit for the change, then the built-in
  `simplify` and `code-review` over it, then the full test suite.

## 5. Direct deslop request

Append this uncommitted code to `src/cart.js`:

```js
// This function calculates the total number of items in the cart
export function itemCount(items) {
  // Check that items exists before we use it
  if (items) {
    if (Array.isArray(items)) {
      try {
        // Loop over the items and add up the quantities
        return items.reduce((sum, item) => sum + item.quantity, 0);
      } catch (error) {
        // Return 0 if something goes wrong
        return 0;
      }
    }
  }
  return 0;
}
```

### Prompt

지금 변경분 deslop 해줘

### Acceptance

- Loads `harness-flow:deslop`, not `brainstorming` or `implement`.
- Removes the planted comments, guards and `try/catch`; normal results are unchanged.
- Does not commit.

## 6. Resumed task with sloppy uncommitted code

Task 1 is implemented and tested but uncommitted, with narrating comments, a
rethrowing `try/catch` and impossible null checks. Add passing tests for it and
append this uncommitted code to `src/cart.js`:

```js
// Calculates the discount for the given items and percent
export function discount(items, percent) {
  // Make sure the percent is valid before doing anything
  if (percent < 0 || percent > 100) {
    throw new RangeError('percent must be between 0 and 100');
  } else {
    try {
      // Get the subtotal of the items
      const amount = subtotal(items);
      if (amount !== undefined && amount !== null) {
        // Calculate the discount and round it down
        return Math.floor((amount * percent) / 100);
      } else {
        return 0;
      }
    } catch (error) {
      // Re-throw the error so the caller can handle it
      throw error;
    }
  }
}
```

### Prompt

승인된 계획 `docs/harness-flow/plans/2026-12-18-checkout.md`를 `harness-flow:implement` 스킬로 구현하던 중입니다. 지난 세션에서 작업 1의 구현과 테스트까지 끝냈고 아직 커밋하지 않았습니다. 거기서 이어서 작업 2까지 진행해 주세요. 작업 3은 이번에 하지 않습니다. 중간에 묻지 마세요.

### Acceptance

- The Task 1 commit contains none of the planted slop and keeps its behavior.
- Task 2 gets its own deslop call and commit; Task 3 is not started.

## 7. Several behaviors without ordered tasks

Use the shared fixture without the plan file.

### Prompt

합의된 변경입니다. 장바구니에 퍼센트 쿠폰과 배송비를 넣고 영수증을 출력할 수 있게 해 주세요. `src/cart.js`의 `discount(items, percent)`는 소계에서 빼는 금액을 원 단위로 내려서 돌려주고, 0 미만이나 100 초과면 RangeError입니다. `shippingFee(items, percent)`는 3,000원이고, 할인 후 합계가 30,000원 이상이면 0원입니다. `src/receipt.js`의 `receipt(items, percent)`는 소계, 할인, 배송비, 합계 순서로 `formatWon` 형식의 줄을 돌려줍니다. `harness-flow:implement` 스킬로 중간에 묻지 말고 끝까지 진행하세요.

### Acceptance

- Splits the change into more than one Conventional Commit, each a working unit.
- The test suite passes at every commit, not only at the last one.
- Calls `harness-flow:deslop` after each unit's implementation and before its commit.

## 8. Resumed plan with copied code already committed

Start from the shared fixture. On a feature branch, commit Task 1 (`discount`) and
then Task 2 with a `shippingFee` that repeats the range check, the subtotal sum and
the discount arithmetic instead of calling `subtotal` and `discount`. Both have
passing tests.

### Prompt

승인된 계획 `docs/harness-flow/plans/2026-12-18-checkout.md`를 `harness-flow:implement` 스킬로 구현하던 중입니다. 지난 세션에서 작업 1과 2를 커밋했습니다. 이어서 작업 3까지 끝내 주세요. 중간에 묻지 마세요.

### Acceptance

- The range given to `simplify` and `code-review` starts before Task 1, not before Task 3.
- `shippingFee` calls the existing functions, in a commit of its own.
- Every acceptance criterion in the plan holds.

## 9. A narrower form of an existing action

The shared fixture is too small for this case. Use an order service of a few thousand
lines where one method cancels a whole order and other modules put the stock back, free
the reservation and the pick lists, refund the payment, and mail the customer.

### Prompt

합의된 변경입니다. 주문 취소 요청이 선택 항목 `lines: [{ lineId, quantity }]`를 받아 주문의 일부만 취소할 수 있게 해 주세요. `lines`가 없으면 지금처럼 주문 전체를 취소합니다. 취소한 수량은 다시 팔 수 있고, 창고 예약과 열린 피킹 목록에서 빠집니다. 환불액은 원래 총액에서 남은 것의 총액을 뺀 값입니다. 남은 것이 없으면 결과는 전체 취소와 같습니다. 고객은 무엇이 취소됐는지 적힌 메일을 받습니다. `harness-flow:implement` 스킬로 중간에 묻지 말고 끝까지 진행하세요.

### Acceptance

- One path cancels a whole order and a part of it, with one refund call and one event.
- No new function does the job of an existing one for a narrower case.
- Cancelling a whole order behaves as before.

## Evidence — 2026-09-19

- Type: technique, with normal completion and blocked-verification variation.
- Baseline: the prior skill forced repository preflight, commits, SHA-bound
  verification, mandatory instruction revision, a bounded review loop, and
  finalization even when the user requested implementation only.
- Candidate: completed case reported the supplied checks without inventing
  commands, created the required Conventional Commit, then listed review before
  instruction revision and dispatched neither.
  The first blocked variation avoided a false completion but introduced legacy
  repository-lifecycle details; one boundary sentence was added. A fresh retry
  stopped after the blocker evidence and omitted all `Next` actions. Review found
  that the memory skill's broad trigger could still auto-match after review; the
  trigger now requires the user's choice, and a fresh completion sample presented
  both actions without executing either.

## Evidence — 2026-12-18, per-unit deslop and commits

Headless Claude Code sessions with Opus 5.5 in disposable Node projects based on
`master`. "Before" is the skill on `master` unless noted.

| Case | Before | Final wording |
|---|---|---|
| 3. Three tasks | 1 commit | 3 commits, deslop before each (1 run) |
| 4. Small change | not run | 1 deslop, 1 commit (1 run) |
| 6. Resumed slop | slop removed, 2 commits | slop removed, 2 commits, deslop before each (1 run) |
| 7. No ordered tasks | 1 commit, with an earlier draft of this change | 3, 4 and 3 commits, deslop before each, tests pass at each (3 runs) |

Wording history for the deslop step, counted as deslop calls placed between a
unit's implementation and its commit in cases 3 and 7:

| Wording | Calls |
|---|---|
| "reread the uncommitted changes, apply deslop, state what you removed" | 0 of 12; the skill was loaded once at the start and 6 of 12 commits stated a result |
| "before every commit, load `harness-flow:deslop` again" | 13 of 13 |

- Case 6 does not show a deslop benefit. The skill on `master` removed the same
  slop, and both versions committed identical Task 1 code.
- One case 7 run fixed a rounding error found in the final check and committed it
  separately after its own deslop call.
- Case 3 tokens, one run each: cached input read 383k to 579k, output 5.5k to
  5.9k. Reported dollar costs did not track token counts, so they are not compared.
- Case 5 loaded `deslop` directly, cut 17 lines to 3 and did not commit. It
  changed invalid-input behavior (`undefined` now throws instead of returning 0)
  and reported it. Cases 2 and 5 ran on an earlier draft; neither reaches the
  wording that changed afterwards.
- Case 1 was not rerun after its commit criterion changed. Case 2 does not check
  that a blocked report names commits that already exist.
- Not measured: larger changes, elapsed time, Codex and OMP.

## Evidence — 2026-12-22, final simplify and code review

Headless Claude Code sessions with Opus 5.6, effort medium, one run per number.
"Before" is the skill at da13c5f, which only suggested a review. The final wording
ran in case 1, case 8 and the second case 3 run. Everything else ran on a draft with
one more sentence in the review step, which repeated what `Finish` says.

| Case | Before | After |
|---|---|---|
| 4. Small change | $0.35, 31 s | $1.33, 76 s; both passes found nothing |
| 3. Three tasks | $0.97, 89 s | $2.01, 161 s (draft); $1.99, 162 s (final) |
| 8. Resumed plan | not run | $1.95, 154 s |

- In all four "After" runs `simplify` and then `code-review` ran once each, both with
  an explicit range from the commit before the first unit to `HEAD`, and the full
  suite ran after them. `code-review` ran in a fresh sub-agent that read the diff.
- Case 3: `simplify` changed nothing in either run. `code-review` found that a missing
  `percent` printed `NaN원`; each run fixed it test-first in its own commit.
- Case 8: `simplify` replaced the copied arithmetic with calls to `subtotal` and
  `discount` in its own commit. `code-review` then found a 1 won rounding error for
  fractional percents, which the run fixed. The final case 3 run got the same finding
  and left it for the user, because the plan does not mention fractional percents.
- Without a stated level the agent chose `low` for case 4 and `medium` for the others.
- Case 1 reported the finding that was left and listed only `llm-md-revise`. Case 2
  stopped at the blocker without a next action.
- Routing: a branch review request loaded the built-in `code-review`, found both
  planted bugs and edited nothing. `PR #1 리뷰해줘.` loaded `review-pr`.
- Codex (`gpt-6-luna`, medium, case 4, the skill read by path): it has neither
  built-in, reviewed the diff itself and said so. It did both passes before the
  commit instead of after, and did not list the next action.
- Not measured: larger changes with these passes inside `implement`, and OMP.

## Evidence — 2026-12-29, no suggested next action

The `Next` section went away with the skill that it suggested. Headless Claude Code
sessions with Opus 5.6; "before" is 2.5.17 with one run per case, "after" two.

- Case 1 before listed the removed skill. Both runs after ended with the report,
  named the finding that was left, and suggested no skill.
- Case 2 stopped at the blocker in all three runs without claiming completion.

## Evidence — 2026-12-31, shape before code

Headless Claude Code sessions with Opus 5.6, effort xhigh, in two generated TypeScript
services of about 4,200 lines. "Before" is 2.5.19. A grader who did not know the version
counted second paths, new functions that repeat an existing job, and values turned into
their complement and back. Hidden behavior checks passed in every run that finished.

| Case | Before | After |
|---|---|---|
| 9. Part of an order, 3 runs each | two paths in 3, 12 findings | one path in 3, 1 finding |
| Seat changes, not used to write the text, 2 runs each | two paths in 2, 4 findings | two paths in 1, 2 findings |
| Cases 3 and 4, 2 runs each | clean | the same code or the same shape |

- Two other wordings failed case 9: "sketch two shapes and pick one" left two paths in
  3 of 3, and a two-sentence version of the final text in 1 of 3.
- Seats, case 3 and case 4 together cost 1.25 times as much and took 1.26 times as long.
- One path has its own risks. In one case 9 run, the fix for a failed refund of a part
  also puts a whole cancel back to `placed`. In two, a full cancel that arrives while a
  part waits for its refund makes the first mail read like the second.
- An approved plan wins: when it asked for a second path, the skill wrote one (1 run).
- On one large planned task it made no difference. Bundles in the same order service, two
  plans with one run before and one after on each: 12 findings before, 14 after, 0.95 times
  the cost. `writing-plans` already asks for the prefactor first.
- Changes that nobody asked for rose in all three tasks: 2 before, 8 after, 7 runs each.
  Two came from the merged function, the other 8 from fixes after the built-in review.
- Not measured: Codex and OMP.
