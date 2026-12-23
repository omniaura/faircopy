import type { Diagnostic, Rule, RuleInput } from '@faircopy/core'

export interface NoVagueQuantifiersOptions {
  quantifiers?: string[]
}

const DEFAULT_QUANTIFIERS = [
  'many',
  'several',
  'various',
  'numerous',
  'multiple',
  'some',
  'a number of',
  'a variety of',
  'a range of',
  'a host of',
  'countless',
  'tons of',
  'lots of',
]

/** Questions, comparisons and fixed names rather than a missing number. */
const EVERYDAY = new RegExp([
  String.raw`\b(?:how|this|that|too|as|so|not)\s+many\b`,
  String.raw`\b(?:one|many)-to-many\b`,
  String.raw`\bmany-to-one\b`,
  String.raw`\bmultiple[\s-]+choice\b`,
].join('|'), 'gi')

export const noVagueQuantifiers: Rule<NoVagueQuantifiersOptions> = {
  id: 'no-vague-quantifiers',
  description: 'Flag bare quantifiers without numeric anchors',
  defaults: { quantifiers: DEFAULT_QUANTIFIERS },
  help:
    'Vague quantifiers make claims hard to evaluate. Replace them with a number, range, or concrete scope when precision matters.',
  everyday: EVERYDAY,

  check({ text, sourceMap, options }: RuleInput<NoVagueQuantifiersOptions>): Diagnostic[] {
    const diagnostics: Diagnostic[] = []
    const quantifiers = options.quantifiers?.length ? options.quantifiers : DEFAULT_QUANTIFIERS

    for (const quantifier of quantifiers) {
      const re = new RegExp(
        `\\b${escapeRegExp(quantifier).replace(/\\s+/g, '\\s+')}\\b`,
        'gi'
      )
      let match: RegExpExecArray | null

      while ((match = re.exec(text)) !== null) {
        const matchedQuantifier = match[0]
        const start = sourceMap[match.index]
        const end = sourceMap[match.index + matchedQuantifier.length - 1]
        if (start === undefined || end === undefined) continue

        diagnostics.push({
          ruleId: 'no-vague-quantifiers',
          severity: 'warn',
          message: `replace vague quantifier "${matchedQuantifier}" with a number or concrete scope`,
          range: { start, end: end + 1 },
          help: noVagueQuantifiers.help,
        })
      }
    }

    return diagnostics
  },
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}
