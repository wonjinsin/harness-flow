import type { Worker } from '../../types'
import { nameOf } from './need'
import { kindOf, NOTIFY, turnOf, WHY } from './states'

const MINUTE = 60_000

export const isOpen = (worker: Worker) => worker.state !== 'closed'

export const titleOf = ({ title, repo }: Worker) => title.replace(/^(\[[^\]]*\]\s*)+/, '') || repo

/** How a line names a session: as the board shows it, or by its title once it is closed. */
export const tagOf = (worker: Worker) =>
  `[${isOpen(worker) ? [worker.number, worker.emoji, worker.pane].filter(Boolean).join(' ') : titleOf(worker)}]`

/** What a session says, or what its state means for the user. */
export function saysOf({ state, why, note, uncommitted }: Worker): string {
  if (state === 'ready') return 'merge하셔도 돼요'
  if (why === 'uncommitted') return `커밋 안 한 파일 ${uncommitted}개`

  return WHY[why] ?? note
}

function noticeOf(worker: Worker): string {
  const { kind, repo, state, prs } = worker
  const isReady = state === 'ready'
  const names = prs.length > 0 ? prs.map(pull => nameOf(pull.url)).join(', ') : repo

  return [
    turnOf(worker).label,
    kindOf(kind).label,
    names,
    titleOf(worker),
    ...(isReady ? prs.filter(pull => pull.ready).map(pull => pull.url) : [saysOf(worker)]),
  ]
    .filter(Boolean)
    .join(' · ')
}

/** How a session looked when it last changed, and whether closing it was offered since. */
type Look = { status: string; since: number; isOffered: boolean }
export type Looks = Map<string, Look>

/**
 * The lines for the user: which sessions came to need them, and which can be closed. Without the looks before, what
 * is there already is no news.
 */
export function reportOf(workers: Worker[], before: Looks | undefined, now: number): { lines: string[]; looks: Looks } {
  const lines: string[] = []
  const looks: Looks = new Map()
  for (const worker of workers.filter(isOpen)) {
    const status = `${worker.state} ${worker.why} ${worker.note}`
    const last = before?.get(worker.pane)
    const isNew = last?.status !== status && !(last && isGuess(worker))
    const look = last === undefined || isNew ? { status, since: now, isOffered: false } : { ...last }
    if (before !== undefined && isNew && NOTIFY.has(worker.state)) lines.push(`${tagOf(worker)} ${noticeOf(worker)}`)
    const quiet = quietFor(worker)
    if (!look.isOffered && now - look.since >= quiet * MINUTE) {
      look.isOffered = true
      lines.push(`${tagOf(worker)} ${quiet}분째 조용해요. 닫을까요? ("${worker.number}번 닫아")`)
    }
    looks.set(worker.pane, look)
  }

  return { lines, looks }
}

/** Whether it waits for others only as GitHub does not tell all about an open PR now. The look before still counts. */
const isGuess = ({ state, prs }: Worker) =>
  state === 'review' && prs.some(pull => pull.state === 'OPEN' && (pull.conflict === null || pull.ci === 'unknown'))

/** The minutes after which closing is offered. */
function quietFor(worker: Worker): number {
  if (kindOf(worker.kind).isGuest) return Infinity
  if (worker.state === 'done') return 5

  return turnOf(worker).group === 'mine' && !kindOf(worker.kind).isKept(worker.prs) ? 60 : Infinity
}
