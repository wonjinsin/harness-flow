import type { EngineInterface } from 'claude-code'

import { cleanWorktrees } from '../adapter/cos'
import type { Looks } from '../domain/worker'
import type { State } from '../state'
import { refreshBoard } from './board'
import { deliverNews } from './news'

const BOARD_EVERY = 5_000
const CHECK_EVERY = 60_000
const CLEAN_EVERY = 3_600_000
const OWNER = 'owner'

/** What one run of the main session keeps to itself. */
export type Memory = {
  owner: string
  timers: { cancel: () => void }[]
  busy: Set<string>
  looks: Looks | undefined
}

type Job = { name: string; work: () => Promise<void> }

/** Takes over from any other main session, and starts the jobs. */
export async function startJobs($: EngineInterface, state: State): Promise<void> {
  const memory: Memory = { owner: crypto.randomUUID(), timers: [], busy: new Set(), looks: undefined }
  await $.store.set(OWNER, memory.owner)
  const startedAt = await $.clock.now()
  await state.changeRun(() => ({ startedAt, isRetired: false }))
  await state.changeFailures(() => ({}))
  const lookAround = () => runJob($, state, memory, { name: 'list', work: () => refreshBoard($, state, memory) })
  const askGitHub = () => runJob($, state, memory, { name: 'check', work: () => deliverNews($, state) })
  const cleanUp = () => runJob($, state, memory, { name: 'clean', work: () => cleanWorktrees($) })
  memory.timers.push(
    $.clock.every(BOARD_EVERY, () => void lookAround()),
    $.clock.every(CHECK_EVERY, () => void askGitHub()),
    $.clock.every(CLEAN_EVERY, () => void cleanUp()),
  )
  // News names a session as the board shows it, so the board comes first.
  void lookAround().then(askGitHub)
  void cleanUp()
}

/** Runs a job unless it still runs, and only as long as this is the newest main session. */
async function runJob($: EngineInterface, state: State, memory: Memory, { name, work }: Job): Promise<void> {
  if (memory.busy.has(name)) return
  memory.busy.add(name)
  try {
    if ((await $.store.get(OWNER)) !== memory.owner) return await retire(state, memory)
    await work()
    await keepFailure(state, name, '')
  } catch (error) {
    const why = (error as Error).message
    $.ui.log(`cos ${name}: ${why}`, { to: 'debug' })
    await keepFailure(state, name, why)
  } finally {
    memory.busy.delete(name)
  }
}

/** The board is drawn again only when a job fails in another way than before. */
async function keepFailure(state: State, name: string, why: string): Promise<void> {
  const before = await state.readFailures()
  if ((before[name] ?? '') !== why) await state.changeFailures(all => ({ ...all, [name]: why }))
}

async function retire(state: State, memory: Memory): Promise<void> {
  for (const timer of memory.timers) timer.cancel()
  await state.changeRun(before => ({ ...before, isRetired: true }))
}
