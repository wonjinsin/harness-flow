# 0003. 트랜잭션은 `WithinTransaction`과 `txCtx` 하나로 묶는다

- 상태: 승인(2026-12-09). eval은 아래 결과에 적은 대가(A4)를 받아들이고 통과했다.
- 날짜: 2026-11-29
- 관련: [0002](0002-rules-kept-and-cut.md), [0004](0004-error-cause-safety.md),
  [0006](0006-verification.md)

## 맥락

트랜잭션 규칙은 문제가 생길 때마다 커밋 세 번에 걸쳐 늘었다.

- 44f37d7(2026-11-15): eval에서 callback이 `Transaction` 값을 받아 repository를 꺼내 쓰는 모양이
  나왔다. 이 모양에서는 rollback 뒤 같은 repository로 하는 일반 쓰기가 실패했다. 그래서 callback은
  `txCtx`만 받고, 이미 주입된 provider·repository를 `txCtx`로 부르게 했다.
- ce76448(2026-11-27): 잠금과 확인을 하는 선행 단계, 트랜잭션마다 fence 한 번, 결과를 돌려주는
  `InTransaction[T]`, adapter는 runner를 갖지 않는다는 규칙을 더했다.
- 57c4a0b(2026-11-28): 중첩 호출은 바깥 트랜잭션에 합류하고, 합류한 쪽 오류는 rollback-only로
  표시한다. orchestration이 service 작업을 다시 쓰게 하려는 사용자 결정이었다.

사용자 정정(2026-11-28, 원문):

> 트랜잭션 그냥 내가 원했던 거는 `err := s.transactor.WithinTransaction(ctx, func(txCtx
> context.Context) error {` 이렇게 해서 이걸로 묶는다라는 것만 원했던 거거든 … 필요한 곳에는
> 트랜잭션으로 감싸고 그냥 기본으로 감싸라는 것도 별로고 … 트랜잭션이 원래는 안에서 막 다른
> 프로바이더라도 리포지토리를 갖고 있고 막 이런 게 문제였어서 추가된 거라 좀 확인해줘.

기록을 확인하니 사용자 기억과 같았다. 처음 문제는 callback 안에서 repository를 따로 꺼내 쓰는
것이었고, 그 뒤의 규칙은 다른 문제를 막으려고 덧붙은 것이다.

## 결정

1. 모양은 하나다. 아래 이름은 예시다.

   ```go
   err := s.transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
   	if err := s.users.Insert(txCtx, user); err != nil {
   		return err
   	}
   	return s.audits.Append(txCtx, entry)
   })
   ```

   callback은 `txCtx`만 받는다. `func(tx Transaction) error`와 `tx.Users()` 같은 접근자는 반례로
   둔다.
2. 여러 쓰기가 함께 성공하거나 함께 실패해야 할 때만 감싼다. '기본으로 감싸라'는 규칙도, 읽기만
   하는 작업에 대한 규칙도 두지 않는다.
3. service, orchestration, shared만 `WithinTransaction`을 부른다. adapter는 트랜잭션을 열지 않고,
   callback 안에서는 외부 I/O를 하지 않는다. scope는 db runner만 만들고, core는 열거나 commit하지
   못한다.
4. callback 밖으로 값을 꺼내는 캡처는 허용한다. 꺼낸 값은 돌려받은 `err`를 확인한 뒤에만 쓴다.
   `InTransaction[T]`는 뺀다.
5. 중첩 호출은 바깥 트랜잭션에 합류하고, 가장 바깥만 commit한다. 합류한 쪽이 오류를 돌려주면 바깥이
   그 오류를 삼켜도 rollback-only가 된다. commit 뒤에 할 일은 가장 바깥 작업이나 outbox가 맡는다.
6. commit 오류는 결과를 모를 수 있다. rollback됐다고 보고하지 않는다.
7. 잠금 규칙, 선행 단계, 잠금 순서, fence는 뺀다. 사용자(원문): "lock같은 규칙있으면 그것도 빼줘
   지금 있기에 너무 무거워".
8. runner 코드는 라이브러리별 `when/` 파일에 약 65줄로 둔다. 남기는 동작: `txCtx`에서 트랜잭션
   꺼내기, 합류, rollback-only, 오류·panic 때 rollback. 빼는 동작: 끝난 scope 표시(database/sql이
   `ErrTxDone`으로 막는다), 다른 DB pool 검사(DB 하나 기준), `CommitError` 타입(시작·rollback-only·
   commit 실패는 `Internal`과 작업 code로 감싼다, [0004](0004-error-cause-safety.md)), commit 직전
   `ctx.Err()` 확인.
9. 예제는 stock·reservation 대신 예제 프로젝트와 같은 user + audit을 쓴다.

## 근거

- 사용자가 원한 것은 모양 하나였다. 처음 문제를 막는 `txCtx` 규칙과, orchestration 재사용에 필요한
  합류 규칙만 남긴다.
- `InTransaction[T]`는 캡처를 없애려고 들어왔다. 사용자는 캡처를 허용하고 'err 확인 뒤에만 값을
  쓴다'로 정했다. 위험한 것은 캡처 자체가 아니라 실패한 트랜잭션에서 나온 값을 쓰는 것이다.
- 합류와 rollback-only는 결과만으로 확인하기 어려워 runner 코드를 남긴다. 나머지 검사는 라이브러리가
  이미 막거나, DB 하나인 기본 구성에서는 필요 없다.

## 결과

- port가 단순해진다. callback에 넘기는 것이 `txCtx` 하나라 접근자 모양으로 잘못 쓸 여지가 준다.
- 대가: callback 밖으로 빼돌린 `txCtx`로 commit 직전에 하는 쓰기는 막지 못한다. DB를 둘 이상 쓰는
  프로젝트는 다른 pool 검사를 스스로 더한다. 잠금이 필요한 프로젝트도 스스로 정한다.
- 대가(eval, 2026-12-09): 캡처 규칙만으로는 실수를 다 막지 못했다. candidate 두 단계 실행 4번 중
  2번에서 stage 1 핸드북의 단계 예제가 `return scored, err`처럼 오류를 확인하기 전에 값을 돌려줬고,
  구현이 그 예제를 그대로 옮겼다. 호출자가 오류를 먼저 확인해 잘못된 값이 쓰이지는 않았다.
  reference에 반례를 더한 뒤에도 2번 중 1번으로 같았다. baseline은 `InTransaction[T]`가 구조로
  막아 두 번 다 통과했다. 사용자는 이것을 `InTransaction[T]`를 뺀 대가로 받아들였다.
- 예제 runner도 같이 줄이고, 끝난 scope와 다른 pool을 시험하던 예제 테스트 2개를 지운다.
- 이 결정에 맞춰 eval 기준(A3, A4, A6, Context-carried, Variation D)을 고쳤다. 목록은
  [0006](0006-verification.md)이 가리키는 eval 절에 있다.
