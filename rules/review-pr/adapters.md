Read when: git, gh, tar, claude나 파일 시스템을 다루는 `adapter/out/**` 코드를 바꾸거나 더할 때.

# 나가는 어댑터

경로는 `skills/review-pr/scripts/` 기준이다. 어댑터는 포트 하나를 바깥 시스템 하나로 잇는다.
값을 돌려주거나 [errors.md](errors.md)의 AppError를 던지고, stdout이나 stderr에는 쓰지 않는다.

## 바깥 프로그램은 command.js로 실행한다

git, gh, tar는 `adapter/out/command.js`의 `runChecked`나 `runCommand`로만 실행한다.
`runChecked`는 0이 아닌 종료를 `internal`/`command_failed`로 바꾼다. 실행조차 못 하면 두 함수 모두
`unavailable`/`command_unavailable`을 던진다. 종료 코드가 답이면(0은 예, 1은 아니오)
`runCommand`로 받고, 그 어댑터가 아는 코드만 해석한다. 나머지는 실패로 던진다.

```js
// adapter/out/git/repository.js: 0과 1은 답이고, 그 밖의 종료는 실패다.
isAncestor(ancestor, descendant) {
  const args = ['merge-base', '--is-ancestor', ancestor, descendant];
  const result = runCommand('git', args, { cwd: root });
  if (result.status > 1) throw fail('internal', 'command_failed', `git merge-base failed: ${...}`);
  return result.status === 0;
},
```

- 틀림: 어댑터에서 `spawnSync('git', ...)`를 바로 부르는 것. 프로그램이 없을 때 `status`가
  `null`이라 `!== 0` 검사가 엉뚱한 답을 내고, 실패 분류가 파일마다 달라진다.
- 예외: `claude`만 `adapter/out/claude/reviewer.js`가 `spawnSync`를 직접 부른다. 제한 시간,
  걸러낸 환경, 리뷰어만의 실패 코드(`reviewer_timeout`, `reviewer_failed` 등)가 필요해서다.
- 확인: `command:`의 세 테스트, `commits: names unknown commits as null and answers ancestry`.

## 리뷰어는 갇힌 채로 돈다

모델, 프롬프트, 노력 수준, 출력 스키마는 `reviewer.js`가 고정한다. 부르는 쪽은 무엇을 볼지만 준다.

- 환경: `ENV_KEEP`의 시스템, 인증, 프록시 변수와 `AWS_*`만 넘긴다. 모델, 엔드포인트, 노력 수준을
  바꾸는 변수는 버린다.
- 인자: `-p --restricted --safe-mode`, `--tools Read,Grep,Glob`, `--permission-mode dontAsk`.
  `--add-dir`는 작업 폴더의 context와 넘침(spill) 폴더 두 곳뿐이다.
- 넘침 폴더는 없을 때만 만들고, 만들었으면 `finally`에서 지운다.
- 프롬프트 치환은 한 번만 훑는다. 넣은 PR 제목과 본문은 다시 치환되지 않고, `</pr-title`이나
  `</pr-description`으로 자기 태그를 닫지 못한다.
- `contract`는 템플릿, 스키마, 모델, 노력 수준의 sha256 앞 12자다. 넷 중 하나가 바뀌면 바뀐다.

```js
const run = readReviewerResult(spawnSync('claude', [/* 위 인자 */], {
  cwd: repoDir, env: reviewerEnv(env), encoding: 'utf8', timeout: REVIEWER_TIMEOUT_MS, /* ... */
}));
```

확인: `reviewer env:`, `prompt:`, `result:`, `failure:` 테스트. 진짜 `claude`는 돌리지 않는다
([testing.md](testing.md)).

## 작업 폴더와 내보낸 트리

- `openWorkspace(tmpDir)`는 `mkdtemp`한 뒤 `realpath`로 연다. `repo/`, `context/`, `context/base/`를
  쓰고, 서비스가 `finally`에서 `remove`를 부른다.
- `hasFile`과 `hasDoc`은 정규화되지 않은 경로, `../`로 시작하는 경로, 절대 경로, 링크를 거절한다.
  모델이 쓴 경로로 작업 폴더 밖을 보지 못하게 하기 위해서다.
- 트리는 `git archive` → `tar` → 링크 지우기로 내보낸다. `.git`이 없어서 리뷰어는 사용자의
  체크아웃에 닿지 못한다. 규칙 문서는 기준 브랜치 끝에서 Markdown만 내보낸다.

확인: `workspace`의 두 테스트, `export: copies files without .git or links, and docs holds only
Markdown`.

## 바깥 응답과 모델 글은 경계에서 바꾼다

- 바깥 응답은 받자마자 필요한 필드로 바꾸고 확인한다. JSON이 아니거나(`parsePullRequest`) 40자
  head, GitHub PR URL, 문자열 base ref가 아니면(`toPullRequest`) `internal`/`pr_unexpected`다.
- 모델이 쓴 글은 믿지 않는다. 댓글에 들어가는 모든 모델 글은 `safeText`(한 줄로, 멘션·링크·
  HTML·자동 링크 무력화, 코드 스팬은 그대로)나 `codeSpan`을 거친다.
- 댓글 본문은 `gh pr comment <url> --body-file -`에 stdin으로 넘긴다. 임시 파일도, 인자 길이
  한계도 없다.

```js
comment(url, body) {
  const args = ['pr', 'comment', url, '--body-file', '-'];
  return runChecked('gh', args, { cwd: root, input: body }).trim();
},
```

확인: `read: a pull request without a GitHub URL is unexpected`, `comment: sends the body on stdin
and returns the comment URL`, `comment: model text cannot ping, link, embed HTML, or forge
structure`.
