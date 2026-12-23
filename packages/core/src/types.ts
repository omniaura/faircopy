export interface FaircopyConfig {
  /** Globs of files to lint. Relative to the config file location. */
  files: string[]
  /** Globs to skip. Merged with .gitignore by default. */
  ignore?: string[]
  /** Registered adapters, in priority order. */
  adapters?: Adapter[]
  /**
   * Rule packages to load so their rule IDs can be used bare. A path such as
   * `./copy-rules.mjs` is read from the config's folder.
   */
  rulesets?: string[]
  /**
   * Rule severity and options. Key is `<package>/<rule>` or bare `<rule>`.
   * `*` sets every loaded rule and `<package>/*` every rule of a package; a
   * rule named on its own wins over both.
   * Every rule takes `allowedPhrases`: nothing inside one of them is reported.
   */
  rules: Record<string, RuleConfig>
  /** Different rules for some of the files. A later entry wins. */
  overrides?: FaircopyOverride[]
  /** Disable .gitignore integration. Default false. */
  noGitignore?: boolean
  /**
   * How many threads the CLI may lint on. Defaults to the number of cores, up
   * to 8. Set 1 if a rule or adapter keeps something from one file to the next.
   */
  concurrency?: number
  /** Output formatter defaults. CLI flags may override the selected format. */
  output?: FaircopyOutputConfig
}

export interface FaircopyOverride {
  /** Globs relative to the config file location. A `!` glob takes files out. */
  files: string[]
  /** As the top-level `rules`. A bare severity keeps the options already set. */
  rules: Record<string, RuleConfig>
}

export type RuleConfig =
  | Severity
  | [Severity, Record<string, unknown>]

export interface FaircopyOutputConfig {
  agentCompact?: AgentCompactConfig
}

export interface AgentCompactConfig {
  /**
   * Controls diagnostic snippets in agent-compact output.
   * `all` is most useful for grep/edit loops; `first` is leaner for repeated hits.
   */
  snippets?: AgentCompactSnippetMode
  /** Include byte-offset character ranges. Default false. */
  chars?: boolean
  /** Maximum normalized snippet length. Default 140. */
  snippetChars?: number
  /** Per-rule overrides keyed by rule id. */
  rules?: Record<string, AgentCompactRuleConfig>
}

export type AgentCompactSnippetMode = 'none' | 'first' | 'all'

export interface AgentCompactRuleConfig {
  snippets?: AgentCompactSnippetMode
  chars?: boolean
  snippetChars?: number
}

export type Severity = 'off' | 'warn' | 'error'

export interface Adapter {
  readonly name: string
  /** File extensions this adapter handles, including the dot (e.g. ".astro"). */
  readonly extensions: string[]
  /**
   * Extract prose segments from a source file.
   * Each segment carries a per-character source map back to the original file.
   */
  extract(filePath: string, source: string): Promise<ExtractedText[]>
}

export interface ExtractedText {
  /** The prose itself, with original whitespace preserved. */
  text: string
  /**
   * For each UTF-16 code-unit index in `text`, the UTF-16 offset of that character
   * in the original source. Length must equal text.length.
   */
  sourceMap: number[]
  /** Free-form metadata the adapter wants to attach (e.g. element tag name). */
  meta?: Record<string, unknown>
}

/**
 * Structural type for rule options schemas.
 * Compatible with Zod schemas and anything with the same parse/safeParse shape.
 */
export interface OptionsSchema<Opts> {
  parse(data: unknown): Opts
  safeParse(data: unknown): { success: true; data: Opts } | { success: false; error: unknown }
}

export interface Rule<Opts = unknown> {
  readonly id: string
  readonly description: string
  /** Options schema — validated at config-load time. */
  readonly optionsSchema?: OptionsSchema<Opts>
  /**
   * What the rule uses for each option that isn't set. Name every option here:
   * the CLI takes one that isn't listed for a typing mistake, and reads what
   * kind of value an option takes from its default.
   */
  readonly defaults?: Opts
  /** Long help string, printed by `faircopy explain <rule-id>`. */
  readonly help?: string
  /**
   * Everyday phrases that contain something the rule looks for and are fine,
   * such as "learn more" for a rule about comparatives. The runner drops a
   * finding that sits inside a match. Needs the `g` flag.
   */
  readonly everyday?: RegExp
  /**
   * The kind of problem the rule finds, such as "filler". When rules with the
   * same subject flag overlapping text, the runner reports it once.
   */
  readonly subject?: string
  check(input: RuleInput<Opts>): Diagnostic[]
}

export interface RuleInput<Opts> {
  text: string
  sourceMap: number[]
  filePath: string
  options: Opts
  meta?: Record<string, unknown>
}

export interface Diagnostic {
  ruleId: string
  severity: Severity
  /** Short, imperative message. One line. */
  message: string
  /** UTF-16 code-unit range within the original source file. */
  range: { start: number; end: number }
  reason?: string
  help?: string
  suggest?: Suggestion
}

export interface Suggestion {
  description: string
  /** Non-overlapping edits to the original source, in order. */
  edits: { range: { start: number; end: number }; replacement: string }[]
}
