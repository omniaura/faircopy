package faircopy

import (
	"regexp"
	"strings"
)

// Port of packages/core/src/allowed.ts and of each rule's everyday phrases.

// everydayRule is a rule with everyday phrases that contain something it looks
// for and are fine, such as "learn more" for a rule about comparatives. It is
// the Go form of the `everyday` field of @faircopy/core's Rule.
type everydayRule interface {
	everyday() *regexp.Regexp
}

// everydayPattern compiles JavaScript alternatives with the flags `gi`.
func everydayPattern(alternatives ...string) *regexp.Regexp {
	return regexp.MustCompile(foldASCII(jsWhitespace(strings.Join(alternatives, "|"))))
}

// jsWhitespace spells out each `\s`, which in Go matches ASCII only.
func jsWhitespace(pattern string) string {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case c == '\\' && i+1 < len(pattern):
			i++
			switch {
			case pattern[i] != 's':
				b.WriteByte(c)
				b.WriteByte(pattern[i])
			case inClass:
				b.WriteString(jsSpace)
			default:
				b.WriteString(sp)
			}
			continue
		case c == '[':
			inClass = true
		case c == ']':
			inClass = false
		}
		b.WriteByte(c)
	}
	return b.String()
}

var everydaySuperlatives = everydayPattern(
	`\b(?:at|to|from|near|on|off)\s+(?:the\s+)?(?:very\s+)?top\s*(?:$|[.,;:!?)]|(?:of|and|or|in|for|with|when|if|so|to|until|while|as)\b)`,
	`\btop[\s-]+(?:\d+|left|right|center|corner|half|level|row|edge|bar|menu|nav|navigation|section|margin|padding|of\s+the)\b`,
	`\btop\s+to\s+bottom\b`,
	`\bbest[\s-]+(?:practices?|regards|wishes|efforts?|guess|before|case|of\s+luck)\b`,
	`\bat\s+best\b`,
	`\b(?:do|does|did|doing|try|tries|tried|trying)\s+(?:my|your|his|her|its|our|their)\s+best\b`,
	`\bleading\s+(?:to|up|into|zeros?|zeroes|spaces?|whitespace|digits?|dots?|slash|slashes|characters?|edge)\b`,
)

func (noSuperlativeClaimsRule) everyday() *regexp.Regexp { return everydaySuperlatives }

var everydayQuantifiers = everydayPattern(
	`\b(?:how|this|that|too|as|so|not)\s+many\b`,
	`\b(?:one|many)-to-many\b`,
	`\bmany-to-one\b`,
	`\bmultiple[\s-]+choice\b`,
)

func (noVagueQuantifiersRule) everyday() *regexp.Regexp { return everydayQuantifiers }

var everydayHedges = everydayPattern(
	`\b(?:what|which|this|that|one|any|each|every|the|same|another|some|other|new|different|right|wrong|no)\s+(?:kind|sort)\s+of\b`,
	`(?:^|[.!?]\s+)(?:kind|sort)\s+of\s+\w+`,
	`\brather\s+than\b`,
	`\bwould\s+rather\b`,
	`['’]d\s+rather\b`,
	`\bpretty[\s-]+print(?:s|ed|ing|er)?\b`,
)

func (noHedgeWordsRule) everyday() *regexp.Regexp { return everydayHedges }

var everydayFillers = everydayPattern(
	`\bjust\s+(?:now|once|yet|as|in\s+case|in\s+time)\b`,
	`\bnot\s+just\b`,
)

func (noFillerWordsRule) everyday() *regexp.Regexp { return everydayFillers }

var everydayComparatives = everydayPattern(
	`(?:\b\d[\d,.]*|\b(?:any|no|once|one|two|three|a\s+few|several|many))\s+(?:more|less)\b`,
	`\b[\w%]+\s+or\s+(?:more|less|fewer|higher|lower|greater|better|worse|bigger|smaller|faster|slower)\b`,
	`\b(?:show|see|view|load|read|learn|hear|find\s+out|ask\s+for|tell\s+\w+)\s+(?:more|less)\b`,
	`\bmore\s+(?:details?|info|information|about|actions)\b`,
	`\blower[\s-]+(?:case|left|right|bound|limit)\b`,
	`\bhigher[\s-]+(?:order|education)\b`,
)

func (noVagueComparativesRule) everyday() *regexp.Regexp { return everydayComparatives }

// allowedPhrasePattern matches a phrase in any letter case and across any run
// of whitespace, and only as whole words.
func allowedPhrasePattern(phrase string) *regexp.Regexp {
	phrase = strings.TrimFunc(phrase, isJSSpace)
	words := reJSWhitespace.ReplaceAllLiteralString(escapeRegexLiteral(phrase), sp+`+`)
	before, after := "", ""
	if isWordByte(phrase[0]) {
		before = `\b`
	}
	if isWordByte(phrase[len(phrase)-1]) {
		after = `\b`
	}
	return regexp.MustCompile(foldASCII(before + words + after))
}

func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// withoutAllowed drops the findings that sit inside a phrase the project
// allows, or inside a longer everyday phrase the rule knows is harmless.
func withoutAllowed(findings []Finding, in RuleInput, rule Rule) []Finding {
	if len(findings) == 0 {
		return findings
	}
	t := newJSText(in.Text)
	spansOf := func(re *regexp.Regexp) [][2]int {
		var spans [][2]int
		for _, m := range re.FindAllStringIndex(t.units, -1) {
			if start, end, ok := in.mapRange(t.unitOfUnitsByte(m[0]), t.unitOfUnitsByte(m[1])); ok {
				spans = append(spans, [2]int{start, end})
			}
		}
		return spans
	}
	var allowed, harmless [][2]int
	if o, ok := in.Options.(map[string]any); ok {
		phrases, _ := optStringSlice(o, "allowedPhrases")
		for _, phrase := range phrases {
			if strings.TrimFunc(phrase, isJSSpace) != "" {
				allowed = append(allowed, spansOf(allowedPhrasePattern(phrase))...)
			}
		}
	}
	if r, ok := rule.(everydayRule); ok {
		harmless = spansOf(r.everyday())
	}
	if len(allowed) == 0 && len(harmless) == 0 {
		return findings
	}
	var kept []Finding
	for _, f := range findings {
		excused := false
		for _, s := range allowed {
			excused = excused || s[0] <= f.Start && f.End <= s[1]
		}
		for _, s := range harmless {
			excused = excused || s[0] <= f.Start && f.End <= s[1] && s[1]-s[0] > f.End-f.Start
		}
		if !excused {
			kept = append(kept, f)
		}
	}
	return kept
}
