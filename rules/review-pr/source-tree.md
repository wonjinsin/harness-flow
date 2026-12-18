# 소스 트리와 의존 방향

경로는 `skills/review-pr/scripts/` 기준이다. 파일마다 맡는 일은
[index.md](index.md#책임과-경로)의 표가 정한다. 이 파일은 놓는 자리와 부르는 방향을 정한다.

## 트리

```text
review-pr.js                    진입점, 조립 (compose)
core/ports.js                   포트 계약 (JSDoc typedef만)
core/service/review-service.js  유스케이스 하나
core/domain/review.js           리뷰의 뜻: 받아들이기, 심각도, 결론, 주의도
core/domain/rule-files.js       규칙 파일 고르기와 분류
adapter/in/cli/cli.js           들어오는 어댑터
adapter/out/command.js          git, gh, tar 실행
adapter/out/git/repository.js
adapter/out/github/pull-requests.js, comment.js
adapter/out/claude/reviewer.js, review-schema.js
adapter/out/filesystem/workspace.js
pkg/app-error.js, markdown.js   업무 뜻이 없는 기술 부품
```

## 의존은 안쪽으로만

`require`는 아래 표에 있는 것만 부른다. 코어는 어댑터를 모르고 포트를 인자로 받는다.
JSDoc의 `import('…/core/ports')`는 실행되지 않는 타입 참조라 어느 층에서나 쓴다.

| 파일 | 부를 수 있는 것 |
|---|---|
| `review-pr.js` | 모든 어댑터, `core/service` |
| `adapter/in/*` | `pkg` |
| `adapter/out/*` | `core/domain`, `pkg`, `adapter/out/command.js`, 같은 폴더 |
| `core/service` | `core/domain`, `pkg` |
| `core/domain` | 같은 폴더, `pkg/app-error.js` |
| `pkg` | `node:*`만 |

```js
// core/service/review-service.js: 포트를 인자로 받는다.
function createReviewService({ pullRequests, repository, openWorkspace, reviewer, renderComment }) {

// 틀림: 코어가 어댑터를 부르면 테스트 대역을 넣을 수 없고, 서비스 테스트에서 git이 실제로 돈다.
const { createGitRepository } = require('../../adapter/out/git/repository');
```

확인 (둘 다 출력이 없어야 한다):

```sh
grep -rn "adapter/" skills/review-pr/scripts/core skills/review-pr/scripts/pkg
grep -rn "core/service" skills/review-pr/scripts/adapter
```

## 조립과 환경은 진입점에서만

`review-pr.js`의 `compose`만 어댑터를 만들고 서비스에 잇는다. `process.env`, `os.homedir()`,
`os.tmpdir()`, 현재 폴더도 여기서만 읽어 값으로 넘긴다. `review-pr.js`는 아무것도 내보내지 않는다.

```js
reviewer: createReviewer({
  promptPath: path.join(__dirname, '..', 'reviewer-prompt.md'),
  configDir: process.env.CLAUDE_CONFIG_DIR || path.join(os.homedir(), '.claude'),
  env: process.env,
}),
```

- 틀림: `reviewer.js`가 `process.env`를 직접 읽는 것. 테스트가 환경을 줄 수 없고, 어떤 변수가
  리뷰어에 닿는지 한곳에서 보이지 않는다.
- `git`, `gh`, `tar`는 `spawnSync` 기본값대로 부모 환경을 물려받는다. 사용자의 git 설정과 gh
  인증을 써야 하기 때문이다. `claude`만 걸러낸 환경을 받는다([adapters.md](adapters.md)).
- `compose`는 인자 해석이 끝난 뒤에만 불린다. 그래서 거절된 호출은 `git rev-parse`도 돌리지
  않는다([cli-contract.md](cli-contract.md)).

확인 (출력이 없어야 한다):

```sh
grep -rnE "process\.|os\.(homedir|tmpdir)|console\." skills/review-pr/scripts --include='*.js' \
  | grep -v "^skills/review-pr/scripts/review-pr.js:"
```

## 새 파일을 놓는 자리

- 업무 뜻이 있는 순수 판단은 `core/domain/`에 둔다. I/O가 하나라도 필요하면 서비스나 어댑터다.
- 바깥 시스템을 다루면 `adapter/out/<상대>/`에 둔다. 상대는 git, github, claude, filesystem처럼
  바깥 시스템 이름이다.
- 업무 뜻이 없고 두 층 이상이 쓰는 부품만 `pkg/`에 둔다. 한 파일만 쓰면 그 파일 안에 둔다.
- 새 유스케이스는 `core/service/<동사-명사>-service.js` 하나로 만들고 포트는 `core/ports.js`에
  더한다. 조립은 `review-pr.js`의 `compose`에 더한다.
- 테스트는 `tests/review-pr/` 아래 같은 경로의 `<파일>.test.js`다([testing.md](testing.md)).

확인 (출력이 없어야 한다):

```sh
cd skills/review-pr/scripts && for f in $(find . -name '*.js' ! -name ports.js); do
  [ -f "../../../tests/review-pr/${f%.js}.test.js" ] || echo "no test: $f"; done
```
