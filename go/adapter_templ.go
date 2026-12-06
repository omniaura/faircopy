package faircopy

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Port of packages/templ/src/index.ts (@faircopy/templ).

// TemplAdapterOptions configures TemplAdapter.
type TemplAdapterOptions struct {
	LintGoStrings  *bool    // default true
	LintAttributes *bool    // default true
	Attributes     []string // custom prose attributes when non-empty
	SkipTags       []string
}

var (
	defaultTemplProseAttrs = []string{"alt", "aria-description", "aria-label", "placeholder", "title"}
	defaultTemplSkipTags   = []string{"script", "style", "code", "pre", "kbd"}
	templVoidTags          = map[string]bool{
		"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true,
		"img": true, "input": true, "link": true, "meta": true, "param": true, "source": true,
		"track": true, "wbr": true,
	}
)

type templAdapter struct {
	lintGoStrings  bool
	lintAttributes bool
	proseAttrs     []string
	skipTags       map[string]bool
}

// TemplAdapter extracts visible HTML text, prose attributes, and prose Go
// string literals from .templ files.
func TemplAdapter(opts TemplAdapterOptions) Adapter {
	lintGo := true
	if opts.LintGoStrings != nil {
		lintGo = *opts.LintGoStrings
	}
	lintAttr := true
	if opts.LintAttributes != nil {
		lintAttr = *opts.LintAttributes
	}
	attrs := defaultTemplProseAttrs
	if len(opts.Attributes) > 0 {
		attrs = make([]string, len(opts.Attributes))
		for i, a := range opts.Attributes {
			attrs[i] = strings.ToLower(a)
		}
	}
	skip := map[string]bool{}
	for _, s := range defaultTemplSkipTags {
		skip[s] = true
	}
	for _, s := range opts.SkipTags {
		skip[strings.ToLower(s)] = true
	}
	return &templAdapter{
		lintGoStrings:  lintGo,
		lintAttributes: lintAttr,
		proseAttrs:     attrs,
		skipTags:       skip,
	}
}

func (a *templAdapter) Name() string         { return "@faircopy/templ" }
func (a *templAdapter) Extensions() []string { return []string{".templ"} }

var (
	reTemplURLPrefix   = regexp.MustCompile(`(?i)^(?:https?:|mailto:|tel:|file:|cid:|#)`)
	reTemplCodeToken   = regexp.MustCompile(`^[\w./:@-]+$`)
	reTemplSingleWord  = regexp.MustCompile(`^\p{L}+[.!?]?$`)
	reTemplCSSDecl     = regexp.MustCompile(`(?:^|\s)[a-z-]+\s*:`)
	reTemplTagHead     = regexp.MustCompile(`^<` + sp + `*(\/)?` + sp + `*([A-Za-z][\w:-]*)\b`)
	reTemplDeclStart   = regexp.MustCompile(`^<![A-Za-z]`)
	reTemplSelfClose   = regexp.MustCompile(`/` + sp + `*>$`)
	reTemplControlLine = regexp.MustCompile(`^(?:(?:if|for|switch)\b.*\{|(?:case\b.*|default)` + sp + `*:|else(?:` + sp + `+if\b.*)?` + sp + `*\{|[{}]+)$`)
	reTemplIgnoreAttr  = regexp.MustCompile(`(?i)\bdata-faircopy-ignore(?:` + sp + `|=|>|/)`)
)

func templLooksLikeProse(text string) bool {
	val := strings.TrimFunc(text, isJSSpace)
	if val == "" {
		return false
	}
	hasLetter := false
	for _, r := range val {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}
	if !hasLetter {
		return false
	}
	if reTemplURLPrefix.MatchString(val) {
		return false
	}
	if reTemplCodeToken.MatchString(val) && !reTemplSingleWord.MatchString(val) {
		return false
	}
	if strings.Contains(val, ";") && reTemplCSSDecl.MatchString(val) {
		return false
	}
	return true
}

type templTag struct {
	start, end  int
	name        string
	closing     bool
	selfClosing bool
	source      string
}

