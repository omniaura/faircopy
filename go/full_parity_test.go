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

func jsxOptionsFromRow(opts map[string]any) JSXAdapterOptions {
	var out JSXAdapterOptions
	if v, ok := opts["lintExpressionStrings"].(bool); ok {
		out.LintExpressionStrings = &v
	}
	list := func(v any) (names []string) {
		items, _ := v.([]any)
		for _, item := range items {
			names = append(names, item.(string))
		}
		return names
	}
	if v, ok := opts["lintProseProps"].(map[string]any); ok {
		out.ProseProps = list(v["props"])
	}
	out.SkipTags = list(opts["skipTags"])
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
		return ReactAdapter(jsxOptionsFromRow(opts))
	case "solid":
		return SolidAdapter(jsxOptionsFromRow(opts))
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
		case "rule", "passage":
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
			var found []Finding
			if row.Kind == "rule" {
				found = r.Check(RuleInput{Text: row.Text, FilePath: "test.txt", Options: row.Options})
			} else {
				var err error
				found, err = LintFile("test.txt", row.Text, []Adapter{wholeTextAdapter{}},
					[]ResolvedRule{{Rule: r, Severity: "warn", Options: row.Options}})
				if err != nil {
					t.Fatal(err)
				}
			}
			got := toGoldenDiags(found)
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

		default:
			t.Fatalf("unknown golden row kind %q", row.Kind)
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

func TestVoiceProfileNonPhraseOverridePreservesRule(t *testing.T) {
	pr, err := CreatePresetProfile(ChatProfileID, map[string]RuleSetting{
		"no-em-dash": {Severity: "error", Allow: []string{"anything"}},
	})
	if err != nil {
		t.Fatalf("CreatePresetProfile: %v", err)
	}
	pr.id = "custom-emdash"
	pr.inner.id = "custom-emdash"
	got := ReviewTextWithProfiles(`{"version":1,"text":"Hello — world.","profile":"custom-emdash"}`, pr)
	if !strings.Contains(got, `rule=no-em-dash`) {
		t.Fatalf("expected no-em-dash finding to be preserved, got: %s", got)
	}
}

func TestVoiceProfileAllowListExactCaseFolding(t *testing.T) {
	vp, err := ParseVoiceProfile([]byte(`{
		"version": 1,
		"id": "exact-space",
		"rules": {
			"chat-no-formal-language": ["warn", {
				"phrases": ["Kindly  respond"],
				"allow": ["kindly respond"]
			}]
		}
	}`))
	if err != nil {
		t.Fatalf("ParseVoiceProfile: %v", err)
	}
	got := ReviewTextWithProfiles(`{"version":1,"text":"Kindly respond tomorrow.","profile":"exact-space"}`, vp)
	if !strings.Contains(got, `rule=chat-no-formal-language`) {
		t.Fatalf("expected phrase with double space not to be suppressed by single-space allow entry, got: %s", got)
	}
}

func TestNoEmDashOptions(t *testing.T) {
	r, ok := DefaultRule("no-em-dash")
	if !ok {
		t.Fatal("missing no-em-dash")
	}
	text := "a — b – c -- d"
	// Default: only em-dash.
	if got := r.Check(RuleInput{Text: text}); len(got) != 1 || got[0].Message != "use a sentence break instead of an em-dash" {
		t.Fatalf("default findings: %+v", got)
	}
	// Map options: en-dash + double-hyphen.
	gotMap := r.Check(RuleInput{Text: text, Options: map[string]any{"flagEnDash": true, "flagDoubleHyphen": true}})
	if len(gotMap) != 3 {
		t.Fatalf("expected 3 findings with map options, got %d: %+v", len(gotMap), gotMap)
	}
	if gotMap[1].Message != "use a hyphen instead of an en-dash" || gotMap[1].Start != 6 || gotMap[1].End != 7 {
		t.Fatalf("unexpected en-dash finding: %+v", gotMap[1])
	}
	if gotMap[2].Message != "use a sentence break instead of --" || gotMap[2].Start != 10 || gotMap[2].End != 12 {
		t.Fatalf("unexpected double-hyphen finding: %+v", gotMap[2])
	}
	// Struct options.
	gotStruct := r.Check(RuleInput{Text: text, Options: NoEmDashOptions{FlagEnDash: true, FlagDoubleHyphen: true}})
	if !reflect.DeepEqual(gotStruct, gotMap) {
		t.Fatalf("struct options mismatch:\ngot:  %+v\nwant: %+v", gotStruct, gotMap)
	}
}

func TestHTMLRawTextElementsExtracted(t *testing.T) {
	src := `<title>Hello &amp; <b>world</b></title><textarea>Draft <em>copy</em></textarea><xmp>Raw <tag> text</xmp><script>const x = "skip";</script><style>.a { color: red; }</style>`
	segs, err := HTMLAdapter().Extract("page.html", src)
	if err != nil {
		t.Fatal(err)
	}
	var joined strings.Builder
	for _, s := range segs {
		joined.WriteString(s.Text)
	}
	out := joined.String()
	for _, want := range []string{"Hello & <b>world</b>", "Draft <em>copy</em>", "Raw <tag> text"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in extracted HTML prose, got %q", want, out)
		}
	}
	for _, unwanted := range []string{"const x", "color: red"} {
		if strings.Contains(out, unwanted) {
			t.Fatalf("unexpected script/style text %q in extracted HTML prose: %q", unwanted, out)
		}
	}
}

func TestJSXBracedUnicodeEscapeAndLiteralLessThan(t *testing.T) {
	src := `export function C() { return <div>{"caf\u{1F600}"}<span>a < b</span></div> }`
	segs, err := ReactAdapter(JSXAdapterOptions{}).Extract("C.tsx", src)
	if err != nil {
		t.Fatal(err)
	}
	foundEmoji := false
	spanTexts := []string{}
	for _, s := range segs {
		if s.Text == "caf😀" {
			foundEmoji = true
		}
		if strings.Contains(s.Text, "a ") || strings.Contains(s.Text, "< b") {
			spanTexts = append(spanTexts, s.Text)
		}
	}
	if !foundEmoji {
		t.Fatalf("expected braced unicode escape caf😀 in segments: %+v", segs)
	}
	if strings.Join(spanTexts, "") != "a < b" {
		t.Fatalf("expected non-duplicated JSX literal '<' text %q, got %v", "a < b", spanTexts)
	}
}

func TestMarkdownAutolinkSourceMapping(t *testing.T) {
	src := "---\ntitle: Demo\n---\n\nVisit <https://example.com> soon.\n"
	segs, err := MarkdownAdapter().Extract("doc.md", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(segs) != 2 {
		t.Fatalf("expected 2 segments around autolink, got %d: %+v", len(segs), segs)
	}
	wantBefore := strings.Index(src, "Visit")
	wantAfter := strings.Index(src, " soon.")
	if segs[0].SourceMap[0] != wantBefore {
		t.Fatalf("before-autolink start got %d, want %d", segs[0].SourceMap[0], wantBefore)
	}
	if segs[1].SourceMap[0] != wantAfter {
		t.Fatalf("after-autolink start got %d, want %d", segs[1].SourceMap[0], wantAfter)
	}
}
