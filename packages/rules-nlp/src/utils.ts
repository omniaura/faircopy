import nlp from 'compromise'
import type { Diagnostic } from '@faircopy/core'
import type { DocView, JsonOffsetEntry, JsonOffsetTerm, MatchView } from './types.js'

export interface MatchOccurrence {
  text: string
  start: number
  end: number
}

interface Passage {
  text: string
  doc: DocView
  sentences?: JsonOffsetEntry[]
}

let last: Passage | undefined

/**
 * The runner puts one passage through every rule before the next passage, and
 * parsing is nearly all of a rule's cost, so remembering one passage is enough
 * to parse each only once.
 */
function getPassage(text: string): Passage {
  if (last?.text !== text) last = { text, doc: nlp(text) as unknown as DocView }
  return last
}

/**
 * The parsed document, shared by every rule that reads the same passage. Read
 * it and never change it: clone a view before calling anything that rewrites
 * it, such as `values().toNumber()`.
 */
export function createDoc(text: string): DocView {
  return getPassage(text).doc
}

/**
 * Each sentence with its terms, their offsets and their tags. Prefer this to
 * `doc.sentences().json()`, which also works out every sentence's subject,
 * verb and predicate, and takes far longer than the parse itself.
 */
export function getSentences(text: string): JsonOffsetEntry[] {
  const passage = getPassage(text)
  passage.sentences ??= passage.doc.json({ offset: true, terms: true })
  return passage.sentences
}

export function getMatchOccurrences(text: string, matches: MatchView): MatchOccurrence[] {
  const json = matches.json({ offset: true, text: true, terms: { offset: true } }) as JsonOffsetEntry[]

  return json.flatMap((entry) => {
    const start = entry.offset?.start ?? entry.terms?.[0]?.offset?.start
    const length = entry.offset?.length ?? sumTermLengths(entry.terms)

    if (typeof start !== 'number' || typeof length !== 'number' || length <= 0) {
      return []
    }

    return [{
      text: entry.text ?? text.slice(start, start + length),
      start,
      end: start + length,
    }]
  })
}

export function getOccurrenceRange(sourceMap: number[], occurrence: MatchOccurrence): Diagnostic['range'] | null {
  const start = sourceMap[occurrence.start]
  const end = sourceMap[occurrence.end - 1]
  if (start === undefined || end === undefined) return null

  return { start, end: end + 1 }
}

function sumTermLengths(terms: JsonOffsetTerm[] | undefined): number | undefined {
  if (!terms?.length) return undefined

  let total = 0
  for (const term of terms) {
    const length = term.offset?.length
    if (typeof length !== 'number') return undefined
    total += length
  }

  return total
}
