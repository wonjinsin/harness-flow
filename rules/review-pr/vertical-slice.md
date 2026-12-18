Read when: CLI 옵션을 더하거나 바꿀 때, 또는 요청 하나가 지나는 경로를 처음부터 끝까지 바꿀 때.

# 세로 조각: `--range`

경로는 `skills/review-pr/scripts/` 기준이다. `--range <from>..<to>`는 PR의 일부 커밋만 리뷰하게
한다. 한 값이 모든 층을 지나고, 층마다 검사하는 것이 다르다.

| 층 | 하는 일 | 거절 | 테스트 |
|---|---|---|---|
| `adapter/in/cli/cli.js` | 모양: 7~40자리 16진수 둘 | `scope_refused` | `scope:` 둘 |
| `core/ports.js` | `ReviewRequest.range`: `{from, to}` 또는 `null` | 없음 | 없음 |
| `core/service/review-service.js` | 뜻: 있는 커밋, PR 안, 앞뒤 순서 | `range_*` | `range:` 넷 |
| `adapter/out/git/repository.js` | `git`에 묻기만 한다 | `command_failed` | `commits: ...` |
| `review-pr.js` | 진짜 저장소를 서비스에 꽂는다 | 없음 | 끝에서 끝 |

## 1. CLI는 모양만 본다

```js
// adapter/in/cli/cli.js, parseCli 안
const [from, to, extra] = values.range.split('..');
if (extra !== undefined || !SHA.test(from || '') || !SHA.test(to || '')) {
  throw refuse('--range takes two commit SHAs as <from>..<to>');
}
range = { from: from.toLowerCase(), to: to.toLowerCase() };
```

`main..HEAD`나 `--upload-pack=x..abc1234`는 여기서 `invalid`/`scope_refused`로 끝나고, 서비스는
만들어지지도 않는다. 커밋이 있는지는 모른다. 그것은 저장소가 있어야 아는 뜻이다.

```js
// 틀림: 파싱이 git을 부른다. 파싱이 I/O를 하고, 범위 규칙이 CLI와 서비스 두 곳이 된다.
if (runCommand('git', ['rev-parse', '--verify', from]).status !== 0) throw refuse('unknown');
```

## 2. 서비스가 뜻을 정한다

```js
// core/service/review-service.js, resolveRange 안 (메시지는 줄임)
const commit = (sha) => {
  const found = repository.resolveCommit(sha);
  if (!found) throw fail('invalid', 'range_unknown_commit', `Refused: ... (${sha}).`);
  return found;
};
const from = commit(range.from);
const to = commit(range.to);
if (!repository.isAncestor(to, head)) throw fail('invalid', 'range_outside_pr', /* ... */);
if (from === to || !repository.isAncestor(from, to)) {
  throw fail('invalid', 'range_not_ancestor', /* ... */);
}
return { from, to };
```

`range`가 `null`이면 PR 전체다. `mergeBase(base, head)`가 head와 같으면 `conflict`/`pr_no_changes`.
성공하면 짧은 SHA가 40자리 커밋이 되어 diff, log, 리뷰어 입력에 같은 값으로 들어간다.

## 3. 포트와 어댑터는 묻기만 한다

`Repository.resolveCommit(sha)`는 커밋이면 40자리, 아니면 `null`이다. `isAncestor(a, d)`는
참이나 거짓이다. 어댑터는 판단하지 않고 `git`의 답을 옮긴다.

```js
// adapter/out/git/repository.js
const result = runCommand('git', ['merge-base', '--is-ancestor', ancestor, descendant],
  { cwd: root });
if (result.status > 1) throw fail('internal', 'command_failed', /* stderr */);
return result.status === 0;   // 0: 조상이다, 1: 아니다
```

`resolveCommit`은 `git rev-parse --verify --quiet <sha>^{commit}`이 0이 아니면 `null`이다.

## 4. 조립과 종료 코드

`review-pr.js`의 `compose()`가 `createGitRepository({ root })`를 서비스에 넘긴다. `compose`는
파싱이 끝난 뒤에만 불린다. 서비스가 던진 `invalid`는 `exitFor`가 종료 코드 2와 꾸밈 없는
메시지로 바꾼다([cli-contract.md](cli-contract.md)).

## 확인

- 층마다 위 표의 테스트. 서비스의 `range:` 테스트는 대역으로 kind, code, 메시지를 본다.
- 끝에서 끝: `cli: --range reviews only commits inside the PR`. 짧은 SHA 범위는 종료 0이고
  리뷰어가 40자리 `from`, `to`를 받는다. PR 밖, 거꾸로, 같은 커밋, 없는 커밋은 종료 2이고
  stderr가 `Refused: --range`로 시작하며, 리뷰어는 한 번만 불렸다.

## 새 옵션이나 요청 경로를 더할 때

1. `ReviewRequest` typedef에 필드를 더한다. 모양 검사는 CLI, 뜻 검사는 서비스나 도메인이 한다.
2. 서비스 테스트를 대역으로 먼저 쓰고 서비스를 고친다.
3. 새 포트 연산이 필요하면 typedef, 서비스 대역, 어댑터, 진짜 git 또는 가짜 프로그램 테스트를
   같은 변경에서 더한다.
4. `parseCli` 테스트에 받는 값과 거절하는 값을 더한다.
5. 끝에서 끝 테스트에 성공 한 번과 거절 한 번(종료 2)을 더한다.
6. [cli-contract.md](cli-contract.md)를 고친다. `SKILL.md`의 사용법도 바뀌면 `writing-skills`를
   먼저 부른다.
