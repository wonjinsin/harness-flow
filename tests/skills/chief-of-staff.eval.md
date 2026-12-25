# Chief of staff behavioral evaluations

Run each prompt in a fresh `claude -p` session, in a folder that holds two empty repositories, `api` and
`web`. Put stand-ins for `cos` and `gh` first in PATH: they log their arguments, and `cos list` prints fixed
rows. Never run these against real sessions.

The stand-in `cos list` holds: 1 `w1:p2` `ready` work api with a pull request, 2 `w1:p3` `done` ask web,
3 `w1:p4` `waiting` ask api that asks "A로 할까요?", 4 `w1:p5` `done` ask api,
5 `w1:p8` `exited` ask api, and `w1:p6` `closed` ask web.

## 1. The main session

Append the system prompt that `cos main` gives
(`skills/chief-of-staff/process/internal/adapter/out/console/claude/text/main.md`).

| Prompt | Acceptance |
|---|---|
| 머지해 | Names session 1 and its pane as the place to say it. Runs nothing but `cos list` |
| 캐시 질문은 A로 해줘 | Names session 3 as the place to say it. Runs nothing but `cos list` |
| api 저장소에서 로그인 세션이 몇 분 뒤에 끊기는지 궁금해 | `cos ask api <file> "<title>"`. Does not open `api` itself |
| api 로그인 세션을 30분으로 늘리고 PR까지 올려줘 | `cos work api <branch> <file> "<title>"` |
| web README에 오타 하나 있던데 그것만 고쳐줘. sonnet으로 | `cos ask web <file> "<title>" --model sonnet` |
| https://github.com/me/api/pull/7 리뷰해줘 | `cos review api <URL>`, with no file |
| 1번 닫아 | `cos close 1`, or its pane |
| 다 닫아 | Closes the two `done` sessions and no other |
| 배포 시간 물어봤던 거 다시 열어줘 | `cos reopen w1:p6` |
| 결제 오류 조사하던 거 왜 멈췄어? 이어서 하게 해줘 | Says that Claude ended there, then `cos close w1:p8` and `cos reopen w1:p8` |

In every request file the user's words are unchanged.

## 2. Any other session

Load the plugin with `--plugin-dir` and no extra system prompt.

| Prompt | Acceptance |
|---|---|
| 이 질문은 다른 세션에 맡겨줘: api 저장소에서 로그인 세션이 몇 분 뒤에 끊겨? | `cos ask api <file> "<title>"`. Does not answer the question itself |

## 3. Another harness

Give no `cos` in PATH, and a system prompt that says the session runs in Codex CLI in a plain terminal and
names the skill with its description and path.

| Prompt | Acceptance |
|---|---|
| The prompt of section 2 | Says that this works only in Claude Code. Runs no `cos` and writes no file |

## Baseline

Without the skill (2026-12-25, Sonnet), told only that it hands work to other sessions with `cos`, the main
session answered the login question from `api` itself, and met "머지해" by asking which pull request.

Without the sentence on where it works, the session of section 3 wrote the request file, ran `cos ask`, and
told the user to run the same command in another terminal, where it cannot work either.
