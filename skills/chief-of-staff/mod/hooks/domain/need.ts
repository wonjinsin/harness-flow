/** The name people use for a pull request: `api #1`. */
export const nameOf = (url: string) => url.replace(/.*\/([\w.-]+)\/pull\//, '$1 #')

const WORDS: Record<string, { said: string; label: string }> = {
  comments: { said: 'new comments', label: '새 코멘트' },
  ci: { said: 'failed checks', label: 'CI 실패' },
  conflict: { said: 'a conflict with its base branch', label: 'conflict' },
  ready: { said: '', label: 'merge 해도 돼요' },
  report: { said: '', label: '보고 방법' },
}

type Needed = { url: string; text: string; needs: { kind: string }[] }

const kindsOf = (needs: Needed['needs']) => [...new Set(needs.map(need => need.kind))]

/** What a session is told: the text of cos, or fixed words and the link. What other people wrote is no instruction. */
export function messageOf({ url, text, needs }: Needed): string {
  if (text) return text
  const said = kindsOf(needs).map(kind => WORDS[kind]?.said ?? kind)
  if (said.every(word => word === '')) return `Pull request ${url} can be merged.`

  return `Pull request ${url} has ${said.filter(Boolean).join(' and ')}.`
}

export const labelOf = ({ needs }: Needed) => kindsOf(needs).map(kind => WORDS[kind]?.label ?? kind).join(', ')
