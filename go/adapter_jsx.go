package faircopy

import (
	"strconv"
	"strings"
)

// Port of packages/react/src/index.ts (@faircopy/react) and
// packages/solid/src/index.ts (@faircopy/solid).

// JSXAdapterOptions configures ReactAdapter and SolidAdapter.
type JSXAdapterOptions struct {
	LintExpressionStrings *bool    // default true
	LintProseProps        *bool    // default true
	ProseProps            []string // custom prose prop names when non-empty
	SkipTags              []string
}

var (
	defaultJSXProseProps = []string{
		"label", "placeholder", "alt", "title", "aria-label",
		"aria-description", "tooltip", "description",
	}
	defaultJSXSkipTags = []string{"script", "style", "code", "pre", "kbd"}
	solidControlFlow   = map[string]bool{
		"Show": true, "For": true, "Switch": true, "Match": true,
		"Dynamic": true, "Portal": true, "ErrorBoundary": true,
	}
)

type jsxAdapter struct {
	name                  string
	solidMode             bool
	lintExpressionStrings bool
	lintProseProps        bool
	proseProps            map[string]bool
	skipTags              map[string]bool
}

func newJSXAdapter(name string, solidMode bool, opts JSXAdapterOptions) Adapter {
	lintExpr := true
	if opts.LintExpressionStrings != nil {
		lintExpr = *opts.LintExpressionStrings
	}
	lintProps := true
	if opts.LintProseProps != nil {
		lintProps = *opts.LintProseProps
	}
	props := map[string]bool{}
	srcProps := defaultJSXProseProps
	if len(opts.ProseProps) > 0 {
		srcProps = opts.ProseProps
	}
	for _, p := range srcProps {
		props[p] = true
	}
	skip := map[string]bool{}
	for _, s := range defaultJSXSkipTags {
		skip[strings.ToLower(s)] = true
	}
	for _, s := range opts.SkipTags {
		skip[strings.ToLower(s)] = true
	}
	return &jsxAdapter{
		name:                  name,
		solidMode:             solidMode,
		lintExpressionStrings: lintExpr,
		lintProseProps:        lintProps,
		proseProps:            props,
		skipTags:              skip,
	}
}

// ReactAdapter extracts visible JSX text, prose props, and expression string
// literals from .tsx and .jsx files.
func ReactAdapter(opts JSXAdapterOptions) Adapter {
	return newJSXAdapter("@faircopy/react", false, opts)
}

// SolidAdapter extracts visible JSX text, prose props (skipping SolidJS
// control-flow component props), and expression string literals from .tsx/.jsx.
func SolidAdapter(opts JSXAdapterOptions) Adapter {
	return newJSXAdapter("@faircopy/solid", true, opts)
}

func (a *jsxAdapter) Name() string         { return a.name }
func (a *jsxAdapter) Extensions() []string { return []string{".tsx", ".jsx"} }

func (a *jsxAdapter) Extract(_ string, source string) ([]ExtractedText, error) {
	t := newJSText(source)
	u := []rune(t.units)
	p := &jsxParser{a: a, t: t, u: u}
	p.scanJS(0, len(u))
	return p.out, nil
}

type jsxParser struct {
	a   *jsxAdapter
	t   *jsText
	u   []rune
	out []ExtractedText
}

func (p *jsxParser) skipWSAndComments(i, limit int) int {
	for i < limit {
		if isJSSpace(p.u[i]) {
			i++
			continue
		}
		if unitsHasPrefix(p.u, i, "//") {
			nl := unitsIndex(p.u, i+2, "\n")
			if nl == -1 || nl >= limit {
				return limit
			}
			i = nl + 1
			continue
		}
		if unitsHasPrefix(p.u, i, "/*") {
			cl := unitsIndex(p.u, i+2, "*/")
			if cl == -1 || cl >= limit {
				return limit
			}
			i = cl + 2
			continue
		}
		break
	}
	return i
}

