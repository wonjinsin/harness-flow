/** A pull request as `cos list --json` prints it. `conflict` is null while GitHub works it out. */
export type Pull = {
  url: string
  state: string
  ready: boolean
  draft: boolean
  ci: string
  conflict: boolean | null
  approved: string[]
  enough: boolean
  needsApproval: boolean
  comments: Record<string, number>
}

/** A session as `cos list --json` prints it. `number` is null for a closed one, and `since` is in seconds. */
export type Worker = {
  number: number | null
  pane: string
  emoji: string
  state: string
  why: string
  since: number
  kind: string
  repo: string
  title: string
  note: string
  session: string
  opener: string
  step: number
  uncommitted: number
  prs: Pull[]
}

/** What the board draws. `lookedAt` is 0 until cos answered once. */
export type Board = { workers: Worker[]; lookedAt: number }

/** Why the last run of a job failed; it is empty for a job that worked. */
export type Failures = Record<string, string>

/** This run of the main session. It is retired once another one started. */
export type Run = { startedAt: number; isRetired: boolean }

declare module 'claude-code' {
  interface PluginState {
    // Each value has one writer: the board job, the check job, the start of the session, and what runs the jobs.
    cos: { board: Shaped<Board>; githubAt: number; run: Shaped<Run>; failures: Failures }
  }
}
