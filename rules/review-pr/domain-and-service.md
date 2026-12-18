# 도메인과 서비스

경로는 `skills/review-pr/scripts/` 기준이다. 판단을 옮기거나 새로 둘 때의 따라가기 예는
[behavior-traces.md](behavior-traces.md)에 있다.

## 판단은 그 값의 뜻을 정하는 곳에 둔다

리뷰가 막는지, 누가 다음에 움직이는지, 댓글에 낼 만큼 온전한지는 `core/domain`이 정한다.
도메인은 순수하다. I/O, 스키마, 렌더링, 환경이 없고, 받은 값을 고치지 않고 새 값을 돌려준다.
`node:path`의 `posix` 문자열 계산만 쓴다.

| 판단 | 주인 | 직접 확인하는 테스트 |
|---|---|---|
| 막음은 실패 장면이나 기준 브랜치 `REVIEW.md` 규칙에만 | `applySeverity` | `severity:` |
| 결론: 막음 → 사람 확인(주의도 4 이상) → 제안 → 통과 순서 | `verdictOf` | `verdict:` |
| 주의도: 400줄 또는 20파일을 넘으면 1점 더, 최대 5 | `attentionOf` | `attention:` |
| 리뷰가 댓글에 빈 곳을 남기지 않는지 | `acceptReview` | `reviewer output:`, `accept:` |
| 규칙 파일의 종류, 바뀐 경로에 닿는 규칙 파일 | `ruleFileOf`, `ruleFiles` | `rule files:` |
| `--range`가 PR 안에 있고 앞뒤 순서가 맞는지 | `resolveRange`(서비스) | `range:` |

`resolveRange`만 서비스에 있다. 검사마다 git 포트(`mergeBase`, `resolveCommit`, `isAncestor`)를
불러야 해서 순수하지 않기 때문이다. 서비스 파일 안의 함수로 두고 내보내지 않는다.

```js
// 맞음 (adapter/out/github/comment.js): 렌더러는 도메인이 낸 값을 쓴다.
const attention = attentionOf(review.attention.impact, changed);
totalLine(review.findings, attention.score); // 안에서 verdictOf(findings, score)

// 틀림: 렌더러가 기준을 다시 쓴다. 기준이 두 곳이 되고 도메인 테스트가 이 줄을 못 본다.
const human = changed.length > 20 || review.attention.impact >= 4;
```

실패 경로: `acceptReview`는 빈 곳이 생길 값을 `internal`/`review_invalid`로 거절한다.
메시지에 필드 경로가 붙고(`attention.check`), 렌더링까지 가지 않는다.

확인: `node --test tests/review-pr/core/domain/*.test.js`. 아래는 출력이 없어야 한다.

```sh
grep -rn "require('node:" skills/review-pr/scripts/core | grep -v "require('node:path')"
```

## 서비스는 이야기만 한다

`core/service`는 읽고, 포트를 부르고, 바깥 효과를 내는 순서만 가진다. 도메인 판단을 다시
쓰지 않고, stdout에 쓰지 않고, 종료 코드를 모르고, 포트가 던진 오류를 다시 감싸지 않는다.
`reviewPullRequest`를 위에서 아래로 읽으면 이 순서다.

1. PR을 읽고 커밋을 가져온 뒤 검토 범위를 정한다(`resolveRange`).
2. 작업 폴더를 열고 head 트리, diff, log, 기준 브랜치 규칙 파일을 내보낸다.
3. 리뷰어를 부르고, `applySeverity`를 거친 리뷰를 `renderComment`로 댓글로 만든다.
4. 미리보기면 여기서 돌려준다. 게시면 head를 다시 읽고, 그대로일 때만 댓글을 단다.
5. 성공이든 실패든 `finally`에서 작업 폴더를 지운다.

```js
const workspace = openWorkspace();
try {
  // ... 2, 3단계
  if (!request.post) return { posted: false, body, usage };
  if (pullRequests.read(request.target).head !== pr.head) {
    throw fail('conflict', 'pr_head_moved', `PR #${pr.number} head moved during the review; ...`);
  }
  return { posted: true, url: pullRequests.comment(pr.url, body), body, usage };
} finally {
  workspace.remove();
}
```

- 틀림: 서비스가 `stdout.write(body)`를 하거나 `catch (error) { throw fail('internal', ...) }`로
  감싸는 것. 출력은 CLI가 하고, 오류의 종류는 처음 만든 곳이 정한다([errors.md](errors.md)).
- 게시는 마지막 바깥 효과다. 거절이나 오류 뒤에는 댓글이 없어야 하고, 테스트는 대역에 남은
  댓글 수로 이것을 본다(`post: a head that moved ...`, `cleanup:`).

확인: `node --test tests/review-pr/core/service/*.test.js`. 아래는 출력이 없어야 한다.

```sh
grep -nE "stdout|stderr|exitCode|catch" skills/review-pr/scripts/core/service/*.js
```

## 포트

- 계약은 `core/ports.js`의 JSDoc typedef다. 서비스는 포트를 이름 붙은 인자 하나로 받는다.
- 설정을 가진 클라이언트는 객체다(`PullRequests`, `Repository`, `Reviewer`). 설정 없이 만들거나
  바꾸는 연산 하나는 함수다(`OpenWorkspace`, `RenderComment`).
- 나가는 포트는 필요한 값만 받는다(`target`, `range`, `pr`). `ReviewRequest`를 통째로 넘기지 않고,
  인자 타입도 들어오는 입력에서 빌리지 않는다. 틀림: `read(target: ReviewRequest['target'])`.
  맞음: 둘이 함께 쓰는 `PullRequestTarget`을 따로 둔다.
- 포트를 바꾸면 typedef, 어댑터, 서비스 대역, 이 핸드북을 같은 변경에서 고친다. 옛 이름을
  남기는 별칭은 두지 않는다.

확인: 서비스 테스트의 대역(`pullRequestsWith`, `repositoryWith`, `workspaceWith`, `reviewerWith`,
`rendererWith`)이 typedef의 연산을 모두 갖고, 어댑터 테스트가 같은 연산을 실제로 부른다.
