package faircopy

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Port of all 10 rules in packages/rules-default/src/.

// --- shared helpers for JS regex semantics over UTF-16 ----------------------

func (t *jsText) sliceUnits(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > t.n {
		end = t.n
	}
	if end <= start {
		return ""
	}
	return fromUnits(t.units[t.uByteAt[start]:t.uByteAt[end]])
}

func isASCIIWord(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}

func escapeRegexLiteral(s string) string {
	return reRegexSpecial.ReplaceAllString(s, `\$0`)
}

// jsLowerASCII matches ASCII case folding used for case-insensitive lookups in JS rules.
func jsLower(s string) string { return strings.ToLower(s) }

func jsRound1(x float64) float64 {
	return math.Floor(x*10+0.5) / 10
}

// matchWordBoundedASCII mirrors new RegExp(`(?<!\w)${escaped}(?!\w)`, 'gi') over UTF-16 units.
func matchNoWordLookaround(t *jsText, pattern string) [][2]int {
	re := regexp.MustCompile(foldASCII(pattern))
	units := []rune(t.units)
	var out [][2]int
	for pos := 0; pos < len(units); {
		bytePos := t.uByteAt[pos]
		loc := re.FindStringIndex(t.units[bytePos:])
		if loc == nil {
			break
		}
		start := t.unitOfUnitsByte(bytePos + loc[0])
		end := t.unitOfUnitsByte(bytePos + loc[1])
		if (start > 0 && isASCIIWord(units[start-1])) || (end < len(units) && isASCIIWord(units[end])) {
			pos = start + 1
			continue
		}
		out = append(out, [2]int{start, end})
		if end == start {
			pos = start + 1
		} else {
			pos = end
		}
	}
	return out
}

// option helpers for map[string]any interoperability
func optStringSlice(m map[string]any, key string) ([]string, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return nil, false
	}
	switch x := v.(type) {
	case []string:
		return x, true
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out, true
	}
	return nil, false
}

func optFloat(m map[string]any, key string) (float64, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}

func optInt(m map[string]any, key string) (int, bool) {
	if f, ok := optFloat(m, key); ok {
		return int(f), true
	}
	return 0, false
}

