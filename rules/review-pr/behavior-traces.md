Read when: 판단을 새로 두거나, 한 층에서 다른 층으로 옮기거나, 리뷰 결과의 모양을 바꿀 때.

# 판단 따라가기

경로는 `skills/review-pr/scripts/` 기준이다. 세 예는 같은 질문으로 끝난다. 이 판단의 주인은
누구이고, 그 주인을 직접 확인하는 테스트는 무엇인가. 규칙 자체는
[domain-and-service.md](domain-and-service.md)가 정한다.

## 1. 겹친 판단: 무엇이 막는가

막음은 실패 장면이 있거나, 기준 브랜치에 `REVIEW.md`가 있고 지적이 그 규칙을 댈 때만이다.
사실(기준 브랜치에 `REVIEW.md`가 있는지)은 포트가 주고, 판단은 도메인이 한다.

```js
// 전: 563줄 진입점 한 파일 안. 판단, 사실 읽기, 렌더링이 한곳에 있었다.
review: applySeverity(review, { reviewMdOnBase: docExists('REVIEW.md') }),

// 후 (core/service/review-service.js): 서비스는 사실만 묻고 도메인에 넘긴다.
review: applySeverity(run.review, { reviewMdOnBase: workspace.hasDoc('REVIEW.md') }),
```

- 주인: `applySeverity`(`core/domain/review.js`). 결론 순서는 `verdictOf`가 정한다.
- 직접 확인: 도메인 테스트 `severity: a failure scenario or a base-branch REVIEW.md rule ...`와
  `verdict: says who moves next ...`.
- 이음 확인: 서비스 테스트 `severity: a rule finding blocks only when REVIEW.md is on the base
  branch`가 포트의 사실이 판단까지 가는지 본다.

## 2. 모음 계산: 주의도

주의도는 바뀐 파일 목록 전체를 더해서 낸다. 400줄 또는 20파일을 넘으면 1점 더, 최대 5다.

```js
// 전: 진입점 안 renderComment가 같은 파일의 attentionOf를 불렀다.
const attention = attentionOf(review.attention.impact, changed);

// 후 (adapter/out/github/comment.js): 같은 호출이지만 주인이 도메인으로 갔다.
const { verdictOf, attentionOf } = require('../../../core/domain/review');
const attention = attentionOf(review.attention.impact, changed);
```

- 주인: `attentionOf`. 렌더러는 `attention.score`, `files`, `added`, `deleted`를 쓰기만 하고
  다시 더하지 않는다.
- 직접 확인: `attention: a change over 400 lines or 20 files adds one point, up to five`.
  경계값을 쓴다. 250+150줄은 3점 그대로, 250+151줄은 4점, 20파일은 그대로, 21파일은 1점 더.

## 3. 표현 바꾸기: 모델 JSON → 리뷰 → 댓글

모델이 준 JSON은 세 단계로 바뀐다. 모양 맞추기는 어댑터, 뜻 확인은 도메인, 글로 쓰기는
렌더러가 맡는다.

```js
// 전: 한 함수가 스키마 확인, 받은 값 고치기, 뜻 확인을 모두 했다.
function validateReview(value) {
  const review = conform(REVIEW_SCHEMA, value);
  review.findings.forEach((finding, index) => {
    finding.rule_file = ruleFileOf(finding.rule_file); // 받은 값을 그 자리에서 고침
    // ...
  });
}

// 후 (adapter/out/claude/review-schema.js): 모양은 여기서, 뜻은 도메인에서.
function parseReview(value) {
  return acceptReview(conform(REVIEW_SCHEMA, value));
}
```

- 주인: `conform`(스키마 모양, 허용 값의 대소문자) → `acceptReview`(빈 곳 거절, 규칙 파일
  이름을 종류로, 새 값을 돌려줌) → `renderComment`(이스케이프한 마크다운).
- 실패 경로: 모양이 틀리면 `conform`이, 뜻이 틀리면 `acceptReview`가 `internal`/`review_invalid`를
  던진다. 리뷰어 어댑터는 이 오류를 감싸지 않고 그대로 올린다.
- 직접 확인: `reviewer output: names the field that breaks the schema`(모양),
  `accept: names each rule file by its kind and leaves the given review as it was`(뜻, 받은 값
  그대로), `comment: model text cannot ping, link, embed HTML, or forge structure`(글).

## 새 판단을 둘 때

1. 그 판단이 정하는 값을 찾는다. 리뷰 결과의 뜻이면 `core/domain`, 바깥 시스템의 모양이면 그
   어댑터다.
2. I/O가 필요하면 사실은 포트로 읽고 판단은 순수 함수에 넘긴다(1번 예).
3. 주인을 직접 부르는 테스트를 먼저 쓴다. 경계값과 실패 경로를 넣는다.
4. 호출하던 쪽에서 옛 계산을 지운다. 같은 기준이 두 곳에 남지 않게 grep으로 확인한다.
