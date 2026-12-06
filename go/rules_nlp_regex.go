package faircopy

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Port of the 11 regex/readability rules in packages/rules-nlp/src/.

func longestFirst(values []string) []string {
	cp := append([]string(nil), values...)
	sort.SliceStable(cp, func(i, j int) bool {
		return utf16Len(cp[i]) > utf16Len(cp[j])
	})
	return cp
}

func sortByStartStable(ds []Finding) []Finding {
	sort.SliceStable(ds, func(i, j int) bool {
		return ds[i].Start < ds[j].Start
	})
	return ds
}

func rangesOverlap(a [2]int, start, end int) bool {
	return start < a[1] && end > a[0]
}

// --- 1. no-absolute-intensifiers --------------------------------------------

type NoAbsoluteIntensifiersOptions struct {
	Intensifiers []string
	Absolutes    []string
}

var (
	defaultIntensifiers = []string{"very", "really", "completely", "totally", "absolutely", "utterly", "quite", "extremely", "perfectly", "entirely"}
	defaultAbsolutes    = []string{"unique", "finished", "destroyed", "essential", "perfect", "impossible", "dead", "empty", "full", "silent", "unanimous", "infinite", "eternal", "flawless", "ultimate", "final", "complete", "total", "absolute"}
)

const absoluteIntensifiersHelp = `Absolute adjectives already express an extreme. Intensifiers like "very" ` +
	`before them are redundant and weaken the claim. Remove the intensifier ` +
	`or replace the phrase with concrete evidence.`

type noAbsoluteIntensifiersRule struct{}

func (noAbsoluteIntensifiersRule) ID() string { return "no-absolute-intensifiers" }
func (noAbsoluteIntensifiersRule) Description() string {
	return "Flag intensifiers before absolute adjectives"
}
func (noAbsoluteIntensifiersRule) Help() string { return absoluteIntensifiersHelp }
func (noAbsoluteIntensifiersRule) Check(in RuleInput) []Finding {
	ints := defaultIntensifiers
	abss := defaultAbsolutes
	switch o := in.Options.(type) {
	case NoAbsoluteIntensifiersOptions:
		if len(o.Intensifiers) > 0 {
			ints = o.Intensifiers
		}
		if len(o.Absolutes) > 0 {
			abss = o.Absolutes
		}
	case *NoAbsoluteIntensifiersOptions:
		if o != nil {
			if len(o.Intensifiers) > 0 {
				ints = o.Intensifiers
			}
			if len(o.Absolutes) > 0 {
				abss = o.Absolutes
			}
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "intensifiers"); ok && len(v) > 0 {
			ints = v
		}
		if v, ok := optStringSlice(o, "absolutes"); ok && len(v) > 0 {
			abss = v
		}
	}
	if len(ints) == 0 || len(abss) == 0 {
		return nil
	}
	intParts := make([]string, len(ints))
	for i, s := range longestFirst(ints) {
		intParts[i] = escapeRegexLiteral(s)
	}
	absParts := make([]string, len(abss))
	for i, s := range longestFirst(abss) {
		absParts[i] = escapeRegexLiteral(s)
	}
	// Pattern without trailing lookahead (?![\w'-]); checked by hand.
	re := regexp.MustCompile(foldASCII(`\b(` + strings.Join(intParts, "|") + `)` + sp + `+\b(` + strings.Join(absParts, "|") + `)`))
	t := newJSText(in.Text)
	units := []rune(t.units)
	var out []Finding
	for pos := 0; pos < len(units); {
		bp := t.uByteAt[pos]
		loc := re.FindStringSubmatchIndex(t.units[bp:])
		if loc == nil {
			break
		}
		mStart := t.unitOfUnitsByte(bp + loc[0])
		mEnd := t.unitOfUnitsByte(bp + loc[1])
		if mEnd < len(units) && (isASCIIWord(units[mEnd]) || units[mEnd] == '\'' || units[mEnd] == '-') {
			pos = mStart + 1
			continue
		}
		intStr := t.sliceUnits(t.unitOfUnitsByte(bp+loc[2]), t.unitOfUnitsByte(bp+loc[3]))
		absStr := t.sliceUnits(t.unitOfUnitsByte(bp+loc[4]), t.unitOfUnitsByte(bp+loc[5]))
		matched := t.sliceUnits(mStart, mEnd)
		if start, end, ok := in.mapRange(mStart, mEnd); ok {
			out = append(out, Finding{
				RuleID:   "no-absolute-intensifiers",
				Severity: "warn",
				Message:  fmt.Sprintf(`"%s" is redundant — "%s" is already absolute`, matched, absStr),
				Help:     absoluteIntensifiersHelp,
				Start:    start,
				End:      end,
				Suggest: &Suggestion{
					Description: fmt.Sprintf(`remove "%s" before "%s"`, intStr, absStr),
					Edits:       []Edit{{Start: start, End: end, Replacement: absStr}},
				},
			})
		}
		pos = mEnd
		if mEnd == mStart {
			pos++
		}
	}
	return sortByStartStable(out)
}

