# faircopy

A copy linter for landing pages. Catches writing-quality bugs in the prose that ships inside your codebase: em-dashes, weasel words, and rhetorical scaffolding patterns.

Maintainers: see the [release and recovery guide](docs/releasing.md) for npm trusted publishing and partial-release recovery.

```
error[no-em-dash]: use a sentence break instead of an em-dash
  ┌─ src/pages/index.astro:12:38
  │
12 │   <p>Omni Aura builds the memory layer — the part that matters.</p>
  │                                          ^
  │
  = help: Split the sentence. Use a period, a semicolon, or a new sentence.
```

## Install

```sh
npm i -D faircopy @faircopy/astro @faircopy/markdown
```

## Configure

`npx faircopy init` writes a config that fits the files in your project. Or
write one by hand:

```ts
// faircopy.config.ts
import { defineConfig } from '@faircopy/config'
import { astro } from '@faircopy/astro'
import { markdown } from '@faircopy/markdown'

export default defineConfig({
  files: ['src/**/*.astro', 'src/content/blog/**/*.md'],
  adapters: [astro(), markdown()],
  rules: {
    'no-em-dash': 'error',
    'no-weasel-words': 'error',
    'no-rhetorical-scaffolding': 'error',
  },
})
```

### Allow a phrase

Every rule takes `allowedPhrases`. Nothing inside one of those phrases is
reported, whatever its letter case:

```ts
rules: {
  'no-superlative-claims': ['warn', { allowedPhrases: ['Best Buy', 'top secret'] }],
  'no-passive-voice': ['warn', { allowedPhrases: ['is licensed'] }],
}
```

Rules already leave out everyday phrases that only look like a problem, such as
"learn more", "just now", "how many" and "at the top". To skip a single line
instead, use an [ignore comment](packages/core#ignore-comments).

## Run

```sh
npx faircopy lint
```

Use `@faircopy/markdown` for authored blog prose and `@faircopy/html` for rendered
HTML. Choose one representation per generated article to avoid duplicate
findings, or check both when they are independently served/maintained surfaces.
See [blog copy integration and coverage](docs/blog-copy.md).

The CLI reports inspected files, prose segments, and characters on stderr.
Unsupported selected files and runs with no inspected prose exit 2.

### Reviewing drafts by writing context

The optional [`@faircopy/chat`](packages/chat/README.md) package reviews a
literal draft against a named writing context: `general` (the default, for
documents and website copy), `email` or `chat`. Each context maps to a preset
(`general-v1`, `email-v1`, `chat-v1`), and presets are plain data in one
registry inside the package, so a new preset is a data change rather than a new
package. `chat-v1` allows fragments, lowercase, emoji, contractions and optional
final periods while flagging em dashes and selected formal, assistant and sales
phrases; `general-v1` and `email-v1` accept formal wording, headings and domain
terms. The package exposes the compact Copy for LLM formatter through a bounded
JSON contract and a standalone embedded JavaScript bundle for runtimes such as
Go. It also ships a launchable `faircopy-chat-server` HTTP API with data-only
personal voice profiles; see the
[@faircopy/chat server guide](packages/chat/README.md#http-api-server).
Default marketing rules are unchanged.

### Go templ

Use `@faircopy/templ` to lint visible HTML text, prose attributes, and user-facing Go string literals in `.templ` files:

```sh
npm i -D faircopy @faircopy/templ
```

```ts
import { defineConfig } from '@faircopy/config'
import { templ } from '@faircopy/templ'

export default defineConfig({
  files: ['**/*.templ'],
  adapters: [templ()],
  rules: { 'no-em-dash': 'error' },
})
```

### Go error messages

Use `@faircopy/go` to lint static message arguments passed to configured Go functions:

```sh
npm i -D faircopy @faircopy/go
```

```ts
import { defineConfig } from '@faircopy/config'
import { go } from '@faircopy/go'

export default defineConfig({
  files: ['**/*.go'],
  adapters: [go({ calls: [{ name: 'NewFactory', argumentIndex: 1 }] })],
  rules: { 'no-em-dash': 'error' },
})
```

## CI

```yaml
- uses: actions/checkout@v4
- run: npm ci
- run: npx faircopy lint --format github
```

`--format github` shows findings as annotations on the changed lines, and lists
all of them on the step's summary page. `--format sarif` writes a file that
[GitHub code scanning](packages/cli#output-formats) can read.

## Claude Code plugin

Install the plugin to get a stop hook (blocks the turn if lint errors are found) and a skill (Claude runs faircopy automatically when editing marketing copy):

```
/plugin marketplace add github.com/omniaura/faircopy
/plugin install faircopy
```

## Rules

`npx faircopy rules` lists every rule and how your project sets it, and
`npx faircopy explain <rule>` says what a rule wants and lists its options.

`@faircopy/rules-default` is always loaded:

| Rule | Description |
|---|---|
| `no-em-dash` | Ban `—` in marketing copy |
| `no-weasel-words` | Ban `actually`, `truly`, `really`, `literally` |
| `no-rhetorical-scaffolding` | Ban `X is Y, not Z`, `Without X / With X`, and standalone `That distinction matters.` announcements |
| `no-filler-words` | Ban filler words, `just` unless you list others |
| `no-cliches` | Flag overused phrases |
| `no-redundant-phrases` | Flag wordy phrases such as `in order to` |
| `no-non-inclusive-language` | Flag non-inclusive terms and suggest neutral ones |
| `no-passive-voice` | Flag likely passive-voice constructions |
| `no-complex-sentences` | Flag sentences whose Flesch-Kincaid grade level exceeds a target |
| `no-repetitive-sentence-startings` | Flag consecutive sentences that start with the same word |

[`@faircopy/rules-nlp`](packages/rules-nlp) adds 29 that read grammar, such as
noun strings, vague claims and weak verbs:

```ts
export default defineConfig({
  rulesets: ['@faircopy/rules-nlp'],
  rules: {
    '*': 'warn',
    'no-em-dash': 'error',
    'no-adverb-overuse': 'off',
  },
})
```

See [`@faircopy/config`](packages/config) for turning on whole rulesets, setting
different rules for some files, and loading rules of your own.

## Packages

| Package | Purpose |
|---|---|
| [`faircopy`](packages/faircopy) | Meta-package — install this |
| [`@faircopy/cli`](packages/cli) | `faircopy` binary |
| [`@faircopy/core`](packages/core) | Engine: types, config loader, file resolver, rule runner |
| [`@faircopy/astro`](packages/astro) | Astro adapter |
| [`@faircopy/markdown`](packages/markdown) | Markdown prose adapter |
| [`@faircopy/html`](packages/html) | Rendered HTML prose adapter |
| [`@faircopy/go`](packages/go) | Go message adapter |
| [`@faircopy/templ`](packages/templ) | Go templ adapter |
| [`@faircopy/rules-default`](packages/rules-default) | Default ruleset |
| [`@faircopy/rules-nlp`](packages/rules-nlp) | Optional NLP-powered ruleset |
| [`@faircopy/config`](packages/config) | `defineConfig()` helper |
| [`@faircopy/plugin`](packages/plugin) | Claude Code plugin |

## License

MIT
