# @faircopy/cli

The `faircopy` CLI binary.

## Install

```sh
npm i -D faircopy
```

## Commands

```
faircopy init                Write a config that fits this project
faircopy lint [files...]     Lint the files or the configured globs
faircopy rules               List every rule and how this project sets it (`--json`)
faircopy explain <rule>      Say what a rule wants and list its options
faircopy hook-stop           Claude Code Stop hook handler
faircopy --help
faircopy --version
```

## `faircopy lint` flags

| Flag | Default | Description |
|---|---|---|
| `--config <path>` | auto-detect | Explicit config file |
| `--format <name>` | `pretty` | `pretty` / `json` / `github` / `sarif` / `compact` / `agent-compact` |
| `--quiet` | false | Suppress warnings, only show errors |
| `--max-warnings <n>` | unset | Exit 1 if warnings exceed n |
| `--concurrency <n>` | cores, up to 8 | Threads to use when there is a lot to read |
| `--no-color` | auto | Disable ANSI colors |

## Setting up

`faircopy init` looks for `.astro`, `.tsx`, `.jsx`, `.md`, `.templ` and `.html`
files, writes a config that covers them, and prints the packages to install. It
never replaces a config that is already there.

Mistakes in a config are reported on stderr and don't stop the run: a rule or
option that doesn't exist (with the closest name that does), a severity other
than `off`, `warn` or `error`, an option of the wrong type (which is left out),
and a ruleset that can't be loaded.

## Exit codes

- `0` — clean
- `1` — errors found, or warnings exceeded `--max-warnings`
- `2` — unknown command, flag or rule
- `2` — configuration/coverage error: unsupported selected files, no matched files,
  or no extracted prose across the run

All lint formats report coverage on stderr, even with `--quiet`: selected and
inspected file counts, prose segments and UTF-16 character counts, unsupported
and empty file counts, and active resolved rule counts. A supported empty file
is named in a warning. JSON stdout remains a diagnostic array. Explicit file
arguments override config globs and resolve relative to the calling directory;
configured globs resolve relative to the loaded config. `--config` loads that
exact filename. See [blog copy coverage](../../docs/blog-copy.md) for adapters
and avoiding duplicate reports from source and generated content.

## Output formats

**`pretty`** — colored, caret-annotated diagnostics (default in TTY)

**`github`** — workflow commands that GitHub shows as annotations on the changed
lines. GitHub shows only the first ten warnings and ten errors of a step, so the
full list also goes to the step's summary page.

**`sarif`** — SARIF 2.1.0, for GitHub code scanning and editors that read it:

```yaml
- run: npx faircopy lint --format sarif > faircopy.sarif
  continue-on-error: true
- uses: github/codeql-action/upload-sarif@v4
  with:
    sarif_file: faircopy.sarif
```

**`json`** — JSON array of diagnostic objects. Each has `ruleId`, `severity`,
`message`, `help`, `filePath`, `startLine`, `startColumn`, `endLine`,
`endColumn`, `snippet` and `range` (UTF-16 offsets into the file)

**`compact`** — `path:line:col severity [ruleId] message`, one per line

**`agent-compact`** — grouped, token-efficient output for coding agents. It includes line/column ranges, messages, help text, and normalized span snippets by default.
