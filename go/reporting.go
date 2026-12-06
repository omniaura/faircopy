package faircopy

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ReportFileResult pairs a file's source text and findings for formatting.
type ReportFileResult struct {
	FilePath    string
	Diagnostics []Finding
	Source      string
}

// DiagnosticReportItem enriches a Finding with 1-based line/column positions and snippet.
type DiagnosticReportItem struct {
	Finding
	FilePath    string
	StartLine   int
	StartColumn int
	EndLine     int
	EndColumn   int
	Snippet     string
}

// AgentCompactRuleOptions overrides formatting per rule ID.
type AgentCompactRuleOptions struct {
	Snippets     string // "", "none", "first", "all"
	Chars        *bool
	SnippetChars int
}

// AgentCompactOptions mirrors @faircopy/core's AgentCompactFormatOptions.
type AgentCompactOptions struct {
	IncludeFile  bool
	Snippets     string // default "all"
	Chars        bool
	SnippetChars int // default 140
	Rules        map[string]AgentCompactRuleOptions
}

// AgentJSONError is one entry in AgentJSONPayload.Errors.
type AgentJSONError struct {
	FilePath    string  `json:"filePath,omitempty"`
	RuleID      string  `json:"ruleId"`
	Severity    string  `json:"severity"`
	Message     string  `json:"message"`
	Help        *string `json:"help"`
	Start       int     `json:"start"`
	End         int     `json:"end"`
	StartLine   int     `json:"startLine"`
	StartColumn int     `json:"startColumn"`
	EndLine     int     `json:"endLine"`
	EndColumn   int     `json:"endColumn"`
	Snippet     string  `json:"snippet"`
}

// AgentJSONPayload mirrors @faircopy/core's AgentJsonPayload.
type AgentJSONPayload struct {
	Tool         string           `json:"tool"`
	ErrorCount   int              `json:"errorCount"`
	WarningCount int              `json:"warningCount"`
	IssueCount   int              `json:"issueCount"`
	Errors       []AgentJSONError `json:"errors"`
}

// OffsetToLineCol converts a UTF-16 offset into source to 1-based line and column.
func OffsetToLineCol(source string, offset int) (int, int) {
	units := []rune(newJSText(source).units)
	return lineCol(units, offset)
}

// CollectDiagnosticReportItems mirrors @faircopy/core's collectDiagnosticReportItems.
func CollectDiagnosticReportItems(results []ReportFileResult) []DiagnosticReportItem {
	var items []DiagnosticReportItem
	for _, res := range results {
		jt := newJSText(res.Source)
		units := []rune(jt.units)
		for _, d := range res.Diagnostics {
			sl, sc := lineCol(units, d.Start)
			endOff := d.End - 1
			if endOff < d.Start {
				endOff = d.Start
			}
			el, ec := lineCol(units, endOff)
			snip := collapseWhitespace(jt.sliceUnits(d.Start, d.End))
			if snip == "" {
				snip = "(empty span)"
			}
			items = append(items, DiagnosticReportItem{
				Finding:     d,
				FilePath:    res.FilePath,
				StartLine:   sl,
				StartColumn: sc,
				EndLine:     el,
				EndColumn:   ec,
				Snippet:     snip,
			})
		}
	}
	return items
}

