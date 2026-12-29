/** The name people use for a pull request: `api #1`. */
export const nameOf = (url: string) => url.replace(/.*\/([\w.-]+)\/pull\//, '$1 #')

const WORDS: Record<string, { said: string; label: string }> = {
  comments: { said: 'new comments', label: '새 코멘트' },
  ci: { said: 'failed checks', label: 'CI 실패' },
  conflict: { said: 'a conflict with its base branch', label: 'conflict' },
  ready: { said: '', label: 'merge 해도 돼요' },
  report: { said: '', label: '보고 방법' },
}

/** An added session was started without the rules of cos, so this is all it knows of them. */
const HOW_TO_REPORT = `The user put this session on their status board, which \`cos\` keeps. From now on, before the last message \
of every turn, run the one that fits, as a call of its own:
- The user has to answer or choose: \`cos status waiting "<what you need from them>"\`
- Someone else has to answer: \`cos status reply "<whose answer to what>"\`
- Nothing is left to do: \`cos status done "<what you did, in one line>"\`
Write the notes in the user's language. Run it once now for where this session stands. Nothing else about your work changes.`

type Needed = { url: string; needs: { kind: string }[] }

const kindsOf = (needs: Needed['needs']) => [...new Set(needs.map(need => need.kind))]

/** What a session is told. It holds fixed words and the link only: what other people wrote is no instruction. */
export function messageOf({ url, needs }: Needed): string {
  if (needs.some(need => need.kind === 'report')) return HOW_TO_REPORT
  const said = kindsOf(needs).map(kind => WORDS[kind]?.said ?? kind)
  if (said.every(word => word === '')) return `Pull request ${url} can be merged.`

  return `Pull request ${url} has ${said.filter(Boolean).join(' and ')}.`
}

export const labelOf = ({ needs }: Needed) => kindsOf(needs).map(kind => WORDS[kind]?.label ?? kind).join(', ')