func templFindTag(t *jsText, u []rune, start int) *templTag {
	if unitsHasPrefix(u, start, "<!--") {
		cl := unitsIndex(u, start+4, "-->")
		end := len(u)
		if cl != -1 {
			end = cl + 3
		}
		return &templTag{start: start, end: end, selfClosing: true, source: t.sliceUnits(start, end)}
	}
	rest := t.units[t.uByteAt[start]:]
	head := reTemplTagHead.FindStringSubmatch(rest)
	if head == nil && !reTemplDeclStart.MatchString(rest) {
		return nil
	}
	var quote rune
	escaped := false
	braceDepth := 0
	for i := start + 1; i < len(u); i++ {
		ch := u[i]
		if quote != 0 {
			if quote != '`' && !escaped && ch == '\\' {
				escaped = true
				continue
			}
			if !escaped && ch == quote {
				quote = 0
			}
			escaped = false
			continue
		}
		if ch == '"' || ch == '\'' || ch == '`' {
			quote = ch
			continue
		}
		if ch == '{' {
			braceDepth++
			continue
		}
		if ch == '}' && braceDepth > 0 {
			braceDepth--
			continue
		}
		if ch != '>' || braceDepth != 0 {
			continue
		}
		end := i + 1
		tagSrc := t.sliceUnits(start, end)
		name := ""
		closing := false
		if head != nil {
			closing = head[1] != ""
			name = strings.ToLower(head[2])
		}
		return &templTag{
			start:       start,
			end:         end,
			name:        name,
			closing:     closing,
			selfClosing: reTemplSelfClose.MatchString(tagSrc),
			source:      tagSrc,
		}
	}
	return nil
}

