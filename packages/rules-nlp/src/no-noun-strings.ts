import type { Diagnostic, Rule, RuleInput } from '@faircopy/core'
import { createDoc, getOccurrenceRange } from './utils.js'
import type { JsonOffsetTerm } from './types.js'

export interface NoNounStringsOptions {
  /** Maximum consecutive nouns allowed before flagging. */
  maxConsecutiveNouns?: number
  /** Phrases to allow and skip. */
  allowedPhrases?: string[]
}

const DEFAULT_OPTIONS: Required<NoNounStringsOptions> = {
  maxConsecutiveNouns: 3,
  allowedPhrases: [],
}

interface TermEntry {
  text: string
  start: number
  end: number
  tags: string[]
}

// compromise tags possessive determiners as nouns ("our" is Noun+Possessive
// without Pronoun), which turned "our support team" into a noun string.
const POSSESSIVE_DETERMINERS = new Set(['my', 'your', 'his', 'her', 'its', 'our', 'their'])

// compromise tags these as nouns too, and none of them names a thing that
// could be part of a compound.
const STANDALONE_WORDS = new Set([
  'anyone', 'anything', 'everybody', 'everyone', 'everything', 'here', 'nobody', 'none', 'nothing',
  'now', 'somebody', 'someone', 'something', 'there', 'today', 'tomorrow', 'tonight', 'yesterday',
])

function isCountableNoun(entry: TermEntry): boolean {
  if (!entry.tags.includes('Noun') || entry.tags.includes('ProperNoun') || entry.tags.includes('Pronoun')) return false
  // "The team's" does the work of "our", and a lone symbol is not a word.
  if (/['\u2019]s$|s['\u2019]$/.test(entry.text) || !/[a-zA-Z0-9]/.test(entry.text)) return false
  const word = entry.text.toLowerCase()
  return !POSSESSIVE_DETERMINERS.has(word) && !STANDALONE_WORDS.has(word)
}

/**
 * Punctuation, quotes, brackets, line breaks and the marks that separate items
 * in a list of labels end a noun string.
 */
const RUN_BOUNDARY = /[.!?,:;\n\u2013\u2014\u2026\u00b7\u2022|/+&()[\]{}<>"\u201c\u201d\u2190-\u2193]/

function normalizePhrase(phrase: string): string {
  return phrase.toLowerCase().replace(/[\s-]+/g, ' ').trim()
}

export const noNounStrings: Rule<NoNounStringsOptions> = {
  id: 'no-noun-strings',
  description: 'Flag dense strings of consecutive nouns',
  defaults: { ...DEFAULT_OPTIONS },
  help: 'Three or more nouns in a row create dense, hard-to-read compounds. Rewrite them with prepositions or verbs.',

  check({ text, sourceMap, options }: RuleInput<NoNounStringsOptions>): Diagnostic[] {
    const maxConsecutiveNouns = options.maxConsecutiveNouns ?? DEFAULT_OPTIONS.maxConsecutiveNouns
    const allowed = new Set((options.allowedPhrases ?? []).map(normalizePhrase))

    if (maxConsecutiveNouns <= 1 || text.length === 0) return []

    const doc = createDoc(text)
    const rawTerms = doc.terms().json({
      offset: true,
      terms: { offset: true, text: true, tags: true },
    }) as Array<{
      text?: string
      offset?: { start?: number; length?: number }
      terms?: JsonOffsetTerm[]
    }>

    const terms: TermEntry[] = []
    for (const entry of rawTerms) {
      const inner = entry.terms?.[0]
      if (!inner) continue
      const offset = inner.offset ?? entry.offset
      const start = offset?.start
      const length = offset?.length
      if (typeof start !== 'number' || typeof length !== 'number' || length <= 0) continue

      terms.push({
        text: inner.text ?? entry.text ?? text.slice(start, start + length),
        start,
        end: start + length,
        tags: inner.tags ?? [],
      })
    }

    const diagnostics: Diagnostic[] = []
    let runStart = -1
    let runEnd = -1
    const runWords: string[] = []

    function flushRun(): void {
      if (runWords.length < maxConsecutiveNouns) return

      const phrase = runWords.join(' ')
      if (allowed.has(normalizePhrase(phrase))) return

      const range = getOccurrenceRange(sourceMap, { start: runStart, end: runEnd, text: phrase })
      if (!range) return

      diagnostics.push({
        ruleId: 'no-noun-strings',
        severity: 'warn',
        message: `noun string "${phrase}" is dense — rewrite with verbs or prepositions`,
        range,
        help: noNounStrings.help,
      })
    }

    let previousEnd = 0
    for (const term of terms) {
      if (runWords.length > 0 && RUN_BOUNDARY.test(text.slice(previousEnd, term.start))) {
        flushRun()
        runWords.length = 0
        runStart = -1
        runEnd = -1
      }
      previousEnd = term.end

      if (isCountableNoun(term)) {
        if (runWords.length === 0) {
          runStart = term.start
        }
        // compromise splits "sign-in" in two, but a reader takes it as one word.
        const hyphenated = runWords.length > 0 && text.slice(runEnd, term.start) === '-'
        runEnd = term.end
        if (hyphenated) runWords.push(`${runWords.pop()}-${term.text}`)
        else runWords.push(term.text)
      } else {
        flushRun()
        runWords.length = 0
        runStart = -1
        runEnd = -1
      }
    }

    flushRun()

    return diagnostics.sort((left, right) => left.range.start - right.range.start)
  },
}
