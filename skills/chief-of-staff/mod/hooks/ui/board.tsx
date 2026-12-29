import type { Elements } from 'claude-code'

import type { Board, Failures, Run, Worker } from '../../types'
import { cardOf, sectionsOf } from '../domain/card'
import type { Card } from '../domain/card'
import { FG, GREEN, ORANGE, RED, SOFT, turnOf } from '../domain/states'
import { isOpen, titleOf } from '../domain/worker'

/** GitHub is asked every minute, so after this long it did not answer twice. */
const TOO_LONG = 150_000

export type View = {
  board: Board
  run: Run
  githubAt: number
  failures: Failures
  isNarrow: boolean
  hasKeyboard: boolean
  /** Goes to a session. */
  go: (pane: string) => Promise<void>
}

type UI = Pick<Elements['terminal'], 'Box' | 'Text' | 'Button' | 'Link'>

export function drawBoard(ui: UI, view: View) {
  const { Box } = ui
  const { workers, lookedAt } = view.board
  const sections = sectionsOf(workers.filter(isOpen))
  const filled = sections.filter(section => section.members.length > 0)
  if (view.isNarrow) {
    return (
      <Box flexDirection="column">
        {statusOf(ui, view)}
        {filled.flatMap(section => section.members.map(worker => drawRow(ui, worker, view)))}
      </Box>
    )
  }
  const empty = sections.filter(section => section.members.length === 0)

  return (
    <Box flexDirection="column">
      {drawHead(ui, view, sections)}
      {filled.map(section => (
        <Box flexDirection="column" marginTop={1}>
          <ui.Text color={section.color} bold>{`── ${section.label} ${section.members.length} ──`}</ui.Text>
          {section.members.map(worker => drawCard(ui, worker, cardOf(worker, lookedAt, workers), view))}
        </Box>
      ))}
      {filled.length > 0 && empty.length > 0 && (
        <Box marginTop={1}>
          <ui.Text color={SOFT}>{`── ${empty.map(section => `${section.label} 0`).join(' · ')} ──`}</ui.Text>
        </Box>
      )}
    </Box>
  )
}

function drawHead(ui: UI, view: View, sections: ReturnType<typeof sectionsOf>) {
  const { Box, Text } = ui
  const count = view.board.workers.filter(isOpen).length
  const keys = view.hasKeyboard ? '↑↓ enter 또는 숫자 키 · ctrl+p로 나가기' : 'ctrl+p로 들어가기'

  return (
    <Box flexDirection="column">
      <Text wrap="truncate-end">
        <Text color={FG} bold>{'COS 현황판'}</Text>
        {count > 0 && <Text color={SOFT}>{`   세션 ${count} · ${keys}`}</Text>}
      </Text>
      {statusOf(ui, view)}
      {count > 0 && (
        <Text wrap="truncate-end">
          {sections.map(section => <Text color={section.color}>{`${section.label} ${section.members.length}   `}</Text>)}
        </Text>
      )}
    </Box>
  )
}

/** What the user has to know about the board itself; nothing when all is well. */
function statusOf({ Box, Text }: UI, { board, run, githubAt, failures }: View) {
  const { workers, lookedAt } = board
  const lines: { text: string; color: string }[] = []
  if (run.isRetired) {
    lines.push({ text: '다른 곳에서 메인 세션을 새로 열어서, 여기서는 GitHub를 보지 않아요.', color: ORANGE })
  } else if (failures.list) {
    lines.push({ text: `끊김 · ${failures.list}`, color: RED })
  } else if (lookedAt === 0) {
    lines.push({ text: '연결 중', color: SOFT })
  } else {
    if (!workers.some(isOpen)) lines.push({ text: '열린 세션 없음', color: SOFT })
    if (lookedAt - (githubAt || run.startedAt) > TOO_LONG) {
      const last = githubAt ? `마지막 확인 ${timeOf(githubAt)}` : '아직 확인하지 못함'
      lines.push({ text: `GitHub 끊김 (${last})${failures.check ? ` · ${failures.check}` : ''}`, color: RED })
    }
    if (failures.clean) lines.push({ text: `오래된 worktree를 못 지웠어요 · ${failures.clean}`, color: ORANGE })
  }
  if (lines.length === 0) return null

  return (
    <Box flexDirection="column">
      {lines.map(line => <Text color={line.color}>{line.text}</Text>)}
    </Box>
  )
}