func optBool(m map[string]any, key string) (bool, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

// --- 1. no-em-dash ----------------------------------------------------------

// NoEmDashOptions configures the no-em-dash rule.
type NoEmDashOptions struct {
	FlagEnDash       bool
	FlagDoubleHyphen bool
}

type noEmDashRule struct{}

func (noEmDashRule) ID() string          { return "no-em-dash" }
func (noEmDashRule) Description() string { return "Ban the em-dash character in marketing copy" }
func (noEmDashRule) Help() string        { return emDashHelp }
func (noEmDashRule) Check(in RuleInput) []Finding {
	flagEnDash, flagDoubleHyphen := false, false
	switch o := in.Options.(type) {
	case NoEmDashOptions:
		flagEnDash = o.FlagEnDash
		flagDoubleHyphen = o.FlagDoubleHyphen
	case *NoEmDashOptions:
		if o != nil {
			flagEnDash = o.FlagEnDash
			flagDoubleHyphen = o.FlagDoubleHyphen
		}
	case map[string]any:
		flagEnDash, _ = optBool(o, "flagEnDash")
		flagDoubleHyphen, _ = optBool(o, "flagDoubleHyphen")
	}
	if isLoneDash(in.Text) {
		return nil
	}
	t := newJSText(in.Text)
	var out []Finding
	add := func(u, width int, message string) {
		start, end, ok := in.mapRange(u, u+width)
		if !ok {
			return
		}
		out = append(out, Finding{
			RuleID:   "no-em-dash",
			Severity: "error",
			Message:  message,
			Help:     emDashHelp,
			Start:    start,
			End:      end,
		})
	}
	for i, r := range t.s {
		if r == '—' {
			add(t.unitAt[i], 1, "use a sentence break instead of an em-dash")
		}
	}
	if flagEnDash {
		for i, r := range t.s {
			if r == '–' {
				add(t.unitAt[i], 1, "use a hyphen instead of an en-dash")
			}
		}
	}
	if flagDoubleHyphen {
		for i := 0; i+1 < len(t.s); {
			if t.s[i] == '-' && t.s[i+1] == '-' {
				add(t.unitAt[i], 2, "use a sentence break instead of --")
				i += 2
			} else {
				i++
			}
		}
	}
	return out
}

// --- 2. no-weasel-words -----------------------------------------------------

// NoWeaselWordsOptions configures the no-weasel-words rule.
type NoWeaselWordsOptions struct {
	Words []string
}

var defaultWeaselWords = []string{"actually", "truly", "really", "literally"}

const weaselWordsHelp = `Reinforcement adverbs defend a claim instead of making it. ` +
	`Delete the word. If the sentence no longer reads right, ` +
	`the original claim was the problem — rewrite it, don't prop it up.`

type noWeaselWordsRule struct{}

func (noWeaselWordsRule) ID() string { return "no-weasel-words" }
func (noWeaselWordsRule) Description() string {
	return "Ban reinforcement adverbs that protest too much"
}
func (noWeaselWordsRule) Help() string { return weaselWordsHelp }
func (noWeaselWordsRule) Check(in RuleInput) []Finding {
	words := defaultWeaselWords
	switch o := in.Options.(type) {
	case NoWeaselWordsOptions:
		if len(o.Words) > 0 {
			words = o.Words
		}
	case *NoWeaselWordsOptions:
		if o != nil && len(o.Words) > 0 {
			words = o.Words
		}
	case map[string]any:
		if ws, ok := optStringSlice(o, "words"); ok && len(ws) > 0 {
			words = ws
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, w := range words {
		re := regexp.MustCompile(foldASCII(`\b` + w + `\b`))
		for _, m := range execAll(t, re) {
			start, end, ok := in.mapRange(m[0], m[1])
			if !ok {
				continue
			}
			matched := t.sliceUnits(m[0], m[1])
			out = append(out, Finding{
				RuleID:   "no-weasel-words",
				Severity: "error",
				Message:  fmt.Sprintf(`remove "%s" — it weakens the claim`, jsLower(matched)),
				Help:     weaselWordsHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return out
}

// --- 3. no-filler-words -----------------------------------------------------

// NoFillerWordsOptions configures the no-filler-words rule.
type NoFillerWordsOptions struct {
	Words []string
}

var defaultFillerWords = []string{"just"}

const fillerWordsHelp = `Filler words like "just" dilute your claim. ` +
	`Remove the word; if the sentence then feels too blunt, ` +
	`rewrite the surrounding copy instead of softening it.`

type noFillerWordsRule struct{}

func (noFillerWordsRule) ID() string { return "no-filler-words" }
func (noFillerWordsRule) Description() string {
	return "Ban filler words that pad out a sentence without adding meaning"
}
func (noFillerWordsRule) Help() string { return fillerWordsHelp }
func (noFillerWordsRule) Check(in RuleInput) []Finding {
	words := defaultFillerWords
	switch o := in.Options.(type) {
	case NoFillerWordsOptions:
		if len(o.Words) > 0 {
			words = o.Words
		}
	case *NoFillerWordsOptions:
		if o != nil && len(o.Words) > 0 {
			words = o.Words
		}
	case map[string]any:
		if ws, ok := optStringSlice(o, "words"); ok && len(ws) > 0 {
			words = ws
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, w := range words {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(w) + `\b`))
		for _, m := range execAll(t, re) {
			start, end, ok := in.mapRange(m[0], m[1])
			if !ok {
				continue
			}
			matched := t.sliceUnits(m[0], m[1])
			out = append(out, Finding{
				RuleID:   "no-filler-words",
				Severity: "error",
				Message:  fmt.Sprintf(`remove "%s" — it's filler`, jsLower(matched)),
				Help:     fillerWordsHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return out
}

// --- 4. no-rhetorical-scaffolding -------------------------------------------

// NoRhetoricalScaffoldingOptions configures the no-rhetorical-scaffolding rule.
type NoRhetoricalScaffoldingOptions struct {
	AllowIsNotConstruction       bool
	AllowWithoutWithConstruction bool
	AllowImportanceAnnouncements bool
	ExtraPatterns                []string
}

type noRhetoricalScaffoldingRule struct{}

func (noRhetoricalScaffoldingRule) ID() string { return "no-rhetorical-scaffolding" }
func (noRhetoricalScaffoldingRule) Description() string {
	return `Ban formulaic "X is Y, not Z", "Without X / With X" and standalone importance announcements`
}
func (noRhetoricalScaffoldingRule) Help() string { return scaffoldingHelp }
func (noRhetoricalScaffoldingRule) Check(in RuleInput) []Finding {
	var opts NoRhetoricalScaffoldingOptions
	switch o := in.Options.(type) {
	case NoRhetoricalScaffoldingOptions:
		opts = o
	case *NoRhetoricalScaffoldingOptions:
		if o != nil {
			opts = *o
		}
	case map[string]any:
		if b, ok := optBool(o, "allowIsNotConstruction"); ok {
			opts.AllowIsNotConstruction = b
		}
		if b, ok := optBool(o, "allowWithoutWithConstruction"); ok {
			opts.AllowWithoutWithConstruction = b
		}
		if b, ok := optBool(o, "allowImportanceAnnouncements"); ok {
			opts.AllowImportanceAnnouncements = b
		}
		if ps, ok := optStringSlice(o, "extraPatterns"); ok {
			opts.ExtraPatterns = ps
		}
	}
	t := newJSText(in.Text)
	var out []Finding

	if !opts.AllowIsNotConstruction {
		for _, m := range execAll(t, reIsNot) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-rhetorical-scaffolding",
					Severity: "error",
					Message:  `avoid "X is Y, not Z" — state the claim directly`,
					Help:     scaffoldingHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	if !opts.AllowWithoutWithConstruction {
		for _, m := range execAll(t, reWithoutWith) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-rhetorical-scaffolding",
					Severity: "error",
					Message:  `avoid "Without X / With X" — drop the setup and make the claim`,
					Help:     scaffoldingHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	if !opts.AllowImportanceAnnouncements {
		units := []rune(t.units)
		for pos := 0; pos < len(units); {
			re := reImportance
			if pos == 0 {
				re = reImportanceAt0
			}
			bytePos := t.uByteAt[pos]
			loc := re.FindStringSubmatchIndex(t.units[bytePos:])
			if loc == nil {
				break
			}
			start := t.unitOfUnitsByte(bytePos + loc[0])
			end := t.unitOfUnitsByte(bytePos + loc[1])
			phraseStart := t.unitOfUnitsByte(bytePos + loc[2])
			punct := 0
			for end+punct < len(units) && strings.ContainsRune(".!?", units[end+punct]) {
				punct++
			}
			okLook := punct > 0
			if !okLook {
				okLook = true
				for _, r := range units[end:] {
					if !isJSSpace(r) {
						okLook = false
						break
					}
				}
			}
			if !okLook {
				pos = start + 1
				continue
			}
			phrase := t.sliceUnits(phraseStart, end)
			if s, e, ok := in.mapRange(phraseStart, end+punct); ok {
				out = append(out, Finding{
					RuleID:   "no-rhetorical-scaffolding",
					Severity: "error",
					Message:  fmt.Sprintf(`avoid "%s" — state the point directly`, phrase),
					Help:     scaffoldingHelp,
					Start:    s,
					End:      e,
				})
			}
			pos = end
			if end == start {
				pos++
			}
		}
	}
	for _, pat := range opts.ExtraPatterns {
		re, err := regexp.Compile(foldASCII(pat))
		if err != nil {
			continue
		}
		for _, m := range execAll(t, re) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-rhetorical-scaffolding",
					Severity: "error",
					Message:  "banned rhetorical pattern",
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return out
}

// --- 5. no-cliches ----------------------------------------------------------

// ClichePhrase is a clichéd phrase and its suggested replacements.
type ClichePhrase struct {
	Phrase       string
	Alternatives []string
}

// NoClichesOptions configures the no-cliches rule.
type NoClichesOptions struct {
	Phrases []ClichePhrase
	Allow   []string
}

var defaultClichePhrases = []ClichePhrase{
	{Phrase: "world-class", Alternatives: []string{"top-tier", "exceptional", "outstanding"}},
	{Phrase: "best-in-class", Alternatives: []string{"leading", "top-performing", "category-leading"}},
	{Phrase: "cutting-edge", Alternatives: []string{"advanced", "modern", "latest"}},
	{Phrase: "state-of-the-art", Alternatives: []string{"advanced", "modern", "sophisticated"}},
	{Phrase: "game changer", Alternatives: []string{"breakthrough", "transformation", "major advance"}},
	{Phrase: "game-changing", Alternatives: []string{"transformative", "breakthrough", "revolutionary"}},
	{Phrase: "think outside the box", Alternatives: []string{"be creative", "innovate", "find a new approach"}},
	{Phrase: "at the end of the day", Alternatives: []string{"ultimately", "finally", "in summary"}},
	{Phrase: "low-hanging fruit", Alternatives: []string{"easy wins", "quick opportunities", "simple targets"}},
	{Phrase: "move the needle", Alternatives: []string{"make a measurable difference", "drive results", "create impact"}},
	{Phrase: "circle back", Alternatives: []string{"follow up", "reconnect", "return to this"}},
	{Phrase: "give 110%", Alternatives: []string{"do your best", "make a full effort", "go all in"}},
	{Phrase: "hit the ground running", Alternatives: []string{"start quickly", "get started immediately", "begin effectively"}},
	{Phrase: "boil the ocean", Alternatives: []string{"take on too much", "overcomplicate", "lose focus"}},
	{Phrase: "paradigm shift", Alternatives: []string{"fundamental change", "new approach", "transformation"}},
	{Phrase: "next level", Alternatives: []string{"advanced", "improved", "elevated"}},
	{Phrase: "seamless", Alternatives: []string{"smooth", "effortless", "frictionless"}},
	{Phrase: "robust", Alternatives: []string{"strong", "resilient", "reliable"}},
	{Phrase: "leverage", Alternatives: []string{"use", "take advantage of", "utilize"}},
	{Phrase: "synergy", Alternatives: []string{"collaboration", "combined effect", "partnership"}},
}

const clichesHelp = `Clichés and overused phrases make copy feel generic and forgettable. ` +
	`Replace them with specific, concrete language that reflects your actual product or idea.`

type noClichesRule struct{}

func (noClichesRule) ID() string { return "no-cliches" }
func (noClichesRule) Description() string {
	return "Flag overused or clichéd phrases and suggest fresher alternatives"
}
func (noClichesRule) Help() string { return clichesHelp }
func (noClichesRule) Check(in RuleInput) []Finding {
	phrases := defaultClichePhrases
	var allow []string
	switch o := in.Options.(type) {
	case NoClichesOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
		allow = o.Allow
	case *NoClichesOptions:
		if o != nil {
			if len(o.Phrases) > 0 {
				phrases = o.Phrases
			}
			allow = o.Allow
		}
	case map[string]any:
		if a, ok := optStringSlice(o, "allow"); ok {
			allow = a
		}
		if raw, ok := o["phrases"].([]any); ok && len(raw) > 0 {
			var parsed []ClichePhrase
			for _, it := range raw {
				if m, ok := it.(map[string]any); ok {
					p, _ := m["phrase"].(string)
					alts, _ := optStringSlice(m, "alternatives")
					parsed = append(parsed, ClichePhrase{Phrase: p, Alternatives: alts})
				}
			}
			if len(parsed) > 0 {
				phrases = parsed
			}
		}
	}
	allowed := map[string]bool{}
	for _, a := range allow {
		allowed[jsLower(a)] = true
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, item := range phrases {
		if allowed[jsLower(item.Phrase)] {
			continue
		}
		suggestion := strings.Join(item.Alternatives, ", ")
		for _, m := range matchNoWordLookaround(t, escapeRegexLiteral(item.Phrase)) {
			start, end, ok := in.mapRange(m[0], m[1])
			if !ok {
				continue
			}
			matched := t.sliceUnits(m[0], m[1])
			out = append(out, Finding{
				RuleID:   "no-cliches",
				Severity: "warn",
				Message:  fmt.Sprintf(`replace "%s" with a fresher alternative such as "%s"`, matched, suggestion),
				Help:     clichesHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return out
}

// --- 6. no-non-inclusive-language -------------------------------------------

// NonInclusiveTerm is a term to flag with neutral alternatives.
type NonInclusiveTerm struct {
	Term         string
	Alternatives []string
	Exact        bool
}

// NoNonInclusiveLanguageOptions configures no-non-inclusive-language (default and NLP).
type NoNonInclusiveLanguageOptions struct {
	Terms        []NonInclusiveTerm
	AllowedTerms []string
}

var defaultNonInclusiveTerms = []NonInclusiveTerm{
	{Term: "guys", Alternatives: []string{"everyone", "team", "folks"}},
	{Term: "manpower", Alternatives: []string{"workforce", "staffing", "personnel"}},
	{Term: "whitelist", Alternatives: []string{"allowlist"}},
	{Term: "blacklist", Alternatives: []string{"denylist", "blocklist"}},
	{Term: "master", Alternatives: []string{"primary", "main", "leader"}},
	{Term: "slave", Alternatives: []string{"secondary", "replica", "follower"}},
	{Term: "crazy", Alternatives: []string{"unexpected", "intense", "extreme"}},
	{Term: "insane", Alternatives: []string{"extreme", "unbelievable", "remarkable"}},
	{Term: "dumb", Alternatives: []string{"unhelpful", "poor", "uninformed"}},
	{Term: "lame", Alternatives: []string{"unimpressive", "inadequate", "weak"}},
	{Term: "sanity check", Alternatives: []string{"quick check", "confidence check", "verification"}, Exact: true},
	{Term: "blind spot", Alternatives: []string{"unaware area", "gap", "oversight"}, Exact: true},
	{Term: "grandfathered", Alternatives: []string{"legacy status", "exempted"}},
	{Term: "mankind", Alternatives: []string{"humanity", "humankind", "people"}},
}

const nonInclusiveHelp = "Non-inclusive terms can alienate readers. Replace them with neutral alternatives that name the same idea without relying on identity, ability, or historical power metaphors."

func parseNonInclusiveOptions(opts any) ([]NonInclusiveTerm, map[string]bool) {
	terms := defaultNonInclusiveTerms
	var allowedList []string
	switch o := opts.(type) {
	case NoNonInclusiveLanguageOptions:
		if len(o.Terms) > 0 {
			terms = o.Terms
		}
		allowedList = o.AllowedTerms
	case *NoNonInclusiveLanguageOptions:
		if o != nil {
			if len(o.Terms) > 0 {
				terms = o.Terms
			}
			allowedList = o.AllowedTerms
		}
	case map[string]any:
		if a, ok := optStringSlice(o, "allowedTerms"); ok {
			allowedList = a
		}
		if raw, ok := o["terms"].([]any); ok && len(raw) > 0 {
			var parsed []NonInclusiveTerm
			for _, it := range raw {
				if m, ok := it.(map[string]any); ok {
					tm, _ := m["term"].(string)
					alts, _ := optStringSlice(m, "alternatives")
					ex, _ := optBool(m, "exact")
					parsed = append(parsed, NonInclusiveTerm{Term: tm, Alternatives: alts, Exact: ex})
				}
			}
			if len(parsed) > 0 {
				terms = parsed
			}
		}
	}
	allowed := map[string]bool{}
	for _, a := range allowedList {
		allowed[jsLower(a)] = true
	}
	return terms, allowed
}

type noNonInclusiveLanguageRule struct{}

func (noNonInclusiveLanguageRule) ID() string { return "no-non-inclusive-language" }
func (noNonInclusiveLanguageRule) Description() string {
	return "Flag non-inclusive terms and suggest neutral alternatives"
}
func (noNonInclusiveLanguageRule) Help() string { return nonInclusiveHelp }
func (noNonInclusiveLanguageRule) Check(in RuleInput) []Finding {
	terms, allowed := parseNonInclusiveOptions(in.Options)
	t := newJSText(in.Text)
	var out []Finding
	for _, item := range terms {
		if allowed[jsLower(item.Term)] {
			continue
		}
		escaped := escapeRegexLiteral(item.Term)
		isPhrase := reJSWhitespace.MatchString(item.Term)
		pat := `\b` + escaped + `\b`
		if isPhrase && !item.Exact {
			pat = escaped
		}
		re := regexp.MustCompile(foldASCII(pat))
		suggestion := strings.Join(item.Alternatives, ", ")
		for _, m := range execAll(t, re) {
			start, end, ok := in.mapRange(m[0], m[1])
			if !ok {
				continue
			}
			matched := t.sliceUnits(m[0], m[1])
			out = append(out, Finding{
				RuleID:   "no-non-inclusive-language",
				Severity: "error",
				Message:  fmt.Sprintf(`replace "%s" with a neutral alternative such as "%s"`, matched, suggestion),
				Help:     nonInclusiveHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return out
}

// --- 7. no-redundant-phrases ------------------------------------------------

// RedundantPhrase pairs a wordy phrase with its concise replacement ("" to delete).
type RedundantPhrase struct {
	Phrase      string
	Replacement string
}

// NoRedundantPhrasesOptions configures the no-redundant-phrases rule.
type NoRedundantPhrasesOptions struct {
	Phrases []RedundantPhrase
}

var defaultRedundantPhrases = []RedundantPhrase{
	{Phrase: "in order to", Replacement: "to"},
	{Phrase: "due to the fact that", Replacement: "because"},
	{Phrase: "in spite of the fact that", Replacement: "although"},
	{Phrase: "at this point in time", Replacement: "now"},
	{Phrase: "in the event that", Replacement: "if"},
	{Phrase: "for the purpose of", Replacement: "to"},
	{Phrase: "with regard to", Replacement: "about"},
	{Phrase: "in close proximity to", Replacement: "near"},
	{Phrase: "a large number of", Replacement: "many"},
	{Phrase: "the reason is that", Replacement: "because"},
	{Phrase: "in the vicinity of", Replacement: "near"},
	{Phrase: "on the occasion of", Replacement: "when"},
	{Phrase: "in view of the fact that", Replacement: "because"},
	{Phrase: "owing to the fact that", Replacement: "because"},
	{Phrase: "for the reason that", Replacement: "because"},
	{Phrase: "in light of the fact that", Replacement: "because"},
	{Phrase: "it is important to note that", Replacement: ""},
	{Phrase: "it should be noted that", Replacement: ""},
	{Phrase: "needless to say", Replacement: ""},
	{Phrase: "it goes without saying that", Replacement: ""},
}

const redundantPhrasesHelp = `Redundant phrases pad copy with extra words that add no meaning. ` +
	`Replace them with the concise alternative, or delete the phrase entirely ` +
	`if the replacement is empty.`

type noRedundantPhrasesRule struct{}

func (noRedundantPhrasesRule) ID() string { return "no-redundant-phrases" }
func (noRedundantPhrasesRule) Description() string {
	return "Flag wordy redundant phrases and suggest concise replacements"
}
func (noRedundantPhrasesRule) Help() string { return redundantPhrasesHelp }
func (noRedundantPhrasesRule) Check(in RuleInput) []Finding {
	phrases := defaultRedundantPhrases
	switch o := in.Options.(type) {
	case NoRedundantPhrasesOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case *NoRedundantPhrasesOptions:
		if o != nil && len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case map[string]any:
		if raw, ok := o["phrases"].([]any); ok && len(raw) > 0 {
			var parsed []RedundantPhrase
			for _, it := range raw {
				if m, ok := it.(map[string]any); ok {
					p, _ := m["phrase"].(string)
					r, _ := m["replacement"].(string)
					parsed = append(parsed, RedundantPhrase{Phrase: p, Replacement: r})
				}
			}
			if len(parsed) > 0 {
				phrases = parsed
			}
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, item := range phrases {
		// Note: JS buildPhrasePattern does escapeRegExp(phrase).replace(/\\s+/g, '\\s+')
		// which leaves literal spaces as literal spaces (exact match to JS behavior).
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(item.Phrase) + `\b`))
		for _, m := range execAll(t, re) {
			start, end, ok := in.mapRange(m[0], m[1])
			if !ok {
				continue
			}
			matched := t.sliceUnits(m[0], m[1])
			msg := fmt.Sprintf(`"%s" is redundant — delete it`, matched)
			desc := fmt.Sprintf(`delete "%s"`, matched)
			if item.Replacement != "" {
				msg = fmt.Sprintf(`"%s" is redundant — use "%s"`, matched, item.Replacement)
				desc = fmt.Sprintf(`replace "%s" with "%s"`, matched, item.Replacement)
			}
			out = append(out, Finding{
				RuleID:   "no-redundant-phrases",
				Severity: "warn",
				Message:  msg,
				Help:     redundantPhrasesHelp,
				Start:    start,
				End:      end,
				Suggest: &Suggestion{
					Description: desc,
					Edits:       []Edit{{Start: start, End: end, Replacement: item.Replacement}},
				},
			})
		}
	}
	return out
}

// --- 8 & 9. Sentence helpers + no-complex-sentences + no-repetitive-sentence-startings

var (
	reAbbrev      = regexp.MustCompile(foldASCII(`\b(?:dr|mr|mrs|ms|prof|sr|jr|eg|ie|etc|vs|vol|fig|no)\.|\b(?:a|p)\.m\.`))
	reAmPmEnd     = regexp.MustCompile(foldASCII(`\b(?:a|p)\.m\.$`))
	reAfterUpper  = regexp.MustCompile(`^` + sp + `+(?:[A-Z]|$)`)
	reTermDots    = regexp.MustCompile(`[.!?]+`)
	reNonWordChar = regexp.MustCompile(`[^a-z0-9` + jsSpace + `'-]`)
	reNonWordAny  = regexp.MustCompile(`[^a-zA-Z0-9` + jsSpace + `'-]`)
	reHasAlphaNum = regexp.MustCompile(`[a-z0-9]`)
	reHasAlphaAny = regexp.MustCompile(`[a-zA-Z0-9]`)
	reNonAlpha    = regexp.MustCompile(`[^a-z]`)
	reVowels      = regexp.MustCompile(`[aeiouy]+`)
	reFirstWord   = regexp.MustCompile(`^[a-zA-Z0-9]+`)
)

type sentenceSpan struct {
	sentence string
	start    int // UTF-16 offset into original text
	end      int // UTF-16 offset into original text
}

func splitSentencesDefault(text string, includeTrailing bool) []sentenceSpan {
	t := newJSText(text)
	// Mask abbreviations in unit string (preserving exact UTF-16 length).
	units := t.units
	var masked strings.Builder
	masked.Grow(len(units))
	lastByte := 0
	for _, loc := range reAbbrev.FindAllStringIndex(units, -1) {
		masked.WriteString(units[lastByte:loc[0]])
		match := units[loc[0]:loc[1]]
		if reAmPmEnd.MatchString(match) && reAfterUpper.MatchString(units[loc[1]:]) {
			// match[0] + '\x00' + match[2:]
			masked.WriteByte(match[0])
			masked.WriteByte(0)
			masked.WriteString(match[2:])
		} else {
			masked.WriteString(strings.ReplaceAll(match, ".", "\x00"))
		}
		lastByte = loc[1]
	}
	masked.WriteString(units[lastByte:])
	maskedStr := masked.String()
	mt := newJSText(fromUnits(maskedStr))

	var sentences []sentenceSpan
	lastEnd := 0
	for _, m := range execAll(mt, reTermDots) {
		end := m[1]
		raw := strings.ReplaceAll(mt.sliceUnits(lastEnd, end), "\x00", ".")
		trimmed := strings.TrimLeftFunc(raw, isJSSpace)
		leading := utf16Len(raw) - utf16Len(trimmed)
		sentences = append(sentences, sentenceSpan{
			sentence: trimmed,
			start:    lastEnd + leading,
			end:      end,
		})
		lastEnd = end
	}
	if includeTrailing {
		trailing := strings.TrimFunc(mt.sliceUnits(lastEnd, mt.n), isJSSpace)
		if trailing != "" {
			sentences = append(sentences, sentenceSpan{
				sentence: trailing,
				start:    lastEnd,
				end:      t.n,
			})
		}
	}
	return sentences
}

func getWordsLower(s string) []string {
	cleaned := reNonWordChar.ReplaceAllString(jsLower(s), " ")
	parts := reJSWhitespace.Split(cleaned, -1)
	var out []string
	for _, p := range parts {
		if len(p) > 0 && reHasAlphaNum.MatchString(p) {
			out = append(out, p)
		}
	}
	return out
}

func countWordsAny(s string) int {
	cleaned := reNonWordAny.ReplaceAllString(s, " ")
	parts := reJSWhitespace.Split(cleaned, -1)
	n := 0
	for _, p := range parts {
		if len(p) > 0 && reHasAlphaAny.MatchString(p) {
			n++
		}
	}
	return n
}

func countSyllables(word string) int {
	cleaned := reNonAlpha.ReplaceAllString(jsLower(word), "")
	if cleaned == "" {
		return 0
	}
	if len(cleaned) <= 3 {
		return 1
	}
	vowels := reVowels.FindAllString(cleaned, -1)
	if len(vowels) == 0 {
		return 1
	}
	count := len(vowels)
	if strings.HasSuffix(cleaned, "e") {
		count--
	}
	if strings.HasSuffix(cleaned, "le") && len(cleaned) > 2 {
		prev := cleaned[len(cleaned)-3]
		if !strings.ContainsRune("aeiouy", rune(prev)) {
			count++
		}
	}
	if count < 1 {
		return 1
	}
	return count
}

func fleschKincaidGrade(words, sentences, syllables int) float64 {
	if sentences == 0 || words == 0 {
		return 0
	}
	return 0.39*(float64(words)/float64(sentences)) + 11.8*(float64(syllables)/float64(words)) - 15.59
}

func formatJSNumber(f float64) string {
	if f == math.Trunc(f) {
		return fmt.Sprintf("%.0f", f)
	}
	return fmt.Sprintf("%g", f)
}

// NoComplexSentencesOptions configures no-complex-sentences.
type NoComplexSentencesOptions struct {
	MaxGradeLevel *float64
	MinWords      *int
}

const complexSentencesHelp = "Long, syllable-dense sentences are hard to read. Break them into shorter sentences that each make one point."

type noComplexSentencesRule struct{}

func (noComplexSentencesRule) ID() string { return "no-complex-sentences" }
func (noComplexSentencesRule) Description() string {
	return "Flag individual sentences whose Flesch-Kincaid grade level exceeds a target"
}
func (noComplexSentencesRule) Help() string { return complexSentencesHelp }
func (noComplexSentencesRule) Check(in RuleInput) []Finding {
	maxGrade := 12.0
	minWords := 10
	switch o := in.Options.(type) {
	case NoComplexSentencesOptions:
		if o.MaxGradeLevel != nil {
			maxGrade = *o.MaxGradeLevel
		}
		if o.MinWords != nil {
			minWords = *o.MinWords
		}
	case *NoComplexSentencesOptions:
		if o != nil {
			if o.MaxGradeLevel != nil {
				maxGrade = *o.MaxGradeLevel
			}
			if o.MinWords != nil {
				minWords = *o.MinWords
			}
		}
	case map[string]any:
		if f, ok := optFloat(o, "maxGradeLevel"); ok {
			maxGrade = f
		}
		if n, ok := optInt(o, "minWords"); ok {
			minWords = n
		}
	}
	var out []Finding
	for _, spn := range splitSentencesDefault(in.Text, false) {
		words := getWordsLower(spn.sentence)
		if len(words) < minWords || len(words) == 0 {
			continue
		}
		syllables := 0
		for _, w := range words {
			syllables += countSyllables(w)
		}
		rounded := jsRound1(fleschKincaidGrade(len(words), 1, syllables))
		if rounded <= maxGrade {
			continue
		}
		start, end, ok := in.mapRange(spn.start, spn.end)
		if !ok {
			continue
		}
		out = append(out, Finding{
			RuleID:   "no-complex-sentences",
			Severity: "warn",
			Message:  fmt.Sprintf("sentence readability is grade %.1f — simplify to %s or below", rounded, formatJSNumber(maxGrade)),
			Help:     complexSentencesHelp,
			Start:    start,
			End:      end,
			Suggest: &Suggestion{
				Description: "Split this sentence into shorter sentences, one idea each.",
				Edits:       []Edit{},
			},
		})
	}
	return out
}

// --- 9. no-repetitive-sentence-startings ------------------------------------

// NoRepetitiveSentenceStartingsOptions configures no-repetitive-sentence-startings.
type NoRepetitiveSentenceStartingsOptions struct {
	Threshold *int
	MinWords  *int
	Allow     []string
	HasAllow  bool
}

var defaultRepetitiveAllow = []string{"the", "a", "an", "it", "this", "that"}

const repetitiveStartingsHelp = "Starting several consecutive sentences with the same word creates a repetitive rhythm. " +
	"Vary the sentence openings or combine related sentences to keep the reader engaged."

type noRepetitiveSentenceStartingsRule struct{}

func (noRepetitiveSentenceStartingsRule) ID() string { return "no-repetitive-sentence-startings" }
func (noRepetitiveSentenceStartingsRule) Description() string {
	return "Flag consecutive sentences that start with the same word"
}
func (noRepetitiveSentenceStartingsRule) Help() string { return repetitiveStartingsHelp }
func (noRepetitiveSentenceStartingsRule) Check(in RuleInput) []Finding {
	threshold := 3
	minWords := 3
	allowList := defaultRepetitiveAllow
	switch o := in.Options.(type) {
	case NoRepetitiveSentenceStartingsOptions:
		if o.Threshold != nil {
			threshold = *o.Threshold
		}
		if o.MinWords != nil {
			minWords = *o.MinWords
		}
		if o.HasAllow || o.Allow != nil {
			allowList = o.Allow
		}
	case *NoRepetitiveSentenceStartingsOptions:
		if o != nil {
			if o.Threshold != nil {
				threshold = *o.Threshold
			}
			if o.MinWords != nil {
				minWords = *o.MinWords
			}
			if o.HasAllow || o.Allow != nil {
				allowList = o.Allow
			}
		}
	case map[string]any:
		if n, ok := optInt(o, "threshold"); ok {
			threshold = n
		}
		if n, ok := optInt(o, "minWords"); ok {
			minWords = n
		}
		if a, ok := optStringSlice(o, "allow"); ok {
			allowList = a
		}
	}
	allowed := map[string]bool{}
	for _, w := range allowList {
		allowed[jsLower(w)] = true
	}
	sentences := splitSentencesDefault(in.Text, true)
	var out []Finding
	runStart := 0
	runWord := ""
	runLength := 0

	emit := func(endIdx int) {
		if runLength < threshold || runWord == "" {
			return
		}
		first := sentences[runStart]
		last := sentences[endIdx]
		if start, end, ok := in.mapRange(first.start, last.end); ok {
			out = append(out, Finding{
				RuleID:   "no-repetitive-sentence-startings",
				Severity: "warn",
				Message:  fmt.Sprintf(`%d consecutive sentences start with "%s" — vary the openings`, runLength, runWord),
				Help:     repetitiveStartingsHelp,
				Start:    start,
				End:      end,
			})
		}
	}

	for idx, s := range sentences {
		m := reFirstWord.FindString(strings.TrimFunc(s.sentence, isJSSpace))
		firstWord := jsLower(m)
		words := countWordsAny(s.sentence)
		if firstWord == "" || words < minWords || allowed[firstWord] {
			emit(idx - 1)
			runWord = ""
			runLength = 0
			runStart = idx + 1
			continue
		}
		if firstWord == runWord {
			runLength++
		} else {
			emit(idx - 1)
			runWord = firstWord
			runStart = idx
			runLength = 1
		}
	}
	emit(len(sentences) - 1)
	return out
}

// DefaultRules returns all 10 built-in rules from @faircopy/rules-default.
func DefaultRules() []Rule {
	return []Rule{
		noComplexSentencesRule{},
		noEmDashRule{},
		noWeaselWordsRule{},
		noRhetoricalScaffoldingRule{},
		noNonInclusiveLanguageRule{},
		noRedundantPhrasesRule{},
		noPassiveVoiceDefaultRule{},
		noClichesRule{},
		noRepetitiveSentenceStartingsRule{},
		noFillerWordsRule{},
	}
}

var defaultRuleMap = func() map[string]Rule {
	m := map[string]Rule{}
	for _, r := range DefaultRules() {
		m[r.ID()] = r
	}
	return m
}()

// DefaultRule looks up a rule in @faircopy/rules-default by bare ID.
func DefaultRule(id string) (Rule, bool) {
	id = strings.TrimPrefix(id, "@faircopy/rules-default/")
	r, ok := defaultRuleMap[id]
	return r, ok
}
