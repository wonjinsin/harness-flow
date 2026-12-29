import type { On } from 'claude-code'
import { describe, expect, mock, test } from 'claude-code/testing'
import type { Engine } from 'claude-code/testing'

import type { Pull, Worker } from '../types'
import { CHECK, LIST } from './contract.fixture'

const NOW = 1797500060_000
const SECOND = 1_000
const MINUTE = 60 * SECOND

type Answer = string | Error

/** Stands in for the world: cos answers from `answers`, and what the mod did is kept. */
function worldOf(on: On, changes: { list?: unknown; check?: unknown } = {}) {
  const store = new Map<string, unknown>()
  const world = {
    clock: mock.clock(on, { now: NOW }),
    store,
    answers: {
      list: JSON.stringify(changes.list ?? []),
      check: JSON.stringify(changes.check ?? { news: [], late: [], failure: '' }),
    } as Record<string, Answer>,
    ran: [] as string[],
    lines: [] as string[],
    toasts: [] as string[],
    sent: [] as { to: string; text: string }[],
    isPlaced: true,
    delivers: true,
    /** Holds back the answer of a command, in milliseconds. */
    slow: {} as Record<string, number>,
    /** Starts the main session and lets its first jobs end. */
    start: async ($: Engine) => {
      await $.session.start({ cwd: '/', surface: 'terminal', isInteractive: true })
      await world.clock.settle()
    },
  }
  on('store.get', (_, e) => ({ value: store.get(e.key) }))
  on('store.set', (_, e) => {
    store.set(e.key, e.value)

    return { value: undefined }
  })
  on('process.run', async (_, e) => {
    const [binary, command, ...args] = e.argv as string[]
    world.ran.push([command, ...args].join(' '))
    if (!binary!.endsWith('/../process/bin/cos')) throw new Error(`ran ${binary}`)
    if (world.slow[command!]) await world.clock.sleep(world.slow[command!]!)
    const answer = world.answers[command!] ?? ''
    const isFailed = answer instanceof Error

    return {
      value: {
        exitCode: isFailed ? 1 : 0,
        stdout: isFailed ? '' : answer,
        stderr: isFailed ? answer.message : '',
        isStdoutTruncated: false,
        isStderrTruncated: false,
      },
    }
  })
  on('session.send', (_, e) => {
    world.sent.push({ to: e.to, text: e.text })

    return world.delivers ? { isDelivered: true } : { isDelivered: false, reason: 'gone' }
  })
  on('ui.log', (_, e) => {
    if (e.to !== 'debug') world.lines.push(e.text)

    return { value: undefined }
  })
  on('ui.toast', (_, e) => {
    world.toasts.push(e.text ?? '')

    return { value: undefined }
  })
  on('ui.open', () => ({ value: world.isPlaced ? { isPlaced: true } : { isPlaced: false, reason: 'too narrow' } }))
  on('command.register', () => ({ value: { command: 'cos' } }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))

  return world
}

const TYPED = {
  command: 'cos',
  args: '',
  origin: { kind: 'composer' },
  presentation: { isFullscreen: true, columns: 200 },
} as const

const PANE = {
  plugin: 'cos',
  surface: 'terminal',
  component: 'Pane',
  requestId: 'cos',
  props: {
    title: 'COS 현황판',
    isFocused: true,
    bodyColumns: 80,
    placement: 'dock',
    scroll: { offset: 0, bodyRows: 40 },
    view: {},
  },
} as const
const NARROW = { ...PANE, props: { ...PANE.props, placement: 'inline' } } as const

const WORK = LIST[0] as Worker
const ASK: Worker = { ...(LIST[1] as Worker), number: 2, emoji: '🌀', state: 'working' }

/** Everything the drawing says, one Text a line. */
async function textOf(ui: { findAll: (query: { type: string }) => Promise<{ text: string }[]> }) {
  return (await ui.findAll({ type: 'Text' })).map(one => one.text).join('\n')
}

