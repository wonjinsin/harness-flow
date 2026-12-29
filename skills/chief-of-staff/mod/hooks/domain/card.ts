import type { Pull, Worker } from '../../types'
import { nameOf } from './need'
import { FG, GREEN, GROUPS, kindOf, PURPLE, RED, SOFT, turnOf, YELLOW } from './states'
import type { Turn } from './states'
import { isOpen, saysOf, titleOf } from './worker'

/** A few words about a pull request. The color repeats what they say. */
export type Mark = { text: string; color: string }
export type Step = { name: string; mark: '✓' | '●' | '○' | '–' }

export type Card = {
  turn: Turn
  isTodo: boolean
  since: string
  title: string
  meta: string
  says: string
  uncommitted: string
  steps: Step[]
  pulls: { name: string; url: string; marks: Mark[] }[]
}

const STEPS = ['설계', '구현', 'PR', '승인', 'merge']
const APPROVAL = STEPS.indexOf('승인')

const mark = (text: string, color: string): Mark => ({ text, color })

const OVER: Record<string, Mark> = {
  MERGED: mark('merge됨', PURPLE),
  CLOSED: mark('닫힘', SOFT),
  UNKNOWN: mark('아직 못 읽음', SOFT),
}

const CHECKS: Record<string, Mark> = {
  ok: mark('CI 통과', GREEN),
  running: mark('CI 도는 중', YELLOW),
  failed: mark('CI 실패', RED),
  none: mark('CI 없음', SOFT),
  unknown: mark('CI 못 읽음', SOFT),
}

/** How long ago it was, in the largest unit. `since` is in seconds and `now` in milliseconds. */
export function sinceOf(since: number, now: number): string {
  const minutes = Math.floor((now / 1000 - since) / 60)
  if (minutes < 1) return '방금부터'
  if (minutes < 60) return `${minutes}분째`
  const hours = Math.floor(minutes / 60)

  return hours < 24 ? `${hours}시간째` : `${Math.floor(hours / 24)}일째`
}

export function marksOf(pull: Pull): Mark[] {
  if (pull.state !== 'OPEN') return [OVER[pull.state] ?? mark(pull.state, SOFT)]
  const comments = Object.entries(pull.comments).map(([name, count]) => mark(`${name} 코멘트 ${count}`, YELLOW))

  return [
    mark(pull.draft ? 'draft' : '열림', FG),
    CHECKS[pull.ci] ?? mark(`CI ${pull.ci}`, SOFT),
    approvalOf(pull),
    conflictOf(pull),
    ...(comments.length > 0 ? comments : [mark('코멘트 없음', SOFT)]),
  ]
}

function approvalOf({ approved, enough, needsApproval }: Pull): Mark {
  const names = approved.join(', ')
  if (names) return enough ? mark(`${names} 승인 ✓`, GREEN) : mark(`${names} 승인, 더 필요`, SOFT)

  return mark(needsApproval ? '승인 0, 더 필요' : '승인 필요 없음', SOFT)
}

function conflictOf({ conflict }: Pull): Mark {
  if (conflict === null) return mark('conflict 확인 중', SOFT)

  return conflict ? mark('conflict 있음', RED) : mark('conflict 없음', GREEN)
}

/** The way of a work session to its merge. Approval is passed over where no pull request needs it. */
export function stepsOf({ step, prs }: Worker): Step[] {
  if (step === 0) return []
  const isApprovalSkipped = step > APPROVAL && !prs.some(pull => pull.needsApproval)
  const current = isApprovalSkipped ? APPROVAL + 1 : step - 1

  return STEPS.map((name, i) => {
    if (i === APPROVAL && isApprovalSkipped) return { name, mark: '–' }
    if (i < current || step === STEPS.length) return { name, mark: '✓' }

    return { name, mark: i === current ? '●' : '○' }
  })
}

/** Which session asked for this one, by the number it has now. One that is closed or off the board has none. */
function openedBy({ opener }: Worker, all: Worker[]): string {
  if (opener === '') return ''
  const by = all.find(one => one.pane === opener && isOpen(one))

  return by ? `${by.number}번에서 열림` : '다른 세션에서 열림'
}

export function cardOf(worker: Worker, now: number, all: Worker[]): Card {
  const turn = turnOf(worker)

  return {
    turn,
    isTodo: turn.group === 'mine',
    since: sinceOf(worker.since, now),
    title: titleOf(worker),
    meta: [
      kindOf(worker.kind).label,
      worker.repo,
      [worker.emoji, worker.pane].filter(Boolean).join(' '),
      openedBy(worker, all),
    ]
      .filter(Boolean)
      .join(' · '),
    says: saysOf(worker),
    uncommitted: worker.uncommitted > 0 && worker.why !== 'uncommitted' ? `커밋 안 한 파일 ${worker.uncommitted}개` : '',
    steps: stepsOf(worker),
    pulls: worker.prs.map(pull => ({ name: nameOf(pull.url), url: pull.url, marks: marksOf(pull) })),
  }
}

/** The open sessions by whose turn it is, the most urgent first. */
export function sectionsOf(open: Worker[]) {
  return GROUPS.map(group => ({
    ...group,
    members: open
      .filter(worker => turnOf(worker).group === group.key)
      .sort((a, b) => turnOf(a).rank - turnOf(b).rank || (a.number ?? 99) - (b.number ?? 99)),
  }))
}