// --- 2. no-buzzword-stacks --------------------------------------------------

type NoBuzzwordStacksOptions struct {
	Terms               []string
	MaxTermsPerSentence *int
}

var defaultBuzzwordTerms = []string{
	"alignment", "automation", "collaboration", "efficiency", "engagement",
	"experience", "growth", "impact", "innovation", "intelligence",
	"optimization", "platform", "productivity", "solution", "strategy",
	"transformation", "value", "velocity", "workflow",
}

const buzzwordStacksHelp = "Buzzword-heavy sentences make copy sound interchangeable. Replace abstract benefit nouns with the specific product behavior, customer outcome, or proof point."

var reSentenceChunk = regexp.MustCompile(`[^.!?]+[.!?]?`)

type noBuzzwordStacksRule struct{}

func (noBuzzwordStacksRule) ID() string { return "no-buzzword-stacks" }
func (noBuzzwordStacksRule) Description() string {
	return "Flag sentences overloaded with abstract benefit nouns"
}
func (noBuzzwordStacksRule) Help() string { return buzzwordStacksHelp }
func (noBuzzwordStacksRule) Check(in RuleInput) []Finding {
	terms := defaultBuzzwordTerms
	maxTerms := 2
	switch o := in.Options.(type) {
	case NoBuzzwordStacksOptions:
		if len(o.Terms) > 0 {
			terms = o.Terms
		}
		if o.MaxTermsPerSentence != nil {
			maxTerms = *o.MaxTermsPerSentence
		}
	case *NoBuzzwordStacksOptions:
		if o != nil {
			if len(o.Terms) > 0 {
				terms = o.Terms
			}
			if o.MaxTermsPerSentence != nil {
				maxTerms = *o.MaxTermsPerSentence
			}
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "terms"); ok && len(v) > 0 {
			terms = v
		}
		if n, ok := optInt(o, "maxTermsPerSentence"); ok {
			maxTerms = n
		}
	}
	if maxTerms < 1 || len(terms) == 0 {
		return nil
	}
	esc := make([]string, len(terms))
	for i, w := range terms {
		esc[i] = escapeRegexLiteral(w)
	}
	termRE := regexp.MustCompile(foldASCII(`\b(` + strings.Join(esc, "|") + `)\b`))
	t := newJSText(in.Text)
	var out []Finding
	for _, sm := range execAll(t, reSentenceChunk) {
		raw := t.sliceUnits(sm[0], sm[1])
		trimmedLeft := strings.TrimLeftFunc(raw, isJSSpace)
		leadLen := utf16Len(raw) - utf16Len(trimmedLeft)
		sent := strings.TrimFunc(raw, isJSSpace)
		if sent == "" {
			continue
		}
		sentStart := sm[0] + leadLen
		st := newJSText(sent)
		hits := execAll(st, termRE)
		if len(hits) <= maxTerms {
			continue
		}
		startOff := sentStart + hits[0][0]
		endOff := sentStart + hits[len(hits)-1][1]
		start, end, ok := in.mapRange(startOff, endOff)
		if !ok {
			continue
		}
		words := make([]string, len(hits))
		for i, h := range hits {
			words[i] = jsLower(st.sliceUnits(h[0], h[1]))
		}
		out = append(out, Finding{
			RuleID:   "no-buzzword-stacks",
			Severity: "warn",
			Message:  "replace buzzword stack: " + strings.Join(words, ", "),
			Help:     buzzwordStacksHelp,
			Start:    start,
			End:      end,
		})
	}
	return out
}