describe('board', () => {
  test('what cos prints is read as it is', async ($, on) => {
    const world = worldOf(on, { list: LIST, check: CHECK })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    const text = await textOf(ui)
    for (const part of ['코멘트 봐 주세요', '<b> 로그인 & 세션', 'api #1', 'CI 실패', 'web #2', '아직 못 읽음']) {
      expect(text).toMatch(part)
    }
    expect(text).not.toMatch('환율 문의')
    await ui.unmount()
  })

  test('output of another shape fails instead of looking like nothing new', async ($, on) => {
    const world = worldOf(on, { list: [{ ...WORK, step: '3' }] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    expect(await textOf(ui)).toMatch('끊김 · cos list: 현황판이 모르는 모양의 답이에요')
    world.answers.list = 'not json'
    await world.clock.advance(5 * SECOND)
    expect(await textOf(ui)).toMatch('끊김')
    world.answers.list = '[]'
    await world.clock.advance(5 * SECOND)
    expect(await textOf(ui)).toMatch('열린 세션 없음')
    await ui.unmount()
  })

  test('main opens the board as a pane when it starts', async ($, on) => {
    const world = worldOf(on)
    await world.start($)
    expect(world.lines).toEqual([])
    expect(world.ran.sort()).toEqual(['check', 'clean', 'list --json'])
  })

  test('a pane that cannot be placed is told once, with how to open it', async ($, on) => {
    const world = worldOf(on)
    world.isPlaced = false
    await world.start($)
    await world.clock.advance(MINUTE)
    expect(world.lines).toEqual(['현황판 패널이 아직 안 열렸어요. /cos로 열 수 있어요.'])
    const failed = await $.command.run(TYPED)
    expect(failed.text).toBe('현황판 패널을 못 열었어요: too narrow')
    world.isPlaced = true
    const opened = await $.command.run(TYPED)
    expect(opened.text).toBe('현황판 패널을 열었어요.')
  })

  test('a card tells what to do, the title, where the session lives, its report and how long it has waited', async ($, on) => {
    const world = worldOf(on, { list: [{ ...ASK, state: 'waiting', note: 'A로 할까요?' }] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    const text = await textOf(ui)
    for (const part of ['결정해 주세요', '1분째', '환율 문의', '요청 · web · 🌀 w1:p3', '→ A로 할까요?']) {
      expect(text).toMatch(part)
    }
    await ui.unmount()
  })

  test('a ticket card shows its steps, repo, PR and what to do next', async ($, on) => {
    const world = worldOf(on, { list: [WORK, { ...ASK, kind: 'work', step: 2, note: '로그인 고치는 중' }] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    const text = await textOf(ui)
    for (const part of ['설계 ✓', ' ─ PR ●', '→ 코멘트 확인해주세요', '커밋 안 한 파일 2개', 'PR 없음', '마지막 보고 · 로그인']) {
      expect(text).toMatch(part)
    }
    await ui.unmount()
  })

  test('each group of sessions has a title and the empty ones are folded into one line', async ($, on) => {
    const world = worldOf(on, { list: [WORK, ASK] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    const text = await textOf(ui)
    for (const part of ['세션 2', '── 내 차례 1 ──', '── Claude 차례 1 ──', '── 남 차례 0 · 끝 0 ──']) {
      expect(text).toMatch(part)
    }
    await ui.unmount()
  })

  test('the header counts the sessions of each group', async ($, on) => {
    const world = worldOf(on, { list: [WORK, ASK] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    expect(await textOf(ui)).toMatch('내 차례 1   Claude 차례 1   남 차례 0   끝 0')
    await ui.unmount()
  })

  test('a card links to its PRs outside the part that goes to the session', async ($, on) => {
    const world = worldOf(on, { list: [WORK] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    const links = await ui.findAll({ type: 'Link' })
    expect(links.map(link => link.props.href)).toEqual(WORK.prs.map(pull => pull.url))
    const button = await ui.find({ key: WORK.pane })
    expect(button?.text).not.toMatch('↗')
    await ui.unmount()
  })

  test('a narrow board keeps the state and the title of every card', async ($, on) => {
    const world = worldOf(on, { list: [WORK, { ...ASK, number: 12 }] })
    await world.start($)
    const ui = await $.ui.mount(NARROW)
    // The terminal draws the hotkey in front of a row, so a number up to 9 is not said twice.
    const rows = (await ui.findAll({ type: 'Button' })).map(button => button.text)
    expect(rows).toEqual(['코멘트 봐 주세요  <b> 로그인 & 세션', '12  작업 중  환율 문의'])
    await ui.unmount()
  })

  test('pressing a row goes to its session', async ($, on) => {
    const world = worldOf(on, { list: [WORK] })
    await world.start($)
    for (const pane of [PANE, NARROW]) {
      world.ran.length = 0
      const ui = await $.ui.mount(pane)
      await ui.press({ key: WORK.pane })
      expect(world.ran).toEqual(['focus w1:p2 --release'])
      await ui.unmount()
    }
    world.answers.focus = new Error('cos: no such pane')
    const ui = await $.ui.mount(PANE)
    await ui.press({ key: WORK.pane })
    expect(world.toasts).toEqual(['cos: no such pane'])
    await ui.unmount()
  })

  test('a row takes its number as a key only while the board has the keyboard', async ($, on) => {
    const world = worldOf(on, { list: [WORK, { ...ASK, number: 10 }] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    // The engine presses a hotkey only in the site that holds the focus, and an action from anywhere.
    const buttons = await ui.findAll({ type: 'Button' })
    expect(buttons.map(button => [button.props.hotkey, button.props.action])).toEqual([
      ['1', undefined],
      [undefined, undefined],
    ])
    await ui.unmount()
  })

  test('the keyboard starts on the first card', async ($, on) => {
    const world = worldOf(on, { list: [ASK, WORK] })
    await world.start($)
    for (const pane of [PANE, NARROW]) {
      const ui = await $.ui.mount(pane)
      // Of several that ask for it, the engine starts on the first.
      const first = (await ui.findAll({ type: 'Button' }))[0]
      expect([first?.props.label, first?.props.autoFocus]).toEqual([WORK.title, true])
      await ui.unmount()
    }
  })

  // That the arrows stop at the last card takes a key, which the kit cannot press.
  test('tab still goes from the cards to the close mark and to the tab of another pane', async ($, on) => {
    on('ui.focus', () => ({}))
    // The engine names no element for a stop of its own, which the kit's types do not know.
    const move = { component: PANE.component, requestId: PANE.requestId, origin: { kind: 'person' } } as never
    expect(await $.ui.focus(move)).toEqual({})
  })

  test('the header names the keys that work now', async ($, on) => {
    const world = worldOf(on, { list: [WORK] })
    await world.start($)
    const inside = await $.ui.mount(PANE)
    expect(await textOf(inside)).toMatch('세션 1 · ↑↓ enter 또는 숫자 키 · ctrl+p로 나가기')
    await inside.unmount()
    const outside = await $.ui.mount({ ...PANE, props: { ...PANE.props, isFocused: false } })
    expect(await textOf(outside)).toMatch('세션 1 · ctrl+p로 들어가기')
    await outside.unmount()
  })

  test('the header says when GitHub could not be asked for a while', async ($, on) => {
    const world = worldOf(on, { list: [WORK] })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    world.answers.check = new Error('cos: gh gave no answer in 20s')
    await world.clock.advance(2 * MINUTE)
    expect(await textOf(ui)).not.toMatch('GitHub 끊김')
    await world.clock.advance(MINUTE)
    expect(await textOf(ui)).toMatch(/GitHub 끊김 \(마지막 확인 \d\d:\d\d\) · cos: gh gave no answer in 20s/)
    world.answers.check = JSON.stringify({ news: [], late: [], failure: '' })
    await world.clock.advance(2 * MINUTE)
    expect(await textOf(ui)).not.toMatch('GitHub 끊김')
    await ui.unmount()
  })

  test('the header names an old worktree that cannot be removed until it is gone', async ($, on) => {
    const world = worldOf(on, { list: [WORK] })
    world.answers.clean = new Error('cos: cannot remove /repos/api/.worktrees/fix: git: fatal: no luck')
    await world.start($)
    const ui = await $.ui.mount(PANE)
    expect(await textOf(ui)).toMatch(
      '오래된 worktree를 못 지웠어요 · cos: cannot remove /repos/api/.worktrees/fix: git: fatal: no luck',
    )
    world.answers.clean = ''
    await world.clock.advance(60 * MINUTE)
    expect(await textOf(ui)).not.toMatch('worktree')
    await ui.unmount()
  })
})

describe('jobs', () => {
  const count = (ran: string[], command: string) => ran.filter(one => one.startsWith(command)).length

  test('a session that starts waiting is told in one line', async ($, on) => {
    const world = worldOf(on, { list: [ASK] })
    await world.start($)
    world.answers.list = JSON.stringify([{ ...ASK, state: 'waiting', note: 'A로 할까요?' }])
    await world.clock.advance(10 * SECOND)
    expect(world.lines).toEqual(['[2 🌀 w1:p3] 결정해 주세요 · 요청 · web · 환율 문의 · A로 할까요?'])
  })

  test('a check that takes long is not started again meanwhile', async ($, on) => {
    const world = worldOf(on)
    world.slow.check = 100 * SECOND
    await world.start($)
    await world.clock.advance(90 * SECOND)
    expect(count(world.ran, 'check')).toBe(1)
    expect(count(world.ran, 'list')).toBe(19)
    await world.clock.advance(MINUTE)
    expect(count(world.ran, 'check')).toBe(2)
  })

  test('a main that another one took over from stops checking', async ($, on) => {
    const world = worldOf(on)
    await world.start($)
    const ui = await $.ui.mount(PANE)
    world.store.set('owner', 'another main')
    await world.clock.advance(5 * SECOND)
    const before = world.ran.length
    await world.clock.advance(5 * MINUTE)
    expect(world.ran.length).toBe(before)
    expect(await textOf(ui)).toMatch('다른 곳에서 메인 세션을 새로 열어서')
    await ui.unmount()
  })
})

describe('news', () => {
  const [news, report] = CHECK.news
  const told = ['told w1:p2 c1 ci abc']
  const toldOf = (ran: string[]) => ran.filter(one => one.startsWith('told'))

  test('what a PR needs goes to the session of its ticket', async ($, on) => {
    const world = worldOf(on, { list: LIST, check: { news: [news], late: [], failure: '' } })
    await world.start($)
    await world.clock.advance(MINUTE)
    expect(world.sent[0]).toEqual({
      to: 'abc',
      text: 'Pull request https://github.com/me/api/pull/1 has new comments and failed checks.',
    })
    expect(world.lines[0]).toMatch(/w1:p2\] api #1 새 코멘트, CI 실패 → 세션에 전달했어요\.$/)
    expect(toldOf(world.ran).slice(0, 1)).toEqual(told)
  })

  test('a worktree that takes long to remove holds back no news', async ($, on) => {
    const world = worldOf(on, { list: LIST, check: { news: [news], late: [], failure: '' } })
    world.slow.clean = 100 * SECOND
    await world.start($)
    expect(toldOf(world.ran)).toEqual(told)
  })

  test('what does not reach the session of a ticket is left to me', async ($, on) => {
    const world = worldOf(on, { list: LIST, check: { news: [news], late: [], failure: '' } })
    world.delivers = false
    await world.start($)
    expect(world.lines[0]).toMatch('→ 세션에 전달하지 못했어요. 직접 확인해주세요. https://github.com/me/api/pull/1')
    expect(toldOf(world.ran)).toEqual(told)
  })

  test('one that fails does not stop the others', async ($, on) => {
    const other = { ...news, pane: 'w1:p9', session: 'xyz' }
    const world = worldOf(on, { list: LIST, check: { news: [news, other], late: [], failure: '' } })
    world.answers.told = new Error('cos: disk full')
    await world.start($)
    expect(world.sent.map(one => one.to)).toEqual(['abc', 'xyz'])
  })

  test('an added session is told how to report and is marked as told', async ($, on) => {
    const added = { ...ASK, kind: 'added', pane: 'w1:p20', session: 'mine', emoji: '' }
    const world = worldOf(on, { list: [added], check: { news: [report], late: [], failure: '' } })
    await world.start($)
    expect(world.sent[0]).toEqual({ to: 'mine', text: 'Run `cos status`.' })
    expect(world.lines[0]).toBe('[2 w1:p20] 보고 방법 → 세션에 전달했어요.')
    expect(toldOf(world.ran).slice(0, 1)).toEqual(['told w1:p20 report mine'])
  })

  test('a GitHub that does not answer holds back only its own news and is shown', async ($, on) => {
    const world = worldOf(on, { list: LIST, check: { news: [report], late: [], failure: 'gh gave no answer in 20s' } })
    await world.start($)
    const ui = await $.ui.mount(PANE)
    expect(world.sent.map(one => one.to)).toEqual(['mine'])
    await world.clock.advance(5 * MINUTE)
    expect(await textOf(ui)).toMatch('gh gave no answer in 20s')
    await ui.unmount()
  })

  test('an added session that could not be told says how to try again', async ($, on) => {
    const world = worldOf(on, { check: { news: [report], late: [], failure: '' } })
    world.delivers = false
    await world.start($)
    expect(world.lines[0]).toBe(
      '[w1:p20] 보고 방법 → 세션에 전달하지 못했어요. 현황판에서 뺐다가 다시 등록하면 한 번 더 보내요.',
    )
  })

  test('a late comment opens its closed ticket again, once', async ($, on) => {
    const world = worldOf(on, { list: LIST, check: { news: [], late: CHECK.late, failure: '' } })
    await world.start($)
    await world.clock.advance(3 * MINUTE)
    expect(world.ran.filter(one => one.startsWith('reopen'))).toEqual(['reopen w1:p3'])
    expect(world.lines).toEqual(['[환율 문의] web #2 새 코멘트 → 닫은 세션을 다시 열었어요.'])
  })

  test('a closed ticket that cannot be opened again is reported once', async ($, on) => {
    const world = worldOf(on, { list: LIST, check: { news: [], late: CHECK.late, failure: '' } })
    world.answers.reopen = new Error('cos: every slot is taken')
    await world.start($)
    await world.clock.advance(3 * MINUTE)
    expect(world.lines).toEqual([
      '[환율 문의] web #2 새 코멘트 → 닫은 세션을 다시 열다가 멈췄어요. cos: every slot is taken',
    ])
    world.answers.list = '[]'
    world.answers.check = JSON.stringify({ news: [], late: [], failure: '' })
    await world.clock.advance(2 * MINUTE)
    expect(world.store.get('reopened')).toEqual([])
  })
})
