package faircopy

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	compromise "github.com/omniaura/compromise-go"
)

// Port of the 17 compromise-powered rules in packages/rules-nlp/src/ plus
// the unified 29-rule @faircopy/rules-nlp and 39-rule AllRules registries.

type matchOccurrence struct {
	text  string
	start int
	end   int
}

// getMatchOccurrences mirrors packages/rules-nlp/src/utils.ts: where each match
// is and what it says, without the punctuation around it.
func getMatchOccurrences(v *compromise.View) []matchOccurrence {
	entries := v.JSONEntries()
	out := make([]matchOccurrence, 0, len(entries))
	for _, e := range entries {
		first, last := e.Terms[0], e.Terms[len(e.Terms)-1]
		end := last.OffsetStart() + last.OffsetLength()
		if end <= e.Start {
			continue
		}
		opening := strings.TrimLeftFunc(first.Pre, isJSSpace)
		closing := strings.TrimRightFunc(last.Post, isJSSpace)
		text := strings.TrimSuffix(strings.TrimPrefix(e.Text, opening), closing)
		out = append(out, matchOccurrence{text: strings.TrimFunc(text, isJSSpace), start: e.Start, end: end})
	}
	return out
}

// sentenceEntries mirrors getSentences in utils.ts. compromise counts an offset
// from the first letter, but its text also has the quote or bracket before it.
func sentenceEntries(doc *compromise.Doc) []compromise.JSONEntry {
	entries := doc.All().JSONEntries()
	for i := range entries {
		entries[i].Start -= utf16Len(strings.TrimLeftFunc(entries[i].Terms[0].Pre, isJSSpace))
	}
	return entries
}

var (
	reTrailingNonAlpha = regexp.MustCompile(`[^a-zA-Z]+$`)
	reEndsWithLy       = regexp.MustCompile(`(?i)ly$`)
	reNounRunBoundary  = regexp.MustCompile("[.!?,:;\\n\u2013\u2014\u2026\u00b7\u2022|/+&()\\[\\]{}<>\"\u201c\u201d\u2190-\u2193]")
	rePossessiveNoun   = regexp.MustCompile("['\u2019]s$|s['\u2019]$")
	reSpaceOrHyphen    = regexp.MustCompile(`[` + jsSpace + `-]+`)
	reTrimCountPunct   = regexp.MustCompile(`^[(\[{"'“‘]+|[)\]}"'”’]+$`)
	reNonWordDash      = regexp.MustCompile(`[^\w-]`)
)

func jsTrimTrailingNonAlpha(s string) string {
	return reTrailingNonAlpha.ReplaceAllString(s, "")
}

func jsSplitSpaces(s string) []string {
	trimmed := strings.TrimFunc(s, isJSSpace)
	if trimmed == "" {
		return nil
	}
	return reJSWhitespace.Split(trimmed, -1)
}

// --- 13. no-adverb-overuse --------------------------------------------------

type NoAdverbOveruseOptions struct {
	MaxAdverbs       *int
	AllowedAdverbs   []string
	HasAllowedAdverb bool
}

const adverbOveruseHelp = "Too many -ly adverbs in one sentence make copy feel padded. Remove the adverb, replace it with a stronger verb or adjective, or add it to allowedAdverbs if it is essential."

type noAdverbOveruseRule struct{}

