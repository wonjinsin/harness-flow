# 0002. 남길 규칙과 뺄 규칙을 고른 기준

- 상태: 승인(2026-12-09). eval 결과는 [0006](0006-verification.md)이 가리키는 eval 절에 있다.
- 날짜: 2026-11-29
- 관련: [0001](0001-reference-structure.md), [0003](0003-transactions.md),
  [0004](0004-error-cause-safety.md), [0006](0006-verification.md)

## 맥락

[0001](0001-reference-structure.md)의 새 구조에 담을 내용을 장마다 골랐다. 사용자가 정한 원칙은
둘이다.

- "compact하게 architecture라던지 진짜 필요한 규칙만을 넣고싶은거임"(2026-11-28)
- "lock같은 규칙있으면 그것도 빼줘 지금 있기에 너무 무거워"(2026-11-28)

장마다 '뺌 / 줄여 남김 / 남김'을 제안하고 사용자가 항목마다 정했다. eval이 확인하는 내용을 빼야 하면
eval 문구를 고치는 것도 함께 승인받았다.

## 결정: 남긴 것

- 구조: 소스 트리, import 방향, 서비스 영역 세 개와 호출 규칙, `main`의 조립과 worker
  시작·drain·join, 책임 표(outbox 행 포함). 인증은 middleware가, 인가는 service가 대상 객체를 보고
  한다.
- HTTP: 기본 라우트, 응답 4필드 계약, middleware 순서, renderer.
- domain: 집합체 규칙과 핸드북의 집합체 지도, 생성과 복원의 구분. domain은 시각을 인자로 받고,
  service는 `time.Now()`를 직접 부른다. 시각 정밀도는 따로 맞추지 않는다.
- 코드 한 줄기: command, inbound·outbound port, service, DTO·mapper, controller를 완전한 코드로
  하나씩 두고, 각각 잘못된 예를 붙인다.
- persistence: provider는 읽기, repository는 쓰기. 집합체 범위 SQL, unique 제약 위반만 conflict,
  version 조건과 영향 행 정확히 1개, 검토된 migration 파일을 별도 단계에서 적용, pagination. 시각은
  UTC로 쓰고 UTC로 읽는다.
- 로그: `transaction_id` 형식, 필드 순서와 caller 형식, 로그를 남기는 owner. 순서를 맞추는 writer는
  코드 없이 결과와 확인 방법만 둔다.
- 테스트: 핵심 규칙, 명령 4줄, 15줄 table test 예. PostgreSQL 테스트는 코드 없이 규칙과 확인 방법만
  둔다.
- 코딩: 이름, 함수 인자 수 한도, entity pointer와 이름 붙인 pointer slice 컬렉션, nil 규칙, 함수
  사이 빈 줄, SQL 절마다 한 줄, `lll` 120과 golangci-lint 설정.
- 업무 판단 owner 표와 예제, adoption의 7개 절(문장만 줄임).
- 트랜잭션은 [0003](0003-transactions.md), 오류 타입은 [0004](0004-error-cause-safety.md)에 따로
  적었다.

## 결정: 뺀 것

- 운영·보안 세부: 통제 목록, health 세부, 서버 timeout·입력 한도·종료 순서, 배포, 백업, 외부 연동,
  증거 표, 인증·인가 구현 코드. 설정은 코드 없이 규칙 두 줄만 남긴다.
- 신뢰성 장 대부분. ctx 규칙 한 줄과 책임 표의 outbox 행만 남긴다.
- 잠금: 잠금을 잡는 adapter 규칙과 예제, claim·lease, workflow가 가진 잠금, 선행 단계·잠금
  순서·fence.
- data: tenant, cache·replica, isolation 표, 자원 관리, checklist, 절마다 있던 Verify 줄, query
  helper 코드, migration 배포 6단계, stock·reservation 예제 코드(약 265줄, user 예제와 같은 패턴).
- domain: 예약·컬렉션 예제, ID·돈·정규화 규칙.
- layers: 'Review target' 문단, 읽기 안내, pagination helper 코드, named ID 타입, vertical slice,
  fallback 의존성 문장. decode helper는 43줄에서 약 10줄로 줄인다.
