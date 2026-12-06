package faircopy

import (
	"regexp"
	"strings"
)

// Port of packages/astro/src/index.ts (@faircopy/astro).

// AstroAdapterOptions configures AstroAdapter.
type AstroAdapterOptions struct {
	ProseIdentifiers []string
}

var (
	defaultAstroProseIDs = []string{
		"title", "description", "subtitle", "tagline", "lede",
		"metaDescription", "ogTitle", "ogDescription", "heading",
	}
	astroSkipTags   = map[string]bool{"script": true, "style": true, "code": true, "pre": true, "kbd": true}
	reAstroFrontVar = regexp.MustCompile(`\b(?:const|let|var)` + sp + `+([A-Za-z0-9_]+)` + sp + `*=` + sp + `*(?:"((?:[^\\"]|\\.)*)"|'((?:[^\\']|\\.)*)')`)
)

type astroAdapter struct {
	proseIDs map[string]bool
}

// AstroAdapter extracts template text nodes and configured frontmatter string
// literals from .astro files.
func AstroAdapter(opts AstroAdapterOptions) Adapter {
	ids := map[string]bool{}
	for _, id := range defaultAstroProseIDs {
		ids[id] = true
	}
	for _, id := range opts.ProseIdentifiers {
		ids[id] = true
	}
	return &astroAdapter{proseIDs: ids}
}

func (a *astroAdapter) Name() string         { return "@faircopy/astro" }
func (a *astroAdapter) Extensions() []string { return []string{".astro"} }

