package faircopy

import (
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Port of packages/go/src/index.ts (@faircopy/go).

// GoMessageCall identifies a function or method call and argument index holding user-facing copy.
type GoMessageCall struct {
	Name          string
	ArgumentIndex int
}

// GoAdapterOptions configures GoAdapter.
type GoAdapterOptions struct {
	Calls           []GoMessageCall
	FormatFunctions []string // default ["Sprintf"]
}

type goAdapter struct {
	calls           map[string]int
	formatFunctions map[string]bool
}

// GoAdapter extracts static string literals from configured Go function calls.
func GoAdapter(opts GoAdapterOptions) Adapter {
	calls := make(map[string]int, len(opts.Calls))
	for _, c := range opts.Calls {
		parts := strings.Split(c.Name, ".")
		calls[parts[len(parts)-1]] = c.ArgumentIndex
	}
	fmtFns := opts.FormatFunctions
	if len(fmtFns) == 0 {
		fmtFns = []string{"Sprintf"}
	}
	fmts := make(map[string]bool, len(fmtFns))
	for _, fn := range fmtFns {
		parts := strings.Split(fn, ".")
		fmts[parts[len(parts)-1]] = true
	}
	return &goAdapter{calls: calls, formatFunctions: fmts}
}

func (a *goAdapter) Name() string         { return "@faircopy/go" }
func (a *goAdapter) Extensions() []string { return []string{".go"} }

func (a *goAdapter) Extract(_ string, source string) ([]ExtractedText, error) {
	t := newJSText(source)
	units := []rune(t.units)
	return extractGoMessages(units, a.calls, a.formatFunctions), nil
}

var goSimpleEscapes = map[rune]rune{
	'a': '\a', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r',
	't': '\t', 'v': '\v', '\\': '\\', '"': '"', '\'': '\'',
}

type goLiteral struct {
	end       int
	text      string
	sourceMap []int
}

type unitRange struct {
	start, end int
}

func unitsHasPrefix(u []rune, pos int, s string) bool {
	rs := []rune(s)
	if pos+len(rs) > len(u) {
		return false
	}
	for i, r := range rs {
		if u[pos+i] != r {
			return false
		}
	}
	return true
}

func unitsIndex(u []rune, start int, s string) int {
	rs := []rune(s)
	for i := start; i+len(rs) <= len(u); i++ {
		ok := true
		for j, r := range rs {
			if u[i+j] != r {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func goSkipComment(u []rune, start int) int {
	if unitsHasPrefix(u, start, "//") {
		nl := unitsIndex(u, start+2, "\n")
		if nl == -1 {
			return len(u)
		}
		return nl + 1
	}
	if unitsHasPrefix(u, start, "/*") {
		cl := unitsIndex(u, start+2, "*/")
		if cl == -1 {
			return len(u)
		}
		return cl + 2
	}
	return start
}

func goQuotedEnd(u []rune, start int) int {
	if start >= len(u) {
		return start
	}
	quote := u[start]
	if quote != '"' && quote != '`' && quote != '\'' {
		return start
	}
	if quote == '`' {
		cl := unitsIndex(u, start+1, "`")
		if cl == -1 {
			return len(u)
		}
		return cl + 1
	}
	for i := start + 1; i < len(u); i++ {
		if u[i] == '\n' || u[i] == '\r' {
			return i
		}
		if u[i] == '\\' {
			i++
			continue
		}
		if u[i] == quote {
			return i + 1
		}
	}
	return len(u)
}

func isHexUnit(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func isOctalUnit(r rune) bool { return r >= '0' && r <= '7' }

func goDecodeString(u []rune, start int) *goLiteral {
	if start >= len(u) {
		return nil
	}
	quote := u[start]
	if quote != '"' && quote != '`' {
		return nil
	}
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
		ch := u[i]
		if ch == quote {
			return &goLiteral{end: i + 1, text: fromUnits(string(outUnits)), sourceMap: smap}
		}
		if quote == '`' {
			if ch != '\r' {
				outUnits = append(outUnits, ch)
				smap = append(smap, i)
			}
			i++
			continue
		}
		if ch == '\n' || ch == '\r' {
			return nil
		}
		if ch != '\\' {
			outUnits = append(outUnits, ch)
			smap = append(smap, i)
			i++
			continue
		}
		escStart := i
		if i+1 >= len(u) {
			return nil
		}
		kind := u[i+1]
		var decoded string
		hasDecoded := false
		width := 2
		if r, ok := goSimpleEscapes[kind]; ok {
			decoded = string(r)
			hasDecoded = true
		} else if kind == 'x' {
			if i+4 > len(u) || !isHexUnit(u[i+2]) || !isHexUnit(u[i+3]) {
				return nil
			}
			cp, err := strconv.ParseInt(string(u[i+2:i+4]), 16, 32)
			if err != nil {
				return nil
			}
			decoded = string(rune(cp))
			hasDecoded = true
			width = 4
		} else if kind == 'u' || kind == 'U' {
			digits := 4
			if kind == 'U' {
				digits = 8
			}
			if i+2+digits > len(u) {
				return nil
			}
			for k := 0; k < digits; k++ {
				if !isHexUnit(u[i+2+k]) {
					return nil
				}
			}
			cp, err := strconv.ParseInt(string(u[i+2:i+2+digits]), 16, 32)
			if err != nil || cp > 0x10ffff || (cp >= 0xd800 && cp <= 0xdfff) {
				return nil
			}
			decoded = string(rune(cp))
			hasDecoded = true
			width = 2 + digits
		} else if isOctalUnit(kind) {
			if i+4 > len(u) || !isOctalUnit(u[i+2]) || !isOctalUnit(u[i+3]) {
				return nil
			}
			cp, err := strconv.ParseInt(string(u[i+1:i+4]), 8, 32)
			if err != nil || cp > 0xff {
				return nil
			}
			decoded = string(rune(cp))
			hasDecoded = true
			width = 4
		}
		if !hasDecoded {
			return nil
		}
		appendStr(decoded, escStart)
		i += width
	}
	return nil
}

func goSkipTrivia(u []rune, start int) int {
	i := start
	for i < len(u) {
		if isJSSpace(u[i]) {
			i++
			continue
		}
		after := goSkipComment(u, i)
		if after != i {
			i = after
			continue
		}
		break
	}
	return i
}

func isGoIdentStart(u []rune, i int) bool {
	if i >= len(u) {
		return false
	}
	return u[i] == '_' || unicode.IsLetter(u[i])
}

func isGoIdentPart(u []rune, i int) bool {
	if i >= len(u) {
		return false
	}
	return u[i] == '_' || unicode.IsLetter(u[i]) || unicode.IsNumber(u[i])
}

func goReadCallee(u []rune, start int) (string, int, bool) {
	if !isGoIdentStart(u, start) {
		return "", start, false
	}
	i := start
	finalName := ""
	for {
		if !isGoIdentStart(u, i) {
			break
		}
		segStart := i
		i++
		for isGoIdentPart(u, i) {
			i++
		}
		finalName = fromUnits(string(u[segStart:i]))
		if i >= len(u) || u[i] != '.' || !isGoIdentStart(u, i+1) {
			break
		}
		i++
	}
	return finalName, i, true
}

func goCallArguments(u []rune, openParen int) ([]unitRange, int, bool) {
	var args []unitRange
	paren, bracket, brace := 0, 0, 0
	argStart := openParen + 1
	for i := argStart; i < len(u); {
		if after := goSkipComment(u, i); after != i {
			i = after
			continue
		}
		ch := u[i]
		if ch == '"' || ch == '`' || ch == '\'' {
			i = goQuotedEnd(u, i)
			continue
		}
		switch ch {
		case '(':
			paren++
		case ')':
			if paren == 0 && bracket == 0 && brace == 0 {
				if argStart < i || len(args) > 0 {
					args = append(args, unitRange{start: argStart, end: i})
				}
				return args, i + 1, true
			}
			paren--
		case '[':
			bracket++
		case ']':
			bracket--
		case '{':
			brace++
		case '}':
			brace--
		case ',':
			if paren == 0 && bracket == 0 && brace == 0 {
				args = append(args, unitRange{start: argStart, end: i})
				argStart = i + 1
			}
		}
		i++
	}
	return nil, 0, false
}

func goLiteralArgument(u []rune, rng unitRange, fmts map[string]bool) *goLiteral {
	start := goSkipTrivia(u, rng.start)
	if start < len(u) && (u[start] == '"' || u[start] == '`') {
		lit := goDecodeString(u, start)
		if lit != nil && goSkipTrivia(u, lit.end) == rng.end {
			return lit
		}
		return nil
	}
	name, end, ok := goReadCallee(u, start)
	if !ok || !fmts[name] {
		return nil
	}
	openParen := goSkipTrivia(u, end)
	if openParen >= len(u) || u[openParen] != '(' {
		return nil
	}
	args, callEnd, ok := goCallArguments(u, openParen)
	if !ok || len(args) == 0 || goSkipTrivia(u, callEnd) != rng.end {
		return nil
	}
	fmtRange := args[0]
	fmtStart := goSkipTrivia(u, fmtRange.start)
	if fmtStart >= len(u) || (u[fmtStart] != '"' && u[fmtStart] != '`') {
		return nil
	}
	lit := goDecodeString(u, fmtStart)
	if lit != nil && goSkipTrivia(u, lit.end) == fmtRange.end {
		return lit
	}
	return nil
}

func extractGoMessages(u []rune, calls map[string]int, fmts map[string]bool) []ExtractedText {
	var out []ExtractedText
	for i := 0; i < len(u); {
		if after := goSkipComment(u, i); after != i {
			i = after
			continue
		}
		ch := u[i]
		if ch == '"' || ch == '`' || ch == '\'' {
			i = goQuotedEnd(u, i)
			continue
		}
		name, end, ok := goReadCallee(u, i)
		if !ok {
			i++
			continue
		}
		if argIdx, matched := calls[name]; matched {
			openParen := goSkipTrivia(u, end)
			if openParen < len(u) && u[openParen] == '(' {
				args, _, ok := goCallArguments(u, openParen)
				if ok && argIdx >= 0 && argIdx < len(args) {
					if msg := goLiteralArgument(u, args[argIdx], fmts); msg != nil && strings.TrimFunc(msg.text, isJSSpace) != "" {
						out = append(out, ExtractedText{
							Text:      msg.text,
							SourceMap: msg.sourceMap,
							Meta:      map[string]any{"type": "go-message", "function": name, "argumentIndex": argIdx},
						})
					}
				}
			}
		}
		i = end
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := 0, 0
		if len(out[i].SourceMap) > 0 {
			a = out[i].SourceMap[0]
		}
		if len(out[j].SourceMap) > 0 {
			b = out[j].SourceMap[0]
		}
		return a < b
	})
	return out
}
