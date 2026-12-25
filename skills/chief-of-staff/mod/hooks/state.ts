import type { Board, Failures, Run } from '../types'

/** The values the board is drawn from. register.tsx makes it: the engine reads the names of the values there. */
export type State = {
  readBoard: () => Promise<Board>
  changeBoard: (change: (before: Board) => Board) => Promise<unknown>
  changeRun: (change: (before: Run) => Run) => Promise<unknown>
  /** Keeps when GitHub was last asked with success. */
  setGithubAt: (at: number) => Promise<unknown>
  readFailures: () => Promise<Failures>
  changeFailures: (change: (before: Failures) => Failures) => Promise<unknown>
}

export const NO_BOARD: Board = { workers: [], lookedAt: 0 }
export const NO_RUN: Run = { startedAt: 0, isRetired: false }
