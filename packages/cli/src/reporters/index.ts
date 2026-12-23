import {
  collectDiagnosticReportItems,
  createLineIndex,
  formatAgentCompact,
} from '@faircopy/core'
import type { AgentCompactConfig, ResolvedRule } from '@faircopy/core'
import type { FileResult } from '../commands/lint.js'
import { formatGithub } from './github.js'
import { formatPretty } from './pretty.js'
import { formatSarif } from './sarif.js'

export const FORMATS = ['pretty', 'json', 'github', 'sarif', 'compact', 'agent-compact'] as const

export type Format = (typeof FORMATS)[number]

export interface ReportContext {
  rules: ResolvedRule[]
  /** The checkout's root, for formats that name files from it. */
  root: string
  version: string
  elapsedMs: number
  agentCompact?: AgentCompactConfig
}

export function isFormat(name: string): name is Format {
  return (FORMATS as readonly string[]).includes(name)
}

export function formatResults(format: Format, results: FileResult[], context: ReportContext): string {
  // Agent output groups by rule and prints each rule's help once.
  if (format === 'agent-compact') {
    return formatAgentCompact(results, { ...context.agentCompact, includeFile: true }) + '\n'
  }

  const ordered = inReadingOrder(results)
  switch (format) {
    case 'json': return formatJson(ordered)
    case 'github': return formatGithub(ordered, context.root)
    case 'sarif': return formatSarif(ordered, context.rules, context.root, context.version) + '\n'
    case 'compact': return formatCompact(ordered)
    case 'pretty': return formatPretty(ordered, context.elapsedMs) + '\n'
  }
}

/** Rules run one after another, so their findings start out grouped by rule. */
export function inReadingOrder(results: FileResult[]): FileResult[] {
  return results.map(result => ({
    ...result,
    diagnostics: [...result.diagnostics].sort((a, b) => a.range.start - b.range.start || a.range.end - b.range.end),
  }))
}

/** Lines and columns count from one, and an end column is the last character's. */
function formatJson(results: FileResult[]): string {
  return JSON.stringify(collectDiagnosticReportItems(results), null, 2) + '\n'
}

function formatCompact(results: FileResult[]): string {
  return results.flatMap(({ filePath, diagnostics, source }) => {
    const lines = createLineIndex(source)
    return diagnostics.map((d) => {
      const { line, col } = lines.at(d.range.start)
      return `${filePath}:${line}:${col} ${d.severity} [${d.ruleId}] ${d.message}\n`
    })
  }).join('')
}