- architecture: 기능 추가 단계, 성장, PoC 함정, 리뷰 절, mock 문단.
- testing: 적용 라벨 목록, contract suite, 운영·부정·롤백 표, migration 체크포인트, walkthrough,
  import 검사·drift 절차, 증거 보고 표.
- 그 밖: 두 번째 오류 체계와 층별 sentinel, `InTransaction[T]`와 runner 검사 일부, port 패키지 별칭
  설명(코드만 `inport`/`outport`로 맞춤), reference의 `index.md`.
- 로그(승인 뒤 2026-12-09, 사용자 원문 "이거 없애버려. 랜드 관련된 거. 패닉만 해."): 난수 실패 때
  503으로 답하던 갈래와 그 문장. `NewTransactionID`는 ID만 돌려주고, 난수 읽기가 실패하면 panic한다.
  Go 1.24부터는 그 실패에서 프로그램이 멈춰서, 503 갈래는 실행될 일이 없었다. 대가: 예제가
  약속하는 Go 1.23에서는 이 panic이 Recoverer 바깥에서 나서, `net/http`가 연결만 끊고 기록과
  응답은 남지 않는다.

## 결정: 운영 사례에서 더한 것과 더하지 않은 것

[0001](0001-reference-structure.md)의 운영 사례를 항목마다 사용자와 확인했다.

- 더함: domain에 JSON 태그를 달지 않고 응답은 별도 DTO로 만든다. core가 공용 패키지를 거쳐 driver에
  닿는 반례와, repository가 업무 판단을 하는 반례를 둔다. 평소 시작할 때 스키마를 바꾸지 않고
  migration은 별도 단계로 돌린다. 테스트는 대상 함수마다 `TestXxx` 하나와 `t.Run` 하위 테스트로
  쓰고, `t.Parallel()`은 공유 상태가 없는 테스트 맨 위에서만 부른다. 이름을 바꾸면 핸드북도 같은
  변경에서 고친다. 핸드북에 집합체 지도를 둔다.
- 더하지 않음: 입력·작업 한도, 종료 순서, fallback 의존성 금지, listen 전 로그, 그 앱에만 있는 버그.
  사용자 판단은 setup에 들어갈 만큼 필수가 아니고, 넣으면 너무 커진다는 것이었다.

## 근거

- 남기는 기준은 세 가지다: 구조나 계약을 정하는 규칙, eval이 확인하는 규칙, 사용자가 확인한 규칙.
- 패턴마다 완전한 대표 예시는 하나만 둔다. 같은 패턴을 다른 도메인으로 되풀이한 코드는 뺀다.
- 결과로 확인할 수 있으면 코드를 두지 않는다. 로그 writer는 key 순서 비교로, PostgreSQL 경쟁
  테스트는 '승자 하나' 같은 결과로 시험할 수 있다. 사용자(원문): "그냥 그 결과가 나오는 걸 받고
  이렇게 나오게 해라는 식으로 하면 그냥 되는 거 아니야? 그럼 알아서 짜는 거 아니야?" runner는 합류와
  rollback-only를 결과만으로 확인하기 어려워 코드를 남긴다.
- 운영 사례에서 이미 있던 규칙이 지켜지지 않았다면 문장을 더하지 않는다. 라벨이 필요한 규칙은
  라벨을 바로 앞에 붙이고, 짧은 반례를 둔다.
- 시각(사용자, 2026-12-05, 원문): "그리고 디비는 항상 UTC 기준으로 입출력하고 싶음 디비도 그렇고",
  "시간 정밀도까지 신경스는건 너무 오바인거 같은데, 그냥 time.Now()로 하고, 다른데들과는 그냥
  일관성만 있게해줘".

## 결과

- 뺀 규칙은 생성되는 핸드북에서도 빠진다. 서버 timeout, 입력 한도, 돈을 `float64`로 쓰지 않는 규칙,
  잠금 순서 같은 보호는 기본 핸드북에 없다. 필요한 프로젝트가 스스로 정한다.
- 대가: Linux의 `time.Now()`는 나노초까지 있어서, 마이크로초까지 저장하는 PostgreSQL에서 다시 읽은
  시각은 처음 값과 `Equal`하지 않을 수 있다.
- 바뀐 결정에 맞춰 eval 기준 몇 개를 고쳤다. 목록은 [0006](0006-verification.md)이 가리키는 eval
  절에 있다.
