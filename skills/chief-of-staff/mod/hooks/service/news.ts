import type { EngineInterface } from 'claude-code'

import type { Worker } from '../../types'
import { checkPulls, markTold, reopenSession } from '../adapter/cos'
import type { Late, News } from '../adapter/cos'
import { labelOf, messageOf, nameOf } from '../domain/need'
import { tagOf } from '../domain/worker'
import type { State } from '../state'

const REOPENED = 'reopened'
const ADD_AGAIN = '현황판에서 뺐다가 다시 등록하면 한 번 더 보내요.'

/** Asks GitHub, and brings what is new to the sessions it is about. One that fails does not stop the others. */
export async function deliverNews($: EngineInterface, state: State): Promise<void> {
  const { news, late, failure } = await checkPulls($)
  if (!failure) await state.setGithubAt(await $.clock.now())
  const { workers } = await state.readBoard()
  for (const one of news) {
    try {
      await tell($, one, tagIn(workers, one.pane))
    } catch (error) {
      $.ui.log(`cos told: ${(error as Error).message}`, { to: 'debug' })
    }
  }
  if (failure) throw new Error(failure)
  await bringBack($, late, workers)
}

function tagIn(workers: Worker[], pane: string): string {
  const worker = workers.find(one => one.pane === pane)

  return worker ? tagOf(worker) : `[${pane}]`
}

/** cos goes on naming the news until it is marked as told, so that comes last: twice is better than never. */
async function tell($: EngineInterface, news: News, tag: string): Promise<void> {
  const isDelivered = await send($, news)
  const what = [tag, nameOf(news.url), labelOf(news)].filter(Boolean).join(' ')
  $.ui.log(
    isDelivered
      ? `${what} → 세션에 전달했어요.`
      : `${what} → 세션에 전달하지 못했어요. ${news.url ? `직접 확인해주세요. ${news.url}` : ADD_AGAIN}`,
  )
  await markTold($, news.pane, news.needs.map(need => need.id))
}

async function send($: EngineInterface, news: News): Promise<boolean> {
  try {
    const sent = await $.session.send({ to: { sessionId: news.session }, text: messageOf(news) })

    return sent.isDelivered
  } catch {
    return false
  }
}

/** Opens closed sessions that got a comment, each once: one that cannot be opened would fail every minute. */
async function bringBack($: EngineInterface, late: Late[], workers: Worker[]): Promise<void> {
  const before = ((await $.store.get(REOPENED)) as string[] | undefined) ?? []
  const known = new Set([...workers, ...late].map(one => one.pane))
  const tried = before.filter(pane => known.has(pane))
  const fresh = late.filter(one => !tried.includes(one.pane))
  if (fresh.length === 0 && tried.length === before.length) return
  await $.store.set(REOPENED, [...tried, ...fresh.map(one => one.pane)])
  for (const { pane, url } of fresh) {
    const what = `${tagIn(workers, pane)} ${nameOf(url)} 새 코멘트`
    try {
      await reopenSession($, pane)
      $.ui.log(`${what} → 닫은 세션을 다시 열었어요.`)
    } catch (error) {
      $.ui.log(`${what} → 닫은 세션을 다시 열다가 멈췄어요. ${(error as Error).message}`)
    }
  }
}
