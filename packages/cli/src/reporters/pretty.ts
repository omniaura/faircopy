import pc from 'picocolors'
import { createLineIndex } from '@faircopy/core'
import type { Diagnostic, LineIndex } from '@faircopy/core'
import type { FileResult } from '../commands/lint.js'

export function formatPretty(results: Omit<FileResult, 'coverage'>[], elapsedMs: number): string {
  const lines: string[] = []
  let errorCount = 0
  let warnCount = 0
  let filesWithIssues = 0

  for (const { filePath, diagnostics, source } of results) {
    if (diagnostics.length === 0) continue
    filesWithIssues++
    const lineIndex = createLineIndex(source)
    const sourceLines = source.split('\n')
    for (const diag of diagnostics) {
      if (diag.severity === 'error') errorCount++
      else if (diag.severity === 'warn') warnCount++
      lines.push(...renderDiagnostic(diag, filePath, sourceLines, lineIndex))
    }
  }

  lines.push(renderFooter(errorCount, warnCount, filesWithIssues, elapsedMs))
  return lines.join('\n')
}

function renderDiagnostic(diag: Diagnostic, filePath: string, sourceLines: string[], lineIndex: LineIndex): string[] {
  const lines: string[] = []
  const { line, col } = lineIndex.at(diag.range.start)
  const end = lineIndex.at(diag.range.end)
  const sourceLine = sourceLines[line - 1] ?? ''

  const color = diag.severity === 'error' ? pc.red : pc.yellow
  const label = diag.severity === 'error' ? 'error' : 'warn'
  const lineNumber = String(line).padStart(2)
  const gutter = ' '.repeat(lineNumber.length)

  lines.push(`${color(`${label}[${diag.ruleId}]`)}: ${pc.bold(diag.message)}`)
  lines.push(`${gutter} ${pc.cyan('┌─')} ${pc.dim(filePath)}:${line}:${col}`)
  lines.push(`${gutter} ${pc.cyan('│')}`)
  lines.push(`${lineNumber} ${pc.cyan('│')}   ${sourceLine}`)

  // Keep the line's tabs, so the marks sit under the text at any tab width.
  const indent = sourceLine.slice(0, col - 1).replace(/[^\t]/g, ' ')
  const lastCol = end.line === line ? end.col : sourceLine.length + 1
  lines.push(`${gutter} ${pc.cyan('│')}   ${indent}${color('^'.repeat(Math.max(1, lastCol - col)))}`)
  lines.push(`${gutter} ${pc.cyan('│')}`)

  if (diag.help) {
    lines.push(`${gutter} ${pc.cyan('=')} ${pc.dim('help:')} ${diag.help}`)
  }
  if (diag.suggest) {
    lines.push(`${gutter} ${pc.cyan('=')} ${pc.dim('suggestion:')} ${diag.suggest.description}`)
  }
  lines.push('')

  return lines
}

function renderFooter(errors: number, warns: number, files: number, ms: number): string {
  if (errors === 0 && warns === 0) {
    return pc.green(`✓ No issues found. (ran in ${ms}ms)`)
  }
  const parts: string[] = []
  if (errors > 0) parts.push(pc.red(`${errors} ${errors === 1 ? 'error' : 'errors'}`))
  if (warns > 0) parts.push(pc.yellow(`${warns} ${warns === 1 ? 'warning' : 'warnings'}`))
  const fileLabel = `${files} ${files === 1 ? 'file' : 'files'}`
  return `✖ ${parts.join(', ')} across ${fileLabel}. (ran in ${ms}ms)`
}