func (p *jsxParser) decodeJSString(start, limit int) (val string, end int, ok bool) {
	if start >= limit {
		return "", start, false
	}
	q := p.u[start]
	if q != '"' && q != '\'' {
		return "", start, false
	}
	var out []rune
	for i := start + 1; i < limit; i++ {
		ch := p.u[i]
		if ch == q {
			return fromUnits(string(out)), i + 1, true
		}
		if ch == '\n' || ch == '\r' {
			return "", start, false
		}
		if ch != '\\' {
			out = append(out, ch)
			continue
		}
		if i+1 >= limit {
			return "", start, false
		}
		i++
		switch p.u[i] {
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'v':
			out = append(out, '\v')
		case '\\', '\'', '"':
			out = append(out, p.u[i])
		case 'u':
			if i+1 < limit && p.u[i+1] == '{' {
				end := i + 2
				for end < limit && p.u[end] != '}' && p.u[end] != q {
					end++
				}
				if end < limit && p.u[end] == '}' && end > i+2 {
					digits := string(p.u[i+2 : end])
					valid := true
					for _, d := range digits {
						if !((d >= '0' && d <= '9') || (d >= 'a' && d <= 'f') || (d >= 'A' && d <= 'F')) {
							valid = false
							break
						}
					}
					if valid {
						trimmed := strings.TrimLeft(digits, "0")
						if trimmed == "" {
							trimmed = "0"
						}
						if len(trimmed) <= 6 {
							if cp, err := strconv.ParseInt(trimmed, 16, 32); err == nil && cp <= 0x10FFFF {
								out = append(out, rune(cp))
								i = end
								continue
							}
						}
					}
				}
			} else if i+5 <= limit {
				if cp, err := strconv.ParseInt(string(p.u[i+1:i+5]), 16, 32); err == nil {
					out = append(out, rune(cp))
					i += 4
					continue
				}
			}
			out = append(out, p.u[i])
		case 'x':
			if i+3 <= limit {
				if cp, err := strconv.ParseInt(string(p.u[i+1:i+3]), 16, 32); err == nil {
					out = append(out, rune(cp))
					i += 2
					continue
				}
			}
			out = append(out, p.u[i])
		default:
			out = append(out, p.u[i])
		}
	}
	return "", start, false
}

func (p *jsxParser) skipTemplateLiteral(i, limit int) int {
	// p.u[i] == '`'
	i++
	for i < limit {
		if p.u[i] == '\\' {
			i += 2
			continue
		}
		if p.u[i] == '`' {
			return i + 1
		}
		if p.u[i] == '$' && i+1 < limit && p.u[i+1] == '{' {
			i = p.scanBalancedBraces(i+1, limit)
			continue
		}
		i++
	}
	return limit
}

func (p *jsxParser) scanBalancedBraces(openPos, limit int) int {
	// openPos points at '{'. Scan inside for nested JSX too.
	end := p.findMatchingBrace(openPos, limit)
	p.scanJS(openPos+1, end-1)
	return end
}

func (p *jsxParser) findMatchingBrace(openPos, limit int) int {
	depth := 0
	for i := openPos; i < limit; {
		if unitsHasPrefix(p.u, i, "//") {
			nl := unitsIndex(p.u, i+2, "\n")
			if nl == -1 || nl >= limit {
				return limit
			}
			i = nl + 1
			continue
		}
		if unitsHasPrefix(p.u, i, "/*") {
			cl := unitsIndex(p.u, i+2, "*/")
			if cl == -1 || cl >= limit {
				return limit
			}
			i = cl + 2
			continue
		}
		ch := p.u[i]
		if ch == '"' || ch == '\'' {
			_, end, ok := p.decodeJSString(i, limit)
			if ok {
				i = end
				continue
			}
			i++
			continue
		}
		if ch == '`' {
			i = p.skipTemplateLiteralRaw(i, limit)
			continue
		}
		if ch == '{' {
			depth++
		} else if ch == '}' {
			depth--
			if depth == 0 {
				return i + 1
			}
		}
		i++
	}
	return limit
}

func (p *jsxParser) skipTemplateLiteralRaw(i, limit int) int {
	i++
	for i < limit {
		if p.u[i] == '\\' {
			i += 2
			continue
		}
		if p.u[i] == '`' {
			return i + 1
		}
		if p.u[i] == '$' && i+1 < limit && p.u[i+1] == '{' {
			i = p.findMatchingBrace(i+1, limit)
			continue
		}
		i++
	}
	return limit
}

func isJSXIdentStart(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || r == '$'
}

func isJSXIdentPart(r rune) bool {
	return isJSXIdentStart(r) || (r >= '0' && r <= '9') || r == '-'
}

