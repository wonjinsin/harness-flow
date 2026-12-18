# 오류

모든 층은 실패를 `pkg/app-error.js`의 `AppError`로 알린다. `AppError`는 `node:*`만 쓰고
다른 모듈을 부르지 않는다. 두 번째 오류 체계를 만들지 않는다.

```js
const KINDS = new Set(['invalid', 'not_found', 'conflict', 'unavailable', 'internal']);

class AppError extends Error {
  constructor(kind, code, message, options) {
    if (!KINDS.has(kind)) throw new TypeError(`unknown error kind: ${kind}`);
    super(message, options);
    this.name = 'AppError';
    this.kind = kind;
    this.code = code;
  }
}

const fail = (kind, code, message) => new AppError(kind, code, message);
const wrap = (cause, kind, code, message) => new AppError(kind, code, message, { cause });
```

- `kind`는 다섯 가지뿐이다. 모르는 값은 만들 때 바로 `TypeError`로 막는다.
- `code`는 `snake_case`다. 테스트와 분기는 `kind`와 `code`로만 하고 문구로 하지 않는다.
- `message`는 사용자가 보는 문장이고 고정된 공개 문구다([지역 예외](#지역-예외)).
- `wrap`은 원인을 `cause`로만 붙인다. 원인 문구를 `message`에 이어 붙이지 않는다.

## 누가 어떤 오류를 만드나

| 만드는 곳 | kind | code |
|---|---|---|
| `adapter/in/cli/cli.js` 인자 해석 | `invalid` | `scope_refused` |
| `core/service` 범위 확인 | `invalid` | `range_unknown_commit`, `range_outside_pr` |
| `core/service` 범위 확인 | `invalid` | `range_not_ancestor` |
| `core/service` 흐름 | `conflict` | `pr_no_changes`, `pr_head_moved` |
| `core/domain/review.js` 리뷰 받아들이기 | `internal` | `review_invalid` |
| `adapter/out/claude/review-schema.js` 모양 검사 | `internal` | `review_invalid` |
| `adapter/out/git/repository.js` | `not_found` | `pr_head_missing` |
| `adapter/out/github/pull-requests.js` 모양, JSON | `internal` | `pr_unexpected` |
| `adapter/out/command.js` 실행 실패 | `unavailable` | `command_unavailable` |
| `adapter/out/command.js` 0 아닌 종료 | `internal` | `command_failed` |
| `adapter/out/git/repository.js` `isAncestor` 1 넘는 종료 | `internal` | `command_failed` |
| `adapter/out/claude/reviewer.js` 시간 초과 | `unavailable` | `reviewer_timeout` |
| `adapter/out/claude/reviewer.js` 실행 실패 | `unavailable` | `reviewer_unavailable` |
| `adapter/out/claude/reviewer.js` 끝나지 못함 | `unavailable` | `reviewer_failed` |
| `adapter/out/claude/reviewer.js` 결과 없음 | `internal` | `reviewer_no_output` |

- 리뷰어 출력이 틀리면 사용자 입력이 아니라 의존성 출력이 틀린 것이다. 그래서 `internal`이다.
- 어댑터는 알아본 실패만 분류한다. `git cat-file`이 head를 못 찾으면 `not_found`이고, 그 밖의
  0 아닌 종료는 모두 `command_failed`다.
- 바깥 출력을 해석하다 난 예외(`JSON.parse`)는 그 어댑터가 `wrap`으로 감싸고 원인은 `cause`에 둔다.
- `AppError`가 아닌 예외가 `exitFor`까지 오면 버그로 보고 종료 1로 낸다. 마지막 안전망이다.
- 서비스는 어댑터 오류를 다시 감싸지 않는다. 같은 실패를 두 번 감싸지 않는다.
- `review-schema.js`는 도메인의 `reviewInvalid`로 만든다. 같은 code를 두 곳에서 따로 짓지 않는다.
- stderr는 `command.js`가 끝 세 줄만, `isAncestor`는 `git merge-base` stderr 전체를 싣는다.

## 종료 코드

종료 코드는 들어오는 어댑터 `adapter/in/cli/cli.js`의 `exitFor`만 정한다.

```js
const exitFor = (error) =>
  error instanceof AppError && error.kind === 'invalid'
    ? { status: 2, text: `${error.message}\n` }
    : { status: 1, text: `review-pr failed: ${error.message}\n` };
```

| 상황 | 종료 코드 | stderr |
|---|---|---|
| 성공 | 0 | 없음 |
| `invalid` (거절) | 2 | 메시지 그대로 |
| 그 밖의 모든 실패 | 1 | `review-pr failed: ` + 메시지 |

`not_found`, `conflict`, `unavailable`은 지금 모두 1이다. 호출자가 둘을 다르게 처리해야 할
때만 새 종료 코드를 만들고, 그때 `SKILL.md`와 [cli-contract.md](cli-contract.md)를 함께 고친다.

## 지역 예외

| 예외 | 이유 |
|---|---|
| `message`에 SHA, PR 번호, 외부 프로그램 stderr가 들어간다 | 독자는 로컬 터미널의 호출자다 |
| 공개 문구(범위 거절의 `--range` 포함)를 바꾸지 않는다 | 호출한 에이전트와 `SKILL.md`가 읽는다 |
| 외부 프로그램 실패 code는 하나 (`command_failed`) | 단계마다 나눠도 다르게 처리할 곳이 없다 |
| 임시 폴더, 템플릿 같은 로컬 파일 I/O는 감싸지 않는다 | 따로 처리할 곳이 없다. 생기면 감싼다 |

## 확인

```js
it('range: an unknown commit is refused as invalid', () => {
  const service = serviceWith({ repository: repositoryWith({ parents: { [HEAD]: null } }) });
  const range = { from: '1111111', to: HEAD };
  assert.throws(() => service.reviewPullRequest(requestFor({ range })), {
    kind: 'invalid', code: 'range_unknown_commit',
    message: 'Refused: --range names an unknown commit (1111111).',
  });
});
```

- 리뷰 때: 새 `throw`가 `fail`이나 `wrap`을 쓰는지, `code`가 위 표에 있는지 본다.
- 표에 없는 code를 더하면 이 파일의 표를 같은 변경에서 고친다.
