import { appendFile, readFile } from 'node:fs/promises'
import path from 'node:path'
import { performance } from 'node:perf_hooks'
import {
  loadConfig,
  loadConfigFile,
  resolveFiles,
  lintFileWithCoverage,
  parseSeverity,
  ConfigError,
} from '@faircopy/core'
import type { Diagnostic, FileCoverage, ResolvedRule } from '@faircopy/core'
import { formatGithubSummary, githubBlobUrl } from '../reporters/github.js'
import { FORMATS, formatResults, inReadingOrder, isFormat } from '../reporters/index.js'
import { loadRuleRegistries, resolveRuleInRegistries } from '../rule-loader.js'
import { version } from '../version.js'

export interface LintOptions {
  config?: string
  format?: string
  quiet?: boolean
  maxWarnings?: string | number
  color?: boolean
}

export interface FileResult {
  filePath: string
  diagnostics: Diagnostic[]
  source: string
  coverage: FileCoverage
}

export async function runLint(files: string[], options: LintOptions): Promise<void> {
  const cwd = process.cwd()
  const start = performance.now()

  const format = options.format ?? 'pretty'
  if (!isFormat(format)) {
    process.stderr.write(`error: unknown format "${format}"; use one of ${FORMATS.join(', ')}\n`)
    process.exit(2)
    return
  }
  const maxWarnings = options.maxWarnings === undefined ? Infinity : Number(options.maxWarnings)
  if (Number.isNaN(maxWarnings)) {
    process.stderr.write(`error: --max-warnings needs a number, not "${options.maxWarnings}"\n`)
    process.exit(2)
    return
  }

  let config: Awaited<ReturnType<typeof loadConfig>>['config']
  let configPath: string
  try {
    const loaded = options.config ? await loadConfigFile(options.config) : await loadConfig(cwd)
    config = loaded.config
    configPath = loaded.configPath
  } catch (err) {
    const msg = err instanceof ConfigError ? err.message : (err as Error).message
    process.stderr.write(`error: ${msg}\n`)
    process.exit(2)
    return
  }

  const filePaths = files.length > 0
    ? [...new Set(files.map(f => path.resolve(cwd, f)))]
    : await resolveFiles(config, path.dirname(configPath))

  const registries = await loadRuleRegistries(Object.keys(config.rules), config.rulesets)

  const resolvedRules: ResolvedRule[] = []
  for (const [ruleId, ruleConfig] of Object.entries(config.rules)) {
    const { severity, options: ruleOptions } = parseSeverity(ruleConfig)
    if (severity === 'off') continue
    const result = resolveRuleInRegistries(ruleId, registries)
    if (result.status === 'not-found') {
      process.stderr.write(`warn: unknown rule "${ruleId}" — skipped\n`)
      continue
    }
    if (result.status === 'ambiguous') {
      process.stderr.write(
        `warn: ambiguous rule "${ruleId}" found in ${result.packageNames.join(', ')} — use a package-qualified rule ID\n`
      )
      continue
    }
    resolvedRules.push({ rule: result.rule, severity, options: ruleOptions })
  }

  const adapters = config.adapters ?? []
  const results: FileResult[] = []
  let unsupported = 0

  for (const filePath of filePaths) {
    const source = await readFile(filePath, 'utf-8')
    const linted = await lintFileWithCoverage(filePath, source, adapters, resolvedRules)
    let diagnostics = linted.diagnostics
    if (!linted.coverage.adapter) {
      unsupported++
      process.stderr.write(`error: no adapter supports ${filePath}; register an adapter for ${path.extname(filePath) || '(no extension)'}\n`)
    } else if (linted.coverage.characters === 0) {
      process.stderr.write(`warn: no prose extracted from ${filePath} by ${linted.coverage.adapter}\n`)
    }
    if (options.quiet) {
      diagnostics = diagnostics.filter(d => d.severity === 'error')
    }
    results.push({ filePath, diagnostics, source, coverage: linted.coverage })
  }

  const inspected = results.filter(result => result.coverage.characters > 0).length
  const segments = results.reduce((sum, result) => sum + result.coverage.segments, 0)
  const characters = results.reduce((sum, result) => sum + result.coverage.characters, 0)
  const empty = results.length - unsupported - inspected
  // stderr keeps JSON diagnostics backwards compatible and compact/GitHub stdout
  // consumable. Every format, including --quiet, carries the same coverage proof.
  process.stderr.write(`faircopy coverage: matched=${filePaths.length} inspected=${inspected} segments=${segments} characters=${characters} unsupported=${unsupported} empty=${empty} rules=${resolvedRules.length}\n`)
  if (unsupported > 0 || inspected === 0) {
    if (inspected === 0) process.stderr.write('error: no prose inspected; check files, ignores, and registered adapters\n')
    process.exit(2)
    return
  }

  const root = process.env['GITHUB_WORKSPACE'] || cwd
  process.stdout.write(formatResults(format, results, {
    rules: resolvedRules,
    root,
    version,
    elapsedMs: Math.round(performance.now() - start),
    agentCompact: config.output?.agentCompact,
  }))
  const summaryPath = process.env['GITHUB_STEP_SUMMARY']
  if (format === 'github' && summaryPath) {
    const summary = formatGithubSummary(inReadingOrder(results), root, githubBlobUrl(process.env))
    // The page is a copy of what was printed, so losing it doesn't fail the run.
    await appendFile(summaryPath, summary).catch((error: Error) => {
      process.stderr.write(`warn: could not write the step summary: ${error.message}\n`)
    })
  }

  let errorCount = 0
  let warnCount = 0
  for (const { diagnostics } of results) {
    for (const d of diagnostics) {
      if (d.severity === 'error') errorCount++
      else if (d.severity === 'warn') warnCount++
    }
  }

  if (errorCount > 0 || warnCount > maxWarnings) {
    process.exit(1)
  }
}
