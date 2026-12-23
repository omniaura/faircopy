# @faircopy/core

Core engine for faircopy. Provides types, config loading, file resolution, and the rule runner. This package is for adapter and rule authors — most users should install `faircopy` instead.

## Install

```sh
npm i @faircopy/core
```

## Public API

### `loadConfig(cwd?)`

Finds and loads `faircopy.config.ts` (or `.js`, `.mjs`, `.cjs`) via `jiti`. Throws `ConfigError` if no config is found.

```ts
import { loadConfig } from '@faircopy/core'
const { config, configPath } = await loadConfig(process.cwd())
```

`loadConfigFile(filename)` loads an exact config path with imports resolved
relative to that file.

### `resolveFiles(config, cwd?)`

Resolves file globs from `config.files`, respecting `config.ignore` and `.gitignore`.

## Ignore comments

Suppress every rule for one source line with either directive:

```tsx
// faircopy-ignore-next-line
<p>Intentional copy that would otherwise be reported.</p>

<p>Intentional copy.</p> {/* faircopy-ignore-line */}
```

Add comma-separated rule IDs to suppress only those rules:

```tsx
// faircopy-ignore-next-line no-em-dash, no-weasel-words
<p>Intentional rule exceptions.</p>
```

The directives work with line, block, JSX, and HTML comment markers.

```ts
import { resolveFiles } from '@faircopy/core'
const files = await resolveFiles(config, cwd)
```

### `lintFile(filePath, source, adapters, rules)`

Runs a set of resolved rules against a single file using the appropriate adapter.

```ts
import { lintFile } from '@faircopy/core'
const diagnostics = await lintFile(filePath, source, adapters, resolvedRules)
```

### `lintFileWithCoverage(filePath, source, adapters, rules)`

Returns `{ diagnostics, coverage: { adapter, segments, characters } }` from one
extraction pass. `adapter: null` means the extension is unsupported. Zero
segments/characters means no nonblank prose was extracted. Character counts use
UTF-16 code units and include retained whitespace. `lintFile()` remains the
diagnostics-only API for existing callers; use the coverage API when a clean
result must also prove extraction scope.

### `parseSeverity(ruleConfig)`

Parses a `RuleConfig` value into `{ severity, options }`.

## Key types

```ts
interface FaircopyConfig { files, ignore?, adapters?, rulesets?, rules, overrides?, noGitignore?, concurrency? }
interface Adapter { name, extensions, extract(filePath, source) }
interface Rule<Opts> { id, description, check(input) }
interface Diagnostic { ruleId, severity, message, range, help?, suggest? }
interface ExtractedText { text, sourceMap, meta? }
```

See [types.ts](src/types.ts) for the full schema.

A `Rule` can carry `everyday`, a pattern (with the `g` flag) of phrases that
contain something it looks for and are fine, such as "learn more" for a rule
about comparatives. The runner leaves out a finding inside a longer everyday
phrase, and one inside any phrase in the rule's `allowedPhrases` option.

A `Rule` can also name its `subject`, the kind of problem it finds. When rules
with the same subject flag overlapping text, the runner reports it once: the
more severe finding, or the one from the rule that is listed first. The built-in
subjects are `filler`, `stock-phrase`, `inclusive-language` and
`sentence-length`.

## Agent Output

`@faircopy/core/reporting` exposes reusable formatters for CLI, docs, and integrations:

```ts
import { formatAgentCompact, buildAgentJsonPayload } from '@faircopy/core/reporting'
```

`formatAgentCompact()` prints grouped diagnostics for coding agents. Snippets are enabled by default, character byte ranges are disabled by default, and both can be configured globally or per rule through `output.agentCompact`.

```ts
export default defineConfig({
  output: {
    agentCompact: {
      snippets: 'all',
      snippetChars: 140,
      chars: false,
      rules: {
        'no-em-dash': { snippets: 'first' },
      },
    },
  },
})
```