const timeOf = (at: number) => new Date(at).toTimeString().slice(0, 5)

/** What a session is as a button: the first one drawn gets the keyboard, and each takes its digit while the board has it. */
const buttonOf = (worker: Worker, view: View) => ({
  label: titleOf(worker),
  plain: true as const,
  autoFocus: true as const,
  ...(hasHotkey(worker.number) ? { hotkey: String(worker.number) } : {}),
  onPress: () => view.go(worker.pane),
})

const hasHotkey = (number: number | null) => number !== null && number <= 9

/** The number of a session, where the terminal does not already draw it as the hotkey of the button. */
const numberOf = ({ number }: Worker) => (hasHotkey(number) ? '' : `${number}  `)

function drawRow({ Button, Text }: UI, worker: Worker, view: View) {
  const turn = turnOf(worker)

  return (
    <Button key={worker.pane} {...buttonOf(worker, view)}>
      <Text wrap="truncate-end">
        <Text color={turn.color} bold>{`${numberOf(worker)}${turn.label}`}</Text>
        <Text color={FG}>{`  ${titleOf(worker)}`}</Text>
      </Text>
    </Button>
  )
}

function drawCard(ui: UI, worker: Worker, card: Card, view: View) {
  const { Box, Button, Link, Text } = ui
  const { turn } = card
  const line = (color: string, text: string) => (
    <Text wrap="truncate-end">
      <Text color={turn.color}>{'▌  '}</Text>
      <Text color={color}>{text}</Text>
    </Text>
  )

  return (
    <Box flexDirection="column" marginTop={1}>
      <Button key={worker.pane} {...buttonOf(worker, view)}>
        <Box flexDirection="column">
          <Text wrap="truncate-end">
            <Text color={turn.color} bold>{`▌  ${numberOf(worker)}${turn.label}`}</Text>
            <Text color={SOFT}>{`  ${[turn.hint, card.since].filter(Boolean).join(' · ')}`}</Text>
          </Text>
          <Text wrap="truncate-end">
            <Text color={turn.color}>{'▌  '}</Text>
            <Text color={FG} bold>{card.title}</Text>
          </Text>
          {line(SOFT, card.meta)}
          {card.says !== '' && line(card.isTodo ? FG : SOFT, card.isTodo ? `→ ${card.says}` : `마지막 보고 · ${card.says}`)}
          {card.uncommitted !== '' && line(ORANGE, card.uncommitted)}
          {card.steps.length > 0 && drawSteps(ui, card)}
          {card.steps.length > 0 && card.pulls.length === 0 && line(SOFT, 'PR 없음')}
          {card.pulls.map(pull => (
            <Text>
              <Text color={turn.color}>{'▌  '}</Text>
              <Text color={FG}>{pull.name}</Text>
              {pull.marks.map(mark => <Text color={mark.color}>{`  ${mark.text}`}</Text>)}
            </Text>
          ))}
        </Box>
      </Button>
      {card.pulls.length > 0 && (
        <Box paddingLeft={4} columnGap={2} flexWrap="wrap">
          {card.pulls.map(pull => <Link href={pull.url} label={`${pull.name} ↗`} />)}
        </Box>
      )}
    </Box>
  )
}

function drawSteps({ Text }: UI, { steps, turn }: Card) {
  return (
    <Text wrap="truncate-end">
      <Text color={turn.color}>{'▌  '}</Text>
      {steps.map(({ name, mark }, i) => (
        <Text color={mark === '✓' ? GREEN : mark === '●' ? FG : SOFT}>{`${i > 0 ? ' ─ ' : ''}${name} ${mark}`}</Text>
      ))}
    </Text>
  )
}
