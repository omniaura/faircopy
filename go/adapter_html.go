package faircopy

import (
	stdhtml "html"
	"regexp"
	"strconv"
	"strings"
)

// Port of packages/html/src/index.ts (@faircopy/html).

var (
	htmlSkipTags = map[string]bool{
		"script": true, "style": true, "code": true, "pre": true, "kbd": true,
		"samp": true, "template": true, "svg": true, "math": true, "noscript": true,
	}
	htmlBlockTags = map[string]bool{
		"address": true, "article": true, "aside": true, "blockquote": true, "br": true,
		"caption": true, "dd": true, "details": true, "div": true, "dl": true, "dt": true,
		"fieldset": true, "figcaption": true, "figure": true, "footer": true, "form": true,
		"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
		"header": true, "hr": true, "li": true, "main": true, "nav": true, "ol": true,
		"p": true, "section": true, "summary": true, "table": true, "td": true, "th": true,
		"tr": true, "ul": true,
	}
	htmlVoidTags = map[string]bool{
		"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true,
		"img": true, "input": true, "link": true, "meta": true, "param": true, "source": true,
		"track": true, "wbr": true,
	}
	htmlRawTextTags = map[string]bool{
		"script": true, "style": true, "textarea": true, "title": true, "xmp": true, "noscript": true,
	}
	reHTMLURLOrEmail = regexp.MustCompile(foldASCII(`(?:(?:https?|ftp)://|www\.|mailto:)[^` + jsSpace + `<>]+|\b[A-Za-z0-9_.%+-]+@[A-Za-z0-9.-]+\.[a-z]{2,}\b`))
	reHTMLEntityTok  = regexp.MustCompile(`&(?:#[xX][0-9a-fA-F]+;?|#[0-9]+;?|[a-zA-Z][a-zA-Z0-9]*;?)|\r\n?|[\s\S]`)
)

type htmlAdapter struct{}

// HTMLAdapter extracts visible static prose from HTML fragments and documents.
func HTMLAdapter() Adapter { return htmlAdapter{} }

func (htmlAdapter) Name() string         { return "@faircopy/html" }
func (htmlAdapter) Extensions() []string { return []string{".html", ".htm"} }

func (htmlAdapter) Extract(_ string, source string) ([]ExtractedText, error) {
	return extractHTML(source), nil
}

type htmlAttr struct {
	name  string
	value string
}

func parseHTMLOpenTag(raw string) (tagName string, attrs []htmlAttr, selfClosing bool) {
	// raw starts with '<' and ends with '>'
	n := len(raw)
	i := 1
	for i < n && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f') {
		i++
	}
	start := i
	for i < n && ((raw[i] >= 'a' && raw[i] <= 'z') || (raw[i] >= 'A' && raw[i] <= 'Z') || (raw[i] >= '0' && raw[i] <= '9') || raw[i] == '-' || raw[i] == ':') {
		i++
	}
	tagName = strings.ToLower(raw[start:i])
	for i < n {
		for i < n && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f') {
			i++
		}
		if i >= n || raw[i] == '>' {
			break
		}
		if raw[i] == '/' {
			if i+1 < n && raw[i+1] == '>' {
				selfClosing = true
				break
			}
			i++
			continue
		}
		aStart := i
		for i < n && raw[i] != '=' && raw[i] != '>' && raw[i] != '/' && raw[i] != ' ' && raw[i] != '\t' && raw[i] != '\n' && raw[i] != '\r' && raw[i] != '\f' {
			i++
		}
		aName := strings.ToLower(raw[aStart:i])
		for i < n && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f') {
			i++
		}
		aVal := ""
		if i < n && raw[i] == '=' {
			i++
			for i < n && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f') {
				i++
			}
			if i < n && (raw[i] == '"' || raw[i] == '\'') {
				q := raw[i]
				i++
				vStart := i
				for i < n && raw[i] != q {
					i++
				}
				aVal = stdhtml.UnescapeString(raw[vStart:i])
				if i < n {
					i++
				}
			} else {
				vStart := i
				for i < n && raw[i] != ' ' && raw[i] != '\t' && raw[i] != '\n' && raw[i] != '\r' && raw[i] != '\f' && raw[i] != '>' {
					i++
				}
				aVal = stdhtml.UnescapeString(raw[vStart:i])
			}
		}
		if aName != "" {
			attrs = append(attrs, htmlAttr{name: aName, value: aVal})
		}
	}
	return tagName, attrs, selfClosing
}