// --- 3. no-complex-readability ----------------------------------------------

type NoComplexReadabilityOptions struct {
	MaxGradeLevel *float64
	MinSentences  *int
	MinWords      *int
}

const complexReadabilityHelp = "Landing-page copy should be readable by a broad audience. Break long sentences, replace jargon, and front-load the point until the grade level drops."

type noComplexReadabilityRule struct{}

func (noComplexReadabilityRule) ID() string { return "no-complex-readability" }
func (noComplexReadabilityRule) Description() string {
	return "Flag prose whose Flesch-Kincaid grade level exceeds a target"
}
func (noComplexReadabilityRule) Help() string { return complexReadabilityHelp }
func (noComplexReadabilityRule) Check(in RuleInput) []Finding {
	maxGrade := 12.0
	minSents := 3
	minWords := 30
	switch o := in.Options.(type) {
	case NoComplexReadabilityOptions:
		if o.MaxGradeLevel != nil {
			maxGrade = *o.MaxGradeLevel
		}
		if o.MinSentences != nil {
			minSents = *o.MinSentences
		}
		if o.MinWords != nil {
			minWords = *o.MinWords
		}
	case *NoComplexReadabilityOptions:
		if o != nil {
			if o.MaxGradeLevel != nil {
				maxGrade = *o.MaxGradeLevel
			}
			if o.MinSentences != nil {
				minSents = *o.MinSentences
			}
			if o.MinWords != nil {
				minWords = *o.MinWords
			}
		}
	case map[string]any:
		if f, ok := optFloat(o, "maxGradeLevel"); ok {
			maxGrade = f
		}
		if n, ok := optInt(o, "minSentences"); ok {
			minSents = n
		}
		if n, ok := optInt(o, "minWords"); ok {
			minWords = n
		}
	}
	// Split on /([.!?]+)/ keeping delimiters, matching JS split(/([.!?]+)/)
	locs := reTermDots.FindAllStringIndex(in.Text, -1)
	var sents []string
	prev := 0
	for _, loc := range locs {
		combined := in.Text[prev:loc[1]]
		if trimmed := strings.TrimFunc(combined, isJSSpace); trimmed != "" {
			sents = append(sents, trimmed)
		}
		prev = loc[1]
	}
	if prev < len(in.Text) {
		if trimmed := strings.TrimFunc(in.Text[prev:], isJSSpace); trimmed != "" {
			sents = append(sents, trimmed)
		}
	}
	words := getWordsLower(in.Text)
	if len(sents) < minSents || len(words) < minWords {
		return nil
	}
	syllables := 0
	for _, w := range words {
		syllables += countSyllables(w)
	}
	grade := jsRound1(fleschKincaidGrade(len(words), len(sents), syllables))
	if grade <= maxGrade {
		return nil
	}
	tLen := utf16Len(in.Text)
	if in.SourceMap != nil {
		tLen = len(in.SourceMap)
	}
	start, end, ok := in.mapRange(0, tLen)
	if !ok {
		return nil
	}
	return []Finding{{
		RuleID:   "no-complex-readability",
		Severity: "warn",
		Message:  fmt.Sprintf("readability is grade %.1f — simplify to %s or below", grade, formatJSNumber(maxGrade)),
		Help:     complexReadabilityHelp,
		Start:    start,
		End:      end,
	}}
}

// --- 4. no-empty-transformation-claims --------------------------------------

type NoEmptyTransformationClaimsOptions struct {
	AllowedPhrases []string
}

const emptyTransformationHelp = "Transformation cliches promise a feeling instead of a result. Replace them with the specific workflow, metric, or customer outcome the product changes."

