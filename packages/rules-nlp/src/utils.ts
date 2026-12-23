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
  passage.sentences ??= passage.doc.json({ offset: true, terms: true }).map(withOpeningMarks)
  return passage.sentences
}

/**
 * compromise counts an offset from the first letter, but its text also has the
 * quote or bracket before it. Start the offset where the text starts.
 */
function withOpeningMarks(entry: JsonOffsetEntry): JsonOffsetEntry {
  const start = entry.offset?.start
  if (typeof start !== 'number') return entry
  const opening = (entry.terms?.[0]?.pre ?? '').trimStart().length
  return { ...entry, offset: { ...entry.offset, start: start - opening } }
}

/**
 * Where each match is and what it says, without the quotes, brackets and
 * punctuation around it.
 */
export function getMatchOccurrences(matches: MatchView): MatchOccurrence[] {
  const json = matches.json({ offset: true, text: true, terms: { offset: true, text: true } }) as JsonOffsetEntry[]

  return json.flatMap((entry) => {
    const first = entry.terms?.[0]
    const last = entry.terms?.at(-1)
    const start = first?.offset?.start
    const lastStart = last?.offset?.start
    if (typeof start !== 'number' || typeof lastStart !== 'number') return []

    const opening = (first?.pre ?? '').trimStart().length
    const closing = (last?.post ?? '').trimEnd().length
    const text = entry.text ?? ''
    // A contraction's second word ("is" in "it's") has no letters of its own.
    const end = lastStart + (last?.text ?? '').length
    if (end <= start) return []

    return [{ text: text.slice(opening, text.length - closing).trim(), start, end }]
  })
}

export function getOccurrenceRange(sourceMap: number[], occurrence: MatchOccurrence): Diagnostic['range'] | null {
  const start = sourceMap[occurrence.start]
  const end = sourceMap[occurrence.end - 1]
  if (start === undefined || end === undefined) return null

  return { start, end: end + 1 }
}