// prevTokenAllowsJSX checks whether '<' can begin a JSX element/fragment
// (versus a TypeScript generic or less-than comparison).
func (p *jsxParser) prevTokenAllowsJSX(ltPos int) bool {
	i := ltPos - 1
	for i >= 0 {
		if isJSSpace(p.u[i]) {
			i--
			continue
		}
		if i >= 1 && p.u[i-1] == '*' && p.u[i] == '/' {
			// skip backwards over block comment
			k := i - 2
			for k >= 1 && !(p.u[k-1] == '/' && p.u[k] == '*') {
				k--
			}
			i = k - 2
			continue
		}
		break
	}
	if i < 0 {
		return true
	}
	ch := p.u[i]
	switch ch {
	case '(', '[', '{', ',', ';', ':', '?', '=', '&', '|', '!', '>', '+':
		return true
	}
	if isJSXIdentPart(ch) {
		end := i + 1
		for i >= 0 && isJSXIdentPart(p.u[i]) {
			i--
		}
		word := p.t.sliceUnits(i+1, end)
		switch word {
		case "return", "case", "default", "yield", "await", "export", "else", "do":
			return true
		}
		return false
	}
	return false
}

func (p *jsxParser) scanJS(start, limit int) {
	for i := start; i < limit; {
		if unitsHasPrefix(p.u, i, "//") {
			nl := unitsIndex(p.u, i+2, "\n")
			if nl == -1 || nl >= limit {
				return
			}
			i = nl + 1
			continue
		}
		if unitsHasPrefix(p.u, i, "/*") {
			cl := unitsIndex(p.u, i+2, "*/")
			if cl == -1 || cl >= limit {
				return
			}
			i = cl + 2
			continue
		}
		ch := p.u[i]
		if ch == '"' || ch == '\'' {
			_, end, ok := p.decodeJSString(i, limit)
			if ok {
				i = end
				continue
			}
			i++
			continue
		}
		if ch == '`' {
			i = p.skipTemplateLiteral(i, limit)
			continue
		}
		if ch == '<' && p.prevTokenAllowsJSX(i) {
			if end, ok := p.parseJSXNode(i, limit, false); ok {
				i = end
				continue
			}
		}
		i++
	}
}

func buildUnitSourceMap(start, length int) []int {
	m := make([]int, length)
	for i := range m {
		m[i] = start + i
	}
	return m
}

func (p *jsxParser) parseJSXNode(start, limit int, skipping bool) (int, bool) {
	// Fragment <> ... </>
	if unitsHasPrefix(p.u, start, "<>") {
		end := p.parseJSXChildren(start+2, limit, "", skipping)
		return end, true
	}
	if start+1 >= limit || !isJSXIdentStart(p.u[start+1]) {
		return start, false
	}
	// Read tag name (may include dots or colon, e.g. Foo.Bar)
	i := start + 1
	nameStart := i
	for i < limit && (isJSXIdentPart(p.u[i]) || p.u[i] == '.' || p.u[i] == ':') {
		i++
	}
	fullName := p.t.sliceUnits(nameStart, i)
	// Reject TypeScript generic type params like `<T extends Foo>` or `<Foo, Bar>`
	// when followed by `extends` or `,` immediately.
	ws := p.skipWSAndComments(i, limit)
	if ws < limit && p.u[ws] == ',' {
		return start, false
	}
	if unitsHasPrefix(p.u, ws, "extends") && (ws+7 >= limit || isJSSpace(p.u[ws+7])) {
		return start, false
	}

	tagIdent := fullName
	isMember := strings.Contains(fullName, ".")
	if isMember {
		tagIdent = ""
	}
	tagLower := strings.ToLower(tagIdent)

	type parsedAttr struct {
		name      string
		val       string
		valStart  int
		hasString bool
	}
	var attrs []parsedAttr
	hasIgnore := false
	selfClosing := false

	// Parse attributes until '>' or '/>'
	i = ws
	for i < limit {
		i = p.skipWSAndComments(i, limit)
		if i >= limit {
			return start, false
		}
		if p.u[i] == '>' {
			i++
			break
		}
		if p.u[i] == '/' && i+1 < limit && p.u[i+1] == '>' {
			selfClosing = true
			i += 2
			break
		}
		// Spread attribute {...props}
		if p.u[i] == '{' {
			end := p.findMatchingBrace(i, limit)
			if end <= i {
				return start, false
			}
			i = end
			continue
		}
		if !isJSXIdentStart(p.u[i]) {
			return start, false
		}
		aStart := i
		for i < limit && (isJSXIdentPart(p.u[i]) || p.u[i] == ':') {
			i++
		}
		aName := p.t.sliceUnits(aStart, i)
		if aName == "data-faircopy-ignore" {
			hasIgnore = true
		}
		i = p.skipWSAndComments(i, limit)
		if i < limit && p.u[i] == '=' {
			i = p.skipWSAndComments(i+1, limit)
			if i >= limit {
				return start, false
			}
			if p.u[i] == '"' || p.u[i] == '\'' {
				val, end, ok := p.decodeJSString(i, limit)
				if !ok {
					return start, false
				}
				attrs = append(attrs, parsedAttr{name: aName, val: val, valStart: i + 1, hasString: true})
				i = end
			} else if p.u[i] == '{' {
				end := p.findMatchingBrace(i, limit)
				// Also scan attribute expression for nested JSX (e.g. fallback={<p>...</p>})
				if !skipping {
					p.scanJS(i+1, end-1)
				}
				i = end
			} else {
				return start, false
			}
		}
	}

	shouldSkip := skipping || (tagIdent != "" && p.a.skipTags[tagLower]) || hasIgnore
	isSolidCF := p.a.solidMode && tagIdent != "" && solidControlFlow[tagIdent]
	if !shouldSkip && !isSolidCF && p.a.lintProseProps {
		for _, attr := range attrs {
			if !attr.hasString || !p.a.proseProps[attr.name] {
				continue
			}
			if strings.TrimFunc(attr.val, isJSSpace) == "" {
				continue
			}
			p.out = append(p.out, ExtractedText{
				Text:      attr.val,
				SourceMap: buildUnitSourceMap(attr.valStart, utf16Len(attr.val)),
				Meta:      map[string]any{"type": "jsx-attr", "prop": attr.name},
			})
		}
	}

	if selfClosing {
		return i, true
	}
	end := p.parseJSXChildren(i, limit, fullName, shouldSkip)
	return end, true
}

