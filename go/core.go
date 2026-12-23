package faircopy

import (
	"path/filepath"
	"regexp"
	"strings"

	compromise "github.com/omniaura/compromise-go"
)

// Edit is a single UTF-16 range replacement suggested by a rule.
type Edit struct {
	Start       int    `json:"start"`
	End         int    `json:"end"`
	Replacement string `json:"replacement"`
}

// Suggestion is an optional structured fix attached to a Finding.
type Suggestion struct {
	Description string `json:"description"`
	Edits       []Edit `json:"edits"`
}

// RuleInput is the extracted prose segment handed to a Rule.
type RuleInput struct {
	Text      string
	SourceMap []int // UTF-16 source offset for each UTF-16 code unit in Text; nil means identity
	FilePath  string
	Options   any // typed options struct, map[string]any, or nil for defaults
	Meta      map[string]any
	// Doc is an optional pre-parsed compromise document for Text.
	// Callers running multiple NLP rules over the same segment can share one
	// parse; rules must never mutate Doc directly (use Detached()).
	Doc *compromise.Doc
}

// identitySourceMap returns [0, 1, ..., n-1].
func identitySourceMap(n int) []int {
	m := make([]int, n)
	for i := range m {
		m[i] = i
	}
	return m
}

func (in *RuleInput) mapRange(start, end int) (int, int, bool) {
	if end <= start || start < 0 {
		return 0, 0, false
	}
	if in.SourceMap == nil {
		return start, end, true
	}
	if start >= len(in.SourceMap) || end-1 >= len(in.SourceMap) {
		return 0, 0, false
	}
	return in.SourceMap[start], in.SourceMap[end-1] + 1, true
}

func (in *RuleInput) ensureDoc() *compromise.Doc {
	if in.Doc != nil {
		return in.Doc
	}
	in.Doc = compromise.New(in.Text)
	return in.Doc
}

// Rule is the Go equivalent of @faircopy/core's Rule interface.
type Rule interface {
	ID() string
	Description() string
	Help() string
	Check(input RuleInput) []Finding
}

// ResolvedRule binds a Rule to a configured severity ("off", "warn", "error")
// and optional rule options.
type ResolvedRule struct {
	Rule     Rule
	Severity string
	Options  any
}

// ExtractedText is one prose segment extracted from a source file by an Adapter.
type ExtractedText struct {
	Text      string
	SourceMap []int
	Meta      map[string]any
}

// Adapter extracts lintable prose segments from a source file.
type Adapter interface {
	Name() string
	Extensions() []string
	Extract(filePath, source string) ([]ExtractedText, error)
}

// FileCoverage reports what an adapter actually extracted from a file.
type FileCoverage struct {
	Adapter    string // "" means no adapter claimed the file
	Segments   int
	Characters int // UTF-16 code units in nonblank extracted prose
}

// FileLintResult combines diagnostics and coverage for one file.
type FileLintResult struct {
	Diagnostics []Finding
	Coverage    FileCoverage
}

// LintFile extracts prose from source using the first matching adapter and
// runs all enabled rules, honoring faircopy-ignore-line and
// faircopy-ignore-next-line directives.
func LintFile(filePath, source string, adapters []Adapter, rules []ResolvedRule) ([]Finding, error) {
	res, err := LintFileWithCoverage(filePath, source, adapters, rules)
	if err != nil {
		return nil, err
	}
	return res.Diagnostics, nil
}

