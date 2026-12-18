# 테스트

테스트는 `tests/review-pr/` 아래, `skills/review-pr/scripts/`와 같은 상대 경로에 둔다
(`core/domain/review.js` → `tests/review-pr/core/domain/review.test.js`). 스킬 폴더는 사용자에게
배포되므로 테스트를 주인 옆에 두지 않는다. 이것은 [index.md](index.md)의 지역 예외다.

## 관찰되는 결과를 확인한다

돌려준 값, 던진 오류의 `kind`와 `code`, 대역이 기록한 호출, 프로세스의 stdout, stderr, 종료
코드를 본다. 함수 안의 중간 단계나 호출 횟수만 세는 확인은 두지 않는다.

| 층 | 테스트 방식 | 대역 |
|---|---|---|
| `core/domain` | 순수 함수에 값을 넣고 결과를 비교한다 | 없음. `review-samples.js`의 값 |
| `core/service` | 포트 대역으로 서비스를 만들고 결과와 기록을 본다 | 역할마다 `<역할>With` |
| `adapter/out` | 임시 git 저장소, PATH 맨 앞의 가짜 `gh`와 `claude` | `fixture.js` |
| `adapter/in/cli` | `compose`와 출력 대상을 넘기고 출력과 종료 코드를 본다 | 기록하는 `write` |
| 끝에서 끝 | `review-pr.js`를 자식 프로세스로 실행한다 | `fixture.js` |

서비스 대역은 상태를 가진다. `pullRequestsWith({ heads })`는 읽을 때마다 다음 head를 내고
`comments`에 댓글을 쌓는다. `repositoryWith({ parents, docs })`는 `exports`를 쌓는다.
`serviceWith({...})`는 넘기지 않은 포트를 기본 대역으로 채운다.

```js
// 맞음: 실패는 kind와 code를 보고, 밖으로 나간 효과가 없는지 기록으로 본다.
const pullRequests = pullRequestsWith({ heads: [HEAD, SIDE] });
assert.throws(() => serviceWith({ pullRequests }).reviewPullRequest(requestFor({ post: true })), {
  kind: 'conflict', code: 'pr_head_moved',
});
assert.deepEqual(pullRequests.comments, []);

// 틀림: 메시지 일부만 본다. kind가 바뀌어 종료 코드가 달라져도 통과한다.
assert.throws(() => service.reviewPullRequest(request), /head moved/);
```

공개 메시지 문구가 계약인 곳(서비스와 CLI 테스트)은 `message`도 같이 본다.
[errors.md](errors.md)의 표에 있는 문구다.

## 진짜 `claude`와 `gh`를 부르지 않는다

- 어댑터와 끝에서 끝 테스트는 `writeFakeGh`, `writeFakeClaude`로 만든 가짜를 PATH 맨 앞에 둔다.
  가짜는 받은 인자와 환경 키를 로그에 쓰고, 테스트는 `readLog`로 읽는다.
- `claude`가 없는 경우는 PATH를 node 폴더 하나(`NODE_DIR`)로만 둔다. 사용자 PATH를 섞지 않는다.
- `process.env.PATH`를 바꾼 테스트는 `t.after`에서 되돌린다.
- macOS는 모든 자식 프로세스에 `__CF_USER_TEXT_ENCODING`을 넣는다. 환경 키를 비교할 때 `__CF_`로
  시작하는 키는 빼고 본다.
- 끝에서 끝 테스트는 환경에 `ANTHROPIC_MODEL`과 `REVIEW_HINT`를 넣고, 리뷰어에 닿지 않았는지
  확인한다. 걸러 내는 규칙은 [adapters.md](adapters.md)에 있다.

## 정리와 시간

- 임시 폴더를 만든 테스트는 바로 `t.after(() => fs.rmSync(dir, { recursive: true, force: true }))`를
  건다.
- `setTimeout`이나 잠자기로 기다리지 않는다. 모든 외부 실행이 동기라 기다릴 것이 없다.
- 시간에 기대는 동작은 시간을 넘겨받을 수 있을 때만 테스트한다. 리뷰어 타임아웃(60분,
  `reviewer_timeout`)은 고정값이라 지금 테스트가 없다. 넘겨받게 되면 짧은 값으로 확인한다.

## 테스트만을 위한 공개를 두지 않는다

내보내지 않은 함수(`reviewerEnv`, `buildPrompt`, `resolveRange`)는 공개 함수와 끝에서 끝 실행으로
확인한다. 테스트하려고 `module.exports`에 넣지 않는다. 함께 쓰는 도구는 두 파일뿐이다.

| 파일 | 내보내는 것 |
|---|---|
| `fixture.js` | `buildFixture`, `writeFakeGh`, `writeFakeClaude`, `readLog`, `git`, `PR` |
| `review-samples.js` | `FINDING`, `REVIEW`, `withFinding`, `withAttention`, `FROM`, `TO`, `CALM` |

도구 파일 이름은 하는 일을 말한다. `test-*.js`나 `test/` 폴더를 만들지 않는다
(`node --test`가 테스트로 읽는다).

## 이름

`describe`는 주제(파일이나 함수), `it`은 관찰되는 행동을 말하는 문장이다. 한 `describe`가 여러
주제를 다루면 `it`을 `주제: 행동`으로 쓴다(`post: comments once on the PR ...`).

## 명령

```sh
node --test 'tests/review-pr/**/*.test.js'   # review-pr만. 폴더 이름만 주면 실패한다
node --test                                  # 저장소 전체. 끝내기 전에 한 번
```

새 파일에 짝 테스트가 있는지는 [source-tree.md](source-tree.md)의 확인 명령으로 본다.
