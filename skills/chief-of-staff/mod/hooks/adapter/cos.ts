import type { EngineInterface } from 'claude-code'

import type { Pull, Worker } from '../../types'

const SHORT = 10_000
/** A check waits for GitHub, opening a session for its Claude, and cleaning for git to delete many files. */
const LONG = 120_000

type Need = { id: string; kind: string }
export type News = { pane: string; session: string; url: string; text: string; needs: Need[] }
export type Late = { pane: string; url: string }
/** A failure says why GitHub did not answer. The news that needs no GitHub is there all the same. */
type Check = { news: News[]; late: Late[]; failure: string }

type Test<T> = (value: unknown) => value is T

const text: Test<string> = value => typeof value === 'string'
const number: Test<number> = value => typeof value === 'number'
const flag: Test<boolean> = value => typeof value === 'boolean'
const orNull = <T,>(test: Test<T>): Test<T | null> => (value): value is T | null => value === null || test(value)
const listOf = <T,>(test: Test<T>): Test<T[]> => (value): value is T[] => Array.isArray(value) && value.every(test)
const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value)
const recordOf = <T,>(test: Test<T>): Test<Record<string, T>> => (value): value is Record<string, T> =>
  isRecord(value) && Object.values(value).every(test)
/** A field that the type has and the test does not, or the other way round, does not compile. */
const shape = <T,>(fields: { [K in keyof T]: Test<T[K]> }): Test<T> => (value): value is T =>
  isRecord(value) && Object.entries<Test<unknown>>(fields).every(([name, test]) => test(value[name]))

const PULL = shape<Pull>({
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
  shape<Worker>({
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
    opener: text,
    step: number,
    uncommitted: number,
    prs: listOf(PULL),
  }),
)

const CHECK = shape<Check>({
  news: listOf(
    shape<News>({ pane: text, session: text, url: text, text, needs: listOf(shape<Need>({ id: text, kind: text })) }),
  ),
  late: listOf(shape<Late>({ pane: text, url: text })),
  failure: text,
})

export async function listSessions($: EngineInterface): Promise<Worker[]> {
  return parse(await cos($, ['list', '--json'], SHORT), WORKERS, 'cos list')
}

export async function checkPulls($: EngineInterface): Promise<Check> {
  return parse(await cos($, ['check'], LONG), CHECK, 'cos check')
}

export async function cleanWorktrees($: EngineInterface): Promise<void> {
  await cos($, ['clean'], LONG)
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
function parse<T>(answer: string, test: Test<T>, command: string): T {
  let value: unknown
  try {
    value = JSON.parse(answer)
  } catch {
    value = undefined
  }
  if (!test(value)) throw new Error(`${command}: 현황판이 모르는 모양의 답이에요`)

  return value
}