func htmlTagShouldSkip(tagName string, attrs []htmlAttr) bool {
	if htmlSkipTags[tagName] {
		return true
	}
	for _, a := range attrs {
		if a.name == "data-faircopy-ignore" || a.name == "hidden" || (a.name == "aria-hidden" && a.value == "true") {
			return true
		}
	}
	return false
}

func decodeHTMLEntityToken(tok string) string {
	// Ensure trailing semicolon for numeric entities without one (matching entities decodeHTML).
	if strings.HasPrefix(tok, "&#") {
		body := strings.TrimSuffix(tok[2:], ";")
		var cp int64
		var err error
		if strings.HasPrefix(body, "x") || strings.HasPrefix(body, "X") {
			cp, err = strconv.ParseInt(body[1:], 16, 32)
		} else {
			cp, err = strconv.ParseInt(body, 10, 32)
		}
		if err == nil && cp > 0 && cp <= 0x10ffff {
			return string(rune(cp))
		}
	}
	return stdhtml.UnescapeString(tok)
}

func extractHTML(source string) []ExtractedText {
	t := newJSText(source)
	u := []rune(t.units)

	var results []ExtractedText
	var curUnits []rune
	var curMap []int
	flush := func() {
		if len(curUnits) > 0 {
			txt := fromUnits(string(curUnits))
			if strings.TrimFunc(txt, isJSSpace) != "" {
				results = append(results, ExtractedText{
					Text:      txt,
					SourceMap: append([]int(nil), curMap...),
					Meta:      map[string]any{"type": "html-prose"},
				})
			}
		}
		curUnits = curUnits[:0]
		curMap = curMap[:0]
	}

	appendTextRange := func(start, end int) {
		if end <= start {
			return
		}
		raw := t.sliceUnits(start, end)
		rt := newJSText(raw)
		for _, loc := range reHTMLEntityTok.FindAllStringIndex(raw, -1) {
			tok := raw[loc[0]:loc[1]]
			tokUnitStart := rt.unitAt[loc[0]]
			var dec string
			if strings.HasPrefix(tok, "&") {
				dec = decodeHTMLEntityToken(tok)
			} else if tok == "\r\n" || tok == "\r" {
				dec = "\n"
			} else {
				dec = tok
			}
			dt := []rune(newJSText(dec).units)
			for i, r := range dt {
				curUnits = append(curUnits, r)
				off := start + tokUnitStart
				if dec == tok {
					off += i
				}
				curMap = append(curMap, off)
			}
		}
	}

	type frame struct {
		tag  string
		skip bool
	}
	var stack []frame
	inSkip := func() bool {
		for _, f := range stack {
			if f.skip {
				return true
			}
		}
		return false
	}

	// Scan HTML tokens preserving exact UTF-16 offsets.
	textStart := 0
	for i := 0; i < len(u); {
		if u[i] != '<' {
			i++
			continue
		}
		// HTML comment <!-- ... -->
		if unitsHasPrefix(u, i, "<!--") {
			if !inSkip() {
				appendTextRange(textStart, i)
			}
			cl := unitsIndex(u, i+4, "-->")
			if cl == -1 {
				i = len(u)
			} else {
				i = cl + 3
			}
			textStart = i
			continue
		}
		// Doctype or bogus declaration <!...> or <?...>
		if i+1 < len(u) && (u[i+1] == '!' || u[i+1] == '?') {
			if !inSkip() {
				appendTextRange(textStart, i)
			}
			cl := unitsIndex(u, i+2, ">")
			if cl == -1 {
				i = len(u)
			} else {
				i = cl + 1
			}
			textStart = i
			continue
		}
		// Closing tag </name ...>
		if i+1 < len(u) && u[i+1] == '/' && i+2 < len(u) && ((u[i+2] >= 'a' && u[i+2] <= 'z') || (u[i+2] >= 'A' && u[i+2] <= 'Z')) {
			cl := unitsIndex(u, i+2, ">")
			if cl == -1 {
				i++
				continue
			}
			if !inSkip() {
				appendTextRange(textStart, i)
			}
			nameEnd := i + 2
			for nameEnd < cl && !isJSSpace(u[nameEnd]) {
				nameEnd++
			}
			tagName := strings.ToLower(t.sliceUnits(i+2, nameEnd))
			if htmlBlockTags[tagName] {
				flush()
			}
			for k := len(stack) - 1; k >= 0; k-- {
				if stack[k].tag == tagName {
					stack = stack[:k]
					break
				}
			}
			i = cl + 1
			textStart = i
			continue
		}
		// Opening tag <name ...>
		if i+1 < len(u) && ((u[i+1] >= 'a' && u[i+1] <= 'z') || (u[i+1] >= 'A' && u[i+1] <= 'Z')) {
			// Find closing '>' respecting quotes.
			j := i + 1
			var q rune
			for j < len(u) {
				if q != 0 {
					if u[j] == q {
						q = 0
					}
				} else {
					if u[j] == '"' || u[j] == '\'' {
						q = u[j]
					} else if u[j] == '>' {
						break
					}
				}
				j++
			}
			if j >= len(u) {
				i++
				continue
			}
			if !inSkip() {
				appendTextRange(textStart, i)
			}
			rawTag := t.sliceUnits(i, j+1)
			tagName, attrs, selfClosing := parseHTMLOpenTag(rawTag)
			skip := htmlTagShouldSkip(tagName, attrs)
			if skip || htmlBlockTags[tagName] {
				flush()
			}
			i = j + 1
			// Raw text / RCDATA elements (<script>, <style>, <noscript>, <title>, <textarea>, <xmp>):
			// scan straight to matching </tag>, preserving raw-text boundaries while extracting
			// non-skipped elements (title, textarea, xmp) just like parse5 + @faircopy/html.
			if htmlRawTextTags[tagName] && !selfClosing {
				closeNeedle := "</" + tagName
				contentStart := i
				contentEnd := len(u)
				i = len(u)
				for k := contentStart; k < len(u); k++ {
					if u[k] == '<' && k+len(closeNeedle) <= len(u) && strings.EqualFold(t.sliceUnits(k, k+len(closeNeedle)), closeNeedle) {
						after := k + len(closeNeedle)
						if after < len(u) && u[after] != '>' && u[after] != '/' && !isJSSpace(u[after]) {
							continue
						}
						for after < len(u) && u[after] != '>' {
							after++
						}
						contentEnd = k
						if after < len(u) {
							i = after + 1
						}
						break
					}
				}
				if !skip && !inSkip() {
					appendTextRange(contentStart, contentEnd)
				}
				textStart = i
				continue
			}
			if !selfClosing && !htmlVoidTags[tagName] {
				stack = append(stack, frame{tag: tagName, skip: skip})
			}
			textStart = i
			continue
		}
		i++
	}
	if !inSkip() {
		appendTextRange(textStart, len(u))
	}
	flush()

	// Split out URL and email spans completely, matching @faircopy/html.
	var final []ExtractedText
	for _, seg := range results {
		st := newJSText(seg.Text)
		start := 0
		push := func(end int) {
			if end <= start {
				return
			}
			txt := st.sliceUnits(start, end)
			if strings.TrimFunc(txt, isJSSpace) != "" {
				final = append(final, ExtractedText{
					Text:      txt,
					SourceMap: append([]int(nil), seg.SourceMap[start:end]...),
					Meta:      seg.Meta,
				})
			}
		}
		for _, m := range execAll(st, reHTMLURLOrEmail) {
			push(m[0])
			start = m[1]
		}
		push(st.n)
	}
	return final
}
