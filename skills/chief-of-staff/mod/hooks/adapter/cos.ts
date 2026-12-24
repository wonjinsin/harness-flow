import type { EngineInterface } from 'claude-code'

import type { Worker } from '../../types'

const SHORT = 10_000
/** A check waits for GitHub, and opening a session waits for its Claude. */
const LONG = 120_000

export type News = { pane: string; session: string; url: string; needs: { id: string; kind: string }[] }
export type Late = { pane: string; url: string }

type Test = (value: unknown) => boolean

const text: Test = value => typeof value === 'string'
const number: Test = value => typeof value === 'number'
const flag: Test = value => typeof value === 'boolean'
const orNull = (test: Test): Test => value => value === null || test(value)
const listOf = (test: Test): Test => value => Array.isArray(value) && value.every(test)
const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value)
const recordOf = (test: Test): Test => value => isRecord(value) && Object.values(value).every(test)
const shape = (fields: Record<string, Test>): Test => value =>
  isRecord(value) && Object.entries(fields).every(([name, test]) => test(value[name]))

const PULL = shape({
  url: text,
  state: text,
  ready: flag,
  draft: flag,
  ci: text,
  conflict: orNull(flag),
  approved: listOf(text),
  enough: flag,
  needsApproval: flag,
  comments: recordOf(number),
})

const WORKERS = listOf(
  shape({
    number: orNull(number),
    pane: text,
    emoji: text,
    state: text,
    why: text,
    since: number,
    kind: text,
    repo: text,
    title: text,
    note: text,
    session: text,
    step: number,
    uncommitted: number,
    prs: listOf(PULL),
  }),
)

const CHECK = shape({
  news: listOf(shape({ pane: text, session: text, url: text, needs: listOf(shape({ id: text, kind: text })) })),
  late: listOf(shape({ pane: text, url: text })),
})

export async function listSessions($: EngineInterface): Promise<Worker[]> {
  return parse<Worker[]>(await cos($, ['list', '--json'], SHORT), WORKERS, 'cos list')
}

export async function checkPulls($: EngineInterface): Promise<{ news: News[]; late: Late[] }> {
  return parse(await cos($, ['check'], LONG), CHECK, 'cos check')
}

export async function markTold($: EngineInterface, pane: string, ids: string[]): Promise<void> {
  await cos($, ['told', pane, ...ids], SHORT)
}

export async function reopenSession($: EngineInterface, pane: string): Promise<void> {
  await cos($, ['reopen', pane], LONG)
}

export async function focusSession($: EngineInterface, pane: string): Promise<void> {
  await cos($, ['focus', pane, '--release'], SHORT)
}

/** Runs the cos that lies beside this mod, so that both are always of one version. */
async function cos($: EngineInterface, args: string[], timeoutMs: number): Promise<string> {
  const ended = await $.process.run([`${$.plugin.root}/../process/bin/cos`, ...args], { timeoutMs })
  if (ended.exitCode !== 0) throw new Error(ended.stderr.trim() || `cos ${args[0]}: exit ${ended.exitCode}`)

  return ended.stdout
}

/** An answer of another shape must not look like nothing new. */
function parse<T>(answer: string, test: Test, command: string): T {
  let value: unknown
  try {
    value = JSON.parse(answer)
  } catch {
    value = undefined
  }
  if (!test(value)) throw new Error(`${command}: 현황판이 모르는 모양의 답이에요`)

  return value as T
}