func templSkipBalanced(u []rune, start int, open, closeCh rune, limit int) int {
	depth := 0
	var quote rune
	escaped := false
	for i := start; i < limit; i++ {
		ch := u[i]
		if quote != 0 {
			if quote != '`' && !escaped && ch == '\\' {
				escaped = true
				continue
			}
			if !escaped && ch == quote {
				quote = 0
			}
			escaped = false
			continue
		}
		if ch == '"' || ch == '\'' || ch == '`' {
			quote = ch
			continue
		}
		if ch == open {
			depth++
		}
		if ch == closeCh {
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return limit
}

func templSplitVisibleText(t *jsText, u []rune, start, end int) []unitRange {
	var ranges []unitRange
	chunkStart := start
	flush := func(chunkEnd int) {
		if chunkStart < chunkEnd {
			ranges = append(ranges, unitRange{start: chunkStart, end: chunkEnd})
		}
	}
	for i := start; i < end; {
		if unitsHasPrefix(u, i, "{/*") {
			flush(i)
			cl := unitsIndex(u, i+3, "*/}")
			if cl == -1 || cl >= end {
				i = end
			} else {
				i = cl + 3
			}
			chunkStart = i
			continue
		}
		if u[i] == '{' {
			flush(i)
			i = templSkipBalanced(u, i, '{', '}', end)
			chunkStart = i
			continue
		}
		if u[i] == '@' {
			flush(i)
			i++
			for i < end && (isASCIIWord(u[i]) || u[i] == '.') {
				i++
			}
			for i < end && isJSSpace(u[i]) {
				i++
			}
			if i < end && u[i] == '(' {
				i = templSkipBalanced(u, i, '(', ')', end)
			}
			chunkStart = i
			continue
		}
		i++
	}
	flush(end)

	var lines []unitRange
	for _, rng := range ranges {
		lineStart := rng.start
		for cur := rng.start; cur <= rng.end; cur++ {
			if cur != rng.end && u[cur] != '\n' {
				continue
			}
			val := strings.TrimFunc(t.sliceUnits(lineStart, cur), isJSSpace)
			if val != "" && !reTemplControlLine.MatchString(val) {
				lines = append(lines, unitRange{start: lineStart, end: cur})
			}
			lineStart = cur + 1
		}
	}
	return lines
}

func templExtractAttribute(tag *templTag, attrName string) *ExtractedText {
	// Match (?:^|\s)attrName\s*=\s*(["'])(.*?)\1 with case-insensitive name & dotall.
	re := regexp.MustCompile(`(?is)(?:^|` + sp + `)` + escapeRegexLiteral(attrName) + sp + `*=` + sp + `*("([^"]*)"|'([^']*)')`)
	tt := newJSText(tag.source)
	loc := re.FindStringSubmatchIndex(tt.units)
	if loc == nil {
		return nil
	}
	valStartByte, valEndByte := loc[4], loc[5]
	if valStartByte < 0 {
		valStartByte, valEndByte = loc[6], loc[7]
	}
	if valStartByte < 0 || valEndByte <= valStartByte {
		return nil
	}
	vs := tt.unitOfUnitsByte(valStartByte)
	ve := tt.unitOfUnitsByte(valEndByte)
	val := tt.sliceUnits(vs, ve)
	if !templLooksLikeProse(val) {
		return nil
	}
	n := ve - vs
	smap := make([]int, n)
	for i := 0; i < n; i++ {
		smap[i] = tag.start + vs + i
	}
	return &ExtractedText{
		Text:      val,
		SourceMap: smap,
		Meta:      map[string]any{"type": "html-attribute", "attribute": attrName},
	}
}

func templDecodeGoString(u []rune, start int, quote rune) goLiteral {
	var outUnits []rune
	var smap []int
	appendStr := func(val string, srcOff int) {
		ut := []rune(newJSText(val).units)
		outUnits = append(outUnits, ut...)
		for range ut {
			smap = append(smap, srcOff)
		}
	}
	for i := start + 1; i < len(u); {
		if u[i] == quote {
			return goLiteral{end: i + 1, text: fromUnits(string(outUnits)), sourceMap: smap}
		}
		if quote == '`' || u[i] != '\\' {
			outUnits = append(outUnits, u[i])
			smap = append(smap, i)
			i++
			continue
		}
		escStart := i
		width := 2
		var decoded string
		hasDecoded := false
		if i+1 < len(u) {
			kind := u[i+1]
			if r, ok := goSimpleEscapes[kind]; ok {
				decoded = string(r)
				hasDecoded = true
			} else if kind == 'x' && i+4 <= len(u) && isHexUnit(u[i+2]) && isHexUnit(u[i+3]) {
				cp, _ := strconv.ParseInt(string(u[i+2:i+4]), 16, 32)
				decoded = string(rune(cp))
				hasDecoded = true
				width = 4
			} else if (kind == 'u' || kind == 'U') && i+2 < len(u) {
				digits := 4
				if kind == 'U' {
					digits = 8
				}
				if i+2+digits <= len(u) {
					okHex := true
					for k := 0; k < digits; k++ {
						if !isHexUnit(u[i+2+k]) {
							okHex = false
							break
						}
					}
					if okHex {
						width = 2 + digits
						cp, _ := strconv.ParseInt(string(u[i+2:i+width]), 16, 32)
						if cp <= 0x10ffff && !(cp >= 0xd800 && cp <= 0xdfff) {
							decoded = string(rune(cp))
							hasDecoded = true
						}
					}
				}
			} else if isOctalUnit(kind) && i+4 <= len(u) && isOctalUnit(u[i+2]) && isOctalUnit(u[i+3]) {
				width = 4
				cp, _ := strconv.ParseInt(string(u[i+1:i+4]), 8, 32)
				decoded = string(rune(cp))
				hasDecoded = true
			}
		}
		if !hasDecoded {
			end := i + width
			if end > len(u) {
				end = len(u)
			}
			decoded = fromUnits(string(u[i:end]))
			width = end - i
		}
		appendStr(decoded, escStart)
		i += width
	}
	return goLiteral{end: len(u), text: fromUnits(string(outUnits)), sourceMap: smap}
}

func inUnitRanges(offset int, ranges []unitRange) bool {
	for _, r := range ranges {
		if offset >= r.start && offset < r.end {
			return true
		}
	}
	return false
}

func (a *templAdapter) Extract(_ string, source string) ([]ExtractedText, error) {
	t := newJSText(source)
	u := []rune(t.units)

	var tags []*templTag
	var tagRanges []unitRange
	for i := 0; i < len(u); i++ {
		if u[i] != '<' {
			continue
		}
		tag := templFindTag(t, u, i)
		if tag == nil {
			continue
		}
		tags = append(tags, tag)
		tagRanges = append(tagRanges, unitRange{start: tag.start, end: tag.end})
		i = tag.end - 1
	}

	var extractions []ExtractedText
	var visibleRanges []unitRange
	var skipRanges []unitRange
	type stackEntry struct {
		name  string
		skip  bool
		start int
	}
	var stack []stackEntry
	prevEnd := 0

	for _, tag := range tags {
		skipping := false
		for _, s := range stack {
			if s.skip {
				skipping = true
				break
			}
		}
		if len(stack) > 0 && !skipping && prevEnd < tag.start {
			for _, rng := range templSplitVisibleText(t, u, prevEnd, tag.start) {
				raw := t.sliceUnits(rng.start, rng.end)
				trimL := strings.TrimLeftFunc(raw, isJSSpace)
				trimR := strings.TrimRightFunc(raw, isJSSpace)
				leading := utf16Len(raw) - utf16Len(trimL)
				trailing := utf16Len(raw) - utf16Len(trimR)
				ts, te := rng.start+leading, rng.end-trailing
				if te > ts {
					txt := t.sliceUnits(ts, te)
					if templLooksLikeProse(txt) {
						smap := make([]int, te-ts)
						for k := range smap {
							smap[k] = ts + k
						}
						extractions = append(extractions, ExtractedText{
							Text:      txt,
							SourceMap: smap,
							Meta:      map[string]any{"type": "html-text"},
						})
						visibleRanges = append(visibleRanges, unitRange{start: smap[0], end: smap[len(smap)-1] + 1})
					}
				}
			}
		}
		if tag.name != "" && !tag.closing && !skipping && a.lintAttributes {
			for _, attr := range a.proseAttrs {
				if ex := templExtractAttribute(tag, attr); ex != nil {
					extractions = append(extractions, *ex)
				}
			}
		}
		if tag.name != "" && tag.closing {
			match := -1
			for k := len(stack) - 1; k >= 0; k-- {
				if stack[k].name == tag.name {
					match = k
					break
				}
			}
			if match != -1 {
				for _, entry := range stack[match:] {
					if entry.skip {
						skipRanges = append(skipRanges, unitRange{start: entry.start, end: tag.end})
					}
				}
				stack = stack[:match]
			}
		} else if tag.name != "" && !tag.selfClosing && !templVoidTags[tag.name] {
			ignored := reTemplIgnoreAttr.MatchString(tag.source)
			stack = append(stack, stackEntry{name: tag.name, skip: a.skipTags[tag.name] || ignored, start: tag.start})
		}
		prevEnd = tag.end
	}
	for _, entry := range stack {
		if entry.skip {
			skipRanges = append(skipRanges, unitRange{start: entry.start, end: len(u)})
		}
	}

	if a.lintGoStrings {
		for i := 0; i < len(u); {
			if inUnitRanges(i, tagRanges) || inUnitRanges(i, skipRanges) {
				i++
				continue
			}
			if after := goSkipComment(u, i); after != i {
				i = after
				continue
			}
			q := u[i]
			if q != '"' && q != '`' {
				i++
				continue
			}
			dec := templDecodeGoString(u, i, q)
			if !inUnitRanges(i+1, visibleRanges) && templLooksLikeProse(dec.text) {
				qKind := "interpreted"
				if q == '`' {
					qKind = "raw"
				}
				extractions = append(extractions, ExtractedText{
					Text:      dec.text,
					SourceMap: dec.sourceMap,
					Meta:      map[string]any{"type": "go-string", "quote": qKind},
				})
			}
			i = dec.end
		}
	}

	sort.SliceStable(extractions, func(i, j int) bool {
		a0, b0 := 0, 0
		if len(extractions[i].SourceMap) > 0 {
			a0 = extractions[i].SourceMap[0]
		}
		if len(extractions[j].SourceMap) > 0 {
			b0 = extractions[j].SourceMap[0]
		}
		return a0 < b0
	})
	return extractions, nil
}
