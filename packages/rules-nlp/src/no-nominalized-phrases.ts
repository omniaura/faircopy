import type { Diagnostic, Rule, RuleInput } from '@faircopy/core'
import { createDoc, getMatchOccurrences, getOccurrenceRange } from './utils.js'

export interface NoNominalizedPhrasesOptions {
  suffixes?: string[]
  allowedWords?: string[]
}

const DEFAULT_SUFFIXES = ['tion', 'sion', 'ment', 'ance', 'ence', 'ity']
// Things rather than actions, so there is no verb to put back.
const DEFAULT_ALLOWED_WORDS = [
  'accessibility', 'activity', 'apartment', 'audience', 'availability', 'capacity', 'city',
  'collection', 'comment', 'community', 'department', 'distance', 'document', 'element', 'entity',
  'environment', 'equation', 'experience', 'fraction', 'function', 'identity', 'instance',
  'instrument', 'location', 'majority', 'minority', 'moment', 'opportunity', 'option', 'portion',
  'position', 'privacy', 'quality', 'question', 'reliability', 'section', 'security', 'segment',
  'sentence', 'sequence', 'university', 'version',
]

export const noNominalizedPhrases: Rule<NoNominalizedPhrasesOptions> = {
  id: 'no-nominalized-phrases',
  description: 'Flag nominalized "X of Y" phrases that hide the action in a noun',
  defaults: { suffixes: DEFAULT_SUFFIXES, allowedWords: DEFAULT_ALLOWED_WORDS },
  help: 'Nominalized phrases bury the action. Rewrite the phrase with a verb so the sentence says who does what.',

  check({ text, sourceMap, options }: RuleInput<NoNominalizedPhrasesOptions>): Diagnostic[] {
    const diagnostics: Diagnostic[] = []
    const suffixes = options.suffixes?.length ? options.suffixes : DEFAULT_SUFFIXES
    const allowedWords = new Set((options.allowedWords?.length ? options.allowedWords : DEFAULT_ALLOWED_WORDS).map(value => value.toLowerCase()))
    const suffixPattern = suffixes.map(escapeRegex).join('|')
    if (!suffixPattern) return diagnostics

    const doc = createDoc(text)
    const matches = doc.match(`/[a-z]+(${suffixPattern})/ of .`)

    for (const occurrence of getMatchOccurrences(matches)) {
      const nominalization = occurrence.text.split(/\s+/)[0]?.toLowerCase()
      if (!nominalization || allowedWords.has(nominalization) || allowedWords.has(singular(nominalization))) continue

      const range = getOccurrenceRange(sourceMap, occurrence)
      if (!range) continue

      diagnostics.push({
        ruleId: 'no-nominalized-phrases',
        severity: 'warn',
        message: `rewrite "${occurrence.text}" with a verb`,
        range,
        help: noNominalizedPhrases.help,
      })
    }

    return diagnostics
  },
}

function singular(word: string): string {
  return word.replace(/ies$/, 'y').replace(/s$/, '')
}

function escapeRegex(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}
