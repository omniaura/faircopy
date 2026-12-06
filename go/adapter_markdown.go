package faircopy

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Port of packages/markdown/src/index.ts (@faircopy/markdown).
// CommonMark + GFM prose with YAML/TOML frontmatter exclusion and HTML block/inline delegation.

type markdownAdapter struct{}

// MarkdownAdapter extracts visible prose from CommonMark + GFM Markdown files.
func MarkdownAdapter() Adapter { return markdownAdapter{} }

func (markdownAdapter) Name() string         { return "@faircopy/markdown" }
func (markdownAdapter) Extensions() []string { return []string{".md", ".markdown"} }

var (
	mdParser = goldmark.New(
		goldmark.WithExtensions(
			extension.Table,
			extension.Strikethrough,
		),
	)
	reMDInlineToken = regexp.MustCompile(`\\[!"#$%&'()*+,\-./:;<=>?@[\]\\^_` + "`" + `{|}~]|&(?:#[xX][0-9a-fA-F]+|#[0-9]+|[a-zA-Z][a-zA-Z0-9]+);|\r\n?|[\s\S]`)
)

// stripFrontmatter returns the byte offset after leading YAML (---) or TOML (+++)
// frontmatter, or 0 if none is present.
func stripFrontmatter(src string) int {
	var fence string
	if strings.HasPrefix(src, "---\n") || strings.HasPrefix(src, "---\r\n") {
		fence = "---"
	} else if strings.HasPrefix(src, "+++\n") || strings.HasPrefix(src, "+++\r\n") {
		fence = "+++"
	} else {
		return 0
	}
	// Skip opening fence line.
	i := strings.IndexByte(src, '\n')
	if i == -1 {
		return 0
	}
	i++
	for i < len(src) {
		nl := strings.IndexByte(src[i:], '\n')
		var line string
		var next int
		if nl == -1 {
			line = src[i:]
			next = len(src)
		} else {
			line = src[i : i+nl]
			next = i + nl + 1
		}
		trimmed := strings.TrimRight(line, " \t\r")
		if trimmed == fence {
			return next
		}
		i = next
	}
	return 0
}

