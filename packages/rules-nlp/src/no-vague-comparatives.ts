import type { Diagnostic, Rule, RuleInput } from '@faircopy/core'
import nlp from 'compromise'
import { getSentences, getMatchOccurrences, getOccurrenceRange } from './utils.js'

export interface NoVagueComparativesOptions {
  /** Comparative words or phrases that require a baseline. */
  comparatives?: string[]
  /** Whether to require "than" in the same sentence to avoid flagging. */
  requireThan?: boolean
}

const DEFAULT_OPTIONS: Required<NoVagueComparativesOptions> = {
  comparatives: [
    'better',
    'worse',
    'more',
    'less',
    'faster',
    'slower',
    'easier',
    'harder',
    'stronger',
    'weaker',
    'higher',
    'lower',
    'bigger',
    'smaller',
    'greater',
  ],
  requireThan: true,
}

/** An amount, an action or a fixed name rather than a claim with no baseline. */
const EVERYDAY = new RegExp([
  String.raw`(?:\b\d[\d,.]*|\b(?:any|no|once|one|two|three|a\s+few|several|many))\s+(?:more|less)\b`,
  String.raw`\b[\w%]+\s+or\s+(?:more|less|fewer|higher|lower|greater|better|worse|bigger|smaller|faster|slower)\b`,
  String.raw`\b(?:show|see|view|load|read|learn|hear|find\s+out|ask\s+for|tell\s+\w+)\s+(?:more|less)\b`,
  String.raw`\bmore\s+(?:details?|info|information|about|actions)\b`,
  String.raw`\blower[\s-]+(?:case|left|right|bound|limit)\b`,
  String.raw`\bhigher[\s-]+(?:order|education)\b`,
].join('|'), 'gi')

export const noVagueComparatives: Rule<NoVagueComparativesOptions> = {
  id: 'no-vague-comparatives',
  description: 'Flag comparative claims that omit a clear baseline',
  defaults: { ...DEFAULT_OPTIONS },
  help: 'Comparative words like "better" or "faster" only persuade when the reader knows what is being compared. ' +
    'Add "than" and a concrete baseline, or rephrase with a specific metric.',
  everyday: EVERYDAY,

  check({ text, sourceMap, options }: RuleInput<NoVagueComparativesOptions>): Diagnostic[] {
    const comparatives = new Set(
      (options.comparatives ?? DEFAULT_OPTIONS.comparatives).map(word => word.toLowerCase())
    )
    const requireThan = options.requireThan ?? DEFAULT_OPTIONS.requireThan

    if (comparatives.size === 0) return []

    // Every finding contains one of these words, so a sentence without one
    // doesn't need a parse of its own.
    const mayCompare = (value: string): boolean => {
      const lower = value.toLowerCase()
      return [...comparatives].some(word => lower.includes(word))
    }
    if (!mayCompare(text) || isLabel(text)) return []

    const diagnostics: Diagnostic[] = []
    const seenRanges: Array<{ start: number; end: number }> = []

    const sentences = getSentences(text)

    for (const sentence of sentences) {
      const sentenceStart = sentence.offset?.start ?? sentence.terms?.[0]?.offset?.start
      const sentenceLength = sentence.offset?.length ?? sentence.terms?.reduce((sum, term) => sum + (term.offset?.length ?? 0), 0)
      if (typeof sentenceStart !== 'number' || typeof sentenceLength !== 'number') continue
      const sentenceEnd = sentenceStart + sentenceLength

      const sentenceText = sentence.text ?? text.slice(sentenceStart, sentenceEnd)
      if (!mayCompare(sentenceText)) continue
      const sentenceDoc = nlp(sentenceText)

      // Build patterns that capture both compromise-tagged comparatives and explicit user-configured words.
      const explicitComparatives = Array.from(comparatives).join('|')
      const patterns = [
        '#Comparative',
        `(more|less) #Adjective`,
        `(more|less) #Adverb`,
        `(${explicitComparatives})`,
      ]

      for (const pattern of patterns) {
        const matches = sentenceDoc.match(pattern)

        for (const occurrence of getMatchOccurrences(matches)) {
          const words = occurrence.text.toLowerCase().split(/\s+/)
          const matchedComparative = words.find(word => comparatives.has(word.replace(/[^a-zA-Z]+$/, '')))
          if (!matchedComparative) continue

          // Occurrence offsets are relative to the sentence; convert to full-text offsets.
          const occurrenceStart = sentenceStart + occurrence.start
          const occurrenceEnd = sentenceStart + occurrence.end

          if (seenRanges.some(range => occurrenceStart < range.end && occurrenceEnd > range.start)) continue
          seenRanges.push({ start: occurrenceStart, end: occurrenceEnd })

          if (requireThan && sentenceDoc.has('than')) continue
          if (countsMore(text, occurrenceStart, occurrenceEnd)) continue

          const range = getOccurrenceRange(sourceMap, { text: occurrence.text, start: occurrenceStart, end: occurrenceEnd })
          if (!range) continue

          diagnostics.push({
            ruleId: 'no-vague-comparatives',
            severity: 'warn',
            message: `comparative "${occurrence.text}" needs a baseline — add "than" or a concrete comparison`,
            range,
            help: noVagueComparatives.help,
          })
        }
      }
    }

    return diagnostics.sort((left, right) => left.range.start - right.range.start)
  },
}

/** One word on its own, such as a "More" button, makes no claim. */
function isLabel(text: string): boolean {
  return !/\s/.test(text.trim())
}

/**
 * A passage that opens with a lower-case "more" continues a number the adapter
 * could not read, such as `{count} more`.
 */
function countsMore(text: string, start: number, end: number): boolean {
  return /^(?:more|less)\b/.test(text.slice(start, end)) && text.slice(0, start).trim() === ''
}
