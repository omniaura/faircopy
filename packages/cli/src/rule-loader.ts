import type { Rule } from '@faircopy/core'

const REGISTRY_EXPORT_NAME = 'ruleRegistry'

type RuleModule = {
  ruleRegistry?: Map<string, Rule>
}

export interface LoadedRegistry {
  packageName: string
  registry: Map<string, Rule>
}

export type RuleLookupResult =
  | { status: 'found'; rule: Rule }
  | { status: 'not-found' }
  | { status: 'ambiguous'; packageNames: string[] }

export interface LoadRegistriesOptions {
  /** How to import a ruleset that this package can't find itself. */
  load?: (packageName: string) => Promise<unknown>
  /** Told about each ruleset that could not be loaded. */
  onError?: (packageName: string, reason: string) => void
}

export async function loadRuleRegistries(
  ruleIds: string[],
  rulesets: string[] = [],
  options: LoadRegistriesOptions = {},
): Promise<LoadedRegistry[]> {
  const packageNames = getRulePackageNames(ruleIds, rulesets)
  const registries = await Promise.all(packageNames.map(name => loadRegistry(name, options)))
  return registries.filter((registry): registry is LoadedRegistry => registry !== null)
}

function getRulePackageNames(ruleIds: string[], rulesets: string[]): string[] {
  const packageNames = new Set<string>(['@faircopy/rules-default'])

  for (const ruleset of rulesets) {
    packageNames.add(ruleset)
  }

  for (const ruleId of ruleIds) {
    const packageName = getPackageNameForRule(ruleId)
    if (packageName) {
      packageNames.add(packageName)
    }
  }

  return [...packageNames]
}

export function getPackageNameForRule(ruleId: string): string | null {
  if (!ruleId.includes('/')) return null

  const slashIndex = ruleId.lastIndexOf('/')
  if (slashIndex <= 0) return null

  return ruleId.slice(0, slashIndex)
}

export function getRuleName(ruleId: string): string {
  const slashIndex = ruleId.lastIndexOf('/')
  return slashIndex === -1 ? ruleId : ruleId.slice(slashIndex + 1)
}

async function loadRegistry(packageName: string, options: LoadRegistriesOptions): Promise<LoadedRegistry | null> {
  let mod: RuleModule
  try {
    mod = await importRuleset(packageName, options.load) as RuleModule
  } catch (error) {
    // A file can throw anything, not only an Error.
    const reason = error instanceof Error ? error.message : String(error)
    options.onError?.(packageName, reason.split('\n')[0]!)
    return null
  }

  if (!(mod[REGISTRY_EXPORT_NAME] instanceof Map)) {
    options.onError?.(packageName, `it has no "${REGISTRY_EXPORT_NAME}" export`)
    return null
  }
  return { packageName, registry: mod[REGISTRY_EXPORT_NAME] }
}

async function importRuleset(packageName: string, load: LoadRegistriesOptions['load']): Promise<unknown> {
  // A relative path means nothing here, only from the config that names it.
  if (load && packageName.startsWith('.')) return load(packageName)
  try {
    return await import(packageName)
  } catch (error) {
    if (!load) throw error
    return load(packageName)
  }
}

export function findRuleInRegistries(ruleId: string, registries: LoadedRegistry[]): Rule | null {
  const result = resolveRuleInRegistries(ruleId, registries)
  return result.status === 'found' ? result.rule : null
}

export function resolveRuleInRegistries(ruleId: string, registries: LoadedRegistry[]): RuleLookupResult {
  const packageName = getPackageNameForRule(ruleId)
  const ruleName = getRuleName(ruleId)

  if (packageName === null) {
    const matches = registries.flatMap(({ packageName: registryPackageName, registry }) => {
      const rule = registry.get(ruleName)
      return rule ? [{ packageName: registryPackageName, rule }] : []
    })

    if (matches.length === 0) return { status: 'not-found' }
    if (matches.length > 1) {
      return {
        status: 'ambiguous',
        packageNames: matches.map(match => match.packageName),
      }
    }

    return { status: 'found', rule: matches[0]!.rule }
  }

  for (const { packageName: registryPackageName, registry } of registries) {
    if (registryPackageName !== packageName) continue

    const rule = registry.get(ruleName)
    if (rule) return { status: 'found', rule }
  }

  return { status: 'not-found' }
}
