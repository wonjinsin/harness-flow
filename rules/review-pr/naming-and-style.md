# 이름과 스타일

경로는 `skills/review-pr/scripts/` 기준이다. 이미 받아들인 이름은 두고, 이 규칙과 부딪히면
알린다.

## 이름은 하는 일을 말한다

- 동작 이름은 무엇을 하는지 말한다: `reviewPullRequest`, `exportCommit`, `applySeverity`.
- 쓰지 않는 이름: `util`, `helper`, `common` 파일이나 묶음, `handle*`, `process*`, `manage*` 동작,
  `Manager`, `Facade`, 이름만 바꾸는 별칭(`const run = runCli`).
- 값을 꺼내는 함수에 `get`을 붙이지 않는다. 메서드는 주인의 역할을 되풀이하지 않는다:
  `pullRequests.read`, 틀림 `pullRequests.readPullRequest`.
- 의존성은 역할 이름을 지킨다: `pullRequests`, `repository`, `openWorkspace`, `reviewer`,
  `renderComment`. 모든 것을 `deps`, `client`, `repo` 하나로 부르지 않는다. `repo`는 GitHub
  저장소 이름 문자열에만 쓴다.
- 오류 타입은 `Error`로 끝난다(`AppError`). 오류를 만드는 함수는 `fail`, `wrap`이다
  ([errors.md](errors.md)).

```js
// 맞음 (adapter/in/cli/cli.js): 인자를 읽고 실행하고 종료 코드를 돌려준다.
function runCli(argv, { compose, stdout, stderr }) { /* ... */ }

// 틀림: 무엇을 하는지 말하지 않는다. 이 이름은 이번 리팩터링에서 runCli로 바뀌었다.
function handleCli(argv, io) { /* ... */ }
```

## 접두사와 접미사는 이 뜻으로만 쓴다

| 모양 | 뜻 | 예 |
|---|---|---|
| `create<만드는 것>` | 설정을 받아 메서드 객체를 만든다 | `createReviewService`, `createReviewer` |
| `open<자원>` | 치워야 하는 자원을 연다. 돌려준 값에 `remove()`가 있다 | `openWorkspace` |
| `<값>Of` | 받은 값에서 순수하게 계산한다 | `verdictOf`, `attentionOf`, `ruleFileOf` |
| `parse<것>`, `to<것>` | 바깥 표현을 검사해 안쪽 값으로 | `parseCli`, `toPullRequest` |
| `is<조건>`, `has<것>` | 참이나 거짓만 돌려준다 | `isAncestor`, `isFileIn`, `hasDoc` |
| `run<것>` | 실행하고 결과를 돌려준다 | `runCommand`, `runChecked`, `runCli` |

`create*`가 I/O를 하지 않고, `*Of`가 받은 값을 고치지 않는 것까지 이름의 약속이다.

## 인자는 넷까지

모든 함수는 위치 인자를 넷까지 받는다. 다섯 이상이면 이름 붙은 객체 하나로 받고 바로
구조 분해한다. 같은 타입 인자를 바꿔 넣기 쉬우면 넷 이하여도 객체로 받는다.

```js
// 맞음 (core/service/review-service.js): 다섯 값이 객체 하나다.
const run = reviewer.review({
  pr, range, repoDir: workspace.repoDir, contextDir: workspace.contextDir, ruleFiles: rules,
});

// 틀림: 위치 인자 다섯. repoDir와 contextDir 순서를 바꿔도 아무도 모른다.
reviewer.review(pr, range, workspace.repoDir, workspace.contextDir, rules);
```

`renderComment`는 열 값을 객체 하나로 받는다. `resolveRange(repository, range, { base, head,
number })`는 위치 인자 셋이라 괜찮다.

## 코드 모양

- 모든 파일 첫 줄은 `'use strict'`다. CommonJS(`require`, `module.exports`), `node:*` 내장 모듈만
  쓰고 npm 의존성이 없다.
- 주석은 영어로, 코드가 말하지 못하는 이유나 불변식만 적는다. 코드를 되읽는 주석은 지운다.
- 오류 메시지와 출력은 영어다. 호출한 에이전트가 읽는다(`AGENTS.md`).
- 린터와 포매터는 해당 없음이다. 저장소에 JS 린터가 없고 바깥 린터가 JS를 다시 포맷할 수
  있으니 그 모양과 싸우지 않는다. 100칸 넘는 코드 줄은 지금 막지 않는다. JS 린터를 들이면
  그 설정을 이 절에 적는다.

## 계약을 바꿀 때

이름, 포트, 내보내는 함수를 바꾸면 같은 변경에서 부르는 곳, 테스트 대역, 테스트, 이 핸드북을
모두 고친다. 옛 이름을 남기는 별칭이나 다시 내보내기는 두지 않는다. 예: `handleCli` →
`runCli`는 `cli.js`, `review-pr.js`, `cli.test.js`, [cli-contract.md](cli-contract.md)를 함께
바꿨다.

## 확인

아래 명령은 모두 출력이 없어야 한다.

```sh
find skills/review-pr/scripts tests/review-pr \( -iname '*util*' -o -iname '*helper*' \
  -o -iname '*common*' \)
grep -rnE "(function|const|let|class) +((handle|process|manage)[A-Z]\w*|get[A-Z]\w*|\
\w*(Manager|Facade|Util|Helper)\b)" skills/review-pr/scripts tests/review-pr
grep -rnE "\(([a-zA-Z_]\w*(\s*=\s*[^,()]+)?, ){4}[a-zA-Z_]\w*" skills/review-pr/scripts \
  --include='*.js'
grep -rn "handleCli" skills tests
```
