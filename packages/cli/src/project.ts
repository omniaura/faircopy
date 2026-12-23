import path from 'node:path'
import { importFromConfig, matchesGlobs, parseSeverity } from '@faircopy/core'
import type { FaircopyConfig, ResolvedRule, Rule, RuleConfig, Severity } from '@faircopy/core'
import { getPackageNameForRule, getRuleName, loadRuleRegistries } from './rule-loader.js'
import type { LoadedRegistry } from './rule-loader.js'
import { closest, didYouMean } from './similar.js'

/** Options the runner reads for every rule. */
const SHARED_OPTIONS = ['allowedPhrases']

/** A rule's setting, by its place in the loaded registries. */
type Settings = Map<Rule, { severity: Severity; options: Record<string, unknown> }>

export interface Project {
  registries: LoadedRegistry[]
  /** What is wrong with the config's rules, one sentence each. */
  problems: string[]
  /** The rules that apply to a file, with its overrides. */
  rulesFor(filePath: string): ResolvedRule[]
  /** Every rule that some file could be checked with. */
  activeRules: ResolvedRule[]
}

/** Load the config's rulesets and work out which rules each file gets. */
export async function loadProject(config: FaircopyConfig, configPath: string): Promise<Project> {
  const root = path.dirname(configPath)
  const problems: string[] = []
  const overrides = config.overrides ?? []
  const layers = [config.rules ?? {}, ...overrides.map(override => override.rules ?? {})]
  const registries = await loadRuleRegistries(
    layers.flatMap(layer => Object.keys(layer)).filter(id => id !== '*'),
    config.rulesets,
    {
      load: name => importFromConfig(name, configPath),
      onError: (name, reason) => problems.push(`could not load ruleset "${name}": ${reason}`),
    },
  )
  const parsed = layers.map(layer => readLayer(layer, registries, problems))

  const cache = new Map<string, ResolvedRule[]>()
  const rulesWith = (applied: number[]): ResolvedRule[] => {
    const key = applied.join()
    let rules = cache.get(key)
    if (!rules) {
      rules = merge([0, ...applied].map(index => parsed[index]!))
      cache.set(key, rules)
    }
    return rules
  }

  const active = new Map<Rule, ResolvedRule>()
  for (const applied of [[], ...overrides.map((_, index) => [index + 1])]) {
    for (const resolved of rulesWith(applied)) if (!active.has(resolved.rule)) active.set(resolved.rule, resolved)
  }

  return {
    registries,
    problems: [...new Set(problems)],
    activeRules: [...active.values()],
    rulesFor: filePath => rulesWith(overrides.flatMap((override, index) =>
      matchesGlobs(filePath, override.files, root) ? [index + 1] : [])),
  }
}

/** One `rules` object. The more exactly a key names a rule, the later it is read. */
function readLayer(
  layer: Record<string, RuleConfig>,
  registries: LoadedRegistry[],
  problems: string[],
): Map<Rule, RuleConfig> {
  const set = new Map<Rule, RuleConfig>()
  const byReach = Object.entries(layer).sort(([a], [b]) => reach(b) - reach(a))

  for (const [id, setting] of byReach) {
    const checked = checkSeverity(id, setting, problems)
    if (!checked) continue

    const packageName = getPackageNameForRule(id)
    const name = getRuleName(id)
    const searched = registries.filter(registry => packageName === null || registry.packageName === packageName)
    // A bare ID stands for that rule in every ruleset that has it.
    const rules = searched.flatMap(({ registry }) => {
      if (name === '*') return [...registry.values()]
      const rule = registry.get(name)
      return rule ? [rule] : []
    })
    if (rules.length === 0) {
      problems.push(unknownRule(id, registries))
      continue
    }
    const usable = checkOptions(id, name === '*' ? [] : rules, checked, problems)
    for (const rule of rules) set.set(rule, usable)
  }
  return set
}

function reach(id: string): number {
  if (id === '*') return 2
  return id.endsWith('/*') ? 1 : 0
}

export function unknownRule(id: string, registries: LoadedRegistry[]): string {
  const bare = registries.flatMap(({ registry }) => [...registry.keys()])
  const packageName = getPackageNameForRule(id)
  if (packageName !== null) {
    const match = closest(getRuleName(id), bare)
    const owner = registries.find(({ registry }) => match !== undefined && registry.has(match))
    return `unknown rule "${id}"${owner ? `; did you mean "${owner.packageName}/${match}"?` : ''}`
  }
  return `unknown rule "${id}"${didYouMean(id, bare)}`
}

function checkSeverity(id: string, setting: RuleConfig, problems: string[]): RuleConfig | null {
  const severity: unknown = Array.isArray(setting) ? setting[0] : setting
  if (severity === 'off' || severity === 'warn' || severity === 'error') return setting
  if (severity === 'warning') {
    problems.push(`rule "${id}" is set to "warning"; read as "warn"`)
    return Array.isArray(setting) ? ['warn', setting[1] ?? {}] : 'warn'
  }
  problems.push(`rule "${id}" is set to ${JSON.stringify(severity)}; use "off", "warn" or "error"`)
  return null
}

/**
 * The setting without options of the wrong type, which a rule would misread.
 * With no defaults to compare with, only the options every rule has are checked.
 */
function checkOptions(id: string, rules: Rule[], setting: RuleConfig, problems: string[]): RuleConfig {
  if (!Array.isArray(setting) || !isRecord(setting[1])) return setting
  const options = { ...setting[1] }
  // Two rulesets can give a rule of the same name different options.
  const defaults = rules.map(rule => rule.defaults).filter(isRecord)
  const known = new Set([...defaults.flatMap(Object.keys), ...SHARED_OPTIONS])

  for (const [name, value] of Object.entries(options)) {
    if (SHARED_OPTIONS.includes(name)) {
      if (value === undefined || Array.isArray(value) && value.every(entry => typeof entry === 'string')) continue
      problems.push(`option "${name}" of rule "${id}" should be a list of strings`)
      delete options[name]
      continue
    }
    if (defaults.length === 0) continue
    if (!known.has(name)) {
      problems.push(`rule "${id}" has no option "${name}"${didYouMean(name, known)}`)
      continue
    }
    const standard = defaults.find(entry => name in entry)?.[name]
    if (value === undefined || standard === undefined) continue
    const expected = kindOf(standard)
    if (kindOf(value) !== expected) {
      problems.push(`option "${name}" of rule "${id}" should be a ${expected}, not a ${kindOf(value)}`)
      delete options[name]
    }
  }
  return [setting[0], options]
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function kindOf(value: unknown): string {
  return Array.isArray(value) ? 'list' : typeof value
}

/** Later layers win. One that gives only a severity keeps the options. */
function merge(layers: Map<Rule, RuleConfig>[]): ResolvedRule[] {
  const settings: Settings = new Map()
  for (const layer of layers) {
    for (const [rule, setting] of layer) {
      const { severity, options } = parseSeverity(setting)
      settings.set(rule, {
        severity,
        options: Array.isArray(setting) ? options : settings.get(rule)?.options ?? {},
      })
    }
  }
  return [...settings]
    .filter(([, { severity }]) => severity !== 'off')
    .map(([rule, setting]) => ({ rule, ...setting }))
}
