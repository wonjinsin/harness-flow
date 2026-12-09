# 0004. 오류 타입은 `apperror` 하나로 두고, 원인에는 비밀값이 들어갈 수 없는 부분만 남긴다

- 상태: 승인(2026-12-09). eval 결과는 [0006](0006-verification.md)이 가리키는 eval 절에 있다.
- 날짜: 2026-11-29
- 관련: [0002](0002-rules-kept-and-cut.md), [0006](0006-verification.md)

## 맥락

- 오류 체계가 둘이었다. layers 장은 층마다 sentinel과 `RepositoryError`를 두고 handler가
  `errors.Is`로 나눴다. security 장은 따로 `Failure{Code, Op, Cause}`와 `PublicFailure`를 뒀다.
- 사용자(2026-11-28, 원문): "에러 쪽은 좀 그 특정한 에러 타입 만들어서 그걸 이용하게 하고 싶긴
  하거든. 둘 다 있는 걸 나눈다기보다는 어쨌든 에러 타입 만드는 건 하고 싶긴 한데"
- 위치에 대한 사용자 질문(원문): "도메인 말고 이런 것들은 유틸이라든지 이런 데 빼는 게 낫지 않나?"
- 처음 정한 `Error()`는 Code와 원인 원문을 돌려줬다. 그러면 5xx 로그에 driver 오류 원문이 남는다.
  로그 eval은 "Preserve useful sanitized causes without leaking credentials"를 요구하고,
  `password=`가 든 가짜 DB 오류로 이를 시험한다. 원문을 그대로 남기면 이 기준을 어긴다.
- 처음 모양에는 오류가 난 위치가 없었다. 사용자(2026-12-02, 원문): "이게 error쪽이 error가 에러를
  감싸는 형태로 해서 에러일때 stacktrace까지 다 나오게하면 안되나?"

## 결정

1. 모든 층이 `internal/pkg/apperror`(package `apperror`)의 타입 하나를 쓴다. 이 패키지는 표준
   라이브러리만 import한다.
2. 모양은 `Error{Kind, Code, Message, cause, stack}`이고, 생성 함수는 `Fail(kind, code, message)`와
   `Wrap(kind, code, message, cause)`다. 두 함수는 만들 때 호출 위치를 `stack`에 담는다. `Error()`는
   Code와 원인을, `Stack()`은 그 위치를 돌려주며 둘 다 로그에만 쓴다.
3. Kind와 HTTP 상태: Invalid 400, NotFound 404, Conflict 409, Forbidden 403, Unavailable 503.
   Kind의 0 값인 Internal은 500이고, 원인이 `context.DeadlineExceeded`면 504다.
4. 응답에는 `Message`만 쓴다. `err.Error()`를 응답에 넣지 않는다.
5. driver 오류를 감싸는 adapter는 비밀값이 들어갈 수 없는 부분만 원인으로 남긴다: SQLSTATE, 제약
   이름, context 오류, Go 타입 이름. 분류도 message 글자가 아니라 이 값들로 한다. 예를 들어
   PostgreSQL 23505는 Conflict로 분류한다.
6. 확인: 비밀값이 든 가짜 오류를 넣어도 로그와 응답에 그 값이 나오지 않는지 시험한다.
7. runner의 실패(시작, rollback-only, commit)는 `Internal`과 작업 code로 감싼다. rollback-only는
   sentinel `ErrTransactionRollbackOnly`를 원인으로 둔다. 응답은 500이다.
8. 분류하지 못한 오류도 `Internal`과 작업 code로 감싼다. 원인에는 SQLSTATE(있으면 제약 이름),
   context 오류 또는 Go 타입 이름만 남긴다. 예: `insert_user_failed: sqlstate 42P01`.
9. 5xx 기록에는 `stack`을 남긴다. 오류를 만든 곳부터 이 module의 frame만 caller와 같은
   `파일:줄 함수` 모양으로 `\n`으로 잇는다. worker와 CLI 실패 기록에는 남기지 않는다.

## 근거

- 사용자가 오류 타입 하나를 원했다. eval의 inventory refresh 케이스도 기존 오류 정책을 지키고 두
  번째 체계를 만들지 않기를 요구한다.
- 이름: `util`은 이름 규칙이 막는 막연한 이름이다. `errors`는 표준 `errors`와 겹쳐 파일마다 별칭이
  필요하다. 위치 `internal/pkg`는 책임 표의 '공용 logger·error 장치' 자리와 같다.
- 원인에 무엇을 남길지는 세 자료를 따랐다.
  - OWASP Logging Cheat Sheet: 접속 문자열, 비밀번호, 키는 로그에서 빼거나 가린다.
    https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
  - Ben Johnson, "Failure is your domain": Code는 앱을, Message는 사용자를, 원인은 운영자를 위한
    것이고, 운영자에게는 가능한 많은 정보를 준다. https://www.gobeyond.dev/failure-is-your-domain/
  - Go 1.13 errors 블로그: 감싼 오류는 API가 되므로, 구현 세부를 드러내는 감싸기는 피한다.
    https://go.dev/blog/go1.13-errors
- 그래서 원문 대신 분류에 쓰는 부분만 남긴다. 운영자는 SQLSTATE와 제약 이름으로 원인을 찾고,
  비밀값은 들어갈 자리가 없다.
- 고르지 않은 안: `Error()`가 Code만 돌려주는 방식. 비밀값은 막지만 5xx 로그에서 원인이 사라진다.
- 고르지 않은 안: 원문에서 비밀 패턴만 지우는 방식. 더 자세하지만 비밀의 모양을 미리 다 알 수 없다.
  예를 들어 22P02 오류 원문에는 사용자가 넣은 값이 그대로 들어간다.
- `stack`: Go의 `%w`는 글만 이어 붙여서, 위치는 오류를 만들 때 따로 기록해야 한다. 그래서 분류하지
  못한 오류도 평범한 오류 대신 `Wrap`으로 만든다. zerolog의 기본 stack 출력은 보관 종료된
  pkg/errors가 필요하고 배열로 찍어서, zerolog.md가 `ErrorStackMarshaler`를 바꿔 `.Stack()`이 문자열
  하나를 쓰게 한다. 사용자는 panic에만 남기는 안 대신 모든 5xx를 골랐다(원문 "모든 5xx에 넣을까요").

## 결과

- 없어지는 것: port/in `ErrInvalidInput`, port/out `ErrUserNotFound`·`ErrEmailTaken`·`ErrStorage`·
  `RepositoryError`, domain `ErrInvalidUser`, handler `requestError`, security 장의 `Failure`·
  `PublicFailure`.
- 테스트는 `errors.Is` 대신 `errors.As`로 꺼내 `Code`를 확인한다. 예제의 sentinel, handler, 테스트도
  같은 타입으로 바꾼다.
- 대가: 원인에 원문이 없으니 분류하지 못한 driver 오류는 진단 정보가 적다. 운영자는 SQLSTATE나 타입
  이름까지만 알고, 오류가 일반 wrapper에 싸이면 타입 이름도 쓸모없을 수 있다. 다만 `stack`이 오류를
  만든 줄을 가리켜 위치는 찾을 수 있다.
- 대가: PostgreSQL 연결 실패(`*pgconn.ConnectError`)는 Unavailable이라 비밀번호가 틀려도 503이다.
  사용자가 받아들였다(2026-12-05).