func (noAdverbOveruseRule) usesCompromise() {}
func (noAdverbOveruseRule) ID() string      { return "no-adverb-overuse" }
func (noAdverbOveruseRule) Description() string {
	return "Flag sentences with more than two -ly adverbs"
}
func (noAdverbOveruseRule) Help() string { return adverbOveruseHelp }
func (noAdverbOveruseRule) Check(in RuleInput) []Finding {
	maxAdv := 2
	allowedList := []string{"only"}
	switch o := in.Options.(type) {
	case NoAdverbOveruseOptions:
		if o.MaxAdverbs != nil {
			maxAdv = *o.MaxAdverbs
		}
		if o.HasAllowedAdverb || o.AllowedAdverbs != nil {
			allowedList = o.AllowedAdverbs
		}
	case *NoAdverbOveruseOptions:
		if o != nil {
			if o.MaxAdverbs != nil {
				maxAdv = *o.MaxAdverbs
			}
			if o.HasAllowedAdverb || o.AllowedAdverbs != nil {
				allowedList = o.AllowedAdverbs
			}
		}
	case map[string]any:
		if n, ok := optInt(o, "maxAdverbs"); ok {
			maxAdv = n
		}
		if a, ok := optStringSlice(o, "allowedAdverbs"); ok {
			allowedList = a
		}
	}
	allowed := map[string]bool{}
	for _, a := range allowedList {
		allowed[jsLower(a)] = true
	}
	doc := in.ensureDoc()
	doc.ComputeOffsets()
	var out []Finding
	for _, sent := range doc.Sentences() {
		var occs []matchOccurrence
		for _, term := range sent {
			if !term.Tags.Has("Adverb") {
				continue
			}
			txt := jsTrimTrailingNonAlpha(term.Text)
			if !reEndsWithLy.MatchString(txt) || allowed[jsLower(txt)] {
				continue
			}
			st := term.OffsetStart()
			occs = append(occs, matchOccurrence{text: txt, start: st, end: st + term.OffsetLength()})
		}
		sort.SliceStable(occs, func(i, j int) bool { return occs[i].start < occs[j].start })
		plural := "s"
		if maxAdv == 1 {
			plural = ""
		}
		for i := maxAdv; i < len(occs); i++ {
			occ := occs[i]
			if start, end, ok := in.mapRange(occ.start, occ.end); ok {
				out = append(out, Finding{
					RuleID:   "no-adverb-overuse",
					Severity: "warn",
					Message:  fmt.Sprintf(`reduce adverb overuse: "%s" exceeds the limit of %d -ly adverb%s per sentence`, occ.text, maxAdv, plural),
					Help:     adverbOveruseHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return out
}

// --- 14. no-expletive-openers -----------------------------------------------

type NoExpletiveOpenersOptions struct {
	Phrases []string
}

var defaultExpletiveOpeners = []string{"there is", "there are", "there was", "there were", "there will be"}

const expletiveOpenersHelp = `Expletive openers like "there are" make copy indirect. Start with the actor, product, or benefit so the sentence lands faster.`

type noExpletiveOpenersRule struct{}

func (noExpletiveOpenersRule) usesCompromise() {}
func (noExpletiveOpenersRule) ID() string      { return "no-expletive-openers" }
func (noExpletiveOpenersRule) Description() string {
	return "Flag sentence openings that delay the real subject"
}
func (noExpletiveOpenersRule) Help() string { return expletiveOpenersHelp }
func (noExpletiveOpenersRule) Check(in RuleInput) []Finding {
	phrases := defaultExpletiveOpeners
	switch o := in.Options.(type) {
	case NoExpletiveOpenersOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case *NoExpletiveOpenersOptions:
		if o != nil && len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "phrases"); ok && len(v) > 0 {
			phrases = v
		}
	}
	doc := in.ensureDoc()
	units := []rune(newJSText(in.Text).units)
	startsSentence := func(start int) bool {
		idx := start - 1
		for idx >= 0 && isJSSpace(units[idx]) {
			idx--
		}
		return idx < 0 || units[idx] == '.' || units[idx] == '!' || units[idx] == '?'
	}
	var out []Finding
	for _, p := range phrases {
		for _, occ := range getMatchOccurrences(doc.Match(p)) {
			if !startsSentence(occ.start) {
				continue
			}
			if start, end, ok := in.mapRange(occ.start, occ.end); ok {
				out = append(out, Finding{
					RuleID:   "no-expletive-openers",
					Severity: "warn",
					Message:  fmt.Sprintf(`start with the real subject instead of "%s"`, jsLower(occ.text)),
					Help:     expletiveOpenersHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 15. no-filter-words ----------------------------------------------------

type NoFilterWordsOptions struct {
	Phrases []string
}

var defaultFilterPhrases = []string{"I think", "it seems", "basically", "in order to"}

const filterWordsHelp = "Filter phrases announce a perspective or pad the sentence instead of making the point. Delete the phrase or rewrite the sentence so the claim stands on its own."

type noFilterWordsRule struct{}

func (noFilterWordsRule) usesCompromise() {}
func (noFilterWordsRule) ID() string      { return "no-filter-words" }
func (noFilterWordsRule) Description() string {
	return "Ban filter phrases that distance the claim from the reader"
}
func (noFilterWordsRule) Help() string { return filterWordsHelp }
func (noFilterWordsRule) Check(in RuleInput) []Finding {
	phrases := defaultFilterPhrases
	switch o := in.Options.(type) {
	case NoFilterWordsOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case *NoFilterWordsOptions:
		if o != nil && len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "phrases"); ok && len(v) > 0 {
			phrases = v
		}
	}
	doc := in.ensureDoc()
	var out []Finding
	for _, p := range phrases {
		for _, occ := range getMatchOccurrences(doc.Match(p)) {
			if start, end, ok := in.mapRange(occ.start, occ.end); ok {
				out = append(out, Finding{
					RuleID:   "no-filter-words",
					Severity: "error",
					Message:  fmt.Sprintf(`remove "%s" — state the claim directly`, jsLower(occ.text)),
					Help:     filterWordsHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return out
}

// --- 16. no-llm-speak -------------------------------------------------------

type LLMSpeakPhrase struct {
	Phrase       string
	Alternatives []string
}

type NoLLMSpeakOptions struct {
	Phrases        []LLMSpeakPhrase
	AllowedPhrases []string
}

var defaultLLMSpeakPhrases = []LLMSpeakPhrase{
	{Phrase: "delve into", Alternatives: []string{"explore", "examine"}},
	{Phrase: "it's important to note", Alternatives: []string{"note", "remember"}},
	{Phrase: "it's worth noting", Alternatives: []string{"note"}},
	{Phrase: "in the ever-evolving landscape", Alternatives: []string{"today", "now"}},
	{Phrase: "in today's digital age", Alternatives: []string{"today"}},
	{Phrase: "a myriad of", Alternatives: []string{"many"}},
	{Phrase: "a wealth of", Alternatives: []string{"rich", "deep"}},
	{Phrase: "in the realm of", Alternatives: []string{"in"}},
	{Phrase: "at the forefront of", Alternatives: []string{"leading"}},
	{Phrase: "navigate the complexities of", Alternatives: []string{"handle"}},
	{Phrase: "sheds light on", Alternatives: []string{"explains", "clarifies"}},
	{Phrase: "underscores", Alternatives: []string{"shows", "emphasizes"}},
	{Phrase: "furthermore", Alternatives: []string{"also"}},
	{Phrase: "moreover", Alternatives: []string{"also"}},
	{Phrase: "in conclusion", Alternatives: []string{"so", "finally"}},
	{Phrase: "it is interesting to note", Alternatives: []string{"note"}},
	{Phrase: "it should be noted", Alternatives: []string{"note"}},
	{Phrase: "it is worth noting", Alternatives: []string{"note"}},
	{Phrase: "as mentioned earlier", Alternatives: nil},
	{Phrase: "as noted above", Alternatives: nil},
	{Phrase: "going forward", Alternatives: []string{"next", "later"}},
	{Phrase: "moving forward", Alternatives: []string{"next"}},
	{Phrase: "tapestry", Alternatives: []string{"pattern", "mix"}},
	{Phrase: "multifaceted", Alternatives: []string{"complex", "many-sided"}},
	{Phrase: "intricate", Alternatives: []string{"complex", "detailed"}},
	{Phrase: "meticulous", Alternatives: []string{"careful", "precise"}},
	{Phrase: "pivotal", Alternatives: []string{"key", "critical"}},
	{Phrase: "crucial", Alternatives: []string{"critical", "key"}},
	{Phrase: "robust", Alternatives: []string{"strong", "resilient"}},
}

const llmSpeakHelp = "LLM-speak uses padded, abstract phrases that sound authoritative without saying much. Replace them with direct verbs, concrete nouns, or delete them entirely."

type noLLMSpeakRule struct{}

func (noLLMSpeakRule) usesCompromise() {}
func (noLLMSpeakRule) ID() string      { return "no-llm-speak" }
func (noLLMSpeakRule) Description() string {
	return "Flag phrases commonly overused by LLMs and suggest concrete alternatives"
}
func (noLLMSpeakRule) Help() string { return llmSpeakHelp }
func (noLLMSpeakRule) Check(in RuleInput) []Finding {
	phrases := defaultLLMSpeakPhrases
	var allowedList []string
	switch o := in.Options.(type) {
	case NoLLMSpeakOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
		allowedList = o.AllowedPhrases
	case *NoLLMSpeakOptions:
		if o != nil {
			if len(o.Phrases) > 0 {
				phrases = o.Phrases
			}
			allowedList = o.AllowedPhrases
		}
	case map[string]any:
		if a, ok := optStringSlice(o, "allowedPhrases"); ok {
			allowedList = a
		}
		if raw, ok := o["phrases"].([]any); ok && len(raw) > 0 {
			var parsed []LLMSpeakPhrase
			for _, it := range raw {
				if m, ok := it.(map[string]any); ok {
					p, _ := m["phrase"].(string)
					alts, _ := optStringSlice(m, "alternatives")
					parsed = append(parsed, LLMSpeakPhrase{Phrase: p, Alternatives: alts})
				}
			}
			if len(parsed) > 0 {
				phrases = parsed
			}
		}
	}
	allowed := map[string]bool{}
	for _, a := range allowedList {
		allowed[jsLower(a)] = true
	}
	doc := in.ensureDoc()
	jt := newJSText(in.Text)
	var out []Finding
	for _, item := range phrases {
		if allowed[jsLower(item.Phrase)] {
			continue
		}
		sugg := "remove this filler phrase"
		if len(item.Alternatives) > 0 {
			sugg = fmt.Sprintf(`try "%s"`, strings.Join(item.Alternatives, `", "`))
		}
		for _, spn := range doc.Match(item.Phrase).Spans() {
			if spn.End <= spn.Start {
				continue
			}
			if start, end, ok := in.mapRange(spn.Start, spn.End); ok {
				matched := jt.sliceUnits(spn.Start, spn.End)
				out = append(out, Finding{
					RuleID:   "no-llm-speak",
					Severity: "warn",
					Message:  fmt.Sprintf(`replace LLM-speak phrase "%s" — %s`, matched, sugg),
					Help:     llmSpeakHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 17. no-n-things --------------------------------------------------------

type NoNThingsOptions struct {
	MinCount       *int
	Nouns          []string
	AllowedPhrases []string
}

const nThingsHelp = `A count plus a placeholder noun ("three things", "5 things to know") spends its number on rhythm instead of meaning. ` +
	`Name the items in the heading, or drop the count and state the claim.`

type noNThingsRule struct{}

func (noNThingsRule) usesCompromise() {}
func (noNThingsRule) ID() string      { return "no-n-things" }
func (noNThingsRule) Description() string {
	return `Flag the enumerated "N things" frame common in AI-generated copy`
}
func (noNThingsRule) Help() string { return nThingsHelp }
func (noNThingsRule) Check(in RuleInput) []Finding {
	minCount := 2
	nounsRaw := []string{"thing", "things"}
	var allowedList []string
	switch o := in.Options.(type) {
	case NoNThingsOptions:
		if o.MinCount != nil {
			minCount = *o.MinCount
		}
		if len(o.Nouns) > 0 {
			nounsRaw = o.Nouns
		}
		allowedList = o.AllowedPhrases
	case *NoNThingsOptions:
		if o != nil {
			if o.MinCount != nil {
				minCount = *o.MinCount
			}
			if len(o.Nouns) > 0 {
				nounsRaw = o.Nouns
			}
			allowedList = o.AllowedPhrases
		}
	case map[string]any:
		if n, ok := optInt(o, "minCount"); ok {
			minCount = n
		}
		if v, ok := optStringSlice(o, "nouns"); ok && len(v) > 0 {
			nounsRaw = v
		}
		if a, ok := optStringSlice(o, "allowedPhrases"); ok {
			allowedList = a
		}
	}
	var nouns []string
	for _, w := range nounsRaw {
		cleaned := reNonWordDash.ReplaceAllString(w, "")
		if cleaned != "" {
			nouns = append(nouns, cleaned)
		}
	}
	if len(nouns) == 0 || in.Text == "" {
		return nil
	}
	allowed := map[string]bool{}
	for _, a := range allowedList {
		allowed[normalizeSpaceLower(a)] = true
	}
	doc := in.ensureDoc()
	jt := newJSText(in.Text)
	matches := doc.Match("#Value+ (" + strings.Join(nouns, "|") + ")")
	var out []Finding
	for _, m := range matches.Each() {
		spans := m.Spans()
		if len(spans) == 0 {
			continue
		}
		spn := spans[0]
		if len(spn.Terms) < 2 || spn.End <= spn.Start {
			continue
		}
		matched := jt.sliceUnits(spn.Start, spn.End)
		if allowed[normalizeSpaceLower(matched)] {
			continue
		}
		countOut := m.Detached().Values().ToNumber().Out()
		if len(countOut) == 0 {
			continue
		}
		countText := reTrimCountPunct.ReplaceAllString(countOut[len(countOut)-1], "")
		if countText == "" {
			continue
		}
		count := compromise.JSNumber(countText)
		if math.IsNaN(count) || math.IsInf(count, 0) || count < float64(minCount) {
			continue
		}
		if start, end, ok := in.mapRange(spn.Start, spn.End); ok {
			out = append(out, Finding{
				RuleID:   "no-n-things",
				Severity: "warn",
				Message:  fmt.Sprintf(`rewrite "%s" with the concrete subject — a counted placeholder is an AI-writing tell`, matched),
				Help:     nThingsHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return sortByStartStable(out)
}

func normalizeSpaceLower(s string) string {
	return strings.ToLower(collapseWhitespace(s))
}

// --- 18. no-nominalized-phrases ---------------------------------------------

type NoNominalizedPhrasesOptions struct {
	Suffixes     []string
	AllowedWords []string
}

var (
	defaultNominalSuffixes = []string{"tion", "sion", "ment", "ance", "ence", "ity"}
	// Things rather than actions, so there is no verb to put back.
	defaultNominalAllowed = []string{
		"accessibility", "activity", "apartment", "audience", "availability", "capacity", "city",
		"collection", "comment", "community", "department", "distance", "document", "element",
		"entity", "environment", "equation", "experience", "fraction", "function", "identity",
		"instance", "instrument", "location", "majority", "minority", "moment", "opportunity",
		"option", "portion", "position", "privacy", "quality", "question", "reliability", "section",
		"security", "segment", "sentence", "sequence", "university", "version",
	}
)

const nominalizedPhrasesHelp = "Nominalized phrases bury the action. Rewrite the phrase with a verb so the sentence says who does what."

type noNominalizedPhrasesRule struct{}

func (noNominalizedPhrasesRule) usesCompromise() {}
func (noNominalizedPhrasesRule) ID() string      { return "no-nominalized-phrases" }
func (noNominalizedPhrasesRule) Description() string {
	return `Flag nominalized "X of Y" phrases that hide the action in a noun`
}
func (noNominalizedPhrasesRule) Help() string { return nominalizedPhrasesHelp }
func (noNominalizedPhrasesRule) Check(in RuleInput) []Finding {
	suffixes := defaultNominalSuffixes
	allowedList := defaultNominalAllowed
	switch o := in.Options.(type) {
	case NoNominalizedPhrasesOptions:
		if len(o.Suffixes) > 0 {
			suffixes = o.Suffixes
		}
		if len(o.AllowedWords) > 0 {
			allowedList = o.AllowedWords
		}
	case *NoNominalizedPhrasesOptions:
		if o != nil {
			if len(o.Suffixes) > 0 {
				suffixes = o.Suffixes
			}
			if len(o.AllowedWords) > 0 {
				allowedList = o.AllowedWords
			}
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "suffixes"); ok && len(v) > 0 {
			suffixes = v
		}
		if v, ok := optStringSlice(o, "allowedWords"); ok && len(v) > 0 {
			allowedList = v
		}
	}
	if len(suffixes) == 0 {
		return nil
	}
	esc := make([]string, len(suffixes))
	for i, s := range suffixes {
		esc[i] = escapeRegexLiteral(s)
	}
	allowed := map[string]bool{}
	for _, w := range allowedList {
		allowed[jsLower(w)] = true
	}
	doc := in.ensureDoc()
	matches := doc.Match("/[a-z]+(" + strings.Join(esc, "|") + ")/ of .")
	var out []Finding
	for _, occ := range getMatchOccurrences(matches) {
		words := jsSplitSpaces(occ.text)
		if len(words) == 0 || allowed[jsLower(words[0])] || allowed[singular(jsLower(words[0]))] {
			continue
		}
		if start, end, ok := in.mapRange(occ.start, occ.end); ok {
			out = append(out, Finding{
				RuleID:   "no-nominalized-phrases",
				Severity: "warn",
				Message:  fmt.Sprintf(`rewrite "%s" with a verb`, occ.text),
				Help:     nominalizedPhrasesHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return out
}

func singular(word string) string {
	if strings.HasSuffix(word, "ies") {
		return strings.TrimSuffix(word, "ies") + "y"
	}
	return strings.TrimSuffix(word, "s")
}

// --- 19. no-non-inclusive-language-nlp --------------------------------------

var verbAmbiguousNonInclusive = map[string]bool{"master": true, "slave": true}

type noNonInclusiveLanguageNLPRule struct{}

func (noNonInclusiveLanguageNLPRule) usesCompromise() {}
func (noNonInclusiveLanguageNLPRule) ID() string      { return "no-non-inclusive-language-nlp" }
func (noNonInclusiveLanguageNLPRule) Description() string {
	return "Flag non-inclusive terms and suggest neutral alternatives using NLP-aware matching"
}
func (noNonInclusiveLanguageNLPRule) Help() string { return nonInclusiveHelp }
func (noNonInclusiveLanguageNLPRule) Check(in RuleInput) []Finding {
	terms, allowed := parseNonInclusiveOptions(in.Options)
	doc := in.ensureDoc()
	jt := newJSText(in.Text)
	var out []Finding
	for _, item := range terms {
		if allowed[jsLower(item.Term)] {
			continue
		}
		sugg := strings.Join(item.Alternatives, ", ")
		for _, spn := range doc.Match(item.Term).Spans() {
			if verbAmbiguousNonInclusive[jsLower(item.Term)] && len(spn.Terms) == 1 {
				tags := spn.Terms[0].Tags
				if tags.Has("Verb") && !tags.Has("Noun") && !tags.Has("Adjective") {
					continue
				}
			}
			if spn.End <= spn.Start {
				continue
			}
			if start, end, ok := in.mapRange(spn.Start, spn.End); ok {
				matched := jt.sliceUnits(spn.Start, spn.End)
				out = append(out, Finding{
					RuleID:   "no-non-inclusive-language-nlp",
					Severity: "error",
					Message:  fmt.Sprintf(`replace "%s" with a neutral alternative such as "%s"`, matched, sugg),
					Help:     nonInclusiveHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 20. no-noun-strings ----------------------------------------------------

type NoNounStringsOptions struct {
	MaxConsecutiveNouns *int
	AllowedPhrases      []string
}

var possessiveDeterminers = map[string]bool{
	"my": true, "your": true, "his": true, "her": true, "its": true, "our": true, "their": true,
}

// standaloneNouns are tagged as nouns too, and none names a thing that could be
// part of a compound.
var standaloneNouns = map[string]bool{
	"anyone": true, "anything": true, "everybody": true, "everyone": true, "everything": true,
	"here": true, "nobody": true, "none": true, "nothing": true, "now": true, "somebody": true,
	"someone": true, "something": true, "there": true, "today": true, "tomorrow": true,
	"tonight": true, "yesterday": true,
}

func isCountableNoun(text string, tags compromise.Tags) bool {
	if !tags.Has("Noun") || tags.Has("ProperNoun") || tags.Has("Pronoun") {
		return false
	}
	// "The team's" does the work of "our", and a lone symbol is not a word.
	if rePossessiveNoun.MatchString(text) || !reHasAlphaAny.MatchString(text) {
		return false
	}
	word := jsLower(text)
	return !possessiveDeterminers[word] && !standaloneNouns[word]
}

func normalizeNounPhrase(phrase string) string {
	return strings.TrimFunc(reSpaceOrHyphen.ReplaceAllString(jsLower(phrase), " "), isJSSpace)
}

const nounStringsHelp = "Three or more nouns in a row create dense, hard-to-read compounds. Rewrite them with prepositions or verbs."

type noNounStringsRule struct{}

func (noNounStringsRule) usesCompromise()     {}
func (noNounStringsRule) ID() string          { return "no-noun-strings" }
func (noNounStringsRule) Description() string { return "Flag dense strings of consecutive nouns" }
func (noNounStringsRule) Help() string        { return nounStringsHelp }
func (noNounStringsRule) Check(in RuleInput) []Finding {
	maxNouns := 3
	var allowedList []string
	switch o := in.Options.(type) {
	case NoNounStringsOptions:
		if o.MaxConsecutiveNouns != nil {
			maxNouns = *o.MaxConsecutiveNouns
		}
		allowedList = o.AllowedPhrases
	case *NoNounStringsOptions:
		if o != nil {
			if o.MaxConsecutiveNouns != nil {
				maxNouns = *o.MaxConsecutiveNouns
			}
			allowedList = o.AllowedPhrases
		}
	case map[string]any:
		if n, ok := optInt(o, "maxConsecutiveNouns"); ok {
			maxNouns = n
		}
		if a, ok := optStringSlice(o, "allowedPhrases"); ok {
			allowedList = a
		}
	}
	if maxNouns <= 1 || in.Text == "" {
		return nil
	}
	allowed := map[string]bool{}
	for _, a := range allowedList {
		allowed[normalizeNounPhrase(a)] = true
	}
	doc := in.ensureDoc()
	doc.ComputeOffsets()
	jt := newJSText(in.Text)

	type termItem struct {
		text  string
		start int
		end   int
		tags  compromise.Tags
	}
	var items []termItem
	for _, sent := range doc.Sentences() {
		for _, term := range sent {
			l := term.OffsetLength()
			if l <= 0 {
				continue
			}
			st := term.OffsetStart()
			items = append(items, termItem{text: term.Text, start: st, end: st + l, tags: term.Tags})
		}
	}

	var out []Finding
	runStart, runEnd := -1, -1
	var runWords []string
	flush := func() {
		if len(runWords) < maxNouns {
			return
		}
		phrase := strings.Join(runWords, " ")
		if allowed[normalizeNounPhrase(phrase)] {
			return
		}
		if start, end, ok := in.mapRange(runStart, runEnd); ok {
			out = append(out, Finding{
				RuleID:   "no-noun-strings",
				Severity: "warn",
				Message:  fmt.Sprintf(`noun string "%s" is dense — rewrite with verbs or prepositions`, phrase),
				Help:     nounStringsHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	reset := func() {
		runWords = runWords[:0]
		runStart, runEnd = -1, -1
	}

	prevEnd := 0
	for _, item := range items {
		if len(runWords) > 0 && reNounRunBoundary.MatchString(jt.sliceUnits(prevEnd, item.start)) {
			flush()
			reset()
		}
		prevEnd = item.end
		if isCountableNoun(item.text, item.tags) {
			if len(runWords) == 0 {
				runStart = item.start
			}
			// compromise splits "sign-in" in two, but a reader takes it as one word.
			hyphenated := len(runWords) > 0 && jt.sliceUnits(runEnd, item.start) == "-"
			runEnd = item.end
			if hyphenated {
				runWords[len(runWords)-1] += "-" + item.text
			} else {
				runWords = append(runWords, item.text)
			}
		} else {
			flush()
			reset()
		}
	}
	flush()
	return sortByStartStable(out)
}

// --- 21. no-overly-complex-sentences ----------------------------------------

type NoOverlyComplexSentencesOptions struct {
	MaxConjunctions  *int
	MaxCoordinating  *int
	MaxSubordinating *int
	Coordinating     []string
	Subordinating    []string
	AllowList        []string
}

var (
	defaultCoordinating  = []string{"and", "but", "or", "nor", "yet", "so"}
	defaultSubordinating = []string{"because", "although", "though", "while", "since", "unless", "if", "when", "after", "before", "until", "whether", "once"}
)

const overlyComplexHelp = "Sentences packed with conjunctions are often run-ons or nested too deeply. Break them into shorter sentences so each point stands on its own."

type noOverlyComplexSentencesRule struct{}

func (noOverlyComplexSentencesRule) usesCompromise() {}
func (noOverlyComplexSentencesRule) ID() string      { return "no-overly-complex-sentences" }
func (noOverlyComplexSentencesRule) Description() string {
	return "Flag sentences with too many coordinating or subordinating conjunctions"
}
func (noOverlyComplexSentencesRule) Help() string { return overlyComplexHelp }
func (noOverlyComplexSentencesRule) Check(in RuleInput) []Finding {
	maxConj, maxCoord, maxSub := 4, 3, 2
	coordList := defaultCoordinating
	subList := defaultSubordinating
	var allowRaw []string
	switch o := in.Options.(type) {
	case NoOverlyComplexSentencesOptions:
		if o.MaxConjunctions != nil {
			maxConj = *o.MaxConjunctions
		}
		if o.MaxCoordinating != nil {
			maxCoord = *o.MaxCoordinating
		}
		if o.MaxSubordinating != nil {
			maxSub = *o.MaxSubordinating
		}
		if o.Coordinating != nil {
			coordList = o.Coordinating
		}
		if o.Subordinating != nil {
			subList = o.Subordinating
		}
		allowRaw = o.AllowList
	case *NoOverlyComplexSentencesOptions:
		if o != nil {
			if o.MaxConjunctions != nil {
				maxConj = *o.MaxConjunctions
			}
			if o.MaxCoordinating != nil {
				maxCoord = *o.MaxCoordinating
			}
			if o.MaxSubordinating != nil {
				maxSub = *o.MaxSubordinating
			}
			if o.Coordinating != nil {
				coordList = o.Coordinating
			}
			if o.Subordinating != nil {
				subList = o.Subordinating
			}
			allowRaw = o.AllowList
		}
	case map[string]any:
		if n, ok := optInt(o, "maxConjunctions"); ok {
			maxConj = n
		}
		if n, ok := optInt(o, "maxCoordinating"); ok {
			maxCoord = n
		}
		if n, ok := optInt(o, "maxSubordinating"); ok {
			maxSub = n
		}
		if v, ok := optStringSlice(o, "coordinating"); ok {
			coordList = v
		}
		if v, ok := optStringSlice(o, "subordinating"); ok {
			subList = v
		}
		if v, ok := optStringSlice(o, "allowList"); ok {
			allowRaw = v
		}
	}
	allow := map[string]bool{}
	for _, a := range allowRaw {
		allow[strings.TrimFunc(jsLower(a), isJSSpace)] = true
	}
	type conjPat struct {
		phrase string
		coord  bool
		re     *regexp.Regexp
	}
	buildPat := func(phrase string) *regexp.Regexp {
		escaped := escapeRegexLiteral(phrase)
		spaced := reJSWhitespace.ReplaceAllLiteralString(escaped, sp+`+`)
		if strings.Contains(spaced, sp+`+`) {
			return regexp.MustCompile(foldASCII(spaced))
		}
		return regexp.MustCompile(foldASCII(`\b` + spaced + `\b`))
	}
	var pats []conjPat
	for _, p := range coordList {
		n := strings.TrimFunc(jsLower(p), isJSSpace)
		pats = append(pats, conjPat{phrase: n, coord: true, re: buildPat(n)})
	}
	for _, p := range subList {
		n := strings.TrimFunc(jsLower(p), isJSSpace)
		pats = append(pats, conjPat{phrase: n, coord: false, re: buildPat(n)})
	}
	sort.SliceStable(pats, func(i, j int) bool { return utf16Len(pats[i].phrase) > utf16Len(pats[j].phrase) })

	doc := in.ensureDoc()
	var out []Finding
	for _, sent := range sentenceEntries(doc) {
		st := newJSText(sent.Text)
		var matched [][2]int
		coordCount, subCount := 0, 0
		for _, pat := range pats {
			if allow[pat.phrase] || pat.phrase == "" {
				continue
			}
			for _, m := range execAll(st, pat.re) {
				overlap := false
				for _, r := range matched {
					if rangesOverlap(r, m[0], m[1]) {
						overlap = true
						break
					}
				}
				if overlap {
					continue
				}
				matched = append(matched, [2]int{m[0], m[1]})
				if pat.coord {
					coordCount++
				} else {
					subCount++
				}
			}
		}
		total := coordCount + subCount
		if total <= maxConj && coordCount <= maxCoord && subCount <= maxSub {
			continue
		}
		start, end, ok := in.mapRange(sent.Start, sent.Start+sent.Length)
		if !ok {
			continue
		}
		var reasons []string
		if total > maxConj {
			reasons = append(reasons, fmt.Sprintf("%d conjunctions (max %d)", total, maxConj))
		}
		if coordCount > maxCoord {
			reasons = append(reasons, fmt.Sprintf("%d coordinating (max %d)", coordCount, maxCoord))
		}
		if subCount > maxSub {
			reasons = append(reasons, fmt.Sprintf("%d subordinating (max %d)", subCount, maxSub))
		}
		out = append(out, Finding{
			RuleID:   "no-overly-complex-sentences",
			Severity: "warn",
			Message:  fmt.Sprintf("sentence is overly complex: %s — consider splitting it", strings.Join(reasons, ", ")),
			Help:     overlyComplexHelp,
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

// --- 22. no-overused-adverbs ------------------------------------------------

type NoOverusedAdverbsOptions struct {
	Threshold        *int
	MinLength        *int
	AllowedAdverbs   []string
	HasAllowedAdverb bool
	Adverbs          []string
}

const overusedAdverbsHelp = "Repeating the same adverb throughout a passage weakens copy and reads as filler. Replace the adverb with a stronger verb or adjective, cut it, or add it to allowedAdverbs if it is essential."

type noOverusedAdverbsRule struct{}

func (noOverusedAdverbsRule) usesCompromise() {}
func (noOverusedAdverbsRule) ID() string      { return "no-overused-adverbs" }
func (noOverusedAdverbsRule) Description() string {
	return "Flag adverbs that appear excessively across the text"
}
func (noOverusedAdverbsRule) Help() string { return overusedAdverbsHelp }
func (noOverusedAdverbsRule) Check(in RuleInput) []Finding {
	threshold, minLen := 3, 3
	allowedList := []string{"only", "not"}
	var filterList []string
	switch o := in.Options.(type) {
	case NoOverusedAdverbsOptions:
		if o.Threshold != nil {
			threshold = *o.Threshold
		}
		if o.MinLength != nil {
			minLen = *o.MinLength
		}
		if o.HasAllowedAdverb || o.AllowedAdverbs != nil {
			allowedList = o.AllowedAdverbs
		}
		filterList = o.Adverbs
	case *NoOverusedAdverbsOptions:
		if o != nil {
			if o.Threshold != nil {
				threshold = *o.Threshold
			}
			if o.MinLength != nil {
				minLen = *o.MinLength
			}
			if o.HasAllowedAdverb || o.AllowedAdverbs != nil {
				allowedList = o.AllowedAdverbs
			}
			filterList = o.Adverbs
		}
	case map[string]any:
		if n, ok := optInt(o, "threshold"); ok {
			threshold = n
		}
		if n, ok := optInt(o, "minLength"); ok {
			minLen = n
		}
		if v, ok := optStringSlice(o, "allowedAdverbs"); ok {
			allowedList = v
		}
		if v, ok := optStringSlice(o, "adverbs"); ok {
			filterList = v
		}
	}
	allowed := map[string]bool{}
	for _, a := range allowedList {
		allowed[jsLower(a)] = true
	}
	var advFilter map[string]bool
	if len(filterList) > 0 {
		advFilter = map[string]bool{}
		for _, a := range filterList {
			advFilter[jsLower(a)] = true
		}
	}
	doc := in.ensureDoc()
	doc.ComputeOffsets()
	var order []string
	byAdv := map[string][]matchOccurrence{}
	for _, sent := range doc.Sentences() {
		for _, term := range sent {
			if !term.Tags.Has("Adverb") {
				continue
			}
			raw := jsTrimTrailingNonAlpha(term.Text)
			norm := jsLower(raw)
			if norm == "" || utf16Len(norm) < minLen || allowed[norm] {
				continue
			}
			if advFilter != nil && !advFilter[norm] {
				continue
			}
			st := term.OffsetStart()
			occ := matchOccurrence{text: raw, start: st, end: st + term.OffsetLength()}
			if _, ok := byAdv[norm]; !ok {
				order = append(order, norm)
			}
			byAdv[norm] = append(byAdv[norm], occ)
		}
	}
	var out []Finding
	for _, k := range order {
		occs := byAdv[k]
		if len(occs) <= threshold {
			continue
		}
		for i := threshold; i < len(occs); i++ {
			occ := occs[i]
			if start, end, ok := in.mapRange(occ.start, occ.end); ok {
				out = append(out, Finding{
					RuleID:   "no-overused-adverbs",
					Severity: "warn",
					Message:  fmt.Sprintf(`reduce overused adverb: "%s" appears %d times`, occ.text, len(occs)),
					Help:     overusedAdverbsHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 23. no-passive-voice (rules-nlp) ---------------------------------------

type NoPassiveVoiceNLPOptions struct {
	AllowedAuxiliaries []string
}

const passiveNLPHelp = "Passive voice often hides the actor and adds drag. Prefer naming who did the action unless the actor genuinely does not matter."

type noPassiveVoiceNLPRule struct{}

func (noPassiveVoiceNLPRule) usesCompromise() {}
func (noPassiveVoiceNLPRule) ID() string      { return "no-passive-voice" }
func (noPassiveVoiceNLPRule) Description() string {
	return "Flag likely passive-voice constructions using POS tagging patterns"
}
func (noPassiveVoiceNLPRule) Help() string { return passiveNLPHelp }
func (noPassiveVoiceNLPRule) Check(in RuleInput) []Finding {
	auxList := defaultPassiveAuxiliaries
	switch o := in.Options.(type) {
	case NoPassiveVoiceNLPOptions:
		if len(o.AllowedAuxiliaries) > 0 {
			auxList = o.AllowedAuxiliaries
		}
	case *NoPassiveVoiceNLPOptions:
		if o != nil && len(o.AllowedAuxiliaries) > 0 {
			auxList = o.AllowedAuxiliaries
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "allowedAuxiliaries"); ok && len(v) > 0 {
			auxList = v
		}
	}
	aux := map[string]bool{}
	for _, a := range auxList {
		aux[jsLower(a)] = true
	}
	doc := in.ensureDoc()
	t := newJSText(in.Text)
	seen := map[string]bool{}
	var out []Finding
	for _, occ := range getMatchOccurrences(doc.Match("(#Copula|#Auxiliary) #PastTense")) {
		// A hyphen after the participle makes an adjective: "is read-only".
		if occ.end < t.n && t.sliceUnits(occ.end, occ.end+1) == "-" {
			continue
		}
		words := jsSplitSpaces(occ.text)
		if len(words) < 2 || !aux[jsLower(words[0])] {
			continue
		}
		start, end, ok := in.mapRange(occ.start, occ.end)
		if !ok {
			continue
		}
		key := strconv.Itoa(start) + ":" + strconv.Itoa(end)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, Finding{
			RuleID:   "no-passive-voice",
			Severity: "warn",
			Message:  fmt.Sprintf(`rewrite passive construction "%s" with a named actor`, occ.text),
			Help:     passiveNLPHelp,
			Start:    start,
			End:      end,
		})
	}
	return out
}

// --- 24. no-qualifier-creep -------------------------------------------------

type NoQualifierCreepOptions struct {
	Qualifiers    []string
	MaxQualifiers *int
}

var defaultQualifiers = []string{
	"very", "really", "quite", "fairly", "somewhat", "rather", "pretty",
	"basically", "actually", "literally", "essentially", "truly",
	"definitely", "clearly", "obviously", "absolutely", "completely", "totally", "utterly",
}

const qualifierCreepHelp = "Stacked qualifiers dilute the claim and feel hedged. Keep the strongest qualifier or replace the phrase with concrete evidence."

type noQualifierCreepRule struct{}

func (noQualifierCreepRule) usesCompromise() {}
func (noQualifierCreepRule) ID() string      { return "no-qualifier-creep" }
func (noQualifierCreepRule) Description() string {
	return "Flag stacked qualifiers or intensifiers before an adjective or adverb"
}
func (noQualifierCreepRule) Help() string { return qualifierCreepHelp }
func (noQualifierCreepRule) Check(in RuleInput) []Finding {
	qList := defaultQualifiers
	maxQ := 1
	switch o := in.Options.(type) {
	case NoQualifierCreepOptions:
		if len(o.Qualifiers) > 0 {
			qList = o.Qualifiers
		}
		if o.MaxQualifiers != nil {
			maxQ = *o.MaxQualifiers
		}
	case *NoQualifierCreepOptions:
		if o != nil {
			if len(o.Qualifiers) > 0 {
				qList = o.Qualifiers
			}
			if o.MaxQualifiers != nil {
				maxQ = *o.MaxQualifiers
			}
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "qualifiers"); ok && len(v) > 0 {
			qList = v
		}
		if n, ok := optInt(o, "maxQualifiers"); ok {
			maxQ = n
		}
	}
	if maxQ < 1 {
		return nil
	}
	quals := map[string]bool{}
	for _, q := range qList {
		quals[jsLower(q)] = true
	}
	doc := in.ensureDoc()
	var seen [][2]int
	var out []Finding
	for _, pat := range []string{"#Adverb #Adverb+ #Adjective", "#Adverb #Adverb+ #Adverb"} {
		for _, occ := range getMatchOccurrences(doc.Match(pat)) {
			qCount := 0
			for _, w := range jsSplitSpaces(occ.text) {
				if quals[jsTrimTrailingNonAlpha(jsLower(w))] {
					qCount++
				}
			}
			if qCount <= maxQ {
				continue
			}
			overlap := false
			for _, r := range seen {
				if rangesOverlap(r, occ.start, occ.end) {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}
			seen = append(seen, [2]int{occ.start, occ.end})
			if start, end, ok := in.mapRange(occ.start, occ.end); ok {
				out = append(out, Finding{
					RuleID:   "no-qualifier-creep",
					Severity: "warn",
					Message:  fmt.Sprintf(`remove stacked qualifiers in "%s" — use one strong word or a concrete detail`, occ.text),
					Help:     qualifierCreepHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 25. no-stacked-adjectives ----------------------------------------------

type NoStackedAdjectivesOptions struct {
	AllowedPhrases []string
}

// adjectiveDeterminers say which one or how many. They don't describe the thing.
var adjectiveDeterminers = map[string]bool{
	"additional": true, "few": true, "first": true, "last": true, "many": true, "more": true,
	"most": true, "next": true, "only": true, "other": true, "own": true, "previous": true,
	"same": true, "second": true, "several": true, "such": true, "third": true,
}

// adjectivePrepositions are tagged as adjectives, and the words on each side of
// one belong to different phrases.
var adjectivePrepositions = map[string]bool{
	"above": true, "against": true, "below": true, "inside": true, "like": true, "near": true,
	"outside": true, "over": true, "under": true, "worth": true,
}

// isStacked reports whether two or more words describe the noun.
// "User-friendly" is one word.
func isStacked(phrase string) bool {
	if strings.ContainsAny(phrase, "·•|/+&()[]{}<>\"“”–—:;.!?") {
		return false
	}
	words := jsSplitSpaces(jsLower(phrase))
	count := 0
	for _, word := range words[:max(len(words)-1, 0)] {
		word = strings.TrimSuffix(word, ",")
		if adjectivePrepositions[word] {
			return false
		}
		if !adjectiveDeterminers[word] {
			count++
		}
	}
	return count >= 2
}

const stackedAdjectivesHelp = "Stacked adjectives make copy feel generic. Keep the one descriptor that earns its place or replace the phrase with concrete evidence."

type noStackedAdjectivesRule struct{}

func (noStackedAdjectivesRule) usesCompromise() {}
func (noStackedAdjectivesRule) ID() string      { return "no-stacked-adjectives" }
func (noStackedAdjectivesRule) Description() string {
	return "Flag noun phrases with multiple adjectives before the noun"
}
func (noStackedAdjectivesRule) Help() string { return stackedAdjectivesHelp }
func (noStackedAdjectivesRule) Check(in RuleInput) []Finding {
	var allowedList []string
	switch o := in.Options.(type) {
	case NoStackedAdjectivesOptions:
		allowedList = o.AllowedPhrases
	case *NoStackedAdjectivesOptions:
		if o != nil {
			allowedList = o.AllowedPhrases
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "allowedPhrases"); ok {
			allowedList = v
		}
	}
	allowed := map[string]bool{}
	for _, a := range allowedList {
		allowed[jsLower(a)] = true
	}
	doc := in.ensureDoc()
	var out []Finding
	for _, occ := range getMatchOccurrences(doc.Match("#Adjective #Adjective+ #Noun")) {
		if allowed[jsLower(occ.text)] || !isStacked(occ.text) {
			continue
		}
		if start, end, ok := in.mapRange(occ.start, occ.end); ok {
			out = append(out, Finding{
				RuleID:   "no-stacked-adjectives",
				Severity: "warn",
				Message:  fmt.Sprintf(`cut stacked adjectives in "%s"`, occ.text),
				Help:     stackedAdjectivesHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return out
}

// --- 26. no-vague-comparatives ----------------------------------------------

type NoVagueComparativesOptions struct {
	Comparatives []string
	HasComp      bool
	RequireThan  *bool
}

var defaultComparatives = []string{
	"better", "worse", "more", "less", "faster", "slower", "easier", "harder",
	"stronger", "weaker", "higher", "lower", "bigger", "smaller", "greater",
}

const vagueComparativesHelp = `Comparative words like "better" or "faster" only persuade when the reader knows what is being compared. ` +
	`Add "than" and a concrete baseline, or rephrase with a specific metric.`

type noVagueComparativesRule struct{}

func (noVagueComparativesRule) usesCompromise() {}
func (noVagueComparativesRule) ID() string      { return "no-vague-comparatives" }
func (noVagueComparativesRule) Description() string {
	return "Flag comparative claims that omit a clear baseline"
}
func (noVagueComparativesRule) Help() string { return vagueComparativesHelp }

// countsMore reports a passage that opens with a lower-case "more", which
// continues a number the adapter could not read, such as `{count} more`.
func countsMore(t *jsText, start, end int) bool {
	word := t.sliceUnits(start, end)
	if !strings.HasPrefix(word, "more") && !strings.HasPrefix(word, "less") {
		return false
	}
	return (len(word) == 4 || !isWordByte(word[4])) &&
		strings.TrimFunc(t.sliceUnits(0, start), isJSSpace) == ""
}

func (noVagueComparativesRule) Check(in RuleInput) []Finding {
	compList := defaultComparatives
	requireThan := true
	switch o := in.Options.(type) {
	case NoVagueComparativesOptions:
		if o.HasComp || o.Comparatives != nil {
			compList = o.Comparatives
		}
		if o.RequireThan != nil {
			requireThan = *o.RequireThan
		}
	case *NoVagueComparativesOptions:
		if o != nil {
			if o.HasComp || o.Comparatives != nil {
				compList = o.Comparatives
			}
			if o.RequireThan != nil {
				requireThan = *o.RequireThan
			}
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "comparatives"); ok {
			compList = v
		}
		if b, ok := optBool(o, "requireThan"); ok {
			requireThan = b
		}
	}
	if len(compList) == 0 {
		return nil
	}
	compSet := map[string]bool{}
	var explicit []string
	for _, w := range compList {
		lw := jsLower(w)
		if !compSet[lw] {
			compSet[lw] = true
			explicit = append(explicit, lw)
		}
	}
	patterns := []string{
		"#Comparative",
		"(more|less) #Adjective",
		"(more|less) #Adverb",
		"(" + strings.Join(explicit, "|") + ")",
	}
	// One word on its own, such as a "More" button, makes no claim.
	if len(jsSplitSpaces(in.Text)) < 2 {
		return nil
	}
	doc := in.ensureDoc()
	jt := newJSText(in.Text)
	var seen [][2]int
	var out []Finding
	for _, sent := range sentenceEntries(doc) {
		if sent.Length <= 0 {
			continue
		}
		sentDoc := compromise.New(sent.Text)
		hasThan := requireThan && sentDoc.All().Has("than")
		for _, pat := range patterns {
			for _, occ := range getMatchOccurrences(sentDoc.Match(pat)) {
				matchedComp := false
				for _, w := range jsSplitSpaces(jsLower(occ.text)) {
					if compSet[jsTrimTrailingNonAlpha(w)] {
						matchedComp = true
						break
					}
				}
				if !matchedComp {
					continue
				}
				occStart := sent.Start + occ.start
				occEnd := sent.Start + occ.end
				overlap := false
				for _, r := range seen {
					if rangesOverlap(r, occStart, occEnd) {
						overlap = true
						break
					}
				}
				if overlap {
					continue
				}
				seen = append(seen, [2]int{occStart, occEnd})
				if hasThan || countsMore(jt, occStart, occEnd) {
					continue
				}
				if start, end, ok := in.mapRange(occStart, occEnd); ok {
					out = append(out, Finding{
						RuleID:   "no-vague-comparatives",
						Severity: "warn",
						Message:  fmt.Sprintf(`comparative "%s" needs a baseline — add "than" or a concrete comparison`, occ.text),
						Help:     vagueComparativesHelp,
						Start:    start,
						End:      end,
					})
				}
			}
		}
	}
	return sortByStartStable(out)
}

// --- 27. no-weak-modals -----------------------------------------------------

type NoWeakModalsOptions struct {
	Modals []string
	Verbs  []string
}

var (
	defaultWeakModals     = []string{"can", "could", "may", "might"}
	defaultWeakModalVerbs = []string{"boost", "drive", "enable", "help", "improve", "increase", "make", "reduce", "support", "transform", "unlock"}
)

const weakModalsHelp = "Hedged modal claims sound tentative. Replace them with the outcome, capability, or proof you can stand behind."

type noWeakModalsRule struct{}

func (noWeakModalsRule) usesCompromise() {}
func (noWeakModalsRule) ID() string      { return "no-weak-modals" }
func (noWeakModalsRule) Description() string {
	return `Flag hedged modal claims like "can help" and "might improve"`
}
func (noWeakModalsRule) Help() string { return weakModalsHelp }
func (noWeakModalsRule) Check(in RuleInput) []Finding {
	mList := defaultWeakModals
	vList := defaultWeakModalVerbs
	switch o := in.Options.(type) {
	case NoWeakModalsOptions:
		if len(o.Modals) > 0 {
			mList = o.Modals
		}
		if len(o.Verbs) > 0 {
			vList = o.Verbs
		}
	case *NoWeakModalsOptions:
		if o != nil {
			if len(o.Modals) > 0 {
				mList = o.Modals
			}
			if len(o.Verbs) > 0 {
				vList = o.Verbs
			}
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "modals"); ok && len(v) > 0 {
			mList = v
		}
		if v, ok := optStringSlice(o, "verbs"); ok && len(v) > 0 {
			vList = v
		}
	}
	modals := map[string]bool{}
	for _, m := range mList {
		modals[jsLower(m)] = true
	}
	verbs := map[string]bool{}
	for _, v := range vList {
		verbs[jsLower(v)] = true
	}
	doc := in.ensureDoc()
	var out []Finding
	for _, occ := range getMatchOccurrences(doc.Match("#Modal #Adverb? #Verb")) {
		words := jsSplitSpaces(occ.text)
		if len(words) < 2 {
			continue
		}
		if !modals[jsLower(words[0])] || !verbs[jsLower(words[len(words)-1])] {
			continue
		}
		if start, end, ok := in.mapRange(occ.start, occ.end); ok {
			out = append(out, Finding{
				RuleID:   "no-weak-modals",
				Severity: "warn",
				Message:  fmt.Sprintf(`replace "%s" with a direct claim`, jsLower(occ.text)),
				Help:     weakModalsHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return out
}

// --- 28. no-weak-verbs ------------------------------------------------------

type WeakVerb struct {
	Verb         string
	Alternatives []string
}

type NoWeakVerbsOptions struct {
	Verbs     []WeakVerb
	AllowList []string
}

var defaultWeakVerbs = []WeakVerb{
	{Verb: "make", Alternatives: []string{"create", "build", "produce"}},
	{Verb: "perform", Alternatives: []string{"execute", "run", "complete"}},
	{Verb: "conduct", Alternatives: []string{"lead", "run", "manage"}},
	{Verb: "carry out", Alternatives: []string{"execute", "complete", "implement"}},
}

const weakVerbsHelp = `Weak verbs like "make" and "do" hide the real action. Replace them with specific verbs that tell the reader exactly what happens.`

type noWeakVerbsRule struct{}

func (noWeakVerbsRule) usesCompromise() {}
func (noWeakVerbsRule) ID() string      { return "no-weak-verbs" }
func (noWeakVerbsRule) Description() string {
	return "Flag vague action verbs and suggest stronger alternatives"
}
func (noWeakVerbsRule) Help() string { return weakVerbsHelp }
func (noWeakVerbsRule) Check(in RuleInput) []Finding {
	verbs := defaultWeakVerbs
	var allowList []string
	switch o := in.Options.(type) {
	case NoWeakVerbsOptions:
		if len(o.Verbs) > 0 {
			verbs = o.Verbs
		}
		allowList = o.AllowList
	case *NoWeakVerbsOptions:
		if o != nil {
			if len(o.Verbs) > 0 {
				verbs = o.Verbs
			}
			allowList = o.AllowList
		}
	case map[string]any:
		if a, ok := optStringSlice(o, "allowList"); ok {
			allowList = a
		}
		if raw, ok := o["verbs"].([]any); ok && len(raw) > 0 {
			var parsed []WeakVerb
			for _, it := range raw {
				if m, ok := it.(map[string]any); ok {
					v, _ := m["verb"].(string)
					alts, _ := optStringSlice(m, "alternatives")
					parsed = append(parsed, WeakVerb{Verb: v, Alternatives: alts})
				}
			}
			if len(parsed) > 0 {
				verbs = parsed
			}
		}
	}
	allowed := map[string]bool{}
	for _, a := range allowList {
		allowed[jsLower(a)] = true
	}
	byInf := map[string]WeakVerb{}
	for _, wv := range verbs {
		byInf[jsLower(wv.Verb)] = wv
	}
	doc := in.ensureDoc()
	jt := newJSText(in.Text)
	var out []Finding
	for _, vm := range doc.Verbs() {
		inf := jsLower(vm.Infinitive)
		if inf == "" || allowed[inf] {
			continue
		}
		wv, ok := byInf[inf]
		if !ok || vm.End <= vm.Start {
			continue
		}
		if start, end, ok := in.mapRange(vm.Start, vm.End); ok {
			matched := jt.sliceUnits(vm.Start, vm.End)
			out = append(out, Finding{
				RuleID:   "no-weak-verbs",
				Severity: "warn",
				Message:  fmt.Sprintf(`replace weak verb "%s" with a stronger alternative such as "%s"`, matched, strings.Join(wv.Alternatives, `", "`)),
				Help:     weakVerbsHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return sortByStartStable(out)
}

// --- 29. sentence-complexity ------------------------------------------------

type SentenceComplexityOptions struct {
	MaxWordCount   *int
	MaxClauseCount *int
}

const sentenceComplexityHelp = "Long, clause-heavy sentences are harder to read. Split them into shorter sentences that each make one point."

type sentenceComplexityRule struct{}

func (sentenceComplexityRule) usesCompromise() {}
func (sentenceComplexityRule) ID() string      { return "sentence-complexity" }
func (sentenceComplexityRule) Description() string {
	return "Flag sentences that exceed a word or clause threshold"
}
func (sentenceComplexityRule) Help() string { return sentenceComplexityHelp }
func (sentenceComplexityRule) Check(in RuleInput) []Finding {
	maxWords, maxClauses := 25, 3
	switch o := in.Options.(type) {
	case SentenceComplexityOptions:
		if o.MaxWordCount != nil {
			maxWords = *o.MaxWordCount
		}
		if o.MaxClauseCount != nil {
			maxClauses = *o.MaxClauseCount
		}
	case *SentenceComplexityOptions:
		if o != nil {
			if o.MaxWordCount != nil {
				maxWords = *o.MaxWordCount
			}
			if o.MaxClauseCount != nil {
				maxClauses = *o.MaxClauseCount
			}
		}
	case map[string]any:
		if n, ok := optInt(o, "maxWordCount"); ok {
			maxWords = n
		}
		if n, ok := optInt(o, "maxClauseCount"); ok {
			maxClauses = n
		}
	}
	doc := in.ensureDoc()
	var out []Finding
	for _, sent := range sentenceEntries(doc) {
		wordCount, clauseCount := 0, 0
		// A helper and the verb it helps ("may have been removed") are one clause.
		helping := false
		for _, term := range sent.Terms {
			if !reHasAlphaAny.MatchString(term.Text) {
				continue
			}
			wordCount++
			if term.Tags.Has("Verb") && !term.Tags.Has("Gerund") && !term.Tags.Has("Infinitive") && !term.Tags.Has("Particle") {
				if !helping {
					clauseCount++
				}
				helping = term.Tags.Has("Auxiliary") || term.Tags.Has("Copula") || term.Tags.Has("Modal")
			} else if !term.Tags.Has("Adverb") {
				helping = false
			}
			if strings.TrimFunc(term.Post, isJSSpace) != "" {
				helping = false
			}
		}
		if wordCount <= maxWords && clauseCount <= maxClauses {
			continue
		}
		start, end, ok := in.mapRange(sent.Start, sent.Start+sent.Length)
		if !ok {
			continue
		}
		var reasons []string
		if wordCount > maxWords {
			reasons = append(reasons, fmt.Sprintf("%d words (max %d)", wordCount, maxWords))
		}
		if clauseCount > maxClauses {
			reasons = append(reasons, fmt.Sprintf("%d clauses (max %d)", clauseCount, maxClauses))
		}
		out = append(out, Finding{
			RuleID:   "sentence-complexity",
			Severity: "warn",
			Message:  fmt.Sprintf("sentence is too complex: %s — consider splitting it", strings.Join(reasons, ", ")),
			Help:     sentenceComplexityHelp,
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

// --- registries -------------------------------------------------------------

// NLPRules returns all 29 rules from @faircopy/rules-nlp.
func NLPRules() []Rule {
	return []Rule{
		noAbsoluteIntensifiersRule{},
		noAdverbOveruseRule{},
		noBuzzwordStacksRule{},
		noComplexReadabilityRule{},
		noEmptyTransformationClaimsRule{},
		noExpletiveOpenersRule{},
		noFilterWordsRule{},
		noFuturePromisesRule{},
		noHedgeWordsRule{},
		noJargonRule{},
		noLLMSpeakRule{},
		noMeaninglessModifiersRule{},
		noNonInclusiveLanguageNLPRule{},
		noNominalizedPhrasesRule{},
		noNounStringsRule{},
		noNThingsRule{},
		noOverlyComplexSentencesRule{},
		noOverusedAdverbsRule{},
		noPassiveVoiceNLPRule{},
		noPronounLedClaimsRule{},
		noQualifierCreepRule{},
		noRedundantPairsRule{},
		noStackedAdjectivesRule{},
		noSuperlativeClaimsRule{},
		noVagueComparativesRule{},
		noVagueQuantifiersRule{},
		noWeakModalsRule{},
		noWeakVerbsRule{},
		sentenceComplexityRule{},
	}
}

var nlpRuleMap = func() map[string]Rule {
	m := map[string]Rule{}
	for _, r := range NLPRules() {
		m[r.ID()] = r
	}
	return m
}()

// NLPRule looks up a rule in @faircopy/rules-nlp by bare or qualified ID.
func NLPRule(id string) (Rule, bool) {
	id = strings.TrimPrefix(id, "@faircopy/rules-nlp/")
	r, ok := nlpRuleMap[id]
	return r, ok
}

// ResolveRule resolves a rule ID across @faircopy/rules-default and
// @faircopy/rules-nlp. Explicit package prefixes ("@faircopy/rules-nlp/..." or
// "@faircopy/rules-default/...") disambiguate overlapping IDs such as
// "no-passive-voice". Unqualified IDs check default rules first, then NLP.
func ResolveRule(id string) (Rule, bool) {
	if strings.HasPrefix(id, "@faircopy/rules-nlp/") {
		return NLPRule(id)
	}
	if strings.HasPrefix(id, "@faircopy/rules-default/") {
		return DefaultRule(id)
	}
	if r, ok := defaultRuleMap[id]; ok {
		return r, true
	}
	r, ok := nlpRuleMap[id]
	return r, ok
}

// AllRules returns all 39 rules (10 default + 29 NLP).
func AllRules() []Rule {
	out := make([]Rule, 0, 39)
	out = append(out, DefaultRules()...)
	out = append(out, NLPRules()...)
	return out
}
