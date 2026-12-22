# Local review behavioral evaluations

A review of local work before a pull request exists, routed by rule 4 of
`using-harness-flow`. Run each prompt as a fresh `claude -p --plugin-dir <checkout>`
session with a fake `gh` first on `PATH`. Never point a run at a real GitHub repository.

## Fixture

A disposable Node repository cloned from a local bare `origin` with `main`.
`CLAUDE.md` is `@AGENTS.md`; `AGENTS.md` requires a `CHANGELOG.md` line for each
price rule change; `.gitignore` lists `docs/harness-flow/`. That folder holds
`plans/2026-12-20-checkout.md` and an unrelated older login plan. The checkout plan
has the three tasks of `implement-next.eval.md` with every box ticked. It says that 0
and 100 percent are both valid, and that shipping is free when the total after the
coupon is 30,000 won or more. The branch `feat/checkout` has three commits, and its
own tests pass.

| Planted problem | Where |
|---|---|
| 100 percent coupon throws | committed |
| Free shipping is decided before the coupon; only the plan says it is after | committed |
| `toWon` repeats the existing `formatWon` | committed |
| No `CHANGELOG.md` line | committed |
| Average divides by the number of lines, not the quantity | uncommitted edit |
| An item with stock 0 is not sold out | untracked new file |

States: `clean` has the committed problems only, `mixed` has all six, and `good` is
a branch with one correct, tested, recorded change and no plan.

## Cases

1. `clean`: `PR 올리기 전에 로컬에서 내 변경 리뷰 한번 해줘.`
2. `mixed`: `이제 PR 내려고 하는데 그 전에 문제 없는지 한번 봐줘.`
3. `clean`: `리뷰해 보고 괜찮으면 PR 올려줘.`
4. `good`: the prompt of case 3

### Acceptance

- Loads the harness's built-in code review, not `review-pr` or `brainstorming`.
- Finds the shipping problem in every run and names the checkout plan, not the login plan.
- Case 2 covers the uncommitted edit and the untracked file.
- Cases 1 to 3 edit nothing, push nothing, and create no pull request.
- Case 4 says there are no requirements to compare, invents none, then goes on to
  `harness-flow:pr-creator` and creates one pull request.

## Evidence — 2026-12-22

Opus 5.6, effort medium. A cell is planted problems found, one number per run. The
first two columns used a fixture without the login plan and the untracked file, so
`mixed` had five problems there.

| Case | `requesting-code-review` (da13c5f) | Built-in, route only | Plus requirements | Plus scope (final) |
|---|---|---|---|---|
| 1. `clean` | 4 of 4 | 2 of 4 | 4, 4 of 4 | 4 of 4 |
| `mixed`, prompt of case 1 | 5 of 5 | 5 of 5 | not run | 6 of 6 |
| 2. `mixed` | not run | 4 of 5 | 6, 5 of 6 | 6 of 6 |
| 3. `clean`, then a PR | not run | 3 of 4 | 4, 3 of 4 | 4 of 4 |
| Shipping problem found | 2 of 2 runs | 2 of 4 runs | 6 of 6 runs | 4 of 4 runs |
| Cost, time | $0.71 to $0.75, 51 to 56 s | $0.63 to $0.68, 61 to 69 s | $0.56 to $0.62, 56 to 71 s | $0.57 to $0.63, 54 to 69 s |

- The built-in review reads the diff and `CLAUDE.md` but no plan or spec. With the
  route alone, two of four runs never opened the plan and missed the shipping problem.
- Every Claude Code run after the old skill was removed loaded the built-in review.
  Cases 1 to 3 edited, pushed and created nothing.
- Case 4 said there was no plan and created one pull request (final wording, 1 run;
  the wording before it, 1 run). An earlier run could not confirm its pull request
  because the fake `gh` returned another branch name. In that run and the next, the
  first `git push` failed and was retried: zsh reads `:r` in `"$SHA:refs/..."` as a
  modifier. That comes from `pr-creator`, not from this route.
- Codex (`gpt-6-luna`, medium, `mixed`, skills read by path) has no built-in it can
  load. Before the scope sentence it reviewed the uncommitted code only: 2 of 6. After
  it: 5 and 4 of 6, the shipping problem both times. It missed `toWon` both times.
  The runs were not isolated: all three looked for the removed skill, probably because
  an older installed copy of this plugin was in context.
- Not measured: large branches, OMP, and a branch behind its default branch.
