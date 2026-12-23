import { collectDiagnosticReportItems } from '@faircopy/core'
import type { ResolvedRule } from '@faircopy/core'
import type { FileResult } from '../commands/lint.js'
import { repositoryPath } from './github.js'

const LEVEL = { error: 'error', warn: 'warning', off: 'none' } as const

/** SARIF 2.1.0, which code scanning and many editors read. */
export function formatSarif(results: FileResult[], rules: ResolvedRule[], root: string, version: string): string {
  const ruleIds = [...new Set(rules.map(({ rule }) => rule.id))]
  const run = {
    tool: {
      driver: {
        name: 'Fair Copy',
        informationUri: 'https://faircopy.dev',
        semanticVersion: version,
        rules: ruleIds.map((id) => {
          const { rule, severity } = rules.find(resolved => resolved.rule.id === id)!
          return {
            id,
            shortDescription: { text: rule.description },
            fullDescription: { text: rule.description },
            help: { text: rule.help ?? rule.description },
            defaultConfiguration: { level: LEVEL[severity] },
          }
        }),
      },
    },
    columnKind: 'utf16CodeUnits',
    results: collectDiagnosticReportItems(results).map((item) => {
      const ruleIndex = ruleIds.indexOf(item.ruleId)
      return {
        ruleId: item.ruleId,
        ...(ruleIndex === -1 ? {} : { ruleIndex }),
        level: LEVEL[item.severity],
        message: { text: item.message },
        locations: [{
          physicalLocation: {
            artifactLocation: artifactLocation(repositoryPath(item.filePath ?? '', root)),
            region: {
              startLine: item.startLine,
              startColumn: item.startColumn,
              endLine: item.endLine,
              endColumn: item.endColumn + 1,
              snippet: { text: item.snippet },
            },
          },
        }],
      }
    }),
  }

  return JSON.stringify({
    $schema: 'https://json.schemastore.org/sarif-2.1.0.json',
    version: '2.1.0',
    runs: [run],
  }, null, 2)
}

function artifactLocation(file: string): { uri: string; uriBaseId?: string } {
  const uri = encodeURI(file).replace(/[#?]/g, encodeURIComponent)
  if (/^[a-z]:\//i.test(file)) return { uri: `file:///${uri}` }
  return file.startsWith('/') ? { uri: `file://${uri}` } : { uri, uriBaseId: '%SRCROOT%' }
}
