import type { Diagnostic, Rule, RuleInput } from '@faircopy/core'
import type { JsonOffsetTerm } from './types.js'
import { getSentences } from './utils.js'

export interface SentenceComplexityOptions {
  /** Maximum number of words allowed in a single sentence. */
  maxWordCount?: number
  /** Maximum number of finite-verb clauses allowed in a single sentence. */
  maxClauseCount?: number
}

const DEFAULT_OPTIONS: Required<SentenceComplexityOptions> = {
  maxWordCount: 25,
  maxClauseCount: 3,
}

export const sentenceComplexity: Rule<SentenceComplexityOptions> = {
  id: 'sentence-complexity',
  description: 'Flag sentences that exceed a word or clause threshold',
  subject: 'sentence-length',
  defaults: { ...DEFAULT_OPTIONS },
  help: 'Long, clause-heavy sentences are harder to read. Split them into shorter sentences that each make one point.',

  check({ text, sourceMap, options }: RuleInput<SentenceComplexityOptions>): Diagnostic[] {
    const maxWordCount = options.maxWordCount ?? DEFAULT_OPTIONS.maxWordCount
    const maxClauseCount = options.maxClauseCount ?? DEFAULT_OPTIONS.maxClauseCount

    const sentences = getSentences(text)

    const diagnostics: Diagnostic[] = []

    for (const sentence of sentences) {
      if (!sentence.offset || !sentence.terms) continue

      const terms = sentence.terms.filter(term => /[a-zA-Z0-9]/.test(term.text ?? ''))
      const wordCount = terms.length

      const clauseCount = countClauses(terms)

      if (wordCount <= maxWordCount && clauseCount <= maxClauseCount) continue

      const start = sentence.offset.start ?? 0
      const length = sentence.offset.length ?? 0
      const end = start + length

      const sourceStart = sourceMap[start]
      const sourceEnd = sourceMap[end - 1]
      if (sourceStart === undefined || sourceEnd === undefined) continue

      const reasons: string[] = []
      if (wordCount > maxWordCount) reasons.push(`${wordCount} words (max ${maxWordCount})`)
      if (clauseCount > maxClauseCount) reasons.push(`${clauseCount} clauses (max ${maxClauseCount})`)

      diagnostics.push({
        ruleId: 'sentence-complexity',
        severity: 'warn',
        message: `sentence is too complex: ${reasons.join(', ')} — consider splitting it`,
        range: { start: sourceStart, end: sourceEnd + 1 },
        help: sentenceComplexity.help,
        suggest: {
          description: 'Split this sentence into shorter sentences, one idea each.',
          edits: [],
        },
      })
    }

    return diagnostics
  },
}

/** Count verbs, with a helper and the verb it helps ("may have been removed") as one. */
function countClauses(terms: JsonOffsetTerm[]): number {
  let count = 0
  let helping = false

  for (const { tags = [], post = '' } of terms) {
    const finite = tags.includes('Verb')
      && !tags.includes('Gerund') && !tags.includes('Infinitive') && !tags.includes('Particle')
    if (finite) {
      if (!helping) count += 1
      helping = tags.includes('Auxiliary') || tags.includes('Copula') || tags.includes('Modal')
    } else if (!tags.includes('Adverb')) {
      helping = false
    }
    if (post.trim() !== '') helping = false
  }

  return count
}