func (a *astroAdapter) Extract(_ string, source string) ([]ExtractedText, error) {
	t := newJSText(source)
	u := []rune(t.units)

	var fmExtractions []ExtractedText
	bodyStart := 0

	// Detect leading frontmatter fenced by --- ... ---
	trimStart := 0
	for trimStart < len(u) && isJSSpace(u[trimStart]) {
		trimStart++
	}
	if unitsHasPrefix(u, trimStart, "---") && (trimStart+3 == len(u) || u[trimStart+3] == '\n' || u[trimStart+3] == '\r') {
		fmStart := trimStart + 3
		// Find closing --- on its own line
		closeIdx := -1
		for i := fmStart; i < len(u); i++ {
			if (i == fmStart || u[i-1] == '\n') && unitsHasPrefix(u, i, "---") {
				after := i + 3
				for after < len(u) && (u[after] == ' ' || u[after] == '\t') {
					after++
				}
				if after == len(u) || u[after] == '\n' || u[after] == '\r' {
					closeIdx = i
					bodyStart = after
					break
				}
			}
		}
		if closeIdx != -1 {
			fmText := t.sliceUnits(fmStart, closeIdx)
			if strings.TrimFunc(fmText, isJSSpace) != "" {
				ft := newJSText(fmText)
				for _, m := range execAll(ft, reAstroFrontVar) {
					id := ft.sliceUnits(m[2], m[3])
					if !a.proseIDs[id] {
						continue
					}
					vs, ve := m[4], m[5]
					if vs < 0 {
						vs, ve = m[6], m[7]
					}
					if vs < 0 || ve <= vs {
						continue
					}
					val := ft.sliceUnits(vs, ve)
					if strings.TrimFunc(val, isJSSpace) == "" {
						continue
					}
					fmExtractions = append(fmExtractions, ExtractedText{
						Text:      val,
						SourceMap: buildUnitSourceMap(fmStart+vs, ve-vs),
						Meta:      map[string]any{"type": "frontmatter", "identifier": id},
					})
				}
			}
		}
	}

	// Extract template text nodes (skipping script/style/code/pre/kbd, data-faircopy-ignore,
	// HTML comments, and {expressions}).
	var textExtractions []ExtractedText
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

	// Precompute UTF-16 unit index -> UTF-8 byte offset in source.
	// @astrojs/compiler is written in Go and reports UTF-8 byte offsets for
	// template text nodes, while JS frontmatter indexOf uses UTF-16 offsets.
	byteOfUnit := make([]int, t.n+1)
	for bytePos, uIdx := range t.unitAt {
		if bytePos == 0 || t.unitAt[bytePos-1] != uIdx {
			byteOfUnit[uIdx] = bytePos
		}
	}
	byteOfUnit[t.n] = len(source)

	astroRawTags := map[string]bool{"script": true, "style": true}

	textStart := bodyStart
	flush := func(end int) {
		if inSkip() || end <= textStart {
			return
		}
		txt := t.sliceUnits(textStart, end)
		if strings.TrimFunc(txt, isJSSpace) == "" {
			return
		}
		textExtractions = append(textExtractions, ExtractedText{
			Text:      txt,
			SourceMap: buildUnitSourceMap(byteOfUnit[textStart], end-textStart),
			Meta:      map[string]any{"type": "text-node"},
		})
	}

	for i := bodyStart; i < len(u); {
		if u[i] == '{' {
			flush(i)
			end := templSkipBalanced(u, i, '{', '}', len(u))
			if end > i+2 && u[end-1] == '}' {
				// @astrojs/compiler represents {expr} as an expression node whose
				// child is a text node covering the inner text between { and }.
				textStart = i + 1
				flush(end - 1)
			}
			i = end
			textStart = i
			continue
		}
		if u[i] == '<' {
			if unitsHasPrefix(u, i, "<!--") {
				flush(i)
				cl := unitsIndex(u, i+4, "-->")
				if cl == -1 {
					i = len(u)
				} else {
					i = cl + 3
				}
				textStart = i
				continue
			}
			if i+1 < len(u) && (u[i+1] == '!' || u[i+1] == '?') {
				flush(i)
				cl := unitsIndex(u, i+2, ">")
				if cl == -1 {
					i = len(u)
				} else {
					i = cl + 1
				}
				textStart = i
				continue
			}
			if i+1 < len(u) && u[i+1] == '/' {
				cl := unitsIndex(u, i+2, ">")
				if cl == -1 {
					i++
					continue
				}
				flush(i)
				tagName := strings.ToLower(strings.TrimFunc(t.sliceUnits(i+2, cl), isJSSpace))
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
			if i+1 < len(u) && ((u[i+1] >= 'a' && u[i+1] <= 'z') || (u[i+1] >= 'A' && u[i+1] <= 'Z')) {
				// Find tag end respecting quotes and {expressions}
				j := i + 1
				var q rune
				brace := 0
				for j < len(u) {
					if q != 0 {
						if u[j] == q {
							q = 0
						}
					} else {
						if u[j] == '"' || u[j] == '\'' {
							q = u[j]
						} else if u[j] == '{' {
							brace++
						} else if u[j] == '}' && brace > 0 {
							brace--
						} else if u[j] == '>' && brace == 0 {
							break
						}
					}
					j++
				}
				if j >= len(u) {
					i++
					continue
				}
				flush(i)
				rawTag := t.sliceUnits(i, j+1)
				tagName, attrs, selfClosing := parseHTMLOpenTag(rawTag)
				skip := astroSkipTags[tagName]
				for _, at := range attrs {
					if at.name == "data-faircopy-ignore" {
						skip = true
						break
					}
				}
				i = j + 1
				if astroRawTags[tagName] && !selfClosing {
					closeNeedle := "</" + tagName
					for k := i; k < len(u); k++ {
						if u[k] == '<' && k+len(closeNeedle) < len(u) && strings.EqualFold(t.sliceUnits(k, k+len(closeNeedle)), closeNeedle) {
							after := k + len(closeNeedle)
							for after < len(u) && u[after] != '>' {
								after++
							}
							if after < len(u) {
								i = after + 1
							} else {
								i = len(u)
							}
							break
						}
						if k == len(u)-1 {
							i = len(u)
						}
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
		}
		i++
	}
	flush(len(u))

	// Match @faircopy/astro order: template text nodes first, then frontmatter strings.
	return append(textExtractions, fmExtractions...), nil
}
