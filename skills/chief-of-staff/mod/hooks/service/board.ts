import type { EngineInterface } from 'claude-code'

import type { Worker } from '../../types'
import { listSessions } from '../adapter/cos'
import { reportOf } from '../domain/worker'
import type { State } from '../state'
import type { Memory } from './run'

const MINUTE = 60_000

/** Reads the sessions, redraws the board when it would look different, and tells the user what changed. */
export async function refreshBoard($: EngineInterface, state: State, memory: Memory): Promise<void> {
  let workers: Worker[]
  try {
    workers = await listSessions($)
  } catch (error) {
    await state.changeBoard(before => ({ ...before, error: (error as Error).message }))

    return
  }
  const now = await $.clock.now()
  const before = await state.readBoard()
  const isSameMinute = Math.floor(before.lookedAt / MINUTE) === Math.floor(now / MINUTE)
  if (before.error !== '' || !isSameMinute || JSON.stringify(before.workers) !== JSON.stringify(workers)) {
    await state.changeBoard(() => ({ workers, error: '', lookedAt: now }))
  }
  const { lines, looks } = reportOf(workers, memory.looks, now)
  memory.looks = looks
  for (const line of lines) $.ui.log(line)
}
