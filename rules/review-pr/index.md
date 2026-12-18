# review-pr 코드 핸드북

`skills/review-pr/scripts/`와 `tests/review-pr/`의 구조와 코딩 규칙이다. setup의 Go 청사진을
Node.js CommonJS CLI에 맞게 옮겼다. 저장소의 `AGENTS.md`가 이 핸드북보다 위다. 둘이 부딪히면
`AGENTS.md`를 따르고, 충돌을 숨기지 말고 알린다.

## 작업별로 읽을 파일

| 작업 | 읽을 파일 |
|---|---|
| 계획 세우기 | [source-tree.md](source-tree.md), [domain-and-service.md](domain-and-service.md) |
| 판정 규칙 바꾸기 | [domain-and-service.md](domain-and-service.md), [testing.md](testing.md) |
| 서비스 흐름 바꾸기 | [domain-and-service.md](domain-and-service.md), [errors.md](errors.md) |
| 판단 두기, 옮기기 | [behavior-traces.md](behavior-traces.md) |
| 인자, 출력, 종료 코드 바꾸기 | [cli-contract.md](cli-contract.md), [errors.md](errors.md) |
| 옵션 더하기, 요청 경로 바꾸기 | [vertical-slice.md](vertical-slice.md) |
| git, gh, claude, 파일 다루기 | [adapters.md](adapters.md), [errors.md](errors.md) |
| 새 파일, 새 이름 | [source-tree.md](source-tree.md), [naming-and-style.md](naming-and-style.md) |
| 테스트 쓰기 | [testing.md](testing.md) |
| 리뷰 | 바뀐 경로에 해당하는 파일 전부, [vertical-slice.md](vertical-slice.md) |
| setup 새로 고침 | 이 파일 전체, 그다음 setup의 adoption 문서 |

## 프로필

- Node.js 22, CommonJS, 모든 파일 첫 줄 `'use strict'`. `node:*` 내장 모듈만 쓴다.
- 외부 프로그램은 `git`, `gh`, `claude`, `tar`뿐이고 `spawnSync`로 동기 실행한다.
- 테스트는 `node --test`(`node:test`, `node:assert/strict`).

## 책임과 경로

경로는 `skills/review-pr/scripts/` 기준이다. 테스트는 `tests/review-pr/` 아래 같은 경로에 둔다.

| 책임 | 경로 |
|---|---|
| 진입점, 객체 조립, 환경 읽기 | `review-pr.js` |
| 들어오는 어댑터: 인자, 출력, 종료 코드 | `adapter/in/cli/cli.js` |
| 포트 계약 (JSDoc typedef) | `core/ports.js` |
| 유스케이스 흐름 | `core/service/review-service.js` |
| 리뷰 받아들이기, 심각도, 결론, 주의도 | `core/domain/review.js` |
| 규칙 파일 고르기와 분류 | `core/domain/rule-files.js` |
| PR 읽기, 댓글 달기 (`gh`) | `adapter/out/github/pull-requests.js` |
| 리뷰를 GitHub 댓글 마크다운으로 | `adapter/out/github/comment.js` |
| 저장소 조회와 내보내기 (`git`) | `adapter/out/git/repository.js` |
| 리뷰어 실행 (`claude`) | `adapter/out/claude/reviewer.js` |
| 리뷰어 출력 스키마와 변환 | `adapter/out/claude/review-schema.js` |
| 임시 작업 폴더 | `adapter/out/filesystem/workspace.js` |
| 외부 프로그램 실행과 실패 분류 | `adapter/out/command.js` |
| 기술 부품: 오류 타입, 코드 스팬 | `pkg/app-error.js`, `pkg/markdown.js` |

## 전달 방식과 상태

- 방식: 공유 핸드북 + 고른 독자. 위치는 `rules/review-pr/`.
- 독자: `AGENTS.md`의 안내 절 하나. Claude Code는 `CLAUDE.md`(`@AGENTS.md`)로, Codex와 OMP는
  직접 읽는다. 모든 에이전트가 이 한 절을 더 보고, 위 두 경로를 다룰 때만 이 핸드북을 연다.
- 상태: 핸드북과 `AGENTS.md` 안내를 저장소에 커밋했다(설치됨). 새 세션이 실제로
  읽는지는 확인하지 않았다(활성 미확인).
- 스킬 폴더는 사용자에게 배포되므로 `skills/review-pr/**` 안에서 이 핸드북을 가리키지 않는다.

## 처분 장부 (코드가 지금 따르는지는 맨 아래 검증 절)

| setup 참고 파일 | 처분 | 이 핸드북 파일 |
|---|---|---|
| source-tree, dependencies, responsibilities | 채택 | source-tree.md |
| domain, service, ports, types | 채택 | domain-and-service.md |
| behavior-ownership, behavior-example | 채택 | behavior-traces.md, vertical-slice.md |
| errors | 채택, 지역 예외 있음 | errors.md |
| http-contract, http-dto, http-handler | 해당 없음: HTTP 없음 | 역할은 cli-contract.md |
| persistence, transactions | 해당 없음: 저장 상태 없음 | 아래 이유 |
| logging | 해당 없음: 대화형 1회 실행 | cli-contract.md |
| testing | 채택, 지역 예외 있음 | testing.md |
| naming-and-signatures | 채택 | naming-and-style.md |
| lint-and-format | 해당 없음: Go 도구 | naming-and-style.md |
| when/ 전부 (Chi, Zerolog, Ent, SQL, PostgreSQL) | 해당 없음: 쓰지 않음 | 없음 |

- persistence: 임시 파일은 끝나면 지우고 PR 댓글 하나만 남는다. 리뷰 기록을 저장하면 다시 본다.
- logging: 호출한 에이전트가 stdout, stderr를 읽는다. CI처럼 사람 없이 돌면 다시 본다.
- lint: JS 린터가 없고 외부 린터가 JS를 다시 포맷할 수 있다(`AGENTS.md`). 들이면 다시 본다.

## 지역 예외

| 예외 | 이유 |
|---|---|
| 테스트를 주인 옆이 아니라 `tests/review-pr/`에 둔다 | 스킬 폴더는 사용자에게 배포된다 |
| 공개 문구 고정, stderr 싣기, `command_failed` 하나 | [errors.md](errors.md#지역-예외) |
| 포트는 JSDoc typedef이고 실행 중 검사하지 않는다 | CommonJS에는 인터페이스가 없다 |
| 취소 인자가 없다 | 동기 실행이다. 수명은 프로세스와 리뷰어 타임아웃이 맡는다 |

## 검증 (2026-12-18, master 위로 옮긴 뒤)

| 확인 | 결과 |
|---|---|
| `node --test` (저장소 전체) | 302개 통과 |
| `node --test 'tests/review-pr/**/*.test.js'` | 76개 통과 |
| 각 파일 `확인` 절의 grep (의존 방향, 환경 읽기, 이름, 인자 수) | 모두 출력 없음 |
| 파일마다 100줄, 100칸 이하(한글 2칸), 상대 링크와 앵커 | 10개 파일, 링크 37개 모두 맞음 |
| CLI 기준선 31개 (리팩터링 전 출력과 비교) | 30개 같음, 1개는 새로 만든 SHA만 다름 |

한계: 핸드북 로딩은 확인하지 않았다. `reviewer_timeout`은 테스트가 없다. 100칸 넘는 코드 줄은
검사하지 않는다. `repository.js`가 내는 `binary` 필드는 쓰는 곳이 없다.