// LintFileWithCoverage mirrors @faircopy/core's lintFileWithCoverage.
func LintFileWithCoverage(filePath, source string, adapters []Adapter, rules []ResolvedRule) (FileLintResult, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	var adapter Adapter
	for _, a := range adapters {
		for _, supported := range a.Extensions() {
			if supported == ext {
				adapter = a
				break
			}
		}
		if adapter != nil {
			break
		}
	}
	if adapter == nil {
		return FileLintResult{}, nil
	}

	rawExtractions, err := adapter.Extract(filePath, source)
	if err != nil {
		return FileLintResult{}, err
	}
	var extractions []ExtractedText
	chars := 0
	for _, seg := range rawExtractions {
		if strings.TrimFunc(seg.Text, isJSSpace) == "" {
			continue
		}
		extractions = append(extractions, seg)
		chars += utf16Len(seg.Text)
	}
	cov := FileCoverage{
		Adapter:    adapter.Name(),
		Segments:   len(extractions),
		Characters: chars,
	}

	ignoredLines := collectIgnoredLines(source)
	srcUnits := []rune(newJSText(source).units)
	var diagnostics []Finding

	for _, extraction := range extractions {
		var sharedDoc *compromise.Doc
		var found []foundBy
		for ruleIndex, rr := range rules {
			if rr.Severity == "off" || rr.Rule == nil {
				continue
			}
			in := RuleInput{
				Text:      extraction.Text,
				SourceMap: extraction.SourceMap,
				FilePath:  filePath,
				Options:   rr.Options,
				Meta:      extraction.Meta,
				Doc:       sharedDoc,
			}
			if _, ok := rr.Rule.(needsCompromiseDoc); ok {
				if sharedDoc == nil {
					sharedDoc = compromise.New(extraction.Text)
				}
				in.Doc = sharedDoc
			}
			results := withoutAllowed(rr.Rule.Check(in), in, rr.Rule)
			for _, diag := range results {
				line := lineAtUTF16Offset(srcUnits, diag.Start)
				if ignored := ignoredLines[line]; ignored != nil && (ignored["*"] || ignored[diag.RuleID]) {
					continue
				}
				diag.Severity = rr.Severity
				found = addOnce(found, foundBy{rule: ruleIndex, subject: subjectOf(rr.Rule), finding: diag})
			}
		}
		for _, f := range found {
			diagnostics = append(diagnostics, f.finding)
		}
	}

	return FileLintResult{Diagnostics: diagnostics, Coverage: cov}, nil
}

// foundBy is a finding, and the index and subject of the rule that reported it.
type foundBy struct {
	rule    int
	subject string
	finding Finding
}

// addOnce mirrors @faircopy/core's addOnce. When two rules share an id or
// a subject and flag overlapping text, the more severe finding is kept, and the
// rule configured first wins a tie.
func addOnce(found []foundBy, next foundBy) []foundBy {
	isTwin := func(f foundBy) bool {
		return f.rule != next.rule &&
			(f.finding.RuleID == next.finding.RuleID || (f.subject != "" && f.subject == next.subject)) &&
			f.finding.Start < next.finding.End &&
			next.finding.Start < f.finding.End
	}
	twins, outranksAll := 0, next.finding.Severity == "error"
	for _, f := range found {
		if isTwin(f) {
			twins++
			outranksAll = outranksAll && f.finding.Severity != "error"
		}
	}
	if twins == 0 {
		return append(found, next)
	}
	if !outranksAll {
		return found
	}
	kept := make([]foundBy, 0, len(found))
	placed := false
	for _, f := range found {
		if !isTwin(f) {
			kept = append(kept, f)
		} else if !placed {
			kept = append(kept, next)
			placed = true
		}
	}
	return kept
}

type needsCompromiseDoc interface {
	usesCompromise()
}

var reIgnoreDirective = regexp.MustCompile(`(?:\/\/|\/\*+|\*|<!--|\{\/\*)` + sp + `*faircopy-ignore-(line|next-line)(?:` + sp + `+([\w-]+(?:` + sp + `*,` + sp + `*[\w-]+)*))?`)

func collectIgnoredLines(source string) map[int]map[string]bool {
	ignored := map[int]map[string]bool{}
	lines := splitCRLF(source)
	for idx, line := range lines {
		m := reIgnoreDirective.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		targetLine := idx + 1
		if m[1] == "next-line" {
			targetLine = idx + 2
		}
		existing := ignored[targetLine]
		if existing == nil {
			existing = map[string]bool{}
			ignored[targetLine] = existing
		}
		if m[2] == "" {
			existing["*"] = true
		} else {
			for _, r := range strings.Split(m[2], ",") {
				existing[strings.TrimFunc(r, isJSSpace)] = true
			}
		}
	}
	return ignored
}

func splitCRLF(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			end := i
			if end > start && s[end-1] == '\r' {
				end--
			}
			lines = append(lines, s[start:end])
			start = i + 1
		}
	}
	lines = append(lines, s[start:])
	return lines
}

func lineAtUTF16Offset(units []rune, offset int) int {
	if offset > len(units) {
		offset = len(units)
	}
	line := 1
	for i := 0; i < offset; i++ {
		if units[i] == '\n' {
			line++
		}
	}
	return line
}
