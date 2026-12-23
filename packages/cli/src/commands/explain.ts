import path from 'node:path'
import pc from 'picocolors'
import { CONFIG_FILENAMES, ConfigError, loadConfig, loadConfigFile } from '@faircopy/core'
import type { FaircopyConfig, ResolvedRule, Rule } from '@faircopy/core'
import { loadProject, unknownRule } from '../project.js'
import { getPackageNameForRule, getRuleName, loadRuleRegistries } from '../rule-loader.js'
import type { LoadedRegistry } from '../rule-loader.js'

const OPTIONAL_RULESETS = ['@faircopy/rules-nlp']

interface CatalogOptions {
  config?: string
  json?: boolean
}

interface CatalogEntry {
  packageName: string
  rule: Rule
  /** Whether the config loads the rule's ruleset. */
  loaded: boolean
  /** How the config sets the rule, or undefined when it is off. */
  setting?: ResolvedRule
}

/** `faircopy rules`: every rule there is, and how this project sets each. */
export async function runRules(options: CatalogOptions): Promise<void> {
  const { entries } = await loadCatalog(options.config)

  if (options.json) {
    const rows = entries.map(({ packageName, rule, setting }) => ({
      id: rule.id,
      package: packageName,
      description: rule.description,
      severity: setting?.severity ?? 'off',
      options: rule.defaults ?? {},
    }))
    process.stdout.write(JSON.stringify(rows, null, 2) + '\n')
    return
  }

  const width = Math.max(...entries.map(({ rule }) => rule.id.length))
  const lines: string[] = []
  let heading = ''
  for (const { packageName, rule, setting } of entries) {
    if (packageName !== heading) lines.push(...(heading ? [''] : []), pc.bold(packageName))
    heading = packageName
    lines.push(`  ${paintSeverity((setting?.severity ?? 'off').padEnd(5))} ${rule.id.padEnd(width)}  ${pc.dim(rule.description)}`)
  }
  lines.push('', 'Run `faircopy explain <rule>` to see what a rule wants and its options.')
  process.stdout.write(lines.join('\n') + '\n')
}

/** `faircopy explain <rule>`: what a rule wants, and how to set it. */
export async function runExplain(id: string, options: CatalogOptions): Promise<void> {
  const { entries, registries } = await loadCatalog(options.config)
  const packageName = getPackageNameForRule(id)
  const found = entries.filter(entry =>
    entry.rule.id === getRuleName(id) && (packageName === null || entry.packageName === packageName))

  if (found.length === 0) {
    process.stderr.write(`error: ${unknownRule(id, registries)}\nRun \`faircopy rules\` to list them all.\n`)
    process.exit(2)
    return
  }
  process.stdout.write(found.map(explain).join('\n') + '\n')
}

function explain({ packageName, rule, loaded, setting }: CatalogEntry): string {
  const lines = [pc.bold(rule.id) + pc.dim(`  ${packageName}`), '', rule.description]
  if (rule.help) lines.push('', rule.help)

  const defaults = Object.entries((rule.defaults ?? {}) as Record<string, unknown>)
  lines.push('', pc.bold('Options'))
  for (const [name, value] of defaults) lines.push(`  ${name}: ${summarize(value)}`)
  if (!defaults.some(([name]) => name === 'allowedPhrases')) lines.push('  allowedPhrases: []')

  lines.push('', pc.bold('In this project'))
  if (setting) {
    const options = Object.keys(setting.options).length > 0 ? ` with ${JSON.stringify(setting.options)}` : ''
    lines.push(`  ${paintSeverity(setting.severity)}${options}`)
  } else {
    lines.push('  off. To turn it on:', '')
    if (!loaded) lines.push(`    rulesets: ['${packageName}'],`)
    lines.push(`    rules: { '${rule.id}': 'warn' },`)
  }
  return lines.join('\n') + '\n'
}

/** A default as one line: short lists in full, long ones by their start. */
function summarize(value: unknown): string {
  if (value === undefined) return 'not set'
  if (!Array.isArray(value)) return JSON.stringify(value)
  const names = value.map(item => typeof item === 'string' ? item : firstText(item))
  const shown: string[] = []
  for (const name of names) {
    if (shown.join(', ').length + name.length > 90) break
    shown.push(name)
  }
  const rest = names.length - shown.length
  return `[${shown.join(', ')}${rest > 0 ? `, and ${rest} more` : ''}]`
}

function firstText(item: unknown): string {
  const text = Object.values(item ?? {}).find(value => typeof value === 'string')
  return typeof text === 'string' ? text : JSON.stringify(item)
}

function paintSeverity(severity: string): string {
  if (severity.startsWith('error')) return pc.red(severity)
  return severity.startsWith('warn') ? pc.yellow(severity) : pc.dim(severity)
}

async function loadCatalog(configPath: string | undefined): Promise<{ entries: CatalogEntry[]; registries: LoadedRegistry[] }> {
  const { config, path: from } = await loadConfigOrNone(configPath)
  const project = await loadProject(config, from)
  for (const problem of project.problems) process.stderr.write(`warn: ${problem}\n`)

  // Listed whether or not the config loads them, so people can find their rules.
  const optional = await loadRuleRegistries([], OPTIONAL_RULESETS)
  const registries = [...project.registries]
  for (const registry of optional) {
    if (!registries.some(({ packageName }) => packageName === registry.packageName)) registries.push(registry)
  }
  const entries = registries.flatMap(({ packageName, registry }) =>
    [...registry.values()].map(rule => ({
      packageName,
      rule,
      loaded: project.registries.some(({ registry: known }) => known === registry),
      setting: project.activeRules.find(active => active.rule === rule),
    })))
  return { entries, registries }
}

/** The project's config, or an empty one where there is none yet. */
async function loadConfigOrNone(configPath: string | undefined): Promise<{ config: FaircopyConfig; path: string }> {
  try {
    const loaded = configPath ? await loadConfigFile(configPath) : await loadConfig()
    return { config: loaded.config, path: loaded.configPath }
  } catch (error) {
    if (!(error instanceof ConfigError)) throw error
    if (!error.message.startsWith('No faircopy config found')) {
      process.stderr.write(`error: ${error.message}\n`)
      process.exit(2)
    }
    return { config: { files: [], rules: {} }, path: path.resolve(CONFIG_FILENAMES[0]!) }
  }
}
