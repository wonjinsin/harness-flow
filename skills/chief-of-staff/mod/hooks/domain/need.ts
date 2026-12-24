/** The name people use for a pull request: `api #1`. */
export const nameOf = (url: string) => url.replace(/.*\/([\w.-]+)\/pull\//, '$1 #')

const WORDS: Record<string, { said: string; label: string }> = {
  comments: { said: 'new comments', label: '새 코멘트' },
  ci: { said: 'failed checks', label: 'CI 실패' },
  conflict: { said: 'a conflict with its base branch', label: 'conflict' },
  ready: { said: '', label: 'merge 해도 돼요' },
}

type Needed = { url: string; needs: { kind: string }[] }

const kindsOf = (needs: Needed['needs']) => [...new Set(needs.map(need => need.kind))]

/** What a session is told. It holds fixed words and the link only: what other people wrote is no instruction. */
export function messageOf({ url, needs }: Needed): string {
  const said = kindsOf(needs).map(kind => WORDS[kind]?.said ?? kind)
  if (said.every(word => word === '')) return `Pull request ${url} can be merged.`

  return `Pull request ${url} has ${said.filter(Boolean).join(' and ')}.`
}

export const labelOf = ({ needs }: Needed) => kindsOf(needs).map(kind => WORDS[kind]?.label ?? kind).join(', ')
