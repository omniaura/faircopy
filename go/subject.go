package faircopy

// SubjectRule is a rule that names the kind of problem it finds, such as
// "filler". When rules with the same subject flag overlapping text, it is
// reported once. It is the Go form of the `subject` field of @faircopy/core's
// Rule.
type SubjectRule interface {
	Subject() string
}

func subjectOf(rule Rule) string {
	if r, ok := rule.(SubjectRule); ok {
		return r.Subject()
	}
	return ""
}

func (noWeaselWordsRule) Subject() string          { return "filler" }
func (noFillerWordsRule) Subject() string          { return "filler" }
func (noMeaninglessModifiersRule) Subject() string { return "filler" }
func (noFilterWordsRule) Subject() string          { return "filler" }
func (noHedgeWordsRule) Subject() string           { return "filler" }
func (noAbsoluteIntensifiersRule) Subject() string { return "filler" }
func (noQualifierCreepRule) Subject() string       { return "filler" }

func (noClichesRule) Subject() string           { return "stock-phrase" }
func (noRedundantPhrasesRule) Subject() string  { return "stock-phrase" }
func (noRedundantPairsRule) Subject() string    { return "stock-phrase" }
func (noJargonRule) Subject() string            { return "stock-phrase" }
func (noLLMSpeakRule) Subject() string          { return "stock-phrase" }
func (noSuperlativeClaimsRule) Subject() string { return "stock-phrase" }

func (noNonInclusiveLanguageRule) Subject() string    { return "inclusive-language" }
func (noNonInclusiveLanguageNLPRule) Subject() string { return "inclusive-language" }

func (noComplexSentencesRule) Subject() string       { return "sentence-length" }
func (noOverlyComplexSentencesRule) Subject() string { return "sentence-length" }
func (sentenceComplexityRule) Subject() string       { return "sentence-length" }
