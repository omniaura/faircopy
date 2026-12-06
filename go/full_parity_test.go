package faircopy

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

const committedFullGolden = "testdata/full-golden.jsonl.gz"

type goldenEdit struct {
	Start       int    `json:"start"`
	End         int    `json:"end"`
	Replacement string `json:"replacement"`
}

type goldenSuggest struct {
	Description string       `json:"description"`
	Edits       []goldenEdit `json:"edits"`
}

type goldenDiag struct {
	RuleID   string         `json:"ruleId"`
	Severity string         `json:"severity"`
	Message  string         `json:"message"`
	Help     string         `json:"help"`
	Start    int            `json:"start"`
	End      int            `json:"end"`
	Suggest  *goldenSuggest `json:"suggest"`
}

type goldenSeg struct {
	Text      string `json:"text"`
	SourceMap []int  `json:"sourceMap"`
}

type goldenCoverage struct {
	Adapter    string `json:"adapter"`
	Segments   int    `json:"segments"`
	Characters int    `json:"characters"`
}

type fullGoldenRow struct {
	Kind string `json:"kind"`

	// rule
	Set         string         `json:"set"`
	ID          string         `json:"id"`
	Text        string         `json:"text"`
	Options     map[string]any `json:"options"`
	Diagnostics []goldenDiag   `json:"diagnostics"`

	// adapter
	Adapter  string      `json:"adapter"`
	FilePath string      `json:"filePath"`
	Source   string      `json:"source"`
	Segments []goldenSeg `json:"segments"`

	// core
	Coverage          goldenCoverage   `json:"coverage"`
	AgentCompactAll   string           `json:"agentCompactAll"`
	AgentCompactNone  string           `json:"agentCompactNone"`
	AgentCompactFirst string           `json:"agentCompactFirst"`
	AgentJSON         AgentJSONPayload `json:"agentJson"`

	// voice
	ProfileDef json.RawMessage `json:"profileDef"`
	Request    string          `json:"request"`
	Response   string          `json:"response"`
}

func toGoldenDiags(fs []Finding) []goldenDiag {
	out := make([]goldenDiag, 0, len(fs))
	for _, f := range fs {
		var sug *goldenSuggest
		if f.Suggest != nil {
			edits := make([]goldenEdit, 0, len(f.Suggest.Edits))
			for _, e := range f.Suggest.Edits {
				edits = append(edits, goldenEdit{Start: e.Start, End: e.End, Replacement: e.Replacement})
			}
			sug = &goldenSuggest{Description: f.Suggest.Description, Edits: edits}
		}
		out = append(out, goldenDiag{
			RuleID:   f.RuleID,
			Severity: f.Severity,
			Message:  f.Message,
			Help:     f.Help,
			Start:    f.Start,
			End:      f.End,
			Suggest:  sug,
		})
	}
	return out
}

func makeAdapterFromRow(name string, opts map[string]any) Adapter {
	switch name {
	case "html":
		return HTMLAdapter()
	case "markdown":
		return MarkdownAdapter()
	case "go":
		var calls []GoMessageCall
		if raw, ok := opts["calls"].([]any); ok {
			for _, it := range raw {
				if m, ok := it.(map[string]any); ok {
					n, _ := m["name"].(string)
					idx, _ := optInt(m, "argumentIndex")
					calls = append(calls, GoMessageCall{Name: n, ArgumentIndex: idx})
				}
			}
		}
		return GoAdapter(GoAdapterOptions{Calls: calls})
	case "templ":
		return TemplAdapter(TemplAdapterOptions{})
	case "react":
		return ReactAdapter(JSXAdapterOptions{})
	case "solid":
		return SolidAdapter(JSXAdapterOptions{})
	case "astro":
		return AstroAdapter(AstroAdapterOptions{})
	default:
		return nil
	}
}

