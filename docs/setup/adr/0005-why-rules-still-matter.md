# 0005. 모델이 좋아져도 규칙은 두되, 짧게 두고 기계로 확인한다

- 상태: 승인(2026-12-09). eval 결과는 [0006](0006-verification.md)이 가리키는 eval 절에 있다.
- 날짜: 2026-11-29
- 관련: [0001](0001-reference-structure.md), [0002](0002-rules-kept-and-cut.md),
  [0006](0006-verification.md)

## 맥락

사용자 질문(2026-11-28, 원문): "요새 성능이 좋아져서 하네스나 이런 룰들을 빡빡하게 할 필요 없다, 막
이런 말들이 있어서 그런단 말이야. 근데 사실 내가 코드 퀄리티로는 안 그러거든."

결정하기 전에 연구, 실무 글, 도구 문서를 찾아 읽었다. 아래에는 직접 연 자료만 적었다.

## 조사 결과

규칙 파일이 정답률을 못 올린다는 쪽. 셋 다 테스트 통과나 완료만 쟀다.

- ETH(arXiv 2602.11988): 성공 기준은 테스트 전부 통과다. context 파일은 비용을 20% 넘게 늘렸고,
  LLM이 만든 파일은 8개 설정 중 5개에서 결과를 낮췄다. 저장소 개요는 도움이 안 됐다. 지시 자체는
  따랐다(uv를 적으면 인스턴스당 1.6회 사용, 안 적으면 0.01회 미만).
  https://arxiv.org/abs/2602.11988
- Khatri(arXiv 2607.27250): 정답률 차이는 10~15%p 이하였고, 실패는 구현 실력 문제였다.
  https://arxiv.org/abs/2607.27250
- Lulla(arXiv 2601.20404): AGENTS.md가 있으면 실행 시간 중앙값 −28.64%, 출력 토큰 −16.58%였고
  완료율은 비슷했다. https://arxiv.org/abs/2601.20404

품질 문제는 새 모델에서도 남는다는 쪽.

- CMU(arXiv 2511.04427): Cursor 도입 뒤 속도 향상은 잠깐이었고, 정적 분석 경고와 복잡도는 계속
  늘었다. https://arxiv.org/abs/2511.04427
- arXiv 2601.13597: 에이전트 도입 뒤 경고가 약 18%, 인지 복잡도가 약 39% 늘었다.
  https://arxiv.org/abs/2601.13597
- METR(2025-08, Claude 3.7 Sonnet): 직접 리뷰한 15개 중 테스트 통과는 4개였고, 그대로 merge할 수
  있는 것은 없었다.
  https://metr.org/blog/2025-08-12-research-update-towards-reconciling-slowdown-with-time-horizons
- MSR'26(arXiv 2601.20109): merge에 성공해도 merge 뒤 품질은 따로다.
  https://arxiv.org/abs/2601.20109
- 반대 근거: Java 연구(arXiv 2606.13298)에서는 code smell 총수 차이가 +1.1%(p=0.82)로 의미가 없었다.
  https://arxiv.org/abs/2606.13298
- 판매사 보고서(Sonar, Veracode)도 같은 방향이지만 이해관계가 있어 근거로 쓰지 않았다.

긴 지시의 한계.

- IFScale(arXiv 2507.11538): 지시가 500개면 가장 좋은 모델도 68%만 따랐다. 일부 모델은 150개
  안팎까지 거의 다 따랐고, 앞쪽 지시를 더 잘 따랐다. https://arxiv.org/abs/2507.11538
- Chroma Context Rot: 입력이 길어지면 성능이 떨어지고, 방해물 하나에도 떨어진다.
  https://research.trychroma.com/context-rot

실무와 도구 문서.

- OpenAI Harness engineering: 큰 AGENTS.md는 실패했고 약 100줄 지도와 `docs/`로 바꿨다. 층 사이 의존
  방향은 custom lint와 구조 테스트로 강제하고, lint 오류 메시지에 고치는 법을 적는다.
  https://openai.com/index/harness-engineering/
- Böckeler(martinfowler.com): 앞에서 이끄는 guide와 뒤에서 잡는 sensor를 함께 둔다. 계산으로 하는
  검사와 모델 판단에 기대는 검사를 나눈다.
  https://martinfowler.com/articles/harness-engineering.html
- Arize: 새 모델이 나올 때마다 부품을 하나씩 끄고 eval로 남길지 정한다.
  https://arize.com/blog/agent-harness-distillation/
- Claude Code: CLAUDE.md 파일마다 200줄 아래를 목표로 하고, 경로별 규칙은 `.claude/rules`의
  `paths`로 나눈다. https://code.claude.com/docs/en/memory
- Agent Skills: SKILL.md는 500줄 아래, 참조는 한 단계까지, 100줄이 넘는 참조 파일에는 목차를 둔다.
  https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- Vercel: skill은 56%의 경우 호출되지 않았고, 항상 읽히는 AGENTS.md 색인이 더 나았다.
  https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals

## 결론

- '규칙이 필요 없다'는 근거는 테스트 통과율만 잰다. 코드 품질 문제가 새 모델에서도 남는다는 연구가
  더 많다. 다만 규칙이 품질을 올리는지 직접 잰 연구는 찾지 못했다.
- 실무는 규칙을 없애지 않고, 짧은 지도와 기계 검사로 옮긴다. 지시가 길어지면 따르는 비율이 떨어진다.
- 이 저장소 eval(2026-11-27): 고치기 전 reference로 만든 핸드북 2개로 짠 코드는 120칸 초과가 9·5줄,
  집합체를 넘는 SQL이 5·5개, 캡처가 3·3곳(당시 규칙 기준)이었다. 고친 reference로는 2개 모두
  0이었다. 규칙이 겨냥한 항목이 0이 됐다는 뜻이고, 품질 전반의 증명은 아니다(2개 대 2개).

## 결정

1. 규칙은 둔다. 사용자 판단과 위 자료가 같은 방향이다.
2. 짧게 둔다. 구조와 계약을 정하는 규칙만 남기고, 패턴마다 완전한 예시 하나를 둔다
   ([0001](0001-reference-structure.md), [0002](0002-rules-kept-and-cut.md)).
3. 기계로 확인할 수 있는 것은 도구에 맡긴다. 예: `lll` 120과 golangci-lint 설정.
4. 새 규칙은 eval이 실패를 보여 주거나 사용자가 요청할 때만 더한다. import 방향 검사(depguard)와
   '핸드북에 저장소 개요를 쓰지 않는다'는 실패 근거가 없어 넣지 않고, eval에서 숫자만 잰다.

## 결과

- reference와 핸드북이 짧아지는 대신, 기계 검사와 eval이 규칙을 받친다.
- 조사 근거 대부분은 다른 과제와 다른 언어의 측정이다. 이 setup에 맞는지는
  [0006](0006-verification.md)의 eval로만 판단한다.
- 같은 eval이 있으니, 모델이 바뀌면 규칙을 하나씩 빼 보며 남길지 다시 정할 수 있다.
