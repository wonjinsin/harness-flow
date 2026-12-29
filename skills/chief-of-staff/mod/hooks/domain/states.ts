import type { Pull } from '../../types'

export const FG = '#f8f8f2'
export const SOFT = '#a4accf'
export const RED = '#ff5555'
export const ORANGE = '#ffb86c'
export const YELLOW = '#f1fa8c'
export const GREEN = '#50fa7b'
export const PURPLE = '#bd93f9'
export const CYAN = '#8be9fd'
export const PINK = '#ff79c6'

type Group = 'mine' | 'claude' | 'other' | 'over'

/** Whose turn a session is, in the words of the board. A lower rank is more urgent. */
export type Turn = { group: Group; label: string; hint: string; color: string; rank: number }

export const GROUPS: { key: Group; label: string; color: string }[] = [
  { key: 'mine', label: '내 차례', color: ORANGE },
  { key: 'claude', label: 'Claude 차례', color: CYAN },
  { key: 'other', label: '남 차례', color: PURPLE },
  { key: 'over', label: '끝', color: GREEN },
]

const turn = (group: Group, label: string, hint: string, color: string, rank = 0): Turn => ({
  group,
  label,
  hint,
  color,
  rank,
})

const REVIEW = turn('mine', '리뷰 판단해 주세요', '승인할지, 코멘트를 남길지 정해요', ORANGE, 2)

const BY_STATE: Record<string, Turn> = {
  blocked: turn('mine', '허락해 주세요', '도구 실행을 묻고 있어요', RED, 0),
  ready: turn('mine', 'merge 해도 돼요', 'CI가 통과했고 걸리는 것이 없어요', PINK, 1),
  waiting: turn('mine', '결정해 주세요', '세션이 물어봤어요', ORANGE, 2),
  idle: turn('mine', '멈췄어요', '말없이 멈췄어요', ORANGE, 3),
  exited: turn('mine', 'Claude가 꺼졌어요', '닫고 다시 열면 이어서 해요', ORANGE, 3),
  working: turn('claude', '작업 중', '기다리면 돼요', CYAN),
  review: turn('other', '리뷰어 기다림', '내 PR이 리뷰를 기다려요', PURPLE),
  author: turn('other', '작성자 기다림', '내 리뷰에 작성자가 답할 차례예요', PURPLE),
  reply: turn('other', '답 기다림', '다른 사람이 답할 차례예요', PURPLE),
  merge: turn('other', 'merge 기다림', '승인한 PR이 merge되기를 기다려요', PURPLE),
  done: turn('over', '닫아도 돼요', '남은 일이 없어요', GREEN),
}

const BY_WHY: Record<string, Turn> = {
  comments: turn('mine', '코멘트 봐 주세요', '내 PR에 새 코멘트가 있어요', ORANGE, 2),
  ci: turn('mine', 'CI 실패', '내 PR의 CI가 깨졌어요', RED, 2),
  conflict: turn('mine', 'conflict 풀어 주세요', '내 PR에 conflict가 있어요', RED, 2),
  uncommitted: turn('mine', '커밋 안 한 파일', 'PR은 끝났는데 worktree에 파일이 남았어요', ORANGE, 2),
}

/**
 * A waiting session is named by why it waits, then by its kind. A state that cos knows and this table does not yet is
 * shown by its code, in my turn so that it is not missed.
 */
export function turnOf({ state, why, kind }: { state: string; why: string; kind: string }): Turn {
  if (state === 'waiting' && BY_WHY[why]) return BY_WHY[why]

  return kindOf(kind).turns[state] ?? BY_STATE[state] ?? turn('mine', state, '', SOFT)
}

export const NOTIFY = new Set(['ready', 'waiting', 'blocked', 'done'])

export const WHY: Record<string, string> = {
  comments: '코멘트 확인해주세요',
  conflict: 'conflict 확인해주세요',
  ci: 'CI 확인해주세요',
  merged: 'merge 완료',
  closed: 'PR 닫힘',
}

type Kind = {
  label: string
  /** The states that the kind names in its own way. */
  turns: Record<string, Turn>
  /** Whether it stays open while it waits, however long that takes: work of mine is not over before its merge. */
  isKept: (prs: Pull[]) => boolean
  /** Whether the user opened it without cos, which then never closes it. */
  isGuest?: true
}

const ADDED: Record<string, Turn> = {
  exited: turn('mine', 'Claude가 꺼졌어요', '그 pane에서 claude --resume으로 이어 가요', ORANGE, 3),
  done: turn('over', '끝났어요', '남은 일이 없어요', GREEN),
}

const KINDS: Record<string, Kind> = {
  review: { label: '리뷰', turns: { waiting: REVIEW }, isKept: () => false },
  ask: { label: '요청', turns: {}, isKept: prs => prs.some(pull => pull.state === 'OPEN') },
  work: { label: '작업', turns: {}, isKept: () => true },
  added: { label: '직접 연 세션', turns: ADDED, isKept: () => true, isGuest: true },
}

/** What differs between the kinds. One that this table does not know yet is shown by its code. */
export const kindOf = (kind: string): Kind => KINDS[kind] ?? { label: kind, turns: {}, isKept: () => false }