// FormatAgentCompactWithOptions mirrors @faircopy/core's formatAgentCompact.
func FormatAgentCompactWithOptions(results []ReportFileResult, opts AgentCompactOptions) string {
	items := CollectDiagnosticReportItems(results)
	if len(items) == 0 {
		return "faircopy errors=0 warnings=0"
	}
	var order []string
	grouped := map[string][]DiagnosticReportItem{}
	errs, warns := 0, 0
	for _, it := range items {
		if _, ok := grouped[it.RuleID]; !ok {
			order = append(order, it.RuleID)
		}
		grouped[it.RuleID] = append(grouped[it.RuleID], it)
		switch it.Severity {
		case "error":
			errs++
		case "warn":
			warns++
		}
	}
	lines := []string{"faircopy errors=" + strconv.Itoa(errs) + " warnings=" + strconv.Itoa(warns) + " rules=" + strconv.Itoa(len(order))}
	for _, ruleID := range order {
		ruleItems := grouped[ruleID]
		sev := ruleItems[0].Severity
		if sev == "" {
			sev = "error"
		}
		lines = append(lines, "rule="+ruleID+" count="+strconv.Itoa(len(ruleItems))+" severity="+sev)
		for idx, it := range ruleItems {
			lines = append(lines, formatAgentCompactLocation(it, idx, opts))
			if idx == 0 {
				lines = append(lines, "  msg="+it.Message)
				if it.Help != "" {
					lines = append(lines, "  help="+it.Help)
				}
			}
		}
	}
	return strings.Join(lines, "\n")
}

// BuildAgentJSONPayload mirrors @faircopy/core's buildAgentJsonPayload.
func BuildAgentJSONPayload(results []ReportFileResult) AgentJSONPayload {
	items := CollectDiagnosticReportItems(results)
	errs, warns := 0, 0
	out := make([]AgentJSONError, 0, len(items))
	for _, it := range items {
		switch it.Severity {
		case "error":
			errs++
		case "warn":
			warns++
		}
		var helpPtr *string
		if it.Help != "" {
			h := it.Help
			helpPtr = &h
		}
		out = append(out, AgentJSONError{
			FilePath:    it.FilePath,
			RuleID:      it.RuleID,
			Severity:    it.Severity,
			Message:     it.Message,
			Help:        helpPtr,
			Start:       it.Start,
			End:         it.End,
			StartLine:   it.StartLine,
			StartColumn: it.StartColumn,
			EndLine:     it.EndLine,
			EndColumn:   it.EndColumn,
			Snippet:     it.Snippet,
		})
	}
	return AgentJSONPayload{
		Tool:         "faircopy",
		ErrorCount:   errs,
		WarningCount: warns,
		IssueCount:   len(items),
		Errors:       out,
	}
}

func formatAgentCompactLocation(item DiagnosticReportItem, index int, opts AgentCompactOptions) string {
	loc := strconv.Itoa(item.StartLine) + ":" + strconv.Itoa(item.StartColumn) + "-" +
		strconv.Itoa(item.EndLine) + ":" + strconv.Itoa(item.EndColumn)
	if opts.IncludeFile && item.FilePath != "" {
		loc = item.FilePath + ":" + loc
	}
	line := "  at=" + loc
	chars := opts.Chars
	if ro, ok := opts.Rules[item.RuleID]; ok && ro.Chars != nil {
		chars = *ro.Chars
	}
	if chars {
		line += " chars=" + strconv.Itoa(item.Start) + ".." + strconv.Itoa(item.End)
	}
	mode := opts.Snippets
	if mode == "" {
		mode = "all"
	}
	if ro, ok := opts.Rules[item.RuleID]; ok && ro.Snippets != "" {
		mode = ro.Snippets
	}
	if mode == "all" || (mode == "first" && index == 0) {
		maxLen := opts.SnippetChars
		if maxLen <= 0 {
			maxLen = 140
		}
		if ro, ok := opts.Rules[item.RuleID]; ok && ro.SnippetChars > 0 {
			maxLen = ro.SnippetChars
		}
		b, _ := json.Marshal(truncateUTF16(item.Snippet, maxLen))
		line += " span=" + string(b)
	}
	return line
}

func collapseWhitespace(s string) string {
	return strings.TrimFunc(reJSWhitespace.ReplaceAllLiteralString(s, " "), isJSSpace)
}

func truncateUTF16(s string, max int) string {
	if max <= 0 {
		max = 180
	}
	jt := newJSText(s)
	if jt.n <= max {
		return s
	}
	cut := max - 3
	if cut < 0 {
		cut = 0
	}
	trimmed := strings.TrimRightFunc(jt.sliceUnits(0, cut), isJSSpace)
	return trimmed + "..."
}
