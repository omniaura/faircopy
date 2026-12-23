# @faircopy/config

`defineConfig()` helper for `faircopy.config.ts`. An identity function with full TypeScript inference — no runtime effect beyond type-checking.

## Install

```sh
npm i -D @faircopy/config
```

## Usage

```ts
// faircopy.config.ts
import { defineConfig } from '@faircopy/config'
import { astro } from '@faircopy/astro'

export default defineConfig({
  files: ['src/**/*.astro'],
  ignore: ['src/content/blog/**'],
  adapters: [astro()],
  rulesets: ['@faircopy/rules-nlp'],
  rules: {
    'no-em-dash': 'error',
    'no-weasel-words': ['error', { words: ['actually', 'truly', 'really', 'literally'] }],
    'no-rhetorical-scaffolding': 'error',
    'no-passive-voice': 'warn',
  },
})
```

### Rules

A key in `rules` is one of:

| Key | Sets |
|---|---|
| `no-jargon` | That rule, in every loaded ruleset that has it |
| `@faircopy/rules-nlp/no-jargon` | That rule in one ruleset |
| `@faircopy/rules-nlp/*` | Every rule in one ruleset |
| `*` | Every rule in every loaded ruleset |

The more exact key wins, whatever the order: `{ '*': 'warn', 'no-cliches': 'off' }`
turns on everything but clichés.

### Rulesets

`rulesets` loads more rules. Each entry is a package name, or a path to a file
of your own that exports `ruleRegistry`, a `Map` of rules by ID. A path is
relative to the config file.

```ts
rulesets: ['@faircopy/rules-nlp', './copy-rules.ts'],
```

### Different rules for some files

```ts
rules: { '*': 'warn' },
overrides: [
  { files: ['docs'], rules: { 'no-passive-voice': 'off' } },
  { files: ['src/pages/legal/**'], rules: { '*': 'off', 'no-em-dash': 'error' } },
],
```

`files` takes a folder or globs relative to the config file, and `!` leaves
files out. Later overrides win. A severity on its own keeps the options that
the rule already had.

All public types from `@faircopy/core` are re-exported from this package.
