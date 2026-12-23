package faircopy

import (
	"reflect"
	"strings"
	"testing"
)

type wholeTextAdapter struct{}

func (wholeTextAdapter) Name() string         { return "fixture" }
func (wholeTextAdapter) Extensions() []string { return []string{".txt"} }
func (wholeTextAdapter) Extract(_, source string) ([]ExtractedText, error) {
	return []ExtractedText{{Text: source}}, nil
}

type fixtureRule struct {
	message string
	phrases []string
}

func (fixtureRule) ID() string          { return "no-passive-voice" }
func (fixtureRule) Description() string { return "fixture rule" }
func (fixtureRule) Help() string        { return "" }
func (r fixtureRule) Check(in RuleInput) []Finding {
	var out []Finding
	for _, phrase := range r.phrases {
		start := strings.Index(in.Text, phrase)
		out = append(out, Finding{RuleID: r.ID(), Message: r.message, Start: start, End: start + len(phrase)})
	}
	return out
}

func TestRulesSharingAnIDReportOverlappingTextOnce(t *testing.T) {
	const source = "The page was approved and the plan was sent."
	rule := func(severity, message string, phrases ...string) ResolvedRule {
		return ResolvedRule{Rule: fixtureRule{message, phrases}, Severity: severity}
	}
	cases := map[string]struct {
		rules []ResolvedRule
		want  []string
	}{
		"first wins a tie":            {[]ResolvedRule{rule("warn", "a", "was approved"), rule("warn", "b", "was approved and")}, []string{"a:warn"}},
		"later error wins":            {[]ResolvedRule{rule("warn", "a", "was approved", "was sent"), rule("error", "b", source)}, []string{"b:error"}},
		"earlier error stays":         {[]ResolvedRule{rule("error", "a", "was approved"), rule("warn", "b", "was approved")}, []string{"a:error"}},
		"unmatched text stays":        {[]ResolvedRule{rule("warn", "a", "was approved"), rule("warn", "b", "was approved", "was sent")}, []string{"a:warn", "b:warn"}},
		"one rule may overlap itself": {[]ResolvedRule{rule("warn", "a", "was approved", "was approved and")}, []string{"a:warn", "a:warn"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			found, err := LintFile("a.txt", source, []Adapter{wholeTextAdapter{}}, tc.rules)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range found {
				got = append(got, f.Message+":"+f.Severity)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
