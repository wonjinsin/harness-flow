import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register } from 'claude-code'

import { focusSession } from './adapter/cos'
import { startJobs } from './service/run'
import { NO_BOARD, NO_RUN } from './state'
import type { State } from './state'
import { drawBoard } from './ui/board'

const PANE = 'cos'

const board = atom({ plugin: 'cos', key: 'board' } as const, NO_BOARD, { shape: 'board-2' })
const run = atom({ plugin: 'cos', key: 'run' } as const, NO_RUN, { shape: 'run-1' })
const githubAt = atom({ plugin: 'cos', key: 'githubAt' } as const, 0)
const failures = atom({ plugin: 'cos', key: 'failures' } as const, {})

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    await $.command.register({ name: 'cos', description: 'COS 현황판 열기' })
    const problem = await openBoard($)
    if (problem !== '') $.ui.log('현황판 패널이 아직 안 열렸어요. /cos로 열 수 있어요.')
    const state: State = {
      readBoard: () => read($, board),
      changeBoard: change => update($, board, change),
      changeRun: change => update($, run, change),
      setGithubAt: at => update($, githubAt, () => at),
      readFailures: () => read($, failures),
      changeFailures: change => update($, failures, change),
    }
    await startJobs($, state)

    return next(e)
  })

  on('command.run', { command: 'cos' }, async $ => {
    const problem = await openBoard($)

    return { text: problem === '' ? '현황판 패널을 열었어요.' : notOpened(problem) }
  })

  on('ui.key', { component: 'Prompt', key: 'p', ctrl: true }, async $ => {
    await enterBoard($)

    return {}
  })

  on('ui.key', { component: 'Pane', requestId: PANE, key: 'p', ctrl: true }, async $ => {
    await leaveBoard($)

    return {}
  })

  let isArrow = false

  // The arrows of a board that is higher than its pane would scroll it, and not go to the next card.
  on('ui.key', { component: 'Pane', requestId: PANE, key: ['up', 'down'] }, async ($, e, next) => {
    isArrow = true
    try {
      return await next({ ...e, action: e.key === 'up' ? 'abovePrompt:previous' : 'abovePrompt:next' })
    } finally {
      isArrow = false
    }
  })

  // No element is a stop of the engine: after the last card comes the close mark, where enter closes the board.
  on('ui.focus', { requestId: PANE }, ($, e, next) =>
    isArrow && e.element === undefined ? { deny: 'the arrows stop at the last card' } : next(e),
  )

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) =>
    drawBoard($.ui.resolve(e), {
      board: await read($, board),
      run: await read($, run),
      githubAt: await read($, githubAt),
      failures: await read($, failures),
      isNarrow: e.props.placement === 'inline' || e.props.placement === 'widget',
      hasKeyboard: e.props.isFocused,
      go: pane => goTo($, pane),
    }),
  )
}

const notOpened = (problem: string) => `현황판 패널을 못 열었어요: ${problem}`

/** Returns why the board is not on the screen, or nothing when it is. */
async function openBoard($: EngineInterface, wish: { focus?: true } = {}): Promise<string> {
  try {
    // As wide as the layout allows: a card has long lines.
    const opened = await $.ui.open({ id: PANE, title: 'COS 현황판', columns: 999, ...wish })

    return opened.isPlaced ? '' : opened.reason
  } catch (error) {
    return (error as Error).message
  }
}

/** Opens the board with the keyboard on it. Claude Code refuses the keyboard while the prompt holds text. */
async function enterBoard($: EngineInterface): Promise<void> {
  const problem = await openBoard($, { focus: true })
  if (problem !== '') return $.ui.toast(notOpened(problem))
  const panes = await $.ui.panes()
  if (panes.some(pane => pane.isFocused)) return
  $.ui.toast('입력창이 비어 있어야 ctrl+p로 들어가요. 쓰던 글을 두려면 ctrl+x, tab을 누르세요.')
}

/** Gives the keyboard back to the prompt. Only a pane that opens anew can be without it, so the board does. */
async function leaveBoard($: EngineInterface): Promise<void> {
  await $.ui.close({ id: PANE })
  const problem = await openBoard($)
  if (problem !== '') $.ui.toast(notOpened(problem))
}

async function goTo($: EngineInterface, pane: string): Promise<void> {
  try {
    await focusSession($, pane)
  } catch (error) {
    $.ui.toast((error as Error).message)
  }
}