var transformationPatterns = []struct {
	re  *regexp.Regexp
	msg string
}{
	{
		re:  regexp.MustCompile(foldASCII(`\b(?:transform(?:s|ed|ing)?|chang(?:e|es|ed|ing)|reimagin(?:e|es|ed|ing)|revolutioniz(?:e|es|ed|ing))` + sp + `+the` + sp + `+way` + sp + `+(?:you|your` + sp + `+team|teams|companies|businesses|people)` + sp + `+(?:work|build|sell|operate|collaborate|communicate|create|grow|ship|scale|learn|manage)\b`)),
		msg: "replace empty transformation claim with a concrete outcome",
	},
	{
		re:  regexp.MustCompile(foldASCII(`\bunlock` + sp + `+(?:your|their|team|teams'|your` + sp + `+team's|the` + sp + `+team's|the` + sp + `+full)` + sp + `+(?:potential|productivity|growth|creativity|efficiency)\b`)),
		msg: "replace empty unlock claim with the specific benefit",
	},
	{
		re:  regexp.MustCompile(foldASCII(`\btake` + sp + `+(?:your|their|team|teams'|your` + sp + `+team's|the` + sp + `+team's)?` + sp + `*(?:productivity|workflow|workflows|growth|collaboration|business|operations|process|processes)` + sp + `+to` + sp + `+the` + sp + `+next` + sp + `+level\b`)),
		msg: "replace next-level claim with measurable value",
	},
}

type noEmptyTransformationClaimsRule struct{}