// TestFullJSParity verifies 1:1 parity between Go and JS across all 10
// default rules, all 29 NLP rules, all 7 adapters, core ignore/reporting, and
// voice profiles.
func TestFullJSParity(t *testing.T) {
	path := committedFullGolden
	if p := os.Getenv("FAIRCOPY_FULL_GOLDEN"); p != "" {
		path = p
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(zr)
	sc.Buffer(make([]byte, 1<<20), 1<<26)

	ruleCases, ruleBad := 0, 0
	adapterCases, adapterBad := 0, 0
	coreCases, voiceCases := 0, 0
	var examples []string
	addEx := func(s string) {
		if len(examples) < 30 {
			examples = append(examples, s)
		}
	}

	for sc.Scan() {
		var row fullGoldenRow
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		switch row.Kind {
		case "rule":
			ruleCases++
			var r Rule
			var ok bool
			if row.Set == "default" {
				r, ok = DefaultRule(row.ID)
			} else {
				r, ok = NLPRule(row.ID)
			}
			if !ok {
				t.Fatalf("missing rule %s/%s", row.Set, row.ID)
			}
			got := toGoldenDiags(r.Check(RuleInput{
				Text:     row.Text,
				FilePath: "test.txt",
				Options:  row.Options,
			}))
			want := row.Diagnostics
			if want == nil {
				want = []goldenDiag{}
			}
			if !reflect.DeepEqual(got, want) {
				ruleBad++
				preview := row.Text
				if len(preview) > 120 {
					preview = preview[:120] + "..."
				}
				gb, _ := json.Marshal(got)
				wb, _ := json.Marshal(want)
				addEx("RULE " + row.Set + "/" + row.ID + " on " + preview + "\n  got:  " + string(gb) + "\n  want: " + string(wb))
			}

		case "adapter":
			adapterCases++
			ad := makeAdapterFromRow(row.Adapter, row.Options)
			if ad == nil {
				t.Fatalf("unknown adapter %q", row.Adapter)
			}
			segs, err := ad.Extract(row.FilePath, row.Source)
			if err != nil {
				t.Fatalf("adapter %s(%s): %v", row.Adapter, row.FilePath, err)
			}
			got := make([]goldenSeg, 0, len(segs))
			for _, s := range segs {
				got = append(got, goldenSeg{Text: s.Text, SourceMap: s.SourceMap})
			}
			want := row.Segments
			if want == nil {
				want = []goldenSeg{}
			}
			if !reflect.DeepEqual(got, want) {
				adapterBad++
				// Find first differing segment for concise diagnostic.
				msg := "ADAPTER " + row.Adapter + " " + row.FilePath
				if len(got) != len(want) {
					msg += " segment count mismatch"
				}
				for i := 0; i < len(got) && i < len(want); i++ {
					if !reflect.DeepEqual(got[i], want[i]) {
						gb, _ := json.Marshal(got[i])
						wb, _ := json.Marshal(want[i])
						if len(gb) > 300 {
							gb = append(gb[:300], '.', '.', '.')
						}
						if len(wb) > 300 {
							wb = append(wb[:300], '.', '.', '.')
						}
						msg += "\n  seg[" + string(rune('0'+i%10)) + "] got:  " + string(gb) + "\n          want: " + string(wb)
						break
					}
				}
				if len(got) != len(want) && (len(got) == 0 || len(want) == 0) {
					gb, _ := json.Marshal(got)
					wb, _ := json.Marshal(want)
					msg += "\n  got:  " + string(gb) + "\n  want: " + string(wb)
				}
				addEx(msg)
			}

		case "core":
			coreCases++
			r1, _ := DefaultRule("no-weasel-words")
			r2, _ := DefaultRule("no-em-dash")
			res, err := LintFileWithCoverage(row.FilePath, row.Source, []Adapter{MarkdownAdapter()}, []ResolvedRule{
				{Rule: r1, Severity: "error"},
				{Rule: r2, Severity: "warn"},
			})
			if err != nil {
				t.Fatal(err)
			}
			gotCov := goldenCoverage{Adapter: res.Coverage.Adapter, Segments: res.Coverage.Segments, Characters: res.Coverage.Characters}
			if gotCov != row.Coverage {
				t.Errorf("core coverage got %+v, want %+v", gotCov, row.Coverage)
			}
			if got := toGoldenDiags(res.Diagnostics); !reflect.DeepEqual(got, row.Diagnostics) {
				t.Errorf("core diagnostics got %+v, want %+v", got, row.Diagnostics)
			}
			inputs := []ReportFileResult{{FilePath: row.FilePath, Diagnostics: res.Diagnostics, Source: row.Source}}
			if got := FormatAgentCompactWithOptions(inputs, AgentCompactOptions{IncludeFile: true, Chars: true, Snippets: "all"}); got != row.AgentCompactAll {
				t.Errorf("agentCompactAll:\ngot:  %q\nwant: %q", got, row.AgentCompactAll)
			}
			if got := FormatAgentCompactWithOptions(inputs, AgentCompactOptions{IncludeFile: false, Chars: true, Snippets: "none"}); got != row.AgentCompactNone {
				t.Errorf("agentCompactNone:\ngot:  %q\nwant: %q", got, row.AgentCompactNone)
			}
			if got := FormatAgentCompactWithOptions(inputs, AgentCompactOptions{IncludeFile: true, Chars: false, Snippets: "first", SnippetChars: 20}); got != row.AgentCompactFirst {
				t.Errorf("agentCompactFirst:\ngot:  %q\nwant: %q", got, row.AgentCompactFirst)
			}
			if got := BuildAgentJSONPayload(inputs); !reflect.DeepEqual(got, row.AgentJSON) {
				gb, _ := json.Marshal(got)
				wb, _ := json.Marshal(row.AgentJSON)
				t.Errorf("agentJson:\ngot:  %s\nwant: %s", gb, wb)
			}

		case "voice":
			voiceCases++
			vp, err := ParseVoiceProfile(row.ProfileDef)
			if err != nil {
				t.Fatalf("ParseVoiceProfile: %v", err)
			}
			got := ReviewTextWithProfiles(row.Request, vp)
			if got != row.Response {
				t.Errorf("voice %s:\ngot:  %s\nwant: %s", row.Request, got, row.Response)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("full parity: rules=%d (bad=%d) adapters=%d (bad=%d) core=%d voice=%d", ruleCases, ruleBad, adapterCases, adapterBad, coreCases, voiceCases)
	if ruleCases < 1000 || adapterCases < 15 || coreCases < 1 || voiceCases < 2 {
		t.Fatalf("unexpectedly few golden cases: rules=%d adapters=%d core=%d voice=%d", ruleCases, adapterCases, coreCases, voiceCases)
	}
	if len(examples) > 0 {
		t.Errorf("mismatches:\n%s", strings.Join(examples, "\n"))
	}
}
