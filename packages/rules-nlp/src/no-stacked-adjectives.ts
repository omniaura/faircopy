import type { Diagnostic, Rule, RuleInput } from '@faircopy/core'
import { createDoc, getMatchOccurrences, getOccurrenceRange } from './utils.js'

export interface NoStackedAdjectivesOptions {
  allowedPhrases?: string[]
}

// These say which one or how many. They don't describe the thing.
const DETERMINERS = new Set([
  'additional', 'few', 'first', 'last', 'many', 'more', 'most', 'next', 'only', 'other', 'own',
  'previous', 'same', 'second', 'several', 'such', 'third',
])

// compromise tags some prepositions as adjectives, and the words on each side
// of one belong to different phrases.
const PREPOSITIONS = new Set(['above', 'against', 'below', 'inside', 'like', 'near', 'outside', 'over', 'under', 'worth'])

/** Whether two or more words describe the noun. "User-friendly" is one word. */
function isStacked(phrase: string): boolean {
  if (/[·•|/+&()[\]{}<>"“”–—:;.!?]/.test(phrase)) return false
  const adjectives = phrase.toLowerCase().split(/\s+/).slice(0, -1).map(word => word.replace(/,$/, ''))
  if (adjectives.some(word => PREPOSITIONS.has(word))) return false
  return adjectives.filter(word => !DETERMINERS.has(word)).length >= 2
}

export const noStackedAdjectives: Rule<NoStackedAdjectivesOptions> = {
  id: 'no-stacked-adjectives',
  description: 'Flag noun phrases with multiple adjectives before the noun',
  defaults: { allowedPhrases: [] },
  help: 'Stacked adjectives make copy feel generic. Keep the one descriptor that earns its place or replace the phrase with concrete evidence.',

  check({ text, sourceMap, options }: RuleInput<NoStackedAdjectivesOptions>): Diagnostic[] {
    const diagnostics: Diagnostic[] = []
    const allowedPhrases = new Set((options.allowedPhrases ?? []).map(value => value.toLowerCase()))
    const doc = createDoc(text)
    const matches = doc.match('#Adjective #Adjective+ #Noun')

    for (const occurrence of getMatchOccurrences(matches)) {
      if (allowedPhrases.has(occurrence.text.toLowerCase()) || !isStacked(occurrence.text)) continue

      const range = getOccurrenceRange(sourceMap, occurrence)
      if (!range) continue

      diagnostics.push({
        ruleId: 'no-stacked-adjectives',
        severity: 'warn',
        message: `cut stacked adjectives in "${occurrence.text}"`,
        range,
        help: noStackedAdjectives.help,
      })
    }

    return diagnostics
  },
}