func (noEmptyTransformationClaimsRule) ID() string { return "no-empty-transformation-claims" }
func (noEmptyTransformationClaimsRule) Description() string {
	return "Flag broad transformation claims that do not name a concrete outcome"
}
func (noEmptyTransformationClaimsRule) Help() string { return emptyTransformationHelp }
func (noEmptyTransformationClaimsRule) Check(in RuleInput) []Finding {
	var allowedList []string
	switch o := in.Options.(type) {
	case NoEmptyTransformationClaimsOptions:
		allowedList = o.AllowedPhrases
	case *NoEmptyTransformationClaimsOptions:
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
		allowed[normalizeSpaceLower(a)] = true
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, p := range transformationPatterns {
		for _, m := range execAll(t, p.re) {
			phrase := t.sliceUnits(m[0], m[1])
			if allowed[normalizeSpaceLower(phrase)] {
				continue
			}
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-empty-transformation-claims",
					Severity: "warn",
					Message:  fmt.Sprintf(`%s: "%s"`, p.msg, phrase),
					Help:     emptyTransformationHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return out
}

// --- 5. no-future-promises --------------------------------------------------

type NoFuturePromisesOptions struct {
	Phrases []string
}

var defaultFuturePromises = []string{"will help you", "will enable", "will transform", "will allow you to", "will empower"}

const futurePromisesHelp = "Future promises defer proof. Rewrite the claim around current behavior, concrete evidence, or a specific outcome already available."

type noFuturePromisesRule struct{}

func (noFuturePromisesRule) ID() string { return "no-future-promises" }
func (noFuturePromisesRule) Description() string {
	return "Flag future-tense promises without present evidence"
}
func (noFuturePromisesRule) Help() string { return futurePromisesHelp }
func (noFuturePromisesRule) Check(in RuleInput) []Finding {
	phrases := defaultFuturePromises
	switch o := in.Options.(type) {
	case NoFuturePromisesOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case *NoFuturePromisesOptions:
		if o != nil && len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "phrases"); ok && len(v) > 0 {
			phrases = v
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, p := range phrases {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(p) + `\b`))
		for _, m := range execAll(t, re) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-future-promises",
					Severity: "warn",
					Message:  fmt.Sprintf(`replace future promise "%s" with present evidence`, t.sliceUnits(m[0], m[1])),
					Help:     futurePromisesHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 6. no-hedge-words ------------------------------------------------------

type NoHedgeWordsOptions struct {
	Hedges []string
}

var defaultHedges = []string{"kind of", "sort of", "somewhat", "fairly", "pretty", "rather", "quite", "arguably", "relatively", "more or less"}

const hedgeWordsHelp = `Hedge words make claims sound uncertain. Remove the hedge or replace the sentence with a specific proof point. Words like "pretty" and "quite" can be intentional adjectives in some contexts; override hedges when that trade-off is too noisy for your copy.`

type noHedgeWordsRule struct{}

func (noHedgeWordsRule) ID() string          { return "no-hedge-words" }
func (noHedgeWordsRule) Description() string { return "Flag hedge words that soften claims" }
func (noHedgeWordsRule) Help() string        { return hedgeWordsHelp }
func (noHedgeWordsRule) Check(in RuleInput) []Finding {
	hedges := defaultHedges
	switch o := in.Options.(type) {
	case NoHedgeWordsOptions:
		if len(o.Hedges) > 0 {
			hedges = o.Hedges
		}
	case *NoHedgeWordsOptions:
		if o != nil && len(o.Hedges) > 0 {
			hedges = o.Hedges
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "hedges"); ok && len(v) > 0 {
			hedges = v
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, h := range hedges {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(h) + `\b`))
		for _, m := range execAll(t, re) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-hedge-words",
					Severity: "warn",
					Message:  fmt.Sprintf(`remove hedge "%s"`, jsLower(t.sliceUnits(m[0], m[1]))),
					Help:     hedgeWordsHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return out
}

// --- 7. no-jargon -----------------------------------------------------------

type NoJargonOptions struct {
	Phrases []string
}

var defaultJargon = []string{"leverage", "synergy", "ideate", "circle back", "deep dive", "drill down", "move the needle", "best of breed", "best in class"}

const jargonHelp = "Jargon makes copy sound generic. Replace it with the specific action, technical behavior, or customer outcome, or tune the phrase list for terms that are legitimate in your context."

type noJargonRule struct{}

func (noJargonRule) ID() string          { return "no-jargon" }
func (noJargonRule) Description() string { return "Flag business jargon and vague workplace idioms" }
func (noJargonRule) Help() string        { return jargonHelp }
func (noJargonRule) Check(in RuleInput) []Finding {
	phrases := defaultJargon
	switch o := in.Options.(type) {
	case NoJargonOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case *NoJargonOptions:
		if o != nil && len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "phrases"); ok && len(v) > 0 {
			phrases = v
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, p := range phrases {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(p) + `\b`))
		for _, m := range execAll(t, re) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-jargon",
					Severity: "warn",
					Message:  fmt.Sprintf(`replace jargon phrase "%s"`, t.sliceUnits(m[0], m[1])),
					Help:     jargonHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 8. no-meaningless-modifiers --------------------------------------------

type NoMeaninglessModifiersOptions struct {
	Modifiers []string
}

var defaultModifiers = []string{"very", "really", "actually", "basically", "literally", "essentially", "truly", "definitely", "clearly", "obviously"}

const meaninglessModifiersHelp = `Meaningless modifiers inflate a claim without adding evidence. Delete the modifier, replace it with a concrete detail, or opt out specific words such as "clearly" and "obviously" when they are part of your voice.`

type noMeaninglessModifiersRule struct{}

func (noMeaninglessModifiersRule) ID() string { return "no-meaningless-modifiers" }
func (noMeaninglessModifiersRule) Description() string {
	return "Flag intensifiers that add no information"
}
func (noMeaninglessModifiersRule) Help() string { return meaninglessModifiersHelp }
func (noMeaninglessModifiersRule) Check(in RuleInput) []Finding {
	mods := defaultModifiers
	switch o := in.Options.(type) {
	case NoMeaninglessModifiersOptions:
		if len(o.Modifiers) > 0 {
			mods = o.Modifiers
		}
	case *NoMeaninglessModifiersOptions:
		if o != nil && len(o.Modifiers) > 0 {
			mods = o.Modifiers
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "modifiers"); ok && len(v) > 0 {
			mods = v
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, mod := range mods {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(mod) + `\b`))
		for _, m := range execAll(t, re) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-meaningless-modifiers",
					Severity: "warn",
					Message:  fmt.Sprintf(`remove meaningless modifier "%s"`, t.sliceUnits(m[0], m[1])),
					Help:     meaninglessModifiersHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return sortByStartStable(out)
}

// --- 9. no-pronoun-led-claims -----------------------------------------------

type NoPronounLedClaimsOptions struct {
	Pronouns []string
	Verbs    []string
}

var (
	defaultPronouns     = []string{"it", "this", "that", "these", "those"}
	defaultPronounVerbs = []string{"brings", "delivers", "enables", "gives", "helps", "keeps", "lets", "makes", "turns", "unlocks"}
)

const pronounLedClaimsHelp = "Pronoun-led claims make the reader infer the subject. Name the feature, product, or user action that creates the outcome."

type noPronounLedClaimsRule struct{}

func (noPronounLedClaimsRule) ID() string { return "no-pronoun-led-claims" }
func (noPronounLedClaimsRule) Description() string {
	return "Flag vague claims that start with it, this, that, these, or those"
}
func (noPronounLedClaimsRule) Help() string { return pronounLedClaimsHelp }
func (noPronounLedClaimsRule) Check(in RuleInput) []Finding {
	pronouns := defaultPronouns
	verbs := defaultPronounVerbs
	switch o := in.Options.(type) {
	case NoPronounLedClaimsOptions:
		if len(o.Pronouns) > 0 {
			pronouns = o.Pronouns
		}
		if len(o.Verbs) > 0 {
			verbs = o.Verbs
		}
	case *NoPronounLedClaimsOptions:
		if o != nil {
			if len(o.Pronouns) > 0 {
				pronouns = o.Pronouns
			}
			if len(o.Verbs) > 0 {
				verbs = o.Verbs
			}
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "pronouns"); ok && len(v) > 0 {
			pronouns = v
		}
		if v, ok := optStringSlice(o, "verbs"); ok && len(v) > 0 {
			verbs = v
		}
	}
	if len(pronouns) == 0 || len(verbs) == 0 {
		return nil
	}
	ep := make([]string, len(pronouns))
	for i, p := range pronouns {
		ep[i] = escapeRegexLiteral(p)
	}
	ev := make([]string, len(verbs))
	for i, v := range verbs {
		ev[i] = escapeRegexLiteral(v)
	}
	body := `(` + strings.Join(ep, "|") + `)` + sp + `+(` + strings.Join(ev, "|") + `)\b`
	reAt0 := regexp.MustCompile(foldASCII(`(?:^|[.!?]` + sp + `+)` + body))
	reAfter := regexp.MustCompile(foldASCII(`(?:[.!?]` + sp + `+)` + body))
	t := newJSText(in.Text)
	var out []Finding
	for pos := 0; pos <= len(t.units); {
		re := reAfter
		if pos == 0 {
			re = reAt0
		}
		loc := re.FindStringSubmatchIndex(t.units[pos:])
		if loc == nil {
			break
		}
		pStart := t.unitOfUnitsByte(pos + loc[2])
		pEnd := t.unitOfUnitsByte(pos + loc[5])
		g1 := t.sliceUnits(pStart, t.unitOfUnitsByte(pos+loc[3]))
		g2 := t.sliceUnits(t.unitOfUnitsByte(pos+loc[4]), pEnd)
		phrase := g1 + " " + g2
		if start, end, ok := in.mapRange(pStart, pEnd); ok {
			out = append(out, Finding{
				RuleID:   "no-pronoun-led-claims",
				Severity: "warn",
				Message:  fmt.Sprintf(`name the subject instead of "%s"`, jsLower(phrase)),
				Help:     pronounLedClaimsHelp,
				Start:    start,
				End:      end,
			})
		}
		pos += loc[1]
		if loc[1] == 0 {
			break
		}
	}
	return out
}

// --- 10. no-redundant-pairs -------------------------------------------------

type NoRedundantPairsOptions struct {
	Phrases []string
}

var defaultRedundantPairs = []string{
	"first and foremost", "each and every", "various different", "end result",
	"final outcome", "past history", "future plans", "unexpected surprise", "advance planning",
}

const redundantPairsHelp = "Redundant pairs repeat the same idea twice. Keep the stronger word or replace the phrase with a more specific claim."

type noRedundantPairsRule struct{}

func (noRedundantPairsRule) ID() string { return "no-redundant-pairs" }
func (noRedundantPairsRule) Description() string {
	return "Flag redundant word pairs and padded fixed phrases"
}
func (noRedundantPairsRule) Help() string { return redundantPairsHelp }
func (noRedundantPairsRule) Check(in RuleInput) []Finding {
	phrases := defaultRedundantPairs
	switch o := in.Options.(type) {
	case NoRedundantPairsOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case *NoRedundantPairsOptions:
		if o != nil && len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "phrases"); ok && len(v) > 0 {
			phrases = v
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, p := range phrases {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(p) + `\b`))
		for _, m := range execAll(t, re) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-redundant-pairs",
					Severity: "warn",
					Message:  fmt.Sprintf(`tighten redundant phrase "%s"`, t.sliceUnits(m[0], m[1])),
					Help:     redundantPairsHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return out
}

// --- 11. no-superlative-claims ----------------------------------------------

type NoSuperlativeClaimsOptions struct {
	Phrases []string
}

var defaultSuperlatives = []string{"best", "leading", "world-class", "top", "premier", "ultimate", "industry-leading", "cutting-edge", "state-of-the-art"}

const superlativeClaimsHelp = "Superlative claims need proof. Replace broad market-positioning words with evidence, scope, or a concrete product behavior."

type noSuperlativeClaimsRule struct{}

func (noSuperlativeClaimsRule) ID() string { return "no-superlative-claims" }
func (noSuperlativeClaimsRule) Description() string {
	return "Flag unproven superlatives and market-positioning claims"
}
func (noSuperlativeClaimsRule) Help() string { return superlativeClaimsHelp }
func (noSuperlativeClaimsRule) Check(in RuleInput) []Finding {
	phrases := defaultSuperlatives
	switch o := in.Options.(type) {
	case NoSuperlativeClaimsOptions:
		if len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case *NoSuperlativeClaimsOptions:
		if o != nil && len(o.Phrases) > 0 {
			phrases = o.Phrases
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "phrases"); ok && len(v) > 0 {
			phrases = v
		}
	}
	ordered := longestFirst(phrases)
	t := newJSText(in.Text)
	var claimed [][2]int
	var out []Finding
	for _, p := range ordered {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(p) + `\b`))
		for _, m := range execAll(t, re) {
			overlap := false
			for _, r := range claimed {
				if rangesOverlap(r, m[0], m[1]) {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}
			start, end, ok := in.mapRange(m[0], m[1])
			if !ok {
				continue
			}
			claimed = append(claimed, [2]int{m[0], m[1]})
			out = append(out, Finding{
				RuleID:   "no-superlative-claims",
				Severity: "warn",
				Message:  fmt.Sprintf(`prove or remove superlative claim "%s"`, jsLower(t.sliceUnits(m[0], m[1]))),
				Help:     superlativeClaimsHelp,
				Start:    start,
				End:      end,
			})
		}
	}
	return sortByStartStable(out)
}

// --- 12. no-vague-quantifiers -----------------------------------------------

type NoVagueQuantifiersOptions struct {
	Quantifiers []string
}

var defaultQuantifiers = []string{
	"many", "several", "various", "numerous", "multiple", "some",
	"a number of", "a variety of", "a range of", "a host of", "countless", "tons of", "lots of",
}

const vagueQuantifiersHelp = "Vague quantifiers make claims hard to evaluate. Replace them with a number, range, or concrete scope when precision matters."

type noVagueQuantifiersRule struct{}

func (noVagueQuantifiersRule) ID() string { return "no-vague-quantifiers" }
func (noVagueQuantifiersRule) Description() string {
	return "Flag bare quantifiers without numeric anchors"
}
func (noVagueQuantifiersRule) Help() string { return vagueQuantifiersHelp }
func (noVagueQuantifiersRule) Check(in RuleInput) []Finding {
	qs := defaultQuantifiers
	switch o := in.Options.(type) {
	case NoVagueQuantifiersOptions:
		if len(o.Quantifiers) > 0 {
			qs = o.Quantifiers
		}
	case *NoVagueQuantifiersOptions:
		if o != nil && len(o.Quantifiers) > 0 {
			qs = o.Quantifiers
		}
	case map[string]any:
		if v, ok := optStringSlice(o, "quantifiers"); ok && len(v) > 0 {
			qs = v
		}
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, q := range qs {
		re := regexp.MustCompile(foldASCII(`\b` + escapeRegexLiteral(q) + `\b`))
		for _, m := range execAll(t, re) {
			if start, end, ok := in.mapRange(m[0], m[1]); ok {
				out = append(out, Finding{
					RuleID:   "no-vague-quantifiers",
					Severity: "warn",
					Message:  fmt.Sprintf(`replace vague quantifier "%s" with a number or concrete scope`, t.sliceUnits(m[0], m[1])),
					Help:     vagueQuantifiersHelp,
					Start:    start,
					End:      end,
				})
			}
		}
	}
	return out
}
