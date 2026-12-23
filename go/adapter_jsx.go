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
	p := &jsxParser{a: a, t: t, u: u, nodeEnds: map[int]int{}, braceEnds: map[int]int{}}
	p.scanJS(0, len(u))
	return p.out, nil
}

type jsxParser struct {
	a   *jsxAdapter
	t   *jsText
	u   []rune
	out []ExtractedText
	// measuring counts the scans that only look for where something ends, and
	// so extract nothing. What they find is kept in the maps, so a nested
	// element is measured once however deep it is.
	measuring int
	nodeEnds  map[int]int
	braceEnds map[int]int
}

func (p *jsxParser) push(text string, sourceMap []int, meta map[string]any) {
	if p.measuring > 0 || strings.TrimFunc(text, isJSSpace) == "" {
		return
	}
	p.out = append(p.out, ExtractedText{Text: text, SourceMap: sourceMap, Meta: meta})
}

// measureNode finds the end of the JSX element at start without extracting it.
func (p *jsxParser) measureNode(start, limit int) (int, bool) {
	if end, ok := p.nodeEnds[start]; ok {
		return end, end > start
	}
	p.measuring++
	end, ok := p.parseJSXNode(start, limit)
	p.measuring--
	if !ok {
		end = start
	}
	p.nodeEnds[start] = end
	return end, ok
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

// decodeJSString reads the string or the template without `${}` at start, with
// the source offset of each UTF-16 unit of its value.
func (p *jsxParser) decodeJSString(start, limit int) (val string, sourceMap []int, end int, ok bool) {
	if start >= limit {
		return "", nil, start, false
	}
	q := p.u[start]
	if q != '"' && q != '\'' && q != '`' {
		return "", nil, start, false
	}
	var out []rune
	add := func(r rune, at int) {
		if r >= 0x10000 && r < highStandIn {
			r -= 0x10000
			out = append(out, highStandIn+(r>>10), lowStandIn+(r&0x3FF))
			sourceMap = append(sourceMap, at, at)
			return
		}
		out = append(out, r)
		sourceMap = append(sourceMap, at)
	}
	hex := func(from, to int) (rune, bool) {
		if from >= to || to > limit {
			return 0, false
		}
		cp, err := strconv.ParseInt(string(p.u[from:to]), 16, 32)
		return rune(cp), err == nil && cp >= 0 && cp <= 0x10FFFF
	}
	for i := start + 1; i < limit; i++ {
		ch := p.u[i]
		if ch == q {
			return fromUnits(string(out)), sourceMap, i + 1, true
		}
		if ch == '\n' || ch == '\r' {
			if q != '`' {
				return "", nil, start, false
			}
			add('\n', i)
			if ch == '\r' && i+1 < limit && p.u[i+1] == '\n' {
				i++
			}
			continue
		}
		if q == '`' && ch == '$' && i+1 < limit && p.u[i+1] == '{' {
			return "", nil, start, false
		}
		if ch != '\\' {
			add(ch, i)
			continue
		}
		at := i
		i++
		if i >= limit {
			return "", nil, start, false
		}
		switch p.u[i] {
		case 'n':
			add('\n', at)
		case 'r':
			add('\r', at)
		case 't':
			add('\t', at)
		case 'b':
			add('\b', at)
		case 'f':
			add('\f', at)
		case 'v':
			add('\v', at)
		case '\n', 0x2028, 0x2029:
			// A line continuation adds nothing.
		case '\r':
			if i+1 < limit && p.u[i+1] == '\n' {
				i++
			}
		case 'u':
			from, to, last := i+1, i+5, i+4
			if from < limit && p.u[from] == '{' {
				from++
				to = from
				for to < limit && p.u[to] != '}' && p.u[to] != q {
					to++
				}
				last = to
			}
			if cp, ok := hex(from, to); ok {
				add(cp, at)
				i = last
			} else {
				add('u', at)
			}
		case 'x':
			if cp, ok := hex(i+1, i+3); ok {
				add(cp, at)
				i += 2
			} else {
				add('x', at)
			}
		default:
			add(p.u[i], at)
		}
	}
	return "", nil, start, false
}

// jsxEntities are the character references JSX knows: the HTML 4 names. Any
// other name stays as written.
var jsxEntities = func() map[string]bool {
	names := map[string]bool{}
	for _, name := range strings.Fields(`
	AElig Aacute Acirc Agrave Alpha Aring Atilde Auml Beta Ccedil Chi Dagger
	Delta ETH Eacute Ecirc Egrave Epsilon Eta Euml Gamma Iacute Icirc Igrave
	Iota Iuml Kappa Lambda Mu Ntilde Nu OElig Oacute Ocirc Ograve Omega Omicron
	Oslash Otilde Ouml Phi Pi Prime Psi Rho Scaron Sigma THORN Tau Theta Uacute
	Ucirc Ugrave Upsilon Uuml Xi Yacute Yuml Zeta aacute acirc acute aelig
	agrave alefsym alpha amp and ang apos aring asymp atilde auml bdquo beta
	brvbar bull cap ccedil cedil cent chi circ clubs cong copy crarr cup curren
	dArr dagger darr deg delta diams divide eacute ecirc egrave empty emsp ensp
	epsilon equiv eta eth euml euro exist fnof forall frac12 frac14 frac34 frasl
	gamma ge gt hArr harr hearts hellip iacute icirc iexcl igrave image infin
	int iota iquest isin iuml kappa lArr lambda lang laquo larr lceil ldquo le
	lfloor lowast loz lrm lsaquo lsquo lt macr mdash micro middot minus mu nabla
	nbsp ndash ne ni not notin nsub ntilde nu oacute ocirc oelig ograve oline
	omega omicron oplus or ordf ordm oslash otilde otimes ouml para part permil
	perp phi pi piv plusmn pound prime prod prop psi quot rArr radic rang raquo
	rarr rceil rdquo real reg rfloor rho rlm rsaquo rsquo sbquo scaron sdot sect
	shy sigma sigmaf sim spades sub sube sum sup sup1 sup2 sup3 supe szlig tau
	there4 theta thetasym thinsp thorn tilde times trade uArr uacute uarr ucirc
	ugrave uml upsih upsilon uuml weierp xi yacute yen yuml zeta zwj zwnj
	`) {
		names[name] = true
	}
	return names
}()

// decodeMarkup reads JSX text or the inside of an attribute's quotes, with the
// source offset of each UTF-16 unit of its value.
func (p *jsxParser) decodeMarkup(start, end int, joinCRLF bool) (string, []int) {
	var out []rune
	var sourceMap []int
	for i := start; i < end; i++ {
		if joinCRLF && p.u[i] == '\r' && i+1 < end && p.u[i+1] == '\n' {
			out = append(out, '\n')
			sourceMap = append(sourceMap, i)
			i++
			continue
		}
		if p.u[i] == '&' {
			// Babel gives up on a reference longer than ten units.
			semi := i + 1
			for semi < end && semi <= i+10 && p.u[semi] != ';' {
				semi++
			}
			if semi < end && semi <= i+10 && p.u[semi] == ';' {
				token := string(p.u[i : semi+1])
				decoded := token
				if name := string(p.u[i+1 : semi]); jsxEntities[name] || strings.HasPrefix(name, "#") {
					decoded = decodeHTMLEntityToken(token)
				}
				if decoded != token {
					for _, r := range newJSText(decoded).units {
						out = append(out, r)
						sourceMap = append(sourceMap, i)
					}
					i = semi
					continue
				}
			}
		}
		out = append(out, p.u[i])
		sourceMap = append(sourceMap, i)
	}
	return fromUnits(string(out)), sourceMap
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
	if end, ok := p.braceEnds[openPos]; ok && end <= limit {
		return end
	}
	end := p.matchBrace(openPos, limit)
	p.braceEnds[openPos] = end
	return end
}

func (p *jsxParser) matchBrace(openPos, limit int) int {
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
			_, _, end, ok := p.decodeJSString(i, limit)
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
		if next := p.skipRegExp(i, limit); next > i {
			i = next
			continue
		}
		// An element's text can hold quotes and braces that aren't code.
		if ch == '<' && p.prevTokenAllowsJSX(i) {
			if end, ok := p.measureNode(i, limit); ok {
				i = end
				continue
			}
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

func (p *jsxParser) skipSpaces(i, limit int) int {
	for i < limit && isJSSpace(p.u[i]) {
		i++
	}
	return i
}

// skipRegExp returns the end of the regular expression at i, or i when the
// slash there divides. A quote or a brace inside one isn't code.
func (p *jsxParser) skipRegExp(i, limit int) int {
	if p.u[i] != '/' || !p.prevTokenAllowsJSX(i) {
		return i
	}
	inClass := false
	for k := i + 1; k < limit && p.u[k] != '\n'; k++ {
		switch ch := p.u[k]; {
		case ch == '\\':
			k++
		case ch == '[':
			inClass = true
		case ch == ']':
			inClass = false
		case ch == '/' && !inClass:
			return k + 1
		}
	}
	return i
}

// lineCommentBefore finds where a `//` comment that covers i starts, or -1. It
// reads the line up to i, so that a `//` inside a string isn't taken for one.
func (p *jsxParser) lineCommentBefore(i int) int {
	first := i
	for first > 0 && p.u[first-1] != '\n' {
		first--
	}
	quote := rune(0)
	for k := first; k < i; k++ {
		switch ch := rune(p.u[k]); {
		case quote != 0 && ch == '\\':
			k++
		case quote != 0:
			if ch == quote {
				quote = 0
			}
		case ch == '"' || ch == '\'' || ch == '`':
			quote = ch
		case ch == '/' && p.u[k+1] == '/' && (k == first || p.u[k-1] != ':'):
			return k
		}
	}
	return -1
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
		if comment := p.lineCommentBefore(i); comment >= 0 {
			i = comment - 1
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
			_, _, end, ok := p.decodeJSString(i, limit)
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
		if next := p.skipRegExp(i, limit); next > i {
			i = next
			continue
		}
		if ch == '<' && p.prevTokenAllowsJSX(i) {
			if end, ok := p.parseJSXNode(i, limit); ok {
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

// topLevel calls visit at each unit of code in [start, end) that is outside
// strings, comments, brackets and elements, until visit returns false.
func (p *jsxParser) topLevel(start, end int, visit func(i int) bool) {
	depth := 0
	for i := start; i < end; {
		if next := p.skipWSAndComments(i, end); next > i {
			i = next
			continue
		}
		ch := p.u[i]
		if ch == '"' || ch == '\'' {
			if _, _, next, ok := p.decodeJSString(i, end); ok {
				i = next
				continue
			}
		}
		if ch == '`' {
			i = p.skipTemplateLiteralRaw(i, end)
			continue
		}
		if next := p.skipRegExp(i, end); next > i {
			i = next
			continue
		}
		if ch == '{' {
			i = p.findMatchingBrace(i, end)
			continue
		}
		if ch == '<' && p.prevTokenAllowsJSX(i) {
			if next, ok := p.measureNode(i, end); ok {
				i = next
				continue
			}
		}
		if ch == '(' || ch == '[' {
			depth++
		} else if ch == ')' || ch == ']' {
			depth--
		} else if depth == 0 && !visit(i) {
			return
		}
		i++
	}
}

// scanShown reads an expression whose value is shown on the page: a string,
// either side of a condition, a fallback, and any JSX inside it. A template
// with `${}` is left out, because its text isn't known here.
func (p *jsxParser) scanShown(start, end int, meta func() map[string]any) {
	start = p.skipWSAndComments(start, end)
	if start >= end {
		return
	}
	if val, sourceMap, next, ok := p.decodeJSString(start, end); ok && p.skipWSAndComments(next, end) == end {
		p.push(val, sourceMap, meta())
		return
	}
	if p.u[start] == '(' {
		// Unwrap parentheses around the whole expression.
		depth, wraps := 0, false
		for i := start; i < end; {
			ch := p.u[i]
			if ch == '(' {
				depth++
			} else if ch == ')' {
				depth--
				if depth == 0 {
					wraps = p.skipWSAndComments(i+1, end) == end
					if wraps {
						p.scanShown(start+1, i, meta)
					}
					break
				}
			} else if ch == '"' || ch == '\'' || ch == '`' {
				if ch == '`' {
					i = p.skipTemplateLiteralRaw(i, end)
					continue
				}
				if _, _, next, ok := p.decodeJSString(i, end); ok {
					i = next
					continue
				}
			} else if ch == '{' {
				i = p.findMatchingBrace(i, end)
				continue
			} else if ch == '<' && p.prevTokenAllowsJSX(i) {
				if next, ok := p.measureNode(i, end); ok {
					i = next
					continue
				}
			} else if next := p.skipWSAndComments(i, end); next > i {
				i = next
				continue
			}
			i++
		}
		if wraps {
			return
		}
	}

	question, colon, nested := -1, -1, 0
	fallback, and := -1, -1
	arrow := false
	p.topLevel(start, end, func(i int) bool {
		is := func(op string) bool { return unitsHasPrefix(p.u, i, op) }
		before := func(r rune) bool { return i > start && p.u[i-1] == r }
		switch {
		case question < 0 && is("=>"):
			arrow = true
			return false
		case is("??") || is("||"):
			if question < 0 {
				fallback = i
			}
		case is("&&"):
			if question < 0 {
				and = i
			}
		case is("?") && !is("?.") && !before('?'):
			if question < 0 {
				question = i
			} else {
				nested++
			}
		case is(":") && question >= 0:
			if nested == 0 {
				colon = i
				return false
			}
			nested--
		}
		return true
	})
	switch {
	case arrow:
		p.scanJS(start, end)
	case colon >= 0:
		p.scanJS(start, question)
		p.scanShown(question+1, colon, meta)
		p.scanShown(colon+1, end, meta)
	case fallback >= 0:
		// The left of `||` and `??` is shown. The left of `&&` is a condition.
		p.scanShown(start, fallback, meta)
		p.scanShown(fallback+2, end, meta)
	case and >= 0:
		p.scanJS(start, and)
		p.scanShown(and+2, end, meta)
	default:
		p.scanJS(start, end)
	}
}

func (p *jsxParser) parseJSXNode(start, limit int) (int, bool) {
	// Fragment <> ... </>
	if unitsHasPrefix(p.u, start, "<>") {
		end := p.parseJSXChildren(start+2, limit, "")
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
		name       string
		start, end int // inside the quotes or braces
		isString   bool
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
				// No escapes here, and the string may run over lines.
				end := unitsIndex(p.u, i+1, string(p.u[i]))
				if end == -1 || end >= limit {
					return start, false
				}
				attrs = append(attrs, parsedAttr{name: aName, start: i + 1, end: end, isString: true})
				i = end + 1
			} else if p.u[i] == '{' {
				end := p.findMatchingBrace(i, limit)
				attrs = append(attrs, parsedAttr{name: aName, start: i + 1, end: end - 1})
				i = end
			} else {
				return start, false
			}
		}
	}

	skip := hasIgnore || (tagIdent != "" && p.a.skipTags[tagLower])
	if skip {
		p.measuring++
		defer func() { p.measuring-- }()
	}
	propsAreCode := p.a.solidMode && tagIdent != "" && solidControlFlow[tagIdent]
	if p.measuring == 0 {
		for _, attr := range attrs {
			isProse := p.a.lintProseProps && !propsAreCode && p.a.proseProps[attr.name]
			meta := func() map[string]any { return map[string]any{"type": "jsx-attr", "prop": attr.name} }
			switch {
			case attr.isString && isProse:
				val, sourceMap := p.decodeMarkup(attr.start, attr.end, false)
				p.push(val, sourceMap, meta())
			case attr.isString:
			case isProse:
				p.scanShown(attr.start, attr.end, meta)
			default:
				p.scanJS(attr.start, attr.end)
			}
		}
	}

	if selfClosing {
		return i, true
	}
	return p.parseJSXChildren(i, limit, fullName), true
}

func (p *jsxParser) parseJSXChildren(start, limit int, tagName string) int {
	textStart := start
	flushText := func(end int) {
		if p.measuring > 0 || end <= textStart {
			return
		}
		val, sourceMap := p.decodeMarkup(textStart, end, true)
		p.push(val, sourceMap, map[string]any{"type": "jsx-text"})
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
			if end, ok := p.parseJSXNode(i, limit); ok {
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
			if p.measuring == 0 {
				if p.a.lintExpressionStrings {
					p.scanShown(i+1, end-1, func() map[string]any {
						return map[string]any{"type": "jsx-expression-string"}
					})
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
