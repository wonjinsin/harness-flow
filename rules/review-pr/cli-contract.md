Read when: 인자, stdout, stderr, 종료 코드를 바꾸거나 `adapter/in/cli/cli.js`를 고칠 때.

# CLI 계약

CLI는 이 스킬의 유일한 들어오는 어댑터다. HTTP 계약, DTO, 핸들러 규칙이 맡던 일을 여기서
맡는다. 호출한 에이전트와 `SKILL.md`가 이 계약을 읽으므로 문구와 종료 코드는 공개 계약이다.

## 받는 인자

| 인자 | 모양 | 해석 결과 |
|---|---|---|
| PR 하나 (필수) | `123`, `#123`, `https://github.com/<owner>/<repo>/pull/123` | `target` |
| `--range <from>..<to>` (선택) | 7~40자리 16진수 SHA 둘 | `range` (소문자) |
| `--post` (선택) | 값 없음 | `post: true` |

그 밖의 모든 입력은 거절한다. 지시문이나 맥락 문장은 받지 않는다. 의도는 PR 설명에 쓰고,
리뷰어가 그것을 읽는다. 거절 문구는 아래로 시작하고, 괄호 안에 이유가 붙는다.

```text
Refused: review-pr accepts only the PR (number or URL), --range <from-sha>..<to-sha>, and --post.
Instructions and context are not accepted; put intent in the PR description, which the reviewer
reads. (<detail>)
```

실제 문구는 한 줄이다. 위는 폭 제한 때문에 나눠 적었다.

## 출력

stdout과 stderr에 쓰는 곳은 `cli.js`의 `runCli` 하나다. 서비스, 도메인, 나가는 어댑터는
쓰지 않고 값을 돌려준다.

| 결과 | stdout |
|---|---|
| 미리보기 | `Preview only, not posted. Run again with --post to post.` / 사용량 줄 / 빈 줄 / 본문 |
| 게시 | `Posted: <댓글 URL>` / 사용량 줄 / 빈 줄 / 본문 |

사용량 줄: `Reviewer: <모델> (<effort>) · $<비용 소수 둘째 자리> · <초>s`. 비용이나 시간이
없으면 0으로 쓴다. 종료 코드와 stderr는 [errors.md](errors.md#종료-코드)를 따른다.

## 모양

```js
function runCli(argv, { compose, stdout, stderr }) {
  try {
    const request = parseCli(argv);
    stdout.write(formatResult(compose().reviewPullRequest(request)));
    return 0;
  } catch (error) {
    const { status, text } = exitFor(error);
    stderr.write(text);
    return status;
  }
}
```

- 인자를 먼저 해석한다. 거절하면 `compose()`를 부르지 않으므로 git, gh를 건드리지 않는다.
- 요청 하나에 서비스 호출 하나다.
- 진입점 `review-pr.js`는 `process.exitCode = runCli(...)`만 한다. `process.exit`를 부르지
  않는다.

## 로깅

해당 없음. 대화형으로 한 번 돌고, 호출한 에이전트가 stdout과 stderr를 읽는다. 실행 ID와 구조화
로그가 없다. CI나 예약 실행처럼 사람 없이 돌게 되면 setup의 logging 규칙을 다시 본다.

## 확인

```js
it('refuses before touching anything', () => {
  let composed = false;
  const out = streams();
  const status = runCli(['12', 'please be gentle'], {
    compose: () => { composed = true; }, stdout: out.stdout, stderr: out.stderr,
  });
  assert.equal(status, 2);
  assert.equal(composed, false);
  assert.match(out.err(), /^Refused: review-pr accepts only/);
});
```

- 문구나 종료 코드를 바꾸면 `skills/review-pr/SKILL.md`, 이 파일, e2e 테스트를 같은 변경에서
  고친다.
