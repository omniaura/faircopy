import path from 'node:path'
import { withoutAllowed } from './allowed.js'
import { createLineIndex } from './lines.js'
import type { Adapter, Diagnostic, Rule, RuleConfig, Severity } from './types.js'

export interface ResolvedRule {
  rule: Rule
  severity: Severity
  options: Record<string, unknown>
}

export function parseSeverity(config: RuleConfig): { severity: Severity; options: Record<string, unknown> } {
  if (typeof config === 'string') {
    return { severity: config, options: {} }
  }
  const [severity, options = {}] = config
  return { severity, options }
}

export async function lintFile(
  filePath: string,
  source: string,
  adapters: Adapter[],
  rules: ResolvedRule[]
): Promise<Diagnostic[]> {
  return (await lintFileWithCoverage(filePath, source, adapters, rules)).diagnostics
}

export interface FileCoverage {
  /** Null means no adapter claimed the selected file. */
  adapter: string | null
  segments: number
  /** UTF-16 code units in nonblank extracted prose, including its whitespace. */
  characters: number
}

export interface FileLintResult {
  diagnostics: Diagnostic[]
  coverage: FileCoverage
}

/** Lint once and retain evidence of what was actually extracted. */
export async function lintFileWithCoverage(
  filePath: string,
  source: string,
  adapters: Adapter[],
  rules: ResolvedRule[]
): Promise<FileLintResult> {
  const ext = path.extname(filePath).toLowerCase()
  const adapter = adapters.find(a => a.extensions.includes(ext))
  if (!adapter) return { diagnostics: [], coverage: { adapter: null, segments: 0, characters: 0 } }

  const extractions = (await adapter.extract(filePath, source)).filter(segment => segment.text.trim())
  const coverage: FileCoverage = {
    adapter: adapter.name,
    segments: extractions.length,
    characters: extractions.reduce((total, segment) => total + segment.text.length, 0),
  }
  const ignoredLines = collectIgnoredLines(source)
  const lines = createLineIndex(source)
  const diagnostics: Diagnostic[] = []

  for (const extraction of extractions) {
    const found: Found[] = []
    for (const [ruleIndex, { rule, severity, options }] of rules.entries()) {
      if (severity === 'off') continue
      const findings = rule.check({
        text: extraction.text,
        sourceMap: extraction.sourceMap,
        filePath,
        options,
        meta: extraction.meta,
      })
      const results = withoutAllowed(
        findings, extraction.text, extraction.sourceMap, rule.everyday, options['allowedPhrases'])
      for (const diag of results) {
        const line = lines.at(diag.range.start).line
        const ignoredRules = ignoredLines.get(line)
        if (ignoredRules?.has('*') || ignoredRules?.has(diag.ruleId)) continue
        addOnce(found, { ruleIndex, subject: rule.subject, diagnostic: { ...diag, severity } })
      }
    }
    diagnostics.push(...found.map(({ diagnostic }) => diagnostic))
  }

  return { diagnostics, coverage }
}

interface Found {
  /** The position of the configured rule that reported it. */
  ruleIndex: number
  subject?: string
  diagnostic: Diagnostic
}

/**
 * Two rules can look for the same thing: two packs each ship a
 * `no-passive-voice`, and "actually" is both a weasel word and a meaningless
 * modifier. When rules with the same id or subject flag overlapping text,
 * report it once: the more severe finding wins, and the rule configured first
 * wins a tie. A single rule's own overlapping findings are left alone.
 */
function addOnce(found: Found[], next: Found): void {
  const twins = found.filter(({ ruleIndex, subject, diagnostic }) =>
    ruleIndex !== next.ruleIndex
    && (diagnostic.ruleId === next.diagnostic.ruleId || (subject !== undefined && subject === next.subject))
    && diagnostic.range.start < next.diagnostic.range.end
    && next.diagnostic.range.start < diagnostic.range.end)

  if (twins.length === 0) {
    found.push(next)
    return
  }
  const outranksAll = next.diagnostic.severity === 'error'
    && twins.every(({ diagnostic }) => diagnostic.severity !== 'error')
  if (!outranksAll) return

  found.splice(found.indexOf(twins[0]!), 1, next)
  for (const twin of twins.slice(1)) found.splice(found.indexOf(twin), 1)
}

function collectIgnoredLines(source: string): Map<number, Set<string>> {
  const ignored = new Map<number, Set<string>>()
  const lines = source.split(/\r?\n/)

  lines.forEach((line, index) => {
    const directive = line.match(
      /(?:\/\/|\/\*+|\*|<!--|\{\/\*)\s*faircopy-ignore-(line|next-line)(?:\s+([\w-]+(?:\s*,\s*[\w-]+)*))?/,
    )
    if (!directive) return

    const targetLine = index + (directive[1] === 'next-line' ? 2 : 1)
    const rules = directive[2]?.split(',').map(rule => rule.trim()) ?? ['*']
    const existing = ignored.get(targetLine) ?? new Set<string>()
    rules.forEach(rule => existing.add(rule))
    ignored.set(targetLine, existing)
  })

  return ignored
}
