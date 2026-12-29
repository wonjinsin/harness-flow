import { describe, expect, test } from 'claude-code/testing'

import type { Pull, Worker } from '../../types'
import { LIST } from '../contract.fixture'
import { cardOf, marksOf, sectionsOf, sinceOf, stepsOf } from './card'
import { labelOf, messageOf } from './need'
import { turnOf } from './states'
import { reportOf } from './worker'

const MINUTE = 60_000
const URL = 'https://github.com/me/api/pull/1'

const pullOf = (changes: Partial<Pull> = {}): Pull => ({ ...(LIST[0]!.prs[0] as Pull), ...changes })

const workerOf = (changes: Partial<Worker> = {}): Worker => ({
  ...(LIST[1] as Worker),
  number: 1,
  emoji: '🚀',
  state: 'working',
  opener: '',
  ...changes,
})

const words = (marks: { text: string }[]) => marks.map(mark => mark.text)

describe('card', () => {
  test('how long a session has been in its state is told in the largest unit', () => {
    const at = (minutes: number) => sinceOf(0, minutes * MINUTE)
    expect([at(0.9), at(1), at(59), at(60), at(60 * 23), at(60 * 24)]).toEqual([
      '방금부터',
      '1분째',
      '59분째',
      '1시간째',
      '23시간째',
      '1일째',
    ])
  })

  test('a PR is told by its state, checks, approvals, conflict and comments', () => {
    expect(words(marksOf(pullOf()))).toEqual(['열림', 'CI 실패', 'alice 승인 ✓', 'conflict 없음', 'alice 코멘트 1'])
    const quiet = pullOf({ draft: true, ci: 'none', approved: [], needsApproval: false, conflict: null, comments: {} })
    expect(words(marksOf(quiet))).toEqual(['draft', 'CI 없음', '승인 필요 없음', 'conflict 확인 중', '코멘트 없음'])
    expect(words(marksOf({ ...quiet, ci: 'unknown' }))[1]).toBe('CI 못 읽음')
    expect(words(marksOf(pullOf({ approved: [], enough: false })))[2]).toBe('승인 0, 더 필요')
    expect(words(marksOf(pullOf({ enough: false })))[2]).toBe('alice 승인, 더 필요')
    expect(['MERGED', 'CLOSED', 'UNKNOWN'].map(state => words(marksOf(pullOf({ state }))))).toEqual([
      ['merge됨'],
      ['닫힘'],
      ['아직 못 읽음'],
    ])
  })

  test('a conflict is red and a passing check green', () => {
    const marks = marksOf(pullOf({ ci: 'ok', conflict: true }))
    expect(marks[1]).toEqual({ text: 'CI 통과', color: '#50fa7b' })
    expect(marks[3]).toEqual({ text: 'conflict 있음', color: '#ff5555' })
  })

  test('a ticket shows how far it is and the others show nothing', () => {
    const marks = (step: number, prs: Pull[] = [pullOf()]) =>
      stepsOf(workerOf({ step, prs }))
        .map(one => one.mark)
        .join('')
    expect([marks(0, []), marks(1, []), marks(2, []), marks(3), marks(4), marks(5)]).toEqual([
      '',
      '●○○○○',
      '✓●○○○',
      '✓✓●○○',
      '✓✓✓●○',
      '✓✓✓✓✓',
    ])
  })

  test('approval is passed over where no PR needs it', () => {
    const prs = [pullOf({ needsApproval: false })]
    const marks = (step: number) =>
      stepsOf(workerOf({ step, prs }))
        .map(one => one.mark)
        .join('')
    expect([marks(3), marks(4), marks(5)]).toEqual(['✓✓●○○', '✓✓✓–●', '✓✓✓–✓'])
  })

  test('a card tells what the session is, where it lives and what its user has to do', () => {
    const card = cardOf(workerOf({ state: 'waiting', note: 'A로 할까요?', title: '[WIP] [api] 로그인' }), 1797500060_000)
    expect(card.title).toBe('로그인')
    expect(card.meta).toBe('요청 · web · 🚀 w1:p3')
    expect([card.turn.label, card.says, card.since, card.isTodo]).toEqual(['결정해 주세요', 'A로 할까요?', '1분째', true])
  })

  test('a card names the session that opened it by the number it has now', () => {
    const opener = workerOf({ number: 3, pane: 'w1:p2' })
    const metaOf = (workers: Worker[]) => cardOf(workerOf({ opener: 'w1:p2' }), 0, workers).meta
    expect(metaOf([opener])).toBe('요청 · web · 🚀 w1:p3 · 3번에서 열림')
    expect(metaOf([{ ...opener, number: null, state: 'closed' }])).toBe('요청 · web · 🚀 w1:p3 · 닫힌 세션에서 열림')
    expect(metaOf([])).toBe('요청 · web · 🚀 w1:p3 · 닫힌 세션에서 열림')
    expect(cardOf(opener, 0, [opener]).meta).toBe('요청 · web · 🚀 w1:p2')
  })

  test('files left behind and a merge that can be done are told in the report line', () => {
    const left = cardOf(workerOf({ state: 'waiting', why: 'uncommitted', uncommitted: 2 }), 0)
    expect([left.says, left.uncommitted]).toEqual(['커밋 안 한 파일 2개', ''])
    expect(cardOf(workerOf({ state: 'ready' }), 0).says).toBe('merge하셔도 돼요')
  })

  test('a card shows the files a ticket has not committed even when it waits for something else', () => {
    const card = cardOf(workerOf({ state: 'waiting', why: 'ci', uncommitted: 3 }), 0)
    expect([card.says, card.uncommitted]).toEqual(['CI 확인해주세요', '커밋 안 한 파일 3개'])
  })
})

