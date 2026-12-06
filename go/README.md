# github.com/omniaura/faircopy/go

Pure-Go port of Fair Copy with 1:1 parity against the JavaScript packages:
all 10 `@faircopy/rules-default` rules, all 29 `@faircopy/rules-nlp` rules (via
[`github.com/omniaura/compromise-go`](https://github.com/omniaura/compromise-go)),
all 7 adapters (`html`, `markdown`, `go`, `templ`, `react`, `solid`, `astro`),
`@faircopy/core` (`LintFileWithCoverage`, `faircopy-ignore-*` directives,
`FormatAgentCompactWithOptions`, `BuildAgentJSONPayload`), and `@faircopy/chat`
(the `general-v1`/`chat-v1`/`email-v1` presets, version 1 JSON contract, and
data-only voice profiles). No cgo.

## Usage

### Chat and context review (v1 JSON contract)

```go
import faircopy "github.com/omniaura/faircopy/go"

out := faircopy.ReviewTextJSON(`{"version":1,"text":"Furthermore, it's important to note…","context":"email"}`)
chat := faircopy.ReviewChatJSON(`{"version":1,"profile":"chat-v1","text":"…"}`)
catalog := faircopy.DescribePresetsJSON()

// Custom voice profile (same JSON schema as @faircopy/chat/server):
vp, err := faircopy.ParseVoiceProfile(voiceJSON)
customOut := faircopy.ReviewTextWithProfiles(reqJSON, vp)
```

### Linting files with all 39 rules and adapters

```go
adapters := []faircopy.Adapter{
	faircopy.HTMLAdapter(),
	faircopy.MarkdownAdapter(),
	faircopy.ReactAdapter(faircopy.JSXAdapterOptions{}),
	faircopy.SolidAdapter(faircopy.JSXAdapterOptions{}),
	faircopy.AstroAdapter(faircopy.AstroAdapterOptions{}),
	faircopy.TemplAdapter(faircopy.TemplAdapterOptions{}),
	faircopy.GoAdapter(faircopy.GoAdapterOptions{
		Calls: []faircopy.GoMessageCall{{Name: "NewFactory", ArgumentIndex: 1}},
	}),
}

var rules []faircopy.ResolvedRule
for _, r := range faircopy.AllRules() {
	rules = append(rules, faircopy.ResolvedRule{Rule: r, Severity: "warn"})
}

res, err := faircopy.LintFileWithCoverage("post.md", source, adapters, rules)
compact := faircopy.FormatAgentCompactWithOptions(
	[]faircopy.ReportFileResult{{FilePath: "post.md", Diagnostics: res.Diagnostics, Source: source}},
	faircopy.AgentCompactOptions{IncludeFile: true, Chars: true, Snippets: "all"},
)
```

### Structured preset linting

```go
fs, err := faircopy.Lint(text, "general-v1") // []faircopy.Finding, UTF-16 ranges; *faircopy.Failure on limits
faircopy.SortFindings(fs)
feedback := faircopy.FormatFeedback(text, fs)
summary := faircopy.Summary(fs, "general", "general-v1")
```

## Parity with JavaScript

`go test ./...` verifies two golden suites generated directly from the built JS packages:

1. **`TestParity` + `TestLintMatchesReviews`** (`testdata/golden.jsonl.gz`):
   11,163 calls against `@faircopy/chat`'s standalone bundle (`reviewTextJSON`,
   `reviewChatJSON`, `describePresetsJSON`) with 0 byte differences.
2. **`TestFullJSParity`** (`testdata/full-golden.jsonl.gz`):
   2,469 rule checks covering all 10 `@faircopy/rules-default` rules and all 29
   `@faircopy/rules-nlp` rules (default and custom options), all 7 adapters
   (exact extracted text and per-character UTF-16 `sourceMap`),
   `LintFileWithCoverage` + `faircopy-ignore-*` directives,
   `FormatAgentCompactWithOptions`, `BuildAgentJSONPayload`, and custom voice
   profiles, with 0 differences.

CI rebuilds all JS packages, regenerates both golden files fresh, and fails if
any rule, preset, adapter, or formatter diverges between JS and Go.

Regenerate the committed goldens after a JS change:

```sh
pnpm build
node go/tools/goldens.mjs packages/chat/dist/review.global.js go/testdata/corpus/*.txt | gzip -9 -n > go/testdata/golden.jsonl.gz
node go/tools/full-goldens.mjs | gzip -9 -n > go/testdata/full-golden.jsonl.gz
```

## Versioning

This is a Go module in a subdirectory, so its versions are tags of the form
`go/vX.Y.Z`. Until one exists, depend on a pseudo-version of a `main` commit.
