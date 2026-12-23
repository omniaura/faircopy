import type { Diagnostic } from './types.js'

interface Span {
  start: number
  end: number
}

/** A letter, digit or underscore of any language; `\w` and `\b` know only a to z. */
const WORD = String.raw`[\p{L}\p{N}_]`
const STARTS_WITH_WORD = new RegExp(`^${WORD}`, 'u')
const ENDS_WITH_WORD = new RegExp(`${WORD}$`, 'u')

/**
 * Match a phrase in any letter case and across any run of whitespace, and only
 * as whole words.
 */
function phrasePattern(phrase: string): RegExp {
  const words = phrase.trim().replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/\s+/g, '\\s+')
  const before = STARTS_WITH_WORD.test(phrase.trim()) ? `(?<!${WORD})` : ''
  const after = ENDS_WITH_WORD.test(phrase.trim()) ? `(?!${WORD})` : ''
  return new RegExp(before + words + after, 'giu')
}

function spansOf(text: string, sourceMap: number[], pattern: RegExp): Span[] {
  return Array.from(text.matchAll(pattern))
    .filter(match => match[0].length > 0)
    .map(match => ({
      start: sourceMap[match.index]!,
      end: sourceMap[match.index + match[0].length - 1]! + 1,
    }))
}

/**
 * Drop the findings that sit inside a phrase the project allows, or inside an
 * everyday phrase the rule knows is harmless.
 *
 * An everyday phrase must be longer than the finding it excuses, so a project
 * that asks a rule to flag exactly that phrase still gets it.
 */
export function withoutAllowed(
  findings: Diagnostic[],
  text: string,
  sourceMap: number[],
  everyday: RegExp | undefined,
  allowedPhrases: unknown,
): Diagnostic[] {
  if (findings.length === 0) return findings

  const allowed = (Array.isArray(allowedPhrases) ? allowedPhrases : [])
    .filter((phrase): phrase is string => typeof phrase === 'string' && phrase.trim() !== '')
    .flatMap(phrase => spansOf(text, sourceMap, phrasePattern(phrase)))
  const harmless = everyday ? spansOf(text, sourceMap, everyday) : []
  if (allowed.length === 0 && harmless.length === 0) return findings

  return findings.filter(({ range }) => {
    const inside = (span: Span): boolean => span.start <= range.start && range.end <= span.end
    return !allowed.some(inside)
      && !harmless.some(span => inside(span) && span.end - span.start > range.end - range.start)
  })
}
