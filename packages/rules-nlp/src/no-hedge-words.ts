import type { Diagnostic, Rule, RuleInput } from '@faircopy/core'

export interface NoHedgeWordsOptions {
  hedges?: string[]
}

const DEFAULT_HEDGES = [
  'kind of',
  'sort of',
  'somewhat',
  'fairly',
  'pretty',
  'rather',
  'quite',
  'arguably',
  'relatively',
  'more or less',
]

/** A type of thing, a preference or a contrast rather than a hedge. */
const EVERYDAY = new RegExp([
  String.raw`\b(?:what|which|this|that|one|any|each|every|the|same|another|some|other|new|different|right|wrong|no)\s+(?:kind|sort)\s+of\b`,
  String.raw`(?:^|[.!?]\s+)(?:kind|sort)\s+of\s+\w+`,
  String.raw`\brather\s+than\b`,
  String.raw`\bwould\s+rather\b`,
  String.raw`['’]d\s+rather\b`,
  String.raw`\bpretty[\s-]+print(?:s|ed|ing|er)?\b`,
].join('|'), 'gi')

export const noHedgeWords: Rule<NoHedgeWordsOptions> = {
  id: 'no-hedge-words',
  description: 'Flag hedge words that soften claims',
  subject: 'filler',
  defaults: { hedges: DEFAULT_HEDGES },
  help: 'Hedge words make claims sound uncertain. Remove the hedge or replace the sentence with a specific proof point. Words like "pretty" and "quite" can be intentional adjectives in some contexts; override hedges when that trade-off is too noisy for your copy.',
  everyday: EVERYDAY,

  check({ text, sourceMap, options }: RuleInput<NoHedgeWordsOptions>): Diagnostic[] {
    const diagnostics: Diagnostic[] = []
    const hedges = options.hedges?.length ? options.hedges : DEFAULT_HEDGES

    for (const hedge of hedges) {
      const re = new RegExp(`\\b${escapeRegExp(hedge).replace(/\\s+/g, '\\s+')}\\b`, 'gi')
      let match: RegExpExecArray | null

      while ((match = re.exec(text)) !== null) {
        const phrase = match[0]
        const start = sourceMap[match.index]
        const end = sourceMap[match.index + phrase.length - 1]
        if (start === undefined || end === undefined) continue

        diagnostics.push({
          ruleId: 'no-hedge-words',
          severity: 'warn',
          message: `remove hedge "${phrase.toLowerCase()}"`,
          range: { start, end: end + 1 },
          help: noHedgeWords.help,
        })
      }
    }

    return diagnostics
  },
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}