func (markdownAdapter) Extract(_ string, source string) ([]ExtractedText, error) {
	t := newJSText(source)
	fmByteEnd := stripFrontmatter(source)
	bodyBytes := []byte(source[fmByteEnd:])
	doc := mdParser.Parser().Parse(text.NewReader(bodyBytes))

	byteToUTF16 := func(relByte int) int {
		abs := fmByteEnd + relByte
		if abs < 0 {
			abs = 0
		}
		if abs >= len(t.unitAt) {
			return t.n
		}
		return t.unitAt[abs]
	}

	var results []ExtractedText

	extractHTMLBlock := func(n ast.Node) {
		lines := n.Lines()
		if lines.Len() == 0 {
			return
		}
		startByte := lines.At(0).Start
		endByte := lines.At(lines.Len() - 1).Stop
		if endByte <= startByte || endByte > len(bodyBytes) {
			return
		}
		block := string(bodyBytes[startByte:endByte])
		baseUnit := byteToUTF16(startByte)
		for _, seg := range extractHTML(block) {
			smap := make([]int, len(seg.SourceMap))
			for i, off := range seg.SourceMap {
				smap[i] = baseUnit + off
			}
			results = append(results, ExtractedText{
				Text:      seg.Text,
				SourceMap: smap,
				Meta:      seg.Meta,
			})
		}
	}

	extractInlineContainer := func(container ast.Node, nodeType string) {
		var fragUnits []rune
		var fragMap []int
		cursorByte := 0
		if container.Type() == ast.TypeBlock {
			if lines := container.Lines(); lines != nil && lines.Len() > 0 {
				cursorByte = lines.At(0).Start
			}
		}
		appendEsc := func(val string, offsets []int, escape bool) {
			vu := []rune(newJSText(val).units)
			for i, r := range vu {
				off := 0
				if i < len(offsets) {
					off = offsets[i]
				} else if len(offsets) > 0 {
					off = offsets[len(offsets)-1]
				}
				if escape {
					switch r {
					case '&':
						fragUnits = append(fragUnits, '&', 'a', 'm', 'p', ';')
						fragMap = append(fragMap, off, off, off, off, off)
						continue
					case '<':
						fragUnits = append(fragUnits, '&', 'l', 't', ';')
						fragMap = append(fragMap, off, off, off, off)
						continue
					case '>':
						fragUnits = append(fragUnits, '&', 'g', 't', ';')
						fragMap = append(fragMap, off, off, off, off)
						continue
					}
				}
				fragUnits = append(fragUnits, r)
				fragMap = append(fragMap, off)
			}
		}

		appendDecodedRaw := func(raw string, baseUnit int) {
			rt := newJSText(raw)
			for _, loc := range reMDInlineToken.FindAllStringIndex(raw, -1) {
				tok := raw[loc[0]:loc[1]]
				tokUnitStart := rt.unitAt[loc[0]]
				var val string
				switch {
				case len(tok) == 2 && tok[0] == '\\':
					val = tok[1:]
				case strings.HasPrefix(tok, "&") && strings.HasSuffix(tok, ";"):
					val = decodeHTMLEntityToken(tok)
				case tok == "\r\n" || tok == "\r":
					val = "\n"
				default:
					val = tok
				}
				vu := []rune(newJSText(val).units)
				offs := make([]int, len(vu))
				for i := range vu {
					off := baseUnit + tokUnitStart
					if val == tok {
						off += i
					}
					offs[i] = off
				}
				appendEsc(val, offs, true)
			}
		}

		var walkInline func(n ast.Node)
		walkInline = func(n ast.Node) {
			switch node := n.(type) {
			case *ast.Text:
				seg := node.Segment
				raw := string(seg.Value(bodyBytes))
				baseUnit := byteToUTF16(seg.Start)
				appendDecodedRaw(raw, baseUnit)
				if seg.Stop > cursorByte {
					cursorByte = seg.Stop
				}
				if node.HardLineBreak() || node.SoftLineBreak() {
					nlUnit := byteToUTF16(seg.Stop)
					appendEsc("\n", []int{nlUnit}, true)
				}
			case *ast.String:
				// Goldmark uses ast.String for literal synthetic text (rare); map to start.
				val := string(node.Value)
				offs := make([]int, utf16Len(val))
				appendEsc(val, offs, true)
			case *ast.RawHTML:
				segs := node.Segments
				for i := 0; i < segs.Len(); i++ {
					seg := segs.At(i)
					raw := string(seg.Value(bodyBytes))
					base := byteToUTF16(seg.Start)
					ru := []rune(newJSText(raw).units)
					offs := make([]int, len(ru))
					for k := range offs {
						offs[k] = base + k
					}
					appendEsc(raw, offs, false)
					if seg.Stop > cursorByte {
						cursorByte = seg.Stop
					}
				}
			case *ast.CodeSpan, *ast.Image:
				// Insert an empty <code></code> boundary so rules cannot join phrases across omitted code/images.
				pos := byteToUTF16(cursorByte)
				if fc := n.FirstChild(); fc != nil {
					if tx, ok := fc.(*ast.Text); ok {
						pos = byteToUTF16(tx.Segment.Start)
						if tx.Segment.Stop > cursorByte {
							cursorByte = tx.Segment.Stop
						}
					}
				}
				offs := make([]int, 13)
				for i := range offs {
					offs[i] = pos
				}
				appendEsc("<code></code>", offs, false)
			case *ast.AutoLink:
				// Omit <https://...> / <email@...> autolinks as URLs, leaving a boundary
				// mapped to the autolink's actual source start.
				relByte := cursorByte
				label := node.Label(bodyBytes)
				if len(label) > 0 && cursorByte <= len(bodyBytes) {
					if idx := bytes.Index(bodyBytes[cursorByte:], label); idx >= 0 {
						relByte = cursorByte + idx
						if relByte > 0 && bodyBytes[relByte-1] == '<' {
							relByte--
						}
						cursorByte = cursorByte + idx + len(label)
						if cursorByte < len(bodyBytes) && bodyBytes[cursorByte] == '>' {
							cursorByte++
						}
					}
				}
				pos := byteToUTF16(relByte)
				offs := make([]int, 13)
				for i := range offs {
					offs[i] = pos
				}
				appendEsc("<code></code>", offs, false)
			default:
				for c := n.FirstChild(); c != nil; c = c.NextSibling() {
					walkInline(c)
				}
			}
		}

		for c := container.FirstChild(); c != nil; c = c.NextSibling() {
			walkInline(c)
		}
		if len(fragUnits) == 0 {
			return
		}
		fragment := fromUnits(string(fragUnits))
		for _, seg := range extractHTML(fragment) {
			smap := make([]int, len(seg.SourceMap))
			for i, off := range seg.SourceMap {
				if off >= 0 && off < len(fragMap) {
					smap[i] = fragMap[off]
				}
			}
			results = append(results, ExtractedText{
				Text:      seg.Text,
				SourceMap: smap,
				Meta:      map[string]any{"type": "markdown-" + nodeType},
			})
		}
	}

	var walkBlock func(n ast.Node)
	walkBlock = func(n ast.Node) {
		switch node := n.(type) {
		case *ast.HTMLBlock:
			extractHTMLBlock(node)
			return
		case *ast.Paragraph:
			extractInlineContainer(node, "paragraph")
			return
		case *ast.TextBlock:
			extractInlineContainer(node, "paragraph")
			return
		case *ast.Heading:
			extractInlineContainer(node, "heading")
			return
		case *extast.TableCell:
			extractInlineContainer(node, "tableCell")
			return
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.ThematicBreak:
			return
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			walkBlock(c)
		}
	}
	walkBlock(doc)

	return results, nil
}
