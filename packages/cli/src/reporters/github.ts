import path from 'node:path'
import { collectDiagnosticReportItems, truncate } from '@faircopy/core'
import type { DiagnosticReportItem } from '@faircopy/core'
import type { FileResult } from '../commands/lint.js'

/** GitHub rejects a step summary over 1 MiB, so stop well before it. */
const MAX_SUMMARY_BYTES = 900_000

/** Workflow commands that GitHub shows as annotations on the changed lines. */
export function formatGithub(results: FileResult[], root: string): string {
  return collectDiagnosticReportItems(results).map((item) => {
    const properties = [
      `file=${escapeProperty(repositoryPath(item.filePath ?? '', root))}`,
      `line=${item.startLine}`,
      `endLine=${item.endLine}`,
      `col=${item.startColumn}`,
      `endColumn=${item.endColumn + 1}`,
      `title=${escapeProperty(item.ruleId)}`,
    ]
    const level = item.severity === 'error' ? 'error' : 'warning'
    return `::${level} ${properties.join(',')}::${escapeData(item.message)}\n`
  }).join('')
}

/**
 * Every finding as Markdown for the step's summary page. GitHub shows only the
 * first ten warnings and ten errors of a step as annotations.
 */
export function formatGithubSummary(results: FileResult[], root: string, blobUrl?: string): string {
  const items = collectDiagnosticReportItems(results)
  if (items.length === 0) return '### Fair Copy\n\nNo issues found.\n'

  const errors = items.filter(item => item.severity === 'error').length
  const warnings = items.length - errors
  const files = new Set(items.map(item => item.filePath)).size
  const parts = [
    `### Fair Copy\n\n${count(errors, 'error')} and ${count(warnings, 'warning')} in ${count(files, 'file')}\n`,
  ]
  let size = Buffer.byteLength(parts[0]!)
  let shown = 0
  let heading = ''

  for (const item of items) {
    const file = repositoryPath(item.filePath ?? '', root)
    const row = summaryRow(item, file, blobUrl)
    const part = file === heading
      ? row
      : `\n**${escapeMarkdown(file)}**\n\n| Line | Severity | Text | Problem | Rule |\n|--:|---|---|---|---|\n${row}`
    size += Buffer.byteLength(part)
    if (size > MAX_SUMMARY_BYTES) break
    parts.push(part)
    heading = file
    shown += 1
  }
  if (shown < items.length) parts.push(`\nThe first ${shown} of ${items.length} are shown.\n`)

  return parts.join('')
}

/** Where a file's lines live on GitHub, from the variables Actions sets. */
export function githubBlobUrl(env: NodeJS.ProcessEnv): string | undefined {
  const { GITHUB_SERVER_URL: server, GITHUB_REPOSITORY: repository, GITHUB_SHA: sha } = env
  return server && repository && sha ? `${server}/${repository}/blob/${sha}` : undefined
}

function summaryRow(item: DiagnosticReportItem, file: string, blobUrl: string | undefined): string {
  // A file outside the checkout keeps its full path, on Windows C:/ and so on.
  const line = blobUrl && !/^(?:\/|[a-z]:\/)/i.test(file)
    ? `[${item.startLine}](${blobUrl}/${encodeURI(file).replace(/[()#?]/g, encodeURIComponent)}#L${item.startLine})`
    : String(item.startLine)
  const cells = [
    line,
    item.severity,
    escapeMarkdown(truncate(item.snippet, 100)),
    escapeMarkdown(item.message),
    `\`${item.ruleId}\``,
  ]
  return `| ${cells.join(' | ')} |\n`
}

/** The path from the root of the checkout, which is how GitHub names a file. */
export function repositoryPath(filePath: string, root: string): string {
  const relative = path.relative(root, filePath)
  const outside = relative.startsWith('..') || path.isAbsolute(relative)
  return (outside ? filePath : relative).split(path.sep).join('/')
}

function count(value: number, noun: string): string {
  return `${value} ${noun}${value === 1 ? '' : 's'}`
}

function escapeData(value: string): string {
  return value.replace(/%/g, '%25').replace(/\r/g, '%0D').replace(/\n/g, '%0A')
}

function escapeProperty(value: string): string {
  return escapeData(value).replace(/:/g, '%3A').replace(/,/g, '%2C')
}

function escapeMarkdown(value: string): string {
  return value.replace(/\s+/g, ' ').replace(/[\\`*_[\]<>|~#&@]/g, character => `&#${character.charCodeAt(0)};`)
}