func (p *jsxParser) parseJSXChildren(start, limit int, tagName string, skipping bool) int {
	textStart := start
	flushText := func(end int) {
		if skipping || end <= textStart {
			return
		}
		txt := p.t.sliceUnits(textStart, end)
		if strings.TrimFunc(txt, isJSSpace) == "" {
			return
		}
		p.out = append(p.out, ExtractedText{
			Text:      txt,
			SourceMap: buildUnitSourceMap(textStart, end-textStart),
			Meta:      map[string]any{"type": "jsx-text"},
		})
	}
	for i := start; i < limit; {
		if p.u[i] == '<' {
			// Closing tag </tagName> or </>
			if i+1 < limit && p.u[i+1] == '/' {
				flushText(i)
				cl := unitsIndex(p.u, i+2, ">")
				if cl == -1 || cl >= limit {
					return limit
				}
				closeName := strings.TrimFunc(p.t.sliceUnits(i+2, cl), isJSSpace)
				if closeName == tagName {
					return cl + 1
				}
				// Mismatched close: consume and continue
				i = cl + 1
				textStart = i
				continue
			}
			flushText(i)
			if end, ok := p.parseJSXNode(i, limit, skipping); ok {
				i = end
				textStart = i
				continue
			}
			textStart = i
			i++
			continue
		}
		if p.u[i] == '{' {
			flushText(i)
			end := p.findMatchingBrace(i, limit)
			if !skipping {
				innerStart := p.skipWSAndComments(i+1, end-1)
				if p.a.lintExpressionStrings && innerStart < end-1 && (p.u[innerStart] == '"' || p.u[innerStart] == '\'') {
					if val, strEnd, ok := p.decodeJSString(innerStart, end-1); ok && p.skipWSAndComments(strEnd, end-1) == end-1 {
						if strings.TrimFunc(val, isJSSpace) != "" {
							p.out = append(p.out, ExtractedText{
								Text:      val,
								SourceMap: buildUnitSourceMap(innerStart+1, utf16Len(val)),
								Meta:      map[string]any{"type": "jsx-expression-string"},
							})
						}
					} else {
						p.scanJS(i+1, end-1)
					}
				} else {
					p.scanJS(i+1, end-1)
				}
			}
			i = end
			textStart = i
			continue
		}
		i++
	}
	flushText(limit)
	return limit
}
