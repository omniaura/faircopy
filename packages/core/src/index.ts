export type {
  FaircopyConfig,
  FaircopyOverride,
  FaircopyOutputConfig,
  AgentCompactConfig,
  AgentCompactSnippetMode,
  AgentCompactRuleConfig,
  RuleConfig,
  Severity,
  Adapter,
  ExtractedText,
  OptionsSchema,
  Rule,
  RuleInput,
  Diagnostic,
  Suggestion,
} from './types.js'

export { CONFIG_FILENAMES, loadConfig, loadConfigFile, importFromConfig, ConfigError, defineConfig } from './config.js'
export type { LoadConfigResult } from './config.js'

export { createLineIndex } from './lines.js'
export type { LineIndex } from './lines.js'

export { matchesGlobs, resolveFiles } from './resolver.js'

export { lintFile, lintFileWithCoverage, parseSeverity } from './runner.js'
export type { ResolvedRule, FileCoverage, FileLintResult } from './runner.js'

export {
  buildAgentJsonPayload,
  collapseWhitespace,
  collectDiagnosticReportItems,
  formatAgentCompact,
  offsetToLineCol,
  truncate,
} from './reporting.js'
export type {
  AgentCompactFormatOptions,
  AgentJsonPayload,
  DiagnosticReportItem,
  ReportFileResult,
} from './reporting.js'