describe('turns', () => {
  test('a session is named by what its user has to do and grouped by whose turn it is', () => {
    const named = (state: string, why = '', kind = 'ask') => {
      const turn = turnOf({ state, why, kind })

      return `${turn.group}: ${turn.label}`
    }
    expect(named('waiting')).toBe('mine: 결정해 주세요')
    expect(named('waiting', '', 'review')).toBe('mine: 리뷰 판단해 주세요')
    expect(named('waiting', 'ci', 'review')).toBe('mine: CI 실패')
    expect(named('exited')).toBe('mine: Claude가 꺼졌어요')
    expect(named('working')).toBe('claude: 작업 중')
    expect(['review', 'author', 'reply', 'merge'].map(state => named(state))).toEqual([
      'other: 리뷰어 기다림',
      'other: 작성자 기다림',
      'other: 답 기다림',
      'other: merge 기다림',
    ])
    expect(named('done')).toBe('over: 닫아도 돼요')
    expect(named('sleeping')).toBe('mine: sleeping')
  })

  test('an added session is told apart where cos can do less for it', () => {
    const named = (state: string) => turnOf({ state, why: '', kind: 'added' })
    expect(named('waiting').label).toBe('결정해 주세요')
    expect(named('exited').hint).toBe('그 pane에서 claude --resume으로 이어 가요')
    expect([named('done').group, named('done').label]).toEqual(['over', '끝났어요'])
  })

  test('in my turn a tool question comes first, then a merge, then the rest, then a stopped session', () => {
    const states = ['idle', 'waiting', 'ready', 'blocked', 'working', 'waiting']
    const sections = sectionsOf(states.map((state, i) => workerOf({ state, number: i + 1, pane: `p${i + 1}` })))
    expect(sections.map(section => section.label)).toEqual(['내 차례', 'Claude 차례', '남 차례', '끝'])
    expect(sections[0]!.members.map(worker => worker.number)).toEqual([4, 3, 2, 6, 1])
  })
})

describe('needs', () => {
  test('several comments are named once', () => {
    const needs = ['comments', 'comments', 'ci'].map(kind => ({ kind }))
    expect(messageOf({ url: URL, needs })).toBe(`Pull request ${URL} has new comments and failed checks.`)
    expect(labelOf({ url: URL, needs })).toBe('새 코멘트, CI 실패')
  })

  test('an approval that can be merged is told with a fixed sentence', () => {
    expect(messageOf({ url: URL, needs: [{ kind: 'ready' }] })).toBe(`Pull request ${URL} can be merged.`)
  })
})

describe('added sessions', () => {
  test('an added session is told how to report in fixed words', () => {
    const news = { url: '', needs: [{ kind: 'report' }] }
    expect(messageOf(news)).toMatch('cos status waiting "<')
    expect(messageOf(news)).not.toMatch('Pull request')
    expect(labelOf(news)).toBe('보고 방법')
  })

  test('closing is never offered for a session that cos did not open', () => {
    for (const state of ['done', 'waiting', 'idle']) {
      const added = workerOf({ kind: 'added', state })
      const { looks } = reportOf([added], undefined, 0)
      expect(reportOf([added], looks, 6000 * MINUTE).lines).toEqual([])
    }
  })
})

describe('report', () => {
  const after = (before: Worker[], then: Worker[], minutes = 0) => {
    const first = reportOf(before, undefined, 0)
    expect(first.lines).toEqual([])

    return reportOf(then, first.looks, minutes * MINUTE)
  }

  test('a session that starts waiting is reported once with its number and emoji', () => {
    const waiting = workerOf({ state: 'waiting', note: 'A로 할까요?' })
    const { lines, looks } = after([workerOf()], [waiting])
    expect(lines).toEqual(['[1 🚀 w1:p3] 결정해 주세요 · 요청 · web · 환율 문의 · A로 할까요?'])
    expect(reportOf([waiting], looks, 0).lines).toEqual([])
  })

  test('a session already waiting when main starts is not reported', () => {
    const waiting = workerOf({ state: 'waiting' })
    expect(after([waiting], [waiting]).lines).toEqual([])
  })

  test('a session that goes back to work and waits again is reported again', () => {
    const waiting = workerOf({ state: 'waiting' })
    const { looks } = after([waiting], [workerOf()])
    expect(reportOf([waiting], looks, 0).lines.length).toBe(1)
  })

  test('a PR that can be merged is reported once with its link', () => {
    const work = workerOf({ kind: 'work', state: 'review', prs: [pullOf()] })
    const { lines } = after([work], [{ ...work, state: 'ready', prs: [pullOf({ ready: true })] }])
    expect(lines).toEqual([`[1 🚀 w1:p3] merge 해도 돼요 · 작업 · api #1 · 환율 문의 · ${URL}`])
  })

  test('a PR that GitHub did not tell all about for a while is not reported again', () => {
    const ready = workerOf({ kind: 'work', state: 'ready', prs: [pullOf({ ready: true, ci: 'ok' })] })
    const failed = workerOf({ kind: 'work', state: 'waiting', why: 'ci', prs: [pullOf()] })
    for (const [known, hidden] of [[ready, { ci: 'ok', conflict: null }], [failed, { ci: 'unknown' }]] as const) {
      const { looks } = after([known], [{ ...known, state: 'review', why: '', prs: [pullOf(hidden)] }])
      expect(reportOf([known], looks, 0).lines).toEqual([])
    }
    const merged = pullOf({ state: 'MERGED', conflict: null })
    const { looks } = after([ready], [{ ...ready, state: 'review', prs: [pullOf(), merged] }])
    expect(reportOf([ready], looks, 0).lines.length).toBe(1)
  })

  test('a ticket is reported with its repo before it has a PR, and with the reason when it is done', () => {
    const work = workerOf({ kind: 'work' })
    expect(after([work], [{ ...work, state: 'waiting' }]).lines[0]).toMatch('작업 · web · 환율 문의')
    const done = { ...work, state: 'done', why: 'merged', prs: [pullOf({ state: 'MERGED' })] }
    expect(after([work], [done]).lines[0]).toBe('[1 🚀 w1:p3] 닫아도 돼요 · 작업 · api #1 · 환율 문의 · merge 완료')
  })

  test('closing is offered once for a session done for five minutes', () => {
    const done = workerOf({ state: 'done' })
    expect(after([done], [done], 4.9).lines).toEqual([])
    const { lines, looks } = after([done], [done], 5)
    expect(lines).toEqual(['[1 🚀 w1:p3] 5분째 조용해요. 닫을까요? ("1번 닫아")'])
    expect(reportOf([done], looks, 20 * MINUTE).lines).toEqual([])
  })

  test('closing is offered for a session waiting quietly for an hour', () => {
    const waiting = workerOf({ state: 'waiting' })
    expect(after([waiting], [waiting], 59).lines).toEqual([])
    expect(after([waiting], [waiting], 60).lines[0]).toMatch('60분째 조용해요')
  })

  test('closing is not offered for a session that others or a ticket keep waiting', () => {
    for (const worker of [workerOf({ state: 'author' }), workerOf({ state: 'waiting', kind: 'work' })]) {
      expect(after([worker], [worker], 6000).lines).toEqual([])
    }
  })

  test('closing an asked session is only offered once its PR is no longer open', () => {
    const asked = workerOf({ state: 'waiting', prs: [pullOf()] })
    expect(after([asked], [asked], 600).lines).toEqual([])
    const over = { ...asked, prs: [pullOf({ state: 'MERGED' })] }
    expect(after([over], [over], 600).lines.length).toBe(1)
  })

  test('closing is never offered while a session works', () => {
    expect(after([workerOf()], [workerOf()], 6000).lines).toEqual([])
  })

  test('a closed session is not offered for closing', () => {
    const closed = LIST[1] as Worker
    expect(after([closed], [closed], 6000).lines).toEqual([])
  })
})
